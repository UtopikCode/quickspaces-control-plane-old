# Development Guide

## Local Development

Use Go tools to build, run, and test the project.

### Build

```bash
go mod download
go build -o bin/controlplane ./main.go
```

### Run

```bash
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/quickspaces?sslmode=disable"
go run ./main.go
```

### Test

```bash
go test ./...
```

### Debug

Use the Go extension or Delve debugger for `main.go`.

### Development Container

Open the repository in the devcontainer and use the provided VS Code tasks.

### Configuration

Set environment variables:

- `APP_PORT` (default `8080`)
- `DATABASE_URL`
- `JWT_SIGNING_KEY`
- `JWT_ISSUER`
- `JWT_AUDIENCE`
- `RUNNER_API_BASE_URL`
- `RUNNER_API_SERVICE_TOKEN`
