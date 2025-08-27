package main

import (
	"log"
	"os"

	"go-academia-api/internal/database"
	"go-academia-api/internal/routes" // Importa o pacote de rotas

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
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

	// Configura as rotas da aplicação
	routes.ConfigureRoutes(r, db)

	port := os.Getenv("API_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server running on 0.0.0.0:%s", port)
	r.Run("0.0.0.0:" + port)
}
