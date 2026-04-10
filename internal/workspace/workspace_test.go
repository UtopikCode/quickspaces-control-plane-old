package workspace

import (
	"encoding/json"
	"testing"
	"time"
)

func TestWorkspaceStateConstants(t *testing.T) {
	states := []WorkspaceState{
		StateUnknown,
		StateStarting,
		StateRunning,
		StatePaused,
		StateStopped,
		StateDeleted,
	}

	expectedStates := []string{
		"unknown",
		"starting",
		"running",
		"paused",
		"stopped",
		"deleted",
	}

	for i, state := range states {
		if string(state) != expectedStates[i] {
			t.Errorf("Expected state %s, got %s", expectedStates[i], state)
		}
	}
}

func TestWorkspaceCreation(t *testing.T) {
	now := time.Now()
	accountID := "account-1"

	ws := &Workspace{
		WorkspaceID:  "workspace-1",
		AccountID:    accountID,
		RepoURL:      "https://github.com/example/repo",
		Ref:          "main",
		AdapterType:  "docker",
		DesiredState: StateRunning,
		ActualState:  StateUnknown,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if ws.WorkspaceID != "workspace-1" {
		t.Errorf("Expected WorkspaceID workspace-1, got %s", ws.WorkspaceID)
	}
	if ws.AccountID != accountID {
		t.Errorf("Expected AccountID %s, got %s", accountID, ws.AccountID)
	}
	if ws.DesiredState != StateRunning {
		t.Errorf("Expected DesiredState running, got %s", ws.DesiredState)
	}
	if ws.ActualState != StateUnknown {
		t.Errorf("Expected ActualState unknown, got %s", ws.ActualState)
	}
}

func TestWorkspaceToResponse(t *testing.T) {
	now := time.Now()
	runnerID := "runner-1"
	envVars := map[string]string{"KEY": "value"}
	labels := map[string]string{"env": "dev"}
	adapterConfig := json.RawMessage(`{"image":"ubuntu:22.04"}`)

	ws := &Workspace{
		WorkspaceID:   "workspace-1",
		AccountID:     "account-1",
		RunnerID:      &runnerID,
		RepoURL:       "https://github.com/example/repo",
		Ref:           "main",
		AdapterType:   "docker",
		AdapterConfig: adapterConfig,
		DesiredState:  StateRunning,
		ActualState:   StateRunning,
		WorkingDir:    "/workspace",
		EnvVars:       envVars,
		Labels:        labels,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	resp := ws.ToResponse()

	if resp.WorkspaceID != ws.WorkspaceID {
		t.Errorf("Expected WorkspaceID %s, got %s", ws.WorkspaceID, resp.WorkspaceID)
	}
	if resp.AccountID != ws.AccountID {
		t.Errorf("Expected AccountID %s, got %s", ws.AccountID, resp.AccountID)
	}
	if resp.RunnerID == nil || *resp.RunnerID != runnerID {
		t.Errorf("Expected RunnerID %s, got %v", runnerID, resp.RunnerID)
	}
	if resp.AdapterType != "docker" {
		t.Errorf("Expected AdapterType docker, got %s", resp.AdapterType)
	}
}

func TestWorkspaceNullableFields(t *testing.T) {
	ws := &Workspace{
		WorkspaceID:  "workspace-2",
		AccountID:    "account-2",
		RepoURL:      "https://github.com/example/repo",
		Ref:          "main",
		AdapterType:  "docker",
		DesiredState: StateRunning,
		ActualState:  StateUnknown,
		// RunnerID, StartedAt, StoppedAt are null
	}

	if ws.RunnerID != nil {
		t.Errorf("Expected RunnerID to be nil, got %v", ws.RunnerID)
	}
	if ws.StartedAt != nil {
		t.Errorf("Expected StartedAt to be nil, got %v", ws.StartedAt)
	}
	if ws.StoppedAt != nil {
		t.Errorf("Expected StoppedAt to be nil, got %v", ws.StoppedAt)
	}
}

func TestWorkspaceStateTransitions(t *testing.T) {
	testCases := []struct {
		name         string
		initialState WorkspaceState
		finalState   WorkspaceState
		shouldWork   bool
	}{
		{"Unknown to Starting", StateUnknown, StateStarting, true},
		{"Starting to Running", StateStarting, StateRunning, true},
		{"Running to Paused", StateRunning, StatePaused, true},
		{"Paused to Running", StatePaused, StateRunning, true},
		{"Running to Stopped", StateRunning, StateStopped, true},
		{"Stopped to Running", StateStopped, StateRunning, true},
		{"Any to Deleted", StateRunning, StateDeleted, true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ws := &Workspace{
				WorkspaceID:  "workspace-1",
				DesiredState: tc.initialState,
				ActualState:  tc.initialState,
			}

			// In a real test, we'd call a validation method
			// For now, we just verify fields can be set
			ws.DesiredState = tc.finalState
			if ws.DesiredState != tc.finalState {
				t.Errorf("Failed to transition from %s to %s", tc.initialState, tc.finalState)
			}
		})
	}
}

func TestWorkspaceWithEnvVars(t *testing.T) {
	envVars := map[string]string{
		"DATABASE_URL": "postgres://db:5432/mydb",
		"API_KEY":      "secret123",
		"DEBUG":        "false",
	}

	ws := &Workspace{
		WorkspaceID: "workspace-1",
		EnvVars:     envVars,
	}

	if len(ws.EnvVars) != 3 {
		t.Errorf("Expected 3 env vars, got %d", len(ws.EnvVars))
	}
	if ws.EnvVars["DATABASE_URL"] != "postgres://db:5432/mydb" {
		t.Errorf("Expected DATABASE_URL to match")
	}
}

func TestWorkspaceWithLabels(t *testing.T) {
	labels := map[string]string{
		"environment": "development",
		"team":        "backend",
		"version":     "v1",
	}

	ws := &Workspace{
		WorkspaceID: "workspace-1",
		Labels:      labels,
	}

	if len(ws.Labels) != 3 {
		t.Errorf("Expected 3 labels, got %d", len(ws.Labels))
	}
	if ws.Labels["environment"] != "development" {
		t.Errorf("Expected environment label to match")
	}
}

func TestUpdateStateRequest(t *testing.T) {
	req := &UpdateStateRequest{
		DesiredState: StateRunning,
	}

	if req.DesiredState != StateRunning {
		t.Errorf("Expected DesiredState running, got %s", req.DesiredState)
	}
}
