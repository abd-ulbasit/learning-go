# Task Manager Makefile
# 🧠 Go Refresher - Makefiles:
# Makefiles help automate common development tasks
# Each target is a command you can run with 'make <target>'

.PHONY: help build run test clean docker-up docker-down install-deps lint fmt

# Default target
help: ## Show this help message
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-15s %s\n", $$1, $$2}'

# Build the application
build: ## Build the task manager binary
	@echo "Building task-manager..."
	go build -o bin/task-manager .

# Run the application
run: ## Run the application (same as 'go run .')
	@echo "Running task-manager..."
	go run .

# Install dependencies
install-deps: ## Install Go dependencies
	@echo "Installing dependencies..."
	go mod tidy
	go mod download

# Run tests
test: ## Run all tests
	@echo "Running tests..."
	go test -v ./...

# Run tests with coverage
test-coverage: ## Run tests with coverage report
	@echo "Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Lint code
lint: ## Run linter
	@echo "Running linter..."
	golangci-lint run

# Format code
fmt: ## Format Go code
	@echo "Formatting code..."
	go fmt ./...
	goimports -w .

# Clean build artifacts
clean: ## Clean build artifacts and temporary files
	@echo "Cleaning..."
	rm -rf bin/
	rm -f coverage.out coverage.html
	rm -f task-manager

# Docker commands
docker-up: ## Start PostgreSQL and Redis using Docker Compose
	@echo "Starting database services..."
	docker-compose up -d postgres redis

docker-down: ## Stop all Docker Compose services
	@echo "Stopping all services..."
	docker-compose down

docker-logs: ## Show Docker Compose logs
	docker-compose logs -f

# Database commands
db-migrate: ## Run database migrations
	@echo "Running database migrations..."
	go run . --help > /dev/null 2>&1 || true  # This will trigger migration during init

db-seed: ## Seed database with sample data
	@echo "Seeding database..."
	go run -ldflags "-X main.seedMode=true" .

db-reset: ## Reset database (WARNING: This will delete all data!)
	@echo "Resetting database..."
	docker-compose exec postgres psql -U postgres -d taskmanager -c "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"
	$(MAKE) db-migrate

# Development commands
dev-setup: ## Set up development environment
	@echo "Setting up development environment..."
	$(MAKE) install-deps
	$(MAKE) docker-up
	@echo "Waiting for database to be ready..."
	@sleep 5
	$(MAKE) db-migrate
	@echo "Development environment ready!"

dev-run: docker-up ## Start development environment and run app
	@sleep 3  # Wait for database to be ready
	$(MAKE) run

# Install development tools
install-tools: ## Install development tools
	@echo "Installing development tools..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install golang.org/x/tools/cmd/goimports@latest

# Release commands
build-all: ## Build for multiple platforms
	@echo "Building for multiple platforms..."
	GOOS=linux GOARCH=amd64 go build -o bin/task-manager-linux-amd64 .
	GOOS=darwin GOARCH=amd64 go build -o bin/task-manager-darwin-amd64 .
	GOOS=darwin GOARCH=arm64 go build -o bin/task-manager-darwin-arm64 .
	GOOS=windows GOARCH=amd64 go build -o bin/task-manager-windows-amd64.exe .

# Example commands for users
examples: ## Show example commands
	@echo "Example commands:"
	@echo "  make build && ./bin/task-manager add 'Learn Go' --priority high"
	@echo "  make build && ./bin/task-manager list"
	@echo "  make build && ./bin/task-manager list --status pending"
	@echo "  make build && ./bin/task-manager list --stats"
