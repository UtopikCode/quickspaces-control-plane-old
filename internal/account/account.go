// Package account provides account management functionality.
package account

import (
	"time"
)

// Account represents a single user in quickspaces.
// Account is the root entity; every workspace belongs to exactly one account.
// Currently, only GitHub OAuth is supported.
type Account struct {
	AccountID      string    `json:"account_id"`
	Provider       string    `json:"provider"` // "github"
	ProviderUserID string    `json:"provider_user_id"`
	Username       string    `json:"username"`
	Email          string    `json:"email,omitempty"`
	AvatarURL      string    `json:"avatar_url,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

// AccountRequest is the payload for updating account profile.
type AccountRequest struct {
	Email string `json:"email,omitempty"`
}

// AccountResponse is the response for account endpoints.
type AccountResponse struct {
	AccountID string    `json:"account_id"`
	Provider  string    `json:"provider"`
	Username  string    `json:"username"`
	Email     string    `json:"email,omitempty"`
	AvatarURL string    `json:"avatar_url,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// ToResponse converts an Account to its response representation.
func (a *Account) ToResponse() AccountResponse {
	return AccountResponse{
		AccountID: a.AccountID,
		Provider:  a.Provider,
		Username:  a.Username,
		Email:     a.Email,
		AvatarURL: a.AvatarURL,
		CreatedAt: a.CreatedAt,
	}
}
