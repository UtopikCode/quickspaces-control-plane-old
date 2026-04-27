# Testing Guide - .NET 10

This document describes testing practices and strategies for the Quickspaces Control Plane using .NET 10.

See [README.md](README.md) for an overview of the system.

## Overview

The project uses **xUnit** for unit tests and **xUnit + test containers** for integration tests. Tests are organized in two projects:

- `tests/Quickspaces.ControlPlane.Tests/` — Unit tests for services and utilities
- `tests/Quickspaces.ControlPlane.Integration.Tests/` — Integration tests with real database

## Running Tests

### All Tests

```bash
# Run all tests
dotnet test Quickspaces.ControlPlane.sln

# Run with verbose output
dotnet test Quickspaces.ControlPlane.sln --verbosity normal

# Run with detailed logging
dotnet test Quickspaces.ControlPlane.sln --logger "console;verbosity=detailed"
```

### Unit Tests Only

```bash
dotnet test tests/Quickspaces.ControlPlane.Tests/Quickspaces.ControlPlane.Tests.csproj
```

### Integration Tests Only

```bash
# Requires PostgreSQL running (docker-compose up postgres)
dotnet test tests/Quickspaces.ControlPlane.Integration.Tests/Quickspaces.ControlPlane.Integration.Tests.csproj
```

### Code Coverage

```bash
# Generate coverage report
dotnet test Quickspaces.ControlPlane.sln --collect:XPlat Code Coverage

# Coverage is output to: TestResults/[guid]/coverage.cobertura.xml
```

## Test Structure

### Unit Tests

Located in `tests/Quickspaces.ControlPlane.Tests/` alongside the code they test:

```
tests/Quickspaces.ControlPlane.Tests/
├── Services/
│   ├── HealthServiceTests.cs
│   ├── AuthServiceTests.cs
│   ├── WorkspaceServiceTests.cs
│   ├── RunnerServiceTests.cs
│   └── EventServiceTests.cs
└── Controllers/
    └── (API endpoint tests)
```

### Integration Tests

Located in `tests/Quickspaces.ControlPlane.Integration.Tests/` for database operations:

```
QuickspacesControlPlane.Integration.Tests/
├── Fixtures/
│   └── DatabaseFixture.cs     # Shared database setup
└── Services/
    ├── WorkspaceServiceIntegrationTests.cs
    └── (Full integration scenarios)
```

## Writing Unit Tests

### Example: Service Test

```csharp
using Xunit;
using Moq;
using Quickspaces.ControlPlane.Core.Dtos;
using Quickspaces.ControlPlane.Core.Services;
using Quickspaces.ControlPlane.Infrastructure.Services;
using Microsoft.Extensions.Logging;

public class WorkspaceServiceTests
{
    private readonly Mock<ILogger<WorkspaceService>> _mockLogger;
    
    public WorkspaceServiceTests()
    {
        _mockLogger = new Mock<ILogger<WorkspaceService>>();
    }
    
    [Fact]
    public async Task CreateAsync_WithValidInput_ReturnsWorkspaceDto()
    {
        // Arrange
        var dto = new CreateWorkspaceDto
        {
            RepositoryUrl = "https://github.com/test/repo",
            RepositoryRef = "main"
        };
        
        var contextMock = new Mock<ControlPlaneDbContext>();
        var service = new WorkspaceService(contextMock.Object, _mockLogger.Object);
        
        // Act
        var result = await service.CreateAsync(dto);
        
        // Assert
        Assert.NotNull(result);
        Assert.NotEmpty(result.WorkspaceId);
        Assert.Equal(dto.RepositoryUrl, result.RepositoryUrl);
    }
    
    [Theory]
    [InlineData(null)]
    [InlineData("")]
    public async Task CreateAsync_WithInvalidUrl_ThrowsException(string url)
    {
        // Arrange
        var dto = new CreateWorkspaceDto { RepositoryUrl = url };
        var service = new WorkspaceService(new Mock<ControlPlaneDbContext>().Object, _mockLogger.Object);
        
        // Act & Assert
        await Assert.ThrowsAsync<ArgumentException>(() => service.CreateAsync(dto));
    }
}
```

### Example: Controller Test

```csharp
using Xunit;
using Moq;
using Microsoft.AspNetCore.Mvc;
using Quickspaces.ControlPlane.Api.Controllers;
using Quickspaces.ControlPlane.Core.Dtos;
using Quickspaces.ControlPlane.Core.Services;

public class WorkspacesControllerTests
{
    [Fact]
    public async Task CreateAsync_WithValidRequest_Returns201Created()
    {
        // Arrange
        var mockService = new Mock<IWorkspaceService>();
        var mockLogger = new Mock<ILogger<WorkspacesController>>();
        
        var dto = new CreateWorkspaceDto { RepositoryUrl = "https://github.com/test/repo" };
        var responseDto = new WorkspaceDto { WorkspaceId = "ws-123" };
        
        mockService.Setup(x => x.CreateAsync(It.IsAny<CreateWorkspaceDto>()))
            .ReturnsAsync(responseDto);
        
        var controller = new WorkspacesController(mockService.Object, mockLogger.Object);
        
        // Act
        var result = await controller.CreateAsync(dto);
        
        // Assert
        var createdResult = Assert.IsType<CreatedAtActionResult>(result.Result);
        Assert.Equal(201, createdResult.StatusCode);
        Assert.Same(responseDto, createdResult.Value);
        
        mockService.Verify(x => x.CreateAsync(dto), Times.Once);
    }
}
```

## Writing Integration Tests

### Setup: Database Fixture

```csharp
using Xunit;
using Quickspaces.ControlPlane.Infrastructure.Data;
using Microsoft.EntityFrameworkCore;

public class DatabaseFixture : IAsyncLifetime
{
    private readonly string _connectionString;
    public ControlPlaneDbContext Context { get; private set; }
    
    public DatabaseFixture()
    {
        _connectionString = "Server=localhost;Database=quickspaces_test;User Id=postgres;Password=postgres;";
    }
    
    public async Task InitializeAsync()
    {
        var options = new DbContextOptionsBuilder<ControlPlaneDbContext>()
            .UseNpgsql(_connectionString)
            .Options;
            
        Context = new ControlPlaneDbContext(options);
        await Context.Database.EnsureCreatedAsync();
    }
    
    public async Task DisposeAsync()
    {
        await Context.Database.EnsureDeletedAsync();
        await Context.DisposeAsync();
    }
}

public class WorkspaceServiceIntegrationTests : IAsyncLifetime
{
    private readonly DatabaseFixture _fixture;
    private IWorkspaceService _service;
    
    public WorkspaceServiceIntegrationTests()
    {
        _fixture = new DatabaseFixture();
    }
    
    public async Task InitializeAsync()
    {
        await _fixture.InitializeAsync();
        _service = new WorkspaceService(_fixture.Context, new Mock<ILogger<WorkspaceService>>().Object);
    }
    
    public async Task DisposeAsync()
    {
        await _fixture.DisposeAsync();
    }
    
    [Fact]
    public async Task CreateAsync_SavesWorkspaceToDatabase()
    {
        // Arrange
        var dto = new CreateWorkspaceDto { RepositoryUrl = "https://github.com/test/repo" };
        
        // Act
        var result = await _service.CreateAsync(dto);
        
        // Assert
        var saved = await _fixture.Context.Workspaces
            .FirstOrDefaultAsync(w => w.WorkspaceId == result.WorkspaceId);
        
        Assert.NotNull(saved);
        Assert.Equal("https://github.com/test/repo", saved.RepositoryUrl);
    }
}
```

## Test Organization

### Naming Conventions

- Test class: `[ClassName]Tests` (e.g., `WorkspaceServiceTests`)
- Test method: `[Method]_[Scenario]_[Expected]` (e.g., `CreateAsync_WithValidInput_ReturnsWorkspaceDto`)

### Assertion Patterns

```csharp
// Use xUnit assertions
Assert.NotNull(obj);
Assert.Equal(expected, actual);
Assert.True(condition);
Assert.Throws<ArgumentException>(() => code);
await Assert.ThrowsAsync<InvalidOperationException>(() => asyncCode);

// Use Moq for mocking
var mock = new Mock<IService>();
mock.Setup(x => x.Method(It.IsAny<string>())).ReturnsAsync(value);
mock.Verify(x => x.Method(It.IsAny<string>()), Times.Once);
```

## CI/CD Testing

All tests are automatically run on pull requests via GitHub Actions:

```yaml
# .github/workflows/test.yml runs:
- dotnet test Quickspaces.ControlPlane.sln
```

PRs cannot merge unless all tests pass.

## Best Practices

1. **One assertion per test** (when possible)
2. **Use `Theory` and `InlineData`** for parameterized tests
3. **Mock external dependencies** (database, HTTP, services)
4. **Use `IAsyncLifetime`** for async setup/teardown
5. **Keep tests fast** (unit tests < 1ms, integration < 100ms)
6. **Name tests descriptively** — test names document behavior
7. **Arrange-Act-Assert pattern** — makes tests readable
8. **Use `Task` for async tests** — all test methods should be `async Task`
                "DATABASE_DSN": "postgres://custom:pass@host:5432/db",
            },
            expected: "postgres://custom:pass@host:5432/db",
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Setup
            for k, v := range tt.envVars {
                os.Setenv(k, v)
            }
            defer func() {
                for k := range tt.envVars {
                    os.Unsetenv(k)
                }
            }()

            // Execute
            cfg := Load()

            // Assert
            if cfg.DatabaseDSN != tt.expected {
                t.Errorf("got %s, want %s", cfg.DatabaseDSN, tt.expected)
            }
        })
    }
}
```

### Best Practices

1. **Table-driven tests**: Use table-driven tests for testing multiple scenarios
2. **Descriptive names**: Give tests clear, descriptive names that explain what they test
3. **Cleanup**: Always clean up resources (files, env vars, etc.) after tests
4. **Isolation**: Tests should not depend on each other
5. **Assertions**: Use clear assertion patterns for easy debugging
6. **Error messages**: Include descriptive error messages for failed assertions

## Coverage Goals

- **Minimum coverage**: 80% for main packages
- **Critical paths**: 95% for auth and database packages
- **API handlers**: 90% coverage

Generate a coverage report:

```bash
make test-coverage
# View coverage.html in your browser
```

## Continuous Integration

### GitHub Actions Workflows

The project uses three main CI/CD workflows:

#### 1. Test Workflow (`test.yml`)
- **Trigger**: Push to main/develop, PRs
- **Services**: PostgreSQL 15
- **Actions**:
  - Run unit tests with race detector
  - Generate coverage reports
  - Upload to Codecov

#### 2. Lint Workflow (`lint.yml`)
- **Trigger**: Push to main/develop, PRs
- **Checks**:
  - golangci-lint
  - Code formatting (gofmt)
  - Module tidiness (go mod tidy)

#### 3. Build Workflow (`build.yml`)
- **Trigger**: Push to main/develop, tags, PRs
- **Actions**:
  - Build binary
  - Build Docker image (main only)
  - Upload artifacts

### Pre-commit Hooks

Automatically run checks before committing:

```bash
# Install pre-commit
pip install pre-commit

# Install the git hooks
pre-commit install

# Run hooks on all files
pre-commit run --all-files
```

The `.pre-commit-config.yaml` includes:
- Trailing whitespace cleanup
- YAML/JSON validation
- go fmt
- go vet
- go mod tidy
- golangci-lint

## PR Requirements

Before submitting a PR, ensure:

- [ ] All tests pass: `make test-race`
- [ ] No linting errors: `make lint`
- [ ] Code is formatted: `make fmt`
- [ ] Coverage is maintained (check CI coverage report)
- [ ] New tests are added for new features
- [ ] Documentation is updated if needed

## Debugging Tests

### Enable Verbose Output

```bash
go test -v ./internal/config
```

### Run Specific Test

```bash
go test -v ./internal/config -run TestLoad
```

### Run with Timeout

```bash
go test -v -timeout 60s ./...
```

### Run with CPU Profile

```bash
go test -cpuprofile=cpu.prof ./...
go tool pprof cpu.prof
```

### Use Delve Debugger

```bash
dlv test ./internal/config
(dlv) break TestLoad
(dlv) continue
(dlv) next
```

## Common Issues

### Tests Fail Locally But Pass in CI

This often indicates environment-specific issues:

```bash
# Run tests like CI does (with race detector)
make test-race

# Check environment variables
env | grep DATABASE
```

### PostgreSQL Connection Errors

```bash
# Verify PostgreSQL is running
docker-compose up -d postgres
docker-compose logs postgres

# Check connection
psql -h localhost -U postgres -d quickspaces_test
```

### Coverage Drops After Changes

```bash
# Generate detailed coverage report
make test-coverage

# View HTML report
open coverage.html
```

## References

- [Go Testing Package](https://golang.org/pkg/testing/)
- [Testing Best Practices](https://golang.org/doc/effective_go#testing)
- [GitHub Actions Documentation](https://docs.github.com/en/actions)
- [golangci-lint Configuration](https://golangci-lint.run/)
