package auth

import (
	"context"
	"testing"
)

func TestNewManager(t *testing.T) {
	providers := map[ProviderType]RepoProvider{
		ProviderGitHub: &mockProvider{providerType: ProviderGitHub},
		ProviderGitLab: &mockProvider{providerType: ProviderGitLab},
	}

	manager := NewManager(providers)

	if manager == nil {
		t.Fatal("expected manager to be non-nil")
	}
	if len(manager.providers) != 2 {
		t.Errorf("expected 2 providers, got %d", len(manager.providers))
	}
}

func TestManagerGetProvider(t *testing.T) {
	githubProvider := &mockProvider{providerType: ProviderGitHub}
	gitlabProvider := &mockProvider{providerType: ProviderGitLab}

	providers := map[ProviderType]RepoProvider{
		ProviderGitHub: githubProvider,
		ProviderGitLab: gitlabProvider,
	}
	manager := NewManager(providers)

	tests := []struct {
		name         string
		providerType ProviderType
		expectError  bool
		expectType   ProviderType
	}{
		{
			name:         "get github provider",
			providerType: ProviderGitHub,
			expectError:  false,
			expectType:   ProviderGitHub,
		},
		{
			name:         "get gitlab provider",
			providerType: ProviderGitLab,
			expectError:  false,
			expectType:   ProviderGitLab,
		},
		{
			name:         "get non-existent provider falls back to github",
			providerType: ProviderType("unknown"),
			expectError:  false,
			expectType:   ProviderGitHub,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider, err := manager.GetProvider(tt.providerType)

			if tt.expectError && err == nil {
				t.Error("expected error, got nil")
			}
			if !tt.expectError && err != nil {
				t.Errorf("expected no error, got %v", err)
			}
			if provider != nil && provider.Type() != tt.expectType {
				t.Errorf("expected provider type %s, got %s", tt.expectType, provider.Type())
			}
		})
	}
}

func TestManagerDefaultProvider(t *testing.T) {
	githubProvider := &mockProvider{providerType: ProviderGitHub}
	gitlabProvider := &mockProvider{providerType: ProviderGitLab}

	providers := map[ProviderType]RepoProvider{
		ProviderGitHub: githubProvider,
		ProviderGitLab: gitlabProvider,
	}
	manager := NewManager(providers)

	defaultProvider := manager.DefaultProvider()
	if defaultProvider == nil {
		t.Fatal("expected default provider to be non-nil")
	}
	if defaultProvider.Type() != ProviderGitHub {
		t.Errorf("expected default provider to be GitHub, got %s", defaultProvider.Type())
	}
}

func TestManagerDefaultProviderEmpty(t *testing.T) {
	manager := NewManager(map[ProviderType]RepoProvider{})

	defaultProvider := manager.DefaultProvider()
	if defaultProvider != nil {
		t.Error("expected default provider to be nil for empty manager")
	}
}

func TestManagerProviders(t *testing.T) {
	providers := map[ProviderType]RepoProvider{
		ProviderGitHub: &mockProvider{providerType: ProviderGitHub},
		ProviderGitLab: &mockProvider{providerType: ProviderGitLab},
	}
	manager := NewManager(providers)

	list := manager.Providers()
	if len(list) != 2 {
		t.Fatalf("expected 2 providers, got %d", len(list))
	}
	if list[0] != ProviderGitHub || list[1] != ProviderGitLab {
		t.Errorf("expected sorted providers [github gitlab], got %v", list)
	}
}

// mockProvider is a mock implementation of RepoProvider for testing
type mockProvider struct {
	providerType ProviderType
}

func (m *mockProvider) AuthCodeURL(state string) string {
	return "https://mock.provider/oauth?state=" + state
}

func (m *mockProvider) ExchangeCode(_ context.Context, _ string) (*UserIdentity, string, error) {
	return &UserIdentity{
		Provider:       m.providerType,
		ProviderUserID: "mock-user-123",
		Username:       "mockuser",
		Email:          "mock@example.com",
	}, "mock-token", nil
}

func (m *mockProvider) GetUser(_ context.Context, _ string) (*UserIdentity, error) {
	return &UserIdentity{
		Provider:       m.providerType,
		ProviderUserID: "mock-user-123",
		Username:       "mockuser",
		Email:          "mock@example.com",
	}, nil
}

func (m *mockProvider) CheckRepositoryAccess(_ context.Context, _ string, owner, repo string) (*RepositoryPermission, error) {
	return &RepositoryPermission{
		Owner: owner,
		Name:  repo,
		Admin: false,
		Push:  true,
		Pull:  true,
	}, nil
}

func (m *mockProvider) Type() ProviderType {
	return m.providerType
}
