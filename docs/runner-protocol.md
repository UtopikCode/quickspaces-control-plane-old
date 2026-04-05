# Runner Protocol

This document describes the protocol between the Quickspaces control plane and external runners.

See [README.md](../README.md) for an overview of the system.

---

## Overview

Runners are long-lived processes that execute Quickspaces workspaces. They:

- Self-register with the control plane
- Receive workspace assignments
- Report status and events back to control plane
- Handle all execution details (Docker, networking, SSH, etc.)

The protocol is **request-response based** with periodic heartbeats. Future versions may add streaming or webhooks.

---

## Runner Registration

### Endpoint

```
POST /api/v1/runners/register
Content-Type: application/json

{
  "runner_id": "runner-abc123",
  "protocol_version": "v1",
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

### Fields

- `runner_id` – Unique identifier (UUID or DNS name)
- `protocol_version` – Which protocol version runner implements
- `capacity.max_concurrent` – Max workspaces this runner can handle
- `tags` – Key-value metadata (region, runtime, cost tier, etc.)
- `tls.cert_fingerprint` – SHA256 fingerprint of runner's public certificate
- `tls.public_key` – PEM-encoded public key for secure communication

### Response

- `runner_secret` – Token for subsequent authenticated requests
- `features` – Array of supported features (for future capability negotiation)

---

## Heartbeat

### Endpoint

```
POST /api/v1/runners/{runner_id}/heartbeat
Authorization: Bearer {runner_secret}
Content-Type: application/json

{
  "current_workspaces": {
    "ws-123": {
      "state": "running",
      "memory_mb": 1024,
      "uptime_seconds": 3600,
      "cpu_percent": 15
    },
    "ws-456": {
      "state": "paused",
      "memory_mb": 512,
      "uptime_seconds": 0
    }
  },
  "available_capacity": 8,
  "system_metrics": {
    "cpu_percent": 45,
    "memory_percent": 75,
    "disk_percent": 50
  },
  "errors": [
    {
      "workspace_id": "ws-789",
      "error_code": "startup_timeout",
      "message": "Container failed to start within 30s",
      "timestamp": "2024-04-05T12:00:00Z"
    }
  ]
}

200 OK
{
  "acknowledged": true,
  "next_heartbeat_due_at": "2024-04-05T12:01:00Z",
  "commands": [
    {
      "command_type": "start_workspace",
      "workspace_id": "ws-999",
      "repository": { ... },
      "configuration": { ... }
    }
  ]
}
```

### Fields

- `current_workspaces` – Map of workspace_id → status
- `available_capacity` – How many more workspaces this runner can accept
- `system_metrics` – CPU, memory, disk usage
- `errors` – Array of workspace-level errors to report

### Response

- `acknowledged` – Whether heartbeat was accepted
- `next_heartbeat_due_at` – When to send next heartbeat
- `commands` – Array of assignments/actions for runner to execute

---

## Workspace Assignment

Control plane sends workspace assignment via heartbeat response or direct API:

```
"commands": [
  {
    "command_type": "start_workspace",
    "workspace_id": "ws-999",
    "timeout_seconds": 300,
    "repository": {
      "owner": "foo",
      "name": "bar",
      "url": "https://github.com/foo/bar.git"
    },
    "configuration": {
      "ref": "refs/heads/main",
      "commit_sha": "abc123def456...",
      "devcontainer_config": { ... },
      "workspace_settings": { ... }
    },
    "environment": {
      "GITHUB_TOKEN": "...",
      "QUICKSPACES_USER_ID": "..."
    }
  }
]
```

Runner executes and reports status via `/api/v1/workspaces/{id}/status_update`:

```
POST /api/v1/workspaces/ws-999/status_update
Authorization: Bearer {runner_secret}
Content-Type: application/json

{
  "runner_id": "runner-abc123",
  "state": "running",
  "connection_url": "ssh://ws-999-user@runner.internal:2222",
  "details": {
    "container_id": "abc123def456",
    "startup_time_ms": 24500,
    "memory_allocated_mb": 2048
  }
}

200 OK
{ "acknowledged": true }
```

---

## Error Reporting

Runners report workspace errors in heartbeat or via dedicated endpoint:

```
POST /api/v1/workspaces/{ws_id}/error
Authorization: Bearer {runner_secret}
Content-Type: application/json

{
  "runner_id": "runner-abc123",
  "error_code": "startup_timeout",
  "message": "Container failed to start: OOMKilled",
  "severity": "error",
  "timestamp": "2024-04-05T12:00:00Z"
}

200 OK
{ "acknowledged": true }
```

---

## Graceful Shutdown

When control plane wants to stop a workspace:

```
Direct API or via heartbeat command:

"commands": [
  {
    "command_type": "stop_workspace",
    "workspace_id": "ws-123",
    "graceful_timeout_seconds": 10,
    "reason": "user_requested"
  }
]
```

Runner gracefully shuts down workspace and reports completion.

---

## Future Enhancements

- Bidirectional streaming (gRPC)
- Workspace migration/checkpoint
- Hot reloading of runner config
- Metrics streaming
