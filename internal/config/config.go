package config

import (
	"os"
)

// Config holds all configuration for the control plane.
type Config struct {
	// Database configuration
	DatabaseDSN string

	// GitHub OAuth configuration
	GitHubClientID     string
	GitHubClientSecret string
	GitHubRedirectURL  string

	// Control plane configuration
	Debug bool

	// HTTP server configuration
	Port string
}

// Load reads configuration from environment variables.
func Load() *Config {
	cfg := &Config{
		DatabaseDSN:        getEnv("DATABASE_DSN", "postgres://localhost/quickspaces?sslmode=disable"),
		GitHubClientID:     getEnv("GITHUB_CLIENT_ID", ""),
		GitHubClientSecret: getEnv("GITHUB_CLIENT_SECRET", ""),
		GitHubRedirectURL:  getEnv("GITHUB_REDIRECT_URL", "http://localhost:8080/auth/github/callback"),
		Debug:              getEnv("DEBUG", "false") == "true",
		Port:               getEnv("PORT", "8080"),
	}
	return cfg
}

func getEnv(key, defaultVal string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return defaultVal
}
