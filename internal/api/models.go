package api

import (
	"time"
)

// ============================================================================
// Authentication Models
// ============================================================================

// AuthLoginResponse represents the response from OAuth login initiation.
// @Description Response containing the OAuth authorization URL.
type AuthLoginResponse struct {
	// The URL where the user should be redirected to authenticate
	RedirectURL string `example:"https://github.com/login/oauth/authorize?client_id=..." json:"redirect_url"`
}

// AuthCallbackRequest represents the OAuth callback data from the provider.
// @Description OAuth callback data containing authorization code and CSRF state.
type AuthCallbackRequest struct {
	// Authorization code received from the OAuth provider
	Code string `binding:"required" example:"gho_16C7e42F292c6912E7710c3c4fda3c5d1234" json:"code"`
	// CSRF protection state token (must match the one from login request)
	State string `binding:"required" example:"a1b2c3d4-e5f6-7890-abcd-ef1234567890" json:"state"`
}

// AuthCallbackResponse represents the authenticated account after successful OAuth exchange.
// @Description Session information for an authenticated user.
type AuthCallbackResponse struct {
	// Unique account identifier (UUID)
	AccountID string `example:"550e8400-e29b-41d4-a716-446655440000" json:"account_id"`
	// Display name from the identity provider
	Username string `example:"octocat" json:"username"`
	// Authentication provider identifier (github, gitlab, oidc, etc.)
	Provider string `example:"github" json:"provider"`
	// Session token to use for authenticated requests (Bearer token format)
	SessionToken string `example:"550e8400-e29b-41d4-a716-446655440000" json:"session_token"`
	// Token expiration in seconds
	ExpiresIn int `example:"86400" json:"expires_in"`
}

// ============================================================================
// Workspace Models
// ============================================================================

// WorkspaceCreateRequest represents the payload for creating a workspace.
// @Description Request to create a new workspace.
type WorkspaceCreateRequest struct {
	// Source type identifier (e.g., "github_repo", "image", "empty")
	SourceType string `binding:"required" example:"github_repo" json:"source_type"`
	// Provider-specific source configuration (opaque JSON)
	SourceConfig map[string]interface{} `binding:"required" json:"source_config"`
	// Execution adapter type (docker, podman, vm, proxmox, etc.)
	AdapterType string `binding:"required" example:"docker" json:"adapter_type"`
	// Adapter-specific runtime configuration (opaque JSON)
	RuntimeConfig map[string]interface{} `json:"runtime_config"`
}

// WorkspaceResponse represents a workspace in the system.
// @Description A workspace is an isolated execution environment.
type WorkspaceResponse struct {
	// Unique workspace identifier (UUID)
	ID string `example:"550e8400-e29b-41d4-a716-446655440001" json:"id"`
	// Owning account identifier (UUID)
	AccountID string `example:"550e8400-e29b-41d4-a716-446655440000" json:"account_id"`
	// Source type identifier (e.g., "github_repo")
	SourceType string `example:"github_repo" json:"source_type"`
	// Provider-specific source configuration
	SourceConfig map[string]interface{} `json:"source_config"`
	// Execution adapter type
	AdapterType string `example:"docker" json:"adapter_type"`
	// Adapter-specific runtime configuration
	RuntimeConfig map[string]interface{} `json:"runtime_config"`
	// Desired state (created, running, paused, stopped)
	DesiredState string `enum:"created,running,paused,stopped" example:"running" json:"desired_state"`
	// Actual state reported by runner (created, running, paused, stopped)
	ActualState string `enum:"created,running,paused,stopped" example:"running" json:"actual_state"`
	// Assigned runner UUID (nil if unassigned)
	RunnerID *string `example:"550e8400-e29b-41d4-a716-446655440002" json:"runner_id,omitempty"`
	// Connection URL (set by runner when actual_state = running)
	ConnectionURL *string `example:"http://workspace-1.internal:8080" json:"connection_url,omitempty"`
	// Workspace creation timestamp (RFC3339)
	CreatedAt time.Time `example:"2026-04-11T10:00:00Z" json:"created_at"`
	// Last workspace update timestamp (RFC3339)
	UpdatedAt time.Time `example:"2026-04-11T10:05:00Z" json:"updated_at"`
}

// WorkspaceUpdateRequest represents the payload for updating a workspace.
// @Description Request to update workspace desired state.
type WorkspaceUpdateRequest struct {
	// Target state (running, paused, stopped)
	DesiredState string `binding:"required" enum:"running,paused,stopped" example:"running" json:"desired_state"`
}

// ============================================================================
// Runner Models
// ============================================================================

// RunnerRegistrationRequest represents the payload for registering a runner.
// @Description Runner registration payload.
type RunnerRegistrationRequest struct {
	// User-assigned unique runner identifier (DNS name or UUID)
	RunnerID string `binding:"required" description:"Unique identifier for the runner" example:"runner-1" json:"runner_id"`
	// Maximum number of concurrent workspaces this runner can handle
	MaxConcurrentWorkspaces int `example:"10" json:"max_concurrent_workspaces"`
	// Runner metadata (opaque JSON: region, container_runtime, tags, etc.)
	Tags map[string]interface{} `json:"tags"`
}

// RunnerRegistrationResponse represents the response from runner registration.
// @Description Successful runner registration response.
type RunnerRegistrationResponse struct {
	// Unique runner identifier (UUID)
	ID string `example:"550e8400-e29b-41d4-a716-446655440002" json:"id"`
	// User-assigned runner identifier
	RunnerID string `example:"runner-1" json:"runner_id"`
	// Registration timestamp (RFC3339)
	CreatedAt time.Time `example:"2026-04-11T10:00:00Z" json:"created_at"`
	// Issued secret for authenticated runner requests (shown only once)
	Secret string `example:"ghs_1234567890abcdef1234567890abcdef1234" json:"secret"`
}

// RunnerHeartbeatRequest represents the payload for runner heartbeat.
// @Description Runner heartbeat and state update.
type RunnerHeartbeatRequest struct {
	// Current status (online, offline)
	Status string `enum:"online,offline" example:"online" json:"status"`
	// Runner metadata (opaque JSON)
	Tags map[string]interface{} `json:"tags,omitempty"`
}

// RunnerResponse represents a registered runner.
// @Description A runner is a compute node that executes workspaces.
type RunnerResponse struct {
	// Unique runner identifier (UUID)
	ID string `example:"550e8400-e29b-41d4-a716-446655440002" json:"id"`
	// User-assigned unique runner identifier
	RunnerID string `example:"runner-1" json:"runner_id"`
	// Current status (online, offline)
	Status string `enum:"online,offline" example:"online" json:"status"`
	// Last heartbeat timestamp (RFC3339)
	LastHeartbeatAt *time.Time `example:"2026-04-11T10:05:00Z" json:"last_heartbeat_at,omitempty"`
	// Maximum concurrent workspaces this runner can handle
	MaxConcurrentWorkspaces int `example:"10" json:"max_concurrent_workspaces"`
	// Runner metadata and capabilities (e.g. {"region": "us-west-1", "container_runtime": "docker"})
	Tags map[string]interface{} `json:"tags"`
	// Runner registration timestamp (RFC3339)
	CreatedAt time.Time `example:"2026-04-11T10:00:00Z" json:"created_at"`
	// Last update timestamp (RFC3339)
	UpdatedAt time.Time `example:"2026-04-11T10:05:00Z" json:"updated_at"`
}

// ============================================================================
// Account Models
// ============================================================================

// AccountResponse represents an authenticated user account.
// @Description User account linked to an identity provider.
type AccountResponse struct {
	// Unique account identifier (UUID)
	ID string `example:"550e8400-e29b-41d4-a716-446655440000" json:"id"`
	// Authentication provider identifier (github, gitlab, oidc, etc.)
	Provider string `example:"github" json:"provider"`
	// Provider-specific user identifier
	ProviderID string `example:"12345" json:"provider_id"`
	// Provider user identifier in string form
	ProviderUserID string `example:"12345" json:"provider_user_id"`
	// Display username from provider
	Username string `example:"octocat" json:"username"`
	// Email address from provider
	Email string `example:"octocat@example.com" json:"email"`
	// Avatar URL from provider
	AvatarURL string `example:"https://avatars.githubusercontent.com/u/12345?v=4" json:"avatar_url,omitempty"`
	// Account creation timestamp (RFC3339)
	CreatedAt time.Time `example:"2026-04-11T10:00:00Z" json:"created_at"`
	// Last update timestamp (RFC3339)
	UpdatedAt time.Time `example:"2026-04-11T10:05:00Z" json:"updated_at"`
}

// ============================================================================
// Error Models
// ============================================================================

// ErrorResponse represents an API error.
// @Description Standard error response.
type ErrorResponse struct {
	// Human-readable error message
	Error string `example:"workspace not found" json:"error"`
}

// ============================================================================
// Health Check Models
// ============================================================================

// HealthResponse represents the health check response.
// @Description Health check status.
type HealthResponse struct {
	// Service status (ok, degraded, unavailable)
	Status string `enum:"ok,degraded,unavailable" example:"ok" json:"status"`
	// Service version
	Version string `example:"1.0.0" json:"version"`
	// Timestamp of the health check (RFC3339)
	Timestamp time.Time `example:"2026-04-11T10:00:00Z" json:"timestamp"`
}
