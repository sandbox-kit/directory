package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"apps/discovery/internal/config"
	"apps/discovery/internal/discovery"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if !cfg.HasFirecrawlAPIKey() {
		log.Println("FIRECRAWL_API_KEY not set")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	d := discovery.New(30 * time.Second)
	if err := d.Run(ctx); err != nil && err != context.Canceled {
		log.Fatal(err)
	}
}