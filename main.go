package main

import (
	"log"
	"mzansi-news/internal/config"
	"mzansi-news/internal/database"
	"mzansi-news/internal/handlers"
	"mzansi-news/internal/middleware"
	"mzansi-news/internal/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := database.Initialize(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Run migrations
	if err := database.Migrate(db); err != nil {
		log.Fatal("Failed to run migrations:", err)
	}

	// Initialize Gin router
	router := gin.Default()

	// Set up middleware
	router.Use(middleware.CORS())
	router.Use(middleware.Logger())

	// Load HTML templates
	router.LoadHTMLGlob("templates/*.html")

	// Serve static files
	router.Static("/static", "./static")

	// Initialize handlers
	h := handlers.New(db, cfg)

	// Set up routes
	routes.Setup(router, h)

	// Start server
	log.Printf("Starting Mzansi News server on port %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
