// Package config handles application configuration loading from environment variables.
package config

import (
	"os"
)

// Config holds all configuration for the control plane.
type Config struct {
	// Database configuration
	DatabaseDSN string

	// GitHub App configuration
	GitHubAppID            string
	GitHubAppPrivateKey    string // RSA private key for JWT signing
	GitHubAppWebhookSecret string
	// GitHub OAuth for user identity (used with GitHub Apps)
	GitHubClientID     string
	GitHubClientSecret string
	GitHubRedirectURL  string
	// GitLab OAuth configuration
	GitLabClientID     string
	GitLabClientSecret string
	GitLabRedirectURL  string
	GitLabBaseURL      string // e.g., "https://gitlab.com" or self-hosted instance

	// Azure DevOps OAuth configuration
	AzureClientID     string
	AzureClientSecret string
	AzureRedirectURL  string

	// Control plane configuration
	Debug bool

	// HTTP server configuration
	Port string
}

// Load reads configuration from environment variables.
func Load() *Config {
	cfg := &Config{
		DatabaseDSN: getEnv("DATABASE_DSN", "postgres://localhost/quickspaces?sslmode=disable"),

		// GitHub
		GitHubAppID:            getEnv("GITHUB_APP_ID", ""),
		GitHubAppPrivateKey:    getEnv("GITHUB_APP_PRIVATE_KEY", ""),
		GitHubAppWebhookSecret: getEnv("GITHUB_WEBHOOK_SECRET", ""), GitHubClientID: getEnv("GITHUB_CLIENT_ID", ""),
		GitHubClientSecret: getEnv("GITHUB_CLIENT_SECRET", ""),
		GitHubRedirectURL:  getEnv("GITHUB_REDIRECT_URL", "http://localhost:8080/api/v1/auth/github/callback"),
		// GitLab
		GitLabClientID:     getEnv("GITLAB_CLIENT_ID", ""),
		GitLabClientSecret: getEnv("GITLAB_CLIENT_SECRET", ""),
		GitLabRedirectURL:  getEnv("GITLAB_REDIRECT_URL", "http://localhost:8080/api/v1/auth/gitlab/callback"),
		GitLabBaseURL:      getEnv("GITLAB_BASE_URL", "https://gitlab.com"),

		// Azure DevOps
		AzureClientID:     getEnv("AZURE_CLIENT_ID", ""),
		AzureClientSecret: getEnv("AZURE_CLIENT_SECRET", ""),
		AzureRedirectURL:  getEnv("AZURE_REDIRECT_URL", "http://localhost:8080/api/v1/auth/azure/callback"),

		// General
		Debug: getEnv("DEBUG", "false") == "true",
		Port:  getEnv("PORT", "8080"),
	}
	return cfg
}

func getEnv(key, defaultVal string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return defaultVal
}
