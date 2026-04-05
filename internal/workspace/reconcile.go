package workspace

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"
)

// Reconciler reconciles desired and actual workspace states.
type Reconciler struct {
	db *sql.DB
}

// NewReconciler creates a new reconciler.
func NewReconciler(db *sql.DB) *Reconciler {
	return &Reconciler{db: db}
}

// ReconcileLoop runs the reconciliation loop at regular intervals.
func (r *Reconciler) ReconcileLoop(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := r.reconcileAll(ctx); err != nil {
				log.Printf("reconciliation error: %v", err)
			}
		}
	}
}

// reconcileAll reconciles all workspaces in the system.
func (r *Reconciler) reconcileAll(ctx context.Context) error {
	// Query all workspaces with mismatched desired/actual states
	rows, err := r.db.QueryContext(ctx, `
		SELECT workspace_id, desired_state, actual_state, runner_id
		FROM workspaces
		WHERE desired_state != actual_state OR desired_state = $1
		LIMIT 100
	`, StateRunning)
	if err != nil {
		return fmt.Errorf("failed to query workspaces: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var workspaceID, desiredState, actualState string
		var runnerID sql.NullString

		if err := rows.Scan(&workspaceID, &desiredState, &actualState, &runnerID); err != nil {
			log.Printf("failed to scan workspace: %v", err)
			continue
		}

		if err := r.reconcileOne(ctx, workspaceID, desiredState, actualState, &runnerID); err != nil {
			log.Printf("failed to reconcile workspace %s: %v", workspaceID, err)
		}
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("query error: %w", err)
	}

	return nil
}

// reconcileOne reconciles a single workspace.
func (r *Reconciler) reconcileOne(ctx context.Context, workspaceID, desiredState, actualState string, runnerID *sql.NullString) error {
	// TODO: Implement reconciliation logic
	// For now, log the action
	log.Printf("reconciling workspace %s: desired=%s, actual=%s, runner=%v",
		workspaceID, desiredState, actualState, runnerID)

	return nil
}

// MarkStarting marks a workspace as starting (transitioning to running).
func (r *Reconciler) MarkStarting(ctx context.Context, workspaceID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE workspaces
		SET actual_state = $1, updated_at = NOW()
		WHERE workspace_id = $2
	`, ActualInitializing, workspaceID)
	return err
}

// MarkRunning marks a workspace as running.
func (r *Reconciler) MarkRunning(ctx context.Context, workspaceID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE workspaces
		SET actual_state = $1, updated_at = NOW()
		WHERE workspace_id = $2
	`, ActualRunning, workspaceID)
	return err
}

// MarkStopped marks a workspace as stopped.
func (r *Reconciler) MarkStopped(ctx context.Context, workspaceID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE workspaces
		SET actual_state = $1, updated_at = NOW()
		WHERE workspace_id = $2
	`, ActualStopped, workspaceID)
	return err
}

// MarkError marks a workspace as errored.
func (r *Reconciler) MarkError(ctx context.Context, workspaceID, errorMsg string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE workspaces
		SET actual_state = $1, updated_at = NOW()
		WHERE workspace_id = $2
	`, ActualError, workspaceID)
	return err
}
