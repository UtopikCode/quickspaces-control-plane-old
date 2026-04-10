package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/UtopikCode/quickspaces-control-plane/internal/account"
	"github.com/UtopikCode/quickspaces-control-plane/internal/config"
	"github.com/UtopikCode/quickspaces-control-plane/internal/runner"
	"github.com/UtopikCode/quickspaces-control-plane/internal/workspace"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// MockDB for testing
type MockTestDB struct {
	accounts map[string]*account.Account
}

func NewMockTestDB() *MockTestDB {
	return &MockTestDB{
		accounts: make(map[string]*account.Account),
	}
}

func (m *MockTestDB) Ping(ctx context.Context) error {
	return nil
}

func (m *MockTestDB) GetAccountByID(ctx context.Context, id string) (*account.Account, error) {
	if acc, exists := m.accounts[id]; exists {
		return acc, nil
	}
	return nil, fmt.Errorf("account not found")
}

func (m *MockTestDB) GetAccountByProvider(ctx context.Context, provider, providerUserID string) (*account.Account, error) {
	for _, acc := range m.accounts {
		if acc.Provider == provider && acc.ProviderUserID == providerUserID {
			return acc, nil
		}
	}
	return nil, nil
}

func (m *MockTestDB) CreateAccount(ctx context.Context, acc *account.Account) error {
	m.accounts[acc.AccountID] = acc
	return nil
}

func (m *MockTestDB) UpdateAccount(ctx context.Context, acc *account.Account) error {
	if _, exists := m.accounts[acc.AccountID]; !exists {
		return fmt.Errorf("account not found")
	}
	m.accounts[acc.AccountID] = acc
	return nil
}

// Stub remaining DB methods to satisfy interface
func (m *MockTestDB) GetWorkspaceByID(ctx context.Context, id string) (*workspace.Workspace, error) {
	return nil, nil
}
func (m *MockTestDB) CreateWorkspace(ctx context.Context, ws *workspace.Workspace) error { return nil }
func (m *MockTestDB) UpdateWorkspace(ctx context.Context, ws *workspace.Workspace) error { return nil }
func (m *MockTestDB) ListWorkspacesByAccountID(ctx context.Context, accountID string) ([]*workspace.Workspace, error) {
	return nil, nil
}
func (m *MockTestDB) ListWorkspacesByRunnerID(ctx context.Context, runnerID string) ([]*workspace.Workspace, error) {
	return nil, nil
}
func (m *MockTestDB) CreateInstruction(ctx context.Context, instr *workspace.Instruction) error {
	return nil
}
func (m *MockTestDB) GetInstructionByID(ctx context.Context, id string) (*workspace.Instruction, error) {
	return nil, nil
}
func (m *MockTestDB) UpdateInstructionStatus(ctx context.Context, id, status, errorMsg string) error {
	return nil
}
func (m *MockTestDB) GetPendingInstructionsForRunner(ctx context.Context, runnerID string) ([]*runner.Instruction, error) {
	return nil, nil
}
func (m *MockTestDB) ListInstructionsForWorkspace(ctx context.Context, workspaceID string) ([]*workspace.Instruction, error) {
	return nil, nil
}
func (m *MockTestDB) CreateRunner(ctx context.Context, r *runner.Runner) error { return nil }
func (m *MockTestDB) GetRunnerByID(ctx context.Context, id string) (*runner.Runner, error) {
	return nil, nil
}
func (m *MockTestDB) UpdateRunner(ctx context.Context, r *runner.Runner) error  { return nil }
func (m *MockTestDB) ListRunners(ctx context.Context) ([]*runner.Runner, error) { return nil, nil }
func (m *MockTestDB) GetRunnerCapabilities(ctx context.Context, runnerID string) ([]runner.RunnerCapability, error) {
	return nil, nil
}
func (m *MockTestDB) CreateRunnerCapability(ctx context.Context, cap *runner.RunnerCapability) error {
	return nil
}
func (m *MockTestDB) DeleteRunnerCapabilities(ctx context.Context, runnerID string) error { return nil }
func (m *MockTestDB) CreateRunnerHeartbeat(ctx context.Context, runnerID string, data json.RawMessage) error {
	return nil
}
func (m *MockTestDB) GetRunnerHeartbeats(ctx context.Context, runnerID string, limit int) ([]json.RawMessage, error) {
	return nil, nil
}

func TestCORSMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := NewMockTestDB()
	cfg := &config.Config{}
	logger, _ := zap.NewProduction()
	defer logger.Sync()
	h := New(db, cfg, logger.Sugar())

	req := httptest.NewRequest("OPTIONS", "/api/v1/health", nil)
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
	gin.SetMode(gin.TestMode)
	db := NewMockTestDB()
	cfg := &config.Config{}
	logger, _ := zap.NewProduction()
	defer logger.Sync()
	h := New(db, cfg, logger.Sugar())

	req := httptest.NewRequest("GET", "/api/v1/accounts/self", nil)
	w := httptest.NewRecorder()

	h.engine.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected status 401, got %d", w.Code)
	}
}

func TestAuthMiddlewareInvalidFormat(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := NewMockTestDB()
	cfg := &config.Config{}
	logger, _ := zap.NewProduction()
	defer logger.Sync()
	h := New(db, cfg, logger.Sugar())

	req := httptest.NewRequest("GET", "/api/v1/accounts/self", nil)
	req.Header.Set("Authorization", "InvalidToken")
	w := httptest.NewRecorder()

	h.engine.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected status 401, got %d", w.Code)
	}
}

func TestAuthMiddlewareInvalidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := NewMockTestDB()
	cfg := &config.Config{}
	logger, _ := zap.NewProduction()
	defer logger.Sync()
	h := New(db, cfg, logger.Sugar())

	req := httptest.NewRequest("GET", "/api/v1/accounts/self", nil)
	req.Header.Set("Authorization", "Bearer invalid-account-id")
	w := httptest.NewRecorder()

	h.engine.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected status 401, got %d", w.Code)
	}
}

func TestAuthMiddlewareValidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := NewMockTestDB()
	cfg := &config.Config{}
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	// Create test account
	acc := &account.Account{
		AccountID:      "test-account-1",
		Provider:       "github",
		ProviderUserID: "12345",
		Username:       "testuser",
		CreatedAt:      time.Now(),
	}
	db.CreateAccount(context.Background(), acc)

	h := New(db, cfg, logger.Sugar())

	req := httptest.NewRequest("GET", "/api/v1/accounts/self", nil)
	req.Header.Set("Authorization", "Bearer test-account-1")
	w := httptest.NewRecorder()

	h.engine.ServeHTTP(w, req)

	// Should not be unauthorized
	if w.Code == http.StatusUnauthorized {
		t.Errorf("Expected authenticated request to not return 401, got %d", w.Code)
	}
}

func TestHealthEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := NewMockTestDB()
	cfg := &config.Config{}
	logger, _ := zap.NewProduction()
	defer logger.Sync()
	h := New(db, cfg, logger.Sugar())

	req := httptest.NewRequest("GET", "/api/v1/health", nil)
	w := httptest.NewRecorder()

	h.engine.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestStatusEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := NewMockTestDB()
	cfg := &config.Config{
		Debug: true,
	}
	logger, _ := zap.NewProduction()
	defer logger.Sync()
	h := New(db, cfg, logger.Sugar())

	req := httptest.NewRequest("GET", "/api/v1/status", nil)
	w := httptest.NewRecorder()

	h.engine.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestHandlerIntegration(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := NewMockTestDB()
	cfg := &config.Config{}
	logger, _ := zap.NewProduction()
	defer logger.Sync()
	h := New(db, cfg, logger.Sugar())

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
	if h.github == nil {
		t.Errorf("Expected github provider to be set")
	}
}

func TestServeHTTPInterface(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := NewMockTestDB()
	cfg := &config.Config{}
	logger, _ := zap.NewProduction()
	defer logger.Sync()
	h := New(db, cfg, logger.Sugar())

	// Test that handler implements http.Handler
	req := httptest.NewRequest("GET", "/api/v1/health", nil)
	w := httptest.NewRecorder()

	h.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}
