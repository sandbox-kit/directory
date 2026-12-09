package server

import (
	"log"
	"net/http"

	"apps/discovery/internal/schema"

	firecrawl "github.com/firecrawl/firecrawl/apps/go-sdk"
)

// firecrawlPlay runs a Firecrawl agent job using the sandbox discovery prompt and schema.
func (h *Handler) firecrawlPlay(w http.ResponseWriter, r *http.Request) {
	if h.Firecrawl == nil {
		writeJSON(w, http.StatusServiceUnavailable, errorResponse{Error: "firecrawl client not configured"})
		return
	}

	maxCredits := 1000

	status, err := h.Firecrawl.Agent(r.Context(), &firecrawl.AgentOptions{
		Prompt:     sandboxDiscoveryPrompt,
		Schema:     schema.SandboxDiscovery(),
		MaxCredits: &maxCredits,
	})
	if err != nil {
		writeJSON(w, http.StatusBadGateway, errorResponse{Error: err.Error()})
		return
	}

	if path, err := saveFirecrawlResult(status); err != nil {
		log.Printf("firecrawl result not saved: %v", err)
	} else {
		log.Printf("firecrawl result saved: %s", path)
	}

	writeJSON(w, http.StatusOK, status)
}