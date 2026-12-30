package main

import (
	"log"
	"net/http"

	"apps/webhook/internal/config"
	"apps/webhook/internal/server"

	"github.com/labstack/echo/v4"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	e := server.New()
	v1 := e.Group("/v1")
	v1.GET("/webhook/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"status":  "ok",
			"service": "webhook",
		})
	})

	if err := e.Start(*cfg.ListenAddr); err != nil {
		log.Fatal(err)
	}
}
