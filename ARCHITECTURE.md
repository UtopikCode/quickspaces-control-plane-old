# Architecture Decision & Design

This document provides technical context on the Quickspaces Control Plane architecture, implemented in **ASP.NET Core (.NET 10)** with **PostgreSQL**.

See [README.md](../README.md) for an overview of the system.

---

## Table of Contents

1. [Layered Architecture](#layered-architecture)
2. [System Model](#system-model)
3. [Data Model](#data-model)
4. [API Design](#api-design)
5. [Authentication & Authorization](#authentication--authorization)
6. [State Machine](#state-machine)
7. [Key Implementation Details](#key-implementation-details)
8. [Database Schema](#database-schema)

---

## Layered Architecture

The codebase follows **Clean Architecture** with three layers:

```
┌─────────────────────────────────────┐
│  Api Layer (HTTP/Controllers)       │  Presentation
│  - Controllers (5 endpoints)        │  - Routes requests
│  - Middleware & DI                  │  - Returns HTTP responses
└──────────────────┬──────────────────┘
                   │ depends on
                   ▼
┌─────────────────────────────────────┐
│  Core Layer (DTOs & Interfaces)     │  Contracts
│  - Service interfaces               │  - No implementation
│  - Data transfer objects (DTOs)     │  - Pure contracts
│  - No external dependencies         │
└──────────────────┬──────────────────┘
                   │
                   │ implemented by
                   ▼
┌─────────────────────────────────────┐
│  Infrastructure Layer               │  Implementation
│  - Service implementations          │  - Business logic
│  - EF Core DbContext                │  - Data access
│  - Domain models/entities           │  - Database queries
└──────────────────┬──────────────────┘
                   │
                   ▼
        ┌─────────────────────┐
        │   PostgreSQL DB     │  Persistence
        │  - Tables, indexes  │
        │  - Constraints      │
        └─────────────────────┘
```

### Dependency Rules

- **Api** may reference Core and Infrastructure
- **Infrastructure** may reference Core (NOT Api)
- **Core** references NOTHING (no external dependencies)
- Dependencies always point INWARD

### Project Organization

| Project | Purpose | Contents | Dependencies |
|---------|---------|----------|-----------------|
| **Core** | Contracts layer | Interfaces, DTOs, enums | None |
| **Infrastructure** | Implementation layer | Service implementations, EF Core, domain models | Core, EF Core, Serilog |
| **Api** | HTTP layer | Controllers, middleware, Program.cs | Core, Infrastructure, ASP.NET |
| **Tests** | Unit tests | Service & controller tests | Core, Infrastructure, xUnit, Moq |
| **Integration.Tests** | Integration tests | DB + service tests | Infrastructure, xUnit |

---

## System Model

### Core Entities

```
┌──────────────┐
│     User     │  (GitHub authenticated principal)
└────────┬─────┘
         │
         │ owns (1:N)
         │
┌────────▼────────┐
│   Workspace     │  (Execution context for a repository)
└────────┬────────┘
         │
         │ assigned to (N:1)
         │
    ┌────▼─────┐
    │  Runner   │  (Compute node executing workspaces)
    └───────────┘
    
┌──────────────────┐
│   AuditEvent     │  (User action log)
└──────────────────┘
```

### Key Invariants

1. **Multiple runners per workspace** — Workspaces can migrate between runners
2. **Single active runner per workspace** — Only one runner can execute it at a time
3. **Runner tags** — Runners advertise capabilities (CPU, memory, region, container runtime)
4. **GitHub as source of truth** — All authorization flows through GitHub App installation authentication
5. **Audit trail** — All user actions logged to AuditEvent table

---

## Data Model

### User

```csharp
public class User
{
    public string UserId { get; set; }           // GitHub user ID
    public string GithubUsername { get; set; }   // @octocat
    public string Email { get; set; }            // user@example.com
    public string GithubToken { get; set; }      // OAuth token (encrypted at rest)
    public DateTime TokenExpiresAt { get; set; } // Token expiry
    public DateTime CreatedAt { get; set; }
}
```

### Workspace

```csharp
public class Workspace
{
    public string WorkspaceId { get; set; }              // UUID
    public string OwnerId { get; set; }                  // User.UserId (FK)
    public string RepositoryUrl { get; set; }            // https://github.com/owner/repo
    public string RepositoryRef { get; set; }            // Branch, tag, or commit SHA
    public string? AssignedRunnerId { get; set; }        // Current runner (FK)
    public Dictionary<string, string>? Configuration {get; set;} // devcontainer config
    public string State { get; set; }                     // pending|running|stopped|error
    public DateTime CreatedAt { get; set; }
    public DateTime? DeletedAt { get; set; }
}
```

### Runner

```csharp
public class Runner
{
    public string RunnerId { get; set; }      // UUID
    public string Name { get; set; }          // user-friendly name
    public string Version { get; set; }       // Runner version
    public int Capacity { get; set; }         // Max concurrent workspaces
    public List<string>? Tags { get; set; }   // docker, linux, x86_64
    public string Status { get; set; }        // registered|online|offline
    public DateTime RegisteredAt { get; set; }
    public DateTime? LastHeartbeat { get; set; }
}
```

### AuditEvent

```csharp
public class AuditEvent
{
    public string EventId { get; set; }       // UUID
    public string UserId { get; set; }        // User.UserId (FK)
    public string Action { get; set; }        // workspace.created, workspace.deleted
    public string ResourceId { get; set; }    // Workspace/Runner ID
    public string ResourceType { get; set; }  // workspace|runner|user
    public DateTime Timestamp { get; set; }
    public string? IpAddress { get; set; }
    public Dictionary<string, object>? Metadata { get; set; }
}
```

---

## API Design

### Endpoint Categories

```
Health:          GET  /api/v1/health                    # Public, no auth
Auth:            POST /api/v1/auth/github-app/token  # GitHub App installation token exchange
                 POST /api/v1/auth/logout             # Clear session
Workspaces:      GET  /api/v1/workspaces                 # List
                 POST /api/v1/workspaces                 # Create
                 GET  /api/v1/workspaces/{id}            # Get
                 PUT  /api/v1/workspaces/{id}            # Update
                 DELETE /api/v1/workspaces/{id}          # Delete
Runners:         POST /api/v1/runners/register           # Register
                 GET  /api/v1/runners/{id}               # Get
                 POST /api/v1/runners/{id}/heartbeat    # Heartbeat
                 DELETE /api/v1/runners/{id}             # Unregister
Audit Events:    GET  /api/v1/events                     # List
                 GET  /api/v1/events/{id}                # Get
```

### Response Format

All `2xx` responses return DTOs (data transfer objects) defined in `Core/Dtos/`:

```json
200 OK
{
  "workspaceId": "ws-abc123",
  "ownerId": "github-12345",
  "repositoryUrl": "https://github.com/doomemacs/doom",
  "state": "running",
  "createdAt": "2026-04-12T16:30:00Z"
}
```

All errors return:

```json
400 Bad Request
{
  "error": "BadRequest",
  "message": "Invalid workspace ID",
  "traceId": "0HN12345ABCDE"
}
```

---

## Authentication & Authorization

### GitHub App Installation Flow

1. **Client submits installation ID** → `POST /api/v1/auth/github-app/token`
2. **Backend creates GitHub App JWT** → signs with app private key
3. **Backend requests installation access token** → GitHub API
4. **Session token created** → JWT returned to client
5. **Authorization header required** → `Authorization: Bearer <jwt_token>`

### Token Validation

Every request checks:
- Token exists (401 if missing)
- Token not expired (refresh if needed)
- User still exists in database (403 if deleted)
- GitHub scope valid (`user:email`, `repo`)

### Control Plane → Runner Trust Model

- The Control Plane is the only authenticated client of the Runner API.
- User authentication and authorization end at the Control Plane.
- User OAuth tokens are never forwarded to the Runner.
- The Runner never knows about users, accounts, or permissions.
- The Runner authenticates only the Control Plane using service-to-service authentication.
- Accepted runner authentication mechanisms:
  - mTLS (client certificate presented by the Control Plane)
  - Cloud-native service identity (workload identity)
  - Static service token (acceptable for early v1 only)
- Runner authorization is intentionally minimal:
  - If the request is from a trusted Control Plane, execute the lifecycle command.
  - If not, reject the request.
- The Runner does not re-evaluate user intent, permissions, or workspace access rights.
- The Runner should not call back into the Control Plane.

### Implementation

Authentication middleware added in `Api/Program.cs`:
- Runs on every request
- Injects `User` context into controllers
- Short-circuits on 401/403 responses

---

## State Machine

### Workspace State Model

The control plane maintains two separate concerns:
- `DesiredState` is the explicit intent from the control plane: `running`, `stopped`, or `deleted`
- `ActualState` is the runtime status reported by the Runner/adapter: `unknown`, `starting`, `running`, `stopping`, `stopped`, or `error`

State transitions are edge-triggered and always initiated by explicit lifecycle commands.
There is no automatic polling, retry loop, or background reconciliation.

Transitions via explicit API calls:
- `POST /api/v1/workspaces/{id}/start` → sets `DesiredState=running`, then invokes the Runner
- `POST /api/v1/workspaces/{id}/stop` → sets `DesiredState=stopped`, then invokes the Runner
- `POST /api/v1/workspaces/{id}/reconcile` → explicitly queries current runtime status from the Runner

### Failure Representation

Execution failures are represented explicitly by the Runner or adapter and preserved by the control plane:
- Runner rejection: lifecycle requests may be declined by the Runner and surfaced as `ActualState=error` plus error metadata
- Partial execution: an execution may enter `transitioning` while still reporting diagnostic error details; the control plane records the failure state without interpreting or retrying it
- Infrastructure failure: runtime or provider failures are surfaced by the Runner/adapter as error details; the control plane stores these details and does not perform automatic recovery

The control plane does not perform retries, polling, automatic healing, or adapter selection.

### Runner States

```
┌────────────┐
│ registered │  (initial state after /register)
└─────┬──────┘
      │ (heartbeat received)
      ▼
┌────────────┐
│ online     │  (actively sending heartbeats)
└─────┬──────┘
      │ (heartbeat timeout > 5 min)
      ▼
┌────────────┐
│ offline    │  (no recent heartbeat)
└────────────┘
```

---

## Key Implementation Details

### Service Layer Pattern

Each service follows the same structure:

```csharp
public interface IWorkspaceService  // Core/Services/
{
    Task<WorkspaceDto> CreateAsync(CreateWorkspaceDto dto);
    Task<WorkspaceDto> GetAsync(string workspaceId);
}

public class WorkspaceService : IWorkspaceService  // Infrastructure/Services/
{
    private readonly ControlPlaneDbContext _context;
    private readonly ILogger<WorkspaceService> _logger;
    
    public async Task<WorkspaceDto> CreateAsync(CreateWorkspaceDto dto)
    {
        // 1. Validate input
        // 2. Create domain entity
        // 3. Persist to database
        // 4. Log action
        // 5. Return DTO
    }
}
```

### Async/Await Everywhere

All I/O operations are async:
- Database queries: `await _context.Workspaces.FirstOrDefaultAsync(...)`
- HTTP calls: `await _httpClient.PostAsync(...)`
- Library calls: Always `ConfigureAwait(false)` in services

### Logging

Structured logging via Serilog:
```csharp
_logger.LogInformation("Workspace created: {WorkspaceId}, Owner: {OwnerId}", 
    workspace.WorkspaceId, workspace.OwnerId);
```

Logs written to:
- Console (real-time development)
- Rolling files in `logs/` directory (production audit trail)

### Error Handling

- Catch infrastructure exceptions → wrap with context → log → rethrow or return error DTO
- Controllers return appropriate HTTP status codes (400, 404, 500)
- All errors include trace ID for debugging

---

## Database Schema

Managed by EF Core with automatic migrations. Key tables:

```sql
-- Users (GitHub principals)
CREATE TABLE users (
  user_id VARCHAR PRIMARY KEY,
  github_username VARCHAR NOT NULL,
  email VARCHAR,
  github_token VARCHAR NOT NULL,  -- encrypted
  token_expires_at TIMESTAMP,
  created_at TIMESTAMP NOT NULL
);

-- Workspaces
CREATE TABLE workspaces (
  workspace_id UUID PRIMARY KEY,
  owner_id VARCHAR NOT NULL,  -- FK users.user_id
  repository_url VARCHAR NOT NULL,
  repository_ref VARCHAR NOT NULL,
  assigned_runner_id UUID,  -- FK runners.runner_id
  configuration JSONB,
  state VARCHAR NOT NULL,  -- pending|running|stopped|error
  created_at TIMESTAMP NOT NULL,
  deleted_at TIMESTAMP
);

-- Runners
CREATE TABLE runners (
  runner_id UUID PRIMARY KEY,
  name VARCHAR NOT NULL,
  version VARCHAR NOT NULL,
  capacity INT NOT NULL,
  tags TEXT[],  -- ['docker', 'linux', 'x86_64']
  status VARCHAR NOT NULL,  -- registered|online|offline
  registered_at TIMESTAMP NOT NULL,
  last_heartbeat TIMESTAMP
);

-- Audit Events
CREATE TABLE audit_events (
  event_id UUID PRIMARY KEY,
  user_id VARCHAR NOT NULL,  -- FK users.user_id
  action VARCHAR NOT NULL,  -- 'workspace.created'
  resource_id VARCHAR NOT NULL,
  resource_type VARCHAR NOT NULL,  -- 'workspace'
  timestamp TIMESTAMP NOT NULL,
  ip_address VARCHAR,
  metadata JSONB
);
```

### Indexes

```sql
-- Common query patterns
CREATE INDEX idx_workspaces_owner_id ON workspaces(owner_id);
CREATE INDEX idx_workspaces_assigned_runner_id ON workspaces(assigned_runner_id);
CREATE INDEX idx_audit_events_user_id ON audit_events(user_id);
CREATE INDEX idx_audit_events_resource_id ON audit_events(resource_id);
```
