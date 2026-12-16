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

	"log"
	"net"
	"net/http"
	"os"

	"os/signal"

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
	rendererContext, stopRenderer := context.WithCancel(context.Background())
	defer stopRenderer()

	apiProxy, err := frontendAPIProxy(os.Getenv("PORTFOLIO_API_BASE_URL"))
	if err != nil {
		logging.Fatalln(err)
	}

	internal, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		logging.Fatalln("Could not open renderer API listener:", err)
	}
	renderPage, rendererExit, err := startFrontend(rendererContext, "http://"+internal.Addr().String())
	if err != nil {
		_ = internal.Close()
		stopRenderer()
		logging.Fatalln("Could not start Vue renderer:", err)
	}

	g := gin.New()

	g.Use(gin.Logger())
	g.Use(gzipMiddleware())

	g.Use(cors.Default())

	g.Use(handlers.SubdomainRedirectionMiddleware)
	if apiProxy != nil {
		g.Use(apiProxy)
	}

	PORT := os.Getenv("PORT")
	if PORT == "" {
		PORT = "3000"
	}

	PORT = ":" + PORT
	handlers.Register(g, renderPage, "dist/client")
	internalServer := &http.Server{
		ReadHeaderTimeout: 10 * time.Second,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet || !strings.HasPrefix(r.URL.Path, "/api/") {
				http.NotFound(w, r)
				return
			}
			g.ServeHTTP(w, r)
		}),
	}
	go func() {
		if err := internalServer.Serve(internal); !errors.Is(err, http.ErrServerClosed) {
			log.Println("Renderer API listener:", err)
		}
	}()
	defer internalServer.Close()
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

	server := &http.Server{
		Addr:              PORT,
		Handler:           g.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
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
	case err := <-rendererExit:
		logging.Fatalln("Vue renderer stopped:", err)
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
