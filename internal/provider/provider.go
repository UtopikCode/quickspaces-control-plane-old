// Package provider provides domain models for cloud provider integration.
package provider

import (
	"encoding/json"
	"errors"
	"time"
)

var (
	ErrProviderTypeRequired = errors.New("provider type is required")
	ErrProviderTypeInvalid  = errors.New("invalid provider type")
	ErrProviderNameRequired = errors.New("provider name is required")
	ErrProviderCredRequired = errors.New("credentials are required")
	ErrProviderIDRequired   = errors.New("provider_id is required")
	ErrProviderNotFound     = errors.New("provider not found")
	ErrProviderNameConflict = errors.New("provider with this name already exists in organization")
	ErrInvalidCapabilities  = errors.New("invalid or missing capabilities")
	ErrInvalidCostTier      = errors.New("invalid cost tier")
)

// ProviderType represents a supported cloud provider.
type ProviderType string

const (
	ProviderTypeAWS          ProviderType = "aws"
	ProviderTypeAzure        ProviderType = "azure"
	ProviderTypeProxmox      ProviderType = "proxmox"
	ProviderTypeGCP          ProviderType = "gcp"
	ProviderTypeDigitalOcean ProviderType = "digitalocean"
)

// IsValid checks if the provider type is valid.
func (p ProviderType) IsValid() bool {
	return p == ProviderTypeAWS || p == ProviderTypeAzure ||
		p == ProviderTypeProxmox || p == ProviderTypeGCP ||
		p == ProviderTypeDigitalOcean
}

// ProviderStatus represents the status of a provider.
type ProviderStatus string

const (
	StatusActive   ProviderStatus = "active"
	StatusDegraded ProviderStatus = "degraded"
	StatusOffline  ProviderStatus = "offline"
)

// CostTier represents the cost/performance tier of a provider.
type CostTier string

const (
	TierStandard   CostTier = "standard"
	TierPremium    CostTier = "premium"
	TierEnterprise CostTier = "enterprise"
)

// IsValid checks if the cost tier is valid.
func (c CostTier) IsValid() bool {
	return c == TierStandard || c == TierPremium || c == TierEnterprise
}

// Credentials holds provider-specific credentials (encrypted in DB, never in response).
type Credentials struct {
	// AWS
	AccessKeyID     string `json:"access_key_id,omitempty"`
	SecretAccessKey string `json:"secret_access_key,omitempty"`
	AccountID       string `json:"account_id,omitempty"`

	// Azure
	SubscriptionID string `json:"subscription_id,omitempty"`
	TenantID       string `json:"tenant_id,omitempty"`
	ClientID       string `json:"client_id,omitempty"`
	ClientSecret   string `json:"client_secret,omitempty"`

	// Proxmox
	ProxmoxHost     string `json:"proxmox_host,omitempty"`
	ProxmoxPort     int    `json:"proxmox_port,omitempty"`
	ProxmoxUser     string `json:"proxmox_user,omitempty"`
	ProxmoxPassword string `json:"proxmox_password,omitempty"`
	ProxmoxToken    string `json:"proxmox_token,omitempty"`

	// GCP
	ProjectID       string `json:"project_id,omitempty"`
	GoogleCredsJSON string `json:"google_creds_json,omitempty"` // Raw JSON from service account key

	// DigitalOcean
	APIToken string `json:"api_token,omitempty"`
}

// ProviderHealth represents health/status information for a provider.
type ProviderHealth struct {
	AvailableCapacity int       `json:"available_capacity"` // 0-100 percentage
	Regions           []string  `json:"regions"`            // Available regions
	ErrorRate         float64   `json:"error_rate"`         // 0.0-1.0
	LastCheck         time.Time `json:"last_check"`
}

// Provider represents a cloud provider attached to an organization.
//
// swagger:model Provider
type Provider struct {
	ID           string                 `json:"id"`
	ProviderID   string                 `json:"provider_id"`
	OrgID        string                 `json:"org_id"`
	Type         string                 `json:"type"`
	Name         string                 `json:"name"`
	Region       string                 `json:"region,omitempty"`
	Status       string                 `json:"status"`
	CostTier     string                 `json:"cost_tier"`
	Capabilities []string               `json:"capabilities"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
	Health       *ProviderHealth        `json:"health,omitempty"`
	CreatedAt    time.Time              `json:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at"`
	Links        map[string]string      `json:"links"`
}

// CreateRequest is the request payload for attaching a provider to an organization.
//
// swagger:model ProviderCreateRequest
type CreateRequest struct {
	Type         string                 `json:"type"`
	Name         string                 `json:"name"`
	Region       string                 `json:"region,omitempty"`
	Credentials  Credentials            `json:"credentials"`
	CostTier     string                 `json:"cost_tier"`
	Capabilities []string               `json:"capabilities"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
}

// Validate checks required fields for provider creation.
func (r *CreateRequest) Validate() error {
	if r.Type == "" {
		return ErrProviderTypeRequired
	}
	if !ProviderType(r.Type).IsValid() {
		return ErrProviderTypeInvalid
	}
	if r.Name == "" {
		return ErrProviderNameRequired
	}
	if len(r.Capabilities) == 0 {
		return ErrInvalidCapabilities
	}
	if r.CostTier == "" {
		return ErrInvalidCostTier
	}
	if !CostTier(r.CostTier).IsValid() {
		return ErrInvalidCostTier
	}
	// Validate provider-specific credentials
	return validateCredentials(ProviderType(r.Type), &r.Credentials)
}

// UpdateRequest is the request payload for updating a provider.
type UpdateRequest struct {
	Name         string                 `json:"name,omitempty"`
	CostTier     string                 `json:"cost_tier,omitempty"`
	Capabilities []string               `json:"capabilities,omitempty"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
}

// Validate checks that at least one field is being updated.
func (r *UpdateRequest) Validate() error {
	if r.Name == "" && r.CostTier == "" && len(r.Capabilities) == 0 && len(r.Metadata) == 0 {
		return errors.New("at least one field must be provided for update")
	}
	if r.CostTier != "" && !CostTier(r.CostTier).IsValid() {
		return ErrInvalidCostTier
	}
	return nil
}

// NewProvider creates a provider from a create request.
func NewProvider(id string, orgID string, req *CreateRequest) *Provider {
	now := time.Now().UTC()
	return &Provider{
		ProviderID:   id,
		OrgID:        orgID,
		Type:         req.Type,
		Name:         req.Name,
		Region:       req.Region,
		Status:       string(StatusActive),
		CostTier:     req.CostTier,
		Capabilities: req.Capabilities,
		Metadata:     req.Metadata,
		CreatedAt:    now,
		UpdatedAt:    now,
		Links: map[string]string{
			"self": "/v1/organizations/" + orgID + "/providers/" + id,
		},
	}
}

// validateCredentials checks that required fields for the provider type are present.
func validateCredentials(provType ProviderType, creds *Credentials) error {
	switch provType {
	case ProviderTypeAWS:
		if creds.AccessKeyID == "" || creds.SecretAccessKey == "" || creds.AccountID == "" {
			return errors.New("AWS requires access_key_id, secret_access_key, and account_id")
		}
	case ProviderTypeAzure:
		if creds.SubscriptionID == "" || creds.TenantID == "" || creds.ClientID == "" || creds.ClientSecret == "" {
			return errors.New("Azure requires subscription_id, tenant_id, client_id, and client_secret")
		}
	case ProviderTypeProxmox:
		if creds.ProxmoxHost == "" || creds.ProxmoxUser == "" ||
			(creds.ProxmoxPassword == "" && creds.ProxmoxToken == "") {
			return errors.New("Proxmox requires host, user, and either password or token")
		}
	case ProviderTypeGCP:
		if creds.ProjectID == "" || creds.GoogleCredsJSON == "" {
			return errors.New("GCP requires project_id and google_creds_json")
		}
		// Validate JSON format
		var j interface{}
		if err := json.Unmarshal([]byte(creds.GoogleCredsJSON), &j); err != nil {
			return errors.New("google_creds_json must be valid JSON")
		}
	case ProviderTypeDigitalOcean:
		if creds.APIToken == "" {
			return errors.New("DigitalOcean requires api_token")
		}
	default:
		return ErrProviderTypeInvalid
	}
	return nil
}
