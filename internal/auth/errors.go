package auth

import "errors"

// Auth errors returned by the OAuth authentication providers.
var (
	ErrProviderNotFound      = errors.New("provider not found")
	ErrInvalidToken          = errors.New("invalid token")
	ErrTokenExpired          = errors.New("token expired")
	ErrCodeExchange          = errors.New("failed to exchange authorization code")
	ErrUserFetch             = errors.New("failed to fetch user information")
	ErrRepositoryAccessCheck = errors.New("failed to check repository access")
	ErrUnauthorized          = errors.New("unauthorized")

	ErrNoAccessToken          = errors.New("no access token in response")
	ErrGitHubError            = errors.New("github error")
	ErrGitHubAPIError         = errors.New("github API error")
	ErrGitLabError            = errors.New("gitlab error")
	ErrGitLabAPIError         = errors.New("gitlab API error")
	ErrAzureDevOpsError       = errors.New("azure devops error")
	ErrAzureDevOpsAPIError    = errors.New("azure devops API error")
	ErrInstallationTokenEmpty = errors.New("installation token response was empty")
)
