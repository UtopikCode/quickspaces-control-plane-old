# Quickspaces Control Plane Development Guide

## Local Development Setup

### Prerequisites

- Go 1.22+
- PostgreSQL 13+ (or Docker)
- Make

### Using Dev Container (Recommended)

The project includes a VS Code Dev Container configuration with all dependencies pre-installed.

```bash
# Open in VS Code Dev Container
# Press Cmd+Shift+P and select "Dev Containers: Reopen in Container"
```

The devcontainer includes:
- Go 1.22
- PostgreSQL 15
- Development tools (golangci-lint, dlv for debugging)
- All VS Code extensions for Go development

### Local Setup (Without Docker)

1. **Install PostgreSQL**

   ```bash
   # macOS
   brew install postgresql
   
   # Ubuntu/Debian
   sudo apt-get install postgresql postgresql-contrib
   ```

2. **Start PostgreSQL**

   ```bash
   # macOS
   brew services start postgresql
   
   # Ubuntu/Debian
   sudo service postgresql start
   ```

3. **Create database**

   ```bash
   createdb quickspaces
   ```

4. **Run migrations**

   ```bash
   make migrate
   ```

### Using Docker Compose

For a containerized PostgreSQL without Dev Container:

```bash
# Start services
docker-compose up

# In another terminal, run migrations
go run ./cmd/control-plane -migrate

# Access API at http://localhost:8080
```

## Development Commands

```bash
# Run with auto-migrations
make run

# Run tests
make test

# Run with coverage
make test-coverage

# Format code
make fmt

# Lint code
make lint

# Verify dependencies
make deps

# Clean build artifacts
make clean
```

## Debugging

### VS Code Debugger

1. Set a breakpoint in the code
2. Open the Debug view (Cmd+Shift+D on macOS, Ctrl+Shift+D on Linux/Windows)
3. Select "Connect to Server" from the dropdown
4. Press the green play button or F5
5. The debugger will start and the program will run until it hits a breakpoint

**Launch configurations available:**

- **Connect to Server** – Run with existing database, no migrations
- **Debug with Migration** – Run and apply migrations automatically
- **Test Package** – Debug tests in the current file

### Adding Debug Points

Simply click to the left of the line number to add a breakpoint. When the code hits that line, execution pauses and you can:

- Inspect variables in the Variables panel
- Step over (F10), step into (F11), or continue (F5)
- Evaluate expressions in the Debug Console

## Database

### Schema

The control plane uses PostgreSQL with the following core tables:

- `users` – GitHub users
- `runners` – Compute nodes
- `workspaces` – Execution contexts
- `events` – Audit/observability log
- `runner_capabilities` – Runner features

### Running Migrations

Migrations run automatically on startup if you pass `-migrate`:

```bash
go run ./cmd/control-plane -migrate
```

Or explicitly:

```bash
make migrate
```

### Database Administration

```bash
# Connect to database
psql -d quickspaces

# List tables
\dt

# View schema for a table
\d workspaces

# Exit
\q
```

## Environment Variables

| Variable              | Default                                                 | Description             |
| --------------------- | ------------------------------------------------------- | ----------------------- |
| `DATABASE_DSN`        | `postgres://localhost/quickspaces?sslmode=disable` | PostgreSQL connection  |
| `GITHUB_CLIENT_ID`    | (required for OAuth)                                    | GitHub OAuth app ID    |
| `GITHUB_CLIENT_SECRET`| (required for OAuth)                                    | GitHub OAuth secret    |
| `GITHUB_REDIRECT_URL` | `http://localhost:8080/auth/github/callback`            | OAuth callback URL    |
| `DEBUG`               | `false`                                                 | Enable debug logging    |
| `PORT`                | `8080`                                                   | HTTP listen port       |

## Testing

### Running Tests

```bash
# Run all tests
make test

# Run with race detector
go test ./... -race

# Run specific package
go test ./internal/runner -v

# Run with coverage
make test-coverage
```

### Writing Tests

Tests use the standard Go testing package. Place test files next to the code they test:

```go
// internal/runner/registry.go
// internal/runner/registry_test.go
```

## Project Structure

```
.
├── cmd/control-plane/       # Entrypoint
├── internal/
│   ├── api/                 # HTTP handlers
│   ├── auth/                # GitHub OAuth & tokens
│   ├── database/            # Database connection & models
│   ├── workspace/           # Workspace state machine & reconciliation
│   ├── runner/              # Runner registry & scheduling
│   ├── policy/              # Policy enforcement logic
│   └── config/              # Configuration management
├── .devcontainer/           # Dev container config
├── .vscode/                 # VS Code settings & debugging
├── docker-compose.yml       # Local development stack
├── Makefile                 # Development tasks
├── go.mod / go.sum          # Dependencies
└── README.md                # Project documentation
```

## Troubleshooting

### "Cannot connect to database"

1. Ensure PostgreSQL is running: `psql -U postgres -c "SELECT 1"`
2. Check the `DATABASE_DSN` environment variable
3. Verify the database exists: `createdb quickspaces`

### "Port 8080 is in use"

Use a different port:

```bash
go run ./cmd/control-plane -addr :8081
```

### "Migrations already applied"

Migrations are idempotent, but if you get errors, check the `schema_migrations` table:

```sql
SELECT * FROM schema_migrations;
```

### Debugger Not Stopping at Breakpoint

- Ensure you're running in debug mode (`F5` in VS Code)
- Check that the breakpoint is on an executable line (not a comment or blank line)
- Rebuild the project: `make clean && make build`

## Next Steps

1. Implement workspace CRUD endpoints (`internal/api/workspace.go`)
2. Implement runner registration endpoints (`internal/api/runner.go`)
3. Implement GitHub OAuth flow (`internal/auth/github_oauth.go`)
4. Add comprehensive test coverage
5. Integrate with runners for state synchronization
