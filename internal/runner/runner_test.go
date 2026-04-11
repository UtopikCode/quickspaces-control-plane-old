package runner

import (
	"encoding/json"
	"testing"
	"time"
)

func TestRunnerStatusConstants(t *testing.T) {
	statuses := []RunnerStatus{
		StatusOnline,
		StatusOffline,
		StatusError,
	}

	expectedStatuses := []string{
		"online",
		"offline",
		"error",
	}

	for i, status := range statuses {
		if string(status) != expectedStatuses[i] {
			t.Errorf("Expected status %s, got %s", expectedStatuses[i], status)
		}
	}
}

func TestRunnerCreation(t *testing.T) {
	now := time.Now()
	runner := &Runner{
		RunnerID:     "runner-1",
		Name:         "test-runner",
		Status:       StatusOnline,
		OS:           "linux",
		Arch:         "x86_64",
		PublicKey:    "ssh-rsa AAAA...",
		RegisteredAt: now,
		UpdatedAt:    now,
	}

	if runner.RunnerID != "runner-1" {
		t.Errorf("Expected RunnerID runner-1, got %s", runner.RunnerID)
	}
	if runner.Name != "test-runner" {
		t.Errorf("Expected Name test-runner, got %s", runner.Name)
	}
	if runner.Status != StatusOnline {
		t.Errorf("Expected Status online, got %s", runner.Status)
	}
}

func TestRunnerLastHeartbeat(t *testing.T) {
	runner := &Runner{
		RunnerID: "runner-1",
		Status:   StatusOnline,
	}

	if runner.LastHeartbeat != nil {
		t.Errorf("Expected LastHeartbeat to be nil initially")
	}

	now := time.Now()
	runner.LastHeartbeat = &now
	if runner.LastHeartbeat == nil {
		t.Errorf("Expected LastHeartbeat to be set")
	}
}

func TestRunnerCapability(t *testing.T) {
	metadata := json.RawMessage(`{"v":"2","api_version":"1.0"}`)
	capability := &RunnerCapability{
		RunnerID:    "runner-1",
		AdapterType: "docker",
		Version:     "20.10.12",
		Metadata:    metadata,
	}

	if capability.RunnerID != "runner-1" {
		t.Errorf("Expected RunnerID runner-1, got %s", capability.RunnerID)
	}
	if capability.AdapterType != "docker" {
		t.Errorf("Expected AdapterType docker, got %s", capability.AdapterType)
	}
}

func TestRunnerRegistrationRequest(t *testing.T) {
	metadata := json.RawMessage(`{"v":"2"}`)
	req := &RunnerRegistrationRequest{
		RunnerID:  "runner-1",
		Name:      "my-runner",
		OS:        "linux",
		Arch:      "x86_64",
		PublicKey: "ssh-rsa AAAA...",
		Capabilities: []RunnerCapabilityRequest{
			{
				AdapterType: "docker",
				Version:     "20.10.12",
				Metadata:    metadata,
			},
		},
	}

	if req.RunnerID != "runner-1" {
		t.Errorf("Expected RunnerID runner-1, got %s", req.RunnerID)
	}
	if len(req.Capabilities) != 1 {
		t.Errorf("Expected 1 capability, got %d", len(req.Capabilities))
	}
}

func TestRunnerHeartbeatRequest(t *testing.T) {
	updates := map[string]WorkspaceStatusUpdate{
		"ws-1": {
			WorkspaceID: "ws-1",
			ActualState: "running",
		},
	}

	req := &RunnerHeartbeatRequest{
		RunnerID:         "runner-1",
		WorkspaceUpdates: updates,
	}

	if req.RunnerID != "runner-1" {
		t.Errorf("Expected RunnerID runner-1, got %s", req.RunnerID)
	}
	if len(req.WorkspaceUpdates) != 1 {
		t.Errorf("Expected 1 workspace update, got %d", len(req.WorkspaceUpdates))
	}
}
