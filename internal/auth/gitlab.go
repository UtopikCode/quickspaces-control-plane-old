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

// GitLabProvider implements RepoProvider for GitLab OAuth.
type GitLabProvider struct {
	clientID     string
	clientSecret string
	redirectURL  string
	baseURL      string // e.g., "https://gitlab.com" or self-hosted GitLab instance
	httpClient   *http.Client
}

// NewGitLabProvider creates a new GitLab OAuth provider.
// baseURL should be the GitLab instance URL (e.g., "https://gitlab.com" or "https://gitlab.company.com").
func NewGitLabProvider(clientID, clientSecret, redirectURL, baseURL string) *GitLabProvider {
	if baseURL == "" {
		baseURL = "https://gitlab.com"
	}
	return &GitLabProvider{
		clientID:     clientID,
		clientSecret: clientSecret,
		redirectURL:  redirectURL,
		baseURL:      baseURL,
		httpClient:   &http.Client{},
	}
}

// Type returns the provider type.
func (gp *GitLabProvider) Type() ProviderType {
	return ProviderGitLab
}

// AuthCodeURL returns the GitLab OAuth authorization URL.
func (gp *GitLabProvider) AuthCodeURL(state string) string {
	return fmt.Sprintf(
		"%s/oauth/authorize?client_id=%s&redirect_uri=%s&response_type=code&scope=%s&state=%s",
		gp.baseURL, gp.clientID, url.QueryEscape(gp.redirectURL), "read_api read_repository", state,
	)
}

// ExchangeCode exchanges an authorization code for user identity and access token.
func (gp *GitLabProvider) ExchangeCode(ctx context.Context, code string) (*UserIdentity, string, error) {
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

// exchangeCodeForToken performs the server-side token exchange with GitLab.
func (gp *GitLabProvider) exchangeCodeForToken(ctx context.Context, code string) (string, error) {
	body := url.Values{
		"client_id":     []string{gp.clientID},
		"client_secret": []string{gp.clientSecret},
		"code":          []string{code},
		"grant_type":    []string{"authorization_code"},
		"redirect_uri":  []string{gp.redirectURL},
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		gp.baseURL+"/oauth/token",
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
		return "", fmt.Errorf("%w: %s (%s)", ErrGitLabError, result.Error, result.ErrorDesc)
	}

	if result.AccessToken == "" {
		return "", ErrNoAccessToken
	}

	return result.AccessToken, nil
}

// GetUser retrieves user identity from GitLab using an access token.
func (gp *GitLabProvider) GetUser(ctx context.Context, accessToken string) (*UserIdentity, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, gp.baseURL+"/api/v4/user", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("PRIVATE-TOKEN", accessToken)
	req.Header.Set("Accept", "application/json")

	resp, err := gp.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("%w: status %d: %s", ErrGitLabAPIError, resp.StatusCode, string(body))
	}

	var user struct {
		ID        int    `json:"id"`
		Username  string `json:"username"`
		Email     string `json:"email"`
		Name      string `json:"name"`
		AvatarURL string `json:"avatar_url"` //nolint:tagliatelle
		Bio       string `json:"bio"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, fmt.Errorf("failed to decode user response: %w", err)
	}

	return &UserIdentity{
		Provider:       ProviderGitLab,
		ProviderUserID: fmt.Sprintf("%d", user.ID),
		Username:       user.Username,
		Email:          user.Email,
		Name:           user.Name,
		AvatarURL:      user.AvatarURL,
		Bio:            user.Bio,
	}, nil
}

// CheckRepositoryAccess checks if a user has permission to access a repository.
// For GitLab, owner is the project path or ID, repo is typically not used separately.
// The full project path is usually "owner/repo" or provided as a single ID.
func (gp *GitLabProvider) CheckRepositoryAccess(
	ctx context.Context,
	accessToken string,
	owner, repo string,
) (*RepositoryPermission, error) {
	// Build project path: "owner/repo"
	projectPath := owner + "/" + repo

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		fmt.Sprintf("%s/api/v4/projects/%s", gp.baseURL, url.QueryEscape(projectPath)),
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("PRIVATE-TOKEN", accessToken)
	req.Header.Set("Accept", "application/json")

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

	var projectData struct {
		Permissions struct {
			ProjectAccess struct {
				Level int `json:"access_level"` //nolint:tagliatelle
			} `json:"project_access"` //nolint:tagliatelle
		} `json:"permissions"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&projectData); err != nil {
		return nil, fmt.Errorf("failed to decode project response: %w", err)
	}

	// GitLab access levels:
	// 10: Guest, 20: Reporter, 30: Developer, 40: Maintainer, 50: Owner
	level := projectData.Permissions.ProjectAccess.Level
	return &RepositoryPermission{
		Owner: owner,
		Name:  repo,
		Admin: level >= 40, // Maintainer or Owner
		Push:  level >= 30, // Developer or higher
		Pull:  level >= 10, // Guest or higher
	}, nil
}
