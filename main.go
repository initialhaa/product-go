package main

import (
	"log"
	"os"
	"product-management-mysql/config"
	"product-management-mysql/models"
	"product-management-mysql/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using defaults")
	}

	// Connect to database
	config.ConnectDatabase()

	// Auto migrate database schema
	config.DB.AutoMigrate(&models.Product{})
	log.Println("✅ Database migration completed")

	// Initialize Gin
	r := gin.Default()

	// Setup routes
	routes.SetupRoutes(r)

	// Get port
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Start server
	log.Printf("🚀 Server running on http://localhost:%s", port)
	r.Run(":" + port)
}