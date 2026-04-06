package workspace

import (
	"errors"
	"time"
)

// Workspace represents a workspace managed by the control plane.
// It contains repository metadata, owner/provider information, desired and actual states,
// and runtime metadata used by runners and reconciliation.
//
// swagger:model Workspace
type Workspace struct {
	WorkspaceID        string                  `json:"workspace_id"`
	OwnerProvider      string                  `json:"owner_provider"`
	OwnerProviderID    string                  `json:"owner_provider_id"`
	RepoProvider       string                  `json:"repo_provider"`
	RepoOwner          string                  `json:"repo_owner"`
	RepoName           string                  `json:"repo_name"`
	RepoURL            string                  `json:"repo_url"`
	Ref                string                  `json:"ref"`
	DevcontainerConfig *map[string]interface{} `json:"devcontainer_config,omitempty"`
	WorkspaceSettings  *map[string]interface{} `json:"workspace_settings,omitempty"`
	DesiredState       WorkspaceState          `json:"desired_state"`
	ActualState        ActualState             `json:"actual_state"`
	RunnerID           *string                 `json:"runner_id,omitempty"`
	ConnectionURL      *string                 `json:"connection_url,omitempty"`
	InitialStartup     *time.Time              `json:"initial_startup,omitempty"`
	PausedAt           *time.Time              `json:"paused_at,omitempty"`
	TTLPolicy          *string                 `json:"ttl_policy,omitempty"`
	Labels             *map[string]string      `json:"labels,omitempty"`
	CreatedAt          time.Time               `json:"created_at"`
	UpdatedAt          time.Time               `json:"updated_at"`
}

// WorkspaceCreateRequest contains the fields required to create a new workspace.
//
// swagger:model WorkspaceCreateRequest
type WorkspaceCreateRequest struct {
	OwnerProvider      string                  `json:"owner_provider"`
	OwnerProviderID    string                  `json:"owner_provider_id"`
	RepoProvider       string                  `json:"repo_provider"`
	RepoOwner          string                  `json:"repo_owner"`
	RepoName           string                  `json:"repo_name"`
	RepoURL            string                  `json:"repo_url"`
	Ref                string                  `json:"ref"`
	DevcontainerConfig *map[string]interface{} `json:"devcontainer_config,omitempty"`
	WorkspaceSettings  *map[string]interface{} `json:"workspace_settings,omitempty"`
	TTLPolicy          *string                 `json:"ttl_policy,omitempty"`
	Labels             *map[string]string      `json:"labels,omitempty"`
}

// Validate checks required workspace create fields.
func (r *WorkspaceCreateRequest) Validate() error {
	if r.OwnerProvider == "" {
		return errors.New("owner_provider is required")
	}
	if r.OwnerProviderID == "" {
		return errors.New("owner_provider_id is required")
	}
	if r.RepoProvider == "" {
		return errors.New("repo_provider is required")
	}
	if r.RepoOwner == "" {
		return errors.New("repo_owner is required")
	}
	if r.RepoName == "" {
		return errors.New("repo_name is required")
	}
	if r.RepoURL == "" {
		return errors.New("repo_url is required")
	}
	if r.Ref == "" {
		return errors.New("ref is required")
	}
	return nil
}

// NewWorkspace creates a new workspace model from a create request.
func NewWorkspace(workspaceID string, req *WorkspaceCreateRequest) (*Workspace, error) {
	if workspaceID == "" {
		return nil, errors.New("workspace_id is required")
	}
	if req == nil {
		return nil, errors.New("workspace create request is required")
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	return &Workspace{
		WorkspaceID:        workspaceID,
		OwnerProvider:      req.OwnerProvider,
		OwnerProviderID:    req.OwnerProviderID,
		RepoProvider:       req.RepoProvider,
		RepoOwner:          req.RepoOwner,
		RepoName:           req.RepoName,
		RepoURL:            req.RepoURL,
		Ref:                req.Ref,
		DevcontainerConfig: req.DevcontainerConfig,
		WorkspaceSettings:  req.WorkspaceSettings,
		DesiredState:       StateStopped,
		ActualState:        ActualUnknown,
		TTLPolicy:          req.TTLPolicy,
		Labels:             req.Labels,
		CreatedAt:          now,
		UpdatedAt:          now,
	}, nil
}

// Validate checks the workspace model for required fields and valid state values.
func (w *Workspace) Validate() error {
	if w == nil {
		return errors.New("workspace is nil")
	}
	if w.WorkspaceID == "" {
		return errors.New("workspace_id is required")
	}
	if w.OwnerProvider == "" {
		return errors.New("owner_provider is required")
	}
	if w.OwnerProviderID == "" {
		return errors.New("owner_provider_id is required")
	}
	if w.RepoProvider == "" {
		return errors.New("repo_provider is required")
	}
	if w.RepoOwner == "" {
		return errors.New("repo_owner is required")
	}
	if w.RepoName == "" {
		return errors.New("repo_name is required")
	}
	if w.RepoURL == "" {
		return errors.New("repo_url is required")
	}
	if w.Ref == "" {
		return errors.New("ref is required")
	}
	if !w.DesiredState.IsValid() {
		return errors.New("desired_state is invalid")
	}
	if !w.ActualState.IsValid() {
		return errors.New("actual_state is invalid")
	}
	return nil
}
