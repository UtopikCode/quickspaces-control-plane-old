package auth

import (
	"testing"
	"time"
)

func TestSAMLCreateRequestValidation(t *testing.T) {
	tests := []struct {
		name    string
		req     *SAMLCreateRequest
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid request with metadata URL",
			req: &SAMLCreateRequest{
				ProviderName:   "Okta",
				IDPMetadataURL: "https://example.okta.com/app/metadata",
				Certificate:    "-----BEGIN CERTIFICATE-----\nMIIC...",
				PrivateKey:     "-----BEGIN PRIVATE KEY-----\nMIIE...",
			},
			wantErr: false,
		},
		{
			name: "valid request with metadata XML",
			req: &SAMLCreateRequest{
				ProviderName:   "AzureAD",
				IDPMetadataXML: "<EntityDescriptor>...</EntityDescriptor>",
				Certificate:    "-----BEGIN CERTIFICATE-----\nMIIC...",
				PrivateKey:     "-----BEGIN PRIVATE KEY-----\nMIIE...",
			},
			wantErr: false,
		},
		{
			name:    "missing provider_name",
			req:     &SAMLCreateRequest{IDPMetadataURL: "https://example.com"},
			wantErr: true,
			errMsg:  "provider_name is required",
		},
		{
			name: "missing both metadata URL and XML",
			req: &SAMLCreateRequest{
				ProviderName: "Test",
				Certificate:  "-----BEGIN CERTIFICATE-----\nMIIC...",
				PrivateKey:   "-----BEGIN PRIVATE KEY-----\nMIIE...",
			},
			wantErr: true,
			errMsg:  "either idp_metadata_url or idp_metadata_xml is required",
		},
		{
			name: "invalid metadata URL",
			req: &SAMLCreateRequest{
				ProviderName:   "Test",
				IDPMetadataURL: "not a valid url",
				Certificate:    "-----BEGIN CERTIFICATE-----\nMIIC...",
				PrivateKey:     "-----BEGIN PRIVATE KEY-----\nMIIE...",
			},
			wantErr: true,
		},
		{
			name: "missing certificate",
			req: &SAMLCreateRequest{
				ProviderName:   "Test",
				IDPMetadataURL: "https://example.com",
				PrivateKey:     "-----BEGIN PRIVATE KEY-----\nMIIE...",
			},
			wantErr: true,
			errMsg:  "certificate (X.509 PEM) is required",
		},
		{
			name: "missing private key",
			req: &SAMLCreateRequest{
				ProviderName:   "Test",
				IDPMetadataURL: "https://example.com",
				Certificate:    "-----BEGIN CERTIFICATE-----\nMIIC...",
			},
			wantErr: true,
			errMsg:  "private_key (PEM) is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil && tt.errMsg != "" && err.Error() != tt.errMsg {
				t.Errorf("Validate() error = %v, want %v", err.Error(), tt.errMsg)
			}
		})
	}
}

func TestOIDCCreateRequestValidation(t *testing.T) {
	tests := []struct {
		name    string
		req     *OIDCCreateRequest
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid OIDC request",
			req: &OIDCCreateRequest{
				ProviderName: "Okta",
				DiscoveryURL: "https://example.okta.com/.well-known/openid-configuration",
				ClientID:     "client_abc123",
				ClientSecret: "secret_xyz789",
				RedirectURI:  "https://app.example.com/auth/callback",
			},
			wantErr: false,
		},
		{
			name:    "missing provider_name",
			req:     &OIDCCreateRequest{DiscoveryURL: "https://example.com"},
			wantErr: true,
			errMsg:  "provider_name is required",
		},
		{
			name: "missing discovery_url",
			req: &OIDCCreateRequest{
				ProviderName: "Test",
				ClientID:     "abc",
				ClientSecret: "xyz",
				RedirectURI:  "https://app.example.com",
			},
			wantErr: true,
			errMsg:  "discovery_url is required",
		},
		{
			name: "invalid discovery URL",
			req: &OIDCCreateRequest{
				ProviderName: "Test",
				DiscoveryURL: "not a url",
			},
			wantErr: true,
		},
		{
			name: "missing client_id",
			req: &OIDCCreateRequest{
				ProviderName: "Test",
				DiscoveryURL: "https://example.com/.well-known/openid-configuration",
				ClientSecret: "secret",
				RedirectURI:  "https://app.example.com",
			},
			wantErr: true,
			errMsg:  "client_id is required",
		},
		{
			name: "missing client_secret",
			req: &OIDCCreateRequest{
				ProviderName: "Test",
				DiscoveryURL: "https://example.com/.well-known/openid-configuration",
				ClientID:     "abc",
				RedirectURI:  "https://app.example.com",
			},
			wantErr: true,
			errMsg:  "client_secret is required",
		},
		{
			name: "missing redirect_uri",
			req: &OIDCCreateRequest{
				ProviderName: "Test",
				DiscoveryURL: "https://example.com/.well-known/openid-configuration",
				ClientID:     "abc",
				ClientSecret: "xyz",
			},
			wantErr: true,
			errMsg:  "redirect_uri is required",
		},
		{
			name: "invalid redirect URI",
			req: &OIDCCreateRequest{
				ProviderName: "Test",
				DiscoveryURL: "https://example.com/.well-known/openid-configuration",
				ClientID:     "abc",
				ClientSecret: "xyz",
				RedirectURI:  "not a url",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil && tt.errMsg != "" && err.Error() != tt.errMsg {
				t.Errorf("Validate() error = %v, want %v", err.Error(), tt.errMsg)
			}
		})
	}
}

func TestNewSAMLConfig(t *testing.T) {
	req := &SAMLCreateRequest{
		ProviderName:   "Okta",
		IDPMetadataURL: "https://example.okta.com/app/metadata",
		Certificate:    "CERT_DATA",
		PrivateKey:     "KEY_DATA",
	}

	config := NewSAMLConfig("saml_abc123", "org_xyz789", req)

	if config == nil {
		t.Fatal("NewSAMLConfig returned nil")
	}

	if config.ID != "saml_abc123" {
		t.Errorf("ID = %v, want saml_abc123", config.ID)
	}

	if config.OrgID != "org_xyz789" {
		t.Errorf("OrgID = %v, want org_xyz789", config.OrgID)
	}

	if config.ProviderName != "Okta" {
		t.Errorf("ProviderName = %v, want Okta", config.ProviderName)
	}

	if config.Status != "active" {
		t.Errorf("Status = %v, want active", config.Status)
	}

	if config.NameIDFormat != "urn:oasis:names:tc:SAML:1.1:nameid-format:emailAddress" {
		t.Errorf("NameIDFormat = %v", config.NameIDFormat)
	}

	if len(config.AttributeMappings) == 0 {
		t.Fatal("AttributeMappings should not be empty")
	}
}

func TestNewOIDCConfig(t *testing.T) {
	req := &OIDCCreateRequest{
		ProviderName: "Okta",
		DiscoveryURL: "https://example.okta.com/.well-known/openid-configuration",
		ClientID:     "client_abc",
		ClientSecret: "secret_xyz",
		RedirectURI:  "https://app.example.com/callback",
	}

	config := NewOIDCConfig("oidc_abc123", "org_xyz789", req)

	if config == nil {
		t.Fatal("NewOIDCConfig returned nil")
	}

	if config.ID != "oidc_abc123" {
		t.Errorf("ID = %v, want oidc_abc123", config.ID)
	}

	if config.OrgID != "org_xyz789" {
		t.Errorf("OrgID = %v, want org_xyz789", config.OrgID)
	}

	if config.Status != "active" {
		t.Errorf("Status = %v, want active", config.Status)
	}

	if config.AuthenticationTimeout != 300 {
		t.Errorf("AuthenticationTimeout = %v, want 300", config.AuthenticationTimeout)
	}

	if len(config.Scopes) != 3 || config.Scopes[0] != "openid" {
		t.Errorf("Scopes = %v, want [openid profile email]", config.Scopes)
	}

	if config.TokenEndpointAuth != "client_secret_basic" {
		t.Errorf("TokenEndpointAuth = %v, want client_secret_basic", config.TokenEndpointAuth)
	}
}

func TestOIDCConfigCustomSettings(t *testing.T) {
	timeout := 600
	tokenAuth := "client_secret_post"
	req := &OIDCCreateRequest{
		ProviderName:          "Auth0",
		DiscoveryURL:          "https://example.auth0.com/.well-known/openid-configuration",
		ClientID:              "client_abc",
		ClientSecret:          "secret_xyz",
		RedirectURI:           "https://app.example.com/callback",
		AuthenticationTimeout: &timeout,
		TokenEndpointAuth:     &tokenAuth,
		Scopes:                []string{"openid", "profile", "email", "offline_access"},
	}

	config := NewOIDCConfig("oidc_abc", "org_xyz", req)

	if config.AuthenticationTimeout != 600 {
		t.Errorf("AuthenticationTimeout = %v, want 600", config.AuthenticationTimeout)
	}

	if config.TokenEndpointAuth != "client_secret_post" {
		t.Errorf("TokenEndpointAuth = %v, want client_secret_post", config.TokenEndpointAuth)
	}

	if len(config.Scopes) != 4 {
		t.Errorf("Scopes count = %v, want 4", len(config.Scopes))
	}
}

func TestValidateSAMLResponse(t *testing.T) {
	tests := []struct {
		name    string
		resp    *SAMLResponse
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid SAML response",
			resp: &SAMLResponse{
				SubjectNameID:       "user@example.com",
				Attributes:          map[string]string{"email": "user@example.com"},
				SessionNotOnOrAfter: time.Now().Add(1 * time.Hour),
			},
			wantErr: false,
		},
		{
			name: "missing subject name id",
			resp: &SAMLResponse{
				Attributes:          map[string]string{"email": "user@example.com"},
				SessionNotOnOrAfter: time.Now().Add(1 * time.Hour),
			},
			wantErr: true,
			errMsg:  "saml response missing subject name id",
		},
		{
			name: "missing attributes",
			resp: &SAMLResponse{
				SubjectNameID:       "user@example.com",
				Attributes:          map[string]string{},
				SessionNotOnOrAfter: time.Now().Add(1 * time.Hour),
			},
			wantErr: true,
			errMsg:  "saml response missing attributes",
		},
		{
			name: "expired session",
			resp: &SAMLResponse{
				SubjectNameID:       "user@example.com",
				Attributes:          map[string]string{"email": "user@example.com"},
				SessionNotOnOrAfter: time.Now().Add(-1 * time.Hour),
			},
			wantErr: true,
			errMsg:  "saml response expired",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateSAMLResponse(tt.resp)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateSAMLResponse() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil && tt.errMsg != "" && err.Error() != tt.errMsg {
				t.Errorf("ValidateSAMLResponse() error = %v, want %v", err.Error(), tt.errMsg)
			}
		})
	}
}

func TestIsValidEmailFormat(t *testing.T) {
	tests := []struct {
		email string
		valid bool
	}{
		{"user@example.com", true},
		{"john.doe+tag@example.co.uk", true},
		{"test_email@subdomain.example.org", true},
		{"invalid@", false},
		{"@example.com", false},
		{"user@.com", false},
		{"user", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(tt.email, func(t *testing.T) {
			got := IsValidEmailFormat(tt.email)
			if got != tt.valid {
				t.Errorf("IsValidEmailFormat(%q) = %v, want %v", tt.email, got, tt.valid)
			}
		})
	}
}
