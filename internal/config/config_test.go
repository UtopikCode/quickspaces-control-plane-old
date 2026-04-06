package config

import (
	"os"
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	githubClientID := strings.Join([]string{"test", "github", "id"}, "-")
	githubClientSecret := strings.Join([]string{"test", "github", "secret"}, "-")
	gitlabClientID := strings.Join([]string{"test", "gitlab", "id"}, "-")
	gitlabClientSecret := strings.Join([]string{"test", "gitlab", "secret"}, "-")
	azureClientID := strings.Join([]string{"test", "azure", "id"}, "-")
	azureClientSecret := strings.Join([]string{"test", "azure", "secret"}, "-")

	tests := []struct {
		name     string
		envVars  map[string]string
		validate func(t *testing.T, cfg *Config)
	}{
		{
			name: "default configuration",
			envVars: map[string]string{
				"DATABASE_DSN":         "",
				"GITHUB_CLIENT_ID":     "",
				"GITHUB_CLIENT_SECRET": "",
				"GITLAB_CLIENT_ID":     "",
				"GITLAB_CLIENT_SECRET": "",
				"AZURE_CLIENT_ID":      "",
				"AZURE_CLIENT_SECRET":  "",
				"DEBUG":                "",
			},
			validate: validateDefaultConfig,
		},
		{
			name: "custom environment variables",
			envVars: map[string]string{
				"DATABASE_DSN":         "postgres://custom@host:5432/db?sslmode=require",
				"GITHUB_CLIENT_ID":     githubClientID,
				"GITHUB_CLIENT_SECRET": githubClientSecret,
				"GITHUB_REDIRECT_URL":  "https://example.com/auth/github",
				"GITLAB_CLIENT_ID":     gitlabClientID,
				"GITLAB_CLIENT_SECRET": gitlabClientSecret,
				"GITLAB_REDIRECT_URL":  "https://example.com/auth/gitlab",
				"GITLAB_BASE_URL":      "https://gitlab.custom.com",
				"AZURE_CLIENT_ID":      azureClientID,
				"AZURE_CLIENT_SECRET":  azureClientSecret,
				"AZURE_REDIRECT_URL":   "https://example.com/auth/azure",
				"PORT":                 "9000",
				"DEBUG":                "true",
			},
			validate: validateCustomConfig,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			undo := setEnvVars(t, tt.envVars)
			defer undo()

			cfg := Load()
			tt.validate(t, cfg)
		})
	}
}

func validateDefaultConfig(t *testing.T, cfg *Config) {
	t.Helper()
	if cfg.DatabaseDSN != "postgres://localhost/quickspaces?sslmode=disable" {
		t.Errorf("expected default DatabaseDSN, got %s", cfg.DatabaseDSN)
	}
	if cfg.Port != "8080" {
		t.Errorf("expected default port 8080, got %s", cfg.Port)
	}
	if cfg.Debug {
		t.Error("expected Debug to be false by default")
	}
}

func validateCustomConfig(t *testing.T, cfg *Config) {
	t.Helper()
	if cfg.DatabaseDSN != "postgres://custom@host:5432/db?sslmode=require" {
		t.Errorf("got %s", cfg.DatabaseDSN)
	}
	if cfg.GitHubClientID != strings.Join([]string{"test", "github", "id"}, "-") {
		t.Errorf("got %s", cfg.GitHubClientID)
	}
	if cfg.GitHubClientSecret != strings.Join([]string{"test", "github", "secret"}, "-") {
		t.Errorf("got %s", cfg.GitHubClientSecret)
	}
	if cfg.GitHubRedirectURL != "https://example.com/auth/github" {
		t.Errorf("got %s", cfg.GitHubRedirectURL)
	}
	if cfg.GitLabClientID != strings.Join([]string{"test", "gitlab", "id"}, "-") {
		t.Errorf("got %s", cfg.GitLabClientID)
	}
	if cfg.GitLabClientSecret != strings.Join([]string{"test", "gitlab", "secret"}, "-") {
		t.Errorf("got %s", cfg.GitLabClientSecret)
	}
	if cfg.GitLabRedirectURL != "https://example.com/auth/gitlab" {
		t.Errorf("got %s", cfg.GitLabRedirectURL)
	}
	if cfg.GitLabBaseURL != "https://gitlab.custom.com" {
		t.Errorf("got %s", cfg.GitLabBaseURL)
	}
	if cfg.AzureClientID != strings.Join([]string{"test", "azure", "id"}, "-") {
		t.Errorf("got %s", cfg.AzureClientID)
	}
	if cfg.AzureClientSecret != strings.Join([]string{"test", "azure", "secret"}, "-") {
		t.Errorf("got %s", cfg.AzureClientSecret)
	}
	if cfg.AzureRedirectURL != "https://example.com/auth/azure" {
		t.Errorf("got %s", cfg.AzureRedirectURL)
	}
	if cfg.Port != "9000" {
		t.Errorf("got %s", cfg.Port)
	}
	if !cfg.Debug {
		t.Error("expected Debug to be true")
	}
}

func setEnvVars(t *testing.T, envVars map[string]string) func() {
	t.Helper()
	oldEnv := make(map[string]string)
	for key := range envVars {
		if val, ok := os.LookupEnv(key); ok {
			oldEnv[key] = val
		}
	}

	for key, val := range envVars {
		var err error
		if val == "" {
			err = os.Unsetenv(key)
		} else {
			err = os.Setenv(key, val)
		}
		if err != nil {
			t.Fatalf("failed to set env %s: %v", key, err)
		}
	}

	return func() {
		for key := range envVars {
			if err := os.Unsetenv(key); err != nil {
				t.Fatalf("failed to unset env %s: %v", key, err)
			}
		}
		for key, val := range oldEnv {
			if err := os.Setenv(key, val); err != nil {
				t.Fatalf("failed to restore env %s: %v", key, err)
			}
		}
	}
}

func TestGetEnv(t *testing.T) {
	tests := []struct {
		name       string
		key        string
		defaultVal string
		setVal     string
		expected   string
	}{
		{
			name:       "return environment variable value",
			key:        "TEST_VAR_EXISTING",
			defaultVal: "default",
			setVal:     "custom",
			expected:   "custom",
		},
		{
			name:       "return default value when not set",
			key:        "TEST_VAR_NOT_EXISTING",
			defaultVal: "default",
			setVal:     "",
			expected:   "default",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setVal != "" {
				if err := os.Setenv(tt.key, tt.setVal); err != nil {
					t.Fatalf("failed to set env %s: %v", tt.key, err)
				}
				defer func() {
					if err := os.Unsetenv(tt.key); err != nil {
						t.Fatalf("failed to unset env %s: %v", tt.key, err)
					}
				}()
			} else {
				if err := os.Unsetenv(tt.key); err != nil {
					t.Fatalf("failed to unset env %s: %v", tt.key, err)
				}
			}

			result := getEnv(tt.key, tt.defaultVal)
			if result != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, result)
			}
		})
	}
}
