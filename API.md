# API Reference

The Quickspaces control plane exposes a REST API for:

- **Clients** (VS Code extension, web UI) to manage workspaces
- **Runners** (external executors) to register, heartbeat, and receive assignments
- **Admin tools** to monitor system health

**Full API documentation** is interactive at: **http://localhost:8080/scalar/v1** (when running locally)

See [README.md](../README.md) for an overview of the system.

---

## Quick Access

### Live API Docs
- **Scalar UI** (recommended): http://localhost:8080/scalar/v1
- **OpenAPI JSON**: http://localhost:8080/openapi/v1.json
- **OpenAPI YAML** (if configured): http://localhost:8080/openapi/v1.yaml

---

## Authentication

Authenticate with the OAuth token exchange flow and use the returned JWT for API requests:

```http
Authorization: Bearer <jwt_token>
```

Token validation:
- JWT signed with the control plane signing key
- Token expiry checked on every request
- Token issued by `POST /api/v1/auth/oauth/token`

---

## Endpoint Summary

### Health

```http
GET    /api/v1/health                            # Service health check
```

### Authentication

```http
POST   /api/v1/auth/oauth/token                # Exchange OAuth token for a session token
POST   /api/v1/auth/logout                       # Invalidate session
```

### Workspaces

```http
GET    /api/v1/workspaces                        # List user's workspaces
POST   /api/v1/workspaces                        # Create new workspace
GET    /api/v1/workspaces/{workspaceId}          # Get workspace details
PUT    /api/v1/workspaces/{workspaceId}          # Update workspace
DELETE /api/v1/workspaces/{workspaceId}          # Delete workspace
```

### Runners

```http
GET    /api/v1/runners                           # List runners
POST   /api/v1/runners/register                  # Register new runner
GET    /api/v1/runners/{runnerId}                # Get runner status
POST   /api/v1/runners/{runnerId}/heartbeat      # Runner heartbeat
DELETE /api/v1/runners/{runnerId}                # Unregister runner
```

### Audit Events

```http
GET    /api/v1/events                            # List audit events
GET    /api/v1/events/{eventId}                  # Get event details
```

---

## Example Requests

### Exchange OAuth Access Token

```http
POST /api/v1/auth/oauth/token
Content-Type: application/x-www-form-urlencoded

grant_type=authorization_code&code=<auth_code>&redirect_uri=<callback_url>&client_id=<client_id>&client_secret=<client_secret>

200 OK
Content-Type: application/json

{
  "access_token": "jwt-token",
  "token_type": "Bearer",
  "expires_in": 3600,
  "scope": "user repo"
}
```

### Create Workspace

```http
POST /api/v1/workspaces
Authorization: Bearer ghp_1234567890...
Content-Type: application/json

{
  "repositoryUrl": "https://github.com/doomemacs/doom",
  "repositoryRef": "main",
  "configuration": {
    "image": "node:18"
  }
}

201 Created
Content-Type: application/json

{
  "workspaceId": "ws-550e8400-e29b-41d4-a716-446655440000",
  "ownerId": "github-12345",
  "repositoryUrl": "https://github.com/doomemacs/doom",
  "repositoryRef": "main",
  "state": "pending",
  "createdAt": "2026-04-12T16:30:00Z"
}
```

### Register Runner

```http
POST /api/v1/runners/register
Authorization: Bearer ghp_1234567890...
Content-Type: application/json

{
  "name": "runner-1",
  "version": "1.0.0",
  "capacity": 5,
  "tags": ["docker", "linux", "x86_64"]
}

201 Created
Content-Type: application/json

{
  "runnerId": "runner-abc123",
  "name": "runner-1",
  "status": "registered",
  "capacity": 5,
  "tags": ["docker", "linux", "x86_64"],
  "registeredAt": "2026-04-12T16:30:00Z"
}
```

---

## Response Status Codes

| Code | Meaning |
|------|----------|
| 200 | OK — Request succeeded |
| 201 | Created — New resource created |
| 204 | No Content — Request succeeded, no response body |
| 400 | Bad Request — Invalid request format |
| 401 | Unauthorized — Missing or invalid token |
| 403 | Forbidden — Token valid but not authorized for this resource |
| 404 | Not Found — Resource does not exist |
| 500 | Internal Server Error — Unexpected server error |

---

## Error Format

All errors return JSON with consistent format:

```json
{
  "error": "BadRequest",
  "message": "Invalid workspace ID format",
  "traceId": "0HN12345ABCDE"
}
```

---

## Rate Limiting

Currently no rate limiting. This will be added in a future release.

---

## Changelog

### v1.0 (Current)
- Initial API implementation
- Health, Auth, Workspaces, Runners, Events endpoints
- GitHub App installation authentication
- PostgreSQL persistence
  },
  "desired_state": "created",
  "actual_state": null,
  "created_at": "2024-04-05T12:00:00Z",
  "metadata": {
    "ttl_policy": "idle-time"
  }
}
```

### Example: Start Workspace

```
POST /api/v1/workspaces/ws-550e8400-e29b-41d4-a716-446655440000/start
Authorization: Bearer <token>

200 OK
Content-Type: application/json

{
  "workspace_id": "ws-550e8400-e29b-41d4-a716-446655440000",
  "desired_state": "running",
  "actual_state": "starting",
  "assignment": {
    "runner_id": "runner-abc123",
    "connection_url": "ssh://ws-550e8400@runner-1.internal:22"
  }
}
```

---

## Error Responses

```json
400 Bad Request:
{
  "error": "invalid_request",
  "message": "Missing required field: repository.owner",
  "request_id": "req-xyz789"
}

401 Unauthorized:
{
  "error": "invalid_token",
  "message": "GitHub token expired",
  "request_id": "req-xyz789"
}

403 Forbidden:
{
  "error": "access_denied",
  "message": "User does not have access to repository: org/repo",
  "request_id": "req-xyz789"
}

409 Conflict:
{
  "error": "invalid_state",
  "message": "Cannot start workspace; desired state is already running",
  "request_id": "req-xyz789"
}

429 Too Many Requests:
{
  "error": "quota_exceeded",
  "message": "User has reached maximum concurrent workspaces (5)",
  "request_id": "req-xyz789"
}
```

---

## Runner API

Runners use a separate API (or authenticated endpoint):

```
POST /api/v1/runners/register
Authorization: Bearer <runner_secret>

{
  "runner_id": "runner-abc123",
  "capacity": {
    "max_concurrent": 10
  },
  "tags": {
    "region": "us-west-2",
    "container_runtime": "docker",
    "cost_tier": "standard"
  },
  "tls": {
    "cert_fingerprint": "sha256:abc123...",
    "public_key": "-----BEGIN PUBLIC KEY-----\n..."
  }
}

200 OK
{
  "runner_secret": "secret-abc123",
  "features": ["hot_reload", "persistent_state"]
}
```

### Runner Heartbeat

```
POST /api/v1/runners/runner-abc123/heartbeat
Authorization: Bearer <runner_secret>

{
  "current_workspaces": {
    "ws-123": {
      "state": "running",
      "memory_mb": 1024,
      "uptime_seconds": 3600
    },
    "ws-456": {
      "state": "paused",
      "memory_mb": 512,
      "uptime_seconds": 0
    }
  },
  "capacity_remaining": 8
}

200 OK
{
  "acknowledged": true,
  "next_heartbeat_due_at": "2024-04-05T12:01:00Z"
}
```

---

## WebSocket Events (Optional)

For real-time updates, clients can connect to:

```
GET /api/v1/workspaces/{workspace_id}/events?ws=true

Upgrade: websocket
Connection: Upgrade
Sec-WebSocket-Key: ...
Sec-WebSocket-Version: 13

Message format:
{
  "event_type": "workspace.started",
  "timestamp": "2024-04-05T12:00:30Z",
  "data": {
    "workspace_id": "ws-123",
    "state": "running",
    "connection_url": "ssh://..."
  }
}
```

---

## Versioning

APIs are versioned in the URI path:

- `/api/v1/...` – Current stable version
- `/api/v2/...` – Future major version

Runners must declare their protocol version:

```json
{
  "protocol_version": "v1",
  "runner_id": "..."
}
```

Control plane enforces compatibility:

- Accepts runners from 1 major version back
- Reject mismatched versions with clear error

---

## Rate Limiting

To prevent abuse:

- User creates workspaces: 10 per minute
- User starts/stops workspaces: 30 per minute
- Runner heartbeats: unlimited (per runner)

Responses include rate limit headers:

```
X-RateLimit-Limit: 10
X-RateLimit-Remaining: 7
X-RateLimit-Reset: 1712333400
```

---

## Pagination

List endpoints support pagination:

```
GET /api/v1/workspaces?limit=20&offset=0

{
  "items": [...],
  "total": 150,
  "limit": 20,
  "offset": 0
}
```

---

## Full Spec

See `docs/openapi.yaml` for complete OpenAPI specification.

---

## Changelog

**v1.0.0 (forthcoming)**

- Initial API design
- Workspace CRUD
- Runner registration
- State transitions

See `CHANGELOG.md` for version history.
