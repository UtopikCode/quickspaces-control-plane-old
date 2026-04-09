package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/UtopikCode/quickspaces-control-plane/internal/config"
	"github.com/UtopikCode/quickspaces-control-plane/internal/workspace"
)

func setupHandlerWithMockDB(t *testing.T) (*Handler, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	cfg := &config.Config{Debug: true}
	return New(db, cfg), mock
}

func TestWorkspaceCreateListGetUpdateDelete(t *testing.T) {
	h, mock := setupHandlerWithMockDB(t)

	// We'll capture generated workspace id by matching Exec arguments pattern
	// Create expectation: INSERT
	mock.ExpectExec("INSERT INTO workspaces").WillReturnResult(sqlmock.NewResult(1, 1))

	// Create
	body := `{"org_id":"org-123","owner_provider":"github","owner_provider_id":"u1","repo_provider":"github","repo_owner":"org","repo_name":"repo","repo_url":"https://example.com","ref":"main"}`
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/v1/workspaces", strings.NewReader(body))
	w := httptest.NewRecorder()
	h.handleCreateWorkspace(w, req)
	res := w.Result()
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", res.StatusCode)
	}
	var created workspace.Workspace
	if err := json.NewDecoder(res.Body).Decode(&created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	if created.WorkspaceID == "" {
		t.Fatalf("expected workspace id")
	}

	now := time.Now().UTC()

	// List expectation: return one row with initial ref "main"
	columns := []string{"workspace_id", "owner_provider", "owner_provider_id", "repo_provider", "repo_owner", "repo_name", "repo_url", "ref", "devcontainer_config", "workspace_settings", "desired_state", "actual_state", "runner_id", "connection_url", "initial_startup", "paused_at", "ttl_policy", "labels", "created_at", "updated_at"}
	mock.ExpectQuery("SELECT workspace_id, owner_provider").WillReturnRows(sqlmock.NewRows(columns).AddRow(
		created.WorkspaceID, "github", "u1", "github", "org", "repo", "https://example.com", "main", nil, nil, string(workspace.StateStopped), string(workspace.ActualUnknown), nil, nil, nil, nil, nil, nil, now, now,
	))

	// List
	req = httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/workspaces", nil)
	w = httptest.NewRecorder()
	h.handleListWorkspaces(w, req)
	res = w.Result()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 list, got %d", res.StatusCode)
	}
	var list []workspace.Workspace
	if err := json.NewDecoder(res.Body).Decode(&list); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	if len(list) == 0 {
		t.Fatalf("expected non-empty list")
	}

	// Get expectation: return the same row
	mock.ExpectQuery("SELECT workspace_id, owner_provider").WithArgs(created.WorkspaceID).WillReturnRows(sqlmock.NewRows(columns).AddRow(
		created.WorkspaceID, "github", "u1", "github", "org", "repo", "https://example.com", "main", nil, nil, string(workspace.StateStopped), string(workspace.ActualUnknown), nil, nil, nil, nil, nil, nil, now, now,
	))

	// Get
	url := "/api/v1/workspaces?id=" + created.WorkspaceID
	req = httptest.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	w = httptest.NewRecorder()
	h.handleGetWorkspace(w, req)
	res = w.Result()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 get, got %d", res.StatusCode)
	}
	var got workspace.Workspace
	if err := json.NewDecoder(res.Body).Decode(&got); err != nil {
		t.Fatalf("decode get response: %v", err)
	}
	if got.WorkspaceID != created.WorkspaceID {
		t.Fatalf("mismatched id: %s vs %s", got.WorkspaceID, created.WorkspaceID)
	}

	// Update: expect Exec update then a subsequent select returning updated ref
	mock.ExpectExec("UPDATE workspaces SET").WithArgs(created.WorkspaceID, sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery("SELECT workspace_id, owner_provider").WithArgs(created.WorkspaceID).WillReturnRows(sqlmock.NewRows(columns).AddRow(
		created.WorkspaceID, "github", "u1", "github", "org", "repo", "https://example.com", "develop", nil, nil, string(workspace.StateStopped), string(workspace.ActualUnknown), nil, nil, nil, nil, nil, nil, now, now,
	))

	// Update
	updateBody := `{"ref":"develop"}`
	req = httptest.NewRequestWithContext(context.Background(), http.MethodPatch, url, strings.NewReader(updateBody))
	w = httptest.NewRecorder()
	h.handleUpdateWorkspace(w, req)
	res = w.Result()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 update, got %d", res.StatusCode)
	}
	var updated workspace.Workspace
	if err := json.NewDecoder(res.Body).Decode(&updated); err != nil {
		t.Fatalf("decode update response: %v", err)
	}
	if updated.Ref != "develop" {
		t.Fatalf("expected ref develop, got %s", updated.Ref)
	}

	// Delete: expect Exec delete
	mock.ExpectExec("DELETE FROM workspaces WHERE workspace_id =").WithArgs(created.WorkspaceID).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery("SELECT workspace_id, owner_provider").WithArgs(created.WorkspaceID).WillReturnError(sql.ErrNoRows)

	// Delete
	req = httptest.NewRequestWithContext(context.Background(), http.MethodDelete, url, nil)
	w = httptest.NewRecorder()
	h.handleDeleteWorkspace(w, req)
	res = w.Result()
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204 delete, got %d", res.StatusCode)
	}

	// Verify deleted
	req = httptest.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	w = httptest.NewRecorder()
	h.handleGetWorkspace(w, req)
	res = w.Result()
	if res.StatusCode != http.StatusNotFound {
		// If mock expectations not met, sqlmock will error on mock.ExpectationsWereMet
		t.Fatalf("expected 404 after delete, got %d", res.StatusCode)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("there were unfulfilled expectations: %v", err)
	}
}
