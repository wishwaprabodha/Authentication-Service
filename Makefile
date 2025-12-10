# Authentication Service Makefile

.PHONY: help dev prod docker-up docker-down docker-ps docker-logs build test clean

# Default target
help:
	@echo "Available commands:"
	@echo "  dev          - Run application in development mode"
	@echo "  prod         - Run application in production mode"
	@echo "  docker-up    - Start Docker Compose services"
	@echo "  docker-down  - Stop Docker Compose services"
	@echo "  docker-ps    - Show Docker Compose service status"
	@echo "  docker-logs  - Show Docker Compose logs"
	@echo "  dev-up       - Start Docker services and run app in dev mode"
	@echo "  build        - Build the application"
	@echo "  test         - Run all tests"
	@echo "  test-unit    - Run unit tests only"
	@echo "  test-utils   - Run utility function tests"
	@echo "  test-services - Run service layer tests"
	@echo "  test-bench   - Run performance benchmarks"
	@echo "  test-coverage - Run tests with coverage analysis"
	@echo "  test-all     - Run comprehensive test suite with summary"
	@echo "  test-clean   - Clean test artifacts"
	@echo "  clean        - Clean build artifacts"

# Development mode
dev:
	@echo "Starting application in development mode..."
	APP_ENV=development go run cmd/main.go

# Production mode  
prod:
	@echo "Starting application in production mode..."
	APP_ENV=production go run cmd/main.go

# Docker Compose commands
docker-up:
	@echo "Starting Docker Compose services..."
	docker-compose up -d

docker-down:
	@echo "Stopping Docker Compose services..."
	docker-compose down

docker-ps:
	@echo "Docker Compose service status:"
	docker-compose ps

docker-logs:
	@echo "Docker Compose logs:"
	docker-compose logs -f

# Start Docker services and run in development
dev-up: docker-up
	@echo "Waiting for services to be ready..."
	@sleep 10
	@echo "Starting application in development mode..."
	APP_ENV=development go run cmd/main.go

# Build application
build:
	@echo "Building application..."
	go build -o bin/auth-service cmd/main.go

# Test targets
test:
	@echo "Running all tests..."
	go test -v ./...

test-unit:
	@echo "Running unit tests..."
	go test -v ./tests/unit/utils/...
	go test -v ./tests/unit/services/auth_service_test.go

test-coverage:
	@echo "Running tests with coverage..."
	go test -coverprofile=coverage.out -coverpkg=github.com/wishwaprabodha/AuthenticationService/internal/utils -covermode=atomic ./tests/unit/utils/
	go tool cover -html=coverage.out -o coverage.html
	go tool cover -func=coverage.out

test-utils:
	@echo "Testing utility functions..."
	go test -v ./tests/unit/utils/...

test-services:
	@echo "Testing service layer..."
	go test -v ./tests/unit/services/auth_service_test.go

test-bench:
	@echo "Running performance benchmarks..."
	go test -bench=. ./tests/unit/utils/
	go test -bench=. ./tests/unit/services/auth_service_test.go

test-all:
	@echo "Running comprehensive test suite..."
	./run_all_tests.sh

test-clean:
	@echo "Cleaning test artifacts..."
	rm -f coverage.out coverage.html
	rm -f /tmp/utils_test.log /tmp/services_test.log /tmp/benchmark.log

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	go clean

# Install dependencies
deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Lint code (requires golangci-lint to be installed)
lint:
	@echo "Linting code..."
	golangci-lint run

# Development with hot reload (requires air to be installed)
dev-watch:
	@echo "Starting development with hot reload..."
	APP_ENV=development air
