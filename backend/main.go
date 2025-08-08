package main

import (
	"log"
	"os"
	"backend/database"
	"backend/routes"
	"github.com/joho/godotenv"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load .env file dari direktori yang sama dengan main.go
	err := godotenv.Load(".env")
	if err != nil {
		log.Println("Warning: No .env file found")
	}

	// Connect database
	if err := database.Connect(); err != nil {
		log.Fatalf("Database connection error: %v", err)
	}
	defer func() {
		db, _ := database.DB.DB()
		_ = db.Close()
	}()

	// Setup router
	r := routes.SetupRouter()

	// Get port from .env or default
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	// Start server
	log.Printf("Server running on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Server error: %v", err)
	}

	// OPSIONAL
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Backend API is running",
			"routes": []string{
				"/api/register",
				"/api/login",
				"/api/dashboard",
			},
		})
	})
}