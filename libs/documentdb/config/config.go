package config

// Config holds connection parameters. Pointer fields are nil when not provided.
type Config struct {
	Host             *string
	Port             *int
	Username         *string
	Password         *string
	Database         *string
	AuthSource       *string
	ReplicaSet       *string
	RetryWrites      *bool
	DirectConnection *bool
}

// Load reads docdb connection settings from the environment.
func Load() (*Config, error) {
	return &Config{
		Host:             getEnvOrDefault("MONGODB_HOST", nil),
		Port:             getEnvIntOrDefault("MONGODB_PORT", nil),
		Username:         getEnvOrDefault("MONGODB_USERNAME", nil),
		Password:         getEnvOrDefault("MONGODB_PASSWORD", nil),
		Database:         getEnvOrDefault("MONGODB_DATABASE", nil),
		AuthSource:       getEnvOrDefault("MONGODB_AUTH_SOURCE", nil),
		ReplicaSet:       getEnvOrDefault("MONGODB_REPLICA_SET", nil),
		RetryWrites:      getEnvBoolOrDefault("MONGODB_RETRY_WRITES", false),
		DirectConnection: getEnvBoolOrDefault("MONGODB_DIRECT_CONNECTION", false),
	}, nil
}
