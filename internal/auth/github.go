package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// GitHubProvider implements RepoProvider for GitHub OAuth.
type GitHubProvider struct {
	clientID     string
	clientSecret string
	redirectURL  string
	httpClient   *http.Client
}

// NewGitHubProvider creates a new GitHub OAuth provider.
func NewGitHubProvider(clientID, clientSecret, redirectURL string) *GitHubProvider {
	return &GitHubProvider{
		clientID:     clientID,
		clientSecret: clientSecret,
		redirectURL:  redirectURL,
		httpClient:   &http.Client{},
	}
}

// Type returns the provider type.
func (gp *GitHubProvider) Type() ProviderType {
	return ProviderGitHub
}

// AuthCodeURL returns the GitHub OAuth authorization URL.
func (gp *GitHubProvider) AuthCodeURL(state string) string {
	return fmt.Sprintf(
		"https://github.com/login/oauth/authorize?client_id=%s&redirect_uri=%s&scope=%s&state=%s",
		gp.clientID, gp.redirectURL, "read:user user:email repo", state,
	)
}

// ExchangeCode exchanges an authorization code for user identity and access token.
// Returns the UserIdentity, short-lived access token, and error.
func (gp *GitHubProvider) ExchangeCode(ctx context.Context, code string) (*UserIdentity, string, error) {
	// Exchange code for access token
	accessToken, err := gp.exchangeCodeForToken(ctx, code)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %w", ErrCodeExchange, err)
	}

	// Fetch user identity using the access token
	identity, err := gp.GetUser(ctx, accessToken)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %w", ErrUserFetch, err)
	}

	return identity, accessToken, nil
}

// exchangeCodeForToken performs the server-side token exchange with GitHub.
func (gp *GitHubProvider) exchangeCodeForToken(ctx context.Context, code string) (string, error) {
	body := url.Values{
		"client_id":     []string{gp.clientID},
		"client_secret": []string{gp.clientSecret},
		"code":          []string{code},
		"redirect_uri":  []string{gp.redirectURL},
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		"https://github.com/login/oauth/access_token",
		bytes.NewBufferString(body.Encode()),
	)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := gp.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to exchange code: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	var result struct {
		AccessToken string `json:"access_token"` //nolint:tagliatelle
		TokenType   string `json:"token_type"`   //nolint:tagliatelle
		Error       string `json:"error"`
		ErrorDesc   string `json:"error_description"` //nolint:tagliatelle
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode token response: %w", err)
	}

	if result.Error != "" {
		return "", fmt.Errorf("%w: %s (%s)", ErrGitHubError, result.Error, result.ErrorDesc)
	}

	if result.AccessToken == "" {
		return "", ErrNoAccessToken
	}

	return result.AccessToken, nil
}

// GetUser retrieves user identity from GitHub using an access token.
func (gp *GitHubProvider) GetUser(ctx context.Context, accessToken string) (*UserIdentity, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/user", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	resp, err := gp.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("%w: status %d: %s", ErrGitHubAPIError, resp.StatusCode, string(body))
	}

	var user struct {
		ID        int    `json:"id"`
		Login     string `json:"login"`
		Email     string `json:"email"`
		Name      string `json:"name"`
		AvatarURL string `json:"avatar_url"` //nolint:tagliatelle
		Bio       string `json:"bio"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, fmt.Errorf("failed to decode user response: %w", err)
	}

	return &UserIdentity{
		Provider:       ProviderGitHub,
		ProviderUserID: fmt.Sprintf("%d", user.ID),
		Username:       user.Login,
		Email:          user.Email,
		Name:           user.Name,
		AvatarURL:      user.AvatarURL,
		Bio:            user.Bio,
	}, nil
}

// CheckRepositoryAccess checks if a user has permission to access a repository.
// Returns permission details or error if access check fails.
func (gp *GitHubProvider) CheckRepositoryAccess(
	ctx context.Context,
	accessToken string,
	owner, repo string,
) (*RepositoryPermission, error) {
	// For GitHub, check both repo visibility and user permissions
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		fmt.Sprintf("https://api.github.com/repos/%s/%s", owner, repo),
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	resp, err := gp.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to check access: %w", ErrRepositoryAccessCheck, err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusForbidden {
			return nil, ErrUnauthorized
		}
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("%w: status %d: %s", ErrRepositoryAccessCheck, resp.StatusCode, string(body))
	}

	var repoData struct {
		Permissions struct {
			Admin bool `json:"admin"`
			Push  bool `json:"push"`
			Pull  bool `json:"pull"`
		} `json:"permissions"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&repoData); err != nil {
		return nil, fmt.Errorf("failed to decode repo response: %w", err)
	}

	return &RepositoryPermission{
		Owner: owner,
		Name:  repo,
		Admin: repoData.Permissions.Admin,
		Push:  repoData.Permissions.Push,
		Pull:  repoData.Permissions.Pull,
	}, nil
}
