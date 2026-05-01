# Quick Start Guide - .NET 10

## 5-Minute Local Setup

See [README.md](README.md) for an overview of the system.

### Prerequisites
- **.NET 10 SDK** (10.0.201+)
- **PostgreSQL 15+** (or Docker for local dev)
- **Get a GitHub OAuth token** (for authentication testing)
  - Go to https://github.com/settings/tokens
  - Create a personal access token with `user:email` and `repo` scopes
  - Save it for use in API requests

### Option A: Docker (Recommended for DB)

```bash
cd /workspaces/quickspaces-control-plane

# Start PostgreSQL in background
docker-compose up -d postgres

# Build and run
dotnet build Quickspaces.ControlPlane.sln
dotnet run --project Quickspaces.ControlPlane.Api --configuration Debug
```

API available at: **http://localhost:8080**

### Option B: Local PostgreSQL

```bash
# 1. Create database
createdb quickspaces_dev

# 2. Restore and build
dotnet restore Quickspaces.ControlPlane.sln
dotnet build Quickspaces.ControlPlane.sln

# 3. Run (migrations apply automatically)
dotnet run --project Quickspaces.ControlPlane.Api --configuration Debug
```

API available at: **http://localhost:8080**

### Option C: VS Code Dev Container

1. Install Docker + VS Code Remote Container extension
2. Open folder in VS Code
3. Press `Cmd+Shift+P` → "Dev Containers: Reopen in Container"
4. Wait for container to build (first time only, ~2 minutes)
5. Container automatically opens terminal inside:
   ```bash
   dotnet run --project Quickspaces.ControlPlane.Api --configuration Debug
   ```

---

## First Test

Once the API is running:

### 1. Check Health (no auth needed)

```bash
curl http://localhost:8080/api/v1/health
```

**Output:**
```json
{"status":"healthy"}
```

### 2. View API Documentation

Open in browser: **http://localhost:8080/scalar/v1**

This shows interactive OpenAPI 3.1 documentation with all endpoints.

### 3. Test Authentication

```bash
# Get your GitHub OAuth token first (see Prerequisites)
curl -H "Authorization: Bearer YOUR_GITHUB_TOKEN" \
     http://localhost:8080/api/v1/auth/me
```

**Expected output:**
```json
{
  "userId": "github-12345",
  "githubUsername": "your-username",
  "email": "you@example.com"
}
```

---

## Next Steps

1. Read [ARCHITECTURE.md](ARCHITECTURE.md) for design overview
2. Read [DEVELOPMENT.md](DEVELOPMENT.md) for development workflow
3. Read [API.md](API.md) for endpoint reference
4. Read [TESTING.md](TESTING.md) for writing tests

---

## Troubleshooting

### Port 8080 already in use

```bash
# Kill process using the port
lsof -i :8080 | grep LISTEN | awk '{print $2}' | xargs kill -9
```

### PostgreSQL connection failed

```bash
# Check if PostgreSQL is running
docker ps | grep postgres

# If not running, start it
docker-compose up -d postgres

# Wait a few seconds for setup, then retry
```

### API won't start - migrations failed

```bash
# Check database permissions
psql -U postgres -d quickspaces_dev -c "SELECT 1;"

# If permissions issue, drop and recreate
dropdb quickspaces_dev
createdb quickspaces_dev

# Then run API again (migrations will re-apply)
dotnet run --project Quickspaces.ControlPlane.Api
```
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
