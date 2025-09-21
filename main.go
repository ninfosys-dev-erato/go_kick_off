// main.go
// Entry point for the Notes API application.
// Sets up the Gin router, connects to the database, and starts the HTTP server.

package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/jackc/pgx/v5/pgxpool"

	"notesapi/domain/repository"
	"notesapi/domain/services"
	"notesapi/domain/controller"
)

func main() {
	// Load environment variables from .env file (if present)
	_ = godotenv.Load()

	// Get the database URL from environment variable or config
	// TODO: Replace this with your actual database URL or use os.Getenv("DB_URL")
	databaseURL := os.Getenv("DB_URL")
	if databaseURL == "" {
		log.Fatal("DB_URL environment variable is not set. Please set it to your YugabyteDB/Postgres connection string.")
	}

	// Connect to the database using pgx connection pool
	dbpool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbpool.Close()

	// Set up repository, service, and controller layers
	noteRepo := repository.NewNoteRepository(dbpool)
	noteService := services.NewNoteService(noteRepo)
	noteController := controller.NewNoteController(noteService)

	// Set up Gin router
	r := gin.Default()

	// Register note routes
	noteController.RegisterRoutes(r)

	// Start the HTTP server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // Default port
	}
	fmt.Printf("Server running on port %s\n", port)
	r.Run(":" + port)
}
