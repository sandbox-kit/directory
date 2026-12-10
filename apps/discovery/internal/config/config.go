package config

// Config holds discovery service settings from the environment.
type Config struct {
	FirecrawlAPIKey *string
}

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	return &Config{
		FirecrawlAPIKey: getEnvOrDefault("FIRECRAWL_API_KEY", nil),
	}, nil
}