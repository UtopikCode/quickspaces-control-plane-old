# Quickspaces Control Plane Development Guide

## Local Development Setup

See [README.md](README.md) for an overview of the system.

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

# Run tests with verbose output
make test-verbose

# Run with race detector (detects data races)
make test-race

# Run with coverage report
make test-coverage
```

### Test Coverage

Coverage reports help identify untested code:

```bash
# Generate coverage HTML report
make test-coverage

# View the report
open coverage.html
```

Coverage goals:
- **Main packages**: 80% minimum
- **Critical packages** (auth, database): 95% target
- **API handlers**: 90% target

### Writing Tests

See [TESTING.md](TESTING.md) for detailed testing documentation including:
- Test structure and organization
- Writing test patterns
- Using mocks and fixtures
- Integration testing with PostgreSQL

## Code Quality

### Pre-commit Hooks

Automatically run checks before committing:

```bash
# Install pre-commit if not already installed
pip install pre-commit

# Install git hooks
pre-commit install

# Run hooks on all files
pre-commit run --all-files
```

Pre-commit checks:
- Trailing whitespace
- YAML/JSON validation
- Go formatting (gofmt)
- Go vet analysis
- Module tidiness (go mod tidy)
- golangci-lint

### Linting

```bash
# Run all linters
make lint

# Run specific linter checks
golangci-lint run

# Automatically fix formatting issues
make fmt
```

### Code Formatting

```bash
# Format all Go files
make fmt

# This runs:
# - gofmt (code formatting)
# - go mod tidy (dependency management)
# - goimports (import optimization)
```

## Continuous Integration

The project uses GitHub Actions for automated testing and building.

### Workflows

**Test Workflow** (`.github/workflows/test.yml`)
- Runs on: Push to main/develop, PRs
- Services: PostgreSQL 15
- Runs: Unit tests with race detector, coverage upload

**Lint Workflow** (`.github/workflows/lint.yml`)
- Runs on: Push to main/develop, PRs
- Checks: golangci-lint, gofmt, go mod tidy

**Build Workflow** (`.github/workflows/build.yml`)
- Runs on: Push to main/develop, tags, PRs
- Builds: Binary artifacts and Docker images

### PR Requirements

Before submitting a PR, ensure:
- [ ] All tests pass: `make test-race`
- [ ] Linting passes: `make lint`
- [ ] Code is formatted: `make fmt`
- [ ] Coverage is maintained
- [ ] New tests added for new features
- [ ] Documentation updated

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
├── .github/                 # GitHub configuration
│   ├── workflows/           # CI/CD workflows
│   ├── pull_request_template.md
│   └── CODEOWNERS
├── docker-compose.yml       # Local development stack
├── Makefile                 # Development tasks
├── go.mod / go.sum          # Dependencies
├── TESTING.md               # Testing guide
├── DEVELOPMENT.md           # This file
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
