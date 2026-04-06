package database

import (
	"context"
	"database/sql"
	"fmt"
	"log"
)

// Migrate runs all database migrations.
func Migrate(ctx context.Context, db *sql.DB) error {
	migrations := []string{
		schemaMigration001,
		schemaMigration002,
		schemaMigration003,
	}

	// Create migrations table if it doesn't exist
	if _, err := db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			id SERIAL PRIMARY KEY,
			version INT UNIQUE NOT NULL,
			applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`); err != nil {
		return fmt.Errorf("failed to create schema_migrations table: %w", err)
	}

	// Run each migration
	for i, migration := range migrations {
		version := i + 1
		var count int
		if err := db.QueryRowContext(
			ctx,
			"SELECT COUNT(*) FROM schema_migrations WHERE version = $1",
			version,
		).Scan(&count); err != nil {
			return fmt.Errorf("failed to check migration version %d: %w", version, err)
		}

		if count > 0 {
			continue // Migration already applied
		}

		if _, err := db.ExecContext(ctx, migration); err != nil {
			return fmt.Errorf("failed to run migration version %d: %w", version, err)
		}

		if _, err := db.ExecContext(ctx, "INSERT INTO schema_migrations (version) VALUES ($1)", version); err != nil {
			return fmt.Errorf("failed to record migration version %d: %w", version, err)
		}

		log.Printf("Applied migration version %d", version)
	}

	return nil
}

const schemaMigration001 = `
CREATE TABLE IF NOT EXISTS users (
	id SERIAL PRIMARY KEY,
	github_id VARCHAR(255) UNIQUE NOT NULL,
	github_username VARCHAR(255) NOT NULL,
	github_token TEXT NOT NULL,
	token_expires_at TIMESTAMP,
	preferred_region VARCHAR(50),
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS runners (
	id SERIAL PRIMARY KEY,
	runner_id VARCHAR(255) UNIQUE NOT NULL,
	status VARCHAR(50) NOT NULL DEFAULT 'offline',
	max_concurrent INT NOT NULL DEFAULT 10,
	current_count INT NOT NULL DEFAULT 0,
	region VARCHAR(50),
	cost_tier VARCHAR(50),
	container_runtime VARCHAR(50),
	last_heartbeat TIMESTAMP,
	cert_fingerprint VARCHAR(255),
	public_key TEXT,
	operator VARCHAR(50),
	registered_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS workspaces (
	id SERIAL PRIMARY KEY,
	workspace_id VARCHAR(255) UNIQUE NOT NULL,
	owner_id VARCHAR(255) NOT NULL,
	repo_owner VARCHAR(255) NOT NULL,
	repo_name VARCHAR(255) NOT NULL,
	repo_url VARCHAR(512) NOT NULL,
	ref VARCHAR(255) NOT NULL,
	devcontainer_config JSONB,
	workspace_settings JSONB,
	desired_state VARCHAR(50) NOT NULL DEFAULT 'stopped',
	actual_state VARCHAR(50) NOT NULL DEFAULT 'stopped',
	runner_id VARCHAR(255),
	connection_url VARCHAR(512),
	initial_startup TIMESTAMP,
	paused_at TIMESTAMP,
	ttl_policy VARCHAR(50),
	labels JSONB,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY (owner_id) REFERENCES users(github_id)
);

CREATE TABLE IF NOT EXISTS events (
	id SERIAL PRIMARY KEY,
	event_id VARCHAR(255) UNIQUE NOT NULL,
	timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	event_type VARCHAR(100) NOT NULL,
	workspace_id VARCHAR(255),
	runner_id VARCHAR(255),
	user_id VARCHAR(255),
	actor VARCHAR(255),
	details JSONB,
	severity VARCHAR(20),
	FOREIGN KEY (workspace_id) REFERENCES workspaces(workspace_id) ON DELETE SET NULL
);

CREATE TABLE IF NOT EXISTS runner_capabilities (
	id SERIAL PRIMARY KEY,
	runner_id VARCHAR(255) NOT NULL,
	feature VARCHAR(100) NOT NULL,
	FOREIGN KEY (runner_id) REFERENCES runners(runner_id) ON DELETE CASCADE,
	UNIQUE (runner_id, feature)
);
`

const schemaMigration002 = `
CREATE INDEX IF NOT EXISTS idx_users_github_id ON users(github_id);
CREATE INDEX IF NOT EXISTS idx_workspaces_owner_id ON workspaces(owner_id);
CREATE INDEX IF NOT EXISTS idx_workspaces_workspace_id ON workspaces(workspace_id);
CREATE INDEX IF NOT EXISTS idx_workspaces_runner_id ON workspaces(runner_id);
CREATE INDEX IF NOT EXISTS idx_workspaces_desired_state ON workspaces(desired_state);
CREATE INDEX IF NOT EXISTS idx_runners_status ON runners(status);
CREATE INDEX IF NOT EXISTS idx_runners_runner_id ON runners(runner_id);
CREATE INDEX IF NOT EXISTS idx_events_event_type ON events(event_type);
CREATE INDEX IF NOT EXISTS idx_events_timestamp ON events(timestamp);
CREATE INDEX IF NOT EXISTS idx_events_workspace_id ON events(workspace_id);
CREATE INDEX IF NOT EXISTS idx_events_user_id ON events(user_id);
`

const schemaMigration003 = `
-- Add provider support to users table
ALTER TABLE users ADD COLUMN IF NOT EXISTS provider VARCHAR(50) DEFAULT 'github' NOT NULL;
ALTER TABLE users ADD COLUMN IF NOT EXISTS provider_user_id VARCHAR(255);
ALTER TABLE users ADD COLUMN IF NOT EXISTS username VARCHAR(255);
ALTER TABLE users ADD COLUMN IF NOT EXISTS email VARCHAR(255);
ALTER TABLE users ADD COLUMN IF NOT EXISTS name VARCHAR(255);

-- Migrate existing GitHub users to provider model
UPDATE users
SET provider = 'github', provider_user_id = github_id, username = github_username
WHERE provider_user_id IS NULL AND github_id IS NOT NULL;

-- Add composite unique constraint for provider + provider_user_id
ALTER TABLE users ADD CONSTRAINT IF NOT EXISTS unique_provider_user UNIQUE (provider, provider_user_id);

-- Drop old GitHub-specific columns after migration (optional, can be kept for backward compatibility)
-- ALTER TABLE users DROP COLUMN github_token;
-- ALTER TABLE users DROP COLUMN token_expires_at;

-- Add provider support to workspaces table
ALTER TABLE workspaces ADD COLUMN IF NOT EXISTS owner_provider VARCHAR(50) DEFAULT 'github' NOT NULL;
ALTER TABLE workspaces ADD COLUMN IF NOT EXISTS owner_provider_id VARCHAR(255);
ALTER TABLE workspaces ADD COLUMN IF NOT EXISTS repo_provider VARCHAR(50) DEFAULT 'github' NOT NULL;

-- Create index for provider lookups
CREATE INDEX IF NOT EXISTS idx_users_provider_id ON users(provider, provider_user_id);
CREATE INDEX IF NOT EXISTS idx_workspaces_owner_provider_id ON workspaces(owner_provider, owner_provider_id);
CREATE INDEX IF NOT EXISTS idx_workspaces_repo_provider ON workspaces(repo_provider);
`
