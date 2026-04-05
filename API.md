# API Overview

The Quickspaces control plane exposes a REST API (or gRPC in the future) for:

- **Clients** (VS Code extension, web UI) to manage workspaces
- **Runners** (external executors) to register, heartbeat, and receive assignments
- **Admin tools** to manage policy and monitor the system

See [README.md](../README.md) for an overview of the system.

---

## Authentication

All requests require GitHub OAuth bearer token:

```
Authorization: Bearer <github_oauth_token>
```

Token is validated on every request:

- Check scope: `user:email repo`
- Check expiry
- Refresh if needed

---

## Endpoints (High-Level)

### Workspaces

```
POST   /api/v1/workspaces                        # Create workspace
GET    /api/v1/workspaces/{workspace_id}         # Get workspace details
PUT    /api/v1/workspaces/{workspace_id}         # Update workspace metadata
DELETE /api/v1/workspaces/{workspace_id}         # Request workspace termination

POST   /api/v1/workspaces/{workspace_id}/start   # Transition to running
POST   /api/v1/workspaces/{workspace_id}/pause   # Transition to paused
POST   /api/v1/workspaces/{workspace_id}/stop    # Transition to stopped

GET    /api/v1/workspaces                        # List my workspaces
GET    /api/v1/workspaces/{workspace_id}/events  # Stream workspace events
```

### Runners

```
POST   /api/v1/runners/register                  # Register a new runner
GET    /api/v1/runners/{runner_id}               # Get runner status
POST   /api/v1/runners/{runner_id}/heartbeat     # Runner health check
DELETE /api/v1/runners/{runner_id}               # Deregister runner
```

### Authentication

```
POST   /api/v1/auth/github                       # GitHub OAuth callback
GET    /api/v1/auth/me                           # Get current user
POST   /api/v1/auth/refresh                      # Refresh GitHub token
```

---

## Request/Response Format

### Example: Create Workspace

```
POST /api/v1/workspaces
Authorization: Bearer <token>
Content-Type: application/json

{
  "repository": {
    "owner": "doomemacs",
    "name": "doom"
  },
  "configuration": {
    "ref": "refs/heads/develop",
    "devcontainer_config": {
      "image": "node:18"
    }
  }
}

200 OK
Content-Type: application/json

{
  "workspace_id": "ws-550e8400-e29b-41d4-a716-446655440000",
  "owner_id": "github-user-123",
  "repository": {
    "owner": "doomemacs",
    "name": "doom",
    "url": "https://github.com/doomemacs/doom"
  },
  "configuration": {
    "ref": "refs/heads/develop"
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

See `api/workspaces.openapi.yaml` for complete OpenAPI specification (forthcoming).

---

## Changelog

**v1.0.0 (forthcoming)**
- Initial API design
- Workspace CRUD
- Runner registration
- State transitions

See `CHANGELOG.md` for version history.
