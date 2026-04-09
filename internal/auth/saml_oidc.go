package auth

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"time"
)

// EnterpriseAuthType represents enterprise authentication protocols
type EnterpriseAuthType string

const (
	// ProviderSAML is SAML 2.0 authentication
	ProviderSAML EnterpriseAuthType = "saml"
	// ProviderOIDC is OpenID Connect authentication
	ProviderOIDC EnterpriseAuthType = "oidc"
)

// SAMLConfig represents SAML 2.0 configuration
type SAMLConfig struct {
	ID                string            `json:"id"`
	OrgID             string            `json:"org_id"`
	ProviderName      string            `json:"provider_name"` // e.g., "Okta", "AzureAD", "Google"
	IDPMetadataURL    string            `json:"idp_metadata_url"`
	IDPMetadataXML    string            `json:"idp_metadata_xml,omitempty"` // Cached XML after validation
	EntityID          string            `json:"entity_id"`                  // Service provider entity ID
	ACS               string            `json:"acs"`                        // Assertion Consumer Service URL
	Certificate       string            `json:"certificate"`                // X.509 certificate (PEM)
	PrivateKey        string            `json:"private_key"`                // Private key (PEM)
	Status            string            `json:"status"`                     // "active", "inactive"
	NameIDFormat      string            `json:"name_id_format"`             // Defaults to "urn:oasis:names:tc:SAML:1.1:nameid-format:emailAddress"
	AttributeMappings map[string]string `json:"attribute_mappings"`         // SAML attr -> User field mappings
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`
	LastMetadataSync  *time.Time        `json:"last_metadata_sync,omitempty"`
}

// OIDCConfig represents OpenID Connect configuration
type OIDCConfig struct {
	ID                    string            `json:"id"`
	OrgID                 string            `json:"org_id"`
	ProviderName          string            `json:"provider_name"` // e.g., "Okta", "Auth0", "Google"
	DiscoveryURL          string            `json:"discovery_url"` // .well-known/openid-configuration
	ClientID              string            `json:"client_id"`
	ClientSecret          string            `json:"client_secret"`          // Encrypted in DB
	Scopes                []string          `json:"scopes"`                 // Defaults to ["openid", "profile", "email"]
	RedirectURI           string            `json:"redirect_uri"`           // Callback URL
	Status                string            `json:"status"`                 // "active", "inactive"
	AuthenticationTimeout int               `json:"authentication_timeout"` // Seconds (default: 300)
	TokenEndpointAuth     string            `json:"token_endpoint_auth"`    // "client_secret_basic", "client_secret_post" (default: "client_secret_basic")
	UserinfoEndpointAuth  string            `json:"userinfo_endpoint_auth"` // Usually "Bearer token"
	ClaimMappings         map[string]string `json:"claim_mappings"`         // JWT claim -> User field mappings
	CreatedAt             time.Time         `json:"created_at"`
	UpdatedAt             time.Time         `json:"updated_at"`
	LastDiscoverySynctime *time.Time        `json:"last_discovery_sync,omitempty"`
}

// SAMLCreateRequest is used to configure SAML for an organization
type SAMLCreateRequest struct {
	ProviderName   string  `json:"provider_name"`
	IDPMetadataURL string  `json:"idp_metadata_url"` // URL to fetch metadata (optional if XML provided)
	IDPMetadataXML string  `json:"idp_metadata_xml"` // Or provide XML directly
	Certificate    string  `json:"certificate"`
	PrivateKey     string  `json:"private_key"`
	NameIDFormat   *string `json:"name_id_format,omitempty"` // Optional override
}

// Validate validates SAML configuration request
func (r *SAMLCreateRequest) Validate() error {
	if r.ProviderName == "" {
		return errors.New("provider_name is required")
	}
	if r.IDPMetadataURL == "" && r.IDPMetadataXML == "" {
		return errors.New("either idp_metadata_url or idp_metadata_xml is required")
	}
	if r.IDPMetadataURL != "" {
		metadataURL, err := url.Parse(r.IDPMetadataURL)
		if err != nil {
			return fmt.Errorf("invalid idp_metadata_url: %w", err)
		}
		if metadataURL.Scheme == "" {
			return errors.New("invalid idp_metadata_url: must have a scheme (http or https)")
		}
	}
	if r.Certificate == "" {
		return errors.New("certificate (X.509 PEM) is required")
	}
	if r.PrivateKey == "" {
		return errors.New("private_key (PEM) is required")
	}
	return nil
}

// OIDCCreateRequest is used to configure OIDC for an organization
type OIDCCreateRequest struct {
	ProviderName          string   `json:"provider_name"`
	DiscoveryURL          string   `json:"discovery_url"` // .well-known/openid-configuration
	ClientID              string   `json:"client_id"`
	ClientSecret          string   `json:"client_secret"`
	Scopes                []string `json:"scopes,omitempty"` // Defaults to ["openid", "profile", "email"]
	RedirectURI           string   `json:"redirect_uri"`
	AuthenticationTimeout *int     `json:"authentication_timeout,omitempty"` // Defaults to 300 seconds
	TokenEndpointAuth     *string  `json:"token_endpoint_auth,omitempty"`    // Defaults to "client_secret_basic"
	UserinfoEndpointAuth  *string  `json:"userinfo_endpoint_auth,omitempty"` // Defaults to "Bearer"
}

// Validate validates OIDC configuration request
func (r *OIDCCreateRequest) Validate() error {
	if r.ProviderName == "" {
		return errors.New("provider_name is required")
	}
	if r.DiscoveryURL == "" {
		return errors.New("discovery_url is required")
	}
	discoveryURL, err := url.Parse(r.DiscoveryURL)
	if err != nil {
		return fmt.Errorf("invalid discovery_url: %w", err)
	}
	if discoveryURL.Scheme == "" {
		return errors.New("invalid discovery_url: must have a scheme (http or https)")
	}
	if r.ClientID == "" {
		return errors.New("client_id is required")
	}
	if r.ClientSecret == "" {
		return errors.New("client_secret is required")
	}
	if r.RedirectURI == "" {
		return errors.New("redirect_uri is required")
	}
	redirectURL, err := url.Parse(r.RedirectURI)
	if err != nil {
		return fmt.Errorf("invalid redirect_uri: %w", err)
	}
	if redirectURL.Scheme == "" {
		return errors.New("invalid redirect_uri: must be an absolute URL with http or https scheme")
	}
	return nil
}

// NewSAMLConfig creates a new SAML configuration
func NewSAMLConfig(id, orgID string, req *SAMLCreateRequest) *SAMLConfig {
	now := time.Now().UTC()
	nameIDFormat := "urn:oasis:names:tc:SAML:1.1:nameid-format:emailAddress"
	if req.NameIDFormat != nil && *req.NameIDFormat != "" {
		nameIDFormat = *req.NameIDFormat
	}

	return &SAMLConfig{
		ID:             id,
		OrgID:          orgID,
		ProviderName:   req.ProviderName,
		IDPMetadataURL: req.IDPMetadataURL,
		IDPMetadataXML: req.IDPMetadataXML,
		Certificate:    req.Certificate,
		PrivateKey:     req.PrivateKey,
		Status:         "active",
		NameIDFormat:   nameIDFormat,
		AttributeMappings: map[string]string{
			"http://schemas.xmlsoap.org/ws/2005/05/identity/claims/emailaddress": "email",
			"http://schemas.xmlsoap.org/ws/2005/05/identity/claims/givenname":    "name",
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// NewOIDCConfig creates a new OIDC configuration
func NewOIDCConfig(id, orgID string, req *OIDCCreateRequest) *OIDCConfig {
	now := time.Now().UTC()

	scopes := req.Scopes
	if len(scopes) == 0 {
		scopes = []string{"openid", "profile", "email"}
	}

	timeout := 300
	if req.AuthenticationTimeout != nil && *req.AuthenticationTimeout > 0 {
		timeout = *req.AuthenticationTimeout
	}

	tokenAuth := "client_secret_basic"
	if req.TokenEndpointAuth != nil && *req.TokenEndpointAuth != "" {
		tokenAuth = *req.TokenEndpointAuth
	}

	userinfoAuth := "Bearer"
	if req.UserinfoEndpointAuth != nil && *req.UserinfoEndpointAuth != "" {
		userinfoAuth = *req.UserinfoEndpointAuth
	}

	return &OIDCConfig{
		ID:                    id,
		OrgID:                 orgID,
		ProviderName:          req.ProviderName,
		DiscoveryURL:          req.DiscoveryURL,
		ClientID:              req.ClientID,
		ClientSecret:          req.ClientSecret,
		Scopes:                scopes,
		RedirectURI:           req.RedirectURI,
		Status:                "active",
		AuthenticationTimeout: timeout,
		TokenEndpointAuth:     tokenAuth,
		UserinfoEndpointAuth:  userinfoAuth,
		ClaimMappings: map[string]string{
			"email": "email",
			"name":  "name",
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// SAMLAuthenticationRequest represents a SAML AuthnRequest
type SAMLAuthenticationRequest struct {
	ID                          string
	IssueInstant                time.Time
	Destination                 string
	AssertionConsumerServiceURL string
	NameIDPolicy                string
	RequestedAuthnContext       string
}

// OIDCAuthorizationRequest represents an OIDC authorization request
type OIDCAuthorizationRequest struct {
	ClientID            string
	RedirectURI         string
	ResponseType        string // "code" for authorization code flow
	Scope               string
	State               string // CSRF protection
	Nonce               string // Replay attack prevention
	CodeChallenge       string // PKCE (optional)
	CodeChallengeMethod string // "S256" or "plain"
}

// OIDCTokenRequest represents an OIDC token exchange request
type OIDCTokenRequest struct {
	Code         string
	ClientID     string
	ClientSecret string
	RedirectURI  string
	GrantType    string // "authorization_code"
	CodeVerifier string // PKCE
}

// OIDCUserInfo represents user information from OIDC userinfo endpoint
type OIDCUserInfo struct {
	Subject   string `json:"sub"` // Unique identifier
	Email     string `json:"email"`
	Name      string `json:"name"`
	Picture   string `json:"picture,omitempty"`
	Locale    string `json:"locale,omitempty"`
	UpdatedAt int64  `json:"updated_at,omitempty"` // Unix timestamp
}

// SAMLResponse represents a parsed SAML assertion
type SAMLResponse struct {
	SessionIndex        string
	SubjectNameID       string
	Attributes          map[string]string // SAML attributes
	SessionNotOnOrAfter time.Time
}

// ValidateSAMLResponse validates a SAML response structure
func ValidateSAMLResponse(resp *SAMLResponse) error {
	if resp.SubjectNameID == "" {
		return errors.New("saml response missing subject name id")
	}
	if len(resp.Attributes) == 0 {
		return errors.New("saml response missing attributes")
	}
	if time.Now().UTC().After(resp.SessionNotOnOrAfter) {
		return errors.New("saml response expired")
	}
	return nil
}

// IsValidEmailFormat checks if an email address is valid
func IsValidEmailFormat(email string) bool {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}
