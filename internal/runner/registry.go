// Package runner provides runner registry and scheduling support.
package runner

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// Registry manages runner registration and lifecycle.
type Registry struct {
	db *sql.DB
}

// NewRegistry creates a new runner registry.
func NewRegistry(db *sql.DB) *Registry {
	return &Registry{db: db}
}

// Register registers a new runner with the control plane.
func (r *Registry) Register(ctx context.Context, runnerID string, maxConcurrent int, tags map[string]string) error {
	_, err := r.db.ExecContext(ctx, `
INSERT INTO runners (runner_id, status, max_concurrent, region, cost_tier, container_runtime, registered_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW())
ON CONFLICT (runner_id) DO UPDATE
SET status = $2, max_concurrent = $3, region = $4, cost_tier = $5, container_runtime = $6, updated_at = NOW()
`,
		runnerID, "online", maxConcurrent,
		tags["region"], tags["cost_tier"], tags["container_runtime"],
	)
	if err != nil {
		return fmt.Errorf("register runner %q: %w", runnerID, err)
	}

	return nil
}

// Heartbeat records a heartbeat from a runner.
func (r *Registry) Heartbeat(ctx context.Context, runnerID string, currentCount int) error {
	_, err := r.db.ExecContext(ctx, `
UPDATE runners
SET last_heartbeat = NOW(), current_count = $1, updated_at = NOW()
WHERE runner_id = $2
`, currentCount, runnerID)
	if err != nil {
		return fmt.Errorf("heartbeat runner %q: %w", runnerID, err)
	}

	return nil
}

// GetRunner retrieves a runner by ID.
func (r *Registry) GetRunner(ctx context.Context, runnerID string) (*Runner, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, runner_id, status, max_concurrent, current_count,
		       region, cost_tier, container_runtime, last_heartbeat,
		       cert_fingerprint, public_key, operator, registered_at, updated_at
WHERE runner_id = $1
`, runnerID)

	var runner Runner
	var region, costTier, containerRuntime, certFingerprint, publicKey, operator sql.NullString
	var lastHeartbeat sql.NullTime

	err := row.Scan(
		&runner.ID, &runner.RunnerID, &runner.Status, &runner.MaxConcurrent, &runner.CurrentCount,
		&region, &costTier, &containerRuntime, &lastHeartbeat,
		&certFingerprint, &publicKey, &operator, &runner.RegisteredAt, &runner.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get runner %q: %w", runnerID, err)
	}

	if region.Valid {
		runner.Region = &region.String
	}
	if costTier.Valid {
		runner.CostTier = &costTier.String
	}
	if containerRuntime.Valid {
		runner.ContainerRuntime = &containerRuntime.String
	}
	if lastHeartbeat.Valid {
		runner.LastHeartbeat = &lastHeartbeat.Time
	}
	if certFingerprint.Valid {
		runner.CertFingerprint = &certFingerprint.String
	}
	if publicKey.Valid {
		runner.PublicKey = &publicKey.String
	}
	if operator.Valid {
		runner.Operator = &operator.String
	}

	return &runner, nil
}

const (
	listRunnersQuery = `
SELECT id, runner_id, status, max_concurrent, current_count,
       region, cost_tier, container_runtime, last_heartbeat,
       cert_fingerprint, public_key, operator,
       registered_at, updated_at
FROM runners
ORDER BY registered_at DESC
`
	listRunnersStatusQuery = `
SELECT id, runner_id, status, max_concurrent, current_count,
       region, cost_tier, container_runtime, last_heartbeat,
       cert_fingerprint, public_key, operator,
       registered_at, updated_at
FROM runners
WHERE status = $1
ORDER BY registered_at DESC
`
)

// ListRunners lists all runners with the given status.
func (r *Registry) ListRunners(ctx context.Context, status string) ([]*Runner, error) {
	var query string
	var args []interface{}

	if status == "" {
		query = listRunnersQuery
	} else {
		query = listRunnersStatusQuery
		args = []interface{}{status}
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list runners query (status=%q): %w", status, err)
	}
	defer func() {
		_ = rows.Close()
	}()

	var runners []*Runner

	for rows.Next() {
		var runner Runner
		var region, costTier, containerRuntime, certFingerprint, publicKey, operator sql.NullString
		var lastHeartbeat sql.NullTime

		if err := rows.Scan(
			&runner.ID, &runner.RunnerID, &runner.Status, &runner.MaxConcurrent, &runner.CurrentCount,
			&region, &costTier, &containerRuntime, &lastHeartbeat,
			&certFingerprint, &publicKey, &operator, &runner.RegisteredAt, &runner.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("list runners scan: %w", err)
		}

		if region.Valid {
			runner.Region = &region.String
		}
		if costTier.Valid {
			runner.CostTier = &costTier.String
		}
		if containerRuntime.Valid {
			runner.ContainerRuntime = &containerRuntime.String
		}
		if lastHeartbeat.Valid {
			runner.LastHeartbeat = &lastHeartbeat.Time
		}
		if certFingerprint.Valid {
			runner.CertFingerprint = &certFingerprint.String
		}
		if publicKey.Valid {
			runner.PublicKey = &publicKey.String
		}
		if operator.Valid {
			runner.Operator = &operator.String
		}

		runners = append(runners, &runner)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list runners rows: %w", err)
	}

	return runners, nil
}

// SetStatus changes the status of a runner.
func (r *Registry) SetStatus(ctx context.Context, runnerID, status string) error {
	_, err := r.db.ExecContext(ctx, `
UPDATE runners
SET status = $1, updated_at = NOW()
WHERE runner_id = $2
`, status, runnerID)
	if err != nil {
		return fmt.Errorf("set runner %q status to %q: %w", runnerID, status, err)
	}

	return nil
}

// Runner represents a compute node in the system.
type Runner struct {
	ID               int
	RunnerID         string
	Status           string // "online", "draining", "offline"
	MaxConcurrent    int
	CurrentCount     int
	Region           *string
	CostTier         *string
	ContainerRuntime *string
	LastHeartbeat    *time.Time
	CertFingerprint  *string
	PublicKey        *string
	Operator         *string
	RegisteredAt     time.Time
	UpdatedAt        time.Time
}

// IsOnline checks if the runner is currently online.
func (r *Runner) IsOnline() bool {
	return r.Status == "online"
}

// HasCapacity checks if the runner has capacity to accept more workspaces.
func (r *Runner) HasCapacity() bool {
	return r.CurrentCount < r.MaxConcurrent
}

// IsHealthy checks if the runner is healthy based on heartbeat.
func (r *Runner) IsHealthy(maxHeartbeatAge time.Duration) bool {
	if r.LastHeartbeat == nil {
		return false
	}

	return time.Since(*r.LastHeartbeat) < maxHeartbeatAge
}
