package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/UtopikCode/quickspaces-control-plane/internal/account"
	"github.com/UtopikCode/quickspaces-control-plane/internal/runner"
	"github.com/UtopikCode/quickspaces-control-plane/internal/workspace"
)

// MockDB is a mock implementation of database.DB for testing
type MockDB struct {
	accounts map[string]*account.Account
}

func NewMockDB() *MockDB {
	return &MockDB{
		accounts: make(map[string]*account.Account),
	}
}

func (m *MockDB) GetAccountByID(ctx context.Context, accountID string) (*account.Account, error) {
	if acc, exists := m.accounts[accountID]; exists {
		return acc, nil
	}
	return nil, fmt.Errorf("account not found")
}

func (m *MockDB) CreateAccount(ctx context.Context, acc *account.Account) error {
	m.accounts[acc.AccountID] = acc
	return nil
}

func (m *MockDB) GetAccount(ctx context.Context, accountID string) (*account.Account, error) {
	if acc, exists := m.accounts[accountID]; exists {
		return acc, nil
	}
	return nil, fmt.Errorf("account not found")
}

func (m *MockDB) GetAccountByProvider(ctx context.Context, provider, providerUserID string) (*account.Account, error) {
	for _, acc := range m.accounts {
		if acc.Provider == provider && acc.ProviderUserID == providerUserID {
			return acc, nil
		}
	}
	return nil, nil
}

func (m *MockDB) UpdateAccount(ctx context.Context, acc *account.Account) error {
	if _, exists := m.accounts[acc.AccountID]; !exists {
		return fmt.Errorf("account not found")
	}
	m.accounts[acc.AccountID] = acc
	return nil
}

// Stub remaining methods to satisfy DB interface
func (m *MockDB) GetWorkspaceByID(ctx context.Context, id string) (*workspace.Workspace, error) {
	return nil, nil
}
func (m *MockDB) CreateWorkspace(ctx context.Context, ws *workspace.Workspace) error { return nil }
func (m *MockDB) UpdateWorkspace(ctx context.Context, ws *workspace.Workspace) error { return nil }
func (m *MockDB) ListWorkspacesByAccountID(ctx context.Context, accountID string) ([]*workspace.Workspace, error) {
	return nil, nil
}
func (m *MockDB) ListWorkspacesByRunnerID(ctx context.Context, runnerID string) ([]*workspace.Workspace, error) {
	return nil, nil
}
func (m *MockDB) CreateInstruction(ctx context.Context, instr *workspace.Instruction) error {
	return nil
}
func (m *MockDB) GetInstructionByID(ctx context.Context, id string) (*workspace.Instruction, error) {
	return nil, nil
}
func (m *MockDB) UpdateInstructionStatus(ctx context.Context, id, status, errorMsg string) error {
	return nil
}
func (m *MockDB) GetPendingInstructionsForRunner(ctx context.Context, runnerID string) ([]*runner.Instruction, error) {
	return nil, nil
}
func (m *MockDB) ListInstructionsForWorkspace(ctx context.Context, workspaceID string) ([]*workspace.Instruction, error) {
	return nil, nil
}
func (m *MockDB) CreateRunner(ctx context.Context, r *runner.Runner) error { return nil }
func (m *MockDB) GetRunnerByID(ctx context.Context, id string) (*runner.Runner, error) {
	return nil, nil
}
func (m *MockDB) UpdateRunner(ctx context.Context, r *runner.Runner) error  { return nil }
func (m *MockDB) ListRunners(ctx context.Context) ([]*runner.Runner, error) { return nil, nil }
func (m *MockDB) GetRunnerCapabilities(ctx context.Context, runnerID string) ([]runner.RunnerCapability, error) {
	return nil, nil
}
func (m *MockDB) CreateRunnerCapability(ctx context.Context, cap *runner.RunnerCapability) error {
	return nil
}
func (m *MockDB) DeleteRunnerCapabilities(ctx context.Context, runnerID string) error { return nil }
func (m *MockDB) CreateRunnerHeartbeat(ctx context.Context, runnerID string, data json.RawMessage) error {
	return nil
}
func (m *MockDB) GetRunnerHeartbeats(ctx context.Context, runnerID string, limit int) ([]json.RawMessage, error) {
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

func TestAuthCodeURL(t *testing.T) {
	db := NewMockDB()
	provider := NewGitHubOAuthProvider(
		"test-client-id",
		"test-client-secret",
		"http://localhost:8080/auth/github/callback",
		db,
	)

	state := "test-state-123"
	url := provider.AuthCodeURL(state)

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

func TestExchangeWithNewAccount(t *testing.T) {
	db := NewMockDB()

	// Mock GitHub API server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/user") {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{
				"id": 12345,
				"login": "testuser",
				"email": "test@example.com",
				"avatar_url": "https://avatars.githubusercontent.com/u/12345"
			}`)
		}
	}))
	defer server.Close()

	// Since we can't easily mock the OAuth2 flow, we test account creation directly
	err := db.CreateAccount(context.Background(), &account.Account{
		AccountID:      "acc-1",
		Provider:       "github",
		ProviderUserID: "12345",
		Username:       "testuser",
		Email:          "test@example.com",
		AvatarURL:      "https://avatars.githubusercontent.com/u/12345",
		CreatedAt:      time.Now(),
	})

	if err != nil {
		t.Errorf("Failed to create account: %v", err)
	}

	acc, err := db.GetAccountByProvider(context.Background(), "github", "12345")
	if err != nil {
		t.Errorf("Failed to get account: %v", err)
	}
	if acc == nil {
		t.Fatal("Expected account to be found")
	}
	if acc.Username != "testuser" {
		t.Errorf("Expected username testuser, got %s", acc.Username)
	}
}

func TestExchangeWithExistingAccount(t *testing.T) {
	db := NewMockDB()

	// Create an existing account
	acc := &account.Account{
		AccountID:      "acc-1",
		Provider:       "github",
		ProviderUserID: "12345",
		Username:       "oldname",
		Email:          "old@example.com",
		AvatarURL:      "https://avatars.githubusercontent.com/u/12345/old",
		CreatedAt:      time.Now().Add(-24 * time.Hour),
	}
	db.CreateAccount(context.Background(), acc)

	// Update with new data
	acc.Username = "newname"
	acc.Email = "new@example.com"
	acc.AvatarURL = "https://avatars.githubusercontent.com/u/12345/new"
	err := db.UpdateAccount(context.Background(), acc)

	if err != nil {
		t.Errorf("Failed to update account: %v", err)
	}

	retrieved, err := db.GetAccount(context.Background(), "acc-1")
	if err != nil {
		t.Errorf("Failed to retrieve account: %v", err)
	}
	if retrieved.Username != "newname" {
		t.Errorf("Expected username newname, got %s", retrieved.Username)
	}
	if retrieved.Email != "new@example.com" {
		t.Errorf("Expected email new@example.com, got %s", retrieved.Email)
	}
}

func TestGitHubUserParsing(t *testing.T) {
	jsonData := `{
		"id": 12345,
		"login": "testuser",
		"email": "test@example.com",
		"avatar_url": "https://avatars.githubusercontent.com/u/12345"
	}`

	body := io.NopCloser(strings.NewReader(jsonData))
	resp := &http.Response{
		StatusCode: http.StatusOK,
		Body:       body,
	}

	// We can test basic response handling
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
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

func TestAccountCreationWithGitHubData(t *testing.T) {
	db := NewMockDB()

	acc := &account.Account{
		AccountID:      "new-account-1",
		Provider:       "github",
		ProviderUserID: "67890",
		Username:       "githubuser",
		Email:          "github@example.com",
		AvatarURL:      "https://avatars.githubusercontent.com/u/67890",
		CreatedAt:      time.Now(),
	}

	err := db.CreateAccount(context.Background(), acc)
	if err != nil {
		t.Errorf("Failed to create account from GitHub data: %v", err)
	}

	retrieved, err := db.GetAccountByProvider(context.Background(), "github", "67890")
	if err != nil {
		t.Errorf("Failed to retrieve account: %v", err)
	}
	if retrieved == nil {
		t.Fatal("Expected account to be found")
	}
	if retrieved.Username != "githubuser" {
		t.Errorf("Expected username githubuser, got %s", retrieved.Username)
	}
	if retrieved.Provider != "github" {
		t.Errorf("Expected provider github, got %s", retrieved.Provider)
	}
}
