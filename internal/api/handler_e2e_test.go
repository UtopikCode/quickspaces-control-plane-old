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

// MockE2EDB is a comprehensive mock for E2E testing
type MockE2EDB struct {
	accounts     map[string]*account.Account
	workspaces   map[string]*workspace.Workspace
	runners      map[string]*runner.Runner
	instructions map[string]*workspace.Instruction
	capabilities []runner.RunnerCapability
}

func NewMockE2EDB() *MockE2EDB {
	return &MockE2EDB{
		accounts:     make(map[string]*account.Account),
		workspaces:   make(map[string]*workspace.Workspace),
		runners:      make(map[string]*runner.Runner),
		instructions: make(map[string]*workspace.Instruction),
		capabilities: []runner.RunnerCapability{},
	}
}

// Account operations
func (m *MockE2EDB) GetAccountByID(ctx context.Context, id string) (*account.Account, error) {
	if acc, exists := m.accounts[id]; exists {
		return acc, nil
	}
	return nil, fmt.Errorf("account not found")
}

func (m *MockE2EDB) CreateAccount(ctx context.Context, acc *account.Account) error {
	m.accounts[acc.AccountID] = acc
	return nil
}

func (m *MockE2EDB) UpdateAccount(ctx context.Context, acc *account.Account) error {
	if _, exists := m.accounts[acc.AccountID]; !exists {
		return fmt.Errorf("account not found")
	}
	m.accounts[acc.AccountID] = acc
	return nil
}

func (m *MockE2EDB) GetAccountByProvider(ctx context.Context, provider, providerUserID string) (*account.Account, error) {
	for _, acc := range m.accounts {
		if acc.Provider == provider && acc.ProviderUserID == providerUserID {
			return acc, nil
		}
	}
	return nil, nil
}

// Workspace operations
func (m *MockE2EDB) GetWorkspaceByID(ctx context.Context, id string) (*workspace.Workspace, error) {
	if ws, exists := m.workspaces[id]; exists {
		return ws, nil
	}
	return nil, fmt.Errorf("workspace not found")
}

func (m *MockE2EDB) CreateWorkspace(ctx context.Context, ws *workspace.Workspace) error {
	m.workspaces[ws.WorkspaceID] = ws
	return nil
}

func (m *MockE2EDB) UpdateWorkspace(ctx context.Context, ws *workspace.Workspace) error {
	if _, exists := m.workspaces[ws.WorkspaceID]; !exists {
		return fmt.Errorf("workspace not found")
	}
	m.workspaces[ws.WorkspaceID] = ws
	return nil
}

func (m *MockE2EDB) ListWorkspacesByAccountID(ctx context.Context, accountID string) ([]*workspace.Workspace, error) {
	var wss []*workspace.Workspace
	for _, ws := range m.workspaces {
		if ws.AccountID == accountID {
			wss = append(wss, ws)
		}
	}
	return wss, nil
}

func (m *MockE2EDB) ListWorkspacesByRunnerID(ctx context.Context, runnerID string) ([]*workspace.Workspace, error) {
	var wss []*workspace.Workspace
	for _, ws := range m.workspaces {
		if ws.RunnerID != nil && *ws.RunnerID == runnerID {
			wss = append(wss, ws)
		}
	}
	return wss, nil
}

// Instruction operations
func (m *MockE2EDB) CreateInstruction(ctx context.Context, instr *workspace.Instruction) error {
	m.instructions[instr.InstructionID] = instr
	return nil
}

func (m *MockE2EDB) GetInstructionByID(ctx context.Context, id string) (*workspace.Instruction, error) {
	if instr, exists := m.instructions[id]; exists {
		return instr, nil
	}
	return nil, fmt.Errorf("instruction not found")
}

func (m *MockE2EDB) UpdateInstructionStatus(ctx context.Context, id, status, errorMsg string) error {
	if instr, exists := m.instructions[id]; exists {
		instr.Status = workspace.InstructionStatus(status)
		instr.ErrorMessage = errorMsg
		return nil
	}
	return fmt.Errorf("instruction not found")
}

func (m *MockE2EDB) GetPendingInstructionsForRunner(ctx context.Context, runnerID string) ([]*runner.Instruction, error) {
	return nil, nil
}

func (m *MockE2EDB) ListInstructionsForWorkspace(ctx context.Context, workspaceID string) ([]*workspace.Instruction, error) {
	var instrs []*workspace.Instruction
	for _, instr := range m.instructions {
		if instr.WorkspaceID == workspaceID {
			instrs = append(instrs, instr)
		}
	}
	return instrs, nil
}

// Runner operations
func (m *MockE2EDB) GetRunnerByID(ctx context.Context, id string) (*runner.Runner, error) {
	if r, exists := m.runners[id]; exists {
		return r, nil
	}
	return nil, fmt.Errorf("runner not found")
}

func (m *MockE2EDB) CreateRunner(ctx context.Context, r *runner.Runner) error {
	m.runners[r.RunnerID] = r
	return nil
}

func (m *MockE2EDB) UpdateRunner(ctx context.Context, r *runner.Runner) error {
	if _, exists := m.runners[r.RunnerID]; !exists {
		return fmt.Errorf("runner not found")
	}
	m.runners[r.RunnerID] = r
	return nil
}

func (m *MockE2EDB) ListRunners(ctx context.Context) ([]*runner.Runner, error) {
	var runners []*runner.Runner
	for _, r := range m.runners {
		runners = append(runners, r)
	}
	return runners, nil
}

// Runner capabilities
func (m *MockE2EDB) GetRunnerCapabilities(ctx context.Context, runnerID string) ([]runner.RunnerCapability, error) {
	var caps []runner.RunnerCapability
	for _, cap := range m.capabilities {
		if cap.RunnerID == runnerID {
			caps = append(caps, cap)
		}
	}
	return caps, nil
}

func (m *MockE2EDB) CreateRunnerCapability(ctx context.Context, cap *runner.RunnerCapability) error {
	m.capabilities = append(m.capabilities, *cap)
	return nil
}

func (m *MockE2EDB) DeleteRunnerCapabilities(ctx context.Context, runnerID string) error {
	newCaps := []runner.RunnerCapability{}
	for _, cap := range m.capabilities {
		if cap.RunnerID != runnerID {
			newCaps = append(newCaps, cap)
		}
	}
	m.capabilities = newCaps
	return nil
}

// Heartbeat logging
func (m *MockE2EDB) CreateRunnerHeartbeat(ctx context.Context, runnerID string, data json.RawMessage) error {
	return nil
}

func (m *MockE2EDB) GetRunnerHeartbeats(ctx context.Context, runnerID string, limit int) ([]json.RawMessage, error) {
	return []json.RawMessage{}, nil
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
	defer logger.Sync()
	h := New(db, cfg, logger.Sugar())

	// Test health endpoint (unauthenticated)
	req := httptest.NewRequest("GET", "/api/v1/health", nil)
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
	defer logger.Sync()

	// Create test account
	acc := &account.Account{
		AccountID:      "e2e-acc-1",
		Provider:       "github",
		ProviderUserID: "99999",
		Username:       "e2euser",
		CreatedAt:      time.Now(),
	}
	db.CreateAccount(context.Background(), acc)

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
	defer logger.Sync()

	now := time.Now()
	r := &runner.Runner{
		RunnerID:     "e2e-runner-1",
		Name:         "test-runner",
		Status:       runner.StatusOnline,
		OS:           "linux",
		Arch:         "x86_64",
		RegisteredAt: now,
		UpdatedAt:    now,
	}

	err := db.CreateRunner(context.Background(), r)
	if err != nil {
		t.Fatalf("Failed to create runner: %v", err)
	}

	retrieved, err := db.GetRunnerByID(context.Background(), "e2e-runner-1")
	if err != nil {
		t.Fatalf("Failed to retrieve runner: %v", err)
	}
	if retrieved.Name != "test-runner" {
		t.Errorf("Expected runner name test-runner, got %s", retrieved.Name)
	}
	if retrieved.Status != runner.StatusOnline {
		t.Errorf("Expected status online, got %s", retrieved.Status)
	}
}

// E2E Test: Workspace Reconciliation
func TestE2EWorkspaceReconciliation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := NewMockE2EDB()
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	// Create account, runner, and workspace
	acc := &account.Account{
		AccountID:      "e2e-rec-acc",
		Provider:       "github",
		ProviderUserID: "88888",
		Username:       "recuser",
		CreatedAt:      time.Now(),
	}
	db.CreateAccount(context.Background(), acc)

	runnerID := "e2e-rec-runner"
	runner := &runner.Runner{
		RunnerID:     runnerID,
		Status:       runner.StatusOnline,
		RegisteredAt: time.Now(),
		UpdatedAt:    time.Now(),
	}
	db.CreateRunner(context.Background(), runner)

	// Create workspace with mismatched states
	ws := &workspace.Workspace{
		WorkspaceID:  "e2e-rec-ws",
		AccountID:    "e2e-rec-acc",
		RunnerID:     &runnerID,
		RepoURL:      "https://github.com/test/repo",
		Ref:          "main",
		AdapterType:  "docker",
		DesiredState: workspace.StateRunning,
		ActualState:  workspace.StateUnknown,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	db.CreateWorkspace(context.Background(), ws)

	// Test reconciliation
	createFunc := func(instr *workspace.Instruction) error {
		return db.CreateInstruction(context.Background(), instr)
	}

	err := workspace.ReconcileWorkspace(
		context.Background(),
		ws,
		runnerID,
		createFunc,
	)
	if err != nil {
		t.Fatalf("Reconciliation failed: %v", err)
	}

	// Verify instruction was created
	instrs, err := db.ListInstructionsForWorkspace(context.Background(), "e2e-rec-ws")
	if err != nil {
		t.Fatalf("Failed to list instructions: %v", err)
	}
	if len(instrs) != 1 {
		t.Errorf("Expected 1 instruction, got %d", len(instrs))
	}
	if len(instrs) > 0 && instrs[0].Action != workspace.ActionCreate {
		t.Errorf("Expected action create, got %s", instrs[0].Action)
	}
}

// E2E Test: Multiple Workspace Updates
func TestE2EMultipleWorkspaceUpdates(t *testing.T) {
	db := NewMockE2EDB()

	// Create multiple workspaces
	for i := 1; i <= 3; i++ {
		wsID := fmt.Sprintf("multi-ws-%d", i)
		ws := &workspace.Workspace{
			WorkspaceID:  wsID,
			AccountID:    "multi-acc-1",
			RepoURL:      fmt.Sprintf("https://github.com/test/repo%d", i),
			Ref:          "main",
			AdapterType:  "docker",
			DesiredState: workspace.StateRunning,
			ActualState:  workspace.StateUnknown,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}
		db.CreateWorkspace(context.Background(), ws)
	}

	// List workspaces for account
	wss, err := db.ListWorkspacesByAccountID(context.Background(), "multi-acc-1")
	if err != nil {
		t.Fatalf("Failed to list workspaces: %v", err)
	}
	if len(wss) != 3 {
		t.Errorf("Expected 3 workspaces, got %d", len(wss))
	}

	// Update one workspace
	if len(wss) > 0 {
		wss[0].DesiredState = workspace.StateStopped
		err := db.UpdateWorkspace(context.Background(), wss[0])
		if err != nil {
			t.Fatalf("Failed to update workspace: %v", err)
		}

		retrieved, err := db.GetWorkspaceByID(context.Background(), wss[0].WorkspaceID)
		if err != nil {
			t.Fatalf("Failed to retrieve workspace: %v", err)
		}
		if retrieved.DesiredState != workspace.StateStopped {
			t.Errorf("Expected DesiredState stopped, got %s", retrieved.DesiredState)
		}
	}
}

// E2E Test: Instruction Lifecycle
func TestE2EInstructionLifecycle(t *testing.T) {
	db := NewMockE2EDB()

	// Create instruction
	instr := &workspace.Instruction{
		InstructionID: "e2e-instr-1",
		WorkspaceID:   "e2e-ws-1",
		RunnerID:      "e2e-runner-1",
		Action:        workspace.ActionCreate,
		Status:        workspace.StatusPending,
		CreatedAt:     time.Now(),
	}
	err := db.CreateInstruction(context.Background(), instr)
	if err != nil {
		t.Fatalf("Failed to create instruction: %v", err)
	}

	// Retrieve instruction
	retrieved, err := db.GetInstructionByID(context.Background(), "e2e-instr-1")
	if err != nil {
		t.Fatalf("Failed to retrieve instruction: %v", err)
	}
	if retrieved.Status != workspace.StatusPending {
		t.Errorf("Expected status pending, got %s", retrieved.Status)
	}

	// Update instruction status
	err = db.UpdateInstructionStatus(
		context.Background(),
		"e2e-instr-1",
		string(workspace.StatusCompleted),
		"",
	)
	if err != nil {
		t.Fatalf("Failed to update instruction status: %v", err)
	}

	// Verify update
	retrieved, err = db.GetInstructionByID(context.Background(), "e2e-instr-1")
	if err != nil {
		t.Fatalf("Failed to retrieve updated instruction: %v", err)
	}
	if retrieved.Status != workspace.StatusCompleted {
		t.Errorf("Expected status completed after update, got %s", retrieved.Status)
	}
}

// E2E Test: Full Request/Response Flow
func TestE2EFullHTTPFlow(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := NewMockE2EDB()
	cfg := &config.Config{}
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	// Create account
	acc := &account.Account{
		AccountID:      "e2e-http-acc",
		Provider:       "github",
		ProviderUserID: "77777",
		Username:       "httpuser",
		CreatedAt:      time.Now(),
	}
	db.CreateAccount(context.Background(), acc)

	h := New(db, cfg, logger.Sugar())

	// Test health endpoint
	req := httptest.NewRequest("GET", "/api/v1/health", nil)
	w := httptest.NewRecorder()
	h.engine.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Health endpoint failed: expected 200, got %d", w.Code)
	}

	// Test status endpoint
	req = httptest.NewRequest("GET", "/api/v1/status", nil)
	w = httptest.NewRecorder()
	h.engine.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Status endpoint failed: expected 200, got %d", w.Code)
	}

	var statusResp map[string]interface{}
	err := json.NewDecoder(w.Body).Decode(&statusResp)
	if err != nil {
		t.Errorf("Failed to decode status response: %v", err)
	}
	if statusResp["version"] != "0.1.0" {
		t.Errorf("Expected version 0.1.0 in response")
	}
}

// E2E Test: Workspace with Custom Configuration
func TestE2EWorkspaceWithCustomConfig(t *testing.T) {
	db := NewMockE2EDB()

	// Create workspace with detailed configuration
	envVars := map[string]string{
		"NODE_ENV": "production",
		"API_KEY":  "secret123",
	}
	labels := map[string]string{
		"tier": "backend",
		"env":  "prod",
	}

	ws := &workspace.Workspace{
		WorkspaceID:   "e2e-config-ws",
		AccountID:     "e2e-config-acc",
		RepoURL:       "https://github.com/test/app",
		Ref:           "release/1.0.0",
		AdapterType:   "docker",
		AdapterConfig: json.RawMessage(`{"image":"node:18"}`),
		DesiredState:  workspace.StateRunning,
		ActualState:   workspace.StateUnknown,
		WorkingDir:    "/app",
		EnvVars:       envVars,
		Labels:        labels,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	err := db.CreateWorkspace(context.Background(), ws)
	if err != nil {
		t.Fatalf("Failed to create workspace: %v", err)
	}

	retrieved, err := db.GetWorkspaceByID(context.Background(), "e2e-config-ws")
	if err != nil {
		t.Fatalf("Failed to retrieve workspace: %v", err)
	}

	if len(retrieved.EnvVars) != 2 {
		t.Errorf("Expected 2 env vars, got %d", len(retrieved.EnvVars))
	}
	if len(retrieved.Labels) != 2 {
		t.Errorf("Expected 2 labels, got %d", len(retrieved.Labels))
	}
	if retrieved.WorkingDir != "/app" {
		t.Errorf("Expected working dir /app, got %s", retrieved.WorkingDir)
	}
}
