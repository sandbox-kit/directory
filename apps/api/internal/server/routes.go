package server

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// RegisterRoutes attaches HTTP handlers.
func RegisterRoutes(e *echo.Echo) {
	v1 := e.Group("/v1")
	v1.GET("/api/health", health)
}

func health(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{
		"status":  "ok",
		"service": "api",
	})
}
