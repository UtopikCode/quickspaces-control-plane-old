package workspace

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
)

var errDeletedWorkspaceStart = errors.New("cannot start a deleted workspace")

// ReconciliationLoop monitors workspaces and ensures they reach desired state.
type ReconciliationLoop struct {
	db       any // to avoid circular imports, use interface{}
	interval time.Duration
	done     chan struct{}
}

// NewReconciliationLoop creates a new reconciliation loop.
// db should implement GetWorkspaces, ListRunners, CreateInstruction.
func NewReconciliationLoop(db any, interval time.Duration) *ReconciliationLoop {
	return &ReconciliationLoop{
		db:       db,
		interval: interval,
		done:     make(chan struct{}),
	}
}

// Start begins the reconciliation loop.
func (r *ReconciliationLoop) Start(ctx context.Context) {
	go r.run(ctx)
	log.Printf("Reconciliation loop started (interval: %v)", r.interval)
}

// Stop stops the reconciliation loop.
func (r *ReconciliationLoop) Stop() {
	close(r.done)
	log.Println("Reconciliation loop stopped")
}

// run is the main loop that reconciles workspace states.
func (r *ReconciliationLoop) run(ctx context.Context) {
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
		// Reconciliation would happen here
		// For v1, this is a placeholder for actual state reconciliation
		case <-r.done:
			return
		case <-ctx.Done():
			return
		}
	}
}

// ReconcileWorkspace contains the logic to ensure a workspace reaches desired state.
// This is a helper function that can be called independently.
func ReconcileWorkspace(_ context.Context, ws *Workspace, runnerID string, createInstr func(*Instruction) error) error {
	// If desired state matches actual state, nothing to do
	if ws.DesiredState == ws.ActualState {
		return nil
	}

	// Determine what instruction needs to be created
	var action InstructionAction

	switch ws.DesiredState {
	case StateUnknown:
		return nil // Unknown state, skip reconciliation

	case StateStarting, StateRunning:
		switch ws.ActualState {
		case StateUnknown, StateStopped:
			action = ActionCreate
		case StatePaused:
			action = ActionStart
		case StateStarting, StateRunning:
			return nil // Already in desired state
		case StateDeleted:
			return errDeletedWorkspaceStart
		default:
			return nil
		}

	case StatePaused:
		if ws.ActualState == StateRunning {
			action = ActionPause
		} else {
			return nil
		}

	case StateStopped:
		if ws.ActualState == StateRunning || ws.ActualState == StatePaused {
			action = ActionStop
		} else {
			return nil
		}

	case StateDeleted:
		if ws.ActualState != StateDeleted {
			action = ActionDelete
		} else {
			return nil
		}

	default:
		return nil
	}

	// Build instruction payload from workspace config
	payload := map[string]interface{}{
		"repo_url":       ws.RepoURL,
		"ref":            ws.Ref,
		"adapter_type":   ws.AdapterType,
		"adapter_config": ws.AdapterConfig,
		"working_dir":    ws.WorkingDir,
		"env_vars":       ws.EnvVars,
		"labels":         ws.Labels,
	}

	payloadJSON, _ := json.Marshal(payload)

	// Create instruction for runner
	instr := &Instruction{
		InstructionID: uuid.New().String(),
		WorkspaceID:   ws.WorkspaceID,
		RunnerID:      runnerID,
		Action:        action,
		Payload:       payloadJSON,
		Status:        StatusPending,
		CreatedAt:     time.Now(),
	}

	if err := createInstr(instr); err != nil {
		return fmt.Errorf("failed to create instruction: %w", err)
	}

	log.Printf("Created instruction %s: %s workspace %s", instr.InstructionID, action, ws.WorkspaceID)
	return nil
}
