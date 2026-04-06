package policy

import (
	"context"
	"testing"
)

func TestTTLPolicyIsValid(t *testing.T) {
	tests := []struct {
		policy   TTLPolicy
		expected bool
	}{
		{TTLIdleTime, true},
		{TTLAbsoluteTime, true},
		{TTLManual, true},
		{"invalid", false},
	}

	for _, tt := range tests {
		if got := tt.policy.IsValid(); got != tt.expected {
			t.Fatalf("expected %v for policy %q, got %v", tt.expected, tt.policy, got)
		}
	}
}

func TestEnforceIdleTimeoutReturnsContextError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	pe := NewEngine(nil)
	if err := pe.enforceIdleTimeout(ctx); err == nil {
		t.Fatal("expected error for canceled context")
	}
}

func TestEnforceIdleTimeoutWithActiveContext(t *testing.T) {
	pe := NewEngine(nil)
	if err := pe.enforceIdleTimeout(context.Background()); err != nil {
		t.Fatalf("unexpected error for active context: %v", err)
	}
}

func TestEnforceAllIncludesIdleTimeout(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	pe := NewEngine(nil)
	if err := pe.enforceAll(ctx); err == nil {
		t.Fatal("expected error when enforceAll is called with canceled context")
	}
}
