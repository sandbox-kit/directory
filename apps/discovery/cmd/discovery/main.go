package main

import (
	"log"
	"net/http"
	"time"

	"apps/discovery/internal/config"
	"apps/discovery/internal/firecrawl"
	"apps/discovery/internal/server"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	client, err := firecrawl.NewClient(cfg)
	if err != nil {
		log.Fatalf("firecrawl: %v", err)
	}
	if cfg.FirecrawlAPIKey == nil || *cfg.FirecrawlAPIKey == "" {
		log.Print("FIRECRAWL_API_KEY unset; firecrawl client disabled")
	}

	srv := &http.Server{
		Addr:              *cfg.ListenAddr,
		Handler:           server.Handler(client),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("discovery listening on %s", *cfg.ListenAddr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}