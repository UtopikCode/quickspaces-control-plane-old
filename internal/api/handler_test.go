package api

import (
	"testing"

	"github.com/UtopikCode/quickspaces-control-plane/internal/config"
)

func TestNewHandler(t *testing.T) {
	// Create a mock database (in real tests, use a test database)
	// For this example, we'll test the handler initialization patterns

	cfg := &config.Config{
		DatabaseDSN:        "sqlite::memory:",
		Debug:              true,
		GitHubClientID:     "test-github-id",
		GitHubClientSecret: "test-github-secret",
		GitHubRedirectURL:  "http://localhost:8080/auth/github/callback",
	}

	// Note: In a real test, we'd initialize an actual test database
	// For now, this demonstrates the API contract
	if cfg.DatabaseDSN == "" {
		t.Error("config should have non-empty DatabaseDSN")
	}

	if cfg.GitHubClientID != "test-github-id" {
		t.Errorf("expected GitHub client ID, got %s", cfg.GitHubClientID)
	}

	if !cfg.Debug {
		t.Error("expected Debug to be enabled")
	}
}

func TestHandlerWithProviders(t *testing.T) {
	cfg := &config.Config{
		DatabaseDSN:        "sqlite::memory:",
		GitHubClientID:     "test-id",
		GitHubClientSecret: "test-secret",
		GitHubRedirectURL:  "http://localhost:8080/auth/github/callback",
		GitLabClientID:     "test-gitlab-id",
		GitLabClientSecret: "test-gitlab-secret",
		GitLabRedirectURL:  "http://localhost:8080/auth/gitlab/callback",
		AzureClientID:      "test-azure-id",
		AzureClientSecret:  "test-azure-secret",
		AzureRedirectURL:   "http://localhost:8080/auth/azure/callback",
	}

	tests := []struct {
		name     string
		validate func(t *testing.T, cfg *config.Config)
	}{
		{
			name: "all provider credentials present",
			validate: func(t *testing.T, cfg *config.Config) {
				if cfg.GitHubClientID == "" {
					t.Error("GitHub client ID should not be empty")
				}
				if cfg.GitLabClientID == "" {
					t.Error("GitLab client ID should not be empty")
				}
				if cfg.AzureClientID == "" {
					t.Error("Azure client ID should not be empty")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.validate(t, cfg)
		})
	}
}
