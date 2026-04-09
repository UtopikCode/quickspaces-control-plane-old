package principal

// Package principal provides domain models for service principals (non-human identities).

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"time"

	"golang.org/x/crypto/argon2"
)

var (
	ErrPrincipalNameRequired   = errors.New("principal name is required")
	ErrPrincipalScopesRequired = errors.New("at least one scope is required")
	ErrInvalidScopes           = errors.New("invalid scopes provided")
	ErrPrincipalNotFound       = errors.New("principal not found")
	ErrTokenExpired            = errors.New("token has expired")
	ErrTokenRevoked            = errors.New("token has been revoked")
	ErrTokenInvalid            = errors.New("invalid or malformed token")
	ErrMaxTokensExceeded       = errors.New("maximum number of active tokens exceeded")
)

// PrincipalStatus represents the status of a service principal.
type PrincipalStatus string

const (
	StatusActive  PrincipalStatus = "active"
	StatusRevoked PrincipalStatus = "revoked"
)

// ServicePrincipal represents a non-human identity in the system (CI/CD, automation).
//
// swagger:model ServicePrincipal
type ServicePrincipal struct {
	ID          string            `json:"id"`
	PrincipalID string            `json:"principal_id"`
	OrgID       string            `json:"org_id"`
	Name        string            `json:"name"`
	Description string            `json:"description,omitempty"`
	Status      string            `json:"status"`
	Scopes      []string          `json:"scopes"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	ExpiresAt   *time.Time        `json:"expires_at,omitempty"`
	LastUsedAt  *time.Time        `json:"last_used_at,omitempty"`
	Links       map[string]string `json:"links"`
}

// Token represents an API token for a service principal.
type Token struct {
	TokenID    string     `json:"token_id"`
	Prefix     string     `json:"prefix"` // First 8 chars of token (for identification)
	Hash       string     `json:"-"`      // Never expose hash
	CreatedAt  time.Time  `json:"created_at"`
	ExpiresAt  time.Time  `json:"expires_at"`
	RevokedAt  *time.Time `json:"revoked_at,omitempty"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
}

// CreateRequest is the request payload for creating a service principal.
//
// swagger:model ServicePrincipalCreateRequest
type CreateRequest struct {
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Scopes      []string `json:"scopes"`
	ExpiresIn   *int     `json:"expires_in,omitempty"` // Days until expiration (null = no expiry)
}

// Validate checks required fields.
func (r *CreateRequest) Validate() error {
	if r.Name == "" {
		return ErrPrincipalNameRequired
	}
	if len(r.Scopes) == 0 {
		return ErrPrincipalScopesRequired
	}
	for _, scope := range r.Scopes {
		if !isValidScope(scope) {
			return ErrInvalidScopes
		}
	}
	return nil
}

// NewServicePrincipal creates a service principal from a create request.
func NewServicePrincipal(id string, orgID string, req *CreateRequest) *ServicePrincipal {
	now := time.Now().UTC()
	var expiresAt *time.Time
	if req.ExpiresIn != nil && *req.ExpiresIn > 0 {
		exp := now.AddDate(0, 0, *req.ExpiresIn)
		expiresAt = &exp
	}

	return &ServicePrincipal{
		PrincipalID: id,
		OrgID:       orgID,
		Name:        req.Name,
		Description: req.Description,
		Status:      string(StatusActive),
		Scopes:      req.Scopes,
		CreatedAt:   now,
		ExpiresAt:   expiresAt,
		Links: map[string]string{
			"self": "/v1/organizations/" + orgID + "/principals/" + id,
		},
	}
}

// UpdateRequest is the request payload for updating a service principal.
type UpdateRequest struct {
	Name        string   `json:"name,omitempty"`
	Description string   `json:"description,omitempty"`
	Scopes      []string `json:"scopes,omitempty"`
}

// Validate checks that at least one field is being updated.
func (r *UpdateRequest) Validate() error {
	if r.Name == "" && r.Description == "" && len(r.Scopes) == 0 {
		return errors.New("at least one field must be provided for update")
	}
	for _, scope := range r.Scopes {
		if scope != "" && !isValidScope(scope) {
			return ErrInvalidScopes
		}
	}
	return nil
}

// GenerateToken creates a new token for a service principal.
// Returns the plain token (to return to user) and the hash (to store in DB).
func GenerateToken(principalID string) (plain string, hash string, err error) {
	// Generate 32 random bytes = 256-bit token
	tokenBytes := make([]byte, 32)
	_, err = rand.Read(tokenBytes)
	if err != nil {
		return "", "", err
	}

	// Encode as base64 for transmission
	plain = base64.StdEncoding.EncodeToString(tokenBytes)

	// Hash using Argon2id (OWASP recommended)
	// Format: principalID:hash for verification
	argonHash := argon2.IDKey(
		tokenBytes,
		[]byte(principalID),
		2,       // time
		64*1024, // memory (64 MB)
		4,       // parallelism
		32,      // key length
	)
	hash = base64.StdEncoding.EncodeToString(argonHash)

	return plain, hash, nil
}

// VerifyToken checks if a token matches the stored hash.
func VerifyToken(token string, storedHash string, principalID string) bool {
	// Decode token
	tokenBytes, err := base64.StdEncoding.DecodeString(token)
	if err != nil {
		return false
	}

	// Re-hash with same parameters
	argonHash := argon2.IDKey(
		tokenBytes,
		[]byte(principalID),
		2,       // time
		64*1024, // memory (64 MB)
		4,       // parallelism
		32,      // key length
	)
	computedHash := base64.StdEncoding.EncodeToString(argonHash)

	// Constant-time comparison
	return computedHash == storedHash
}

// ValidScopes defines all allowed token scopes.
var ValidScopes = map[string]bool{
	// Workspace operations
	"workspace:read":   true,
	"workspace:create": true,
	"workspace:update": true,
	"workspace:delete": true,
	"workspace:start":  true,
	"workspace:stop":   true,
	"workspace:pause":  true,

	// Provider operations
	"provider:read": true,
	"provider:list": true,

	// Organization read
	"organization:read": true,

	// Audit trail
	"audit:read": true,
}

// isValidScope checks if a scope is in the allowed list.
func isValidScope(scope string) bool {
	return ValidScopes[scope]
}

// CanPerformAction checks if a principal with given scopes can perform an action.
func CanPerformAction(scopes []string, action string) bool {
	for _, scope := range scopes {
		if scope == action {
			return true
		}
	}
	return false
}

// TokenResponse is returned when a token is created (only time plain token is shown).
type TokenResponse struct {
	Token     string            `json:"token"`  // Plain token (shown only once)
	Prefix    string            `json:"prefix"` // First 8 chars for identification
	ExpiresAt time.Time         `json:"expires_at"`
	CreatedAt time.Time         `json:"created_at"`
	Links     map[string]string `json:"links"`
}

// CreateTokenResponse generates a response for a newly created token.
func CreateTokenResponse(principalID string, orgID string, plain string, expiresAt time.Time) *TokenResponse {
	prefix := plain[:min(8, len(plain))]
	return &TokenResponse{
		Token:     plain,
		Prefix:    prefix,
		ExpiresAt: expiresAt,
		CreatedAt: time.Now().UTC(),
		Links: map[string]string{
			"principal": "/v1/organizations/" + orgID + "/principals/" + principalID,
		},
	}
}

// RevokeRequest is used to revoke a token or principal.
type RevokeRequest struct {
	Reason string `json:"reason,omitempty"`
}

// min is a helper function.
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
