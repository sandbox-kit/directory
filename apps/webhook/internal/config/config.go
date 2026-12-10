package config

// Config holds webhook service settings from the environment.
type Config struct {
	ListenAddr *string
}

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	return &Config{
		ListenAddr: getEnvOrDefault("WEBHOOK_PORT", nil),
	}, nil
}