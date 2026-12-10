package server

import (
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
	mux.HandleFunc("GET /firecrawl/play", h.firecrawlPlay)
	return mux
}

type healthResponse struct {
	Status         string `json:"status"`
	Service        string `json:"service"`
	FirecrawlReady bool   `json:"firecrawl_ready"`
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{
		Status:         "ok",
		Service:        "discovery",
		FirecrawlReady: h.Firecrawl != nil,
	})
}