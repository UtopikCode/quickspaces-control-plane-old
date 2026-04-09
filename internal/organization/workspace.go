// Package organization provides domain models for organization-scoped resources.
package organization

import (
	"errors"
	"time"
)

var (
	ErrWorkspaceNameRequired    = errors.New("name is required")
	ErrWorkspaceSlugRequired    = errors.New("slug is required")
	ErrWorkspaceTypeRequired    = errors.New("type is required")
	ErrWorkspaceOwnerIDRequired = errors.New("owner_id is required")
	ErrWorkspaceInvalidType     = errors.New("invalid workspace type")
	ErrWorkspaceIDGeneration    = errors.New("failed to generate workspace id")
	ErrOrganizationIDRequired   = errors.New("org_id is required")
	ErrWorkspaceAlreadyExists   = errors.New("workspace already exists with this slug")
)

// WorkspaceType represents the type of workspace (policy preset).
type WorkspaceType string

const (
	WorkspaceTypeProduction WorkspaceType = "production"
	WorkspaceTypeDefault    WorkspaceType = "default"
	WorkspaceTypeSandbox    WorkspaceType = "sandbox"
)

// IsValid checks if the workspace type is valid.
func (wt WorkspaceType) IsValid() bool {
	return wt == WorkspaceTypeProduction || wt == WorkspaceTypeDefault || wt == WorkspaceTypeSandbox
}

// WorkspacePolicies contains workspace-scoped policy overrides.
//
// swagger:model WorkspacePolicies
type WorkspacePolicies struct {
	Quotas *Quotas `json:"quotas,omitempty"`
	// ProvidersAllowed is a list of allowed cloud providers ("aws", "proxmox", etc.)
	ProvidersAllowed []string  `json:"providers_allowed,omitempty"`
	Security         *Security `json:"security,omitempty"`
}

// Quotas defines resource limits.
//
// swagger:model Quotas
type Quotas struct {
	MaxResources int `json:"max_resources,omitempty"`
	MaxUsers     int `json:"max_users,omitempty"`
}

// Security defines security policies.
//
// swagger:model Security
type Security struct {
	EnforceMFA      bool     `json:"enforce_mfa,omitempty"`
	AllowedIPRanges []string `json:"allowed_ip_ranges,omitempty"`
}

// WorkspaceMetadata contains free-form metadata for the workspace.
//
// swagger:model WorkspaceMetadata
type WorkspaceMetadata struct {
	CostCenter  string `json:"cost_center,omitempty"`
	Environment string `json:"environment,omitempty"`
	OwnerTeam   string `json:"owner_team,omitempty"`
	Compliance  string `json:"compliance,omitempty"`
}

// Workspace represents an organization-scoped workspace.
//
// swagger:model OrgWorkspace
type Workspace struct {
	ID        string             `json:"id"`
	OrgID     string             `json:"org_id"`
	Name      string             `json:"name"`
	Slug      string             `json:"slug"`
	Status    string             `json:"status"`
	Type      string             `json:"type"`
	CreatedAt time.Time          `json:"created_at"`
	Owner     *Owner             `json:"owner"`
	Links     map[string]string  `json:"links"`
	Metadata  *WorkspaceMetadata `json:"metadata,omitempty"`
	Policies  *WorkspacePolicies `json:"policies,omitempty"`
	UpdatedAt time.Time          `json:"updated_at"`
}

// Owner represents workspace ownership.
//
// swagger:model Owner
type Owner struct {
	ID   string `json:"id"`
	Role string `json:"role"`
}

// CreateRequest is the request payload for creating a workspace.
//
// swagger:model WorkspaceCreateRequest
type CreateRequest struct {
	Name        string             `json:"name"`
	Slug        string             `json:"slug"`
	Description string             `json:"description,omitempty"`
	Type        string             `json:"type"`
	OwnerID     string             `json:"owner_id"`
	Policies    *WorkspacePolicies `json:"policies,omitempty"`
	Metadata    *WorkspaceMetadata `json:"metadata,omitempty"`
}

// Validate checks required workspace creation fields.
func (r *CreateRequest) Validate() error {
	if r.Name == "" {
		return ErrWorkspaceNameRequired
	}
	if r.Slug == "" {
		return ErrWorkspaceSlugRequired
	}
	if r.Type == "" {
		return ErrWorkspaceTypeRequired
	}
	if !WorkspaceType(r.Type).IsValid() {
		return ErrWorkspaceInvalidType
	}
	if r.OwnerID == "" {
		return ErrWorkspaceOwnerIDRequired
	}
	return nil
}

// NewWorkspace creates a workspace from a create request.
func NewWorkspace(id string, orgID string, req *CreateRequest) *Workspace {
	now := time.Now().UTC()
	return &Workspace{
		ID:        id,
		OrgID:     orgID,
		Name:      req.Name,
		Slug:      req.Slug,
		Status:    "active",
		Type:      req.Type,
		CreatedAt: now,
		UpdatedAt: now,
		Owner: &Owner{
			ID:   req.OwnerID,
			Role: "owner",
		},
		Links: map[string]string{
			"self":      "/v1/workspaces/" + id,
			"members":   "/v1/workspaces/" + id + "/members",
			"resources": "/v1/workspaces/" + id + "/resources",
		},
		Metadata: req.Metadata,
		Policies: req.Policies,
	}
}
