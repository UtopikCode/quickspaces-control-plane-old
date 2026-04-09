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
		schemaMigration004,
		schemaMigration005,
		schemaMigration006,
		schemaMigration007,
		schemaMigration008,
		schemaMigration009,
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

const schemaMigration004 = `
-- Create organization workspaces table for org-scoped workspace management
CREATE TABLE IF NOT EXISTS org_workspaces (
	id SERIAL PRIMARY KEY,
	workspace_id VARCHAR(255) UNIQUE NOT NULL,
	org_id VARCHAR(255) NOT NULL,
	name VARCHAR(255) NOT NULL,
	slug VARCHAR(255) NOT NULL,
	description TEXT,
	status VARCHAR(50) NOT NULL DEFAULT 'active',
	type VARCHAR(50) NOT NULL DEFAULT 'default',
	owner_id VARCHAR(255) NOT NULL,
	owner_role VARCHAR(50) NOT NULL DEFAULT 'owner',
	policies JSONB,
	metadata JSONB,
	created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	UNIQUE (org_id, slug)
);

-- Create indexes for org_workspaces
CREATE INDEX IF NOT EXISTS idx_org_workspaces_org_id ON org_workspaces(org_id);
CREATE INDEX IF NOT EXISTS idx_org_workspaces_workspace_id ON org_workspaces(workspace_id);
CREATE INDEX IF NOT EXISTS idx_org_workspaces_owner_id ON org_workspaces(owner_id);
CREATE INDEX IF NOT EXISTS idx_org_workspaces_status ON org_workspaces(status);
CREATE INDEX IF NOT EXISTS idx_org_workspaces_type ON org_workspaces(type);
CREATE INDEX IF NOT EXISTS idx_org_workspaces_created_at ON org_workspaces(created_at);
`

const schemaMigration005 = `
-- Create organizations table (trust boundary, billing, governance)
CREATE TABLE IF NOT EXISTS organizations (
	id SERIAL PRIMARY KEY,
	org_id VARCHAR(255) UNIQUE NOT NULL,
	name VARCHAR(255) NOT NULL,
	slug VARCHAR(255) UNIQUE NOT NULL,
	description TEXT,
	owner_id VARCHAR(255) NOT NULL,
	status VARCHAR(50) NOT NULL DEFAULT 'active',
	billing_contact VARCHAR(255),
	auth_providers JSONB DEFAULT '[]'::JSONB,
	created_by VARCHAR(255) NOT NULL,
	created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY (owner_id) REFERENCES users(provider_user_id) ON DELETE CASCADE,
	FOREIGN KEY (created_by) REFERENCES users(provider_user_id) ON DELETE RESTRICT
);

-- Create organization_members table (membership and RBAC)
CREATE TABLE IF NOT EXISTS organization_members (
	id SERIAL PRIMARY KEY,
	org_id VARCHAR(255) NOT NULL,
	user_id VARCHAR(255) NOT NULL,
	role VARCHAR(50) NOT NULL,  -- owner, admin, operator, editor, viewer
	invited_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	joined_at TIMESTAMP,
	FOREIGN KEY (org_id) REFERENCES organizations(org_id) ON DELETE CASCADE,
	FOREIGN KEY (user_id) REFERENCES users(provider_user_id) ON DELETE CASCADE,
	UNIQUE (org_id, user_id)
);

-- Create indexes for efficient querying
CREATE INDEX IF NOT EXISTS idx_organizations_slug ON organizations(slug);
CREATE INDEX IF NOT EXISTS idx_organizations_owner_id ON organizations(owner_id);
CREATE INDEX IF NOT EXISTS idx_organizations_status ON organizations(status);
CREATE INDEX IF NOT EXISTS idx_organization_members_org_id ON organization_members(org_id);
CREATE INDEX IF NOT EXISTS idx_organization_members_user_id ON organization_members(user_id);
CREATE INDEX IF NOT EXISTS idx_organization_members_role ON organization_members(role);
`

const schemaMigration006 = `
-- Create providers table (cloud provider integration)
CREATE TABLE IF NOT EXISTS providers (
	id SERIAL PRIMARY KEY,
	provider_id VARCHAR(255) UNIQUE NOT NULL,
	org_id VARCHAR(255) NOT NULL,
	type VARCHAR(50) NOT NULL,  -- aws, azure, proxmox, gcp, digitalocean
	name VARCHAR(255) NOT NULL,
	region VARCHAR(100),
	status VARCHAR(50) NOT NULL DEFAULT 'active',  -- active, degraded, offline
	cost_tier VARCHAR(50) NOT NULL DEFAULT 'standard',  -- standard, premium, enterprise
	capabilities JSONB DEFAULT '[]'::JSONB,  -- List of capabilities (e.g., ["ec2", "lambda", "s3"])
	credentials JSONB,  -- Encrypted credentials stored here
	metadata JSONB DEFAULT '{}'::JSONB,
	last_health_check TIMESTAMP,
	health_data JSONB DEFAULT '{}'::JSONB,  -- ProviderHealth snapshot
	created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY (org_id) REFERENCES organizations(org_id) ON DELETE CASCADE,
	UNIQUE (org_id, name)  -- Prevent duplicate provider names per org
);

-- Create indexes for efficient querying
CREATE INDEX IF NOT EXISTS idx_providers_org_id ON providers(org_id);
CREATE INDEX IF NOT EXISTS idx_providers_type ON providers(type);
CREATE INDEX IF NOT EXISTS idx_providers_status ON providers(status);
CREATE INDEX IF NOT EXISTS idx_providers_org_id_type ON providers(org_id, type);
`

const schemaMigration007 = `
-- Create service_principals table (non-human identities for CI/CD automation)
CREATE TABLE IF NOT EXISTS service_principals (
	id SERIAL PRIMARY KEY,
	principal_id VARCHAR(255) UNIQUE NOT NULL,
	org_id VARCHAR(255) NOT NULL,
	name VARCHAR(255) NOT NULL,
	description TEXT,
	status VARCHAR(50) NOT NULL DEFAULT 'active',  -- active, revoked
	scopes JSONB NOT NULL DEFAULT '[]'::JSONB,  -- List of scopes (e.g., ["workspace:read", "workspace:create"])
	expires_at TIMESTAMP,  -- NULL means no expiration
	created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY (org_id) REFERENCES organizations(org_id) ON DELETE CASCADE,
	UNIQUE (org_id, name)  -- Prevent duplicate principal names per org
);

-- Create principal_tokens table (API tokens for service principals)
CREATE TABLE IF NOT EXISTS principal_tokens (
	id SERIAL PRIMARY KEY,
	token_id VARCHAR(255) UNIQUE NOT NULL,
	principal_id VARCHAR(255) NOT NULL,
	hash TEXT NOT NULL,  -- Argon2id hash of the token
	created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	expires_at TIMESTAMP NOT NULL,
	revoked_at TIMESTAMP,
	last_used_at TIMESTAMP,
	FOREIGN KEY (principal_id) REFERENCES service_principals(principal_id) ON DELETE CASCADE
);

-- Create indexes for efficient querying
CREATE INDEX IF NOT EXISTS idx_service_principals_org_id ON service_principals(org_id);
CREATE INDEX IF NOT EXISTS idx_service_principals_status ON service_principals(status);
CREATE INDEX IF NOT EXISTS idx_service_principals_expires_at ON service_principals(expires_at);
CREATE INDEX IF NOT EXISTS idx_principal_tokens_principal_id ON principal_tokens(principal_id);
CREATE INDEX IF NOT EXISTS idx_principal_tokens_expires_at ON principal_tokens(expires_at);
CREATE INDEX IF NOT EXISTS idx_principal_tokens_revoked_at ON principal_tokens(revoked_at);
`

const schemaMigration008 = `
-- Create saml_configs table (SAML 2.0 authentication configuration)
CREATE TABLE IF NOT EXISTS saml_configs (
	id SERIAL PRIMARY KEY,
	config_id VARCHAR(255) UNIQUE NOT NULL,
	org_id VARCHAR(255) NOT NULL,
	provider_name VARCHAR(255) NOT NULL,
	idp_metadata_url VARCHAR(512),
	idp_metadata_xml TEXT,  -- Cached metadata XML
	entity_id VARCHAR(512) NOT NULL,
	acs VARCHAR(512) NOT NULL,  -- Assertion Consumer Service URL
	certificate TEXT NOT NULL,  -- X.509 PEM
	private_key TEXT NOT NULL,  -- PEM
	status VARCHAR(50) NOT NULL DEFAULT 'active',  -- active, inactive
	name_id_format VARCHAR(255),
	attribute_mappings JSONB DEFAULT '{}'::JSONB,
	created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	last_metadata_sync TIMESTAMP,
	FOREIGN KEY (org_id) REFERENCES organizations(org_id) ON DELETE CASCADE
);

-- Create oidc_configs table (OpenID Connect authentication configuration)
CREATE TABLE IF NOT EXISTS oidc_configs (
	id SERIAL PRIMARY KEY,
	config_id VARCHAR(255) UNIQUE NOT NULL,
	org_id VARCHAR(255) NOT NULL,
	provider_name VARCHAR(255) NOT NULL,
	discovery_url VARCHAR(512) NOT NULL,
	client_id VARCHAR(255) NOT NULL,
	client_secret TEXT NOT NULL,  -- Encrypted in storage
	scopes JSONB DEFAULT '["openid", "profile", "email"]'::JSONB,
	redirect_uri VARCHAR(512) NOT NULL,
	status VARCHAR(50) NOT NULL DEFAULT 'active',  -- active, inactive
	authentication_timeout INT DEFAULT 300,
	token_endpoint_auth VARCHAR(100),
	userinfo_endpoint_auth VARCHAR(100),
	claim_mappings JSONB DEFAULT '{}'::JSONB,
	created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	last_discovery_sync TIMESTAMP,
	FOREIGN KEY (org_id) REFERENCES organizations(org_id) ON DELETE CASCADE
);

-- Create indexes for efficient querying
CREATE INDEX IF NOT EXISTS idx_saml_configs_org_id ON saml_configs(org_id);
CREATE INDEX IF NOT EXISTS idx_saml_configs_status ON saml_configs(status);
CREATE INDEX IF NOT EXISTS idx_oidc_configs_org_id ON oidc_configs(org_id);
CREATE INDEX IF NOT EXISTS idx_oidc_configs_status ON oidc_configs(status);
`

const schemaMigration009 = `
-- Add org_id column to workspaces table for organization enforcement
ALTER TABLE IF EXISTS workspaces ADD COLUMN org_id VARCHAR(255);

-- Add foreign key constraint to organizations table
ALTER TABLE IF EXISTS workspaces
	ADD CONSTRAINT fk_workspaces_org_id 
	FOREIGN KEY (org_id) REFERENCES organizations(org_id) ON DELETE CASCADE;

-- Create index for efficient org-scoped queries
CREATE INDEX IF NOT EXISTS idx_workspaces_org_id ON workspaces(org_id);

-- Update existing workspaces: if org_id is null, set to a placeholder
-- In production, you should manually set org_id values for existing workspaces
UPDATE workspaces SET org_id = 'org-default' WHERE org_id IS NULL;

-- Make org_id NOT NULL for future inserts
ALTER TABLE workspaces ALTER COLUMN org_id SET NOT NULL;
`
