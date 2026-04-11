// Package database provides database connection helpers and access to migrations.
package database

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/lib/pq" // register PostgreSQL driver
)

// DB defines the database interface for the control plane.
// v1 spec: minimal CRUD operations for Account, Workspace, Runner.
type DB interface {
	// Health
	Ping(ctx context.Context) error

	// Account operations
	GetAccountByID(ctx context.Context, accountID string) (*Account, error)
	GetAccountByProviderID(ctx context.Context, provider string, providerID interface{}) (*Account, error)
	GetAccountByGitHubID(ctx context.Context, githubID int64) (*Account, error) // deprecated; use GetAccountByProviderID
	CreateAccount(ctx context.Context, acc *Account) error
	UpdateAccount(ctx context.Context, acc *Account) error

	// Workspace operations
	GetWorkspaceByID(ctx context.Context, workspaceID string) (*Workspace, error)
	CreateWorkspace(ctx context.Context, ws *Workspace) error
	UpdateWorkspace(ctx context.Context, ws *Workspace) error
	DeleteWorkspace(ctx context.Context, workspaceID string) error
	ListWorkspacesByAccountID(ctx context.Context, accountID string) ([]*Workspace, error)
	ListWorkspacesByRunnerID(ctx context.Context, runnerID string) ([]*Workspace, error)

	// Runner operations
	GetRunnerByID(ctx context.Context, runnerID string) (*Runner, error)
	GetRunnerByRunnerID(ctx context.Context, userRunnerID string) (*Runner, error)
	CreateRunner(ctx context.Context, r *Runner) error
	UpdateRunner(ctx context.Context, r *Runner) error
	ListRunners(ctx context.Context) ([]*Runner, error)
	GetAvailableRunners(ctx context.Context) ([]*Runner, error)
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
