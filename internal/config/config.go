package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port             string
	Region           string
	DynamoDBEndpoint string
	RandomSeed       *int64
}

// Load reads the application's configuration from the environment.
func Load() Config {
	cfg := Config{
		Port:             getEnv("PORT", "8080"),
		Region:           getEnv("AWS_REGION", "us-east-1"),
		DynamoDBEndpoint: os.Getenv("DYNAMODB_ENDPOINT"),
	}
	if seed, err := strconv.ParseInt(os.Getenv("RANDOM_SEED"), 10, 64); err == nil {
		cfg.RandomSeed = &seed
	}
	return cfg
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
