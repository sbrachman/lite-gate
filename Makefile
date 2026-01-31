.PHONY: build run test clean dev migrate-up migrate-down docker-up docker-down ui-build ui-dev ui-test ui-e2e ui-e2e-headed ui-e2e-ui test-all up down

# Load environment variables from .env file
-include .env
CGO_ENABLED=0
export

# Build variables
BINARY_NAME=litegate
BUILD_DIR=./bin

# Go commands
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOMOD=$(GOCMD) mod

# Build the application
build:
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/server

# Run the application
run: build
	$(BUILD_DIR)/$(BINARY_NAME)

# Run in development mode with hot reload (requires air)
dev:
	@which air > /dev/null || go install github.com/air-verse/air@latest
	air

# Run tests
test:
	$(GOTEST) -v -race -cover ./...

# Run tests with coverage report
test-coverage:
	$(GOTEST) -v -race -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html

# Clean build artifacts
clean:
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html

# Download dependencies
deps:
	$(GOMOD) download
	$(GOMOD) tidy

# Run database migrations up
migrate-up:
	@which migrate > /dev/null || go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	migrate -path ./migrations -database "$(DATABASE_URL)" up

# Run database migrations down
migrate-down:
	migrate -path ./migrations -database "$(DATABASE_URL)" down 1

# Start docker services
docker-up:
	docker-compose up -d

# Stop docker services
docker-down:
	docker-compose down

# Start everything for development
dev-start: docker-up
	@echo "Waiting for PostgreSQL to be ready..."
	@sleep 2
	@make migrate-up
	@make dev

# Lint code
lint:
	@which golangci-lint > /dev/null || go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	golangci-lint run

# Generate mocks for testing
mocks:
	@which mockgen > /dev/null || go install github.com/golang/mock/mockgen@latest
	go generate ./...

# Build UI
ui-build:
	cd ui && npm install && npm run build

# Run UI unit tests
ui-test:
	cd ui && npm run test

# Run UI E2E tests
ui-e2e:
	cd ui && npm run test:e2e

# Run UI E2E tests in headed mode (visible browser)
ui-e2e-headed:
	cd ui && npm run test:e2e:headed

# Run UI E2E tests with Playwright UI runner
ui-e2e-ui:
	cd ui && npm run test:e2e:ui

# Run all tests (backend and frontend)
test-all: test ui-test ui-e2e

# ========================================
# Quick start/stop commands
# ========================================

# Start everything (docker + backend + frontend)
up: docker-up
	@echo "Waiting for PostgreSQL to be ready..."
	@sleep 2
	@make migrate-up
	@echo "Starting backend and frontend..."
	@cd ui && npm run dev &
	@go run ./cmd/server
	
# Stop everything (kill servers + stop docker)
down:
	@echo "Stopping all services..."
	@-pkill -f "go run ./cmd/server" 2>/dev/null || true
	@-pkill -f "vite" 2>/dev/null || true
	@-pkill -f "air" 2>/dev/null || true
	@make docker-down
	@echo "All services stopped."
