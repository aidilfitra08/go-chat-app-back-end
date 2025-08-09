package main

import (
	"log"
	"net/http"
	"os"

	"github.com/aidilfitra08/go-chat-back-end/middleware"
	"github.com/aidilfitra08/go-chat-back-end/models"
	"github.com/aidilfitra08/go-chat-back-end/routes"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Connect to the database
	err := models.ConnectDatabase()
	if err != nil {
		log.Fatal("Error connecting to the database")
	}

	// Initialize the Gin router
	r := gin.Default()

	// Allow all CORS
	r.Use(cors.Default())
	r.SetTrustedProxies([]string{"localhost", "127.0.0.1", "::1"})
	r.GET("/", func(c *gin.Context) {
		c.String(http.StatusOK, "Hello, World!")
	})

	api := r.Group("/api")
	v1 := api.Group("/v1")
	routes.AuthRoutes(v1) // public
	routes.WebSocketRoutes(v1)
	v1.Use(middleware.AuthMiddleware())
	routes.ChatRoomRoutes(v1)
	routes.MessageRoutes(v1)

	r.Run(":" + os.Getenv("APP_PORT"))
}