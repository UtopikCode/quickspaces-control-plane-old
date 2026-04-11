package database

import (
	"context"
	"database/sql"
	"fmt"
	"log"
)

// InitSchema initializes the database schema for QuickSpaces v1.
// This function is idempotent and safe to call multiple times.
// It drops old schema tables (migration from old versions) and creates new v1 tables.
func InitSchema(ctx context.Context, db *sql.DB) error {
	// Drop old tables if they exist (migration from pre-v1 schema)
	if _, err := db.ExecContext(ctx, dropOldSchemaSQL); err != nil {
		log.Printf("Warning: failed to drop old schema (may not exist): %v", err)
		// Don't fail if dropping old schema fails - it might not exist
	}

	// Create new v1 schema
	if _, err := db.ExecContext(ctx, schemaSQL); err != nil {
		return fmt.Errorf("failed to initialize schema: %w", err)
	}
	log.Println("Database schema initialized successfully")
	return nil
}

// dropOldSchemaSQL drops old schema tables from pre-v1 versions
// This allows smooth migration from old schema to new v1 schema.
const dropOldSchemaSQL = `
-- Drop old tables in reverse dependency order
DROP TABLE IF EXISTS principal_tokens CASCADE;
DROP TABLE IF EXISTS service_principals CASCADE;
DROP TABLE IF EXISTS oidc_configs CASCADE;
DROP TABLE IF EXISTS saml_configs CASCADE;
DROP TABLE IF EXISTS org_providers CASCADE;
DROP TABLE IF EXISTS provider_credentials CASCADE;
DROP TABLE IF EXISTS providers CASCADE;
DROP TABLE IF EXISTS org_members CASCADE;
DROP TABLE IF EXISTS instructions CASCADE;
DROP TABLE IF EXISTS runner_heartbeats CASCADE;
DROP TABLE IF EXISTS runner_capabilities CASCADE;
DROP TABLE IF EXISTS org_workspaces CASCADE;
DROP TABLE IF EXISTS organizations CASCADE;
DROP TABLE IF EXISTS workspaces CASCADE;
DROP TABLE IF EXISTS runners CASCADE;
DROP TABLE IF EXISTS accounts CASCADE;
`

const schemaSQL = `
-- Accounts table: authenticated user identity
-- v1 spec: single source of truth for authenticated users
-- Supports multiple identity providers (GitHub, GitLab, OIDC, etc.)
CREATE TABLE IF NOT EXISTS accounts (
	id UUID PRIMARY KEY,
	provider VARCHAR(50) NOT NULL,  -- "github", "gitlab", "oidc", etc.
	provider_id VARCHAR(255) NOT NULL,  -- provider's unique user ID
	provider_user_id VARCHAR(255) NOT NULL,  -- provider's user ID in string form
	username VARCHAR(255) NOT NULL,  -- display name from provider
	email VARCHAR(255),  -- email from provider
	avatar_url VARCHAR(512),  -- avatar URL from provider
	oauth_token TEXT NOT NULL,  -- OAuth token; encrypted at rest
	token_expires_at TIMESTAMP,  -- token expiration
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	UNIQUE(provider, provider_id)  -- provider + ID uniqueness constraint
);

CREATE INDEX IF NOT EXISTS idx_accounts_provider_user ON accounts(provider, provider_user_id);
CREATE INDEX IF NOT EXISTS idx_accounts_provider_id ON accounts(provider, provider_id);

-- Runners table: compute nodes
-- v1 spec: register runners; they execute workspaces via adapters
CREATE TABLE IF NOT EXISTS runners (
	id UUID PRIMARY KEY,
	runner_id VARCHAR(255) UNIQUE NOT NULL,
	status VARCHAR(50) NOT NULL DEFAULT 'offline',
	last_heartbeat_at TIMESTAMP,
	max_concurrent_workspaces INT NOT NULL DEFAULT 10,
	tags JSONB NOT NULL,  -- { "region": "us-west-1", "container_runtime": "docker", ... }
	runner_secret_hash VARCHAR(255) NOT NULL,
	cert_fingerprint VARCHAR(255),
	public_key TEXT,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	CONSTRAINT ck_runners_status CHECK (status IN ('online', 'offline'))
);

CREATE INDEX IF NOT EXISTS idx_runners_status ON runners(status);
CREATE INDEX IF NOT EXISTS idx_runners_last_heartbeat_at ON runners(last_heartbeat_at);

-- Workspaces table: core persistent entity
-- v1 spec: Account → Workspace → Runner
-- desired_state set by control plane; actual_state only from runner reports
CREATE TABLE IF NOT EXISTS workspaces (
	id UUID PRIMARY KEY,
	account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
	source_type VARCHAR(50) NOT NULL,  -- "github_repo" (v1 only value)
	source_config JSONB NOT NULL,      -- { "owner": "...", "name": "...", "ref": "...", "url": "..." }
	adapter_type VARCHAR(100) NOT NULL, -- "docker", "podman", "vm", etc.
	runtime_config JSONB NOT NULL,      -- { "memory_mb": 2048, "cpu_cores": 2, ... }
	desired_state VARCHAR(50) NOT NULL DEFAULT 'created',
	actual_state VARCHAR(50) NOT NULL DEFAULT 'created',
	runner_id UUID REFERENCES runners(id) ON DELETE SET NULL,
	connection_url VARCHAR(512),
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	CONSTRAINT ck_workspaces_desired_state CHECK (desired_state IN ('created', 'running', 'paused', 'stopped')),
	CONSTRAINT ck_workspaces_actual_state CHECK (actual_state IN ('created', 'running', 'paused', 'stopped')),
	UNIQUE(account_id, source_type, source_config)
);

CREATE INDEX IF NOT EXISTS idx_workspaces_account_id ON workspaces(account_id);
CREATE INDEX IF NOT EXISTS idx_workspaces_desired_state ON workspaces(desired_state);
CREATE INDEX IF NOT EXISTS idx_workspaces_actual_state ON workspaces(actual_state);
CREATE INDEX IF NOT EXISTS idx_workspaces_runner_id ON workspaces(runner_id);
CREATE INDEX IF NOT EXISTS idx_workspaces_updated_at ON workspaces(updated_at);
`
