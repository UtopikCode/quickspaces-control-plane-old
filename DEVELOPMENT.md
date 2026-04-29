# Development Guide - .NET 10

This guide covers local development for the Quickspaces Control Plane using .NET 10 LTS.

## Prerequisites

- **.NET 10 SDK** (version 10.0.201+)
- **PostgreSQL 15+** (or use Docker)
- **Docker & Docker Compose** (optional, for containerized PostgreSQL)
- **Visual Studio Code** with C# Dev Kit extension (recommended)
- **Git**

## Quick Start (5 minutes)

### 1. Clone Repository

```bash
git clone https://github.com/UtopikCode/quickspaces-control-plane.git
cd quickspaces-control-plane
```

### 2. Start PostgreSQL

Using Docker:

```bash
docker-compose up -d postgres
```

Or use local PostgreSQL:
```bash
createdb quickspaces_dev
```

### 3. Restore Dependencies & Build

```bash
dotnet restore Quickspaces.ControlPlane.sln
dotnet build Quickspaces.ControlPlane.sln --configuration Debug
```

### 4. Run Migrations

Migrations run automatically on app startup, but to verify:

```bash
dotnet run --project Quickspaces.ControlPlane.Api --configuration Debug
```

The API will be available at `http://localhost:8080` with:
- **Scalar OpenAPI UI**: http://localhost:8080/scalar/v1
- **OpenAPI JSON**: http://localhost:8080/openapi/v1.json

## Development Workflow

### Building

```bash
# Debug build (default)
dotnet build Quickspaces.ControlPlane.sln

# Release build
dotnet build Quickspaces.ControlPlane.sln --configuration Release
```

### Running the API

```bash
# Watch mode (recommended for development)
dotnet watch run --project Quickspaces.ControlPlane.Api --configuration Debug

# Standard run
dotnet run --project Quickspaces.ControlPlane.Api --configuration Debug
```

### Testing

```bash
# Run all tests
dotnet test Quickspaces.ControlPlane.sln

# Run unit tests only
dotnet test tests/Quickspaces.ControlPlane.Tests/Quickspaces.ControlPlane.Tests.csproj

# Run integration tests
dotnet test tests/Quickspaces.ControlPlane.Integration.Tests/Quickspaces.ControlPlane.Integration.Tests.csproj

# Run with verbose output
dotnet test Quickspaces.ControlPlane.sln --verbosity normal

# Generate coverage report
dotnet test Quickspaces.ControlPlane.sln --collect:XPlat Code Coverage
```

### Code Quality

```bash
# Format code (required before commit)
dotnet format Quickspaces.ControlPlane.sln

# Run linting (as part of Release build)
dotnet build Quickspaces.ControlPlane.sln --configuration Release /p:EnableNETAnalyzers=true /p:AnalysisModeAll=AllRules /p:TreatWarningsAsErrors=true
```

## Project Structure

```
src/Quickspaces.ControlPlane.Core/
├── Dtos/                # Request/response data transfer objects
└── Services/            # Service interfaces (contracts only)

src/Quickspaces.ControlPlane.Infrastructure/
├── Services/           # Service implementations
├── Data/               # EF Core DbContext and migrations
├── Extensions/         # Database setup helpers
└── Models/             # Domain entities (Workspace, Runner, User, AuditEvent)

src/Quickspaces.ControlPlane.Api/
├── Controllers/        # API endpoint controllers
├── Program.cs          # Dependency injection & middleware setup
└── Properties/         # Launch settings

tests/Quickspaces.ControlPlane.Tests/
└── (Unit tests)

tests/Quickspaces.ControlPlane.Integration.Tests/
└── (Integration tests with database)
```

## Common Tasks

### Adding a New Service

1. Create interface in `Core/Services/IMyService.cs`
2. Create implementation in `Infrastructure/Services/MyService.cs`
3. Register in `Api/Program.cs`: `services.AddScoped<IMyService, MyService>();`
4. Inject into controller via constructor

### Creating a New Endpoint

1. Create DTOs in `Core/Dtos/`
2. Add service interface/implementation (see above)
3. Create controller in `Api/Controllers/MyController.cs`
4. Use `[HttpGet]`, `[HttpPost]`, etc. attributes
5. Mark response types with `[ProducesResponseType]`

### Adding Database Migrations

EF Core migrations are automatic for new entity properties:

```csharp
// Modify a model in Infrastructure/Models/
public class MyEntity
{
    public string NewProperty { get; set; }  // EF will auto-detect
}
```

Run the app; migration applies automatically on startup.

## Debugging

### In Visual Studio Code

1. Set breakpoints in code
2. Press `F5` or Run → Start Debugging
3. VS Code will launch the API and hit breakpoints

### In GitHub Codespaces

This repository is configured to debug inside **GitHub Codespaces** using the `.devcontainer/` configuration. Open the project in Codespaces and use the built-in VS Code debugger to run the API from the decontainer environment.

### Viewing Logs

Logs are written to:
- **Console**: Immediate output
- **Files**: `logs/` directory with daily rotation

Configure in `src/Quickspaces.ControlPlane.Api/appsettings.json`

## Environment Variables

Set in `appsettings.Development.json` or as environment variables:

```json
{
  "ConnectionStrings": {
    "DefaultConnection": "Server=localhost;Database=quickspaces_dev;User Id=postgres;Password=postgres;"
  },
  "Logging": {
    "LogLevel": {
      "Default": "Information"
    }
  },
  "Execution": {
    "RunnerApi": {
      "ServiceToken": "REPLACE_WITH_RUNNER_API_SERVICE_TOKEN"
    }
  }
}
```

The API also requires `Execution:RunnerApi:ServiceToken` to be set for runner service authentication.

> In early v1 deployments, the Runner uses a static service token from `Execution:RunnerApi:ServiceToken`.
> This token is a control-plane secret and must never be derived from or forwarded from user OAuth credentials.

## Troubleshooting

### Port already in use
```bash
# Change port in Properties/launchSettings.json
# Or kill process: lsof -i :8080 && kill <PID>
```

### Database connection fails
```bash
# Verify PostgreSQL is running
docker ps | grep postgres

# Check connection string in appsettings.json
```

### Build warnings
```bash
# Add XML doc comments to remove warnings
/// <summary>Description of method.</summary>
```

### Development Mode (Hot Reload)

```bash
make watch
```

### Debugging

Press `F5` in VS Code to start debugging, or use terminal:

```bash
make debug
```

## Project Structure

```
.
├── src/Quickspaces.ControlPlane.Api/          # Main ASP.NET Core API
├── src/Quickspaces.ControlPlane.Core/         # Domain models
├── src/Quickspaces.ControlPlane.Infrastructure/  # Database & services
├── tests/Quickspaces.ControlPlane.Tests/        # Unit tests
├── tests/Quickspaces.ControlPlane.Integration.Tests/  # Integration tests
├── .devcontainer/                         # Dev container config
├── .github/workflows/                     # CI/CD pipelines
└── Makefile                               # Common tasks
```

## Common Tasks

```bash
make build           # Build solution
make run             # Run API server
make test            # Run all tests
make test-coverage   # Run with coverage
make format          # Format code
make lint            # Run static analysis
make clean           # Clean build artifacts
```

## Environment Variables

Copy `.env.example` to `.env`:

```bash
cp .env.example .env
```

## API Documentation

Scalar API Reference is available at: `http://localhost:8080/scalar/v1`

## Docker Development

```bash
# Start services
make docker-up

# Stop services
make docker-down

#Build image
make docker-build
```

## Database Migrations

```bash
# Create migration
dotnet ef migrations add MigrationName --project Quickspaces.ControlPlane.Infrastructure

# Apply migrations
dotnet ef database update --project Quickspaces.ControlPlane.Infrastructure
```

## Further Reading

- [.NET 10 Documentation](https://learn.microsoft.com/en-us/dotnet/)
- [ASP.NET Core](https://learn.microsoft.com/en-us/aspnet/core/)
- [Entity Framework Core](https://learn.microsoft.com/en-us/ef/core/)

2. Run the server: `make run`
3. Open http://localhost:8080/scalar/v1 to view the API documentation

**When adding/updating APIs:**

1. Update controller endpoints and DTOs in the API project
2. Add XML documentation comments to your methods and parameters for automatic OpenAPI schema generation
3. The OpenAPI schema is automatically generated by .NET 10's native `Microsoft.AspNetCore.OpenApi` package
4. Scalar UI automatically reflects changes when you refresh the page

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
