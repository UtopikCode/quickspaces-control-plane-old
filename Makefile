.PHONY: help build clean restore test test-unit test-integration test-coverage lint format run debug publish docker-build docker-up docker-down db-migrate watch

# Default target
help:
	@echo "Quickspaces Control Plane - Available Targets"
	@echo "=============================================="
	@echo "  make build              Build the solution"
	@echo "  make restore            Restore dependencies"
	@echo "  make clean              Clean build artifacts"
	@echo "  make run                Run the API server"
	@echo "  make debug              Run with debugger support"
	@echo "  make test               Run all tests"
	@echo "  make test-unit          Run unit tests only"
	@echo "  make test-integration   Run integration tests only"
	@echo "  make test-coverage      Run tests with code coverage"
	@echo "  make lint               Run static analysis"
	@echo "  make format             Format code"
	@echo "  make format-check       Check code formatting"
	@echo "  make publish            Publish for production"
	@echo "  make docker-build       Build Docker image"
	@echo "  make docker-up          Start Docker containers"
	@echo "  make docker-down        Stop Docker containers"
	@echo "  make db-migrate         Run database migrations"
	@echo "  make watch              Watch and reload in development"

# Restore NuGet packages
restore:
	dotnet restore Quickspaces.ControlPlane.sln

# Build the solution
build: restore
	dotnet build Quickspaces.ControlPlane.sln --configuration Release --no-restore

# Clean build artifacts
clean:
	dotnet clean Quickspaces.ControlPlane.sln
	rm -rf bin obj .vs

# Run unit tests
test-unit: build
	dotnet test tests/Quickspaces.ControlPlane.Tests/Quickspaces.ControlPlane.Tests.csproj \
		--configuration Release \
		--no-build \
		--verbosity normal

# Run integration tests
test-integration: build
	dotnet test tests/Quickspaces.ControlPlane.Integration.Tests/Quickspaces.ControlPlane.Integration.Tests.csproj \
		--configuration Release \
		--no-build \
		--verbosity normal

# Run all tests
test: test-unit test-integration

# Run tests with code coverage
test-coverage: build
	dotnet test Quickspaces.ControlPlane.sln \
		--configuration Release \
		--no-build \
		--collect:"XPlat Code Coverage"

# Lint code with static analysis
lint: build
	dotnet build Quickspaces.ControlPlane.sln --configuration Release --no-restore \
		/p:EnableNETAnalyzers=true \
		/p:AnalysisModeAll=AllRules \
		/p:TreatWarningsAsErrors=true

# Format code
format:
	dotnet format Quickspaces.ControlPlane.sln

# Check formatting without changes
format-check:
	dotnet format Quickspaces.ControlPlane.sln --verify-no-changes

# Run the API server
run: build
	dotnet run --project src/Quickspaces.ControlPlane.Api/Quickspaces.ControlPlane.Api.csproj --configuration Release --no-build

# Run with debugger support
debug: restore
	dotnet watch run --project src/Quickspaces.ControlPlane.Api/Quickspaces.ControlPlane.Api.csproj
publish: clean restore
	dotnet publish Quickspaces.ControlPlane.sln \
		--configuration Release \
		--no-restore \
		--output ./publish

# Build Docker image
docker-build: publish
	docker build -t quickspaces-control-plane:latest \
		-f Dockerfile .

# Start Docker containers
docker-up:
	docker-compose up -d

# Stop Docker containers  
docker-down:
	docker-compose down

# Run database migrations
db-migrate: build
	dotnet ef database update --project src/Quickspaces.ControlPlane.Infrastructure/Quickspaces.ControlPlane.Infrastructure.csproj
setup: restore format
	@echo "✓ Development environment ready"

# Full CI pipeline
ci: clean restore format-check lint test build

# Watch mode for development
watch:
	dotnet watch run --project Quickspaces.ControlPlane.Api
