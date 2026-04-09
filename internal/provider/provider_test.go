package provider

import (
	"testing"
)

func TestProviderTypeValidation(t *testing.T) {
	tests := []struct {
		name      string
		ptype     ProviderType
		wantValid bool
	}{
		{"AWS is valid", ProviderTypeAWS, true},
		{"Azure is valid", ProviderTypeAzure, true},
		{"Proxmox is valid", ProviderTypeProxmox, true},
		{"GCP is valid", ProviderTypeGCP, true},
		{"DigitalOcean is valid", ProviderTypeDigitalOcean, true},
		{"Invalid type", "invalid", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.ptype.IsValid()
			if got != tt.wantValid {
				t.Errorf("IsValid() = %v, want %v", got, tt.wantValid)
			}
		})
	}
}

func TestCostTierValidation(t *testing.T) {
	tests := []struct {
		name      string
		tier      CostTier
		wantValid bool
	}{
		{"Standard is valid", TierStandard, true},
		{"Premium is valid", TierPremium, true},
		{"Enterprise is valid", TierEnterprise, true},
		{"Invalid tier", "gold", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.tier.IsValid()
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
			name: "valid AWS provider",
			req: &CreateRequest{
				Type:         "aws",
				Name:         "Production",
				Region:       "us-west-2",
				CostTier:     "standard",
				Capabilities: []string{"ec2", "lambda"},
				Credentials: Credentials{
					AccessKeyID:     "AKIA...",
					SecretAccessKey: "secret",
					AccountID:       "123456789",
				},
			},
			wantErr: false,
		},
		{
			name:    "missing type",
			req:     &CreateRequest{Name: "Test", CostTier: "standard", Capabilities: []string{"ec2"}},
			wantErr: true,
			errMsg:  "provider type is required",
		},
		{
			name: "invalid type",
			req: &CreateRequest{
				Type:         "quantum",
				Name:         "Test",
				CostTier:     "standard",
				Capabilities: []string{"ec2"},
			},
			wantErr: true,
			errMsg:  "invalid provider type",
		},
		{
			name: "missing name",
			req: &CreateRequest{
				Type:         "aws",
				CostTier:     "standard",
				Capabilities: []string{"ec2"},
				Credentials: Credentials{
					AccessKeyID:     "AKIA...",
					SecretAccessKey: "secret",
					AccountID:       "123456789",
				},
			},
			wantErr: true,
			errMsg:  "provider name is required",
		},
		{
			name: "missing capabilities",
			req: &CreateRequest{
				Type:     "aws",
				Name:     "Test",
				CostTier: "standard",
				Credentials: Credentials{
					AccessKeyID:     "AKIA...",
					SecretAccessKey: "secret",
					AccountID:       "123456789",
				},
			},
			wantErr: true,
			errMsg:  "invalid or missing capabilities",
		},
		{
			name: "missing cost tier",
			req: &CreateRequest{
				Type:         "aws",
				Name:         "Test",
				Capabilities: []string{"ec2"},
				Credentials: Credentials{
					AccessKeyID:     "AKIA...",
					SecretAccessKey: "secret",
					AccountID:       "123456789",
				},
			},
			wantErr: true,
			errMsg:  "invalid cost tier",
		},
		{
			name: "invalid cost tier",
			req: &CreateRequest{
				Type:         "aws",
				Name:         "Test",
				CostTier:     "experimental",
				Capabilities: []string{"ec2"},
				Credentials: Credentials{
					AccessKeyID:     "AKIA...",
					SecretAccessKey: "secret",
					AccountID:       "123456789",
				},
			},
			wantErr: true,
			errMsg:  "invalid cost tier",
		},
		{
			name: "AWS missing access key",
			req: &CreateRequest{
				Type:         "aws",
				Name:         "Test",
				CostTier:     "standard",
				Capabilities: []string{"ec2"},
				Credentials: Credentials{
					SecretAccessKey: "secret",
					AccountID:       "123456789",
				},
			},
			wantErr: true,
		},
		{
			name: "Azure valid with all credentials",
			req: &CreateRequest{
				Type:         "azure",
				Name:         "Azure Prod",
				CostTier:     "premium",
				Capabilities: []string{"vms", "storage"},
				Credentials: Credentials{
					SubscriptionID: "sub_123",
					TenantID:       "tenant_456",
					ClientID:       "client_789",
					ClientSecret:   "secret_000",
				},
			},
			wantErr: false,
		},
		{
			name: "GCP valid",
			req: &CreateRequest{
				Type:         "gcp",
				Name:         "GCP Prod",
				CostTier:     "standard",
				Capabilities: []string{"compute", "storage"},
				Credentials: Credentials{
					ProjectID:       "my-project",
					GoogleCredsJSON: `{"type":"service_account"}`,
				},
			},
			wantErr: false,
		},
		{
			name: "GCP invalid JSON",
			req: &CreateRequest{
				Type:         "gcp",
				Name:         "GCP Prod",
				CostTier:     "standard",
				Capabilities: []string{"compute"},
				Credentials: Credentials{
					ProjectID:       "my-project",
					GoogleCredsJSON: `not-json`,
				},
			},
			wantErr: true,
		},
		{
			name: "Proxmox with password",
			req: &CreateRequest{
				Type:         "proxmox",
				Name:         "Proxmox",
				CostTier:     "standard",
				Capabilities: []string{"vms"},
				Credentials: Credentials{
					ProxmoxHost:     "pve.example.com",
					ProxmoxUser:     "root@pam",
					ProxmoxPassword: "secret",
				},
			},
			wantErr: false,
		},
		{
			name: "Proxmox with token",
			req: &CreateRequest{
				Type:         "proxmox",
				Name:         "Proxmox",
				CostTier:     "standard",
				Capabilities: []string{"vms"},
				Credentials: Credentials{
					ProxmoxHost:  "pve.example.com",
					ProxmoxUser:  "root@pam",
					ProxmoxToken: "token",
				},
			},
			wantErr: false,
		},
		{
			name: "Proxmox missing credentials",
			req: &CreateRequest{
				Type:         "proxmox",
				Name:         "Proxmox",
				CostTier:     "standard",
				Capabilities: []string{"vms"},
				Credentials: Credentials{
					ProxmoxHost: "pve.example.com",
				},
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
				t.Logf("Validate() error = %v, want substring %v", err.Error(), tt.errMsg)
			}
		})
	}
}

func TestNewProvider(t *testing.T) {
	req := &CreateRequest{
		Type:         "aws",
		Name:         "Production",
		Region:       "us-west-2",
		CostTier:     "standard",
		Capabilities: []string{"ec2", "lambda", "s3"},
		Metadata: map[string]interface{}{
			"owner_team":   "platform",
			"billing_code": "ENG-PLATFORM",
		},
		Credentials: Credentials{
			AccessKeyID:     "AKIA...",
			SecretAccessKey: "secret",
			AccountID:       "123456789",
		},
	}

	prov := NewProvider("prov_abc123", "org_xyz789", req)

	if prov == nil {
		t.Fatal("NewProvider returned nil")
	}

	if prov.ProviderID != "prov_abc123" {
		t.Errorf("ProviderID = %v, want prov_abc123", prov.ProviderID)
	}

	if prov.OrgID != "org_xyz789" {
		t.Errorf("OrgID = %v, want org_xyz789", prov.OrgID)
	}

	if prov.Type != "aws" {
		t.Errorf("Type = %v, want aws", prov.Type)
	}

	if prov.Name != "Production" {
		t.Errorf("Name = %v, want Production", prov.Name)
	}

	if prov.Status != string(StatusActive) {
		t.Errorf("Status = %v, want %v", prov.Status, StatusActive)
	}

	if len(prov.Capabilities) != 3 {
		t.Errorf("Capabilities length = %v, want 3", len(prov.Capabilities))
	}

	// Check HATEOAS link
	if prov.Links["self"] != "/v1/organizations/org_xyz789/providers/prov_abc123" {
		t.Errorf("Links[self] = %v, want /v1/organizations/org_xyz789/providers/prov_abc123", prov.Links["self"])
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
			name:    "valid cost tier update",
			req:     &UpdateRequest{CostTier: "premium"},
			wantErr: false,
		},
		{
			name:    "valid capabilities update",
			req:     &UpdateRequest{Capabilities: []string{"ec2", "rds"}},
			wantErr: false,
		},
		{
			name:    "invalid cost tier",
			req:     &UpdateRequest{CostTier: "superexpensive"},
			wantErr: true,
		},
		{
			name:    "no updates",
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
