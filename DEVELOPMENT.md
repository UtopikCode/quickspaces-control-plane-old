# Development (minimal, forward-focused)

This file contains the minimal developer-facing information required to work on the POC.

Purpose

- POC control plane for workspace metadata, runner coordination, and policy enforcement.

Quick start (local)

- Start required services: `docker-compose up -d postgres`
- Build and run: `go build -o bin/control-plane ./cmd/control-plane` then `./bin/control-plane -addr :8080`
- Run migrations (if needed): `make migrate`

Essential commands

- Build: `go build -o bin/control-plane ./cmd/control-plane`
- Run (dev): `make run` or `go run ./cmd/control-plane`
- Tests: `make test` (or `go test ./...`)
- Lint: `make lint`
- Format: `make fmt`

Key env vars

- `DATABASE_DSN` — connection DSN for PostgreSQL
- `GITHUB_CLIENT_ID`, `GITHUB_CLIENT_SECRET` — GitHub OAuth
- `PORT` — HTTP listen port (default `8080`)

Important files

- Entrypoint: `cmd/control-plane/main.go`
- API handlers: `internal/api/`
- DB & models: `internal/database/`
- Workspace state: `internal/workspace/`

CI / tests

- CI runs unit tests and linters via GitHub Actions. Use `make test` locally.

Notes

- This repository is a POC. Keep docs forward-looking and minimal here.
- Longer operational or user-facing docs should live in the official external docs.
- See `AI_CONTEXT.md` for a concise machine-friendly summary useful for future AI interactions.
