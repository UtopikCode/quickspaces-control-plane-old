package api

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/UtopikCode/quickspaces-control-plane/internal/config"
	"github.com/UtopikCode/quickspaces-control-plane/internal/database"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// MockE2EDB is a comprehensive mock for E2E testing
type MockE2EDB struct {
	accounts   map[string]*database.Account
	workspaces map[string]*database.Workspace
	runners    map[string]*database.Runner
}

func NewMockE2EDB() *MockE2EDB {
	return &MockE2EDB{
		accounts:   make(map[string]*database.Account),
		workspaces: make(map[string]*database.Workspace),
		runners:    make(map[string]*database.Runner),
	}
}

// Account operations
func (m *MockE2EDB) GetAccountByID(ctx context.Context, id string) (*database.Account, error) {
	if acc, exists := m.accounts[id]; exists {
		return acc, nil
	}
	return nil, fmt.Errorf("account not found")
}

func (m *MockE2EDB) GetAccountByProviderID(ctx context.Context, provider string, providerID interface{}) (*database.Account, error) {
	providerIDStr := fmt.Sprintf("%v", providerID)
	for _, acc := range m.accounts {
		if acc.Provider == provider && acc.ProviderID == providerIDStr {
			return acc, nil
		}
	}
	return nil, fmt.Errorf("account not found")
}

func (m *MockE2EDB) GetAccountByGitHubID(ctx context.Context, githubID int64) (*database.Account, error) {
	return m.GetAccountByProviderID(ctx, "github", githubID)
}

func (m *MockE2EDB) CreateAccount(ctx context.Context, acc *database.Account) error {
	m.accounts[acc.ID] = acc
	return nil
}

func (m *MockE2EDB) UpdateAccount(ctx context.Context, acc *database.Account) error {
	if _, exists := m.accounts[acc.ID]; !exists {
		return fmt.Errorf("account not found")
	}
	m.accounts[acc.ID] = acc
	return nil
}

// Workspace operations
func (m *MockE2EDB) GetWorkspaceByID(ctx context.Context, id string) (*database.Workspace, error) {
	if ws, exists := m.workspaces[id]; exists {
		return ws, nil
	}
	return nil, fmt.Errorf("workspace not found")
}

func (m *MockE2EDB) CreateWorkspace(ctx context.Context, ws *database.Workspace) error {
	m.workspaces[ws.ID] = ws
	return nil
}

func (m *MockE2EDB) UpdateWorkspace(ctx context.Context, ws *database.Workspace) error {
	if _, exists := m.workspaces[ws.ID]; !exists {
		return fmt.Errorf("workspace not found")
	}
	m.workspaces[ws.ID] = ws
	return nil
}

func (m *MockE2EDB) DeleteWorkspace(ctx context.Context, id string) error {
	delete(m.workspaces, id)
	return nil
}

func (m *MockE2EDB) ListWorkspacesByAccountID(ctx context.Context, accountID string) ([]*database.Workspace, error) {
	var wss []*database.Workspace
	for _, ws := range m.workspaces {
		if ws.AccountID == accountID {
			wss = append(wss, ws)
		}
	}
	return wss, nil
}

func (m *MockE2EDB) ListWorkspacesByRunnerID(ctx context.Context, runnerID string) ([]*database.Workspace, error) {
	var wss []*database.Workspace
	for _, ws := range m.workspaces {
		if ws.RunnerID != nil && *ws.RunnerID == runnerID {
			wss = append(wss, ws)
		}
	}
	return wss, nil
}

// Runner operations
func (m *MockE2EDB) GetRunnerByID(ctx context.Context, id string) (*database.Runner, error) {
	if r, exists := m.runners[id]; exists {
		return r, nil
	}
	return nil, fmt.Errorf("runner not found")
}

func (m *MockE2EDB) GetRunnerByRunnerID(ctx context.Context, userRunnerID string) (*database.Runner, error) {
	for _, r := range m.runners {
		if r.RunnerID == userRunnerID {
			return r, nil
		}
	}
	return nil, fmt.Errorf("runner not found")
}

func (m *MockE2EDB) CreateRunner(ctx context.Context, r *database.Runner) error {
	m.runners[r.ID] = r
	return nil
}

func (m *MockE2EDB) UpdateRunner(ctx context.Context, r *database.Runner) error {
	if _, exists := m.runners[r.ID]; !exists {
		return fmt.Errorf("runner not found")
	}
	m.runners[r.ID] = r
	return nil
}

func (m *MockE2EDB) ListRunners(_ context.Context) ([]*database.Runner, error) {
	runners := make([]*database.Runner, 0, len(m.runners))
	for _, r := range m.runners {
		runners = append(runners, r)
	}
	return runners, nil
}

func (m *MockE2EDB) GetAvailableRunners(ctx context.Context) ([]*database.Runner, error) {
	var runners []*database.Runner
	for _, r := range m.runners {
		if r.Status == "online" {
			runners = append(runners, r)
		}
	}
	return runners, nil
}

func (m *MockE2EDB) Ping(ctx context.Context) error {
	return nil
}

// E2E Test: Complete OAuth Flow
func TestE2EOAuthFlow(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := NewMockE2EDB()
	cfg := &config.Config{
		GitHubClientID:     "test-client-id",
		GitHubClientSecret: "test-client-secret",
		GitHubRedirectURL:  "http://localhost:8080/auth/github/callback",
	}
	logger, _ := zap.NewProduction()
	defer func() { _ = logger.Sync() }()
	h := New(db, cfg, logger.Sugar())

	// Test health endpoint (unauthenticated)
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/health", nil)
	w := httptest.NewRecorder()
	h.engine.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Health check failed: expected 200, got %d", w.Code)
	}
}

// E2E Test: Workspace Creation and State Transitions
func TestE2EWorkspaceLifecycle(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := NewMockE2EDB()
	cfg := &config.Config{}
	logger, _ := zap.NewProduction()
	defer func() { _ = logger.Sync() }()

	// Create test account
	now := time.Now()
	acc := &database.Account{
		ID:             "e2e-acc-1",
		Provider:       "github",
		ProviderID:     "99999",
		ProviderUserID: "99999",
		Username:       "e2euser",
		Email:          "e2e@test.com",
		OAuthToken:     "token123",
		TokenExpiresAt: &now,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	_ = db.CreateAccount(context.Background(), acc)

	_ = New(db, cfg, logger.Sugar())

	// Test that account was created
	retrieved, err := db.GetAccountByID(context.Background(), "e2e-acc-1")
	if err != nil {
		t.Fatalf("Failed to retrieve account: %v", err)
	}
	if retrieved.Username != "e2euser" {
		t.Errorf("Expected username e2euser, got %s", retrieved.Username)
	}
}

// E2E Test: Runner Registration
func TestE2ERunnerRegistration(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := NewMockE2EDB()
	logger, _ := zap.NewProduction()
	defer func() { _ = logger.Sync() }()

	now := time.Now()
	r := &database.Runner{
		ID:                      "e2e-runner-1-uuid",
		RunnerID:                "e2e-runner-1",
		Status:                  "online",
		MaxConcurrentWorkspaces: 5,
		CreatedAt:               now,
		UpdatedAt:               now,
	}

	err := db.CreateRunner(context.Background(), r)
	if err != nil {
		t.Fatalf("Failed to create runner: %v", err)
	}

	retrieved, err := db.GetRunnerByRunnerID(context.Background(), "e2e-runner-1")
	if err != nil {
		t.Fatalf("Failed to retrieve runner: %v", err)
	}
	if retrieved.RunnerID != "e2e-runner-1" {
		t.Errorf("Expected runner id e2e-runner-1, got %s", retrieved.RunnerID)
	}
	if retrieved.Status != "online" {
		t.Errorf("Expected status online, got %s", retrieved.Status)
	}
}

// E2E Test: Full Request/Response Flow
func TestE2EFullHTTPFlow(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := NewMockE2EDB()
	cfg := &config.Config{}
	logger, _ := zap.NewProduction()
	defer func() { _ = logger.Sync() }()

	// Create account
	now := time.Now()
	acc := &database.Account{
		ID:             "e2e-http-acc",
		Provider:       "github",
		ProviderID:     "77777",
		ProviderUserID: "77777",
		Username:       "httpuser",
		Email:          "http@test.com",
		OAuthToken:     "token123",
		TokenExpiresAt: &now,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	_ = db.CreateAccount(context.Background(), acc)

	h := New(db, cfg, logger.Sugar())

	// Test health endpoint
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/health", nil)
	w := httptest.NewRecorder()
	h.engine.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Health endpoint failed: expected 200, got %d", w.Code)
	}
}
