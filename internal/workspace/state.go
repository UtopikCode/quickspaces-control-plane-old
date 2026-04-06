package workspace

import (
	"errors"
	"fmt"
)

var ErrInvalidTransition = errors.New("invalid state transition")

// WorkspaceState represents the desired state of a workspace.
type WorkspaceState string

const (
	StateRunning    WorkspaceState = "running"
	StatePaused     WorkspaceState = "paused"
	StateStopped    WorkspaceState = "stopped"
	StateTerminated WorkspaceState = "terminated"
)

// IsValid checks if the state is valid.
func (s WorkspaceState) IsValid() bool {
	switch s {
	case StateRunning, StatePaused, StateStopped, StateTerminated:
		return true
	}
	return false
}

// String returns the string representation.
func (s WorkspaceState) String() string {
	return string(s)
}

// StateTransition represents a state change for a workspace.
type StateTransition struct {
	From   WorkspaceState
	To     WorkspaceState
	Reason string
}

// ValidateTransition checks if a state transition is allowed.
func ValidateTransition(from, to WorkspaceState) error {
	// Define valid transitions
	validTransitions := map[WorkspaceState][]WorkspaceState{
		StateRunning:    {StatePaused, StateStopped, StateTerminated},
		StatePaused:     {StateRunning, StateStopped, StateTerminated},
		StateStopped:    {StateRunning, StatePaused, StateTerminated},
		StateTerminated: {}, // Terminal state; no transitions allowed
	}

	allowed := validTransitions[from]
	for _, state := range allowed {
		if state == to {
			return nil
		}
	}

	return fmt.Errorf("%w: from %s to %s", ErrInvalidTransition, from, to)
}

// ActualState represents the observed state of a workspace (as reported by runner).
type ActualState string

const (
	ActualInitializing ActualState = "initializing"
	ActualRunning      ActualState = "running"
	ActualPaused       ActualState = "paused"
	ActualStopping     ActualState = "stopping"
	ActualStopped      ActualState = "stopped"
	ActualError        ActualState = "error"
	ActualUnknown      ActualState = "unknown"
)

// IsValid checks if the state is valid.
func (s ActualState) IsValid() bool {
	switch s {
	case ActualInitializing, ActualRunning, ActualPaused, ActualStopping, ActualStopped, ActualError, ActualUnknown:
		return true
	}
	return false
}

// String returns the string representation.
func (s ActualState) String() string {
	return string(s)
}
