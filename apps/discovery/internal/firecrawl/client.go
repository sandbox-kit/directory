package firecrawl

import (
	"errors"

	"apps/discovery/internal/config"

	fc "github.com/firecrawl/firecrawl/apps/go-sdk"
	"github.com/firecrawl/firecrawl/apps/go-sdk/option"
)

// NewClient returns a Firecrawl client when FIRECRAWL_API_KEY is set.
func NewClient(cfg *config.Config) (*fc.Client, error) {
	if cfg == nil || cfg.FirecrawlAPIKey == nil || *cfg.FirecrawlAPIKey == "" {
		return nil, nil
	}
	return fc.NewClient(option.WithAPIKey(*cfg.FirecrawlAPIKey))
}

// ErrNotConfigured is returned when Firecrawl was not configured at startup.
var ErrNotConfigured = errors.New("firecrawl is not configured")