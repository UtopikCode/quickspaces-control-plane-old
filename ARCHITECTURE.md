# Architecture Decision & Design

This document provides deeper technical context on the Quickspaces control plane architecture. It complements the high-level overview in [README.md](../README.md).

---

## Table of Contents

1. [System Model](#system-model)
2. [Data Model](#data-model)
3. [State Machine](#state-machine)
4. [API Design](#api-design)
5. [Authorization Model](#authorization-model)
6. [Runner Lifecycle](#runner-lifecycle)
7. [Workspace Lifecycle](#workspace-lifecycle)
8. [Policy Engine](#policy-engine)
9. [Observability](#observability)
10. [Deployment Topology](#deployment-topology)

---

## System Model

### Entities

```
┌──────────────┐
│     User     │  (GitHub principal; identified by GitHub user ID)
└────────┬─────┘
         │
         │ (1:N)
         │
┌────────▼────────┐
│   Workspace     │  (Execution context for a repository checkout)
└────────┬────────┘
         │
         │ (N:1)
         │
    ┌────▼─────┐
    │  Runner   │  (Compute node; registers with control plane)
    └───────────┘
```

### Key Invariants

1. **Multiple runners per workspace** – Workspaces can migrate between runners (for HA or maintenance)
2. **Single active runner per workspace** – At any time, only one runner manages the workspace
3. **Runner tags & constraints** – Runners advertise capabilities (CPU, memory, region, container runtime)
4. **GitHub as source of truth** – All authorization decisions flow through GitHub API

---

## Data Model

### User

```yaml
user_id: string             # Derived from GitHub user ID
github_username: string
github_token: string        # OAuth token; refreshed as needed
token_expires_at: timestamp
created_at: timestamp
metadata:
  preferred_region: string  # (optional) Runner scheduling hint
```

**Note:** User data is minimal. The control plane stores only GitHub identity and OAuth token state. All other user data lives in GitHub.

### Workspace

```yaml
workspace_id: string         # UUID or derived from repo+branch+user
owner_id: string             # GitHub user ID who created/owns it
repository:
  owner: string              # GitHub org/user
  name: string               # Repo name
  url: string                # GitHub HTTPS URL
configuration:
  ref: string                # Branch, tag, or commit SHA
  devcontainer_config: json  # devcontainer.json (optional)
  workspace_settings: json   # User-supplied workspace settings
desired_state: enum          # "running" | "paused" | "stopped" | "terminated"
actual_state: enum           # Runner-reported state (subset of desired)
assignment:
  runner_id: string          # Current assigned runner
  connection_url: string     # How to access (SSH, port forward, etc.)
  initial_startup: timestamp
metadata:
  created_at: timestamp
  updated_at: timestamp
  paused_at: timestamp       # When last paused (for TTL tracking)
  ttl_policy: enum           # "idle-time" | "absolute-time" | "manual"
  labels: map[string]string  # Operator-supplied labels
```

**Notes:**

- `ref` can be a commit SHA; the runner checks out and verifies it, but the control plane never resolves branches
- `devcontainer_config` is cached; runners fetch it, but control plane stores it for audit/replay
- `assignment` is always the current state; only one runner can be assigned at a time

### Runner

```yaml
runner_id: string            # UUID or DNS name
status: enum                 # "online" | "draining" | "offline"
last_heartbeat: timestamp
capacity:
  max_concurrent: int        # Max workspaces per runner
  current_count: int         # Current count (updated by runner)
tags:
  region: string             # e.g., "us-west-2"
  cost_tier: string          # e.g., "standard" | "gpu"
  container_runtime: string  # "docker" | "podman" | "k3s"
  features: list[string]     # e.g., ["gpu", "large-memory"]
tls:
  cert_fingerprint: string   # For secure runner ↔ control plane comm
  public_key: pem            # Runner's public key
metadata:
  registered_at: timestamp
  operator: string           # (optional) "self-hosted" | "quickspaces"
  region_hint: string        # (optional) Operator-supplied region
```

### Event

(For observability and audit logging)

```yaml
event_id: string             # UUID
timestamp: timestamp
event_type: enum             # "workspace.created" | "workspace.started" | "runner.heartbeat" | ...
workspace_id: string         # (if applicable)
runner_id: string            # (if applicable)
user_id: string              # (if applicable)
actor: string                # Who triggered this (user, system, runner)
details: json                # Event-specific metadata
severity: enum               # "info" | "warning" | "error"
```

---

## State Machine

### Workspace State Transitions

```
                 ┌─── paused ────┐
                 │                │
created ─► running              stopped ─► terminated
                 │                │
                 └─── draining ───┘
```

### Transition Rules

| From      | To         | Trigger                      | Requirements                     |
|-----------|------------|------------------------------|----------------------------------|
| created   | running    | `PUT /workspace/:id/start`   | Runner available; auth OK        |
| running   | paused     | User action or TTL trigger   | Graceful shutdown signal sent    |
| running   | stopped    | User action or error         | Runner cleanup + state persist   |
| running   | draining   | Runner unhealthy             | Workspace moved; old runner gone |
| paused    | running    | User action                  | Same runner or new assignment    |
| paused    | stopped    | TTL or user action           | Graceful shutdown                |
| stopped   | terminated | Retention policy reached     | Final cleanup; state archived    |

### State Reconciliation

The control plane **must** reconcile desired vs. actual state via:

1. **Periodic polling** – Query runner for actual state every N seconds
2. **Event-driven updates** – Runner sends state change events to control plane
3. **Timeout & recovery** – If runner disappears, move workspace to "draining"
4. **Convergence** – Gradually move actual → desired (e.g., pause signal)

---

## API Design

### REST API (Sketch)

#### Workspaces

```
POST   /api/v1/workspaces                   # Create workspace
GET    /api/v1/workspaces/:workspace_id     # Get workspace
PUT    /api/v1/workspaces/:workspace_id     # Update metadata
DELETE /api/v1/workspaces/:workspace_id     # Request termination

POST   /api/v1/workspaces/:workspace_id/start    # Desired state → running
POST   /api/v1/workspaces/:workspace_id/pause    # Desired state → paused
POST   /api/v1/workspaces/:workspace_id/stop     # Desired state → stopped
GET    /api/v1/workspaces/:workspace_id/events   # Event stream
```

#### Runners

```
POST   /api/v1/runners/register             # Self-register a runner
POST   /api/v1/runners/:runner_id/heartbeat  # Runner health check
GET    /api/v1/runners/:runner_id           # Get runner status
DELETE /api/v1/runners/:runner_id           # Deregister runner
```

#### Users

```
POST   /api/v1/auth/github                  # GitHub OAuth callback; exchange code for token
GET    /api/v1/auth/me                      # Get current user and token expiry
POST   /api/v1/auth/refresh                 # Refresh GitHub token
```

### gRPC Alternative

(Future consideration; REST may suffice initially)

- `WorkspaceService.Create`, `.Get`, `.List`, `.Update`, `.Delete`
- `RunnerService.Register`, `.Heartbeat`, `.GetStatus`
- `WorkspaceService.Watch` for state stream

### API Versioning

- URI-based: `/api/v1/...`, `/api/v2/...`
- Backward compatible within major version
- Deprecation warnings for N-1 major version
- Runners must declare protocol version on registration

---

## Authorization Model

### GitHub-Based Access Control

The control plane **never** stores its own ACLs. Instead:

1. User provides GitHub OAuth token
2. For each operation, control plane queries GitHub API:
   ```
   GET /user/repos?visibility=all  # Can user access this repo?
   GET /orgs/{org}/teams/{team}    # Is user in this team?
   GET /repos/{owner}/{repo}/collaborators/{username}  # Is user a collaborator?
   ```
3. Control plane caches GitHub responses (TTL: 5–15 minutes)
4. Control plane enforces:
   - Only the workspace owner can pause/stop workspace
   - Only users with repo access can create workspaces
   - Admins can override quotas

### Authorization Decision Flow

```
User requests: POST /workspaces/:id/start
    ↓
Control plane checks:
    1. Is user authenticated? (GitHub token valid)
    2. Does GitHub token have user/repo scope?
    3. Query GitHub: User has push/pull access to repo?
    4. Check local policy: User not over quota?
    5. Check runner availability
    ↓
Decision: Approve → send assignment to runner
Decision: Deny  → return 403 Forbidden
```

### Cache Invalidation

- User explicitly logs out → invalidate all tokens
- GitHub token refresh → new cache entries
- Admin invalidates user → immediate removal
- Policy changes → clear affected user cache

---

## Runner Lifecycle

### Registration

```
Runner starts up:
  ↓
Runner generates TLS cert + key (self-signed OK for POC)
  ↓
Runner calls: POST /api/v1/runners/register
  body: {
    runner_id: ...,
    capacity: { max_concurrent: 10 },
    tags: { region: "us-west-2", ... },
    tls: { cert_fingerprint: "...", public_key: "..." }
  }
  ↓
Control plane stores runner entry
  ↓
Control plane returns: { runner_secret: "...", features: [...] }
  ↓
Runner uses runner_secret for subsequent heartbeats
```

### Heartbeat Loop

Runner periodically (every 10–30 seconds):

```
POST /api/v1/runners/{runner_id}/heartbeat
  body: {
    runner_secret: "...",
    current_workspaces: {
      "ws-123": { state: "running", memory_mb: 1024, uptime_seconds: 3600 },
      ...
    },
    capacity_remaining: 5
  }
  ↓
Control plane updates runner entry:
  - Sets last_heartbeat = now
  - Updates current_count
  - Updates capacity_remaining
  - If healthcheck fails or timeout: mark runner "offline"
```

### Graceful Shutdown

```
Operator signals runner to drain (e.g., kubectl drain):
  ↓
Runner calls: PUT /api/v1/runners/{runner_id} { status: "draining" }
  ↓
Control plane marks runner as draining
  ↓
Control plane stops assigning new workspaces to this runner
  ↓
Control plane signals existing workspaces to migrate to new runner
  ↓
Once all workspaces migrated, runner can shut down
```

---

## Workspace Lifecycle

### Creation

```
User clicks "Open in Quickspaces" (VS Code extension):
  ↓
Extension collects: GitHub repo URL, branch, devcontainer config
  ↓
Extension calls: POST /api/v1/workspaces
  body: {
    repository: { owner: "foo", name: "bar" },
    configuration: { ref: "main", ... }
  }
  ↓
Control plane checks authorization (user can access repo)
  ↓
Control plane checks quota (user not over limit)
  ↓
Control plane generates workspace_id
  ↓
Control plane creates workspace entry (desired_state: "created")
  ↓
Control plane returns: { workspace_id: "...", status_url: "..." }
```

### Startup

```
User clicks "Start Workspace":
  ↓
Extension calls: POST /api/v1/workspaces/{ws_id}/start
  ↓
Control plane finds available runner (respects tags, capacity)
  ↓
Control plane updates workspace.assignment = { runner_id: ..., ... }
  ↓
Control plane updates workspace.desired_state = "running"
  ↓
Control plane sends to runner: "Start workspace {ws_id}"
  ↓
Runner starts workspace, calls: POST /workspaces/{ws_id}/status_update
  body: { state: "running", connection_url: "ssh://...", ... }
  ↓
Control plane updates workspace.actual_state = "running"
  ↓
Control plane emits event: "workspace.started"
  ↓
Extension polls and receives: connection_url
  ↓
Extension connects to workspace
```

### Pause / Stop

```
User clicks "Pause" or TTL trigger fires:
  ↓
Control plane updates workspace.desired_state = "paused" OR "stopped"
  ↓
Control plane sends signal to runner: "Pause/stop workspace {ws_id}"
  ↓
Runner gracefully shuts down workspace
  ↓
Runner calls: POST /workspaces/{ws_id}/status_update
  body: { state: "paused" or "stopped", ... }
  ↓
Control plane updates workspace.actual_state
  ↓
Control plane optionally persists workspace state (for rapid resume)
  ↓
Control plane emits event: "workspace.paused" or "workspace.stopped"
```

### Termination

```
User clicks "Delete Workspace" or retention policy fires:
  ↓
Control plane updates workspace.desired_state = "terminated"
  ↓
Control plane sends signal to runner: "Terminate workspace {ws_id}"
  ↓
Runner tears down workspace, deletes state
  ↓
Runner calls: POST /workspaces/{ws_id}/status_update
  body: { state: "terminated" }
  ↓
Control plane archives workspace and metadata
  ↓
Control plane returns workspace_id to reuse pool (after 30 days; optional)
```

---

## Policy Engine

### Quota Enforcement

```yaml
Policy:
  per_user_max_concurrent: 5
  per_org_max_concurrent: 100
  per_runner_max_concurrent: 20

When user requests workspace start:
  current_count = count(workspace where owner=user and desired_state="running")
  if current_count >= per_user_max_concurrent:
    return 429 Too Many Requests
  # Also check org quota, runner capacity, etc.
```

### TTL Policies

```yaml
idle_time_ttl: 3600s        # Auto-stop after idle for 1 hour
absolute_time_ttl: 86400s   # Auto-stop after 24 hours, regardless
retention_ttl: 2592000s     # Delete workspace state after 30 days

Applied by periodic background task:
  for each workspace:
    if desired_state == "running" and idle_for > idle_time_ttl:
      set desired_state = "stopped"
    if desired_state == "running/paused" and age > absolute_time_ttl:
      set desired_state = "terminated"
    if desired_state == "terminated" and age > retention_ttl:
      delete workspace
```

### Overrides

- Admins can extend TTLs for specific users/workspaces
- Admins can increase quotas temporarily
- Admins can override runner assignment

---

## Observability

### Event Types

| Event                    | Emitted By     | Payload                          |
|--------------------------|----------------|----------------------------------|
| workspace.created        | Control Plane  | workspace_id, user_id, repo      |
| workspace.started        | Control Plane  | workspace_id, runner_id          |
| workspace.paused         | Control Plane  | workspace_id, reason             |
| workspace.stopped        | Control Plane  | workspace_id, reason             |
| workspace.terminated     | Control Plane  | workspace_id, retention_reason   |
| runner.registered        | Control Plane  | runner_id, tags, capacity        |
| runner.heartbeat         | Runner         | runner_id, healthy, capacity     |
| runner.offline           | Control Plane  | runner_id, last_heartbeat        |
| policy.quota_exceeded    | Control Plane  | user_id, policy_name             |
| authz.denied             | Control Plane  | user_id, action, reason          |

### Metrics

- `workspaces_total` – Total created (cumulative)
- `workspaces_active` – Currently running
- `runners_online` – Number of healthy runners
- `runner_capacity_used` – % capacity across all runners
- `quota_violations` – Count of quota rejections
- `mean_startup_time_ms` – Time from request to "running"
- `mean_ttl_enforcement_latency_ms` – Time to apply TTL

### Structured Logging

Every request/operation logs:

```json
{
  "timestamp": "2024-04-05T12:34:56Z",
  "request_id": "req-abc123",
  "correlation_id": "corr-xyz789",
  "user_id": "github-user-42",
  "operation": "workspace.start",
  "workspace_id": "ws-123",
  "runner_id": "runner-456",
  "decision": "approved",
  "latency_ms": 145,
  "metadata": { ... }
}
```

---

## Deployment Topology

### Single Region, Self-Hosted

```
┌──────────────────────────────────────┐
│         Single VPC/Firewall          │
│                                      │
│   ┌──────────────────────────────┐   │
│   │  Control Plane               │   │
│   │  (Flask/Actix/etc, 1 replica)│   │
│   └────────────┬─────────────────┘   │
│                │                      │
│   ┌────────────▼─────────────────┐   │
│   │ Postgres / SQLite            │   │
│   │ (Workspace & runner state)   │   │
│   └──────────────────────────────┘   │
│                                      │
│   ┌──────────────────────────────┐   │
│   │ Runner 1, Runner 2, ...      │   │
│   │ (Same VPC)                    │   │
│   └──────────────────────────────┘   │
│                                      │
└──────────────────────────────────────┘
```

### Quickspaces Cloud, Multi-Region

```
┌──────────────────────────────────────────────────────────────┐
│                   Global Request Routing                     │
│                   (Route53, CloudFront)                      │
└───────┬──────────────────────────────────────────────────────┘
        │
┌───────▼────────────┐         ┌──────────────────┐
│  us-west-2 Region  │         │  eu-west-1 Reg.  │
│                    │         │                  │
│ ┌────────────────┐ │         │ ┌────────────┐   │
│ │ Control Plane  │ │◄────────┼─► Replica   │   │
│ │ (HA)           │ │         │ │ (standby)  │   │
│ └────────────────┘ │         │ └────────────┘   │
│ ┌────────────────┐ │         │ ┌────────────┐   │
│ │ Postgres       │ │         │ │ Postgres   │   │
│ │ (Primary)      │◄─┼─────────┼─┤ (Replica)  │   │
│ └────────────────┘ │         │ └────────────┘   │
│ ┌────────────────┐ │         │ ┌────────────┐   │
│ │ Runners        │ │         │ │ Runners    │   │
│ │ (20× instances)│ │         │ │ (15×)      │   │
│ └────────────────┘ │         │ └────────────┘   │
└────────────────────┘         └──────────────────┘
```

### Persistence & Durability

- **Workspace metadata** – Postgres (ACID transactions, replication)
- **Event stream** – Postgres table with indexed lookups, or Kafka for high-volume
- **Audit log** – Cold storage (S3, GCS) with Postgres index
- **Metrics** – Time-series DB (Prometheus, InfluxDB, CloudWatch)

---

## Future Considerations

### Multi-Control Plane Coordination

If control plane becomes a bottleneck:

- Leader election (Raft, etcd)
- Distributed task queue (for long-running operations)
- Workspace affinity (sticky runner assignments for cache locality)

### Advanced Scheduling

- User-defined runner tags + constraints
- Cost-aware scheduling (idle runners in low-cost tier)
- Bin packing vs. spread strategies

### Policy as Code

- Define policies in a DSL or Rego (OPA)
- Dynamic reloading without restart
- Audit trail of policy changes

---

## References

- OpenAPI spec: `api/workspaces.openapi.yaml` (forthcoming)
- Runner protocol: `docs/runner-protocol.md` (forthcoming)
- ADRs: `docs/adr/` (forthcoming)
