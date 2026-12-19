package config

// Config holds api service settings from the environment.
type Config struct {
	ListenAddr *string
}

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	return &Config{
		ListenAddr: getEnvOrDefault("API_PORT", nil),
	}, nil
}
