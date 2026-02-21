package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"github.com/todo-list/constants"
	"github.com/todo-list/routes"
	"github.com/todo-list/storage"
)

// main initializes and starts the todo API server using Fiber with PostgreSQL database.
func main() {
	// Load environment variables from .env file
	godotenv.Load()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://todouser:todopass@postgres:5432/todolist?sslmode=disable"
	}

	db, dbErr := storage.InitializeDatabase(dbURL)
	if dbErr != nil {
		log.Fatalf("Failed to initialize database: %v", dbErr)
	}
	defer db.Close()

	todoService := storage.NewPostgresStorage(db)
	fmt.Println("Using PostgreSQL storage")

	app := fiber.New(fiber.Config{
		AppName: "Todo List API",
	})

	routes.RegisterRoutes(app, todoService)

	addr := constants.DefaultPort
	fmt.Printf("Server starting on http://localhost%s\n", addr)

	if err := app.Listen(addr); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
