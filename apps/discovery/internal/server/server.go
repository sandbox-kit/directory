package server

import (
	"net/http"

	fc "github.com/firecrawl/firecrawl/apps/go-sdk"
)

// Handler returns the discovery HTTP handler (`GET /health` only).
func Handler(firecrawl *fc.Client) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"status":          "ok",
			"service":         "discovery",
			"firecrawl_ready": firecrawl != nil,
		})
	})
	return mux
}