package workspace

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

func TestReconciliationLoopCreation(t *testing.T) {
	interval := 10 * time.Second
	loop := NewReconciliationLoop(nil, interval)

	if loop == nil {
		t.Fatal("Expected loop to be created")
	}
	if loop.interval != interval {
		t.Errorf("Expected interval 10s, got %v", loop.interval)
	}
}

func TestReconcileWorkspaceNoStateChange(t *testing.T) {
	ws := &Workspace{
		WorkspaceID:  "ws-1",
		DesiredState: StateRunning,
		ActualState:  StateRunning,
	}

	var instructionCalled bool
	createFunc := func(instr *Instruction) error {
		instructionCalled = true
		return nil
	}

	err := ReconcileWorkspace(context.Background(), ws, "runner-1", createFunc)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if instructionCalled {
		t.Errorf("Expected no instruction when states match")
	}
}

func TestReconcileWorkspaceUnknownToRunning(t *testing.T) {
	ws := &Workspace{
		WorkspaceID:  "ws-1",
		RepoURL:      "https://github.com/example/repo",
		Ref:          "main",
		AdapterType:  "docker",
		DesiredState: StateRunning,
		ActualState:  StateUnknown,
		WorkingDir:   "/workspace",
		EnvVars:      map[string]string{"KEY": "value"},
		Labels:       map[string]string{"env": "dev"},
	}

	var createdInstr *Instruction
	createFunc := func(instr *Instruction) error {
		createdInstr = instr
		return nil
	}

	err := ReconcileWorkspace(context.Background(), ws, "runner-1", createFunc)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if createdInstr == nil {
		t.Fatal("Expected instruction to be created")
	}
	if createdInstr.Action != ActionCreate {
		t.Errorf("Expected action create, got %s", createdInstr.Action)
	}
	if createdInstr.Status != StatusPending {
		t.Errorf("Expected status pending, got %s", createdInstr.Status)
	}
}

func TestReconcileWorkspacePausedToRunning(t *testing.T) {
	ws := &Workspace{
		WorkspaceID:  "ws-2",
		DesiredState: StateRunning,
		ActualState:  StatePaused,
	}

	var createdInstr *Instruction
	createFunc := func(instr *Instruction) error {
		createdInstr = instr
		return nil
	}

	err := ReconcileWorkspace(context.Background(), ws, "runner-1", createFunc)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if createdInstr == nil {
		t.Fatal("Expected instruction to be created")
	}
	if createdInstr.Action != ActionStart {
		t.Errorf("Expected action start, got %s", createdInstr.Action)
	}
}

func TestReconcileWorkspaceRunningToPaused(t *testing.T) {
	ws := &Workspace{
		WorkspaceID:  "ws-3",
		DesiredState: StatePaused,
		ActualState:  StateRunning,
	}

	var createdInstr *Instruction
	createFunc := func(instr *Instruction) error {
		createdInstr = instr
		return nil
	}

	err := ReconcileWorkspace(context.Background(), ws, "runner-1", createFunc)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if createdInstr == nil {
		t.Fatal("Expected instruction to be created")
	}
	if createdInstr.Action != ActionPause {
		t.Errorf("Expected action pause, got %s", createdInstr.Action)
	}
}

func TestReconcileWorkspaceRunningToStopped(t *testing.T) {
	ws := &Workspace{
		WorkspaceID:  "ws-4",
		DesiredState: StateStopped,
		ActualState:  StateRunning,
	}

	var createdInstr *Instruction
	createFunc := func(instr *Instruction) error {
		createdInstr = instr
		return nil
	}

	err := ReconcileWorkspace(context.Background(), ws, "runner-1", createFunc)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if createdInstr == nil {
		t.Fatal("Expected instruction to be created")
	}
	if createdInstr.Action != ActionStop {
		t.Errorf("Expected action stop, got %s", createdInstr.Action)
	}
}

func TestReconcileWorkspaceToDeleted(t *testing.T) {
	ws := &Workspace{
		WorkspaceID:  "ws-6",
		DesiredState: StateDeleted,
		ActualState:  StateRunning,
	}

	var createdInstr *Instruction
	createFunc := func(instr *Instruction) error {
		createdInstr = instr
		return nil
	}

	err := ReconcileWorkspace(context.Background(), ws, "runner-1", createFunc)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if createdInstr == nil {
		t.Fatal("Expected instruction to be created")
	}
	if createdInstr.Action != ActionDelete {
		t.Errorf("Expected action delete, got %s", createdInstr.Action)
	}
}

func TestReconcileWorkspaceInstructionPayloadStructure(t *testing.T) {
	adapterConfig := json.RawMessage(`{"image":"ubuntu:22.04"}`)
	resourceHints := json.RawMessage(`{"cpu":"2","memory":"4Gi"}`)

	ws := &Workspace{
		WorkspaceID:   "ws-8",
		RepoURL:       "https://github.com/test/repo",
		Ref:           "develop",
		AdapterType:   "docker",
		AdapterConfig: adapterConfig,
		DesiredState:  StateRunning,
		ActualState:   StateUnknown,
		WorkingDir:    "/app",
		EnvVars:       map[string]string{"ENV": "test"},
		Labels:        map[string]string{"tier": "backend"},
		ResourceHints: resourceHints,
	}

	var createdInstr *Instruction
	createFunc := func(instr *Instruction) error {
		createdInstr = instr
		return nil
	}

	err := ReconcileWorkspace(context.Background(), ws, "runner-1", createFunc)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	var payload map[string]interface{}
	err = json.Unmarshal(createdInstr.Payload, &payload)
	if err != nil {
		t.Fatalf("Failed to unmarshal payload: %v", err)
	}

	if payload["repo_url"] != "https://github.com/test/repo" {
		t.Errorf("Expected repo_url in payload")
	}
}
