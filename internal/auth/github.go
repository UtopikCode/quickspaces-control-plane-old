package auth

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// GitHubClient manages GitHub authentication and API interactions.
type GitHubClient struct {
	clientID     string
	clientSecret string
	redirectURL  string
	httpClient   *http.Client
}

// NewGitHubClient creates a new GitHub API client.
func NewGitHubClient(clientID, clientSecret, redirectURL string) *GitHubClient {
	return &GitHubClient{
		clientID:     clientID,
		clientSecret: clientSecret,
		redirectURL:  redirectURL,
		httpClient:   &http.Client{},
	}
}

// AuthCodeURL returns the GitHub auth URL for user redirects.
// In production, add proper state parameter handling.
func (gc *GitHubClient) AuthCodeURL(state string) string {
	return fmt.Sprintf(
		"https://github.com/login/oauth/authorize?client_id=%s&redirect_uri=%s&scope=%s&state=%s",
		gc.clientID, gc.redirectURL, "read:user user:email repo", state,
	)
}

// ExchangeCode exchanges an authorization code for an access token.
// This requires a server-side exchange (not implemented here).
// See: https://docs.github.com/en/developers/apps/building-oauth-apps/authorizing-oauth-apps
func (gc *GitHubClient) ExchangeCode(code string) (string, error) {
	// TODO: Implement token exchange
	// POST to https://github.com/login/oauth/access_token with client_id, client_secret, code
	return "", fmt.Errorf("not implemented")
}

// GetUser retrieves the authenticated user's GitHub profile.
// Requires a valid GitHub access token.
func (gc *GitHubClient) GetUser(accessToken string) (*GitHubUser, error) {
	req, err := http.NewRequest("GET", "https://api.github.com/user", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	resp, err := gc.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("github API error: status %d: %s", resp.StatusCode, string(body))
	}

	var user GitHubUser
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, fmt.Errorf("failed to decode user response: %w", err)
	}

	return &user, nil
}

// GitHubUser represents a GitHub user profile.
type GitHubUser struct {
	ID        int    `json:"id"`
	Login     string `json:"login"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
	Bio       string `json:"bio"`
}

// IsUserMemberOfOrg checks if a user is a member of a GitHub organization.
// Requires a valid GitHub access token with org:read scope.
func (gc *GitHubClient) IsUserMemberOfOrg(accessToken, org, username string) (bool, error) {
	req, err := http.NewRequest("GET", fmt.Sprintf("https://api.github.com/orgs/%s/members/%s", org, username), nil)
	if err != nil {
		return false, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)
	resp, err := gc.httpClient.Do(req)
	if err != nil {
		return false, fmt.Errorf("failed to check org membership: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusNoContent, http.StatusOK:
		return true, nil
	case http.StatusNotFound:
		return false, nil
	default:
		body, _ := io.ReadAll(resp.Body)
		return false, fmt.Errorf("github API error: status %d: %s", resp.StatusCode, string(body))
	}
}

// CanUserAccessRepo checks if a user has access to a repository.
func (gc *GitHubClient) CanUserAccessRepo(accessToken, owner, repo string) (bool, error) {
	req, err := http.NewRequest("GET", fmt.Sprintf("https://api.github.com/repos/%s/%s", owner, repo), nil)
	if err != nil {
		return false, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)
	resp, err := gc.httpClient.Do(req)
	if err != nil {
		return false, fmt.Errorf("failed to check repo access: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		return true, nil
	case http.StatusNotFound, http.StatusForbidden:
		return false, nil
	default:
		body, _ := io.ReadAll(resp.Body)
		return false, fmt.Errorf("github API error: status %d: %s", resp.StatusCode, string(body))
	}
}
