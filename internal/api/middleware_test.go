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

// MockDB for testing
type MockTestDB struct {
	accounts   map[string]*database.Account
	workspaces map[string]*database.Workspace
	runners    map[string]*database.Runner
}

func NewMockTestDB() *MockTestDB {
	return &MockTestDB{
		accounts:   make(map[string]*database.Account),
		workspaces: make(map[string]*database.Workspace),
		runners:    make(map[string]*database.Runner),
	}
}

func (m *MockTestDB) Ping(ctx context.Context) error {
	return nil
}

func (m *MockTestDB) GetAccountByID(ctx context.Context, accountID string) (*database.Account, error) {
	if acc, exists := m.accounts[accountID]; exists {
		return acc, nil
	}
	return nil, fmt.Errorf("account not found")
}

func (m *MockTestDB) GetAccountByProviderID(ctx context.Context, provider string, providerID interface{}) (*database.Account, error) {
	providerIDStr := fmt.Sprintf("%v", providerID)
	for _, acc := range m.accounts {
		if acc.Provider == provider && acc.ProviderID == providerIDStr {
			return acc, nil
		}
	}
	return nil, fmt.Errorf("account not found")
}

func (m *MockTestDB) GetAccountByGitHubID(ctx context.Context, githubID int64) (*database.Account, error) {
	return m.GetAccountByProviderID(ctx, "github", githubID)
}

func (m *MockTestDB) CreateAccount(ctx context.Context, acc *database.Account) error {
	m.accounts[acc.ID] = acc
	return nil
}

func (m *MockTestDB) UpdateAccount(ctx context.Context, acc *database.Account) error {
	if _, exists := m.accounts[acc.ID]; !exists {
		return fmt.Errorf("account not found")
	}
	m.accounts[acc.ID] = acc
	return nil
}

// Workspace operations
func (m *MockTestDB) GetWorkspaceByID(ctx context.Context, id string) (*database.Workspace, error) {
	if ws, exists := m.workspaces[id]; exists {
		return ws, nil
	}
	return nil, fmt.Errorf("workspace not found")
}

func (m *MockTestDB) CreateWorkspace(ctx context.Context, ws *database.Workspace) error {
	m.workspaces[ws.ID] = ws
	return nil
}

func (m *MockTestDB) UpdateWorkspace(ctx context.Context, ws *database.Workspace) error {
	if _, exists := m.workspaces[ws.ID]; !exists {
		return fmt.Errorf("workspace not found")
	}
	m.workspaces[ws.ID] = ws
	return nil
}

func (m *MockTestDB) DeleteWorkspace(ctx context.Context, id string) error {
	delete(m.workspaces, id)
	return nil
}

func (m *MockTestDB) ListWorkspacesByAccountID(ctx context.Context, accountID string) ([]*database.Workspace, error) {
	var wss []*database.Workspace
	for _, ws := range m.workspaces {
		if ws.AccountID == accountID {
			wss = append(wss, ws)
		}
	}
	return wss, nil
}

func (m *MockTestDB) ListWorkspacesByRunnerID(ctx context.Context, runnerID string) ([]*database.Workspace, error) {
	var wss []*database.Workspace
	for _, ws := range m.workspaces {
		if ws.RunnerID != nil && *ws.RunnerID == runnerID {
			wss = append(wss, ws)
		}
	}
	return wss, nil
}

// Runner operations
func (m *MockTestDB) GetRunnerByID(ctx context.Context, id string) (*database.Runner, error) {
	if r, exists := m.runners[id]; exists {
		return r, nil
	}
	return nil, fmt.Errorf("runner not found")
}

func (m *MockTestDB) GetRunnerByRunnerID(ctx context.Context, userRunnerID string) (*database.Runner, error) {
	for _, r := range m.runners {
		if r.RunnerID == userRunnerID {
			return r, nil
		}
	}
	return nil, fmt.Errorf("runner not found")
}

func (m *MockTestDB) CreateRunner(ctx context.Context, r *database.Runner) error {
	m.runners[r.ID] = r
	return nil
}

func (m *MockTestDB) UpdateRunner(ctx context.Context, r *database.Runner) error {
	if _, exists := m.runners[r.ID]; !exists {
		return fmt.Errorf("runner not found")
	}
	m.runners[r.ID] = r
	return nil
}

func (m *MockTestDB) ListRunners(_ context.Context) ([]*database.Runner, error) {
	runners := make([]*database.Runner, 0, len(m.runners))
	for _, r := range m.runners {
		runners = append(runners, r)
	}
	return runners, nil
}

func (m *MockTestDB) GetAvailableRunners(ctx context.Context) ([]*database.Runner, error) {
	var runners []*database.Runner
	for _, r := range m.runners {
		if r.Status == "online" {
			runners = append(runners, r)
		}
	}
	return runners, nil
}

// newTestHandler creates a new handler with test configuration
func newTestHandler(t *testing.T) *Handler {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db := NewMockTestDB()
	cfg := &config.Config{}
	logger, _ := zap.NewProduction()
	t.Cleanup(func() { _ = logger.Sync() })
	return New(db, cfg, logger.Sugar())
}

// newTestHandlerWithConfig creates a new handler with custom config
func newTestHandlerWithConfig(t *testing.T, cfg *config.Config) *Handler {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db := NewMockTestDB()
	logger, _ := zap.NewProduction()
	t.Cleanup(func() { _ = logger.Sync() })
	return New(db, cfg, logger.Sugar())
}

// newTestHandlerWithDB creates a new handler with custom DB
func newTestHandlerWithDB(t *testing.T, db database.DB) *Handler {
	t.Helper()
	gin.SetMode(gin.TestMode)
	cfg := &config.Config{}
	logger, _ := zap.NewProduction()
	t.Cleanup(func() { _ = logger.Sync() })
	return New(db, cfg, logger.Sugar())
}

func TestCORSMiddleware(t *testing.T) {
	h := newTestHandler(t)

	req := httptest.NewRequestWithContext(context.Background(), http.MethodOptions, "/api/v1/health", nil)
	w := httptest.NewRecorder()

	h.engine.ServeHTTP(w, req)

	if w.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Errorf("Expected CORS origin header")
	}
	if w.Header().Get("Access-Control-Allow-Methods") == "" {
		t.Errorf("Expected CORS methods header")
	}
}

func TestAuthMiddlewareMissingAuthHeader(t *testing.T) {
	h := newTestHandler(t)

	// Test protected endpoint without auth header
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/workspaces", nil)
	w := httptest.NewRecorder()

	h.engine.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected status 401, got %d", w.Code)
	}
}

func TestAuthMiddlewareInvalidFormat(t *testing.T) {
	h := newTestHandler(t)

	// Test with invalid auth format
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/workspaces", nil)
	req.Header.Set("Authorization", "InvalidToken")
	w := httptest.NewRecorder()

	h.engine.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected status 401, got %d", w.Code)
	}
}

func TestAuthMiddlewareInvalidToken(t *testing.T) {
	h := newTestHandler(t)

	// Test with invalid account ID
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/workspaces", nil)
	req.Header.Set("Authorization", "Bearer invalid-account-id")
	w := httptest.NewRecorder()

	h.engine.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected status 401, got %d", w.Code)
	}
}

func TestAuthMiddlewareValidToken(t *testing.T) {
	db := NewMockTestDB()

	// Create test account
	now := time.Now()
	acc := &database.Account{
		ID:             "test-account-1",
		Provider:       "github",
		ProviderID:     "12345",
		ProviderUserID: "12345",
		Username:       "testuser",
		Email:          "test@example.com",
		OAuthToken:     "token123",
		TokenExpiresAt: &now,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	_ = db.CreateAccount(context.Background(), acc)

	h := newTestHandlerWithDB(t, db)

	// Test with valid token
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/workspaces", nil)
	req.Header.Set("Authorization", "Bearer test-account-1")
	w := httptest.NewRecorder()

	h.engine.ServeHTTP(w, req)

	// Should not be unauthorized
	if w.Code == http.StatusUnauthorized {
		t.Errorf("Expected authenticated request to not return 401, got %d", w.Code)
	}
}

func TestHealthEndpoint(t *testing.T) {
	h := newTestHandler(t)

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/health", nil)
	w := httptest.NewRecorder()

	h.engine.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestStatusEndpoint(t *testing.T) {
	h := newTestHandlerWithConfig(t, &config.Config{
		Debug: true,
	})

	// Test health endpoint (public, no auth required)
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/health", nil)
	w := httptest.NewRecorder()

	h.engine.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestHandlerIntegration(t *testing.T) {
	h := newTestHandler(t)

	// Test that handler has required fields
	if h.db == nil {
		t.Errorf("Expected db to be set")
	}
	if h.cfg == nil {
		t.Errorf("Expected cfg to be set")
	}
	if h.engine == nil {
		t.Errorf("Expected engine to be set")
	}
	if h.providerRegistry == nil {
		t.Errorf("Expected providerRegistry to be set")
	}
}

func TestServeHTTPInterface(t *testing.T) {
	h := newTestHandler(t)

	// Test that handler implements http.Handler
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/health", nil)
	w := httptest.NewRecorder()

	h.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}
