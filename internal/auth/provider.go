package auth

import (
	"context"
	"sort"
)

// ProviderType identifies the OAuth provider.
type ProviderType string

const (
	// ProviderGitHub is the GitHub provider type.
	ProviderGitHub ProviderType = "github"
	// ProviderGitLab is the GitLab provider type.
	ProviderGitLab ProviderType = "gitlab"
	// ProviderAzure is the Azure DevOps provider type.
	ProviderAzure ProviderType = "azure"
)

// UserIdentity represents a normalized user from any provider.
type UserIdentity struct {
	// Provider-specific fields
	Provider       ProviderType // "github", "gitlab", "azure"
	ProviderUserID string       // Provider's user ID (not email or username)
	Username       string       // Human-readable username if available
	Email          string       // Email address if available

	// Common profile fields
	Name      string
	AvatarURL string
	Bio       string
}

// RepositoryPermission represents a user's permission on a repository.
type RepositoryPermission struct {
	Owner string // e.g. "microsoft" for Microsoft/vscode
	Name  string // e.g. "vscode"
	Admin bool   // Can modify repo settings, branches, collaborators
	Push  bool   // Can push code
	Pull  bool   // Can read code
}

// RepoProvider abstracts OAuth and repository permission operations for any provider.
// All implementations must be stateless and handle errors gracefully.
type RepoProvider interface {
	// AuthCodeURL returns the OAuth authorization URL.
	// state should be a random string unique to the session for CSRF protection.
	AuthCodeURL(state string) string

	// ExchangeCode exchanges an authorization code for user identity and access token.
	// The returned token should be short-lived and NOT stored permanently.
	// Provider-specific token exchange happens here; we don't store the token in DB.
	ExchangeCode(ctx context.Context, code string) (*UserIdentity, string, error)

	// GetUser retrieves user identity using a short-lived access token.
	// This is called post-authentication to refresh user data.
	GetUser(ctx context.Context, accessToken string) (*UserIdentity, error)

	// CheckRepositoryAccess checks if a user has the requested permission on a repository.
	// owner and repo are provider-specific identifiers.
	// accessToken should be a valid short-lived token for the user.
	CheckRepositoryAccess(ctx context.Context, accessToken string, owner, repo string) (*RepositoryPermission, error)

	// Type returns the provider type.
	Type() ProviderType
}

// Manager handles routing to the correct provider and caching common operations.
type Manager struct {
	providers map[ProviderType]RepoProvider
}

// NewManager creates a provider manager with the given providers.
func NewManager(providers map[ProviderType]RepoProvider) *Manager {
	return &Manager{
		providers: providers,
	}
}

// GetProvider returns the provider for the given type, or an error if not found.
func (m *Manager) GetProvider(providerType ProviderType) (RepoProvider, error) { //nolint:ireturn
	if provider, ok := m.providers[providerType]; ok {
		return provider, nil
	}
	// Return GitHub by default for backward compatibility
	if provider, ok := m.providers[ProviderGitHub]; ok {
		return provider, nil
	}
	return nil, ErrProviderNotFound
}

// DefaultProvider returns the default provider (GitHub for backward compatibility).
func (m *Manager) DefaultProvider() RepoProvider { //nolint:ireturn
	provider, _ := m.GetProvider(ProviderGitHub)
	return provider
}

// Providers returns the configured provider types in stable order.
func (m *Manager) Providers() []ProviderType {
	providerTypes := make([]ProviderType, 0, len(m.providers))
	for providerType := range m.providers {
		providerTypes = append(providerTypes, providerType)
	}
	sort.Slice(providerTypes, func(i, j int) bool {
		return providerTypes[i] < providerTypes[j]
	})
	return providerTypes
}
