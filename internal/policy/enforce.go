package policy

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// PolicyEngine enforces workspace policies (TTL, quotas, etc.).
type PolicyEngine struct {
	db *sql.DB
}

// NewPolicyEngine creates a new policy engine.
func NewPolicyEngine(db *sql.DB) *PolicyEngine {
	return &PolicyEngine{db: db}
}

// EnforceLoop runs policy enforcement at regular intervals.
func (pe *PolicyEngine) EnforceLoop(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := pe.enforceAll(ctx); err != nil {
				fmt.Printf("policy enforcement error: %v\n", err)
			}
		}
	}
}

// enforceAll runs all policy checks.
func (pe *PolicyEngine) enforceAll(ctx context.Context) error {
	if err := pe.enforceIdleTimeout(ctx); err != nil {
		return fmt.Errorf("idle timeout enforcement failed: %w", err)
	}

	if err := pe.enforceAbsoluteTimeout(ctx); err != nil {
		return fmt.Errorf("absolute timeout enforcement failed: %w", err)
	}

	return nil
}

// enforceIdleTimeout terminates workspaces that have been idle for too long.
func (pe *PolicyEngine) enforceIdleTimeout(ctx context.Context) error {
	// This would typically query workspace activity logs
	// For now, a placeholder implementation
	fmt.Println("enforceIdleTimeout: checking workspace idle times")
	return nil
}

// enforceAbsoluteTimeout terminates workspaces that have been running too long.
func (pe *PolicyEngine) enforceAbsoluteTimeout(ctx context.Context) error {
	// Query workspaces with absolute TTL policy
	rows, err := pe.db.QueryContext(ctx, `
		SELECT workspace_id, created_at
		FROM workspaces
		WHERE ttl_policy = $1 AND desired_state != $2 AND created_at < NOW() - INTERVAL '24 hours'
		LIMIT 100
	`, "absolute-time", "terminated")
	if err != nil {
		return fmt.Errorf("failed to query workspaces: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var workspaceID string
		var createdAt time.Time

		if err := rows.Scan(&workspaceID, &createdAt); err != nil {
			fmt.Printf("failed to scan workspace: %v\n", err)
			continue
		}

		// Mark workspace for termination
		if _, err := pe.db.ExecContext(ctx, `
			UPDATE workspaces
			SET desired_state = $1, updated_at = NOW()
			WHERE workspace_id = $2
		`, "terminated", workspaceID); err != nil {
			fmt.Printf("failed to terminate workspace %s: %v\n", workspaceID, err)
		}
	}

	return rows.Err()
}

// TTLPolicy defines how long a workspace should live.
type TTLPolicy string

const (
	TTLIdleTime     TTLPolicy = "idle-time"
	TTLAbsoluteTime TTLPolicy = "absolute-time"
	TTLManual       TTLPolicy = "manual"
)

// IsValid checks if the policy is valid.
func (p TTLPolicy) IsValid() bool {
	switch p {
	case TTLIdleTime, TTLAbsoluteTime, TTLManual:
		return true
	}
	return false
}
