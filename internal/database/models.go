package database

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

// User represents an authenticated user in the system.
// Supports multiple repository providers (GitHub, GitLab).
type User struct {
	ID              int
	Provider        string  // "github", "gitlab"
	ProviderUserID  string  // Provider-specific user ID
	Username        string  // Human-readable username
	Email           string  // Email address
	Name            string  // Display name
	PreferredRegion *string // Preferred region for workspace execution
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// Organization represents an organization (trust boundary, billing, governance).
type Organization struct {
	ID             int
	OrgID          string
	Name           string
	Slug           string
	Description    *string
	OwnerID        string
	Status         string // "active", "archived"
	BillingContact *string
	AuthProviders  *json.RawMessage
	CreatedBy      string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// OrganizationMember represents a member of an organization.
type OrganizationMember struct {
	ID        int
	OrgID     string
	UserID    string
	Role      string // "owner", "admin", "operator", "editor", "viewer"
	InvitedAt time.Time
	JoinedAt  *time.Time
}

// Provider represents a cloud provider attached to an organization.
type Provider struct {
	ID              int
	ProviderID      string
	OrgID           string
	Type            string // "aws", "azure", "proxmox", "gcp", "digitalocean"
	Name            string
	Region          *string
	Status          string // "active", "degraded", "offline"
	CostTier        string // "standard", "premium", "enterprise"
	Capabilities    *json.RawMessage
	Credentials     *json.RawMessage // Encrypted/protected in storage
	Metadata        *json.RawMessage
	LastHealthCheck *time.Time
	HealthData      *json.RawMessage
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// Runner represents a compute node registered with the control plane.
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
	Capabilities     []string // Features this runner supports
}

// Workspace represents a workspace in the system.
// Workspaces reference repositories from any supported provider.
type Workspace struct {
	ID                 int
	WorkspaceID        string
	OwnerProvider      string // "github", "gitlab"
	OwnerProviderID    string // Provider-specific owner user ID (not username)
	RepoProvider       string // "github", "gitlab"
	RepoOwner          string // Owner/org identifier on the provider
	RepoName           string // Repository name on the provider
	RepoURL            string // Full repository URL
	Ref                string // Branch, tag, or commit ref
	DevcontainerConfig *json.RawMessage
	WorkspaceSettings  *json.RawMessage
	DesiredState       string // "running", "paused", "stopped", "terminated"
	ActualState        string // Runner-reported state
	RunnerID           *string
	ConnectionURL      *string
	InitialStartup     *time.Time
	PausedAt           *time.Time
	TTLPolicy          *string
	Labels             *json.RawMessage
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// OrgWorkspace represents an organization-scoped workspace (for resource provisioning).
type OrgWorkspace struct {
	ID          int
	WorkspaceID string
	OrgID       string
	Name        string
	Slug        string
	Description *string
	Status      string // "active", "paused", "archived"
	Type        string // "production", "staging", "sandbox"
	OwnerID     string
	OwnerRole   string
	Policies    *json.RawMessage
	Metadata    *json.RawMessage
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Event represents an audit/observability event.
type Event struct {
	ID          int
	EventID     string
	Timestamp   time.Time
	EventType   string
	WorkspaceID *string
	RunnerID    *string
	UserID      *string
	Actor       string
	Details     *json.RawMessage
	Severity    string // "info", "warning", "error"
}

// NullTime is a nullable time.Time.
type NullTime sql.NullTime

// Scan implements sql.Scanner.
func (nt *NullTime) Scan(value interface{}) error {
	if err := (*sql.NullTime)(nt).Scan(value); err != nil {
		return fmt.Errorf("failed to scan NullTime: %w", err)
	}
	return nil
}

// Value implements driver.Valuer.
func (nt NullTime) Value() (driver.Value, error) {
	value, err := (sql.NullTime)(nt).Value()
	if err != nil {
		return nil, fmt.Errorf("failed to value NullTime: %w", err)
	}
	return value, nil
}

// NullString is a nullable string.
type NullString sql.NullString

// Scan implements sql.Scanner.
func (ns *NullString) Scan(value interface{}) error {
	if err := (*sql.NullString)(ns).Scan(value); err != nil {
		return fmt.Errorf("failed to scan NullString: %w", err)
	}
	return nil
}

// Value implements driver.Valuer.
func (ns NullString) Value() (driver.Value, error) {
	value, err := (sql.NullString)(ns).Value()
	if err != nil {
		return nil, fmt.Errorf("failed to value NullString: %w", err)
	}
	return value, nil
}

// ServicePrincipal represents a non-human identity (CI/CD bot) in the system.
type ServicePrincipal struct {
	ID          int
	PrincipalID string
	OrgID       string
	Name        string
	Description *string
	Status      string // "active", "revoked"
	Scopes      *json.RawMessage
	ExpiresAt   *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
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
