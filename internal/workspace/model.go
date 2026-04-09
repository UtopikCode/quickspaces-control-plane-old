package workspace

import (
	"errors"
	"time"
)

var (
	errOwnerProviderRequired          = errors.New("owner_provider is required")
	errOwnerProviderIDRequired        = errors.New("owner_provider_id is required")
	errRepoProviderRequired           = errors.New("repo_provider is required")
	errRepoOwnerRequired              = errors.New("repo_owner is required")
	errRepoNameRequired               = errors.New("repo_name is required")
	errRepoURLRequired                = errors.New("repo_url is required")
	errRefRequired                    = errors.New("ref is required")
	errWorkspaceIDRequired            = errors.New("workspace_id is required")
	errWorkspaceCreateRequestRequired = errors.New("workspace create request is required")
	errWorkspaceIsNil                 = errors.New("workspace is nil")
	errDesiredStateInvalid            = errors.New("desired_state is invalid")
	errActualStateInvalid             = errors.New("actual_state is invalid")
	errOrgIDRequired                  = errors.New("org_id is required")
)

// Workspace represents a workspace managed by the control plane.
// It contains repository metadata, owner/provider information, desired and actual states,
// and runtime metadata used by runners and reconciliation.
//
// swagger:model Workspace
type Workspace struct {
	WorkspaceID        string                  `json:"workspace_id"`
	OrgID              string                  `json:"org_id"` // Organization ID (org enforcement)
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
type WorkspaceCreateRequest struct { //nolint:revive
	OrgID              string                  `json:"org_id"` // Organization ID (required for org enforcement)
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
	if r.OrgID == "" {
		return errOrgIDRequired
	}
	if r.OwnerProvider == "" {
		return errOwnerProviderRequired
	}
	if r.OwnerProviderID == "" {
		return errOwnerProviderIDRequired
	}
	if r.RepoProvider == "" {
		return errRepoProviderRequired
	}
	if r.RepoOwner == "" {
		return errRepoOwnerRequired
	}
	if r.RepoName == "" {
		return errRepoNameRequired
	}
	if r.RepoURL == "" {
		return errRepoURLRequired
	}
	if r.Ref == "" {
		return errRefRequired
	}
	return nil
}

// NewWorkspace creates a new workspace model from a create request.
func NewWorkspace(workspaceID string, req *WorkspaceCreateRequest) (*Workspace, error) {
	if workspaceID == "" {
		return nil, errWorkspaceIDRequired
	}
	if req == nil {
		return nil, errWorkspaceCreateRequestRequired
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	return &Workspace{
		WorkspaceID:        workspaceID,
		OrgID:              req.OrgID,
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
		return errWorkspaceIsNil
	}
	if w.WorkspaceID == "" {
		return errWorkspaceIDRequired
	}
	if w.OwnerProvider == "" {
		return errOwnerProviderRequired
	}
	if w.OwnerProviderID == "" {
		return errOwnerProviderIDRequired
	}
	if w.RepoProvider == "" {
		return errRepoProviderRequired
	}
	if w.RepoOwner == "" {
		return errRepoOwnerRequired
	}
	if w.RepoName == "" {
		return errRepoNameRequired
	}
	if w.RepoURL == "" {
		return errRepoURLRequired
	}
	if w.Ref == "" {
		return errRefRequired
	}
	if !w.DesiredState.IsValid() {
		return errDesiredStateInvalid
	}
	if !w.ActualState.IsValid() {
		return errActualStateInvalid
	}
	return nil
}
