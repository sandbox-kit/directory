package config

import "os"

func getEnvOrDefault(key string, defaultValue *string) *string {
	v := os.Getenv(key)
	if v == "" {
		return defaultValue
	}
	s := v
	return &s
}
