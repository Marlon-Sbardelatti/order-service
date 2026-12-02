package config

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string
	Port        string
}

func LoadConfig() (*Config, error) {
	logger := slog.Default()
	if err := godotenv.Load(); err != nil {
		logger.Warn("Could not load .env file", "error", err)
	}

	databaseUrl, err := getRequiredEnv("DATABASE_URL")
	if err != nil {
		return nil, err
	}
	port := getEnv("PORT", "3002")

	return &Config{
		DatabaseURL: databaseUrl,
		Port:        port,
	}, nil

}

func getEnv(key, fallback string) string {
	value, exists := os.LookupEnv(key)
	if !exists {
		return fallback
	}

	return value
}

func getRequiredEnv(key string) (string, error) {
	value, exists := os.LookupEnv(key)
	if !exists || value == "" {
		return "", fmt.Errorf("required environment variable %q is not set", key)
	}

	return value, nil
}
