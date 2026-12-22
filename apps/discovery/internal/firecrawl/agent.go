package firecrawl

import (
	"context"

	"apps/discovery/internal/config"
	"apps/discovery/internal/prompt"

	fc "github.com/firecrawl/firecrawl/apps/go-sdk"
)

// StartAgent launches an async Firecrawl agent job with the sandbox discovery prompt.
func StartAgent(ctx context.Context, client *fc.Client, cfg *config.Config) (*fc.AgentResponse, error) {
	if client == nil {
		return nil, ErrNotConfigured
	}
	credits := 1000
	if cfg != nil && cfg.AgentMaxCredits != nil {
		credits = *cfg.AgentMaxCredits
	}
	return client.StartAgent(ctx, &fc.AgentOptions{
		Prompt:     prompt.SandboxDiscovery(),
		MaxCredits: &credits,
	})
}