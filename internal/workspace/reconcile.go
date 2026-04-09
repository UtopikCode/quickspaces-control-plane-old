// Package workspace reconciles desired and actual workspace states.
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

// reconcileAll reconciles all workspaces in the system (respecting org boundaries).
func (r *Reconciler) reconcileAll(ctx context.Context) error {
	// Query all workspaces with mismatched desired/actual states
	// Include org_id for verification and filtering
	rows, err := r.db.QueryContext(ctx, `
		SELECT workspace_id, org_id, desired_state, actual_state, runner_id
		FROM workspaces
		WHERE desired_state != actual_state OR desired_state = $1
		ORDER BY org_id, workspace_id
		LIMIT 100
	`, StateRunning)
	if err != nil {
		return fmt.Errorf("failed to query workspaces: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	for rows.Next() {
		var workspaceID, orgID, desiredState, actualState string
		var runnerID sql.NullString

		if err := rows.Scan(&workspaceID, &orgID, &desiredState, &actualState, &runnerID); err != nil {
			log.Printf("failed to scan workspace: %v", err)
			continue
		}

		if err := r.reconcileOne(ctx, workspaceID, orgID, desiredState, actualState, &runnerID); err != nil {
			log.Printf("failed to reconcile workspace %s (org: %s): %v", workspaceID, orgID, err)
		}
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("query error: %w", err)
	}

	return nil
}

// reconcileOne reconciles a single workspace with org enforcement.
func (r *Reconciler) reconcileOne(
	_ context.Context,
	workspaceID,
	orgID,
	desiredState,
	actualState string,
	runnerID *sql.NullString,
) error {
	// Implement reconciliation logic with org isolation enforcement.
	// For now, log the action with org context
	log.Printf("reconciling workspace %s (org: %s): desired=%s, actual=%s, runner=%v",
		workspaceID, orgID, desiredState, actualState, runnerID)

	return nil
}

// ReconcileOrgWorkspaces reconciles all workspaces for a specific organization.
func (r *Reconciler) ReconcileOrgWorkspaces(ctx context.Context, orgID string) error {
	// Query workspaces only for the specified org
	rows, err := r.db.QueryContext(ctx, `
		SELECT workspace_id, org_id, desired_state, actual_state, runner_id
		FROM workspaces
		WHERE org_id = $1 AND (desired_state != actual_state OR desired_state = $2)
		ORDER BY workspace_id
	`, orgID, StateRunning)
	if err != nil {
		return fmt.Errorf("failed to query workspaces for org %s: %w", orgID, err)
	}
	defer func() {
		_ = rows.Close()
	}()

	for rows.Next() {
		var workspaceID, queriedOrgID, desiredState, actualState string
		var runnerID sql.NullString

		if err := rows.Scan(&workspaceID, &queriedOrgID, &desiredState, &actualState, &runnerID); err != nil {
			log.Printf("failed to scan workspace for org %s: %v", orgID, err)
			continue
		}

		// Enforce org isolation - ensure queried org matches requested org
		if queriedOrgID != orgID {
			log.Printf("ERROR: workspace %s returned wrong org %s, expected %s", workspaceID, queriedOrgID, orgID)
			continue
		}

		if err := r.reconcileOne(ctx, workspaceID, orgID, desiredState, actualState, &runnerID); err != nil {
			log.Printf("failed to reconcile workspace %s (org: %s): %v", workspaceID, orgID, err)
		}
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("query error for org %s: %w", orgID, err)
	}

	return nil
}

// MarkStarting marks a workspace as starting (transitioning to running) with org verification.
func (r *Reconciler) MarkStarting(ctx context.Context, workspaceID, orgID string) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE workspaces
		SET actual_state = $1, updated_at = NOW()
		WHERE workspace_id = $2 AND org_id = $3
	`, ActualInitializing, workspaceID, orgID)
	if err != nil {
		return fmt.Errorf("failed to mark starting: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("workspace %s not found in org %s", workspaceID, orgID)
	}
	return nil
}

// MarkRunning marks a workspace as running with org verification.
func (r *Reconciler) MarkRunning(ctx context.Context, workspaceID, orgID string) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE workspaces
		SET actual_state = $1, updated_at = NOW()
		WHERE workspace_id = $2 AND org_id = $3
	`, ActualRunning, workspaceID, orgID)
	if err != nil {
		return fmt.Errorf("failed to mark running: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("workspace %s not found in org %s", workspaceID, orgID)
	}
	return nil
}

// MarkStopped marks a workspace as stopped with org verification.
func (r *Reconciler) MarkStopped(ctx context.Context, workspaceID, orgID string) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE workspaces
		SET actual_state = $1, updated_at = NOW()
		WHERE workspace_id = $2 AND org_id = $3
	`, ActualStopped, workspaceID, orgID)
	if err != nil {
		return fmt.Errorf("failed to mark stopped: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("workspace %s not found in org %s", workspaceID, orgID)
	}
	return nil
}

// MarkError marks a workspace as errored with org verification.
func (r *Reconciler) MarkError(ctx context.Context, workspaceID, orgID string) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE workspaces
		SET actual_state = $1, updated_at = NOW()
		WHERE workspace_id = $2 AND org_id = $3
	`, ActualError, workspaceID, orgID)
	if err != nil {
		return fmt.Errorf("failed to mark error: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("workspace %s not found in org %s", workspaceID, orgID)
	}
	return nil
}
