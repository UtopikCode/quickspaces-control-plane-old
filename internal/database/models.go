package database

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

// User represents an authenticated user in the system.
// Supports multiple repository providers (GitHub, GitLab, Azure DevOps).
type User struct {
	ID              int
	Provider        string  // "github", "gitlab", "azure"
	ProviderUserID  string  // Provider-specific user ID
	Username        string  // Human-readable username
	Email           string  // Email address
	Name            string  // Display name
	PreferredRegion *string // Preferred region for workspace execution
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
	OwnerProvider      string // "github", "gitlab", "azure"
	OwnerProviderID    string // Provider-specific owner user ID (not username)
	RepoProvider       string // "github", "gitlab", "azure"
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
