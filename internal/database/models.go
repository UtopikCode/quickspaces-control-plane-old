package database

import (
	"encoding/json"
	"time"
)

// Account represents an authenticated user identity (GitHub OAuth).
// v1 spec: single source of truth is GitHub user ID.
type Account struct {
	ID               string     // UUID
	GitHubID         int64      // GitHub user ID; source of truth
	GitHubUsername   string     // GitHub username; display only
	GitHubOAuthToken string     // OAuth token; encrypted at rest
	TokenExpiresAt   *time.Time // Token expiration
	CreatedAt        time.Time
	UpdatedAt        time.Time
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

// PrincipalToken represents an API token for a service principal.
type PrincipalToken struct {
	ID          int
	TokenID     string
	PrincipalID string
	Hash        string // Argon2id hash of the token
	CreatedAt   time.Time
	ExpiresAt   time.Time
	RevokedAt   *time.Time
	LastUsedAt  *time.Time
}

// SAMLConfig represents SAML 2.0 authentication configuration for an organization.
type SAMLConfig struct {
	ID                int
	ConfigID          string
	OrgID             string
	ProviderName      string
	IDPMetadataURL    *string
	IDPMetadataXML    *string
	EntityID          string
	ACS               string // Assertion Consumer Service URL
	Certificate       string // X.509 PEM
	PrivateKey        string // PEM
	Status            string // "active", "inactive"
	NameIDFormat      *string
	AttributeMappings *json.RawMessage
	CreatedAt         time.Time
	UpdatedAt         time.Time
	LastMetadataSync  *time.Time
}

// OIDCConfig represents OpenID Connect authentication configuration for an organization.
type OIDCConfig struct {
	ID                    int
	ConfigID              string
	OrgID                 string
	ProviderName          string
	DiscoveryURL          string
	ClientID              string
	ClientSecret          string // Encrypted in storage
	Scopes                *json.RawMessage
	RedirectURI           string
	Status                string // "active", "inactive"
	AuthenticationTimeout int
	TokenEndpointAuth     *string
	UserinfoEndpointAuth  *string
	ClaimMappings         *json.RawMessage
	CreatedAt             time.Time
	UpdatedAt             time.Time
	LastDiscoverySync     *time.Time
}
