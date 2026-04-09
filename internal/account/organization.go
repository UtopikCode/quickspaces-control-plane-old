// Package account provides domain models for organizations, members, and access control.
package account

import (
	"errors"
	"time"
)

var (
	ErrOrgNameRequired        = errors.New("organization name is required")
	ErrOrgSlugRequired        = errors.New("organization slug is required")
	ErrOrgSlugInvalid         = errors.New("organization slug must be lowercase alphanumeric with hyphens")
	ErrOrgOwnerIDRequired     = errors.New("owner_id is required")
	ErrOrgIDRequired          = errors.New("org_id is required")
	ErrOrgAlreadyExists       = errors.New("organization already exists with this slug")
	ErrMemberUserIDRequired   = errors.New("user_id is required for membership")
	ErrMemberRoleRequired     = errors.New("role is required for membership")
	ErrMemberRoleInvalid      = errors.New("invalid membership role")
	ErrMemberAlreadyExists    = errors.New("user is already a member of this organization")
	ErrMemberNotFound         = errors.New("member not found")
	ErrCannotRemoveOwner      = errors.New("cannot remove the sole owner of an organization")
	ErrUnauthorized           = errors.New("unauthorized")
	ErrInsufficientPermission = errors.New("insufficient permission for this operation")
)

// OrganizationRole represents a role within an organization.
type OrganizationRole string

const (
	RoleOwner    OrganizationRole = "owner"
	RoleAdmin    OrganizationRole = "admin"
	RoleOperator OrganizationRole = "operator"
	RoleEditor   OrganizationRole = "editor"
	RoleViewer   OrganizationRole = "viewer"
)

// IsValid checks if the role is valid.
func (r OrganizationRole) IsValid() bool {
	return r == RoleOwner || r == RoleAdmin || r == RoleOperator || r == RoleEditor || r == RoleViewer
}

// OrganizationStatus represents the status of an organization.
type OrganizationStatus string

const (
	StatusActive   OrganizationStatus = "active"
	StatusArchived OrganizationStatus = "archived"
)

// AuthProviderConfig defines an authentication provider requirement for an organization.
type AuthProviderConfig struct {
	Type     string `json:"type"`              // "github", "gitlab", "saml", "oidc"
	Required bool   `json:"required"`          // Whether this provider is required for access
	IDPUrl   string `json:"idp_url,omitempty"` // For SAML/OIDC
}

// Organization represents an organization entity.
//
// swagger:model Organization
type Organization struct {
	ID             string               `json:"id"`
	Name           string               `json:"name"`
	Slug           string               `json:"slug"`
	Description    string               `json:"description,omitempty"`
	OwnerID        string               `json:"owner_id"`
	Status         string               `json:"status"`
	BillingContact string               `json:"billing_contact,omitempty"`
	AuthProviders  []AuthProviderConfig `json:"auth_providers,omitempty"`
	CreatedBy      string               `json:"created_by"`
	CreatedAt      time.Time            `json:"created_at"`
	UpdatedAt      time.Time            `json:"updated_at"`
	Links          map[string]string    `json:"links"`
}

// CreateRequest is the request payload for creating an organization.
//
// swagger:model OrganizationCreateRequest
type CreateRequest struct {
	Name           string               `json:"name"`
	Slug           string               `json:"slug"`
	Description    string               `json:"description,omitempty"`
	BillingContact string               `json:"billing_contact,omitempty"`
	AuthProviders  []AuthProviderConfig `json:"auth_providers,omitempty"`
}

// Validate checks required fields for organization creation.
func (r *CreateRequest) Validate() error {
	if r.Name == "" {
		return ErrOrgNameRequired
	}
	if r.Slug == "" {
		return ErrOrgSlugRequired
	}
	// Basic slug validation: lowercase, alphanumeric, hyphens
	if !isValidSlug(r.Slug) {
		return ErrOrgSlugInvalid
	}
	// At least one auth provider should be specified (recommend github)
	if len(r.AuthProviders) == 0 {
		r.AuthProviders = []AuthProviderConfig{
			{Type: "github", Required: true},
		}
	}
	return nil
}

// UpdateRequest is the request payload for updating an organization.
type UpdateRequest struct {
	Name           string `json:"name,omitempty"`
	Description    string `json:"description,omitempty"`
	BillingContact string `json:"billing_contact,omitempty"`
}

// Validate checks that at least one field is being updated.
func (r *UpdateRequest) Validate() error {
	if r.Name == "" && r.Description == "" && r.BillingContact == "" {
		return errors.New("at least one field must be provided for update")
	}
	return nil
}

// NewOrganization creates an organization from a create request.
func NewOrganization(id string, createdBy string, req *CreateRequest) *Organization {
	now := time.Now().UTC()
	return &Organization{
		ID:             id,
		Name:           req.Name,
		Slug:           req.Slug,
		Description:    req.Description,
		OwnerID:        createdBy,
		Status:         string(StatusActive),
		BillingContact: req.BillingContact,
		AuthProviders:  req.AuthProviders,
		CreatedBy:      createdBy,
		CreatedAt:      now,
		UpdatedAt:      now,
		Links: map[string]string{
			"self":       "/v1/organizations/" + id,
			"members":    "/v1/organizations/" + id + "/members",
			"providers":  "/v1/organizations/" + id + "/providers",
			"workspaces": "/v1/organizations/" + id + "/workspaces",
		},
	}
}

// Member represents a member of an organization.
//
// swagger:model OrganizationMember
type Member struct {
	UserID    string     `json:"user_id"`
	Role      string     `json:"role"`
	InvitedAt time.Time  `json:"invited_at"`
	JoinedAt  *time.Time `json:"joined_at,omitempty"`
}

// AddMemberRequest is the request payload for adding a member to an organization.
//
// swagger:model AddMemberRequest
type AddMemberRequest struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
}

// Validate checks required fields.
func (r *AddMemberRequest) Validate() error {
	if r.UserID == "" {
		return ErrMemberUserIDRequired
	}
	if r.Role == "" {
		return ErrMemberRoleRequired
	}
	if !OrganizationRole(r.Role).IsValid() {
		return ErrMemberRoleInvalid
	}
	return nil
}

// UpdateMemberRequest is the request payload for updating a member's role.
type UpdateMemberRequest struct {
	Role string `json:"role"`
}

// Validate checks the role is valid.
func (r *UpdateMemberRequest) Validate() error {
	if r.Role == "" {
		return ErrMemberRoleRequired
	}
	if !OrganizationRole(r.Role).IsValid() {
		return ErrMemberRoleInvalid
	}
	return nil
}

// CanPerformAction checks if a user with a given role can perform an action.
func CanPerformAction(role OrganizationRole, action string) bool {
	actionMap := map[OrganizationRole]map[string]bool{
		RoleOwner: {
			"org:create":         true,
			"org:delete":         true,
			"org:update":         true,
			"member:add":         true,
			"member:remove":      true,
			"member:update_role": true,
			"provider:attach":    true,
			"provider:detach":    true,
			"provider:update":    true,
			"workspace:create":   true,
			"workspace:update":   true,
			"workspace:delete":   true,
			"principal:create":   true,
			"principal:delete":   true,
			"principal:rotate":   true,
			"audit:read":         true,
		},
		RoleAdmin: {
			"member:add":         true,
			"member:remove":      true,
			"member:update_role": true,
			"provider:attach":    true,
			"provider:detach":    true,
			"provider:update":    true,
			"workspace:create":   true,
			"workspace:update":   true,
			"workspace:delete":   true,
			"principal:create":   true,
			"principal:delete":   true,
			"audit:read":         true,
		},
		RoleOperator: {
			"workspace:create": true,
			"workspace:update": true,
			"workspace:start":  true,
			"workspace:stop":   true,
			"workspace:pause":  true,
			"provider:read":    true,
			"principal:create": true,
			"audit:read":       true,
		},
		RoleEditor: {
			"workspace:create": true,
			"workspace:update": true,
			"workspace:start":  true,
			"workspace:stop":   true,
			"workspace:pause":  true,
		},
		RoleViewer: {
			"workspace:read": true,
			"provider:read":  true,
		},
	}

	actions, ok := actionMap[role]
	if !ok {
		return false
	}
	return actions[action]
}

// Helper function to validate slug format
func isValidSlug(slug string) bool {
	if len(slug) == 0 || len(slug) > 63 {
		return false
	}
	for _, ch := range slug {
		if !((ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') || ch == '-') {
			return false
		}
	}
	// Cannot start or end with hyphen
	return slug[0] != '-' && slug[len(slug)-1] != '-'
}
