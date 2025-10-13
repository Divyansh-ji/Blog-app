package main

import (
	"log"

	"github.com/Divyansh-ji/Blog-app/internals/database"
	"github.com/Divyansh-ji/Blog-app/internals/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load environment variables
	database.LoadEnvVar()
	
	// Connect to database
	database.ConnectToDB()
	
	// Sync database (migrate tables)
	database.SyncDatabase()

	// Initialize Gin router
	r := gin.Default()

	// Register routes
	routes.RegisterRoutes(r)

	// Start server
	log.Println("Server starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
