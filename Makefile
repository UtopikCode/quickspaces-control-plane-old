APP_NAME := quickspaces-control-plane
DOCKER_IMAGE ?= ghcr.io/utopikcode/quickspaces-control-plane:latest

.PHONY: help build run test vet docker-build docker-clean

help:
	@echo "Build utility targets"
	@echo "======================="
	@echo "  make build           Build the Go application"
	@echo "  make run             Run the API server"
	@echo "  make test            Run all tests"
	@echo "  make vet             Run go vet"
	@echo "  make docker-build    Build the Docker image"
	@echo "  make docker-clean    Remove build artifacts"

build:
	go mod download
	go build -o bin/$(APP_NAME) ./main.go

run:
	go run ./main.go

test:
	go test ./...

vet:
	go vet ./...

docker-build:
	docker build -t $(DOCKER_IMAGE) .

docker-clean:
	rm -rf bin
