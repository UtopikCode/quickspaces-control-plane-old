.PHONY: help build run test test-coverage clean swagger

help:
	@echo "Usage:"
	@echo "  make build         - Build binary"
	@echo "  make run           - Run locally (requires postgres running via docker-compose)"
	@echo "  make test          - Run tests"
	@echo "  make test-coverage - Run tests with coverage report"
	@echo "  make swagger       - Generate Swagger documentation"
	@echo "  make clean         - Clean build artifacts"

run:
	go run ./cmd/control-plane -addr :8080 -migrate

build:
	go build -o ./bin/control-plane ./cmd/control-plane

test:
	go test ./... -v

test-coverage:
	go test ./... -v -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

clean:
	rm -f ./bin/control-plane coverage.out coverage.html

swagger:
	go run github.com/swaggo/swag/cmd/swag@latest init -g cmd/control-plane/main.go --output docs
