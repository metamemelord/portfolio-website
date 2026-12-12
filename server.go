// @title Gaurav Saini Portfolio API
// @version 1.0
// @description Gaurav Saini's portfolio website API server
// @termsOfService https://gaurav.dev/
// @contact.url https://gaurav.dev
// @contact.email hello@gaurav.dev
// @license.name Apache 2.0
// @license.url https://www.apache.org/licenses/LICENSE-2.0.html
// @basePath /api
// @securityDefinitions.basic BasicAuth
// @in header
// @name Authorization
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path"
	"strings"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/metamemelord/portfolio-website/handlers"
	"github.com/metamemelord/portfolio-website/pkg/logging"
	"github.com/metamemelord/portfolio-website/pkg/worker"
)

func init() {
	if os.Getenv("ENV") == "release" || os.Getenv("GIN_MODE") == "release" {
		return
	}

	rebuildAllFlag := flag.Bool("rebuild-all", false, "Rebuild project and dependencies")
	rebuildFlag := flag.Bool("rebuild", false, "Rebuild project")

	flag.Parse()

	rebuildAll := *rebuildAllFlag
	rebuild := *rebuildFlag || rebuildAll

	var err error

	dir, err := os.Getwd()
	if err != nil {
		logging.Fatalln("Don't have permission to read FS")
	}
	_, err = os.Stat(path.Join(dir, "dist", "index.html"))

	if err == nil && !(rebuild || rebuildAll) {
		log.Println("Seems like project is already built, skipping this step.")
		return
	}

	rebuildAll = err != nil || rebuildAll

	if rebuildAll {
		log.Println("Performing cleanup for rebuilding..")
		err = os.RemoveAll(path.Join(dir, "node_modules"))
		if err != nil {
			logging.Fatalln("Could not delete node_modules")
		}
		err = os.RemoveAll(path.Join(dir, "dist"))
		if err != nil {
			logging.Fatalln("Could not delete dist")
		}
		log.Print("Done!\n")
	}

	out, err := exec.Command("node", "-v").Output()
	if err != nil {
		logging.Fatalln("Node not installed")
	}

	log.Println("Node.js", string(out))
	if rebuildAll {
		log.Println("Attempting to build project dependencies..")
		if err = exec.Command("npm", "install").Run(); err != nil {
			logging.Fatalln("Could not build dependencies!")
		}
		log.Println("Done!")
	}
	if rebuild || rebuildAll {
		log.Println("Building project...")
		if err = exec.Command("npm", "run", "build").Run(); err != nil {
			logging.Fatalln("Could not build project!")
		}
		log.Println("Done!")
	}
}

func init() {
	if os.Getenv("APP_AUTH") == "" {
		logging.Fatalln("APP_AUTH not provided")
	}
}

func main() {
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		logging.Close(ctx)
	}()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	g := gin.New()

	g.Use(gin.Logger())

	g.Use(cors.Default())

	g.Use(handlers.SubdomainRedirectionMiddleware)

	PORT := os.Getenv("PORT")
	if PORT == "" {
		PORT = "3000"
	}

	PORT = ":" + PORT
	handlers.Register(g)
	log.Println("Portfolio running on port", PORT)
	go func() {
		for {
			worker.ExecuteWorkerOps()
			time.Sleep(2 * time.Hour)
		}
	}()

	envKeepAliveCron := strings.ToLower(os.Getenv("KEEP_ALIVE_CRON"))
	if len(envKeepAliveCron) == 0 || envKeepAliveCron == "true" || envKeepAliveCron == "1" {
		go worker.KeepAlive(time.Minute)
	}

	server := &http.Server{Addr: PORT, Handler: g.Handler()}
	serveErr := make(chan error, 1)
	go func() {
		tlsEnabled := os.Getenv("TLS_ENABLED")
		if tlsEnabled == "true" || tlsEnabled == "1" {
			serveErr <- server.ListenAndServeTLS(os.Getenv("TLS_CERT_PATH"), os.Getenv("TLS_KEY_PATH"))
			return
		}
		serveErr <- server.ListenAndServe()
	}()
	select {
	case err := <-serveErr:
		if !errors.Is(err, http.ErrServerClosed) {
			logging.Fatalln("HTTP server:", err)
		}
	case <-ctx.Done():
		stop()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Println("HTTP server shutdown:", err)
		}
	}
}
