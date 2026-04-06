package auth

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"strings"
	"testing"
)

func TestGitHubProviderAuthCodeURL(t *testing.T) {
	provider := NewGitHubProvider("client-id", "client-secret", "http://localhost/callback")
	if provider.Type() != ProviderGitHub {
		t.Fatalf("expected provider type github, got %s", provider.Type())
	}
	url := provider.AuthCodeURL("state123")
	if !strings.Contains(url, "client_id=client-id") || !strings.Contains(url, "state=state123") {
		t.Fatalf("unexpected auth code url: %s", url)
	}
}

func TestGitLabProviderDefaultBaseURLAndAuthCodeURL(t *testing.T) {
	provider := NewGitLabProvider("client-id", "client-secret", "http://localhost/callback", "")
	if provider.Type() != ProviderGitLab {
		t.Fatalf("expected provider type gitlab, got %s", provider.Type())
	}
	if provider.baseURL != "https://gitlab.com" {
		t.Fatalf("expected default baseURL https://gitlab.com, got %s", provider.baseURL)
	}
	url := provider.AuthCodeURL("state123")
	if !strings.Contains(url, "https://gitlab.com/oauth/authorize") {
		t.Fatalf("unexpected auth code url: %s", url)
	}
}

func TestAzureDevOpsProviderAuthCodeURL(t *testing.T) {
	provider := NewAzureDevOpsProvider("client-id", "client-secret", "http://localhost/callback")
	if provider.Type() != ProviderAzure {
		t.Fatalf("expected provider type azure, got %s", provider.Type())
	}
	url := provider.AuthCodeURL("state123")
	if !strings.Contains(url, "app.vssps.visualstudio.com/oauth2/authorize") {
		t.Fatalf("unexpected auth code url: %s", url)
	}
}

func TestGitHubAppProviderInvalidPrivateKey(t *testing.T) {
	_, err := NewGitHubAppProvider("123", "not-a-key", "secret", "client-id", "client-secret", "http://localhost/callback")
	if err == nil {
		t.Fatal("expected error for invalid private key")
	}
}

func TestGitHubAppProviderAuthCodeURL(t *testing.T) {
	provider, err := NewGitHubAppProvider("123", validRSAPrivateKey(), "secret", "client-id", "client-secret", "http://localhost/callback")
	if err != nil {
		t.Fatalf("unexpected error creating GitHubAppProvider: %v", err)
	}
	url := provider.AuthCodeURL("state123")
	if !strings.Contains(url, "client_id=client-id") {
		t.Fatalf("unexpected auth code url: %s", url)
	}
}

func validRSAPrivateKey() string {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}

	pemBlock := &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(key),
	}

	return string(pem.EncodeToMemory(pemBlock))
}
