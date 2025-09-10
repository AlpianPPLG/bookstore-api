package main

import (
	"bookstore-api/database"
	"bookstore-api/routes"
	"log"
	"net/http"
	"os"
)

func main() {
	// Initialize database
	database.InitDB()
	defer database.CloseDB()

	// Setup routes
	router := routes.SetupRoutes()

	// Get port from environment variable
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	// Start server
	log.Printf("Server starting on port %s", port)
	log.Printf("API Documentation:")
	log.Printf("  Health Check: GET http://localhost:%s/health", port)
	log.Printf("  Categories:   GET/POST/PUT/DELETE http://localhost:%s/categories", port)
	log.Printf("  Books:        GET/POST/PUT/DELETE http://localhost:%s/books", port)
	log.Printf("  Filter Books: GET http://localhost:%s/books?category_id=1", port)

	if err := http.ListenAndServe(":"+port, router); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
