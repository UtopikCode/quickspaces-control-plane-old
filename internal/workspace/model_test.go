package workspace

import (
	"testing"
)

func TestNewWorkspace(t *testing.T) {
	config := map[string]interface{}{"editor": "vscode"}
	settings := map[string]interface{}{"timeout": 30}

	req := &WorkspaceCreateRequest{
		OrgID:              "org-123",
		OwnerProvider:      "github",
		OwnerProviderID:    "12345",
		RepoProvider:       "github",
		RepoOwner:          "example-org",
		RepoName:           "example-repo",
		RepoURL:            "https://github.com/example-org/example-repo",
		Ref:                "main",
		DevcontainerConfig: &config,
		WorkspaceSettings:  &settings,
	}

	ws, err := NewWorkspace("ws-123", req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if ws.WorkspaceID != "ws-123" {
		t.Fatalf("expected workspace_id ws-123, got %s", ws.WorkspaceID)
	}
	if ws.DesiredState != StateStopped {
		t.Fatalf("expected desired state stopped, got %s", ws.DesiredState)
	}
	if ws.ActualState != ActualUnknown {
		t.Fatalf("expected actual state unknown, got %s", ws.ActualState)
	}
	if err := ws.Validate(); err != nil {
		t.Fatalf("expected valid workspace, got %v", err)
	}
}

func TestWorkspaceCreateRequestValidate(t *testing.T) {
	tests := []struct {
		name string
		req  *WorkspaceCreateRequest
		want string
	}{
		{
			name: "missing org_id",
			req: &WorkspaceCreateRequest{
				OwnerProvider:   "github",
				OwnerProviderID: "123",
				RepoProvider:    "github",
				RepoOwner:       "org",
				RepoName:        "repo",
				RepoURL:         "https://github.com/org/repo",
				Ref:             "main",
			},
			want: "org_id is required",
		},
		{
			name: "missing owner provider",
			req: &WorkspaceCreateRequest{
				OrgID:           "org-123",
				OwnerProviderID: "123",
				RepoProvider:    "github",
				RepoOwner:       "org",
				RepoName:        "repo",
				RepoURL:         "https://github.com/org/repo",
				Ref:             "main",
			},
			want: "owner_provider is required",
		},
		{
			name: "missing repo name",
			req: &WorkspaceCreateRequest{
				OrgID:           "org-123",
				OwnerProvider:   "github",
				OwnerProviderID: "123",
				RepoProvider:    "github",
				RepoOwner:       "org",
				RepoURL:         "https://github.com/org/repo",
				Ref:             "main",
			},
			want: "repo_name is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.Validate()
			if err == nil || err.Error() != tt.want {
				t.Fatalf("expected error %q, got %v", tt.want, err)
			}
		})
	}
}
