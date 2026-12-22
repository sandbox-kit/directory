package config

import (
	"os"
	"strconv"
)

func getEnvOrDefault(key string, defaultValue *string) *string {
	v := os.Getenv(key)
	if v == "" {
		return defaultValue
	}
	s := v
	return &s
}

func getEnvIntOrDefault(key string, defaultValue *int) *int {
	v := os.Getenv(key)
	if v == "" {
		return defaultValue
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return defaultValue
	}
	return &n
}