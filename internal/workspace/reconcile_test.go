package workspace

import (
	"context"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestNewReconciler(t *testing.T) {
	r := NewReconciler(nil)
	if r == nil {
		t.Fatal("expected reconciler to be non-nil")
	}
}

func TestReconcileOneReturnsNil(t *testing.T) {
	r := NewReconciler(nil)
	if err := r.reconcileOne(context.Background(), "ws-1", "org-123", StateRunning.String(), ActualRunning.String(), nil); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestMarkStateMethodsExecuteUpdate(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer func() {
		_ = db.Close()
	}()

	r := NewReconciler(db)
	orgID := "org-123"

	tests := []struct {
		name  string
		state ActualState
		fn    func() error
	}{
		{"starting", ActualInitializing, func() error { return r.MarkStarting(context.Background(), "ws-1", orgID) }},
		{"running", ActualRunning, func() error { return r.MarkRunning(context.Background(), "ws-1", orgID) }},
		{"stopped", ActualStopped, func() error { return r.MarkStopped(context.Background(), "ws-1", orgID) }},
		{"error", ActualError, func() error { return r.MarkError(context.Background(), "ws-1", orgID) }},
	}

	for _, tt := range tests {
		mock.ExpectExec(regexp.QuoteMeta(`
		UPDATE workspaces
		SET actual_state = $1, updated_at = NOW()
		WHERE workspace_id = $2 AND org_id = $3
	`)).WithArgs(tt.state, "ws-1", orgID).WillReturnResult(sqlmock.NewResult(1, 1))
		if err := tt.fn(); err != nil {
			t.Fatalf("%s: expected no error, got %v", tt.name, err)
		}
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("there were unfulfilled expectations: %v", err)
	}
}
