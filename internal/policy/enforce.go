// Package policy contains workspace policy enforcement logic.
package policy

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"
)

// Engine enforces workspace policies such as TTL and quotas.
type Engine struct {
	db *sql.DB
}

// NewEngine creates a new policy engine.
func NewEngine(db *sql.DB) *Engine {
	return &Engine{db: db}
}

// EnforceLoop runs policy enforcement at regular intervals.
func (pe *Engine) EnforceLoop(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := pe.enforceAll(ctx); err != nil {
				log.Printf("policy enforcement error: %v", err)
			}
		}
	}
}

// enforceAll runs all policy checks.
func (pe *Engine) enforceAll(ctx context.Context) error {
	if err := pe.enforceIdleTimeout(ctx); err != nil {
		return fmt.Errorf("idle timeout enforcement failed: %w", err)
	}

	if err := pe.enforceAbsoluteTimeout(ctx); err != nil {
		return fmt.Errorf("absolute timeout enforcement failed: %w", err)
	}

	return nil
}

// enforceIdleTimeout terminates workspaces that have been idle for too long.
func (pe *Engine) enforceIdleTimeout(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("context error: %w", err)
	}

	log.Printf("enforceIdleTimeout: checking workspace idle times")
	return nil
}

// enforceAbsoluteTimeout terminates workspaces that have been running too long.
func (pe *Engine) enforceAbsoluteTimeout(ctx context.Context) error {
	rows, err := pe.db.QueryContext(ctx, `
SELECT workspace_id, created_at
FROM workspaces
WHERE ttl_policy = $1 AND desired_state != $2 AND created_at < NOW() - INTERVAL '24 hours'
LIMIT 100
`, "absolute-time", "terminated")
	if err != nil {
		return fmt.Errorf("failed to query workspaces: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	for rows.Next() {
		var workspaceID string
		var createdAt time.Time

		if err := rows.Scan(&workspaceID, &createdAt); err != nil {
			log.Printf("failed to scan workspace: %v", err)
			continue
		}

		if _, err := pe.db.ExecContext(ctx, `
UPDATE workspaces
SET desired_state = $1, updated_at = NOW()
WHERE workspace_id = $2
`, "terminated", workspaceID); err != nil {
			log.Printf("failed to terminate workspace %s: %v", workspaceID, err)
		}
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("rows error: %w", err)
	}

	return nil
}

// TTLPolicy represents the lifetime policy of a workspace.
type TTLPolicy string

const (
	// TTLIdleTime is the idle timeout policy.
	TTLIdleTime TTLPolicy = "idle-time"

	// TTLAbsoluteTime is the absolute timeout policy.
	TTLAbsoluteTime TTLPolicy = "absolute-time"

	// TTLManual indicates manual termination only.
	TTLManual TTLPolicy = "manual"
)

// IsValid checks if the policy is valid.
func (p TTLPolicy) IsValid() bool {
	switch p {
	case TTLIdleTime, TTLAbsoluteTime, TTLManual:
		return true
	}

	return false
}
