# Makefile for Agro Marketplace API

# Variables
APP_NAME=agro-marketplace-api
VERSION=1.0.0
BUILD_DIR=build
DOCKER_COMPOSE_LOCAL=docker/docker-compose.local.yml
DOCKER_COMPOSE_PROD=docker/docker-compose.prod.yml
DOCKERFILE_LOCAL=docker/Dockerfile.local
DOCKERFILE_PROD=docker/Dockerfile.prod

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=gofmt
GOLINT=golangci-lint

# Build flags
LDFLAGS=-ldflags="-w -s -X main.version=$(VERSION) -X main.buildTime=$(shell date -u +%Y-%m-%dT%H:%M:%SZ)"

# Colors for output
RED=\033[0;31m
GREEN=\033[0;32m
YELLOW=\033[1;33m
BLUE=\033[0;34m
NC=\033[0m # No Color

# Default target
.DEFAULT_GOAL := help

## help: Show this help message
.PHONY: help
help:
	@echo "$(GREEN)Available commands:$(NC)"
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' | sed -e 's/^/ /'

## setup: Setup development environment
.PHONY: setup
setup:
	@echo "$(BLUE)Setting up development environment...$(NC)"
	@cp .env.example .env
	@$(GOMOD) download
	@$(GOMOD) verify
	@$(GOMOD) tidy
	@echo "$(GREEN)Development environment setup complete!$(NC)"

## build: Build the application
.PHONY: build
build:
	@echo "$(BLUE)Building application...$(NC)"
	@mkdir -p $(BUILD_DIR)
	@$(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(APP_NAME) ./main.go
	@$(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/migrate ./cmd/migrate/main.go
	@$(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/seed ./cmd/seed/main.go
	@$(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/worker ./cmd/worker/main.go
	@echo "$(GREEN)Build complete!$(NC)"

## build-linux: Build for Linux
.PHONY: build-linux
build-linux:
	@echo "$(BLUE)Building for Linux...$(NC)"
	@mkdir -p $(BUILD_DIR)
	@GOOS=linux GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(APP_NAME)-linux ./main.go
	@GOOS=linux GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/migrate-linux ./cmd/migrate/main.go
	@GOOS=linux GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/seed-linux ./cmd/seed/main.go
	@GOOS=linux GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/worker-linux ./cmd/worker/main.go
	@echo "$(GREEN)Linux build complete!$(NC)"

## run: Run the application
.PHONY: run
run:
	@echo "$(BLUE)Starting application...$(NC)"
	@$(GOCMD) run main.go

## run-worker: Run background worker
.PHONY: run-worker
run-worker:
	@echo "$(BLUE)Starting background worker...$(NC)"
	@$(GOCMD) run ./cmd/worker/main.go

## test: Run tests
.PHONY: test
test:
	@echo "$(BLUE)Running tests...$(NC)"
	@$(GOTEST) -v -race -coverprofile=coverage.out ./...
	@echo "$(GREEN)Tests complete!$(NC)"

## test-unit: Run unit tests only
.PHONY: test-unit
test-unit:
	@echo "$(BLUE)Running unit tests...$(NC)"
	@$(GOTEST) -v -race -coverprofile=coverage.out ./tests/unit/...
	@echo "$(GREEN)Unit tests complete!$(NC)"

## test-integration: Run integration tests only
.PHONY: test-integration
test-integration:
	@echo "$(BLUE)Running integration tests...$(NC)"
	@$(GOTEST) -v -race -coverprofile=coverage.out ./tests/integration/...
	@echo "$(GREEN)Integration tests complete!$(NC)"

## test-coverage: Generate test coverage report
.PHONY: test-coverage
test-coverage: test
	@echo "$(BLUE)Generating coverage report...$(NC)"
	@$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)Coverage report generated: coverage.html$(NC)"

## lint: Run linter
.PHONY: lint
lint:
	@echo "$(BLUE)Running linter...$(NC)"
	@$(GOLINT) run ./...
	@echo "$(GREEN)Linting complete!$(NC)"

## format: Format Go code
.PHONY: format
format:
	@echo "$(BLUE)Formatting code...$(NC)"
	@$(GOFMT) -s -w .
	@echo "$(GREEN)Code formatting complete!$(NC)"

## clean: Clean build artifacts
.PHONY: clean
clean:
	@echo "$(BLUE)Cleaning build artifacts...$(NC)"
	@$(GOCLEAN)
	@rm -rf $(BUILD_DIR)
	@rm -f coverage.out coverage.html
	@echo "$(GREEN)Clean complete!$(NC)"

## deps: Download and verify dependencies
.PHONY: deps
deps:
	@echo "$(BLUE)Downloading dependencies...$(NC)"
	@$(GOMOD) download
	@$(GOMOD) verify
	@$(GOMOD) tidy
	@echo "$(GREEN)Dependencies updated!$(NC)"

## docker-build-local: Build local Docker image
.PHONY: docker-build-local
docker-build-local:
	@echo "$(BLUE)Building local Docker image...$(NC)"
	@docker build -f $(DOCKERFILE_LOCAL) -t $(APP_NAME):local .
	@echo "$(GREEN)Local Docker image built!$(NC)"

## docker-build-prod: Build production Docker image
.PHONY: docker-build-prod
docker-build-prod:
	@echo "$(BLUE)Building production Docker image...$(NC)"
	@docker build -f $(DOCKERFILE_PROD) -t $(APP_NAME):$(VERSION) .
	@docker tag $(APP_NAME):$(VERSION) $(APP_NAME):latest
	@echo "$(GREEN)Production Docker image built!$(NC)"

## docker-up: Start all services with Docker Compose (local)
.PHONY: docker-up
docker-up:
	@echo "$(BLUE)Starting all services...$(NC)"
	@docker-compose -f $(DOCKER_COMPOSE_LOCAL) up -d
	@echo "$(GREEN)All services started!$(NC)"

## docker-up-build: Build and start all services
.PHONY: docker-up-build
docker-up-build:
	@echo "$(BLUE)Building and starting all services...$(NC)"
	@docker-compose -f $(DOCKER_COMPOSE_LOCAL) up -d --build
	@echo "$(GREEN)All services built and started!$(NC)"

## docker-down: Stop all services
.PHONY: docker-down
docker-down:
	@echo "$(BLUE)Stopping all services...$(NC)"
	@docker-compose -f $(DOCKER_COMPOSE_LOCAL) down
	@echo "$(GREEN)All services stopped!$(NC)"

## docker-down-volumes: Stop all services and remove volumes
.PHONY: docker-down-volumes
docker-down-volumes:
	@echo "$(BLUE)Stopping all services and removing volumes...$(NC)"
	@docker-compose -f $(DOCKER_COMPOSE_LOCAL) down -v
	@echo "$(GREEN)All services stopped and volumes removed!$(NC)"

## docker-logs: Show logs from all services
.PHONY: docker-logs
docker-logs:
	@docker-compose -f $(DOCKER_COMPOSE_LOCAL) logs -f

## docker-logs-app: Show logs from main application
.PHONY: docker-logs-app
docker-logs-app:
	@docker-compose -f $(DOCKER_COMPOSE_LOCAL) logs -f app

## docker-logs-worker: Show logs from worker
.PHONY: docker-logs-worker
docker-logs-worker:
	@docker-compose -f $(DOCKER_COMPOSE_LOCAL) logs -f worker

## docker-ps: Show running containers
.PHONY: docker-ps
docker-ps:
	@docker-compose -f $(DOCKER_COMPOSE_LOCAL) ps

## docker-exec-app: Execute bash in app container
.PHONY: docker-exec-app
docker-exec-app:
	@docker-compose -f $(DOCKER_COMPOSE_LOCAL) exec app sh

## docker-exec-postgres: Execute bash in postgres container
.PHONY: docker-exec-postgres
docker-exec-postgres:
	@docker-compose -f $(DOCKER_COMPOSE_LOCAL) exec postgres psql -U agro_user -d agro_marketplace

## migrate-up: Run database migrations
.PHONY: migrate-up
migrate-up:
	@echo "$(BLUE)Running database migrations...$(NC)"
	@docker-compose -f $(DOCKER_COMPOSE_LOCAL) --profile migrate up migrate
	@echo "$(GREEN)Database migrations complete!$(NC)"

## migrate-down: Rollback database migrations
.PHONY: migrate-down
migrate-down:
	@echo "$(BLUE)Rolling back database migrations...$(NC)"
	@$(GOCMD) run ./cmd/migrate/main.go --action=down
	@echo "$(GREEN)Database migrations rollback complete!$(NC)"

## seed: Run database seeders
.PHONY: seed
seed:
	@echo "$(BLUE)Running database seeders...$(NC)"
	@docker-compose -f $(DOCKER_COMPOSE_LOCAL) --profile seed up seed
	@echo "$(GREEN)Database seeding complete!$(NC)"

## db-reset: Reset database (drop, create, migrate, seed)
.PHONY: db-reset
db-reset:
	@echo "$(BLUE)Resetting database...$(NC)"
	@$(MAKE) migrate-down
	@$(MAKE) migrate-up
	@$(MAKE) seed
	@echo "$(GREEN)Database reset complete!$(NC)"

## tools-up: Start development tools (adminer, redis-commander, mailhog)
.PHONY: tools-up
tools-up:
	@echo "$(BLUE)Starting development tools...$(NC)"
	@docker-compose -f $(DOCKER_COMPOSE_LOCAL) --profile tools up -d
	@echo "$(GREEN)Development tools started!$(NC)"

## tools-down: Stop development tools
.PHONY: tools-down
tools-down:
	@echo "$(BLUE)Stopping development tools...$(NC)"
	@docker-compose -f $(DOCKER_COMPOSE_LOCAL) --profile tools down
	@echo "$(GREEN)Development tools stopped!$(NC)"

## monitor: Open monitoring dashboards
.PHONY: monitor
monitor:
	@echo "$(GREEN)Opening monitoring dashboards...$(NC)"
	@echo "$(YELLOW)Prometheus: http://localhost:9090$(NC)"
	@echo "$(YELLOW)Grafana: http://localhost:3000 (admin/admin123)$(NC)"
	@echo "$(YELLOW)RabbitMQ: http://localhost:15672 (agro_rabbit/agro_rabbit_password)$(NC)"
	@echo "$(YELLOW)MinIO: http://localhost:9001 (agro_minio_access/agro_minio_secret)$(NC)"

## dev-tools: Open development tools
.PHONY: dev-tools
dev-tools:
	@echo "$(GREEN)Opening development tools...$(NC)"
	@echo "$(YELLOW)Adminer: http://localhost:8081$(NC)"
	@echo "$(YELLOW)Redis Commander: http://localhost:8082$(NC)"
	@echo "$(YELLOW)MailHog: http://localhost:8025$(NC)"

## generate-mocks: Generate mocks for testing
.PHONY: generate-mocks
generate-mocks:
	@echo "$(BLUE)Generating mocks...$(NC)"
	@go install github.com/golang/mock/mockgen@latest
	@mockgen -source=internal/domain/repositories/user_repository.go -destination=tests/mocks/repositories/user_repository_mock.go
	@mockgen -source=internal/domain/repositories/role_repository.go -destination=tests/mocks/repositories/role_repository_mock.go
	@mockgen -source=internal/domain/repositories/permission_repository.go -destination=tests/mocks/repositories/permission_repository_mock.go
	@mockgen -source=internal/domain/services/auth_service.go -destination=tests/mocks/services/auth_service_mock.go
	@mockgen -source=internal/domain/services/user_service.go -destination=tests/mocks/services/user_service_mock.go
	@echo "$(GREEN)Mocks generated!$(NC)"

## security-scan: Run security scan
.PHONY: security-scan
security-scan:
	@echo "$(BLUE)Running security scan...$(NC)"
	@go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest
	@gosec ./...
	@echo "$(GREEN)Security scan complete!$(NC)"

## benchmark: Run benchmark tests
.PHONY: benchmark
benchmark:
	@echo "$(BLUE)Running benchmark tests...$(NC)"
	@$(GOTEST) -bench=. -benchmem ./...
	@echo "$(GREEN)Benchmark tests complete!$(NC)"

## install-tools: Install development tools
.PHONY: install-tools
install-tools:
	@echo "$(BLUE)Installing development tools...$(NC)"
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@go install github.com/golang/mock/mockgen@latest
	@go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest
	@go install github.com/swaggo/swag/cmd/swag@latest
	@echo "$(GREEN)Development tools installed!$(NC)"

## swagger: Generate Swagger documentation
.PHONY: swagger
swagger:
	@echo "$(BLUE)Generating Swagger documentation...$(NC)"
	@swag init -g main.go -o ./docs/api
	@echo "$(GREEN)Swagger documentation generated!$(NC)"

## check: Run all checks (format, lint, test, security)
.PHONY: check
check: format lint test security-scan
	@echo "$(GREEN)All checks passed!$(NC)"

## release: Build release version
.PHONY: release
release: check build-linux
	@echo "$(GREEN)Release build complete!$(NC)"

## full-reset: Complete environment reset
.PHONY: full-reset
full-reset:
	@echo "$(RED)Warning: This will remove all data!$(NC)"
	@echo "$(YELLOW)Are you sure? [y/N]$(NC)"
	@read -r REPLY; \
	if [ "$$REPLY" = "y" ] || [ "$$REPLY" = "Y" ]; then \
		$(MAKE) docker-down-volumes; \
		$(MAKE) clean; \
		$(MAKE) docker-up-build; \
		$(MAKE) migrate-up; \
		$(MAKE) seed; \
		echo "$(GREEN)Full reset complete!$(NC)"; \
	else \
		echo "$(YELLOW)Reset cancelled.$(NC)"; \
	fi