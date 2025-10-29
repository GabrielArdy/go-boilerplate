package handler

import (
	"github.com/labstack/echo/v4"
)

func (h *Handler) RegisterRoutes(e *echo.Echo) {
	// Health check endpoint
	e.GET("/actuator/health", h.HealthCheck)

	// Additional endpoints
	e.GET("/ping", h.Ping)

	// API v1 routes
	// v1 := e.Group("/api/v1")
	// v1.GET("/users", h.GetUsers)
	// v1.POST("/users", h.CreateUser)
}
