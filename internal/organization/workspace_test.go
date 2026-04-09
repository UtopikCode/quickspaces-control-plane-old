package organization

import (
	"testing"
)

func TestWorkspaceTypeValidation(t *testing.T) {
	tests := []struct {
		name      string
		wsType    WorkspaceType
		wantValid bool
	}{
		{
			name:      "production type is valid",
			wsType:    WorkspaceTypeProduction,
			wantValid: true,
		},
		{
			name:      "default type is valid",
			wsType:    WorkspaceTypeDefault,
			wantValid: true,
		},
		{
			name:      "sandbox type is valid",
			wsType:    WorkspaceTypeSandbox,
			wantValid: true,
		},
		{
			name:      "invalid type",
			wsType:    "invalid",
			wantValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.wsType.IsValid()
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
				Name:    "Platform Engineering",
				Slug:    "platform-eng",
				Type:    "production",
				OwnerID: "user_12345",
			},
			wantErr: false,
		},
		{
			name: "missing name",
			req: &CreateRequest{
				Slug:    "platform-eng",
				Type:    "production",
				OwnerID: "user_12345",
			},
			wantErr: true,
			errMsg:  "name is required",
		},
		{
			name: "missing slug",
			req: &CreateRequest{
				Name:    "Platform Engineering",
				Type:    "production",
				OwnerID: "user_12345",
			},
			wantErr: true,
			errMsg:  "slug is required",
		},
		{
			name: "missing type",
			req: &CreateRequest{
				Name:    "Platform Engineering",
				Slug:    "platform-eng",
				OwnerID: "user_12345",
			},
			wantErr: true,
			errMsg:  "type is required",
		},
		{
			name: "invalid type",
			req: &CreateRequest{
				Name:    "Platform Engineering",
				Slug:    "platform-eng",
				Type:    "invalid",
				OwnerID: "user_12345",
			},
			wantErr: true,
			errMsg:  "invalid workspace type",
		},
		{
			name: "missing owner_id",
			req: &CreateRequest{
				Name: "Platform Engineering",
				Slug: "platform-eng",
				Type: "production",
			},
			wantErr: true,
			errMsg:  "owner_id is required",
		},
		{
			name: "full request with policies and metadata",
			req: &CreateRequest{
				Name:        "Platform Engineering",
				Slug:        "platform-eng",
				Description: "Workspace for platform engineering",
				Type:        "production",
				OwnerID:     "user_12345",
				Policies: &WorkspacePolicies{
					Quotas: &Quotas{
						MaxResources: 100,
						MaxUsers:     30,
					},
					ProvidersAllowed: []string{"aws", "proxmox"},
					Security: &Security{
						EnforceMFA: true,
					},
				},
				Metadata: &WorkspaceMetadata{
					CostCenter:  "ENG-PLATFORM",
					Environment: "prod",
					OwnerTeam:   "platform",
					Compliance:  "SOC2",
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

func TestNewWorkspace(t *testing.T) {
	req := &CreateRequest{
		Name:        "Platform Engineering",
		Slug:        "platform-eng",
		Description: "Platform team workspace",
		Type:        "production",
		OwnerID:     "user_8f23a91c",
		Policies: &WorkspacePolicies{
			Quotas: &Quotas{
				MaxResources: 100,
				MaxUsers:     30,
			},
			ProvidersAllowed: []string{"aws", "proxmox"},
		},
		Metadata: &WorkspaceMetadata{
			CostCenter:  "ENG-PLATFORM",
			Environment: "prod",
		},
	}

	ws := NewWorkspace("ws_4c92e8b1", "org_12ab7f", req)

	if ws == nil {
		t.Fatal("NewWorkspace returned nil")
	}

	if ws.ID != "ws_4c92e8b1" {
		t.Errorf("ID = %v, want ws_4c92e8b1", ws.ID)
	}

	if ws.OrgID != "org_12ab7f" {
		t.Errorf("OrgID = %v, want org_12ab7f", ws.OrgID)
	}

	if ws.Name != "Platform Engineering" {
		t.Errorf("Name = %v, want Platform Engineering", ws.Name)
	}

	if ws.Slug != "platform-eng" {
		t.Errorf("Slug = %v, want platform-eng", ws.Slug)
	}

	if ws.Type != "production" {
		t.Errorf("Type = %v, want production", ws.Type)
	}

	if ws.Status != "active" {
		t.Errorf("Status = %v, want active", ws.Status)
	}

	if ws.Owner == nil || ws.Owner.ID != "user_8f23a91c" {
		t.Errorf("Owner.ID = %v, want user_8f23a91c", ws.Owner.ID)
	}

	if ws.Owner.Role != "owner" {
		t.Errorf("Owner.Role = %v, want owner", ws.Owner.Role)
	}

	// Check links
	if ws.Links["self"] != "/v1/workspaces/ws_4c92e8b1" {
		t.Errorf("Links[self] = %v, want /v1/workspaces/ws_4c92e8b1", ws.Links["self"])
	}

	if ws.Links["members"] != "/v1/workspaces/ws_4c92e8b1/members" {
		t.Errorf("Links[members] = %v, want /v1/workspaces/ws_4c92e8b1/members", ws.Links["members"])
	}

	if ws.Links["resources"] != "/v1/workspaces/ws_4c92e8b1/resources" {
		t.Errorf("Links[resources] = %v, want /v1/workspaces/ws_4c92e8b1/resources", ws.Links["resources"])
	}

	// Check policies and metadata are preserved
	if ws.Policies == nil || ws.Policies.Quotas.MaxResources != 100 {
		t.Errorf("Policies not properly set")
	}

	if ws.Metadata == nil || ws.Metadata.CostCenter != "ENG-PLATFORM" {
		t.Errorf("Metadata not properly set")
	}
}
