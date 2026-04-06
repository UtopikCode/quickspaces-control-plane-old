# Testing Guide

This document describes the testing practices and strategies used in the Quickspaces Control Plane project.

See [README.md](README.md) for an overview of the system.

## Overview

The project uses Go's built-in testing framework with comprehensive unit tests, integration tests, and CI/CD automation through GitHub Actions.

## Running Tests Locally

### Basic Test Command

```bash
# Run all tests
make test

# Run tests with verbose output
make test-verbose

# Run tests with race detector (catches data races)
make test-race

# Generate coverage report
make test-coverage
```

### Using Docker for PostgreSQL

For integration tests requiring a database:

```bash
# Start PostgreSQL in Docker
docker-compose up -d postgres

# Run tests
DATABASE_DSN="postgres://postgres:postgres@localhost/quickspaces_test?sslmode=disable" make test-race

# Stop PostgreSQL
docker-compose down
```

## Test Structure

### Unit Tests

Unit tests are located alongside the code they test with the `_test.go` suffix:

```
internal/
├── config/
│   ├── config.go
│   └── config_test.go      # Unit tests for config package
├── auth/
│   ├── provider.go
│   ├── errors.go
│   ├── provider_test.go    # Unit tests for auth providers
│   └── errors_test.go      # Unit tests for auth errors
└── api/
    ├── handler.go
    └── handler_test.go     # Unit tests for API handlers
```

### Test Categories

Each test file should organize tests by functionality:

```go
func TestConfigLoad(t *testing.T) { ... }
func TestGetEnv(t *testing.T) { ... }
func TestAuthProviderGitHub(t *testing.T) { ... }
```

## Writing Tests

### Example Test Pattern

```go
package config

import (
    "os"
    "testing"
)

func TestLoad(t *testing.T) {
    tests := []struct {
        name     string
        envVars  map[string]string
        expected string
    }{
        {
            name:     "default configuration",
            envVars:  map[string]string{},
            expected: "postgres://localhost/quickspaces?sslmode=disable",
        },
        {
            name: "custom database DSN",
            envVars: map[string]string{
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
