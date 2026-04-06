package auth

import (
	"errors"
	"testing"
)

func TestAuthErrors(t *testing.T) {
	tests := map[string]struct {
		err      error
		expected string
	}{
		"ErrProviderNotFound":       {ErrProviderNotFound, "provider not found"},
		"ErrInvalidToken":           {ErrInvalidToken, "invalid token"},
		"ErrTokenExpired":           {ErrTokenExpired, "token expired"},
		"ErrCodeExchange":           {ErrCodeExchange, "failed to exchange authorization code"},
		"ErrUserFetch":              {ErrUserFetch, "failed to fetch user information"},
		"ErrRepositoryAccessCheck":  {ErrRepositoryAccessCheck, "failed to check repository access"},
		"ErrUnauthorized":           {ErrUnauthorized, "unauthorized"},
		"ErrNoAccessToken":          {ErrNoAccessToken, "no access token in response"},
		"ErrGitHubError":            {ErrGitHubError, "github error"},
		"ErrGitHubAPIError":         {ErrGitHubAPIError, "github API error"},
		"ErrGitLabError":            {ErrGitLabError, "gitlab error"},
		"ErrGitLabAPIError":         {ErrGitLabAPIError, "gitlab API error"},
		"ErrAzureDevOpsError":       {ErrAzureDevOpsError, "azure devops error"},
		"ErrAzureDevOpsAPIError":    {ErrAzureDevOpsAPIError, "azure devops API error"},
		"ErrInstallationTokenEmpty": {ErrInstallationTokenEmpty, "installation token response was empty"},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if tt.err == nil {
				t.Fatal("expected non-nil error")
			}

			if got := tt.err.Error(); got != tt.expected {
				t.Fatalf("expected error message %q, got %q", tt.expected, got)
			}

			if !errors.Is(tt.err, tt.err) {
				t.Fatalf("expected errors.Is to match the error itself")
			}
		})
	}

	for name, err := range map[string]error{
		"ErrProviderNotFound":       ErrProviderNotFound,
		"ErrInvalidToken":           ErrInvalidToken,
		"ErrTokenExpired":           ErrTokenExpired,
		"ErrCodeExchange":           ErrCodeExchange,
		"ErrUserFetch":              ErrUserFetch,
		"ErrRepositoryAccessCheck":  ErrRepositoryAccessCheck,
		"ErrUnauthorized":           ErrUnauthorized,
		"ErrNoAccessToken":          ErrNoAccessToken,
		"ErrGitHubError":            ErrGitHubError,
		"ErrGitHubAPIError":         ErrGitHubAPIError,
		"ErrGitLabError":            ErrGitLabError,
		"ErrGitLabAPIError":         ErrGitLabAPIError,
		"ErrAzureDevOpsError":       ErrAzureDevOpsError,
		"ErrAzureDevOpsAPIError":    ErrAzureDevOpsAPIError,
		"ErrInstallationTokenEmpty": ErrInstallationTokenEmpty,
	} {
		for otherName, otherErr := range map[string]error{
			"ErrProviderNotFound":       ErrProviderNotFound,
			"ErrInvalidToken":           ErrInvalidToken,
			"ErrTokenExpired":           ErrTokenExpired,
			"ErrCodeExchange":           ErrCodeExchange,
			"ErrUserFetch":              ErrUserFetch,
			"ErrRepositoryAccessCheck":  ErrRepositoryAccessCheck,
			"ErrUnauthorized":           ErrUnauthorized,
			"ErrNoAccessToken":          ErrNoAccessToken,
			"ErrGitHubError":            ErrGitHubError,
			"ErrGitHubAPIError":         ErrGitHubAPIError,
			"ErrGitLabError":            ErrGitLabError,
			"ErrGitLabAPIError":         ErrGitLabAPIError,
			"ErrAzureDevOpsError":       ErrAzureDevOpsError,
			"ErrAzureDevOpsAPIError":    ErrAzureDevOpsAPIError,
			"ErrInstallationTokenEmpty": ErrInstallationTokenEmpty,
		} {
			if name == otherName {
				continue
			}
			if errors.Is(err, otherErr) {
				t.Fatalf("expected %s not to match %s", name, otherName)
			}
		}
	}
}
