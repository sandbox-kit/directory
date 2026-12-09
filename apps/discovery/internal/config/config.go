package config

import (
	"os"
)

const DefaultListenAddr = ":8082"

// Config holds discovery service settings from the environment.
type Config struct {
	ListenAddr      *string
	FirecrawlAPIKey *string
}

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	return &Config{
		ListenAddr:      getEnvOrDefault("PORT", nil),
		FirecrawlAPIKey: getEnvOrDefault("FIRECRAWL_API_KEY", nil),
	}, nil
}

// HTTPListenAddr returns the bind address, using DefaultListenAddr when PORT is unset.
func (c *Config) HTTPListenAddr() string {
	if c.ListenAddr == nil {
		return DefaultListenAddr
	}
	return *c.ListenAddr
}

func getEnvOrDefault(key string, defaultValue *string) *string {
	v := os.Getenv(key)
	if v == "" {
		return defaultValue
	}
	s := v
	return &s
}