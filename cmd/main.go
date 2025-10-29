package main

import (
	"fmt"
	"log"

	"go-boilerplate/config"
	"go-boilerplate/internal/handler"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	// Initialize configuration
	log.Printf("Starting %s v%s", config.Conf.App.Name, config.Conf.App.Version)
	log.Printf("Log level: %s", config.Conf.Log.Level)

	// Initialize Echo instance
	e := echo.New()

	// Hide Echo banner
	e.HideBanner = true

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// CORS configuration
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"}, // Change this to specific origins in production
		AllowMethods: []string{
			echo.GET,
			echo.POST,
			echo.PUT,
			echo.PATCH,
			echo.DELETE,
			echo.OPTIONS,
		},
		AllowHeaders: []string{
			echo.HeaderOrigin,
			echo.HeaderContentType,
			echo.HeaderAccept,
			echo.HeaderAuthorization,
			"X-Requested-With",
		},
		AllowCredentials: true,
		MaxAge:           3600,
	}))

	// Initialize handler
	h := handler.NewHandler()

	// Setup routes
	h.RegisterRoutes(e)

	// Start server
	addr := fmt.Sprintf(":%d", config.Conf.Server.Port)
	log.Printf("Server starting on port %d", config.Conf.Server.Port)

	if err := e.Start(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
