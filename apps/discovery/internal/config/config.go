package config

// Config holds discovery service settings from the environment.
type Config struct {
	ListenAddr      *string
	FirecrawlAPIKey *string
	AgentMaxCredits *int
}

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	return &Config{
		ListenAddr:      getEnvOrDefault("DISCOVERY_PORT", nil),
		FirecrawlAPIKey: getEnvOrDefault("FIRECRAWL_API_KEY", nil),
		AgentMaxCredits: getEnvIntOrDefault("DISCOVERY_AGENT_MAX_CREDITS", intPtr(1000)),
	}, nil
}

func intPtr(n int) *int { return &n }