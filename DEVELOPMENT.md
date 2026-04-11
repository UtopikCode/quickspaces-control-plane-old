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

API Documentation

The OpenAPI spec is **generated from code annotations** using Swag:

**To generate the spec locally:**

```bash
make openapi
```

This generates `docs/swagger.yaml` based on Swag annotations in `cmd/control-plane/main.go` and handler method comments.

**To view API docs with Swagger UI:**

1. Generate the spec: `make openapi`
2. Run the server: `make run`
3. Open http://localhost:8080/docs/swagger-ui.html

**When adding/updating APIs:**

1. Update handler comments with Swag annotations (see [Swag declarations](https://github.com/swaggo/swag#declarative-comments-format))
2. Run `make openapi` to regenerate
3. The generated spec is **not committed** (in `.gitignore`)
4. CI automatically generates and publishes the spec as a build artifact

**Example handler annotation:**

```go
// @Summary Get workspace
// @Description Get a single workspace by ID
// @Tags workspaces
// @Param id path string true "Workspace ID"
// @Success 200 {object} api.WorkspaceResponse
// @Failure 404 {object} api.ErrorResponse
// @Router /api/v1/workspaces/{id} [get]
func (h *Handler) getWorkspace(c *gin.Context) {
```

Notes
