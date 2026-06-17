package main

import (
	"fmt"
	"github.com/IamUnusual/golang-chat/config"
	"github.com/IamUnusual/golang-chat/database"
	"github.com/IamUnusual/golang-chat/router"
	"log"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Initialize database
	if err := database.InitDB(cfg); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Setup router
	r := router.SetupRouter()

	// Start server
	port := cfg.ServerPort
	fmt.Printf("Server starting on port %s...\n", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
