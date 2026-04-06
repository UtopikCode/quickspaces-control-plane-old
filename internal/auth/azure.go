// Package auth implements repository provider authentication and authorization.
package auth

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// AzureDevOpsProvider implements RepoProvider for Azure DevOps OAuth.
type AzureDevOpsProvider struct {
	clientID     string
	clientSecret string
	redirectURL  string
	httpClient   *http.Client
}

// NewAzureDevOpsProvider creates a new Azure DevOps OAuth provider.
func NewAzureDevOpsProvider(clientID, clientSecret, redirectURL string) *AzureDevOpsProvider {
	return &AzureDevOpsProvider{
		clientID:     clientID,
		clientSecret: clientSecret,
		redirectURL:  redirectURL,
		httpClient:   &http.Client{},
	}
}

// Type returns the provider type.
func (ap *AzureDevOpsProvider) Type() ProviderType {
	return ProviderAzure
}

// AuthCodeURL returns the Azure DevOps OAuth authorization URL.
// Note: Azure DevOps uses a different OAuth flow than GitHub/GitLab.
// See: https://docs.microsoft.com/en-us/azure/devops/organizations/accounts/use-personal-access-tokens-to-authenticate
func (ap *AzureDevOpsProvider) AuthCodeURL(state string) string {
	return fmt.Sprintf(
		"https://app.vssps.visualstudio.com/oauth2/authorize?client_id=%s&response_type=Assertion&"+
			"scope=%s&redirect_uri=%s&state=%s",
		ap.clientID,
		url.QueryEscape("vso.code identity"),
		ap.redirectURL,
		state,
	)
}

// ExchangeCode exchanges an authorization code for user identity and access token.
func (ap *AzureDevOpsProvider) ExchangeCode(ctx context.Context, code string) (*UserIdentity, string, error) {
	// Exchange code for access token
	accessToken, err := ap.exchangeCodeForToken(ctx, code)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %w", ErrCodeExchange, err)
	}

	// Fetch user identity using the access token
	identity, err := ap.GetUser(ctx, accessToken)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %w", ErrUserFetch, err)
	}

	return identity, accessToken, nil
}

// exchangeCodeForToken performs the server-side token exchange with Azure DevOps.
func (ap *AzureDevOpsProvider) exchangeCodeForToken(ctx context.Context, code string) (string, error) {
	body := url.Values{
		"client_assertion_type": []string{"urn:ietf:params:oauth:client-assertion-type:jwt-bearer"},
		"client_assertion":      []string{ap.clientSecret},
		"assertion":             []string{code},
		"grant_type":            []string{"urn:ietf:params:oauth:grant-type:jwt-bearer"},
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		"https://app.vssps.visualstudio.com/oauth2/token",
		bytes.NewBufferString(body.Encode()),
	)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := ap.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to exchange code: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	var result struct {
		AccessToken string `json:"access_token"` //nolint:tagliatelle
		Error       string `json:"error"`
		ErrorDesc   string `json:"error_description"` //nolint:tagliatelle
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode token response: %w", err)
	}

	if result.Error != "" {
		return "", fmt.Errorf("%w: %s (%s)", ErrAzureDevOpsError, result.Error, result.ErrorDesc)
	}

	if result.AccessToken == "" {
		return "", ErrNoAccessToken
	}

	return result.AccessToken, nil
}

// GetUser retrieves user identity from Azure DevOps using an access token.
func (ap *AzureDevOpsProvider) GetUser(ctx context.Context, accessToken string) (*UserIdentity, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		"https://app.vssps.visualstudio.com/_apis/profile/profiles/me?api-version=1.0",
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Azure DevOps uses Basic auth with PAT or Bearer token
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")

	resp, err := ap.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("%w: status %d: %s", ErrAzureDevOpsAPIError, resp.StatusCode, string(body))
	}

	var user struct {
		ID           string `json:"id"`
		DisplayName  string `json:"displayName"`
		EmailAddress string `json:"emailAddress"`
		PublicAlias  string `json:"publicAlias"`
		Avatar       string `json:"avatar"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, fmt.Errorf("failed to decode user response: %w", err)
	}

	return &UserIdentity{
		Provider:       ProviderAzure,
		ProviderUserID: user.ID,
		Username:       user.PublicAlias,
		Email:          user.EmailAddress,
		Name:           user.DisplayName,
		AvatarURL:      user.Avatar,
	}, nil
}

// CheckRepositoryAccess checks if a user has permission to access a repository.
// For Azure DevOps, owner is the organization, repo is the project/repo.
func (ap *AzureDevOpsProvider) CheckRepositoryAccess(
	ctx context.Context,
	accessToken string,
	owner, repo string,
) (*RepositoryPermission, error) {
	// Get repository information
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		fmt.Sprintf("https://dev.azure.com/%s/_apis/git/repositories/%s?api-version=6.0", owner, repo),
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Create Basic auth with PAT
	auth := base64.StdEncoding.EncodeToString([]byte(":" + accessToken))
	req.Header.Set("Authorization", "Basic "+auth)
	req.Header.Set("Accept", "application/json")

	resp, err := ap.httpClient.Do(req)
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
		ID   string `json:"id"`
		Name string `json:"name"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&repoData); err != nil {
		return nil, fmt.Errorf("failed to decode repo response: %w", err)
	}

	// For Azure DevOps, simplified permission model:
	// If we can read the repo, user has Pull access.
	// We'd need to check user's project role for Admin/Push.
	// For now, assume Pull is granted, and other permissions would require additional checks.
	return &RepositoryPermission{
		Owner: owner,
		Name:  repo,
		Admin: false, // Would need project role check
		Push:  false, // Would need project role check
		Pull:  true,  // Can read since access was successful
	}, nil
}
