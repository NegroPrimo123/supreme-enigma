package main

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"code-learning-platform/internal/config"
	"code-learning-platform/internal/delivery/http/routes"
	"code-learning-platform/internal/pkg/database"
	"code-learning-platform/internal/pkg/logger"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Setup logger
	log := logger.NewLogger(cfg.Environment)

	// Connect to database
	db, err := database.NewPostgresConnection(cfg)
	if err != nil {
		log.Fatal("Failed to connect to database", err)
	}

	// Connect to Redis
	redis, err := database.NewRedisConnection(cfg)
	if err != nil {
		log.Fatal("Failed to connect to Redis", err)
	}

	// Setup Echo instance
	e := echo.New()

	// Middleware
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{echo.GET, echo.POST, echo.PUT, echo.DELETE},
		AllowHeaders: []string{echo.HeaderAuthorization, echo.HeaderContentType},
	}))
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.RequestID())

	// Setup routes
	routes.SetupRoutes(e, db, redis, cfg, log)

	// Start server
	go func() {
		if err := e.Start(":" + cfg.Port); err != nil {
			log.Fatal("Failed to start server", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")
	if err := e.Shutdown(nil); err != nil {
		log.Fatal("Failed to shutdown server", err)
	}

	if err := db.Close(); err != nil {
		log.Fatal("Failed to close database connection", err)
	}
}
