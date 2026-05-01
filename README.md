# Quickspaces Control Plane

The Quickspaces Control Plane is the coordination service for Quickspaces workspaces. It manages workspace metadata, authentication, authorization, runner scheduling, and audit events.

Built with **ASP.NET Core (.NET 10)** and **PostgreSQL**.

> Status: **MVP** — Proof of Concept. Actively under development.

> Debugging: supported in **GitHub Codespaces** using the `.devcontainer/` configuration.

## What this is

- ✅ A control plane for workspace metadata and lifecycle
- ✅ A coordinator for runner assignment and scheduling
- ✅ An OAuth authorization service (OAuth authorization code and token exchange flow)
- ✅ An audit event logging system
- ✅ RESTful API with OpenAPI 3.1 documentation (Scalar UI)
- ✅ Clean architecture with separated concerns (Core, Infrastructure, Api layers)

## What this is not

- ❌ Not a container runtime or execution engine
- ❌ Not a cloud infrastructure provisioner
- ❌ Not a CI/CD system
- ❌ Not a runner implementation (runners are external services)

---

## Technology Stack

| Component | Stack |
|-----------|-------|
| **Framework** | ASP.NET Core 10 (.NET 10) |
| **Database** | PostgreSQL 15+ with EF Core |
| **API Docs** | OpenAPI 3.1 (Scalar UI) |
| **Testing** | xUnit, Moq |
| **Logging** | Serilog (console + rolling files) |
| **Authentication** | OAuth authorization flow |
| **Architecture** | Clean Architecture 3-layer pattern |

---

## Quick Start

**5-minute setup:**

```bash
# Clone and navigate
git clone https://github.com/UtopikCode/quickspaces-control-plane.git
cd quickspaces-control-plane

# Start PostgreSQL (Docker)
docker-compose up -d postgres

# Build and run
dotnet build Quickspaces.ControlPlane.sln
dotnet run --project Quickspaces.ControlPlane.Api
```

API available at: **http://localhost:8080**
API Docs: **http://localhost:8080/scalar/v1**

For detailed setup, see [QUICKSTART.md](QUICKSTART.md).

---

## Documentation

| Document | Purpose |
|----------|----------|
| [QUICKSTART.md](QUICKSTART.md) | 5-minute local setup guide |
| [DEVELOPMENT.md](DEVELOPMENT.md) | Development workflow, debugging, common tasks |
| [TESTING.md](TESTING.md) | Testing strategy and test patterns |
| [API.md](API.md) | API contract and endpoint reference |
| [ARCHITECTURE.md](ARCHITECTURE.md) | System design, data model, decision rationale |
| [.instructions.md](.instructions.md) | Code generation guidelines for AI |

**Recommended reading order:**

1. This README
2. [ARCHITECTURE.md](ARCHITECTURE.md) — Understand the model
3. [QUICKSTART.md](QUICKSTART.md) — Get it running
4. [DEVELOPMENT.md](DEVELOPMENT.md) — Start developing
5. [TESTING.md](TESTING.md) — Write tests
6. [API.md](API.md) — Reference endpoints

---

## Project Structure

```
┌──────────────────────────────────────────┐
│  Quickspaces.ControlPlane.Api            │  HTTP Layer
│  (Controllers, middleware, DI)           │
└────────────────────┬─────────────────────┘
                     │
        ┌────────────┴────────────┐
        │                         │
┌───────▼────────────┐    ┌──────▼──────────┐
│ Core               │    │ Infrastructure  │  Business Logic
│ (DTOs, Interfaces) │    │ (Services, DB)  │  Data Access
└────────────────────┘    └─────────────────┘
        │                         │
        └────────────┬────────────┘
                     │
         ┌───────────▼───────────┐
         │   PostgreSQL Data     │
         │   (Workspace, User,   │
         │    Runner, AuditEvent)│
         └───────────────────────┘
```

---

## Build & Run

### Development

```bash
# Build
dotnet build Quickspaces.ControlPlane.sln

# Run
dotnet run --project Quickspaces.ControlPlane.Api

# Watch mode (auto-reload on save)
dotnet watch run --project Quickspaces.ControlPlane.Api
```

### Testing

```bash
# All tests
dotnet test Quickspaces.ControlPlane.sln

# Unit tests only
dotnet test Quickspaces.ControlPlane.Tests

# Integration tests
dotnet test Quickspaces.ControlPlane.Integration.Tests
```

### Code Quality

```bash
# Format
dotnet format Quickspaces.ControlPlane.sln

# Lint (release build with analyzers)
dotnet build Quickspaces.ControlPlane.sln --configuration Release /p:EnableNETAnalyzers=true /p:TreatWarningsAsErrors=true
```

---

## API Overview

### Health Check (Public)
```
GET /api/v1/health → {"status": "healthy"}
```

### Authentication
```
POST   /api/v1/auth/oauth/token           # Exchange OAuth token for a session token
POST   /api/v1/auth/logout                # Clear session
```

### Workspaces
```
GET    /api/v1/workspaces                 # List user's workspaces
POST   /api/v1/workspaces                 # Create workspace
GET    /api/v1/workspaces/{id}            # Get workspace
PUT    /api/v1/workspaces/{id}            # Update workspace
DELETE /api/v1/workspaces/{id}            # Delete workspace
```

### Runners
```
POST   /api/v1/runners/register           # Register runner
GET    /api/v1/runners/{id}               # Get runner status
POST   /api/v1/runners/{id}/heartbeat     # Heartbeat
DELETE /api/v1/runners/{id}               # Unregister
```

### Audit Events
```
GET    /api/v1/events                     # List events
GET    /api/v1/events/{id}                # Get event
```

**Full interactive API docs:** http://localhost:8080/scalar/v1 (when running)

For detailed spec, see [API.md](API.md).

---

## Key Files

- `src/Quickspaces.ControlPlane.Api/Program.cs` — DI setup, middleware, configuration
- `src/Quickspaces.ControlPlane.Infrastructure/Data/ControlPlaneDbContext.cs` — EF Core DbContext
- `src/Quickspaces.ControlPlane.Infrastructure/Models/` — Domain entities
- `Quickspaces.ControlPlane.sln` — Solution file (all projects)

---

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) and [.instructions.md](.instructions.md) for contribution guidelines and code generation standards.

---

## Notes for Contributors and AI

- This repository contains **only** the control plane implementation
- All documentation is kept **local and minimal** — operational docs are external
- Code generation should follow [.instructions.md](.instructions.md)
- Architecture decisions are documented in [ARCHITECTURE.md](ARCHITECTURE.md)
- Tests are mandatory for all new code (see [TESTING.md](TESTING.md))
