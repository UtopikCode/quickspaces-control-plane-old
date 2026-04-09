package auth

import (
	"encoding/json"
	"testing"
	"time"
)

// TestSAMLConfigEndToEnd tests the complete SAML configuration flow
func TestSAMLConfigEndToEnd(t *testing.T) {
	// Create a valid SAML request
	req := &SAMLCreateRequest{
		ProviderName:   "Okta",
		IDPMetadataURL: "https://okta.example.com/app/metadata",
		Certificate:    "-----BEGIN CERTIFICATE-----\nMIIDXTCCAkWgAwIBAgIJAKF...\n-----END CERTIFICATE-----",
		PrivateKey:     "-----BEGIN PRIVATE KEY-----\nMIIEvQIBADANBgkqhkiG9w0...\n-----END PRIVATE KEY-----",
	}

	// Validate request
	if err := req.Validate(); err != nil {
		t.Fatalf("expected valid request, got error: %v", err)
	}

	// Create SAML config
	config := NewSAMLConfig("saml_xyz123", "org_abc", req)

	// Verify config properties
	if config.ID != "saml_xyz123" {
		t.Errorf("expected ID saml_xyz123, got %s", config.ID)
	}
	if config.OrgID != "org_abc" {
		t.Errorf("expected OrgID org_abc, got %s", config.OrgID)
	}
	if config.Status != "active" {
		t.Errorf("expected status active, got %s", config.Status)
	}
	if config.ProviderName != "Okta" {
		t.Errorf("expected provider Okta, got %s", config.ProviderName)
	}

	// Verify attribute mappings are initialized
	if len(config.AttributeMappings) == 0 {
		t.Error("expected attribute mappings to be initialized")
	}

	// Verify timestamps are set
	if config.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set")
	}
	if config.UpdatedAt.IsZero() {
		t.Error("expected UpdatedAt to be set")
	}

	// Test SAML response validation
	samlResponse := &SAMLResponse{
		SubjectNameID: "user@example.com",
		Attributes: map[string]string{
			"email": "user@example.com",
			"name":  "John Doe",
		},
		SessionNotOnOrAfter: time.Now().Add(1 * time.Hour),
	}

	// Validate SAML response
	if err := ValidateSAMLResponse(samlResponse); err != nil {
		t.Errorf("expected valid SAML response, got error: %v", err)
	}

	// Test with expired session
	expiredResponse := &SAMLResponse{
		SubjectNameID: "user@example.com",
		Attributes: map[string]string{
			"email": "user@example.com",
		},
		SessionNotOnOrAfter: time.Now().Add(-1 * time.Hour),
	}

	// Should reject expired response
	if err := ValidateSAMLResponse(expiredResponse); err == nil {
		t.Error("expected expired SAML response to be invalid")
	}
}

// TestOIDCConfigEndToEnd tests the complete OIDC configuration flow
func TestOIDCConfigEndToEnd(t *testing.T) {
	// Create a valid OIDC request
	req := &OIDCCreateRequest{
		ProviderName: "Auth0",
		DiscoveryURL: "https://auth0.example.com/.well-known/openid-configuration",
		ClientID:     "client_abc123",
		ClientSecret: "secret_xyz789",
		RedirectURI:  "https://app.example.com/callback",
		Scopes:       []string{"openid", "profile", "email"},
	}

	// Validate request
	if err := req.Validate(); err != nil {
		t.Fatalf("expected valid request, got error: %v", err)
	}

	// Create OIDC config
	config := NewOIDCConfig("oidc_def456", "org_abc", req)

	// Verify config properties
	if config.ID != "oidc_def456" {
		t.Errorf("expected ID oidc_def456, got %s", config.ID)
	}
	if config.OrgID != "org_abc" {
		t.Errorf("expected OrgID org_abc, got %s", config.OrgID)
	}
	if config.Status != "active" {
		t.Errorf("expected status active, got %s", config.Status)
	}
	if config.ProviderName != "Auth0" {
		t.Errorf("expected provider Auth0, got %s", config.ProviderName)
	}

	// Verify scopes
	if len(config.Scopes) != 3 {
		t.Errorf("expected 3 scopes, got %d", len(config.Scopes))
	}

	// Verify claim mappings are initialized
	if len(config.ClaimMappings) == 0 {
		t.Error("expected claim mappings to be initialized")
	}

	// Verify timestamps
	if config.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set")
	}
	if config.UpdatedAt.IsZero() {
		t.Error("expected UpdatedAt to be set")
	}

	// Test OIDC token request
	tokenReq := &OIDCTokenRequest{
		Code:         "auth_code_12345",
		RedirectURI:  "https://app.example.com/callback",
		ClientID:     "client_abc123",
		ClientSecret: "secret_xyz789",
	}

	// Verify token request properties
	if tokenReq.Code != "auth_code_12345" {
		t.Errorf("expected code auth_code_12345, got %s", tokenReq.Code)
	}
}

// TestMultipleConfigsPerOrg tests that multiple auth configs can exist per org
func TestMultipleConfigsPerOrg(t *testing.T) {
	orgID := "org_multi"

	// Create SAML config
	samlReq := &SAMLCreateRequest{
		ProviderName:   "Okta",
		IDPMetadataURL: "https://okta.example.com/metadata",
		Certificate:    "-----BEGIN CERTIFICATE-----\ntest\n-----END CERTIFICATE-----",
		PrivateKey:     "-----BEGIN PRIVATE KEY-----\ntest\n-----END PRIVATE KEY-----",
	}
	samlConfig := NewSAMLConfig("saml_1", orgID, samlReq)

	// Create OIDC config
	oidcReq := &OIDCCreateRequest{
		ProviderName: "Google",
		DiscoveryURL: "https://accounts.google.com/.well-known/openid-configuration",
		ClientID:     "client_google",
		ClientSecret: "secret_google",
		RedirectURI:  "https://app.example.com/google",
	}
	oidcConfig := NewOIDCConfig("oidc_1", orgID, oidcReq)

	// Verify both configs belong to the same org
	if samlConfig.OrgID != orgID {
		t.Errorf("SAML config: expected org %s, got %s", orgID, samlConfig.OrgID)
	}
	if oidcConfig.OrgID != orgID {
		t.Errorf("OIDC config: expected org %s, got %s", orgID, oidcConfig.OrgID)
	}

	// Verify they are different types
	if samlConfig.ID == oidcConfig.ID {
		t.Error("expected different config IDs")
	}
}

// TestAttributeAndClaimMappings tests custom attribute/claim mappings
func TestAttributeAndClaimMappings(t *testing.T) {
	orgID := "org_mapping"

	// Create SAML config with custom mapping
	samlReq := &SAMLCreateRequest{
		ProviderName:   "AzureAD",
		IDPMetadataURL: "https://azuread.example.com/metadata",
		Certificate:    "-----BEGIN CERTIFICATE-----\ntest\n-----END CERTIFICATE-----",
		PrivateKey:     "-----BEGIN PRIVATE KEY-----\ntest\n-----END PRIVATE KEY-----",
	}
	samlConfig := NewSAMLConfig("saml_map", orgID, samlReq)

	// Verify default mappings are present
	if _, exists := samlConfig.AttributeMappings["http://schemas.xmlsoap.org/ws/2005/05/identity/claims/emailaddress"]; !exists {
		t.Error("expected default email mapping")
	}

	// Create OIDC config
	oidcReq := &OIDCCreateRequest{
		ProviderName: "CustomOIDC",
		DiscoveryURL: "https://custom.example.com/.well-known/openid-configuration",
		ClientID:     "custom_client",
		ClientSecret: "custom_secret",
		RedirectURI:  "https://app.example.com/custom",
	}
	oidcConfig := NewOIDCConfig("oidc_map", orgID, oidcReq)

	// Verify default claim mappings
	if _, exists := oidcConfig.ClaimMappings["email"]; !exists {
		t.Error("expected default email claim mapping")
	}
}

// TestConfigJSONSerialization tests that configs can be serialized to JSON
func TestConfigJSONSerialization(t *testing.T) {
	req := &OIDCCreateRequest{
		ProviderName: "Okta",
		DiscoveryURL: "https://okta.example.com/.well-known/openid-configuration",
		ClientID:     "okta_client",
		ClientSecret: "okta_secret",
		RedirectURI:  "https://app.example.com/okta",
		Scopes:       []string{"openid", "profile"},
	}
	config := NewOIDCConfig("oidc_serial", "org_123", req)

	// Serialize to JSON
	jsonData, err := json.Marshal(config)
	if err != nil {
		t.Fatalf("failed to marshal config to JSON: %v", err)
	}

	// Deserialize back
	var deserializedConfig OIDCConfig
	if err := json.Unmarshal(jsonData, &deserializedConfig); err != nil {
		t.Fatalf("failed to unmarshal config from JSON: %v", err)
	}

	// Verify key fields match
	if deserializedConfig.ID != config.ID {
		t.Errorf("ID mismatch after serialization")
	}
	if deserializedConfig.OrgID != config.OrgID {
		t.Errorf("OrgID mismatch after serialization")
	}
	if deserializedConfig.ProviderName != config.ProviderName {
		t.Errorf("ProviderName mismatch after serialization")
	}
}
