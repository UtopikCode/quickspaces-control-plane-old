// Package auth provides authentication provider implementations.
package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/UtopikCode/quickspaces-control-plane/internal/database"
	"github.com/google/uuid"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"
)

// GitHubOAuthProvider implements AuthProvider for GitHub OAuth2 authentication.
type GitHubOAuthProvider struct {
	clientID     string
	clientSecret string
	redirectURL  string
	config       *oauth2.Config
	db           database.DB
}

var errGitHubAPI = errors.New("github api error")

// NewGitHubOAuthProvider creates a new GitHub OAuth provider.
func NewGitHubOAuthProvider(clientID, clientSecret, redirectURL string, db database.DB) *GitHubOAuthProvider {
	return &GitHubOAuthProvider{
		clientID:     clientID,
		clientSecret: clientSecret,
		redirectURL:  redirectURL,
		db:           db,
		config: &oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURL:  redirectURL,
			Scopes: []string{
				"user:email",
				"read:user",
			},
			Endpoint: github.Endpoint,
		},
	}
}

// Name returns the provider name.
func (p *GitHubOAuthProvider) Name() string {
	return "github"
}

// GetAuthURL returns the URL for starting OAuth flow.
func (p *GitHubOAuthProvider) GetAuthURL(state string) string {
	return p.config.AuthCodeURL(state)
}

// GitHubUser represents a GitHub user from the API.
type GitHubUser struct {
	ID        int    `json:"id"`
	Login     string `json:"login"`
	Email     string `json:"email"`
	AvatarURL string `json:"avatar_url"`
}

// ExchangeCodeForAccount exchanges authorization code for an Account.
// Returns the Account (creating it if necessary).
func (p *GitHubOAuthProvider) ExchangeCodeForAccount(ctx context.Context, code string) (*database.Account, error) {
	token, err := p.config.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("failed to exchange code: %w", err)
	}

	ghUser, err := p.getGitHubUser(ctx, token.AccessToken)
	if err != nil {
		return nil, fmt.Errorf("failed to get GitHub user: %w", err)
	}

	// Try to find existing account by provider + provider ID
	acc, _ := p.db.GetAccountByProviderID(ctx, "github", ghUser.ID)

	if acc != nil {
		// Update existing account with fresh token
		acc.OAuthToken = token.AccessToken
		acc.TokenExpiresAt = &token.Expiry
		acc.UpdatedAt = time.Now()
		if err := p.db.UpdateAccount(ctx, acc); err != nil {
			return nil, fmt.Errorf("failed to update account: %w", err)
		}
		return acc, nil
	}

	// Create new account
	now := time.Now()
	acc = &database.Account{
		ID:             uuid.New().String(),
		Provider:       "github",
		ProviderID:     fmt.Sprintf("%d", ghUser.ID),
		ProviderUserID: fmt.Sprintf("%d", ghUser.ID),
		Username:       ghUser.Login,
		Email:          ghUser.Email,
		AvatarURL:      ghUser.AvatarURL,
		OAuthToken:     token.AccessToken,
		TokenExpiresAt: &token.Expiry,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := p.db.CreateAccount(ctx, acc); err != nil {
		return nil, fmt.Errorf("failed to create account: %w", err)
	}

	return acc, nil
}

// getGitHubUser retrieves authenticated user from GitHub API.
func (p *GitHubOAuthProvider) getGitHubUser(ctx context.Context, accessToken string) (*GitHubUser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/user", nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", accessToken))
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("%w (status %d): %s", errGitHubAPI, resp.StatusCode, string(body))
	}

	var user GitHubUser
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, err
	}

	return &user, nil
}
