package main

import (
	"context"
	"log"
	"os"

	_ "github.com/lib/pq"
	_ "github.com/mattn/go-sqlite3"

	"saas-todo-app/backend/ent"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	// Use SQLite for local dev, PostgreSQL for production
	dbURL := os.Getenv("DATABASE_URL")
	usePostgres := os.Getenv("USE_POSTGRES") == "true"

	var client *ent.Client
	var err error

	if usePostgres && dbURL != "" {
		client, err = ent.Open("postgres", dbURL)
	} else {
		if dbURL == "" {
			dbURL = "todo.db"
		}
		client, err = ent.Open("sqlite3", dbURL)
	}
	if err != nil {
		log.Fatalf("failed opening connection to database: %v", err)
	}
	defer client.Close()

	// Run the schema migration
	if err := client.Schema.Create(context.Background()); err != nil {
		log.Fatalf("failed creating schema resources: %v", err)
	}

	app := fiber.New(fiber.Config{
		BodyLimit: 1024 * 1024 * 10, // 10MB
	})

	// CORS middleware
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "*",
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization,X-Requested-With",
		AllowCredentials: false,
		ExposeHeaders:    "Content-Length",
		MaxAge:           12 * 60 * 60, // 12 hours
	}))

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
		})
	})

	// Setup routes
	setupRoutes(app, client)

	log.Printf("Server starting on port %s...", port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatal(err)
	}
}
