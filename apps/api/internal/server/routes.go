package server

import (
	"net/http"

	"libs/documentdb"

	"github.com/labstack/echo/v4"
)

// RegisterRoutes attaches HTTP handlers.
func RegisterRoutes(e *echo.Echo, db *documentdb.Client) {
	e.GET("/health", health)
	e.GET("/ping", func(c echo.Context) error {
		return ping(c, db)
	})
}

func health(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{
		"status":  "ok",
		"service": "api",
	})
}

func ping(c echo.Context, db *documentdb.Client) error {
	if err := db.Ping(c.Request().Context()); err != nil {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{
			"status": "unavailable",
			"docdb":  err.Error(),
		})
	}
	return c.JSON(http.StatusOK, map[string]string{
		"status": "ok",
		"docdb":  "pong",
	})
}
