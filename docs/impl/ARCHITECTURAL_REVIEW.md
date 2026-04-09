# QuickSpaces Architectural Review

**Date:** 2026-04-09  
**Reviewer:** Senior Principal Software Architect  
**Scope:** Organization/Workspace/Account model and control-plane API design

---

## Executive Summary

**Status:** ⚠️ **Partially Aligned**

QuickSpaces has correctly separated **Users** (identity) from **Workspaces** (execution), and now distinguishes **Organization Workspaces** (resources) from **Dev Container Workspaces** (CI). However, there are **critical gaps** in the trust model:

1. ❌ **Organization entity has no CRUD API** – Only referenced in workspaces
2. ❌ **No Provider attachment model** – Cannot attach AWS/Azure/Proxmox at org level
3. ❌ **Service principals are missing** – CI/CD systems have no identity
4. ❌ **No org membership/RBAC** – Cannot manage who has access
5. ❌ **Auth is GitHub-only** – Organizations should not be tied to any single provider
6. ⚠️ **Trust boundary is implicit** – Repos do not imply rights, but this is not enforced

This review proposes a complete **Organizations** API and supporting infrastructure.

---

## 1. Current Architecture Assessment

### 1.1 What's Working

✅ **User model is minimal and correct**
- Supports multiple external identity providers (GitHub, GitLab)
- OAuth token management
- No user owns production execution

✅ **Workspace isolation is sound**
- Workspaces have clear lifecycle (created → running → paused → stopped → terminated)
- Single runner per workspace guarantees
- Runner assignment is explicit
- TTL and resource quotas are in place

✅ **Audit trail foundation**
- Event model exists (event_id, timestamp, actor, details)
- Severity levels for filtering

✅ **Dev container workspace model is pragmatic**
- Repository reference is metadata, not a trust root
- Configuration is versioned (ref-based)
- Devcontainer.json is captured for audit

### 1.2 Critical Gaps

❌ **Organizations don't exist as a first-class entity**
```
Current:
  User (1) ──► OrgWorkspace (implicit org_id string)
  
Problem: org_id is unvalidated. No way to:
  - Create organizations
  - List org members
  - Manage org policies
  - Transfer org ownership
  - Audit org-level decisions
```

❌ **Providers are not organization-scoped**
```
Current:
  OrgWorkspace has policies.providers_allowed: ["aws", "proxmox"]
  But no corresponding Provider table or attachment API

Problem:
  - No way to attach AWS credentials at org level
  - No way to define provider quotas
  - Workspace provider constraints are unenforceable
  - No provider health/status tracking
```

❌ **Service principals don't exist**
```
Current:
  All auth flows assume GitHubOAuth → User
  
Problem:
  - CI/CD cannot use service accounts
  - No way to grant workspace access to non-human identities
  - No token scoping (e.g., "can only start workspace X")
  - Audit trail loses CI/CD identity
```

❌ **Membership and RBAC are missing**
```
Current:
  OrgWorkspace.owner_id is a string, no role enforcement
  
Problem:
  - No way to add members to organization
  - No roles (owner, admin, operator, viewer)
  - No way to restrict workspace creation to specific roles
  - No service level agreement (SLA) enforcement at role level
```

❌ **Auth is hard-coupled to GitHub**
```
Current:
  SessionToken.Provider = "github" | "gitlab"
  But organization auth binding is undefined
  
Problem:
  - Enterprise customer cannot enforce SAML/OIDC login
  - Cannot require MFA at org level
  - No way to connect org to multiple external providers
    (e.g., "This org trusts GitHub AND GitLab, but only certain orgs/teams from each")
```

---

## 2. Proposed Domain Model

### 2.1 Core Entities

```
┌─────────────────────────────────────────────────────────────┐
│                     ORGANIZATION                             │
│  (Trust boundary, billing, governance, provider attachment)  │
│                                                              │
│  org_id, name, slug, owner_id, created_by, policies         │
└──────────────────────┬──────────────────────────────────────┘
                       │
                ┌──────┼──────┐
                │      │      │
         ┌──────▼──┐  ┌▼──────────┐  ┌─────────────┐
         │ Members │  │ Providers  │  │ Workspaces  │
         └─────────┘  └────────────┘  └─────────────┘
                              │              │
                              │         ┌────▼─────┐
                              └────────►│ Secrets/  │
                                       │ Credentials
                                       └───────────┘

┌──────────────────────────────────────────────────────────────┐
│                       WORKSPACE                               │
│  (Execution boundary; owned by organization, not user)       │
│                                                              │
│  workspace_id, org_id, name, slug, type, status, runtime    │
└──────────────────────────────────────────────────────────────┘

┌──────────────────────────────────────────────────────────────┐
│                   SERVICE PRINCIPAL                           │
│  (Non-human identity; access token for CI/CD)               │
│                                                              │
│  principal_id, org_id, name, role, token_hash, scopes       │
└──────────────────────────────────────────────────────────────┘

┌──────────────────────────────────────────────────────────────┐
│                       PROVIDER                                │
│  (Cloud/on-prem attachment; credential storage)              │
│                                                              │
│  provider_id, org_id, type, name, config, secret_ref,       │
│  status, region, cost_tier, capabilities                     │
└──────────────────────────────────────────────────────────────┘
```

---

## 3. Required API Endpoints

### 3.1 Organizations (NEW)

```http
# Create organization
POST /v1/organizations
Authorization: Bearer <user_token>

Request:
{
  "name": "Acme Corp",
  "slug": "acme-corp",
  "description": "Engineering platform",
  "auth_providers": [
    {
      "type": "github",
      "required": true
    },
    {
      "type": "saml",
      "idp_url": "https://idp.example.com",
      "required": false
    }
  ]
}

Response: 201 Created
{
  "id": "org_7f23b91c",
  "name": "Acme Corp",
  "slug": "acme-corp",
  "owner": {
    "id": "user_abc123",
    "role": "owner"
  },
  "status": "active",
  "created_at": "2026-04-09T10:30:00Z",
  "links": {
    "self": "/v1/organizations/org_7f23b91c",
    "members": "/v1/organizations/org_7f23b91c/members",
    "providers": "/v1/organizations/org_7f23b91c/providers",
    "workspaces": "/v1/organizations/org_7f23b91c/workspaces"
  }
}
```

```http
# Get organization
GET /v1/organizations/{org_id}

Response: 200 OK
{ /* as above */ }
```

```http
# List organizations (where current user is member)
GET /v1/organizations

Response: 200 OK
[
  { /* organization */ },
  { /* organization */ }
]
```

```http
# Update organization
PATCH /v1/organizations/{org_id}
Authorization: Bearer <user_token>
Required Role: owner

Request:
{
  "name": "Acme Corp Engineering",
  "description": "Updated description"
}

Response: 200 OK
{ /* updated organization */ }
```

```http
# Delete organization (archive)
DELETE /v1/organizations/{org_id}
Authorization: Bearer <user_token>
Required Role: owner

Response: 204 No Content
```

### 3.2 Organization Members (NEW)

```http
# Add member to organization
POST /v1/organizations/{org_id}/members
Authorization: Bearer <owner_token>
Required Role: owner

Request:
{
  "user_id": "user_def456",
  "role": "admin"  # owner, admin, operator, editor, viewer
}

Response: 201 Created
{
  "user_id": "user_def456",
  "role": "admin",
  "invited_at": "2026-04-09T10:35:00Z"
}
```

```http
# List organization members
GET /v1/organizations/{org_id}/members
Authorization: Bearer <org_member_token>

Response: 200 OK
[
  {
    "user_id": "user_abc123",
    "role": "owner",
    "joined_at": "2026-04-09T10:30:00Z"
  },
  {
    "user_id": "user_def456",
    "role": "admin",
    "invited_at": "2026-04-09T10:35:00Z"
  }
]
```

```http
# Update member role
PATCH /v1/organizations/{org_id}/members/{user_id}
Authorization: Bearer <owner_token>
Required Role: owner

Request:
{
  "role": "operator"
}

Response: 200 OK
{ /* member */ }
```

```http
# Remove member
DELETE /v1/organizations/{org_id}/members/{user_id}
Authorization: Bearer <owner_token>
Required Role: owner

Response: 204 No Content
```

### 3.3 Providers (NEW)

```http
# Attach provider to organization
POST /v1/organizations/{org_id}/providers
Authorization: Bearer <org_admin_token>
Required Role: admin, owner

Request:
{
  "type": "aws",  # aws, azure, proxmox, gcp, digitalocean
  "name": "Production AWS Account",
  "region": "us-west-2",
  "credentials": {
    "access_key_id": "AKIA...",
    "secret_access_key": "wJal...",
    "account_id": "123456789"
  },
  "cost_tier": "standard",
  "capabilities": ["ec2", "lambda", "s3"],
  "metadata": {
    "owner_team": "platform",
    "billing_code": "ENG-PLATFORM"
  }
}

Response: 201 Created
{
  "provider_id": "prov_a1b2c3d4",
  "org_id": "org_7f23b91c",
  "type": "aws",
  "name": "Production AWS Account",
  "region": "us-west-2",
  "status": "active",  # active, degraded, offline
  "capabilities": ["ec2", "lambda", "s3"],
  "cost_tier": "standard",
  "created_at": "2026-04-09T11:00:00Z",
  "links": {
    "self": "/v1/organizations/org_7f23b91c/providers/prov_a1b2c3d4"
  }
}
```

```http
# List organization providers
GET /v1/organizations/{org_id}/providers

Response: 200 OK
[
  { /* provider */ },
  { /* provider */ }
]
```

```http
# Get provider status
GET /v1/organizations/{org_id}/providers/{provider_id}

Response: 200 OK
{
  "provider_id": "prov_a1b2c3d4",
  "status": "active",
  "last_check": "2026-04-09T11:05:00Z",
  "health": {
    "available_capacity": 85,
    "regions": ["us-west-2", "us-east-1"],
    "error_rate": 0.001
  }
}
```

```http
# Update provider
PATCH /v1/organizations/{org_id}/providers/{provider_id}
Authorization: Bearer <org_admin_token>

Request:
{
  "cost_tier": "premium"
}

Response: 200 OK
{ /* updated provider */ }
```

```http
# Delete provider
DELETE /v1/organizations/{org_id}/providers/{provider_id}
Authorization: Bearer <org_admin_token>
Required Role: admin, owner

Response: 204 No Content
Note: Fails if any active workspace uses this provider
```

### 3.4 Service Principals (NEW)

```http
# Create service principal
POST /v1/organizations/{org_id}/service-principals
Authorization: Bearer <org_owner_token>
Required Role: owner

Request:
{
  "name": "GitHub Actions CI",
  "description": "CI/CD pipeline identity",
  "role": "operator",
  "scopes": [
    "workspace:read",
    "workspace:start",
    "workspace:stop"
  ],
  "metadata": {
    "github_repo": "repo_url"
  }
}

Response: 201 Created
{
  "principal_id": "sp_xyz789",
  "org_id": "org_7f23b91c",
  "name": "GitHub Actions CI",
  "role": "operator",
  "scopes": [...],
  "token": "sp_xyz789_secret_xxxxx",  # Only returned once
  "status": "active",
  "created_at": "2026-04-09T11:15:00Z",
  "links": {
    "self": "/v1/organizations/org_7f23b91c/service-principals/sp_xyz789"
  }
}

Important: Return token ONLY on creation. Cannot retrieve later.
```

```http
# List service principals
GET /v1/organizations/{org_id}/service-principals
Authorization: Bearer <org_member_token>

Response: 200 OK
[
  {
    "principal_id": "sp_xyz789",
    "name": "GitHub Actions CI",
    "role": "operator",
    "status": "active",
    "created_at": "2026-04-09T11:15:00Z"
    /* Note: token is NOT returned in list */
  }
]
```

```http
# Rotate service principal token
POST /v1/organizations/{org_id}/service-principals/{principal_id}/rotate-token
Authorization: Bearer <org_owner_token>

Response: 200 OK
{
  "principal_id": "sp_xyz789",
  "token": "sp_xyz789_secret_yyyyy",
  "previous_token_expires_in_seconds": 3600
}
```

```http
# Delete service principal
DELETE /v1/organizations/{org_id}/service-principals/{principal_id}
Authorization: Bearer <org_owner_token>

Response: 204 No Content
```

### 3.5 Organization Workspaces (UPDATE SIGNATURE)

```http
# Create workspace in organization
POST /v1/organizations/{org_id}/workspaces
Authorization: Bearer <org_member_token> | sp_token
Required Role: editor, admin, owner

Request:
{
  "name": "Data Pipeline Dev",
  "slug": "data-pipeline-dev",
  "description": "Development workspace for ETL",
  "type": "production",  # production, staging, sandbox
  "owner_id": "user_8f23a91c",
  "provider": "prov_a1b2c3d4",  # Attached provider ID
  "policies": {
    "quotas": {
      "max_resources": 100,
      "max_users": 30,
      "max_concurrent_jobs": 5
    },
    "security": {
      "enforce_mfa": true,
      "allowed_ip_ranges": ["10.0.0.0/8", "203.0.113.0/24"],
      "require_audit_log": true
    }
  },
  "metadata": {
    "cost_center": "ENG-DATA",
    "environment": "prod",
    "owner_team": "data-eng",
    "compliance": "PCI-DSS"
  }
}

Response: 201 Created
{
  "id": "ws_4c92e8b1",
  "org_id": "org_7f23b91c",
  "name": "Data Pipeline Dev",
  "slug": "data-pipeline-dev",
  "status": "active",
  "type": "production",
  "owner": {
    "id": "user_8f23a91c",
    "role": "owner"
  },
  "provider": {
    "provider_id": "prov_a1b2c3d4",
    "type": "aws"
  },
  "created_at": "2026-04-09T11:32:10Z",
  "created_by": "user_abc123",
  "links": {
    "self": "/v1/organizations/org_7f23b91c/workspaces/ws_4c92e8b1",
    "members": "/v1/organizations/org_7f23b91c/workspaces/ws_4c92e8b1/members",
    "resources": "/v1/organizations/org_7f23b91c/workspaces/ws_4c92e8b1/resources",
    "events": "/v1/organizations/org_7f23b91c/workspaces/ws_4c92e8b1/events"
  }
}
```

---

## 4. Authority & Trust Model

### 4.1 Authentication (External Identity)

```
User Registration:
  1. Select provider (GitHub, GitLab, SAML, OIDC)
  2. Authenticate with external provider
  3. Control plane mints SessionToken
  4. SessionToken valid for 1 hour (no provider token needed after initial auth)

Organization Binding:
  When user creates org:
    - Set auth_providers: ["github"] (required)
    - Optionally add: ["saml", "oidc"]
  
  When user joins org:
    - Must authenticate with at least one required provider
    - SAML/OIDC can be enforced for sensitive orgs
```

### 4.2 Authorization (Role-Based Access Control)

```
Organization Roles:
  
  owner
    - Create/delete organization
    - Add/remove members
    - Attach/detach providers
    - Create/modify/delete workspaces
    - Create/delete service principals
    - Override workspace policies
  
  admin
    - Add/remove members (except owner)
    - Attach/detach providers
    - Create/modify/delete workspaces
    - Create/delete service principals
    - Manage workspace members
  
  operator
    - Create/modify/delete workspaces (own only)
    - Start/stop workspaces
    - View provider status
    - Create service principals (restricted scope)
  
  editor
    - Create/modify workspaces (own only)
    - Start/stop workspaces
    - View resources
  
  viewer
    - List workspaces
    - View workspace status
    - No modification rights


Service Principal Scopes (Granular):
  workspace:read              # List, get workspace status
  workspace:create            # Create new workspace
  workspace:update            # Modify workspace config
  workspace:delete            # Delete workspace
  workspace:start             # Transition to running
  workspace:stop              # Transition to stopped
  workspace:pause             # Transition to paused
  
  provider:read               # List providers, check status
  provider:attach             # Attach new provider
  provider:detach             # Remove provider
  
  member:read                 # List organization members
  member:manage               # Add/remove members, change roles
  
  audit:read                  # Access audit logs
```

### 4.3 Workspace-Provider Binding

```
Invariant 1: Workspaces don't own providers
  - All credentials are stored at organization level
  - Workspace references provider by ID, not by credential
  
Invariant 2: Provider policies override workspace policies
  - Workspace requests: max_resources=100
  - Provider limit: max_resources=20
  - Effective limit: 20 (provider wins)
  
Invariant 3: Provider attachment is revocable
  - If provider is deleted, workspaces using it fail with:
    "Provider not found. Workspace cannot execute until reassigned."
    
Invariant 4: Reputation isolation
  - If one workspace exhausts provider quota, others are unaffected
  - Quota enforcement is per-workspace, per-provider
```

---

## 5. Audit & Observability

### 5.1 Audit Log Schema Extension

```yaml
AuditEvent:
  event_id: string
  timestamp: timestamp
  organization_id: string      # NEW: org context
  actor:
    type: "user" | "service_principal" | "system"
    id: string
    email: string              # For user
  action: string               # "organization.created", "member.added", "provider.attached"
  resource:
    type: string               # "Organization", "Workspace", "Provider", "ServicePrincipal"
    id: string
  changes:
    before: json               # Previous state (for audit trail)
    after: json                # New state
  result: "success" | "failure"
  error_code: string           # If failure
  ip_address: string
  user_agent: string
  idempotency_key: string      # For retry safety
```

---

## 6. Data Model Updates (SQL)

### 6.1 New Tables

```sql
CREATE TABLE organizations (
  id SERIAL PRIMARY KEY,
  org_id VARCHAR(255) UNIQUE NOT NULL,
  name VARCHAR(255) NOT NULL,
  slug VARCHAR(255) UNIQUE NOT NULL,
  description TEXT,
  owner_id VARCHAR(255) NOT NULL,
  status VARCHAR(50) NOT NULL DEFAULT 'active',
  billing_contact VARCHAR(255),
  created_by VARCHAR(255) NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  FOREIGN KEY (owner_id) REFERENCES users(provider_user_id),
  UNIQUE (slug)
);

CREATE TABLE organization_members (
  id SERIAL PRIMARY KEY,
  org_id VARCHAR(255) NOT NULL,
  user_id VARCHAR(255) NOT NULL,
  role VARCHAR(50) NOT NULL,  -- owner, admin, operator, editor, viewer
  invited_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  joined_at TIMESTAMP,
  FOREIGN KEY (org_id) REFERENCES organizations(org_id) ON DELETE CASCADE,
  FOREIGN KEY (user_id) REFERENCES users(provider_user_id) ON DELETE CASCADE,
  UNIQUE (org_id, user_id)
);

CREATE TABLE providers (
  id SERIAL PRIMARY KEY,
  provider_id VARCHAR(255) UNIQUE NOT NULL,
  org_id VARCHAR(255) NOT NULL,
  type VARCHAR(50) NOT NULL,  -- aws, azure, proxmox, gcp, digitalocean
  name VARCHAR(255) NOT NULL,
  region VARCHAR(100),
  status VARCHAR(50) NOT NULL DEFAULT 'active',
  cost_tier VARCHAR(50),
  capabilities JSONB,
  config JSONB NOT NULL,      -- Provider-specific config
  secret_ref VARCHAR(255),    -- Reference to secret store (e.g., HashiCorp Vault)
  metadata JSONB,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  FOREIGN KEY (org_id) REFERENCES organizations(org_id) ON DELETE CASCADE
);

CREATE TABLE service_principals (
  id SERIAL PRIMARY KEY,
  principal_id VARCHAR(255) UNIQUE NOT NULL,
  org_id VARCHAR(255) NOT NULL,
  name VARCHAR(255) NOT NULL,
  description TEXT,
  role VARCHAR(50) NOT NULL,  -- Same as org roles
  scopes JSONB NOT NULL,
  token_hash VARCHAR(255) NOT NULL,  -- Bcrypt hash, not plaintext
  status VARCHAR(50) NOT NULL DEFAULT 'active',
  last_used_at TIMESTAMP,
  metadata JSONB,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  FOREIGN KEY (org_id) REFERENCES organizations(org_id) ON DELETE CASCADE
);

ALTER TABLE org_workspaces
  ADD COLUMN provider_id VARCHAR(255),
  ADD COLUMN created_by VARCHAR(255),
  ADD FOREIGN KEY (provider_id) REFERENCES providers(provider_id) ON DELETE RESTRICT;
```

---

## 7. Architectural Guarantees

| Invariant | Mechanism | Enforcement |
|-----------|-----------|------------|
| **Users never own production** | Only organizations own workspaces | DB constraint: `created_by` is org-internal |
| **Repos don't grant rights** | Workspace created by user, belongs to org | Workspace references org, not repo |
| **Providers are org-scoped** | Provider → Organization 1-to-N | DB constraint + API authorization |
| **Credentials never leave org** | Credentials stored in HashiCorp Vault, keyed by provider_id | Secrets not returned in API responses |
| **One service principal = one identity** | Token hash stored, plaintext never persisted | Token returned only on creation |
| **Audit trail is complete** | Every action logged to audit_events | Immutable event log |
| **Role transitions are tracked** | Member role changes create audit event | Audit trail shows who changed what when |

---

## 8. Implementation Roadmap

### Phase 1: Organizations (Current Priority)
- [ ] Create `Organization` table + indexes
- [ ] Implement `POST /v1/organizations`
- [ ] Implement `GET /v1/organizations/{org_id}`
- [ ] Implement `PATCH /v1/organizations/{org_id}`
- [ ] Implement org membership API (members)
- [ ] Add org-level audit events
- [ ] Update `OrgWorkspace` to enforce `org_id` validation

### Phase 2: Providers
- [ ] Create `Provider` table + indexes
- [ ] Implement provider CRUD API
- [ ] Integrate with HashiCorp Vault for secrets
- [ ] Add provider health checks
- [ ] Workspace validation: check provider availability before execution

### Phase 3: Service Principals
- [ ] Create `ServicePrincipal` table
- [ ] Implement CRUD API
- [ ] Implement token generation + hashing
- [ ] Scope-based authorization in middlew are
- [ ] Token rotation + expiry

### Phase 4: RBAC & Advanced Auth
- [ ] Implement role-based middleware
- [ ] Multi-provider org auth (SAML, OIDC)
- [ ] Service principal scope validation
- [ ] Audit event enrichment

---

## 9. Security Review Checklist

- [ ] Credentials never logged (sanitize error messages)
- [ ] Token hashes use Bcrypt or Argon2, not MD5/SHA1
- [ ] Service principal tokens are uniformly random (>128 bits)
- [ ] Rate limiting on token generation (prevent brute force)
- [ ] API keys/tokens expire and rotate
- [ ] Audit log is immutable (append-only)
- [ ] Secrets stored in HashiCorp Vault, not database
- [ ] CORS policy is restrictive (not `*`)
- [ ] All writes require explicit authorization check
- [ ] TLS 1.3+ enforced in production

---

## 10. Risk Mitigation

| Risk | Likelihood | Impact | Mitigation |
|------|-----------|--------|-----------|
| Org slug collision | Low | Medium | Unique constraint + check on creation |
| Provider credential leak | Medium | High | Store in Vault, not DB; rotate on compromise |
| Service principal token guessed | Low | High | >128-bit entropy; rate limiting on use |
| Workspace executes without provider | Medium | Medium | DB constraint + pre-flight check in handler |
| User added to org gains access they shouldn't | Medium | High | Explicit scope/role definition; audit all changes |
| Audit log is tampered | Low | Critical | Immutable append-only log; cryptographic hashing |

---

## Conclusion

QuickSpaces is well-positioned for multi-tenant SaaS, but **Organizations must be elevated to a first-class API entity** with proper membership, role-based access control, and provider management. The roadmap above prioritizes these gaps.

**Next Steps:**
1. Implement Organization CRUD (Phase 1)
2. Review and approve role definitions
3. Implement Provider attachment (Phase 2)
4. Deploy to staging and test with enterprise customer

---
