# Quick Start Guide

## 5-Minute Local Setup

See [README.md](README.md) for an overview of the system.

### Prerequisites
- Go 1.22+
- PostgreSQL 13+ (or Docker)

### Option A: Docker (Recommended)

```bash
cd /workspaces/quickspaces-control-plane

# Start PostgreSQL + control plane
docker-compose up

# In a new terminal, test it
curl http://localhost:8080/api/v1/health
```

**Output:**
```json
{"status": "healthy"}
```

### Option B: Local PostgreSQL

```bash
# 1. Create database
createdb quickspaces

# 2. Download dependencies
go mod download

# 3. Run with migrations
go run ./cmd/control-plane -migrate -debug

# 4. Test
curl http://localhost:8080/api/v1/health
```

## VS Code Dev Container (Best for Development)

1. Install Docker + VS Code Remote Container extension
2. Open folder in VS Code
3. Press `Cmd+Shift+P` → "Dev Containers: Reopen in Container"
4. Wait for container to build (first time only)
5. Terminal automatically opens in container
6. Run: `make run`

This gives you:
- Debugger attached (F5 to start)
- Breakpoints & stepping through code
- Hot reload on file changes
- Database included

## Build & Run

```bash
# Build standalone binary
make build

# Run with auto-migrations
make run

# Run tests
make test

# Run with code coverage
make test-coverage

# Lint code
make lint
```

## Test Endpoints

```bash
# Health check
curl http://localhost:8080/api/v1/health

# Status
curl http://localhost:8080/api/v1/status

# List runners (no auth yet)
curl http://localhost:8080/api/v1/runners
```

## Project Structure

```
.
├── cmd/control-plane/      # Entrypoint (main.go)
├── internal/
│   ├── api/                # HTTP handlers
│   ├── auth/               # GitHub auth
│   ├── database/           # DB connection & models
│   ├── workspace/          # Workspace state machine
│   ├── runner/             # Runner registry
│   ├── policy/             # Policy enforcement
│   └── config/             # Configuration
├── .devcontainer/          # Dev container config (use this!)
├── .vscode/launch.json     # Debugging config
├── docker-compose.yml      # Local dev stack
├── Makefile                # Development tasks
└── DEVELOPMENT.md          # Full development guide
```

## Next Steps

1. **Implement workspace endpoints:** See `internal/api/handler.go` (look for `handleCreateWorkspace`, etc.)
2. **Add GitHub OAuth:** Fill in `internal/auth/github.go`
3. **Add tests:** Create `*_test.go` files next to code
4. **Deploy:** Build binary and run with PostgreSQL

## Debugging

Press **F5** in VS Code to start the debugger. Click on the left edge of a line to add breakpoints.

**Debug configurations:**
- "Connect to Server" – Run against existing database
- "Debug with Migration" – Auto-run migrations on startup
- "Test Package" – Debug individual tests

## Database

Connect directly:

```bash
psql -d quickspaces -U postgres
```

Common queries:

```sql
-- View all tables
\dt

-- View schema
\d workspaces

-- Count workspaces
SELECT COUNT(*) FROM workspaces;

-- View recent events
SELECT * FROM events ORDER BY timestamp DESC LIMIT 10;
```

## Troubleshooting

**"Port 8080 in use":**
```bash
go run ./cmd/control-plane -addr :8081
```

**"Cannot connect to database":**
```bash
# Verify PostgreSQL is running
psql -U postgres -c "SELECT 1"

# Create database if missing
createdb quickspaces
```

**"Migrations already applied":**
```bash
# This is OK and idempotent. Migrations only run once per version.
# View applied migrations:
psql -d quickspaces -c "SELECT * FROM schema_migrations"
```

**Debugger won't start:**
- Try `make clean && make build`
- Ensure Debug mode is on (check `.vscode/launch.json`)
- Check the Debug Console for errors

## What Was Generated

This bootstrap includes:

✅ **Go project structure** with packages for each concern  
✅ **Database schema & migrations** (PostgreSQL)  
✅ **API HTTP server** with route stubs  
✅ **Database models** for users, runners, workspaces, events  
✅ **State machine** for workspace lifecycle  
✅ **Reconciliation loop** for desired vs actual state  
✅ **Runner registry** for tracking execution nodes  
✅ **Scheduler** for assigning workspaces to runners  
✅ **Policy engine** for TTL/quota enforcement  
✅ **GitHub OAuth scaffold** (ready for implementation)  
✅ **Dev container config** with PostgreSQL & debugging  
✅ **VS Code debugging setup** (F5 to debug)  
✅ **Docker Compose** for local development  
✅ **Makefile** with common tasks  

## What's Next

1. **Auth endpoints** – Implement GitHub OAuth callback flow
2. **Workspace CRUD** – Create, read, update, delete workspaces
3. **Runner assignment** – Integrate workspace creation with scheduler
4. **State reconciliation** – Implement runner heartbeat handling
5. **Observability** – Wire up event logging and metrics
6. **Tests** – Add comprehensive test coverage
7. **Deployment** – Docker image, helm charts, etc.

Start with the `DEVELOPMENT.md` file for deeper context.
