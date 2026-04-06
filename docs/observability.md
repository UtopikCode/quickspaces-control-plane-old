# Observability

The control plane emits structured events, metrics, and logs for operational visibility and debugging.

See [README.md](../README.md) for an overview of the system.

---

## Events

The control plane is an event-driven system. Key events include:

### Workspace Lifecycle Events

- `workspace.created` – New workspace created
- `workspace.started` – Workspace transitioned to running
- `workspace.paused` – Workspace transitioned to paused
- `workspace.stopped` – Workspace transitioned to stopped
- `workspace.terminated` – Workspace deleted
- `workspace.failed` – Workspace encountered error

### Runner Events

- `runner.registered` – New runner registered
- `runner.online` – Runner became healthy
- `runner.offline` – Runner lost (no heartbeat)
- `runner.draining` – Runner initiated graceful shutdown
- `runner.deregistered` – Runner removed

### Policy Events

- `policy.quota_exceeded` – User reached quota limit
- `policy.ttl_applied` – Idle/absolute TTL triggered auto-stop
- `policy.rate_limit_hit` – Rate limit enforced

### Authorization Events

- `authz.allowed` – Access decision: approved
- `authz.denied` – Access decision: denied

### System Events

- `system.startup` – Control plane started
- `system.error` – Internal error

---

## Event Format

```json
{
  "event_id": "evt-550e8400-e29b-41d4-a716-446655440000",
  "timestamp": "2024-04-05T12:00:00.000Z",
  "event_type": "workspace.started",
  "severity": "info",
  "source": "control-plane",
  "correlation_id": "corr-xyz789",
  "user_id": "github-user-42",
  "workspace_id": "ws-abc123",
  "runner_id": "runner-def456",
  "details": {
    "startup_time_ms": 24500,
    "container_id": "abc123def456",
    "connection_url": "ssh://..."
  },
  "tags": {
    "environment": "production",
    "region": "us-west-2"
  }
}
```

---

## Event Stream

Clients can subscribe to events via:

```
GET /api/v1/events?event_type=workspace.*&user_id=github-user-42

Upgrade: websocket
Connection: Upgrade
```

Or polling:

```
GET /api/v1/events?limit=100&offset=0
```

---

## Structured Logging

Every operation logs structured JSON:

```json
{
  "timestamp": "2024-04-05T12:00:00.000Z",
  "level": "info",
  "logger": "workspaces.api",
  "request_id": "req-550e8400-e29b-41d4-a716-446655440000",
  "correlation_id": "corr-xyz789",
  "user_id": "github-user-42",
  "operation": "workspace.start",
  "workspace_id": "ws-abc123",
  "status": "success",
  "duration_ms": 145,
  "details": {
    "runner_selected": "runner-def456",
    "reason": "low_load"
  }
}
```

### Log Levels

- `error` – Operation failed, requires attention
- `warn` – Degraded state, but operational
- `info` – Normal operation, key decisions
- `debug` – Development; excessive volume

---

## Metrics

Key metrics for monitoring:

### Workspace Metrics

- `workspaces_total` – Counter; total created (cumulative)
- `workspaces_current` – Gauge; currently active by state
  - `workspaces_current{state="running"}` → 15
  - `workspaces_current{state="paused"}` → 8
  - `workspaces_current{state="stopped"}` → 3
- `workspace_startup_time_ms` – Histogram; time from request to running
- `workspace_state_transitions` – Counter; state changes

### Runner Metrics

- `runners_online` – Gauge; healthy runners
- `runners_total` – Counter; total registered
- `runner_capacity_used` – Gauge; % utilized
  - `runner_capacity_used{runner_id="runner-1"}` → 0.75
- `runner_heartbeat_latency_ms` – Histogram; heartbeat response time

### Policy Metrics

- `quota_violations` – Counter; users rejected for quota
- `ttl_enforcement_count` – Counter; workspaces auto-stopped by TTL
- `rate_limit_hits` – Counter; requests rejected for rate limit

### Authorization Metrics

- `authz_decisions_total` – Counter; auth decisions (allowed/denied)
- `github_api_calls` – Counter; GitHub API requests
- `github_api_latency_ms` – Histogram; GitHub response time

### System Metrics

- `control_plane_uptime_seconds` – Gauge; runtime
- `request_latency_ms` – Histogram; API request latency
- `request_errors_total` – Counter; failed requests by error type

---

## Alerting Rules (Examples)

```yaml
rules:
  - alert: HighWorkspaceFailureRate
    expr: rate(workspace_failures_total[5m]) > 0.05
    for: 5m
    annotations:
      summary: "High workspace failure rate"

  - alert: RunnerOffline
    expr: runners_online < 1
    for: 1m
    annotations:
      summary: "All runners offline"

  - alert: ControlPlaneDown
    expr: up{job="control-plane"} == 0
    for: 1m
    annotations:
      summary: "Control plane unresponsive"

  - alert: QuotaVigorouslyEnforced
    expr: rate(quota_violations[1h]) > 10
    for: 10m
    annotations:
      summary: "Quota limits may be too strict"
```

---

## Tracing

Distributed trace correlation:

Every request gets a `correlation_id`:

```
X-Correlation-ID: corr-550e8400-e29b-41d4-a716-446655440000
```

This ID flows through:
- Control plane logs
- Events
- Runner communications
- GitHub API calls

Allows tracing a single workspace start across multiple services.

---

## Audit Logging

For compliance and security:

```json
{
  "audit_id": "aud-123",
  "timestamp": "2024-04-05T12:00:00Z",
  "actor": "github-user-42",
  "action": "workspace.delete",
  "resource": "workspace-abc123",
  "status": "success",
  "ip_address": "203.0.113.42",
  "user_agent": "vscode-extension/0.1.0",
  "details": {
    "reason": "user_requested"
  }
}
```

Audit log retention: 1 year (policy-dependent).

---

## Health Checks

```
GET /healthz

200 OK
{ "status": "healthy", "timestamp": "..." }
```

Checks:
- Database connectivity
- GitHub API reachability
- Runner heartbeat latency

---

## Debugging

Debug mode (for development):

```bash
QUICKSPACES_LOG_LEVEL=debug ./control-plane
```

Outputs:
- Verbose logging
- Request/response payloads
- Cache hits/misses
- GitHub API queries
