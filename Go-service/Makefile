.PHONY: help build run test clean dev

help:
	@echo "Available commands:"
	@echo "  make build       - Build the Go service binary"
	@echo "  make run         - Run the Go service"
	@echo "  make dev         - Run the service with hot reload (requires air)"
	@echo "  make test        - Run all tests"
	@echo "  make clean       - Clean build artifacts"
	@echo "  make fmt         - Format code"
	@echo "  make lint        - Run linter"
	@echo "  make deps        - Install/update dependencies"

build:
	@echo "Building Go service..."
	go build -o bin/go-service ./cmd/server

run: build
	@echo "Starting Go service..."
	./bin/go-service

dev:
	@echo "Running with hot reload..."
	air

test:
	@echo "Running tests..."
	go test -v -cover ./...

clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	go clean

fmt:
	@echo "Formatting code..."
	go fmt ./...

lint:
	@echo "Running linter..."
	golangci-lint run ./...

deps:
	@echo "Updating dependencies..."
	go mod tidy
	go mod download
