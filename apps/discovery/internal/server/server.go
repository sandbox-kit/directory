package server

import (
	"encoding/json"
	"net/http"

	firecrawl "github.com/firecrawl/firecrawl/apps/go-sdk"
)

// Handler serves discovery HTTP routes (stdlib only).
type Handler struct {
	Firecrawl *firecrawl.Client
}

// NewHandler wires dependencies for HTTP handlers.
func NewHandler(fc *firecrawl.Client) *Handler {
	return &Handler{Firecrawl: fc}
}

// NewMux returns the discovery service routes.
func NewMux(h *Handler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.health)
	return mux
}

type healthResponse struct {
	Status         string `json:"status"`
	Service        string `json:"service"`
	FirecrawlReady bool   `json:"firecrawl_ready"`
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(healthResponse{
		Status:         "ok",
		Service:        "discovery",
		FirecrawlReady: h.Firecrawl != nil,
	})
}