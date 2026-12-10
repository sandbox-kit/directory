package server

import (
	"net/http"

	"apps/discovery/internal/schema"

	firecrawl "github.com/firecrawl/firecrawl/apps/go-sdk"
)

// firecrawlPlay starts a Firecrawl agent job using the sandbox discovery prompt and schema.
func (h *Handler) firecrawlPlay(w http.ResponseWriter, r *http.Request) {
	if h.Firecrawl == nil {
		writeJSON(w, http.StatusServiceUnavailable, errorResponse{Error: "firecrawl client not configured"})
		return
	}

	maxCredits := 1000

	resp, err := h.Firecrawl.StartAgent(r.Context(), &firecrawl.AgentOptions{
		Prompt:     sandboxDiscoveryPrompt,
		Schema:     schema.SandboxDiscovery(),
		MaxCredits: &maxCredits,
	})
	if err != nil {
		writeJSON(w, http.StatusBadGateway, errorResponse{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, resp)
}