# Quickspaces Control Plane

The Quickspaces Control Plane is the coordination service for Quickspaces workspaces.
It manages workspace metadata, authentication, authorization, runner scheduling, and policy.

> Status: Proof of Concept (POC). This repo contains the current minimal developer-facing implementation only.

## What this is

- A control plane for workspace metadata and lifecycle state
- A coordinator for runner assignment and workspace scheduling
- A policy enforcement point for quotas, time-to-live, and concurrency
- A GitHub-aware authorization service for repository access
- A lightweight service intended to remain execution-agnostic

## What this is not

- It does not execute containers, run code, or manage infrastructure
- It does not provision cloud resources or manage CI/CD
- It does not include a production operations handbook
- It is not a runner implementation

## Current repo docs

- `QUICKSTART.md` — local developer quickstart for running the POC
- `DEVELOPMENT.md` — developer environment setup and commands
- `TESTING.md` — test guidance and commands
- `API.md` — current API contract and client-facing endpoints
- `ARCHITECTURE.md` — system context and design principles
- `QUICKSTART.md` — local developer quickstart for running the POC
- `DEVELOPMENT.md` — minimal developer environment and commands (forward-focused)
- `TESTING.md` — test guidance and commands
- `API.md` — current API contract and client-facing endpoints
- `ARCHITECTURE.md` — system context and design principles
- `AI_CONTEXT.md` — concise machine-friendly repo context for future AI interactions

## Recommended workflow

1. Read `ARCHITECTURE.md` for the control plane model and boundaries.
2. Use `QUICKSTART.md` to run the POC locally.
3. Use `DEVELOPMENT.md` for editing, debugging, and development flow.
4. Use `TESTING.md` for tests and quality checks.
5. Use `API.md` as the source of truth for the current API surface.

## Notes for future AI and contributors

- This repository is a POC control plane only.
- It is designed to keep only the minimum forward-focused documentation.
- All outdated or operational docs have been removed from this repo.
- The official long-form docs are expected to be hosted externally.
- This repository is a POC control plane only.
- It is designed to keep only the minimum forward-focused documentation.
- See `AI_CONTEXT.md` for a compact, structured summary intended to help automation or AI agents interact with the repo.
- Operational or long-form docs should be kept externally; keep local docs short and current.

## Build & Run

```bash
go build -o bin/control-plane ./cmd/control-plane
./bin/control-plane -addr :8080
```

## Package layout

- `cmd/control-plane` — entrypoint
- `internal/api` — HTTP handler layer
- `internal/auth` — GitHub authentication and identity
- `internal/database` — persistence and migrations
- `internal/workspace` — workspace state and reconciliation
- `internal/runner` — runner registration and lifecycle
- `internal/policy` — policy enforcement
- `internal/config` — configuration handling

## Forward information only

Any remaining documentation is intended to reflect the current POC state.
If future contributors need deeper operational or deployment guidance, that should be created separately in the official external docs.
