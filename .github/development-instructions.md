# Development Instructions

## Local Development

Use Go tooling to build, run, and test the repository.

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

Use the Go extension with the provided `.vscode/launch.json` configuration.
