# Quickspaces Control Plane

**The open-source coordination layer for Quickspaces workspaces.**

Quickspaces is a GitHub- and VS Code-native alternative to GitHub Codespaces. This repository contains the open-source control plane: the thin, boring, stable coordination service that manages workspace metadata, state, policy, and runner scheduling.

**Status:** Early-stage, production-oriented. Core APIs and state models are stabilizing.

## Documentation Index

### Getting Started
- **[QUICKSTART.md](QUICKSTART.md)** - 5-minute local setup guide
- **[DEVELOPMENT.md](DEVELOPMENT.md)** - Development environment setup
- **[TESTING.md](TESTING.md)** - Testing practices and guidelines

### Architecture & Design
- **[ARCHITECTURE.md](ARCHITECTURE.md)** - Technical design and data models
- **[API.md](API.md)** - REST API contracts and examples
- **[docs/state-machine.md](docs/state-machine.md)** - Workspace lifecycle and transitions
- **[docs/runner-protocol.md](docs/runner-protocol.md)** - Runner ↔ control plane communication

### Authentication & Authorization
- **[docs/authorization.md](docs/authorization.md)** - GitHub-based access control
- **[docs/MULTI_PROVIDER_AUTH.md](docs/MULTI_PROVIDER_AUTH.md)** - Multi-provider authentication system

### Operations & Deployment
- **[docs/deployment-self-hosted.md](docs/deployment-self-hosted.md)** - Self-hosted deployment guide
- **[docs/observability.md](docs/observability.md)** - Events, metrics, and logging

### Contributing
- **[CONTRIBUTING.md](CONTRIBUTING.md)** - Contribution guidelines and workflow
- **[CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)** - Community standards

### Additional Resources
- **[docs/adr/](docs/adr/)** - Architecture Decision Records
- **[docs/impl/](docs/impl/)** - Implementation details and change summaries
- **[LICENSE](LICENSE)** - Apache License 2.0

---

## What is the Control Plane?

The Quickspaces control plane is a **coordination service**, not an execution service. It is responsible for:

- **Identity & Authentication** – Verifying GitHub OAuth tokens and managing user sessions
- **Authorization** – Enforcing GitHub repository and organization access control
- **Workspace Metadata** – Storing and serving workspace configuration, status, and lifecycle state
- **Desired vs. Actual State** – Tracking workspace intent and runner acknowledgment
- **Runner Registration & Scheduling** – Registering runners and assigning workspaces to them
- **Policy Enforcement** – Quotas, time-to-live, concurrency limits
- **Observability Hooks** – Events, audit logs, and metrics emission

### What It Does NOT Do

The control plane **never**:

- Executes user code directly
- Runs Docker containers or orchestrates Docker
- Handles docker-compose, Dockerfiles, or container image operations
- Provisions cloud infrastructure (VMs, networks, storage)
- Runs CI/CD pipelines
- Performs Kubernetes orchestration or cluster management
- Renders UI or serves web frontends

These responsibilities belong to **runners** (which execute against user infrastructure) or external **managed services** (which handle infrastructure provisioning).

---

## Architecture Overview

```
┌─────────────────────────────────────────────────────────────────┐
│                   VS Code Extension (User)                      │
│                  (quickspaces-vscode)                           │
└────────────────────────────┬────────────────────────────────────┘
                             │
                    ┌────────▼────────┐
                    │                 │
                    │   GitHub OAuth  │
                    │   (Identity)    │
                    └────────┬────────┘
                             │
         ┌───────────────────▼───────────────────┐
         │                                       │
         │   Quickspaces Control Plane           │
         │   ┌─────────────────────────────────┐ │
         │   │ • Workspace metadata            │ │
         │   │ • State machine                 │ │
         │   │ • Runner scheduling             │ │
         │   │ • Policy enforcement            │ │
         │   │ • Audit & observability         │ │
         │   └─────────────────────────────────┘ │
         └───────────┬──────────┬────────────────┘
                     │          │
        ┌────────────▼─┐   ┌────▼──────────────┐
        │              │   │                   │
        │  GitHub API  │   │   Runner(s)       │
        │  (Authz)     │   │  (Execution)      │
        │              │   │                   │
        └──────────────┘   └───────────────────┘
```

### How It Fits Together

1. **User** opens VS Code or visits a Quickspaces portal
2. **Extension** authenticates via GitHub OAuth
3. **Control Plane** verifies identity and authorizes access to repositories
4. **Control Plane** creates or resumes workspace metadata/state
5. **Control Plane** assigns workspace to an available runner
6. **Runner** receives assignment and executes workspace startup
7. **Runner** reports status back to control plane
8. **Control Plane** emits events and metrics for observability

**Key principle:** The control plane *coordinates* intent and state. It does not execute anything.

---

## Setup & Configuration

### Prerequisites

- Go 1.21+ (for building the control plane)
- PostgreSQL or SQLite (for metadata storage)
- A GitHub account with repository access

### 1. Create a GitHub App

Quickspaces uses **GitHub Apps** for modern, secure authentication and repository access. This eliminates the need for broad OAuth scopes and manual organization grants.

1. Go to [GitHub App Settings](https://github.com/settings/apps) (or org settings if creating for an organization).
2. Click **"New GitHub App"**.
3. Fill in the form:
   - **GitHub App name**: `Quickspaces` (or your preferred name)
   - **Homepage URL**: `http://localhost:8080` (or your deployment URL)
   - **Description**: `Control plane for Quickspaces workspaces`
   - **Callback URL**: `http://localhost:8080/api/v1/auth/github/callback`
4. **Permissions** (expand the section):
   - **Repository permissions**:
     - `Contents`: **Read & write** (to clone and manage code)
     - `Metadata`: **Read-only** (required for repo info)
     - `Administration`: **Read-only** (for repo settings)
   - **Organization permissions**:
     - `Members`: **Read-only** (to verify org membership)
5. **Where can this GitHub App be installed?**: Select **"Any account"** for broader access.
6. Click **"Create GitHub App"**.

### 2. Generate Private Key & Client Credentials

After creation:

1. **App ID**: Note the "App ID" (e.g., `123456`).
2. **Private Key**: Click **"Generate a private key"**. Download the `.pem` file and keep it secure.
3. **Client ID**: Copy the "Client ID" (starts with `Iv1.`).
4. **Client Secret**: Click **"Generate a new client secret"**. Copy the secret (shown only once).

### 3. Configure Environment Variables

Create a `.env` file in the project root:

```bash
# Database
DATABASE_DSN=postgres://user:password@localhost:5432/quickspaces?sslmode=disable

# GitHub App Configuration
GITHUB_APP_ID=your_app_id_here
GITHUB_APP_PRIVATE_KEY="-----BEGIN RSA PRIVATE KEY-----\nYour private key content here\n-----END RSA PRIVATE KEY-----"
GITHUB_WEBHOOK_SECRET=your_webhook_secret  # Optional, for real-time events

# GitHub OAuth for User Identity
GITHUB_CLIENT_ID=Iv1.your_client_id
GITHUB_CLIENT_SECRET=your_client_secret
GITHUB_REDIRECT_URL=http://localhost:8080/api/v1/auth/github/callback

# Server
PORT=8080
DEBUG=true
```

### 4. Install the GitHub App

For each organization or personal account you want to use:

1. Go to `https://github.com/apps/YOUR_APP_NAME/installations/new`
2. Select repositories or grant access to all repositories.
3. Click **"Install"**.

This step replaces the manual "Grant" button in the old OAuth flow.

### 5. Build & Run

```bash
# Install dependencies
go mod download

# Run database migrations
go run ./cmd/control-plane -migrate

# Start the server
go run ./cmd/control-plane
```

The control plane will be available at `http://localhost:8080`.

### Troubleshooting

- **"Repository not found"**: Ensure the GitHub App is installed on the organization owning the repository.
- **Authentication errors**: Verify Client ID, Secret, and Redirect URL match the GitHub App settings.
- **Permission denied**: Check that the App has the required permissions and is installed on the target account/org.

---

## Core Responsibilities

### 1. Identity & Authentication

- Accept GitHub OAuth tokens from VS Code extension
- Validate token scopes and expiry
- Maintain user session or bearer token state
- Support token refresh
- No password management; GitHub is the source of truth

### 2. Authorization

- Query GitHub API to determine repository access  (per user, org, team)
- Enforce GitHub permissions model for workspaces and operations
- Support both personal and organizational repositories
- Transparently respect GitHub membership and access changes

### 3. Workspace Metadata & Lifecycle

Store and expose:

- **Workspace ID** – Unique identifier (UUID or derived from git ref)
- **Repository** – GitHub owner, repo name, ref (branch/tag/commit)
- **Configuration** – devcontainer.json, workspace settings
- **Desired State** – "running", "paused", "stopped", "terminated"
- **Actual State** – Runner acknowledgment of current state
- **Runtime Info** – Runner ID, connection URL, startup timestamp
- **Metadata** – Owner, created/updated times, labels

### 4. Desired vs. Actual State

- **Desired State** is what the user (or policy) wants: workspace alive, paused, or dead
- **Actual State** is what runner(s) report: the workspace is alive, paused, or exited
- Control plane reconciles differences and drives state transitions
- Support graceful handling of late/lost runner reports

### 5. Runner Registration & Scheduling

- Runners register themselves with the control plane (self-hosted or managed)
- Control plane tracks runner capacity, tags, and availability
- When a user requests a workspace, control plane selects an appropriate runner
- Control plane sends workspace assignment to runner
- Runner acknowledges and begins execution

### 6. Policy Enforcement

- **Quotas** – Limit max concurrent workspaces per user or org
- **Time-to-Live (TTL)** – Auto-stop or delete idle/aged workspaces
- **Concurrency** – Prevent conflicting operations (e.g., simultaneous resumes)
- **Rate Limiting** – Prevent abuse of workspace creation/termination
- Support for per-runner caps and per-user caps

### 7. Observability & Events

- **Event Stream** – Workspace lifecycle events (created, started, stopped, deleted)
- **Audit Log** – Who did what, when, and from where
- **Metrics** – Gauge/counter metrics for operational dashboards
- **Structured Logging** – Correlation IDs, request paths, decision rationale
- No internal UI; metrics are meant for external systems (Prometheus, DataDog, etc.)

---

## Relationship with Other Quickspaces Components

### `quickspaces-runner`

- Companion open-source repository
- Runs on user infrastructure (or Quickspaces-managed infrastructure)
- Executes workspace startup, container management, and lifecycle
- Reports status to control plane
- Handles Docker, networking, and user SSH/browser connections
- Can be self-hosted (free) or provided by Quickspaces (paid)

### `quickspaces-vscode`

- VS Code extension (open-source)
- Initiates workspaces by calling control plane APIs
- Manages local caching and quick-connect
- Handles extension authentication with GitHub

### Protocol & Spec Repositories

- Control plane ↔ runner protocol (defined in spec repo)
- Control plane ↔ client API (OpenAPI/gRPC definitions)
- Version compatibility: runners must match control plane API versions

### Quickspaces Cloud Infrastructure (Proprietary)

- Hosts the managed "Quickspaces Cloud" offering
- Runs this control plane with high availability
- Manages a fleet of owned runners
- Handles billing, subscriptions, and SaaS logistics
- **This control plane code is identical for self-hosted and cloud users**
- The cloud offering does not rely on proprietary control-plane code

---

## Self-Hosted vs. Quickspaces Cloud

### Key Principle

**This control plane repository is the same for both self-hosted deployments and the hosted Quickspaces Cloud offering.**

### Self-Hosted

- Deploy this control plane on your infrastructure
- Register your own runners (e.g., on your Kubernetes cluster, VMs, or home server)
- Users authenticate via your GitHub OAuth app
- You control all data; no external phone-home
- Fully free and open-source

### Quickspaces Cloud (Managed/Paid)

- Quickspaces operates this control plane for you
- Quickspaces manages runners and infrastructure
- You authenticate via GitHub (Quickspaces-hosted OAuth app)
- Users are billed based on runner hours or other metrics
- **Monetization happens at the runner/infrastructure layer, not here**
- The control plane code is identical; differentiation is operational

---

## Design Principles

### 1. Thin & Boring

The control plane should do one thing well: coordinate state and enforce policy. It is not a platform; it is a coordination layer. Boring is good.

### 2. Auditable & Open

All coordination logic is in this open-source repository. No proprietary decision-making or closed-source critical path. This builds trust and enables self-hosting.

### 3. Cloud-Agnostic

The control plane knows nothing about AWS, GCP, Azure, Kubernetes, or any specific infrastructure. It is agnostic to where runners execute.

### 4. Runner-Agnostic

The control plane does not mandate a specific runner implementation. A runner is simply something that registers and accepts workspace assignments.

### 5. Execution-Agnostic

The control plane does not care if a runner uses Docker, Podman, VMs, physical servers, or Kubernetes. That is the runner's concern.

### 6. Security by Design

- No user code or secrets pass through the control plane
- GitHub OAuth is the only auth mechanism; no password databases
- All external operations (runner commands, cloud APIs) happen in runners/managed services
- Audit logs are comprehensive for compliance
- Minimal network surface area

### 7. Cost-Efficient

- Control plane has minimal resource footprint (CPU, memory, bandwidth)
- Scaling is primarily via runners; control plane scales linearly
- Support for dynamic runner registration/deregistration
- Enable both self-hosted (free) and managed (paid) deployment models

---

## Early-Stage Status

This repository represents the **architectural vision and initial scaffolding** for the Quickspaces control plane. 

**Current maturity:**

- ✅ Architecture and design are stable
- ✅ API contracts are being crystallized
- ⏳ State models and persistence strategies are under design review
- ⏳ Runner scheduling and policy engine are in active development
- ⏳ Implementation and deployment guides are forthcoming

**What to expect:**

- Core APIs and data models will stabilize over the next releases
- Breaking changes may occur in pre-1.0 releases
- Architectural discussions and ADRs (Architecture Decision Records) are welcome and expected
- Contributions are encouraged once initial scaffolding is complete

---

## Repository Structure

```
quickspaces-control-plane/
├── README.md                    # This file
├── ARCHITECTURE.md              # Detailed technical design
├── CONTRIBUTING.md              # Contribution guidelines
├── API.md                        # API contract & protocol
├── docs/
│   ├── state-machine.md         # Workspace state transitions
│   ├── runner-protocol.md       # Runner ↔ Control plane communication
│   ├── authorization.md         # GitHub-based access control
│   └── observability.md         # Events, metrics, logging
├── api/                         # OpenAPI/gRPC definitions
│   ├── workspaces.proto         # (if using gRPC)
│   └── workspaces.openapi.yaml  # (if using REST)
├── src/                         # Implementation (language TBD)
│   ├── api/                     # HTTP/gRPC server
│   ├── state/                   # State machine & persistence
│   ├── authz/                   # Authorization logic
│   ├── runner/                  # Runner management
│   └── observability/           # Events, metrics, logging
├── tests/                       # Test suites
├── deploy/                      # Deployment configs (Docker, K8s, etc.)
├── go.mod / package.json        # Dependency management (TBD)
└── Makefile / justfile          # Build & dev tasks
```

---

## Philosophy: Why This Repository Is Open

### Coordination Logic Must Be Auditable

The control plane makes critical decisions about:

- Which users can access which repositories
- How workspaces are scheduled and assigned
- What policies are enforced

Keeping this logic **closed-source** would create:

- **Distrust** – Users cannot verify fairness or correctness of authorization
- **Lock-in** – Self-hosted deployments would only have binary builds
- **Stagnation** – Community cannot contribute improvements or fixes

### Open Source Enables Self-Hosting

For Quickspaces to be a true alternative to GitHub Codespaces, it must support **self-hosting**. This means:

- The control plane code is public and auditable
- Organizations can deploy and operate it themselves
- Community contributions strengthen the product for everyone

### Monetization Is Elsewhere

Quickspaces' business model does not depend on keeping the control plane closed:

- Monetization happens at the runner and infrastructure layer
- Quickspaces Cloud adds value through managed runners, SaaS logistics, and support
- Self-hosted users are free but receive the same stable, auditable control plane
- This builds goodwill and a strong community

### Why This Matters

A closed-source control plane would convert this from **"an open-source alternative to Codespaces"** into **"a proprietary platform with some open-source components."** That does not align with our values or vision.

---

## Contributing

Quickspaces is a collaborative project. We welcome contributions, but we are intentional about the direction.

### Before You Contribute

1. **Read the architecture** – See [ARCHITECTURE.md](ARCHITECTURE.md)
2. **Check open issues & discussions** – Another contributor may be working on this
3. **Start a discussion for major changes** – Open an ADR (Architecture Decision Record) or GitHub discussion
4. **Lightweight for small fixes** – Typos, docs, small bugs → straight to PR

### Types of Contributions

- **Architecture discussions** – Challenge assumptions, propose improvements
- **ADRs (Architecture Decision Records)** – Formalize important design decisions
- **API design** – Shape the control plane ↔ runner protocol
- **Implementation** – Build out features, tests, and docs
- **Operations** – Deployment guides, monitoring, scaling strategies
- **Documentation** – Clarify designs, add examples

### ADRs (Architecture Decision Records)

For significant architectural decisions:

1. Create a GitHub discussion or issue
2. Draft an ADR in `docs/adr/` ([ADR template](docs/adr/template.md))
3. Solicit feedback from core maintainers and community
4. Merge the ADR before implementing

This keeps the repository's direction clear and decisions traceable.

### Code Quality Standards

When code is written, expect:

- Clear, idiomatic code
- Comprehensive tests (unit, integration, end-to-end)
- Structured logging and observability
- No "magic" – decisions should be clear or documented
- API contracts in OpenAPI/gRPC

---

## Getting Started

### For Developers

```bash
# Clone the repository
git clone https://github.com/UtopikCode/quickspaces-control-plane.git
cd quickspaces-control-plane

# See CONTRIBUTING.md and ARCHITECTURE.md for next steps
```

### For Self-Hosting

Once the control plane is functional:

1. Deploy the control plane to your infrastructure
2. Configure it with your GitHub OAuth app
3. Register runners using the runner protocol
4. Point the VS Code extension at your control plane API

See `deploy/` for deployment examples.

---

## Roadmap (High-Level)

**Phase 1 (Now):** Architectural foundation, API design, scaffolding ✅

**Phase 2 (Next):**
- Core state machine and persistence
- GitHub OAuth integration
- Runner registration and scheduling
- Initial implementation

**Phase 3:**
- Production-grade observability
- Multi-tenant policies and quotas
- Performance optimization
- Deployment guides

**Phase 4:**
- Ecosystem integrations
- Advanced scheduling strategies
- Enterprise features (audit, compliance)

---

## Support & Community

- **GitHub Issues** – Bug reports and feature requests
- **GitHub Discussions** – Design questions and architectural debates
- **GitHub Wiki** (coming soon) – Operational runbooks and FAQs

---

## License

This project is licensed under the [Apache License 2.0](LICENSE).

---

## Questions?

Start a GitHub discussion or open an issue. Architectural questions are encouraged.

**Remember:** The goal of this repository is to be a thin, auditable, boring coordination layer for Quickspaces. Every feature should pass the test: "Does this belong in the control plane, or in a runner?"