# Organizations API Quick Reference

This guide shows common operations with the new Organizations API.

## Prerequisites

All requests require the `X-User-ID` header to identify the authenticated user:
```bash
curl -H "X-User-ID: user_abc123" \
  -H "Content-Type: application/json" \
  ...
```

---

## 1. Create an Organization

**Request:**
```bash
curl -X POST http://localhost:8080/api/v1/organizations \
  -H "X-User-ID: user_abc123" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Acme Engineering",
    "slug": "acme-eng",
    "description": "Main engineering organization",
    "billing_contact": "cfo@acme.com"
  }'
```

**Response (201):**
```json
{
  "id": "org_9f2b5d1a",
  "name": "Acme Engineering",
  "slug": "acme-eng",
  "description": "Main engineering organization",
  "owner_id": "user_abc123",
  "status": "active",
  "created_by": "user_abc123",
  "created_at": "2026-04-09T14:30:00Z",
  "updated_at": "2026-04-09T14:30:00Z",
  "links": {
    "self": "/v1/organizations/org_9f2b5d1a",
    "members": "/v1/organizations/org_9f2b5d1a/members",
    "providers": "/v1/organizations/org_9f2b5d1a/providers",
    "workspaces": "/v1/organizations/org_9f2b5d1a/workspaces"
  }
}
```

---

## 2. List Your Organizations

**Request:**
```bash
curl http://localhost:8080/api/v1/organizations \
  -H "X-User-ID: user_abc123"
```

**Response (200):**
```json
[
  {
    "id": "org_9f2b5d1a",
    "name": "Acme Engineering",
    "slug": "acme-eng",
    "status": "active",
    "owner_id": "user_abc123",
    "created_at": "2026-04-09T14:30:00Z",
    "links": { ... }
  },
  {
    "id": "org_7e3c4b2d",
    "name": "Acme Operations",
    "slug": "acme-ops",
    "status": "active",
    "owner_id": "user_abc123",
    "created_at": "2026-04-09T13:20:00Z",
    "links": { ... }
  }
]
```

---

## 3. Get Organization Details

**Request:**
```bash
curl http://localhost:8080/api/v1/organizations/org_9f2b5d1a \
  -H "X-User-ID: user_abc123"
```

**Response (200):**
```json
{
  "id": "org_9f2b5d1a",
  "name": "Acme Engineering",
  "slug": "acme-eng",
  ...
}
```

---

## 4. Update Organization

**Request:**
```bash
curl -X PATCH http://localhost:8080/api/v1/organizations/org_9f2b5d1a \
  -H "X-User-ID: user_abc123" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Acme Engineering & Platform",
    "billing_contact": "new-cfo@acme.com"
  }'
```

**Response (200):**
```json
{
  "id": "org_9f2b5d1a",
  "name": "Acme Engineering & Platform",
  "slug": "acme-eng",
  "billing_contact": "new-cfo@acme.com",
  "updated_at": "2026-04-09T14:35:00Z",
  ...
}
```

**Note:** Only organization owner can update.

---

## 5. Add a Member to Organization

**Request:**
```bash
curl -X POST http://localhost:8080/api/v1/organizations/org_9f2b5d1a/members \
  -H "X-User-ID: user_abc123" \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "user_def456",
    "role": "admin"
  }'
```

**Response (201):**
```json
{
  "user_id": "user_def456",
  "role": "admin",
  "invited_at": "2026-04-09T14:40:00Z",
  "joined_at": "2026-04-09T14:40:00Z"
}
```

**Available Roles:**
- `owner` — Full control
- `admin` — Manage members and resources
- `operator` — Create and manage workspaces
- `editor` — Create and edit own workspaces
- `viewer` — Read-only access

**Note:** Only organization owner can add members.

---

## 6. List Organization Members

**Request:**
```bash
curl http://localhost:8080/api/v1/organizations/org_9f2b5d1a/members \
  -H "X-User-ID: user_abc123"
```

**Response (200):**
```json
[
  {
    "user_id": "user_abc123",
    "role": "owner",
    "invited_at": "2026-04-09T14:30:00Z",
    "joined_at": "2026-04-09T14:30:00Z"
  },
  {
    "user_id": "user_def456",
    "role": "admin",
    "invited_at": "2026-04-09T14:40:00Z",
    "joined_at": "2026-04-09T14:40:00Z"
  }
]
```

---

## 7. Change Member Role

**Request:**
```bash
curl -X PATCH http://localhost:8080/api/v1/organizations/org_9f2b5d1a/members/user_def456 \
  -H "X-User-ID: user_abc123" \
  -H "Content-Type: application/json" \
  -d '{
    "role": "operator"
  }'
```

**Response (200):**
```json
{
  "user_id": "user_def456",
  "role": "operator",
  "invited_at": "2026-04-09T14:40:00Z",
  "joined_at": "2026-04-09T14:40:00Z"
}
```

**Note:** Only organization owner can update member roles.

---

## 8. Remove a Member

**Request:**
```bash
curl -X DELETE http://localhost:8080/api/v1/organizations/org_9f2b5d1a/members/user_def456 \
  -H "X-User-ID: user_abc123"
```

**Response (204):**
```
No Content
```

**Note:** Only organization owner can remove members. Cannot remove sole owner.

---

## 9. Delete Organization

**Request:**
```bash
curl -X DELETE http://localhost:8080/api/v1/organizations/org_9f2b5d1a \
  -H "X-User-ID: user_abc123"
```

**Response (204):**
```
No Content
```

**Note:** 
- Only organization owner can delete.
- Deletion is soft (org is archived, not removed from database).

---

## Common Errors

### Slug Already Exists
```json
{
  "error": "organization_exists",
  "code": 409,
  "message": "Organization with slug 'acme-eng' already exists"
}
```

**Fix:** Use a different slug.

---

### Not Authorized (Not Owner)
```json
{
  "error": "forbidden",
  "code": 403
}
```

**Fix:** Only org owner can perform this operation. Ask the owner or request admin role.

---

### User Already Member
```json
{
  "error": "member_exists",
  "code": 409,
  "message": "User is already a member of this organization"
}
```

**Fix:** Use PATCH to update role instead of POST to add.

---

### Invalid Role
```json
{
  "error": "invalid_request",
  "code": 400,
  "message": "invalid membership role"
}
```

**Fix:** Use one of: `owner`, `admin`, `operator`, `editor`, `viewer`.

---

### Organization Not Found
```json
{
  "error": "not_found",
  "code": 404
}
```

**Fix:** Verify the org_id is correct and you're a member of it.

---

## Slug Requirements

Organization slugs must:
- Be lowercase (a-z, 0-9)
- Allow hyphens (-)
- Cannot start or end with hyphen
- Be 1-63 characters
- Be unique across all organizations

**Valid Examples:**
- `acme-eng`
- `my-org-123`
- `org1`

**Invalid Examples:**
- `Acme-Eng` (uppercase)
- `-acme` (starts with hyphen)
- `acme-` (ends with hyphen)
- `acme org` (contains space)

---

## What's Next

After creating your organization, you can:

1. **Add Members** (Done above) — Control who has access
2. **Attach Providers** (Coming Phase 2) — Add AWS, Azure, Proxmox credentials
3. **Create Workspaces** (Update Phase 1) — `POST /v1/organizations/{org_id}/workspaces`
4. **Create Service Principals** (Coming Phase 3) — For CI/CD automation

---
