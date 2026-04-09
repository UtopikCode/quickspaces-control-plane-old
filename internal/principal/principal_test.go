package principal

import (
	"testing"
	"time"
)

func TestCreateRequestValidation(t *testing.T) {
	tests := []struct {
		name    string
		req     *CreateRequest
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid request",
			req: &CreateRequest{
				Name:   "CI/CD Bot",
				Scopes: []string{"workspace:read", "workspace:create"},
			},
			wantErr: false,
		},
		{
			name:    "missing name",
			req:     &CreateRequest{Scopes: []string{"workspace:read"}},
			wantErr: true,
			errMsg:  "principal name is required",
		},
		{
			name:    "missing scopes",
			req:     &CreateRequest{Name: "Test"},
			wantErr: true,
			errMsg:  "at least one scope is required",
		},
		{
			name: "invalid scope",
			req: &CreateRequest{
				Name:   "Test",
				Scopes: []string{"workspace:read", "admin:all"},
			},
			wantErr: true,
			errMsg:  "invalid scopes provided",
		},
		{
			name: "multiple valid scopes",
			req: &CreateRequest{
				Name:   "Deploy Bot",
				Scopes: []string{"workspace:create", "workspace:start", "workspace:stop"},
			},
			wantErr: false,
		},
		{
			name: "with expiry",
			req: &CreateRequest{
				Name:      "Temp Bot",
				Scopes:    []string{"workspace:read"},
				ExpiresIn: intPtr(30),
			},
			wantErr: false,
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

func TestNewServicePrincipal(t *testing.T) {
	req := &CreateRequest{
		Name:        "Deploy Bot",
		Description: "Automated deployment",
		Scopes:      []string{"workspace:create", "workspace:start"},
		ExpiresIn:   intPtr(90),
	}

	principal := NewServicePrincipal("prin_abc123", "org_xyz789", req)

	if principal == nil {
		t.Fatal("NewServicePrincipal returned nil")
	}

	if principal.PrincipalID != "prin_abc123" {
		t.Errorf("PrincipalID = %v, want prin_abc123", principal.PrincipalID)
	}

	if principal.OrgID != "org_xyz789" {
		t.Errorf("OrgID = %v, want org_xyz789", principal.OrgID)
	}

	if principal.Name != "Deploy Bot" {
		t.Errorf("Name = %v, want Deploy Bot", principal.Name)
	}

	if principal.Status != "active" {
		t.Errorf("Status = %v, want active", principal.Status)
	}

	if len(principal.Scopes) != 2 {
		t.Errorf("Scopes length = %v, want 2", len(principal.Scopes))
	}

	if principal.ExpiresAt == nil {
		t.Fatal("ExpiresAt should not be nil")
	}

	if principal.ExpiresAt.Before(time.Now().UTC().AddDate(0, 0, 80)) {
		t.Errorf("ExpiresAt seems too soon: %v", principal.ExpiresAt)
	}

	// Check HATEOAS link
	if principal.Links["self"] != "/v1/organizations/org_xyz789/principals/prin_abc123" {
		t.Errorf("Links[self] = %v", principal.Links["self"])
	}
}

func TestNewServicePrincipalNoExpiry(t *testing.T) {
	req := &CreateRequest{
		Name:   "Permanent Bot",
		Scopes: []string{"workspace:read"},
	}

	principal := NewServicePrincipal("prin_def456", "org_abc123", req)

	if principal.ExpiresAt != nil {
		t.Errorf("ExpiresAt should be nil for no expiry, got %v", principal.ExpiresAt)
	}
}

func TestGenerateToken(t *testing.T) {
	plain, hash, err := GenerateToken("prin_xyz789")

	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	if plain == "" {
		t.Fatal("plain token is empty")
	}

	if hash == "" {
		t.Fatal("hash is empty")
	}

	if plain == hash {
		t.Fatal("plain token should not equal hash")
	}

	// Token should be base64 encoded (~44 chars for 32 bytes)
	if len(plain) < 40 {
		t.Errorf("token too short: %v", len(plain))
	}

	// Generate two tokens - they should be different
	plain2, _, _ := GenerateToken("prin_xyz789")
	if plain == plain2 {
		t.Fatal("two generated tokens should be different")
	}
}

func TestVerifyToken(t *testing.T) {
	principalID := "prin_test123"
	plain, hash, _ := GenerateToken(principalID)

	// Verify correct token
	if !VerifyToken(plain, hash, principalID) {
		t.Fatal("VerifyToken failed for correct token")
	}

	// Verify with wrong token
	wrongPlain, _, _ := GenerateToken("other_principal")
	if VerifyToken(wrongPlain, hash, principalID) {
		t.Fatal("VerifyToken should fail for wrong token")
	}

	// Verify with wrong principal ID
	if VerifyToken(plain, hash, "wrong_principal") {
		t.Fatal("VerifyToken should fail with wrong principal ID")
	}

	// Verify with corrupted hash
	if VerifyToken(plain, "invalid_hash", principalID) {
		t.Fatal("VerifyToken should fail with invalid hash")
	}
}

func TestCanPerformAction(t *testing.T) {
	scopes := []string{"workspace:read", "workspace:create", "provider:read"}

	tests := []struct {
		name    string
		action  string
		wantCan bool
	}{
		{"can read workspace", "workspace:read", true},
		{"can create workspace", "workspace:create", true},
		{"can read provider", "provider:read", true},
		{"cannot delete workspace", "workspace:delete", false},
		{"cannot update workspace", "workspace:update", false},
		{"cannot start workspace", "workspace:start", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CanPerformAction(scopes, tt.action)
			if got != tt.wantCan {
				t.Errorf("CanPerformAction(%v, %q) = %v, want %v", scopes, tt.action, got, tt.wantCan)
			}
		})
	}
}

func TestIsValidScope(t *testing.T) {
	tests := []struct {
		name   string
		scope  string
		wantOk bool
	}{
		{"workspace:read", "workspace:read", true},
		{"workspace:create", "workspace:create", true},
		{"workspace:delete", "workspace:delete", true},
		{"provider:read", "provider:read", true},
		{"organization:read", "organization:read", true},
		{"audit:read", "audit:read", true},
		{"invalid:scope", "invalid:scope", false},
		{"admin:all", "admin:all", false},
		{"", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isValidScope(tt.scope)
			if got != tt.wantOk {
				t.Errorf("isValidScope(%q) = %v, want %v", tt.scope, got, tt.wantOk)
			}
		})
	}
}

func TestUpdateRequestValidation(t *testing.T) {
	tests := []struct {
		name    string
		req     *UpdateRequest
		wantErr bool
	}{
		{
			name:    "valid name update",
			req:     &UpdateRequest{Name: "New Name"},
			wantErr: false,
		},
		{
			name: "valid scopes update",
			req: &UpdateRequest{
				Scopes: []string{"workspace:read", "workspace:create"},
			},
			wantErr: false,
		},
		{
			name: "invalid scope",
			req: &UpdateRequest{
				Scopes: []string{"invalid:scope"},
			},
			wantErr: true,
		},
		{
			name:    "no fields",
			req:     &UpdateRequest{},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestCreateTokenResponse(t *testing.T) {
	plain := "aGVsbG8gd29ybGQgdGhpcyBpcyBhIHRvdGFsbHkgcmFuZG9tIHRva2VuIQ=="
	expiresAt := time.Now().UTC().AddDate(0, 0, 30)

	resp := CreateTokenResponse("prin_123", "org_456", plain, expiresAt)

	if resp.Token != plain {
		t.Errorf("Token = %v, want %v", resp.Token, plain)
	}

	if resp.Prefix != "aGVsbG8g" {
		t.Errorf("Prefix = %v, want aGVsbG8g", resp.Prefix)
	}

	if resp.ExpiresAt != expiresAt {
		t.Errorf("ExpiresAt = %v, want %v", resp.ExpiresAt, expiresAt)
	}

	if resp.Links["principal"] != "/v1/organizations/org_456/principals/prin_123" {
		t.Errorf("Links[principal] = %v", resp.Links["principal"])
	}
}

// Helper function
func intPtr(i int) *int {
	return &i
}
