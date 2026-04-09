package account

import (
	"testing"
)

func TestOrganizationRoleValidation(t *testing.T) {
	tests := []struct {
		name      string
		role      OrganizationRole
		wantValid bool
	}{
		{"owner is valid", RoleOwner, true},
		{"admin is valid", RoleAdmin, true},
		{"operator is valid", RoleOperator, true},
		{"editor is valid", RoleEditor, true},
		{"viewer is valid", RoleViewer, true},
		{"invalid role", "invalid", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.role.IsValid()
			if got != tt.wantValid {
				t.Errorf("IsValid() = %v, want %v", got, tt.wantValid)
			}
		})
	}
}

func TestCreateRequestValidation(t *testing.T) {
	tests := []struct {
		name    string
		req     *CreateRequest
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid minimal request",
			req: &CreateRequest{
				Name: "Acme Corp",
				Slug: "acme-corp",
			},
			wantErr: false,
		},
		{
			name: "missing name",
			req: &CreateRequest{
				Slug: "acme-corp",
			},
			wantErr: true,
			errMsg:  "organization name is required",
		},
		{
			name: "missing slug",
			req: &CreateRequest{
				Name: "Acme Corp",
			},
			wantErr: true,
			errMsg:  "organization slug is required",
		},
		{
			name: "invalid slug - uppercase",
			req: &CreateRequest{
				Name: "Acme Corp",
				Slug: "Acme-Corp",
			},
			wantErr: true,
			errMsg:  "organization slug must be lowercase alphanumeric with hyphens",
		},
		{
			name: "invalid slug - spaces",
			req: &CreateRequest{
				Name: "Acme Corp",
				Slug: "acme corp",
			},
			wantErr: true,
			errMsg:  "organization slug must be lowercase alphanumeric with hyphens",
		},
		{
			name: "invalid slug - starts with hyphen",
			req: &CreateRequest{
				Name: "Acme Corp",
				Slug: "-acme-corp",
			},
			wantErr: true,
			errMsg:  "organization slug must be lowercase alphanumeric with hyphens",
		},
		{
			name: "invalid slug - ends with hyphen",
			req: &CreateRequest{
				Name: "Acme Corp",
				Slug: "acme-corp-",
			},
			wantErr: true,
			errMsg:  "organization slug must be lowercase alphanumeric with hyphens",
		},
		{
			name: "valid slug with hyphens and numbers",
			req: &CreateRequest{
				Name: "Acme Corp 2",
				Slug: "acme-corp-2",
			},
			wantErr: false,
		},
		{
			name: "full request with auth providers",
			req: &CreateRequest{
				Name:        "Acme Corp",
				Slug:        "acme-corp",
				Description: "Engineering platform",
				AuthProviders: []AuthProviderConfig{
					{Type: "github", Required: true},
					{Type: "saml", Required: false, IDPUrl: "https://idp.example.com"},
				},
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

func TestNewOrganization(t *testing.T) {
	req := &CreateRequest{
		Name:        "Acme Corp",
		Slug:        "acme-corp",
		Description: "Engineering platform",
	}

	org := NewOrganization("org_abc123", "user_xyz789", req)

	if org == nil {
		t.Fatal("NewOrganization returned nil")
	}

	if org.ID != "org_abc123" {
		t.Errorf("ID = %v, want org_abc123", org.ID)
	}

	if org.Name != "Acme Corp" {
		t.Errorf("Name = %v, want Acme Corp", org.Name)
	}

	if org.Slug != "acme-corp" {
		t.Errorf("Slug = %v, want acme-corp", org.Slug)
	}

	if org.OwnerID != "user_xyz789" {
		t.Errorf("OwnerID = %v, want user_xyz789", org.OwnerID)
	}

	if org.CreatedBy != "user_xyz789" {
		t.Errorf("CreatedBy = %v, want user_xyz789", org.CreatedBy)
	}

	if org.Status != string(StatusActive) {
		t.Errorf("Status = %v, want %v", org.Status, StatusActive)
	}

	// Check HATEOAS links
	if org.Links["self"] != "/v1/organizations/org_abc123" {
		t.Errorf("Links[self] = %v, want /v1/organizations/org_abc123", org.Links["self"])
	}

	if org.Links["members"] != "/v1/organizations/org_abc123/members" {
		t.Errorf("Links[members] = %v, want /v1/organizations/org_abc123/members", org.Links["members"])
	}
}

func TestAddMemberRequestValidation(t *testing.T) {
	tests := []struct {
		name    string
		req     *AddMemberRequest
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid request",
			req: &AddMemberRequest{
				UserID: "user_def456",
				Role:   "admin",
			},
			wantErr: false,
		},
		{
			name: "missing user_id",
			req: &AddMemberRequest{
				Role: "admin",
			},
			wantErr: true,
			errMsg:  "user_id is required for membership",
		},
		{
			name: "missing role",
			req: &AddMemberRequest{
				UserID: "user_def456",
			},
			wantErr: true,
			errMsg:  "role is required for membership",
		},
		{
			name: "invalid role",
			req: &AddMemberRequest{
				UserID: "user_def456",
				Role:   "superuser",
			},
			wantErr: true,
			errMsg:  "invalid membership role",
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

func TestCanPerformAction(t *testing.T) {
	tests := []struct {
		name    string
		role    OrganizationRole
		action  string
		wantCan bool
	}{
		// Owner can do everything
		{"owner can create org", RoleOwner, "org:create", true},
		{"owner can manage members", RoleOwner, "member:add", true},
		{"owner can attach provider", RoleOwner, "provider:attach", true},

		// Admin can't delete org but can manage members
		{"admin can't delete org", RoleAdmin, "org:delete", false},
		{"admin can add members", RoleAdmin, "member:add", true},
		{"admin can't create org", RoleAdmin, "org:create", false},

		// Operator can create/manage workspaces
		{"operator can create workspace", RoleOperator, "workspace:create", true},
		{"operator can start workspace", RoleOperator, "workspace:start", true},
		{"operator can't attach provider", RoleOperator, "provider:attach", false},

		// Editor can create/manage own workspaces
		{"editor can create workspace", RoleEditor, "workspace:create", true},
		{"editor can't add members", RoleEditor, "member:add", false},

		// Viewer can only read
		{"viewer can read workspace", RoleViewer, "workspace:read", true},
		{"viewer can't create", RoleViewer, "workspace:create", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CanPerformAction(tt.role, tt.action)
			if got != tt.wantCan {
				t.Errorf("CanPerformAction(%v, %q) = %v, want %v", tt.role, tt.action, got, tt.wantCan)
			}
		})
	}
}
