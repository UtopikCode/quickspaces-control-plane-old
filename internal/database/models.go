package database

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"time"
)

// User represents a GitHub user in the system.
type User struct {
	id               int
	GitHubID         string
	GitHubUsername   string
	GitHubToken      string
	TokenExpiresAt   *time.Time
	PreferredRegion  *string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// Runner represents a compute node registered with the control plane.
type Runner struct {
	ID                int
	RunnerID          string
	Status            string // "online", "draining", "offline"
	MaxConcurrent     int
	CurrentCount      int
	Region            *string
	CostTier          *string
	ContainerRuntime  *string
	LastHeartbeat     *time.Time
	CertFingerprint   *string
	PublicKey         *string
	Operator          *string
	RegisteredAt      time.Time
	UpdatedAt         time.Time
	Capabilities      []string // Features this runner supports
}

// Workspace represents a workspace in the system.
type Workspace struct {
	ID                  int
	WorkspaceID         string
	OwnerID             string
	RepoOwner           string
	RepoName            string
	RepoURL             string
	Ref                 string
	DevcontainerConfig  *json.RawMessage
	WorkspaceSettings   *json.RawMessage
	DesiredState        string // "running", "paused", "stopped", "terminated"
	ActualState         string // Runner-reported state
	RunnerID            *string
	ConnectionURL       *string
	InitialStartup      *time.Time
	PausedAt            *time.Time
	TTLPolicy           *string
	Labels              *json.RawMessage
	CreatedAt           time.Time
	UpdatedAt           time.Time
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
	return (*sql.NullTime)(nt).Scan(value)
}

// Value implements driver.Valuer.
func (nt NullTime) Value() (driver.Value, error) {
	return (sql.NullTime)(nt).Value()
}

// NullString is a nullable string.
type NullString sql.NullString

// Scan implements sql.Scanner.
func (ns *NullString) Scan(value interface{}) error {
	return (*sql.NullString)(ns).Scan(value)
}

// Value implements driver.Valuer.
func (ns NullString) Value() (driver.Value, error) {
	return (sql.NullString)(ns).Value()
}
