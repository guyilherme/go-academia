package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"go-academia-api/internal/database"
	"go-academia-api/internal/handlers"
	"go-academia-api/internal/middleware"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	db, err := database.Connect()
	if err != nil {
		log.Fatal("Failed to connect to the database")
	}
	defer db.Close()

	r := gin.Default()

	authRoutes := r.Group("/auth")
	{
		authRoutes.POST("/register", handlers.Register)
		authRoutes.POST("/login", handlers.Login)
	}

	api := r.Group("/api")
	api.Use(middleware.AuthMiddleware())
	{
		api.GET("/users/me", handlers.GetMe)
	}

	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "GoGym API",
		})
	})

	r.GET("/health", func(c *gin.Context) {
		err := db.Ping()
		if err != nil {
			c.JSON(500, gin.H{
				"status": "unhealthy",
			})
			return
		}
		c.JSON(200, gin.H{
			"status": "healthy",
		})
	})

	port := os.Getenv("API_PORT")
	if port == "" {
		port = "8080"
	}

	r.Run(":" + port)
}