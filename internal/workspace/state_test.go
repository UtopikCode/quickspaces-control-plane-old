package workspace

import "testing"

func TestWorkspaceStateValidation(t *testing.T) {
	tests := []struct {
		state    WorkspaceState
		expected bool
	}{
		{StateRunning, true},
		{StatePaused, true},
		{StateStopped, true},
		{StateTerminated, true},
		{"invalid", false},
	}

	for _, tt := range tests {
		if got := tt.state.IsValid(); got != tt.expected {
			t.Fatalf("expected IsValid=%v for %q, got %v", tt.expected, tt.state, got)
		}
	}
}

func TestValidateTransition(t *testing.T) {
	if err := ValidateTransition(StateRunning, StatePaused); err != nil {
		t.Fatalf("expected valid transition, got %v", err)
	}

	if err := ValidateTransition(StateTerminated, StateRunning); err == nil {
		t.Fatal("expected invalid transition from terminated to running")
	}
}

func TestActualStateValidation(t *testing.T) {
	tests := []struct {
		state    ActualState
		expected bool
	}{
		{ActualInitializing, true},
		{ActualRunning, true},
		{ActualPaused, true},
		{ActualStopping, true},
		{ActualStopped, true},
		{ActualError, true},
		{ActualUnknown, true},
		{"invalid", false},
	}

	for _, tt := range tests {
		if got := tt.state.IsValid(); got != tt.expected {
			t.Fatalf("expected IsValid=%v for %q, got %v", tt.expected, tt.state, got)
		}
	}
}
