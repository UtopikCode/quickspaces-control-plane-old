package database

import (
	"encoding/json"
	"time"
)

// Account represents an authenticated user identity.
// v1 spec: single source of truth is the provider's user identifier.
// Supports multiple identity providers (GitHub, GitLab, OIDC, etc.); provider-agnostic fields.
type Account struct {
	ID             string     // UUID
	Provider       string     // "github", "gitlab", "oidc", etc.; identifies the auth provider
	ProviderID     string     // Provider's unique user identifier (GitHub user ID, GitLab ID, etc.)
	ProviderUserID string     // Provider's user identifier in string form (for sorting/display)
	Username       string     // Username from provider; display only
	Email          string     // Email from provider; may be empty
	AvatarURL      string     // Avatar URL from provider; may be empty
	OAuthToken     string     // OAuth token; encrypted at rest
	TokenExpiresAt *time.Time // Token expiration
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// Runner represents a compute node registered with the control plane.
// v1 spec: minimal runner model with generic tags.
type Runner struct {
	ID                      string // UUID
	RunnerID                string // User-assigned unique identifier (DNS name or UUID)
	Status                  string // "online" or "offline"
	LastHeartbeatAt         *time.Time
	MaxConcurrentWorkspaces int             // Max concurrent workspaces
	Tags                    json.RawMessage // Generic JSON: { "region": "us-west-1", "container_runtime": "docker" }
	RunnerSecretHash        string          // Hash of issued secret (never plaintext)
	CertFingerprint         *string         // SHA256 fingerprint
	PublicKey               *string         // PEM-encoded public key
	CreatedAt               time.Time
	UpdatedAt               time.Time
}

// Workspace represents a workspace in the system.
// v1 spec: core persistent entity; Account → Workspace → Runner.
type Workspace struct {
	ID            string          // UUID
	AccountID     string          // FK to accounts; no workspace without owner
	SourceType    string          // "github_repo" (hardcoded for v1)
	SourceConfig  json.RawMessage // { "owner": "...", "name": "...", "ref": "...", "url": "..." }
	AdapterType   string          // "docker", "podman", "vm", etc. (runner interprets)
	RuntimeConfig json.RawMessage // { "memory_mb": 2048, "cpu_cores": 2, ... }
	DesiredState  string          // "created", "running", "paused", "stopped"
	ActualState   string          // Set only by runner report; same enum as desired
	RunnerID      *string         // FK to runners; NULL if unassigned
	ConnectionURL *string         // Set by runner when actual_state = "running"
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
