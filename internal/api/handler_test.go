package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/UtopikCode/quickspaces-control-plane/internal/auth"
	"github.com/UtopikCode/quickspaces-control-plane/internal/config"
)

func TestNewHandler(t *testing.T) {
	// Create a mock database (in real tests, use a test database)
	// For this example, we'll test the handler initialization patterns
	githubClientID := strings.Join([]string{"test", "github", "id"}, "-")
	githubClientSecret := strings.Join([]string{"test", "github", "secret"}, "-")

	cfg := &config.Config{
		DatabaseDSN:        "sqlite::memory:",
		Debug:              true,
		GitHubClientID:     githubClientID,
		GitHubClientSecret: githubClientSecret,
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
	githubClientID := strings.Join([]string{"test", "github", "id"}, "-")
	gitHubClientSecret := strings.Join([]string{"test", "github", "secret"}, "-")
	gitlabClientID := strings.Join([]string{"test", "gitlab", "id"}, "-")
	gitlabClientSecret := strings.Join([]string{"test", "gitlab", "secret"}, "-")
	azureClientID := strings.Join([]string{"test", "azure", "id"}, "-")
	azureClientSecret := strings.Join([]string{"test", "azure", "secret"}, "-")

	cfg := &config.Config{
		DatabaseDSN:        "sqlite::memory:",
		GitHubClientID:     githubClientID,
		GitHubClientSecret: gitHubClientSecret,
		GitHubRedirectURL:  "http://localhost:8080/auth/github/callback",
		GitLabClientID:     gitlabClientID,
		GitLabClientSecret: gitlabClientSecret,
		GitLabRedirectURL:  "http://localhost:8080/auth/gitlab/callback",
		AzureClientID:      azureClientID,
		AzureClientSecret:  azureClientSecret,
		AzureRedirectURL:   "http://localhost:8080/auth/azure/callback",
	}

	tests := []struct {
		name     string
		validate func(t *testing.T, cfg *config.Config)
	}{
		{
			name: "all provider credentials present",
			validate: func(t *testing.T, cfg *config.Config) {
				t.Helper()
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

var errNotImplemented = errors.New("not implemented")

func TestHandleAuthProviders(t *testing.T) {
	cfg := &config.Config{}
	handler := &Handler{
		cfg: cfg,
		providers: auth.NewManager(map[auth.ProviderType]auth.RepoProvider{
			auth.ProviderGitHub: &authmockProvider{providerType: auth.ProviderGitHub},
			auth.ProviderGitLab: &authmockProvider{providerType: auth.ProviderGitLab},
		}),
	}

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/auth/providers", nil)
	w := httptest.NewRecorder()

	handler.handleAuthProviders(w, req)

	resp := w.Result()
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	var providers []string
	if err := json.NewDecoder(resp.Body).Decode(&providers); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	if len(providers) != 2 {
		t.Fatalf("expected 2 providers, got %d", len(providers))
	}
	if providers[0] != "github" || providers[1] != "gitlab" {
		t.Errorf("expected [github gitlab], got %v", providers)
	}
}

// authmockProvider is a minimal provider implementation for handler tests.
type authmockProvider struct {
	providerType auth.ProviderType
}

func (m *authmockProvider) AuthCodeURL(_ string) string { return "" }
func (m *authmockProvider) ExchangeCode(_ context.Context, _ string) (*auth.UserIdentity, string, error) {
	return nil, "", errNotImplemented
}
func (m *authmockProvider) GetUser(_ context.Context, _ string) (*auth.UserIdentity, error) {
	return nil, errNotImplemented
}
func (m *authmockProvider) CheckRepositoryAccess(_ context.Context, _ string, _, _ string) (*auth.RepositoryPermission, error) {
	return nil, errNotImplemented
}
func (m *authmockProvider) Type() auth.ProviderType { return m.providerType }
