package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/UtopikCode/quickspaces-control-plane/internal/account"
	"github.com/UtopikCode/quickspaces-control-plane/internal/database"
	"github.com/google/uuid"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"
)

// GitHubOAuthProvider handles GitHub OAuth2 authentication.
type GitHubOAuthProvider struct {
	clientID     string
	clientSecret string
	redirectURL  string
	config       *oauth2.Config
	db           database.DB
}

// GitHubUser represents a GitHub user from the API.
type GitHubUser struct {
	ID        int    `json:"id"`
	Login     string `json:"login"`
	Email     string `json:"email"`
	AvatarURL string `json:"avatar_url"`
}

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

// AuthCodeURL returns the URL for starting OAuth flow.
func (p *GitHubOAuthProvider) AuthCodeURL(state string) string {
	return p.config.AuthCodeURL(state)
}

// Exchange exchanges authorization code for account ID.
func (p *GitHubOAuthProvider) Exchange(ctx context.Context, code string) (string, error) {
	token, err := p.config.Exchange(ctx, code)
	if err != nil {
		return "", fmt.Errorf("failed to exchange code: %w", err)
	}

	ghUser, err := p.getGitHubUser(ctx, token.AccessToken)
	if err != nil {
		return "", fmt.Errorf("failed to get GitHub user: %w", err)
	}

	acc, _ := p.db.GetAccountByProvider(ctx, "github", fmt.Sprintf("%d", ghUser.ID))

	if acc != nil {
		acc.Email = ghUser.Email
		acc.Username = ghUser.Login
		acc.AvatarURL = ghUser.AvatarURL
		if err := p.db.UpdateAccount(ctx, acc); err != nil {
			return "", err
		}
		return acc.AccountID, nil
	}

	acc = &account.Account{
		AccountID:      uuid.New().String(),
		Provider:       "github",
		ProviderUserID: fmt.Sprintf("%d", ghUser.ID),
		Username:       ghUser.Login,
		Email:          ghUser.Email,
		AvatarURL:      ghUser.AvatarURL,
		CreatedAt:      time.Now(),
	}
	if err := p.db.CreateAccount(ctx, acc); err != nil {
		return "", err
	}

	return acc.AccountID, nil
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
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("GitHub API error (%d): %s", resp.StatusCode, string(body))
	}

	var user GitHubUser
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, err
	}

	return &user, nil
}
