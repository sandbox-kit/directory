package config

// Config holds discovery service settings from the environment.
type Config struct {
	ListenAddr      *string
	FirecrawlAPIKey *string
}

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	return &Config{
		ListenAddr:      getEnvOrDefault("DISCOVERY_PORT", nil),
		FirecrawlAPIKey: getEnvOrDefault("FIRECRAWL_API_KEY", nil),
	}, nil
}