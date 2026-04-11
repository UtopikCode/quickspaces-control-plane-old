// Package workspace provides workspace management functionality.
package workspace

import (
	"encoding/json"
	"time"
)

// WorkspaceState represents the desired or actual state of a workspace.
type WorkspaceState string

// State constants define the various lifecycle states of a workspace.
const (
	StateUnknown  WorkspaceState = "unknown"  // Initial state, runner is contacting
	StateStarting WorkspaceState = "starting" // Desired state is running, waiting for actual
	StateRunning  WorkspaceState = "running"  // Fully operational
	StatePaused   WorkspaceState = "paused"   // Paused (e.g., to save resources)
	StateStopped  WorkspaceState = "stopped"  // Not running
	StateDeleted  WorkspaceState = "deleted"  // Soft-deleted, pending cleanup
)

// Workspace represents an execution environment owned by a single account.
// Workspaces are immutable once created (account_id, runner_id, adapter_type cannot change).
type Workspace struct {
	WorkspaceID string  `json:"workspace_id"`
	AccountID   string  `json:"account_id"`          // Immutable: who owns this workspace
	RunnerID    *string `json:"runner_id,omitempty"` // May be null initially

	RepoURL string `json:"repo_url"` // Repository to clone/sync
	Ref     string `json:"ref"`      // Branch, tag, or commit SHA

	AdapterType   string          `json:"adapter_type"`             // "docker", "proxmox", "vm", etc.
	AdapterConfig json.RawMessage `json:"adapter_config,omitempty"` // Provider-specific config

	DesiredState WorkspaceState `json:"desired_state"`
	ActualState  WorkspaceState `json:"actual_state"`

	WorkingDir    string            `json:"working_dir,omitempty"`
	EnvVars       map[string]string `json:"env_vars,omitempty"`
	Labels        map[string]string `json:"labels,omitempty"`         // For scheduling, hints, etc.
	ResourceHints json.RawMessage   `json:"resource_hints,omitempty"` // Informational only

	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	StartedAt *time.Time `json:"started_at,omitempty"`
	StoppedAt *time.Time `json:"stopped_at,omitempty"`
}

// WorkspaceRequest is the payload for creating/updating workspaces.
type WorkspaceRequest struct {
	RepoURL       string            `binding:"required"              json:"repo_url"`
	Ref           string            `binding:"required"              json:"ref"`
	AdapterType   string            `binding:"required"              json:"adapter_type"`
	AdapterConfig json.RawMessage   `json:"adapter_config,omitempty"`
	WorkingDir    string            `json:"working_dir,omitempty"`
	EnvVars       map[string]string `json:"env_vars,omitempty"`
	Labels        map[string]string `json:"labels,omitempty"`
	ResourceHints json.RawMessage   `json:"resource_hints,omitempty"`
}

// WorkspaceResponse is the response for workspace endpoints.
type WorkspaceResponse struct {
	WorkspaceID   string            `json:"workspace_id"`
	AccountID     string            `json:"account_id"`
	RunnerID      *string           `json:"runner_id,omitempty"`
	RepoURL       string            `json:"repo_url"`
	Ref           string            `json:"ref"`
	AdapterType   string            `json:"adapter_type"`
	AdapterConfig json.RawMessage   `json:"adapter_config,omitempty"`
	DesiredState  WorkspaceState    `json:"desired_state"`
	ActualState   WorkspaceState    `json:"actual_state"`
	WorkingDir    string            `json:"working_dir,omitempty"`
	EnvVars       map[string]string `json:"env_vars,omitempty"`
	Labels        map[string]string `json:"labels,omitempty"`
	ResourceHints json.RawMessage   `json:"resource_hints,omitempty"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
	StartedAt     *time.Time        `json:"started_at,omitempty"`
	StoppedAt     *time.Time        `json:"stopped_at,omitempty"`
}

// UpdateStateRequest is the payload for updating workspace desired state.
type UpdateStateRequest struct {
	DesiredState WorkspaceState `binding:"required" json:"desired_state"`
}

// ToResponse converts a Workspace to its response representation.
func (w *Workspace) ToResponse() WorkspaceResponse {
	return WorkspaceResponse{
		WorkspaceID:   w.WorkspaceID,
		AccountID:     w.AccountID,
		RunnerID:      w.RunnerID,
		RepoURL:       w.RepoURL,
		Ref:           w.Ref,
		AdapterType:   w.AdapterType,
		AdapterConfig: w.AdapterConfig,
		DesiredState:  w.DesiredState,
		ActualState:   w.ActualState,
		WorkingDir:    w.WorkingDir,
		EnvVars:       w.EnvVars,
		Labels:        w.Labels,
		ResourceHints: w.ResourceHints,
		CreatedAt:     w.CreatedAt,
		UpdatedAt:     w.UpdatedAt,
		StartedAt:     w.StartedAt,
		StoppedAt:     w.StoppedAt,
	}
}
