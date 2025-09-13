# Variables
APP_NAME=crowdfunding-gateway
DOCKER_IMAGE=$(APP_NAME):latest
DOCKER_CONTAINER=$(APP_NAME)-container

# Go related variables
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# Build info
BUILD_DIR=build
MAIN_PATH=cmd/server/main.go

.PHONY: help build run clean test deps docker-build docker-run docker-stop swagger install dev prod

help: ## Show this help message
	@echo 'Management commands for $(APP_NAME):'
	@echo
	@echo 'Usage:'
	@echo '    make build           Compile the project'
	@echo '    make run             Run the application'
	@echo '    make clean           Clean build files'
	@echo '    make test            Run tests'
	@echo '    make deps            Download dependencies'
	@echo '    make swagger         Generate swagger documentation'
	@echo '    make install         Install the application'
	@echo '    make dev             Run in development mode'
	@echo '    make prod            Run in production mode'
	@echo '    make docker-build    Build docker image'
	@echo '    make docker-run      Run docker containers'
	@echo '    make docker-stop     Stop docker containers'
	@echo

build: ## Build the application
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@$(GOBUILD) -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_PATH)
	@echo "Build completed: $(BUILD_DIR)/$(APP_NAME)"

run: ## Run the application
	@echo "Running $(APP_NAME)..."
	@$(GOBUILD) -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_PATH)
	@./$(BUILD_DIR)/$(APP_NAME)

clean: ## Clean build files
	@echo "Cleaning..."
	@$(GOCLEAN)
	@rm -rf $(BUILD_DIR)
	@echo "Clean completed"

test: ## Run tests
	@echo "Running tests..."
	@$(GOTEST) -v ./...

deps: ## Download dependencies
	@echo "Downloading dependencies..."
	@$(GOMOD) download
	@$(GOMOD) tidy

swagger: ## Generate swagger documentation
	@echo "Generating swagger documentation..."
	@which swag || go install github.com/swaggo/swag/cmd/swag@latest
	@swag init -g cmd/server/main.go -o docs/

install: deps ## Install the application
	@echo "Installing $(APP_NAME)..."
	@$(GOBUILD) -o $(GOPATH)/bin/$(APP_NAME) $(MAIN_PATH)
	@echo "Installation completed"

dev: ## Run in development mode with live reload
	@echo "Running in development mode..."
	@which air || go install github.com/cosmtrek/air@latest
	@air

prod: build ## Run in production mode
	@echo "Running in production mode..."
	@APP_ENV=production ./$(BUILD_DIR)/$(APP_NAME)

docker-build: ## Build docker image
	@echo "Building Docker image..."
	@docker build -t $(DOCKER_IMAGE) .
	@echo "Docker image built: $(DOCKER_IMAGE)"

docker-run: ## Run docker containers
	@echo "Starting Docker containers..."
	@docker-compose up --build -d
	@echo "Containers started. API available at http://localhost:8080"
	@echo "Swagger docs available at http://localhost:8080/swagger/index.html"
	@echo "pgAdmin available at http://localhost:5050 (admin@example.com/admin)"
	@echo "Redis Commander available at http://localhost:8081"

docker-stop: ## Stop docker containers
	@echo "Stopping Docker containers..."
	@docker-compose down
	@echo "Containers stopped"

docker-logs: ## Show docker logs
	@docker-compose logs -f

docker-clean: ## Clean docker containers and images
	@echo "Cleaning Docker containers and images..."
	@docker-compose down -v --rmi all --remove-orphans
	@echo "Docker cleanup completed"

lint: ## Run linter
	@echo "Running linter..."
	@which golangci-lint || go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@golangci-lint run

fmt: ## Format code
	@echo "Formatting code..."
	@go fmt ./...

vet: ## Run go vet
	@echo "Running go vet..."
	@go vet ./...

check: lint vet test ## Run all checks

# Database related commands
db-migrate: ## Run database migrations
	@echo "Running database migrations..."
	@$(GOBUILD) -o $(BUILD_DIR)/migrate cmd/migrate/main.go
	@./$(BUILD_DIR)/migrate

db-seed: ## Seed database with sample data
	@echo "Seeding database..."
	@$(GOBUILD) -o $(BUILD_DIR)/seed cmd/seed/main.go
	@./$(BUILD_DIR)/seed

# Docker development
docker-dev: ## Run development environment with docker
	@echo "Starting development environment..."
	@docker-compose -f docker-compose.dev.yml up --build

# Help target
.DEFAULT_GOAL := help
