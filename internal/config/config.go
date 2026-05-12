package config

import (
	"errors"
	"fmt"
	"os"
)

type Config struct {
	ServerPort            string
	DatabaseURL           string
	JwtSigningKey         string
	JwtIssuer             string
	JwtAudience           string
	RunnerApiBaseURL      string
	RunnerApiServiceToken string
	OAuthClientID         string
	OAuthClientSecret     string
	Environment           string
}

func LoadConfig() (*Config, error) {
	cfg := &Config{
		ServerPort:            getEnv("APP_PORT", "8080"),
		DatabaseURL:           getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/quickspaces?sslmode=disable"),
		JwtSigningKey:         os.Getenv("JWT_SIGNING_KEY"),
		JwtIssuer:             os.Getenv("JWT_ISSUER"),
		JwtAudience:           os.Getenv("JWT_AUDIENCE"),
		RunnerApiBaseURL:      os.Getenv("RUNNER_API_BASE_URL"),
		RunnerApiServiceToken: os.Getenv("RUNNER_API_SERVICE_TOKEN"),
		OAuthClientID:         os.Getenv("OAUTH_CLIENT_ID"),
		OAuthClientSecret:     os.Getenv("OAUTH_CLIENT_SECRET"),
		Environment:           getEnv("APP_ENV", "development"),
	}

	if cfg.ServerPort == "" {
		return nil, errors.New("APP_PORT must be configured")
	}

	if cfg.DatabaseURL == "" {
		return nil, errors.New("DATABASE_URL must be configured")
	}

	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
