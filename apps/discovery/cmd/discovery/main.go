package main

import (
	"log"
	"net/http"

	"apps/discovery/internal/config"
	"apps/discovery/internal/server"

	firecrawl "github.com/firecrawl/firecrawl/apps/go-sdk"
	"github.com/firecrawl/firecrawl/apps/go-sdk/option"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	var opts []option.RequestOption
	if cfg.FirecrawlAPIKey != nil {
		opts = append(opts, option.WithAPIKey(*cfg.FirecrawlAPIKey))
	}

	fc, err := firecrawl.NewClient(opts...)
	if err != nil {
		log.Printf("firecrawl client not configured: %v", err)
	}

	addr := cfg.HTTPListenAddr()
	log.Printf("discovery listening on %s", addr)

	if err := http.ListenAndServe(addr, server.NewMux(server.NewHandler(fc))); err != nil {
		log.Fatal(err)
	}
}