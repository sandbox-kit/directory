package main

import (
	"log"
	"net/http"
	"os"

	"apps/webhook/internal/server"

	"github.com/labstack/echo/v4"
)

func main() {
	e := server.New()
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"status":  "ok",
			"service": "webhook",
		})
	})

	addr := os.Getenv("PORT")
	if addr == "" {
		addr = ":8081"
	}

	if err := e.Start(addr); err != nil {
		log.Fatal(err)
	}
}