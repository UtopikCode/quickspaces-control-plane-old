package workspace

import (
	"encoding/json"
	"testing"
	"time"
)

func TestInstructionActionConstants(t *testing.T) {
	actions := []InstructionAction{
		ActionCreate,
		ActionStart,
		ActionStop,
		ActionPause,
		ActionDelete,
	}

	expectedActions := []string{
		"create",
		"start",
		"stop",
		"pause",
		"delete",
	}

	for i, action := range actions {
		if string(action) != expectedActions[i] {
			t.Errorf("Expected action %s, got %s", expectedActions[i], action)
		}
	}
}

func TestInstructionStatusConstants(t *testing.T) {
	statuses := []InstructionStatus{
		StatusPending,
		StatusExecuting,
		StatusCompleted,
		StatusFailed,
		StatusTimeout,
	}

	expectedStatuses := []string{
		"pending",
		"executing",
		"completed",
		"failed",
		"timeout",
	}

	for i, status := range statuses {
		if string(status) != expectedStatuses[i] {
			t.Errorf("Expected status %s, got %s", expectedStatuses[i], status)
		}
	}
}

func TestInstructionCreation(t *testing.T) {
	now := time.Now()
	payload := json.RawMessage(`{"repo_url":"https://github.com/example/repo","ref":"main"}`)

	instr := &Instruction{
		InstructionID: "instr-1",
		WorkspaceID:   "ws-1",
		RunnerID:      "runner-1",
		Action:        ActionCreate,
		Payload:       payload,
		Status:        StatusPending,
		CreatedAt:     now,
	}

	if instr.InstructionID != "instr-1" {
		t.Errorf("Expected InstructionID instr-1, got %s", instr.InstructionID)
	}
	if instr.WorkspaceID != "ws-1" {
		t.Errorf("Expected WorkspaceID ws-1, got %s", instr.WorkspaceID)
	}
	if instr.RunnerID != "runner-1" {
		t.Errorf("Expected RunnerID runner-1, got %s", instr.RunnerID)
	}
	if instr.Action != ActionCreate {
		t.Errorf("Expected Action create, got %s", instr.Action)
	}
	if instr.Status != StatusPending {
		t.Errorf("Expected Status pending, got %s", instr.Status)
	}
}

func TestInstructionStatusTransitions(t *testing.T) {
	testCases := []struct {
		name          string
		initialStatus InstructionStatus
		finalStatus   InstructionStatus
	}{
		{"Pending to Executing", StatusPending, StatusExecuting},
		{"Executing to Completed", StatusExecuting, StatusCompleted},
		{"Executing to Failed", StatusExecuting, StatusFailed},
		{"Pending to Timeout", StatusPending, StatusTimeout},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			instr := &Instruction{
				InstructionID: "instr-1",
				Status:        tc.initialStatus,
			}

			instr.Status = tc.finalStatus
			if instr.Status != tc.finalStatus {
				t.Errorf("Failed transition from %s to %s", tc.initialStatus, tc.finalStatus)
			}
		})
	}
}

func TestInstructionWithErrorMessage(t *testing.T) {
	instr := &Instruction{
		InstructionID: "instr-1",
		Status:        StatusFailed,
		ErrorMessage:  "Repository not found",
	}

	if instr.ErrorMessage != "Repository not found" {
		t.Errorf("Expected ErrorMessage 'Repository not found', got %s", instr.ErrorMessage)
	}
}

func TestInstructionCompleted(t *testing.T) {
	now := time.Now()
	instr := &Instruction{
		InstructionID: "instr-1",
		Status:        StatusCompleted,
		CompletedAt:   &now,
	}

	if instr.CompletedAt == nil {
		t.Errorf("Expected CompletedAt to be set")
	}
	if instr.CompletedAt.Unix() != now.Unix() {
		t.Errorf("Expected CompletedAt to match")
	}
}

func TestInstructionPayload(t *testing.T) {
	payload := InstructionPayload{
		RepoURL:     "https://github.com/example/repo",
		Ref:         "main",
		AdapterType: "docker",
		WorkingDir:  "/workspace",
		EnvVars: map[string]string{
			"KEY": "value",
		},
		Labels: map[string]string{
			"env": "dev",
		},
		Timeout: 3600,
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		t.Errorf("Failed to marshal payload: %v", err)
	}

	var unmarshaled InstructionPayload
	err = json.Unmarshal(jsonPayload, &unmarshaled)
	if err != nil {
		t.Errorf("Failed to unmarshal payload: %v", err)
	}

	if unmarshaled.RepoURL != payload.RepoURL {
		t.Errorf("Expected RepoURL to match")
	}
	if unmarshaled.Timeout != 3600 {
		t.Errorf("Expected Timeout 3600, got %d", unmarshaled.Timeout)
	}
}

func TestInstructionResponse(t *testing.T) {
	resp := &InstructionResponse{
		InstructionID: "instr-1",
		WorkspaceID:   "ws-1",
		RunnerID:      "runner-1",
		Action:        ActionStart,
		Status:        StatusCompleted,
		ErrorMessage:  "",
	}

	if resp.InstructionID != "instr-1" {
		t.Errorf("Expected InstructionID instr-1, got %s", resp.InstructionID)
	}
	if resp.Status != StatusCompleted {
		t.Errorf("Expected Status completed, got %s", resp.Status)
	}
	if resp.ErrorMessage != "" {
		t.Errorf("Expected empty ErrorMessage")
	}
}

func TestInstructionActions(t *testing.T) {
	actions := []struct {
		name   string
		action InstructionAction
	}{
		{"Create action", ActionCreate},
		{"Start action", ActionStart},
		{"Stop action", ActionStop},
		{"Pause action", ActionPause},
		{"Delete action", ActionDelete},
	}

	for _, tc := range actions {
		t.Run(tc.name, func(t *testing.T) {
			instr := &Instruction{
				InstructionID: "instr-1",
				Action:        tc.action,
			}

			if instr.Action != tc.action {
				t.Errorf("Expected Action %s, got %s", tc.action, instr.Action)
			}
		})
	}
}
