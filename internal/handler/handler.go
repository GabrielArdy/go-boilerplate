package handler

import (
	"go-boilerplate/internal/model"
	"net/http"

	"github.com/labstack/echo/v4"
)

type Handler struct {
	// Add your service dependencies here
}

func NewHandler() *Handler {
	return &Handler{}
}

// HealthCheck handles the /actuator/health endpoint
func (h *Handler) HealthCheck(c echo.Context) error {
	healthResponse := model.HealthResponse{
		Status: "UP",
		Services: map[string]string{
			"application": "UP",
			// Add more service health checks here
			// "database": "UP",
			// "redis": "UP",
		},
	}

	return c.JSON(http.StatusOK, healthResponse)
}

// Ping is a simple ping endpoint
func (h *Handler) Ping(c echo.Context) error {
	response := model.NewSuccessResponse("pong", nil)
	return c.JSON(http.StatusOK, response)
}
