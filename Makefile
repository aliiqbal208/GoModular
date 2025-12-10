.PHONY: help build run test clean migration-up migration-down migration-create seed docker-up docker-down

# Variables
APP_NAME=gomodular
DOCKER_IMAGE=${APP_NAME}:latest
MIGRATION_NAME?=

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Build the application
	@echo "Building ${APP_NAME}..."
	@go build -o bin/${APP_NAME} main.go
	@echo "Build complete!"

run: ## Run the application
	@go run main.go api

dev: ## Run with hot reload (requires air)
	@air

test: ## Run tests
	@echo "Running tests..."
	@go test -v -cover ./...

test-coverage: ## Run tests with coverage report
	@echo "Running tests with coverage..."
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

clean: ## Clean build artifacts
	@echo "Cleaning..."
	@rm -rf bin/
	@rm -f coverage.out coverage.html
	@echo "Clean complete!"

install-deps: ## Install dependencies
	@echo "Installing dependencies..."
	@go mod download
	@go mod tidy

migration-create: ## Create a new migration (usage: make migration-create MIGRATION_NAME=create_users_table)
	@if [ -z "$(MIGRATION_NAME)" ]; then \
		echo "Error: MIGRATION_NAME is required. Usage: make migration-create MIGRATION_NAME=your_migration_name"; \
		exit 1; \
	fi
	@go run main.go db migrate create -n "$(MIGRATION_NAME)"

migration-up: ## Run pending migrations
	@echo "Running migrations..."
	@go run main.go db migrate up

migration-down: ## Rollback last migration
	@echo "Rolling back last migration..."
	@go run main.go db migrate down

seed: ## Seed the database
	@echo "Seeding database..."
	@go run main.go db seed

docker-build: ## Build docker image
	@echo "Building Docker image..."
	@docker build -t ${DOCKER_IMAGE} .

docker-up: ## Start services with docker-compose
	@echo "Starting services..."
	@docker-compose up -d

docker-down: ## Stop services
	@echo "Stopping services..."
	@docker-compose down

docker-logs: ## View docker logs
	@docker-compose logs -f

lint: ## Run linter
	@echo "Running linter..."
	@golangci-lint run ./...

format: ## Format code
	@echo "Formatting code..."
	@go fmt ./...
	@goimports -w .

tidy: ## Tidy go modules
	@go mod tidy

install-tools: ## Install development tools
	@echo "Installing development tools..."
	@go install github.com/cosmtrek/air@latest
	@go install golang.org/x/tools/cmd/goimports@latest
	@echo "Tools installed!"

.DEFAULT_GOAL := help
