// Package database provides database connection helpers and access to migrations.
package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/UtopikCode/quickspaces-control-plane/internal/account"
	"github.com/UtopikCode/quickspaces-control-plane/internal/runner"
	"github.com/UtopikCode/quickspaces-control-plane/internal/workspace"
	_ "github.com/lib/pq" // register PostgreSQL driver
)

// DB defines the database interface for the control plane.
type DB interface {
	// Health
	Ping(ctx context.Context) error

	// Account operations
	GetAccountByID(ctx context.Context, accountID string) (*account.Account, error)
	CreateAccount(ctx context.Context, acc *account.Account) error
	UpdateAccount(ctx context.Context, acc *account.Account) error
	GetAccountByProvider(ctx context.Context, provider, providerUserID string) (*account.Account, error)

	// Workspace operations
	GetWorkspaceByID(ctx context.Context, workspaceID string) (*workspace.Workspace, error)
	CreateWorkspace(ctx context.Context, ws *workspace.Workspace) error
	UpdateWorkspace(ctx context.Context, ws *workspace.Workspace) error
	ListWorkspacesByAccountID(ctx context.Context, accountID string) ([]*workspace.Workspace, error)
	ListWorkspacesByRunnerID(ctx context.Context, runnerID string) ([]*workspace.Workspace, error)

	// Instruction operations
	CreateInstruction(ctx context.Context, instr *workspace.Instruction) error
	GetInstructionByID(ctx context.Context, instructionID string) (*workspace.Instruction, error)
	UpdateInstructionStatus(ctx context.Context, instructionID, status, errorMsg string) error
	GetPendingInstructionsForRunner(ctx context.Context, runnerID string) ([]*runner.Instruction, error)
	ListInstructionsForWorkspace(ctx context.Context, workspaceID string) ([]*workspace.Instruction, error)

	// Runner operations
	GetRunnerByID(ctx context.Context, runnerID string) (*runner.Runner, error)
	CreateRunner(ctx context.Context, r *runner.Runner) error
	UpdateRunner(ctx context.Context, r *runner.Runner) error
	ListRunners(ctx context.Context) ([]*runner.Runner, error)

	// Runner capability operations
	GetRunnerCapabilities(ctx context.Context, runnerID string) ([]runner.RunnerCapability, error)
	CreateRunnerCapability(ctx context.Context, cap *runner.RunnerCapability) error
	DeleteRunnerCapabilities(ctx context.Context, runnerID string) error

	// Heartbeat logging
	CreateRunnerHeartbeat(ctx context.Context, runnerID string, data json.RawMessage) error
	GetRunnerHeartbeats(ctx context.Context, runnerID string, limit int) ([]json.RawMessage, error)
}

// Open opens a connection to the database.
// dsn should be a PostgreSQL connection string, e.g.:
// "postgres://user:password@localhost/dbname?sslmode=disable"
func Open(dsn string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Test the connection
	if err := db.PingContext(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Set connection pool parameters
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)

	return db, nil
}
