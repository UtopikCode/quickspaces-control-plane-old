# Quickspaces Control Plane

A Go-based control plane for Quickspaces workspaces. It manages workspace metadata, authentication, runner scheduling, and audit events.

Built with **Go 1.24** and **PostgreSQL**.

## What this is

- A REST API for workspace lifecycle management
- Runner registration, heartbeat, and audit event tracking
- Lightweight orchestration without execution runtime
- Clean internal package structure for Go development

## Technology Stack

- **Language:** Go 1.24
- **Database:** PostgreSQL
- **HTTP router:** chi
- **JWT:** golang-jwt
- **PostgreSQL client:** pgx
- **Testing:** go test

## Quick Start

```bash
git clone https://github.com/UtopikCode/quickspaces-control-plane.git
cd quickspaces-control-plane

docker-compose up -d postgres
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/quickspaces?sslmode=disable"
go run ./main.go
```

API available at: **http://localhost:8080**

## Project Structure

- `main.go` — application entrypoint
- `internal/config` — environment and runtime configuration
- `internal/database` — PostgreSQL connection helper
- `internal/server` — HTTP router and route wiring
- `internal/handlers` — HTTP handlers and application behavior
- `.devcontainer` — Go devcontainer configuration
- `.github/workflows` — CI workflows for Go build and test

## Build & Run

```bash
go mod download
go run ./main.go
```

## Testing

```bash
go test ./...
```

## Docker

```bash
docker build -t ghcr.io/utopikcode/quickspaces-control-plane:latest .
```

## API Overview

- `GET /api/v1/health`
- `GET /api/v1/status`
- `GET /api/v1/auth/oauth/login`
- `GET /api/v1/auth/oauth/callback`
- `POST /api/v1/auth/oauth/token`
- `POST /api/v1/auth/logout`
- `POST /api/v1/workspaces`
- `GET /api/v1/workspaces`
- `GET /api/v1/workspaces/{id}`
- `PUT /api/v1/workspaces/{id}`
- `DELETE /api/v1/workspaces/{id}`
- `POST /api/v1/workspaces/{id}/start`
- `POST /api/v1/workspaces/{id}/stop`
- `POST /api/v1/workspaces/{id}/reconcile`
- `POST /api/v1/runners`
- `GET /api/v1/runners`
- `GET /api/v1/runners/{id}`
- `POST /api/v1/runners/{id}/heartbeat`
- `GET /api/v1/events`
- `GET /api/v1/events/{id}`

## Notes

This Go port preserves the original control plane API surface and makes the codebase native to Go development and CI workflows.
