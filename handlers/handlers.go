package handlers

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/metamemelord/portfolio-website/db"
	_ "github.com/metamemelord/portfolio-website/docs"
	"github.com/metamemelord/portfolio-website/pkg/core"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.mongodb.org/mongo-driver/mongo"
)

var (
	profileCollection      *mongo.Collection
	socialsCollection      *mongo.Collection
	blogPostCollection     *mongo.Collection
	experiencesCollection  *mongo.Collection
	technologiesCollection *mongo.Collection
	ErrParseRequestBody    = fmt.Errorf("Failed to parse request body")
	ErrInternalServer      = fmt.Errorf("Internal server error")
	ErrPostNotFoundWithID  = fmt.Errorf("Could not find a post with that _id")
)

func init() {
	blogPostCollection = db.GetCollection("blog-posts")
	experiencesCollection = db.GetCollection("experiences")
	technologiesCollection = db.GetCollection("technologies")
	socialsCollection = db.GetCollection("socials")
	profileCollection = db.GetCollection("profile")

}

func Register(g *gin.Engine, renderPage gin.HandlerFunc, assets string) {
	// Swagger UI
	g.GET("/swaggerui/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))

	api := g.Group("/api")
	{
		api.GET("/profile", getProfile)
		api.GET("/socials", cacheSetter(720*time.Hour), getSocials)

		api.GET("/blogs", cacheSetter(2*time.Hour), returnBlogPosts)
		api.POST("/blog", verifyCredentials, addBlogPost)
		api.PUT("/blog", verifyCredentials, updateBlogPost)
		api.DELETE("/blog", verifyCredentials, deleteBlogPost)

		api.GET("/experiences", cacheSetter(720*time.Hour), getExperiences)
		api.POST("/experience", verifyCredentials, addExperience)
		api.PUT("/experience", verifyCredentials, updateExperience)
		api.DELETE("/experience", verifyCredentials, deleteExperience)

		api.GET("/technologies", cacheSetter(720*time.Hour), getTechnologies)
		api.POST("/technology", verifyCredentials, addTechnology)
		api.PUT("/technology", verifyCredentials, updateTechnology)
		api.DELETE("/technology", verifyCredentials, deleteTechnology)

		api.GET("/repos", cacheSetter(2*time.Hour), getGithubReposHandler)
		api.GET("/wordpress", getWordpressPostsHandler)
		api.GET("/wordpress/:id", getWordpressPostbyIDHandler)
		api.POST("/email", sendEmail)
		api.POST("/admin/data/refresh", verifyCredentials, refreshData)
	}

	// @Summary Health check
	// @Description Check if the API is running and healthy
	// @Accept json
	// @Produce json
	// @Success 204
	// @Router /health [get]
	g.GET("/health", func(c *gin.Context) {
		c.AbortWithStatus(http.StatusNoContent)
	})

	// Redirection routes
	{
		g.GET("/r/:routing_key", resolveRedirection, renderPage)
		g.GET("/r/:routing_key/*path", resolveRedirection, renderPage)

		// API
		api.GET("/redirect", verifyCredentials, getRedirectionItems)
		api.GET("/redirect/:routing_key", verifyCredentials, getRedirectionItemByRoutingKey)
		api.POST("/redirect", verifyCredentials, addRedirection)
		api.DELETE("/redirect/:routing_key", verifyCredentials, deleteRedirection)
	}

	const immutableCache = "public, max-age=31536000, immutable"
	const staticCache = "public, max-age=604800"
	g.GET("/assets/*filepath", serveStaticDir(filepath.Join(assets, "assets"), immutableCache))
	g.HEAD("/assets/*filepath", serveStaticDir(filepath.Join(assets, "assets"), immutableCache))
	g.GET("/img/*filepath", serveStaticDir(filepath.Join(assets, "img"), staticCache))
	g.HEAD("/img/*filepath", serveStaticDir(filepath.Join(assets, "img"), staticCache))
	g.GET("/favicon.ico", serveStaticFile(filepath.Join(assets, "favicon.ico"), staticCache))
	g.HEAD("/favicon.ico", serveStaticFile(filepath.Join(assets, "favicon.ico"), staticCache))
	g.GET("/robots.txt", serveStaticFile(filepath.Join(assets, "robots.txt"), staticCache))
	g.HEAD("/robots.txt", serveStaticFile(filepath.Join(assets, "robots.txt"), staticCache))
	g.GET("/sitemap.xml", serveStaticFile(filepath.Join(assets, "sitemap.xml"), staticCache))
	g.HEAD("/sitemap.xml", serveStaticFile(filepath.Join(assets, "sitemap.xml"), staticCache))

	g.NoRoute(renderPage)
}

func verifyCredentials(c *gin.Context) {
	auth := c.GetHeader("Authorization")
	if auth == core.EMPTY_STRING {
		auth = c.GetHeader("authorization")
	}

	if auth == core.EMPTY_STRING {
		respond(c, http.StatusUnauthorized, nil, fmt.Errorf("Require auth"))
		c.Abort()
		return
	}

	authStringTokens := strings.Split(auth, " ")
	if len(authStringTokens) != 2 && strings.ToLower(authStringTokens[0]) != "basic" {
		respond(c, http.StatusUnauthorized, nil, fmt.Errorf("Invalid auth"))
		c.Abort()
		return
	}

	encodedUsernamePassword := authStringTokens[1]
	usernamePasswordString, err := base64.StdEncoding.DecodeString(encodedUsernamePassword)

	if err != nil || os.Getenv("APP_AUTH") != string(usernamePasswordString) {
		respond(c, http.StatusUnauthorized, nil, fmt.Errorf("Invalid username or password"))
		c.Abort()
		return
	}
}

func respond(c *gin.Context, status int, payload interface{}, err error) {
	if err != nil {
		log.Println("[ERROR]: ", err)
		c.JSON(status, map[string]interface{}{"error": err.Error()})
	} else {
		if payload != nil {
			resp, _ := json.Marshal(payload)
			log.Println("[INFO]: ", string(resp))
			c.Data(status, "application/json", resp)
		} else {
			log.Println("[INFO]: Status OK")
			c.String(status, core.EMPTY_STRING)
		}
	}
}

func cacheSetter(t time.Duration) func(*gin.Context) {
	return func(c *gin.Context) {
		c.Header("Cache-Control", fmt.Sprintf("max-age=%d, public", int64(t.Seconds())))
		c.Next()
	}
}

func serveStaticDir(dir, cacheControl string) gin.HandlerFunc {
	fs := http.Dir(dir)
	return func(c *gin.Context) {
		name := c.Param("filepath")
		file, err := fs.Open(name)
		if err != nil {
			c.Header("Cache-Control", "no-store")
			c.Status(http.StatusNotFound)
			return
		}
		defer file.Close()

		info, err := file.Stat()
		if err != nil || info.IsDir() {
			c.Header("Cache-Control", "no-store")
			c.Status(http.StatusNotFound)
			return
		}

		c.Header("Cache-Control", cacheControl)
		http.ServeContent(c.Writer, c.Request, info.Name(), info.ModTime(), file)
	}
}

func serveStaticFile(path, cacheControl string) gin.HandlerFunc {
	return func(c *gin.Context) {
		file, err := os.Open(path)
		if err != nil {
			c.Header("Cache-Control", "no-store")
			c.Status(http.StatusNotFound)
			return
		}
		defer file.Close()

		info, err := file.Stat()
		if err != nil || info.IsDir() {
			c.Header("Cache-Control", "no-store")
			c.Status(http.StatusNotFound)
			return
		}

		c.Header("Cache-Control", cacheControl)
		http.ServeContent(c.Writer, c.Request, info.Name(), info.ModTime(), file)
	}
}
