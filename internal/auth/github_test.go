package auth

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"testing"

	"github.com/UtopikCode/quickspaces-control-plane/internal/database"
)

// MockDB is a mock implementation of database.DB for testing
type MockDB struct {
	accounts map[string]*database.Account
}

func NewMockDB() *MockDB {
	return &MockDB{
		accounts: make(map[string]*database.Account),
	}
}

func (m *MockDB) GetAccountByID(_ context.Context, accountID string) (*database.Account, error) {
	if acc, exists := m.accounts[accountID]; exists {
		return acc, nil
	}
	return nil, fmt.Errorf("account not found")
}

func (m *MockDB) GetAccountByProviderID(_ context.Context, provider string, providerID interface{}) (*database.Account, error) {
	providerIDStr := fmt.Sprintf("%v", providerID)
	for _, acc := range m.accounts {
		if acc.Provider == provider && acc.ProviderID == providerIDStr {
			return acc, nil
		}
	}
	return nil, fmt.Errorf("account not found")
}

func (m *MockDB) GetAccountByGitHubID(ctx context.Context, githubID int64) (*database.Account, error) {
	return m.GetAccountByProviderID(ctx, "github", githubID)
}

func (m *MockDB) CreateAccount(_ context.Context, acc *database.Account) error {
	m.accounts[acc.ID] = acc
	return nil
}

func (m *MockDB) UpdateAccount(_ context.Context, acc *database.Account) error {
	if _, exists := m.accounts[acc.ID]; !exists {
		return fmt.Errorf("account not found")
	}
	m.accounts[acc.ID] = acc
	return nil
}

// Workspace operations
func (m *MockDB) GetWorkspaceByID(_ context.Context, _ string) (*database.Workspace, error) {
	return nil, sql.ErrNoRows
}
func (m *MockDB) CreateWorkspace(_ context.Context, ws *database.Workspace) error { return nil }
func (m *MockDB) UpdateWorkspace(ctx context.Context, ws *database.Workspace) error { return nil }
func (m *MockDB) DeleteWorkspace(ctx context.Context, id string) error              { return nil }
func (m *MockDB) ListWorkspacesByAccountID(_ context.Context, _ string) ([]*database.Workspace, error) {
	return nil, sql.ErrNoRows
}
func (m *MockDB) ListWorkspacesByRunnerID(_ context.Context, _ string) ([]*database.Workspace, error) {
	return nil, sql.ErrNoRows
}

// Runner operations
func (m *MockDB) GetRunnerByID(_ context.Context, _ string) (*database.Runner, error) {
	return nil, sql.ErrNoRows
}
func (m *MockDB) GetRunnerByRunnerID(_ context.Context, _ string) (*database.Runner, error) {
	return nil, sql.ErrNoRows
}
func (m *MockDB) CreateRunner(ctx context.Context, r *database.Runner) error  { return nil }
func (m *MockDB) UpdateRunner(ctx context.Context, r *database.Runner) error  { return nil }
func (m *MockDB) ListRunners(ctx context.Context) ([]*database.Runner, error) { return nil, nil }
func (m *MockDB) GetAvailableRunners(ctx context.Context) ([]*database.Runner, error) {
	return nil, nil
}

func (m *MockDB) Ping(ctx context.Context) error { return nil }

func TestGitHubOAuthProviderCreation(t *testing.T) {
	db := NewMockDB()
	provider := NewGitHubOAuthProvider(
		"test-client-id",
		"test-client-secret",
		"http://localhost:8080/auth/github/callback",
		db,
	)

	if provider == nil {
		t.Fatal("Expected provider to be created")
	}
	if provider.clientID != "test-client-id" {
		t.Errorf("Expected clientID test-client-id, got %s", provider.clientID)
	}
	if provider.clientSecret != "test-client-secret" {
		t.Errorf("Expected clientSecret test-client-secret, got %s", provider.clientSecret)
	}
	if provider.redirectURL != "http://localhost:8080/auth/github/callback" {
		t.Errorf("Expected redirectURL to match")
	}
}

func TestGetAuthURL(t *testing.T) {
	db := NewMockDB()
	provider := NewGitHubOAuthProvider(
		"test-client-id",
		"test-client-secret",
		"http://localhost:8080/auth/github/callback",
		db,
	)

	state := "test-state-123"
	url := provider.GetAuthURL(state)

	if !strings.Contains(url, "client_id=test-client-id") {
		t.Errorf("Expected URL to contain client_id")
	}
	if !strings.Contains(url, fmt.Sprintf("state=%s", state)) {
		t.Errorf("Expected URL to contain state")
	}
	if !strings.Contains(url, "scope=") {
		t.Errorf("Expected URL to contain scope")
	}
}

func TestProviderStoreScopes(t *testing.T) {
	db := NewMockDB()
	provider := NewGitHubOAuthProvider(
		"client-id",
		"client-secret",
		"http://localhost:8080/callback",
		db,
	)

	// Verify scopes are configured
	if len(provider.config.Scopes) == 0 {
		t.Errorf("Expected scopes to be configured")
	}

	expectedScopes := []string{"user:email", "read:user"}
	for _, expectedScope := range expectedScopes {
		found := false
		for _, scope := range provider.config.Scopes {
			if scope == expectedScope {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected scope %s to be configured", expectedScope)
		}
	}
}
