// Package config provides configuration loading for the application.
package config

import (
	"os"
)

// Config holds application configuration.
type Config struct {
	DatabaseURL string
	Port        string
}

// Load loads configuration from environment variables.
// Uses sensible defaults for local development.
func Load() *Config {
	return &Config{
		DatabaseURL: getEnv("DATABASE_URL", "postgres://todo:todo@localhost:5432/todoapp?sslmode=disable"),
		Port:        getEnv("PORT", "8080"),
	}
}

// getEnv returns the environment variable value or a default.
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

