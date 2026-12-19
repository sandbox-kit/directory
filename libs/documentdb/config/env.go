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

func getEnvBoolOrDefault(key string, defaultValue bool) *bool {
	v := os.Getenv(key)
	if v == "" {
		b := defaultValue
		return &b
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		b = defaultValue
		return &b
	}
	return &b
}
