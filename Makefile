.PHONY: help build run test test-api test-e2e test-coverage lint fmt clean api generate-client-go generate-client-python

help:
	@echo "Usage:"
	@echo "  make install-tools - Install development tools"
	@echo "  make build         - Build binary"
	@echo "  make run           - Run locally (requires postgres running via docker-compose)"
	@echo "  make test          - Run tests"
	@echo "  make test-api      - Run API package tests"
	@echo "  make test-e2e      - Run API end-to-end tests"
	@echo "  make test-verbose  - Run tests with verbose output"
	@echo "  make test-race     - Run tests with race detector"
	@echo "  make test-coverage - Run tests with coverage report"
	@echo "  make lint          - Run linter (golangci-lint)"
	@echo "  make fmt           - Format code and tidy modules"
	@echo "  make api           - Generate types from OpenAPI spec (ogen)"
	@echo "  make generate-client-go     - Generate Go client library from OpenAPI spec"
	@echo "  make generate-client-python - Generate Python client library from OpenAPI spec"
	@echo "  make clean         - Clean build artifacts"

install-tools:
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/ogen-go/ogen/cmd/ogen@latest
	go install golang.org/x/tools/cmd/goimports@latest

run:
	go run ./cmd/control-plane -addr :8080 -migrate

build:
	go build -o ./bin/control-plane ./cmd/control-plane

test:
	go test ./... -timeout 30s

test-api:
	go test ./internal/api -timeout 30s

test-e2e:
	go test ./internal/api -run TestHandlerE2EHealthAndStatus -v -timeout 30s

test-verbose:
	go test ./... -v -race -timeout 30s

test-coverage:
	go test ./... -v -race -coverprofile=coverage.out -covermode=atomic -timeout 30s
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

lint:
	golangci-lint run

fmt:
	go fmt ./...
	go mod tidy
	go run golang.org/x/tools/cmd/goimports@latest -w .

clean:
	rm -f ./bin/control-plane coverage.out coverage.html

swagger:
	go install github.com/swaggo/swag/cmd/swag@latest
	swag init -g cmd/control-plane/main.go
	@# Add OpenAPI 3.0 components aliases for modern tooling compatibility
	go run ./scripts/swagger_fix.go

api:
	@echo "Unable to generate types from code without an existing OpenAPI spec."
	@echo "Please ensure openapi.yaml is available (from build artifacts or manual generation)."
	@exit 1

swagger:
	@echo "Generating Swagger 2.0 spec for local debugging..."
	go install github.com/swaggo/swag/cmd/swag@latest
	swag init -g cmd/control-plane/main.go --output docs --parseInternal
	@echo "Generated docs/swagger.yaml for debugging"

openapi: swagger
	@echo "OpenAPI/Swagger spec generated at docs/swagger.yaml"
	@echo "Note: This is generated locally and in CI, not committed to source control"

generate-client-go:
	@command -v docker >/dev/null 2>&1 || { echo "Docker is required for openapi-generator"; exit 1; }
	@echo "Generating Go client library from OpenAPI spec..."
	docker run --rm -v ${PWD}:/local openapitools/openapi-generator-cli generate \
		-i /local/docs/swagger.json \
		-g go \
		-o /local/sdk/go \
		--package-name=quickspaces

generate-client-python:
	@command -v docker >/dev/null 2>&1 || { echo "Docker is required for openapi-generator"; exit 1; }
	@echo "Generating Python client library from OpenAPI spec..."
	docker run --rm -v ${PWD}:/local openapitools/openapi-generator-cli generate \
		-i /local/docs/swagger.json \
		-g python \
		-o /local/sdk/python \
		--package-name=quickspaces
