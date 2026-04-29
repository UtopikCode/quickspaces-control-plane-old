SOLUTION ?= Quickspaces.ControlPlane.sln
API_PROJECT ?= src/Quickspaces.ControlPlane.Api/Quickspaces.ControlPlane.Api.csproj
INFRA_PROJECT ?= src/Quickspaces.ControlPlane.Infrastructure/Quickspaces.ControlPlane.Infrastructure.csproj
UNIT_TEST_PROJECT ?= tests/Quickspaces.ControlPlane.Tests/Quickspaces.ControlPlane.Tests.csproj
INTEGRATION_TEST_PROJECT ?= tests/Quickspaces.ControlPlane.Integration.Tests/Quickspaces.ControlPlane.Integration.Tests.csproj
DOCKER_IMAGE ?= quickspaces-control-plane:latest
NUGET_SOURCE ?= https://api.nuget.org/v3/index.json
CONFIG ?= Release

.PHONY: help build clean restore test test-unit test-integration test-coverage lint format format-check quality run debug publish docker-build docker-up docker-down db-migrate setup ci watch pack package

# Default target
help:
	@echo "Build utility targets"
	@echo "======================="
	@echo "  make build              Build the solution"
	@echo "  make restore            Restore dependencies"
	@echo "  make clean              Clean build artifacts"
	@echo "  make run                Run the API server"
	@echo "  make debug              Run with debugger support"
	@echo "  make test               Run all tests"
	@echo "  make test-unit          Run unit tests only"
	@echo "  make test-integration   Run integration tests only"
	@echo "  make test-coverage      Run tests with code coverage"
	@echo "  make lint               Lint code with static analysis"
	@echo "  make format             Format code"
	@echo "  make format-check       Check code formatting"
	@echo "  make quality            Format, lint, and run tests"
	@echo "  make publish            Publish for production"
	@echo "  make docker-build       Build Docker image"
	@echo "  make docker-up          Start Docker containers"
	@echo "  make docker-down        Stop Docker containers"
	@echo "  make db-migrate         Run database migrations"
	@echo "  make watch              Watch and reload in development"

# Restore NuGet packages
restore:
	dotnet restore $(SOLUTION)

# Build the solution
build: restore
	dotnet build $(SOLUTION) --configuration $(CONFIG) --no-restore

# Clean build artifacts
clean:
	dotnet clean $(SOLUTION)
	rm -rf bin obj .vs

# Run unit tests
test-unit: build
	dotnet test $(UNIT_TEST_PROJECT) \
		--configuration $(CONFIG) \
		--no-build \
		--verbosity normal

# Run integration tests (requires Docker)
 test-integration: build
	 if ! command -v docker >/dev/null 2>&1 ; then \
	 	 echo "Docker is not available; skipping integration tests."; \
	 	 exit 0; \
	 fi
	 dotnet test $(INTEGRATION_TEST_PROJECT) \
	 	--configuration $(CONFIG) \
	 	--no-build \
	 	--verbosity normal

# Run unit tests only by default
 test: test-unit

# Lint code with static analysis
lint: build
	dotnet build $(SOLUTION) --configuration $(CONFIG) --no-restore \
		/p:EnableNETAnalyzers=true \
		/p:AnalysisModeAll=AllRules \
		/p:TreatWarningsAsErrors=true

# Format code
format:
	dotnet format $(SOLUTION)

# Check formatting without changes
format-check:
	dotnet format $(SOLUTION) --verify-no-changes

# Quality shortcut: format, lint, and run tests
quality: format lint test

# Run the API server
run: build
	dotnet run --project $(API_PROJECT) --configuration $(CONFIG) --no-build

# Run with debugger support
debug: restore
	dotnet watch run --project $(API_PROJECT)

publish: clean restore
	dotnet publish $(SOLUTION) \
		--configuration $(CONFIG) \
		--no-restore \
		--output ./publish

# Build Docker image
docker-build: publish
	if ! command -v docker >/dev/null 2>&1 ; then \
	 	 echo "Docker is not available; cannot build image."; \
	 	 exit 1; \
	 fi
	docker build -t $(DOCKER_IMAGE) \
		-f Dockerfile .

# Start Docker containers
docker-up:
	if ! command -v docker >/dev/null 2>&1 ; then \
	 	 echo "Docker is not available; cannot start containers."; \
	 	 exit 1; \
	 fi
	docker-compose up -d

# Stop Docker containers
docker-down:
	if ! command -v docker >/dev/null 2>&1 ; then \
	 	 echo "Docker is not available; cannot stop containers."; \
	 	 exit 1; \
	 fi
	docker-compose down

# Run database migrations
db-migrate: build
	dotnet ef database update --project $(INFRA_PROJECT)

setup: restore format
	@echo "✓ Development environment ready"

# Full CI pipeline
ci: clean restore format-check lint test build

# Watch mode for development
watch: restore
	dotnet watch run --project $(API_PROJECT)

pack: build
	mkdir -p artifacts
	dotnet pack $(SOLUTION) --configuration $(CONFIG) --no-restore --output artifacts

package: pack
ifndef GITHUB_OWNER
	$(error GITHUB_OWNER is not set)
endif
ifndef NUGET_API_KEY
	$(error NUGET_API_KEY is not set)
endif
	for pkg in artifacts/*.nupkg; do \
		dotnet nuget push "$${pkg}" --source "$(NUGET_SOURCE)" --api-key "$(NUGET_API_KEY)" --skip-duplicate; \
	done
