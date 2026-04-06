# State Machine & Workspace Lifecycle

Workspaces transition through well-defined states, managed by the control plane and reported by runners.

See [README.md](../README.md) for an overview of the system.

---

## State Diagram

```
        ┌─────────────────────────────────────────────────┐
        │                                                 │
        │                                    ┌──────────┐ │
        │                                    │ draining │ │
        │                                    └─────┬────┘ │
        │                                          │      │
   ┌────▼────────────┐         ┌──────────┐    ┌──▼────┐ │
   │     created     ├────────►│ running  ├───►│ paused├─┼─────┐
   └─────────────────┘         └─┬────────┘    └──────┘ │     │
                                 │                       │     │
                                 └──┬──────────┬─────────┘     │
                                    │          │               │
                              ┌─────▼──┐  ┌───▼──┐             │
                              │ stopped │  │error │             │
                              └─────┬──┘  └──────┘             │
                                    │                           │
                              ┌─────▼──────────────────────────▼──┐
                              │       terminated                  │
                              └────────────────────────────────────┘
```

---

## States Defined

### `created`

**Description:** Workspace exists but has not been started yet.

**Properties:**
- No runner assigned
- No actual state from runner
- User has not yet clicked "Start"

**Transitions:**
- → `running` – User clicks start, runner selected
- → `terminated` – Workspace discarded before starting

**Runner Interaction:** None

### `running`

**Description:** Workspace is actively executing on a runner.

**Properties:**
- Runner assigned and healthy
- User can connect (SSH, port forward, browser)
- Container/environment is active
- Resources are in use

**Transitions:**
- → `paused` – User clicks pause OR idle TTL fires
- → `stopped` – User clicks stop OR unhealthy runner
- → `draining` – Runner becoming unhealthy or draining
- → `error` – Unexpected error from runner

**Runner Interaction:**
- Runner continuously sends heartbeats
- Control plane monitors runner health
- Runner emits events: `workspace.started`, `workspace.failed`, etc.

### `paused`

**Description:** Workspace is suspended but state may be persisted.

**Properties:**
- Workspace not consuming active resources (ideally)
- Container/environment is paused or stopped
- State may be persisted to disk/storage
- User can resume quickly

**Transitions:**
- → `running` – User clicks resume
- → `stopped` – TTL fires OR user clicks stop
- → `error` – Resumption fails (e.g., missing state)

**Runner Interaction:**
- Runner may be detached (if using external storage for state)
- Or runner keeps state in memory (no detach)
- Depends on implementation

### `stopped`

**Description:** Workspace is fully shut down and not consuming resources.

**Properties:**
- All containers/processes terminated
- No runner assignment (may be reassigned later)
- Workspace state may be archived
- Quick restart not guaranteed (may need full rebuild)

**Transitions:**
- → `running` – User resumes workspace
- → `terminated` – Retention policy or user action

**Runner Interaction:**
- Runner has cleaned up
- No ongoing interaction
- State may be in cold storage

### `terminated`

**Description:** Workspace is deleted and no longer available.

**Properties:**
- Workspace ID may be reused after retention period
- Metadata archived (for audit)
- All resources released

**Transitions:**
- None (terminal state)

**Runner Interaction:** None

### `draining` (Transitional)

**Description:** Workspace is migrating from one runner to another, or runner is shutting down.

**Properties:**
- Current runner unhealthy or shutting down
- Workspace ownership is transitioning
- User should not be connected
- Automatic recovery in progress

**Transitions:**
- → `running` – Successfully migrated to new runner
- → `stopped` – Migration failed; workspace stopped
- → `error` – Severe error during migration

**Runner Interaction:**
- Old runner: shutdown signal sent, existing connections closed
- New runner: workspace reassigned, startup begins
- Both runners involved in transition

### `error` (Failure State)

**Description:** Workspace encountered an error that requires intervention.

**Properties:**
- Runner reported failure
- User action required to recover
- Workspace likely inaccessible

**Transitions:**
- → `stopped` – User acknowledges error, workspace cleaned up
- → `running` – User retries (if transient error)

**Runner Interaction:**
- Runner reports error details
- Control plane surfaces error to user
- User decides on recovery action

---

## Transition Logic

### `created` → `running`

**Trigger:** `POST /api/v1/workspaces/{id}/start`

**Control Plane Logic:**
1. Check user authorization (GitHub repo access)
2. Check user quota (not over concurrent limit)
3. Find available runner (matching tags, capacity)
4. Assign workspace to runner
5. Send assignment message to runner
6. Set `desired_state = "running"`

**Runner Logic:**
1. Receive workspace assignment
2. Clone/pull repository
3. Parse devcontainer.json
4. Start container
5. Initialize environment (extensions, settings, etc.)
6. Open SSH/port forward
7. Report `actual_state = "running"` to control plane

**Success:** Control plane receives `actual_state = "running"` from runner

**Failure:** Timeout after N seconds → move to `error` state

### `running` → `paused`

**Trigger:** User clicks pause, or idle-time TTL fires

**Control Plane Logic:**
1. Check if workspace is `running`
2. Set `desired_state = "paused"`
3. Send pause signal to runner
4. Wait for runner acknowledgment

**Runner Logic:**
1. Receive pause signal
2. Gracefully shut down container (SIGTERM, wait, SIGKILL if needed)
3. Optionally persist state to disk
4. Report `actual_state = "paused"` to control plane
5. Optionally release resources (keep heartbeat running)

**Success:** Control plane receives `actual_state = "paused"`

**Failure:** Timeout or runner crash → move to `error` state

### `running` → `draining`

**Trigger:** Runner becomes unhealthy or operator initiates drain

**Control Plane Logic:**
1. Detect runner unhealthy (no heartbeat for N seconds)
2. Or operator calls: `PUT /api/v1/runners/{id} { status: "draining" }`
3. Controller marks workspace as `draining`
4. Find new runner and prepare migration
5. Assign workspace to new runner

**New Runner Logic:**
1. Receive workspace assignment with migration hint
2. If shared storage available, mount and resume
3. Else, clone/pull fresh and rebuild
4. Report `actual_state = "running"` to control plane

**Success:** New runner reports `actual_state = "running"`

**Failure:** No runner available or migration timeout → move to `stopped` state

### `paused` → `running`

**Trigger:** User clicks resume

**Control Plane Logic:**
1. Check user authorization
2. Find available runner (may be same as before)
3. Assign workspace to runner
4. Set `desired_state = "running"`

**Runner Logic:**
1. If state persisted and available:
   - Restore container from checkpoint
   - Resume from paused state
2. Else:
   - Start fresh container (slow)
3. Report `actual_state = "running"`

**Success:** Control plane receives `actual_state = "running"`

### TTL-Based Transitions

**Idle-Time TTL** (e.g., 1 hour without user activity)

Periodic background task:

```
for each workspace in "running":
  if time_since_last_user_activity > idle_time_ttl:
    trigger "running" → "paused"
```

**Absolute-Time TTL** (e.g., max 24 hours regardless of activity)

```
for each workspace in "running" or "paused":
  if workspace_age > absolute_time_ttl:
    if state == "running": trigger "running" → "stopped"
    if state == "paused": trigger "paused" → "stopped"
```

**Retention TTL** (e.g., keep archived state for 30 days after termination)

```
for each workspace in "terminated":
  if time_since_termination > retention_ttl:
    delete workspace
```

---

## Error Handling

### Runner Crash During `running`

1. Control plane notices: no heartbeat for 30 seconds
2. Control plane marks workspace as `draining`
3. Control plane finds new runner
4. Control plane reassigns workspace
5. New runner starts workspace (from snapshot or fresh)
6. If successful: `draining` → `running`
7. If unsuccessful: `draining` → `stopped`

### Failed Start (in `created` → `running`)

1. Control plane sends assignment to runner
2. Runner fails to start container (e.g., image not found, device error)
3. Runner reports `{ state: "error", error_code: "...", message: "..." }`
4. Control plane transitions workspace to `error` state
5. User sees error in UI, can retry or discard

### Graceful Runner Shutdown

1. Operator signals runner: `PUT /api/v1/runners/{id} { status: "draining" }`
2. Control plane marks runner as `draining`
3. Control plane stops assigning new workspaces to runner
4. For each existing workspace on draining runner:
   - Find new runner
   - Assign to new runner
   - Wait for migration to complete
5. Once all workspaces migrated, runner can shut down

---

## Observability

Every state transition emits an event:

```json
{
  "event_type": "workspace.state_changed",
  "workspace_id": "ws-123",
  "from_state": "running",
  "to_state": "paused",
  "trigger": "user_action",
  "timestamp": "2024-04-05T12:30:00Z",
  "actor": "github-user-42"
}
```

Metrics tracked:

- `workspace_state_<state>_total` – Count of workspaces in each state
- `workspace_transition_latency_seconds` – Time to transition
- `workspace_transition_failures` – Failed transitions

---

## References

- [ARCHITECTURE.md](../ARCHITECTURE.md) – Workspace data model
- [API.md](../API.md) – HTTP endpoints for state transitions
