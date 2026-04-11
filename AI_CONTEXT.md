AI_CONTEXT: Quickspaces Control Plane (POC)

Purpose

- Short: POC control plane for workspace metadata, runner coordination, and policy enforcement.
- Not production-ready; do not assume HA, backups, or cloud provisioning.

How to run (developer)

- Start local DB: `docker-compose up -d postgres`
- Build: `go build -o bin/control-plane ./cmd/control-plane`
- Run: `./bin/control-plane -addr :8080`
- Migrations: `make migrate` or `go run ./cmd/control-plane -migrate`

Essential commands for CI and dev

- `make test` — run unit tests
- `make lint` — run linters
- `make fmt` — format code

Key files and responsibilities

- `cmd/control-plane/main.go` — program entrypoint; contains Swag OpenAPI annotations
- `internal/api/` — HTTP handlers and routes (with Swag documentation comments)
- `internal/database/` — DB connection, models, queries
- `internal/workspace/` — workspace state machine and reconciliation
- `internal/runner/` — runner registration and lifecycle
- `docs/` — generated API spec (docs/swagger.yaml - generated from code, not committed)

Important environment variables

- `DATABASE_DSN` — Postgres connection string
- `GITHUB_CLIENT_ID`, `GITHUB_CLIENT_SECRET` — GitHub OAuth credentials
- `PORT` — HTTP port (default 8080)

Repository constraints and conventions

- Branches: default branch is `main`. Current branch: feature branches (e.g., `add-organization`).
- Tests: run `go test ./...` locally. CI runs tests + linters.
- Keep documentation minimal in-repo; long-form docs live externally.

Guidance for future AI interactions

- Focus edits on small, well-scoped changes; run tests after changes.
- When asked to change behavior, point to specific files and propose tests to add.
- Do not assume external services unless clearly documented; use `docker-compose` for local DB.
- If modifying APIs, add/update Swag comments in handler methods, then run `make openapi` to regenerate the spec locally. The generated spec is published as a CI artifact, not committed.
- Keep that context file updated.

Quick troubleshooting tips

- DB connectivity: verify `DATABASE_DSN` and `docker-compose ps`.
- Port conflicts: run with `-addr :<port>`.
- Migration issues: inspect `schema_migrations` table.

Contact / next steps for humans

- This is a POC. For full operational or user docs, consult the official external documentation (not stored here).
