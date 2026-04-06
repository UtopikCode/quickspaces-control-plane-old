.PHONY: help build run test test-api test-e2e test-coverage lint fmt clean swagger install-tools

help:
	@echo "Usage:"
	@echo "  make install-tools - Install development tools"
	@echo "  make build         - Build binary"
	@echo "  make run           - Run locally (requires postgres running via docker-compose)"
	@echo "  make test          - Run tests"
	@echo "  make test-api       - Run API package tests"
	@echo "  make test-e2e       - Run API end-to-end tests"
	@echo "  make test-verbose  - Run tests with verbose output"
	@echo "  make test-race     - Run tests with race detector"
	@echo "  make test-coverage - Run tests with coverage report"
	@echo "  make lint          - Run linter (golangci-lint)"
	@echo "  make fmt           - Format code and tidy modules"
	@echo "  make swagger       - Generate Swagger documentation"
	@echo "  make clean         - Clean build artifacts"

install-tools:
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/swaggo/swag/cmd/swag@latest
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
	go run github.com/swaggo/swag/cmd/swag@latest init -g cmd/control-plane/main.go --output docs
