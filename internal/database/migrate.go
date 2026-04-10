package database

import (
	"context"
	"database/sql"
	"fmt"
	"log"
)

// InitSchema initializes the database schema with all tables.
// This function is idempotent and safe to call multiple times.
func InitSchema(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, schemaSQL); err != nil {
		return fmt.Errorf("failed to initialize schema: %w", err)
	}
	log.Println("Database schema initialized successfully")
	return nil
}

const schemaSQL = `
-- Users table (GitHub, GitLab, OIDC, SAML authentication)
CREATE TABLE IF NOT EXISTS users (
	id SERIAL PRIMARY KEY,
	github_id VARCHAR(255),
	github_username VARCHAR(255),
	github_token TEXT,
	token_expires_at TIMESTAMP,
	preferred_region VARCHAR(50),
	provider VARCHAR(50) DEFAULT 'github' NOT NULL,
	provider_user_id VARCHAR(255),
	username VARCHAR(255),
	email VARCHAR(255),
	name VARCHAR(255),
	avatar_url VARCHAR(512),
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	UNIQUE (provider, provider_user_id)
);

-- Runners table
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

-- Runner capabilities
CREATE TABLE IF NOT EXISTS runner_capabilities (
	id SERIAL PRIMARY KEY,
	runner_id VARCHAR(255) NOT NULL,
	feature VARCHAR(100) NOT NULL,
	FOREIGN KEY (runner_id) REFERENCES runners(runner_id) ON DELETE CASCADE,
	UNIQUE (runner_id, feature)
);

-- Workspaces table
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
	owner_provider VARCHAR(50) DEFAULT 'github' NOT NULL,
	owner_provider_id VARCHAR(255),
	repo_provider VARCHAR(50) DEFAULT 'github' NOT NULL,
	org_id VARCHAR(255),
	owner_type VARCHAR(50) DEFAULT 'user' NOT NULL,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	CONSTRAINT ck_workspaces_owner_type CHECK (owner_type IN ('user', 'org'))
);

-- Workspace instructions
CREATE TABLE IF NOT EXISTS workspace_instructions (
	id SERIAL PRIMARY KEY,
	instruction_id VARCHAR(255) UNIQUE NOT NULL,
	workspace_id VARCHAR(255) NOT NULL,
	action VARCHAR(100) NOT NULL,
	state VARCHAR(50) NOT NULL DEFAULT 'pending',
	payload JSONB NOT NULL,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	completed_at TIMESTAMP,
	FOREIGN KEY (workspace_id) REFERENCES workspaces(workspace_id) ON DELETE CASCADE
);

-- Runner heartbeats
CREATE TABLE IF NOT EXISTS runner_heartbeats (
	id SERIAL PRIMARY KEY,
	runner_id VARCHAR(255) NOT NULL,
	workspace_id VARCHAR(255),
	status VARCHAR(50) NOT NULL,
	available_capacity INT,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY (runner_id) REFERENCES runners(runner_id) ON DELETE CASCADE
);

-- Events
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

-- Organizations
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

-- Organization members
CREATE TABLE IF NOT EXISTS organization_members (
	id SERIAL PRIMARY KEY,
	org_id VARCHAR(255) NOT NULL,
	user_id VARCHAR(255) NOT NULL,
	role VARCHAR(50) NOT NULL,
	invited_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	joined_at TIMESTAMP,
	FOREIGN KEY (org_id) REFERENCES organizations(org_id) ON DELETE CASCADE,
	FOREIGN KEY (user_id) REFERENCES users(provider_user_id) ON DELETE CASCADE,
	UNIQUE (org_id, user_id)
);

-- Organization workspaces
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
	UNIQUE (org_id, slug),
	FOREIGN KEY (org_id) REFERENCES organizations(org_id) ON DELETE CASCADE
);

-- Cloud providers
CREATE TABLE IF NOT EXISTS providers (
	id SERIAL PRIMARY KEY,
	provider_id VARCHAR(255) UNIQUE NOT NULL,
	org_id VARCHAR(255) NOT NULL,
	type VARCHAR(50) NOT NULL,
	name VARCHAR(255) NOT NULL,
	region VARCHAR(100),
	status VARCHAR(50) NOT NULL DEFAULT 'active',
	cost_tier VARCHAR(50) NOT NULL DEFAULT 'standard',
	capabilities JSONB DEFAULT '[]'::JSONB,
	credentials JSONB,
	metadata JSONB DEFAULT '{}'::JSONB,
	last_health_check TIMESTAMP,
	health_data JSONB DEFAULT '{}'::JSONB,
	created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	UNIQUE (org_id, name),
	FOREIGN KEY (org_id) REFERENCES organizations(org_id) ON DELETE CASCADE
);

-- Service principals
CREATE TABLE IF NOT EXISTS service_principals (
	id SERIAL PRIMARY KEY,
	principal_id VARCHAR(255) UNIQUE NOT NULL,
	org_id VARCHAR(255) NOT NULL,
	name VARCHAR(255) NOT NULL,
	description TEXT,
	status VARCHAR(50) NOT NULL DEFAULT 'active',
	scopes JSONB NOT NULL DEFAULT '[]'::JSONB,
	expires_at TIMESTAMP,
	created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	UNIQUE (org_id, name),
	FOREIGN KEY (org_id) REFERENCES organizations(org_id) ON DELETE CASCADE
);

-- Principal tokens
CREATE TABLE IF NOT EXISTS principal_tokens (
	id SERIAL PRIMARY KEY,
	token_id VARCHAR(255) UNIQUE NOT NULL,
	principal_id VARCHAR(255) NOT NULL,
	hash TEXT NOT NULL,
	created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	expires_at TIMESTAMP NOT NULL,
	revoked_at TIMESTAMP,
	last_used_at TIMESTAMP,
	FOREIGN KEY (principal_id) REFERENCES service_principals(principal_id) ON DELETE CASCADE
);

-- SAML configurations
CREATE TABLE IF NOT EXISTS saml_configs (
	id SERIAL PRIMARY KEY,
	config_id VARCHAR(255) UNIQUE NOT NULL,
	org_id VARCHAR(255) NOT NULL,
	provider_name VARCHAR(255) NOT NULL,
	idp_metadata_url VARCHAR(512),
	idp_metadata_xml TEXT,
	entity_id VARCHAR(512) NOT NULL,
	acs VARCHAR(512) NOT NULL,
	certificate TEXT NOT NULL,
	private_key TEXT NOT NULL,
	status VARCHAR(50) NOT NULL DEFAULT 'active',
	name_id_format VARCHAR(255),
	attribute_mappings JSONB DEFAULT '{}'::JSONB,
	created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	last_metadata_sync TIMESTAMP,
	FOREIGN KEY (org_id) REFERENCES organizations(org_id) ON DELETE CASCADE
);

-- OIDC configurations
CREATE TABLE IF NOT EXISTS oidc_configs (
	id SERIAL PRIMARY KEY,
	config_id VARCHAR(255) UNIQUE NOT NULL,
	org_id VARCHAR(255) NOT NULL,
	provider_name VARCHAR(255) NOT NULL,
	discovery_url VARCHAR(512) NOT NULL,
	client_id VARCHAR(255) NOT NULL,
	client_secret TEXT NOT NULL,
	scopes JSONB DEFAULT '["openid", "profile", "email"]'::JSONB,
	redirect_uri VARCHAR(512) NOT NULL,
	status VARCHAR(50) NOT NULL DEFAULT 'active',
	authentication_timeout INT DEFAULT 300,
	token_endpoint_auth VARCHAR(100),
	userinfo_endpoint_auth VARCHAR(100),
	claim_mappings JSONB DEFAULT '{}'::JSONB,
	created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	last_discovery_sync TIMESTAMP,
	FOREIGN KEY (org_id) REFERENCES organizations(org_id) ON DELETE CASCADE
);

-- INDEXES
CREATE INDEX IF NOT EXISTS idx_users_github_id ON users(github_id);
CREATE INDEX IF NOT EXISTS idx_users_provider_id ON users(provider, provider_user_id);
CREATE INDEX IF NOT EXISTS idx_runners_status ON runners(status);
CREATE INDEX IF NOT EXISTS idx_runners_runner_id ON runners(runner_id);
CREATE INDEX IF NOT EXISTS idx_runner_capabilities_runner_id ON runner_capabilities(runner_id);
CREATE INDEX IF NOT EXISTS idx_workspaces_owner_id ON workspaces(owner_id);
CREATE INDEX IF NOT EXISTS idx_workspaces_workspace_id ON workspaces(workspace_id);
CREATE INDEX IF NOT EXISTS idx_workspaces_runner_id ON workspaces(runner_id);
CREATE INDEX IF NOT EXISTS idx_workspaces_desired_state ON workspaces(desired_state);
CREATE INDEX IF NOT EXISTS idx_workspaces_org_id ON workspaces(org_id);
CREATE INDEX IF NOT EXISTS idx_workspaces_owner_type ON workspaces(owner_type);
CREATE INDEX IF NOT EXISTS idx_workspace_instructions_workspace_id ON workspace_instructions(workspace_id);
CREATE INDEX IF NOT EXISTS idx_runner_heartbeats_runner_id ON runner_heartbeats(runner_id);
CREATE INDEX IF NOT EXISTS idx_runner_heartbeats_created_at ON runner_heartbeats(created_at);
CREATE INDEX IF NOT EXISTS idx_events_event_type ON events(event_type);
CREATE INDEX IF NOT EXISTS idx_events_timestamp ON events(timestamp);
CREATE INDEX IF NOT EXISTS idx_events_workspace_id ON events(workspace_id);
CREATE INDEX IF NOT EXISTS idx_events_user_id ON events(user_id);
CREATE INDEX IF NOT EXISTS idx_organizations_slug ON organizations(slug);
CREATE INDEX IF NOT EXISTS idx_organizations_owner_id ON organizations(owner_id);
CREATE INDEX IF NOT EXISTS idx_organizations_status ON organizations(status);
CREATE INDEX IF NOT EXISTS idx_organization_members_org_id ON organization_members(org_id);
CREATE INDEX IF NOT EXISTS idx_organization_members_user_id ON organization_members(user_id);
CREATE INDEX IF NOT EXISTS idx_organization_members_role ON organization_members(role);
CREATE INDEX IF NOT EXISTS idx_org_workspaces_org_id ON org_workspaces(org_id);
CREATE INDEX IF NOT EXISTS idx_org_workspaces_workspace_id ON org_workspaces(workspace_id);
CREATE INDEX IF NOT EXISTS idx_org_workspaces_owner_id ON org_workspaces(owner_id);
CREATE INDEX IF NOT EXISTS idx_org_workspaces_status ON org_workspaces(status);
CREATE INDEX IF NOT EXISTS idx_org_workspaces_created_at ON org_workspaces(created_at);
CREATE INDEX IF NOT EXISTS idx_providers_org_id ON providers(org_id);
CREATE INDEX IF NOT EXISTS idx_providers_type ON providers(type);
CREATE INDEX IF NOT EXISTS idx_providers_status ON providers(status);
CREATE INDEX IF NOT EXISTS idx_providers_org_id_type ON providers(org_id, type);
CREATE INDEX IF NOT EXISTS idx_service_principals_org_id ON service_principals(org_id);
CREATE INDEX IF NOT EXISTS idx_service_principals_status ON service_principals(status);
CREATE INDEX IF NOT EXISTS idx_service_principals_expires_at ON service_principals(expires_at);
CREATE INDEX IF NOT EXISTS idx_principal_tokens_principal_id ON principal_tokens(principal_id);
CREATE INDEX IF NOT EXISTS idx_principal_tokens_expires_at ON principal_tokens(expires_at);
CREATE INDEX IF NOT EXISTS idx_principal_tokens_revoked_at ON principal_tokens(revoked_at);
CREATE INDEX IF NOT EXISTS idx_saml_configs_org_id ON saml_configs(org_id);
CREATE INDEX IF NOT EXISTS idx_saml_configs_status ON saml_configs(status);
CREATE INDEX IF NOT EXISTS idx_oidc_configs_org_id ON oidc_configs(org_id);
CREATE INDEX IF NOT EXISTS idx_oidc_configs_status ON oidc_configs(status);
`
