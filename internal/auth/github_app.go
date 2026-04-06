package auth

import (
	"context"
	"crypto/rsa"
	"fmt"
	"time"

	jwtv5 "github.com/golang-jwt/jwt/v5"
	"github.com/google/go-github/v60/github"
)

// GitHubAppProvider extends GitHubProvider with GitHub App specific capabilities.
type GitHubAppProvider struct {
	*GitHubProvider
	appID         string
	privateKey    *rsa.PrivateKey
	webhookSecret string
}

// NewGitHubAppProvider creates a new GitHub App provider.
func NewGitHubAppProvider(
	appID, privateKeyStr, webhookSecret, clientID, clientSecret, redirectURL string,
) (*GitHubAppProvider, error) {
	pk, err := jwtv5.ParseRSAPrivateKeyFromPEM([]byte(privateKeyStr))
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key: %w", err)
	}

	return &GitHubAppProvider{
		GitHubProvider: NewGitHubProvider(clientID, clientSecret, redirectURL),
		appID:          appID,
		privateKey:     pk,
		webhookSecret:  webhookSecret,
	}, nil
}

// GenerateAppJWT generates a JWT to authenticate as the GitHub App.
func (gap *GitHubAppProvider) GenerateAppJWT() (string, error) {
	now := time.Now()
	claims := jwtv5.RegisteredClaims{
		Issuer:    gap.appID,
		IssuedAt:  jwtv5.NewNumericDate(now.Add(-60 * time.Second)),
		ExpiresAt: jwtv5.NewNumericDate(now.Add(10 * time.Minute)),
	}

	token := jwtv5.NewWithClaims(jwtv5.SigningMethodRS256, claims)
	tokenStr, err := token.SignedString(gap.privateKey)
	if err != nil {
		return "", fmt.Errorf("failed to sign GitHub App JWT: %w", err)
	}
	return tokenStr, nil
}

// GetInstallationToken retrieves an installation access token for a specific installation ID.
func (gap *GitHubAppProvider) GetInstallationToken(ctx context.Context, installationID int64) (string, error) {
	jwtToken, err := gap.GenerateAppJWT()
	if err != nil {
		return "", err
	}

	// Use go-github to get the installation token
	client := github.NewClient(gap.httpClient).WithAuthToken(jwtToken)
	token, _, err := client.Apps.CreateInstallationToken(ctx, installationID, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create installation token: %w", err)
	}

	if token == nil {
		return "", fmt.Errorf("%w", ErrInstallationTokenEmpty)
	}

	return token.GetToken(), nil
}

// AuthCodeURL returns the OAuth authorization URL for GitHub App user login.
func (gap *GitHubAppProvider) AuthCodeURL(state string) string {
	// For GitHub Apps, we use the same OAuth flow to identify the user,
	// but we don't necessarily need the 'repo' scope anymore if we use installation tokens.
	// We'll keep 'read:user' and 'user:email' for identity.
	return fmt.Sprintf(
		"https://github.com/login/oauth/authorize?client_id=%s&redirect_uri=%s&state=%s",
		gap.clientID, gap.redirectURL, state,
	)
}
