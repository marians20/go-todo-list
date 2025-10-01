# Todo API Makefile

.PHONY: build run test clean deps migrate-up migrate-down help

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
BINARY_NAME=todo-api
BINARY_PATH=./$(BINARY_NAME)

# Default target
all: build

## build: Build the application
build:
	$(GOBUILD) -o $(BINARY_NAME) -v .

## run: Build and run the application
run: build
	$(BINARY_PATH)

## test: Run the test script
test:
	@echo "Running API integration tests..."
	@chmod +x test_api.sh
	@./test_api.sh

## clean: Clean build files
clean:
	$(GOCLEAN)
	rm -f $(BINARY_NAME)
	rm -rf ./data/

## deps: Download and tidy dependencies
deps:
	$(GOMOD) download
	$(GOMOD) tidy

## migrate-up: Run database migrations up
migrate-up:
	@echo "Running database migrations..."
	migrate -path ./migrations -database "sqlite3://./data/todos.db" up

## migrate-down: Run database migrations down
migrate-down:
	@echo "Rolling back database migrations..."
	migrate -path ./migrations -database "sqlite3://./data/todos.db" down

## migrate-create: Create a new migration file (usage: make migrate-create NAME=migration_name)
migrate-create:
	@if [ -z "$(NAME)" ]; then echo "Please provide NAME parameter: make migrate-create NAME=your_migration_name"; exit 1; fi
	migrate create -ext sql -dir ./migrations -seq $(NAME)

## dev: Run in development mode with auto-reload (requires air)
dev:
	@which air > /dev/null || (echo "Installing air..." && go install github.com/cosmtrek/air@latest)
	air

## docker-build: Build Docker image
docker-build:
	docker build -t todo-api .

## docker-run: Run Docker container
docker-run:
	docker run -p 8080:8080 todo-api

## lint: Run linting tools
lint:
	@which golangci-lint > /dev/null || (echo "Installing golangci-lint..." && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	golangci-lint run

## format: Format Go code
format:
	go fmt ./...

## security: Run security checks
security:
	@which gosec > /dev/null || (echo "Installing gosec..." && go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest)
	gosec ./...

## mod-check: Verify dependencies
mod-check:
	$(GOMOD) verify
	$(GOMOD) tidy
	git diff --exit-code go.mod go.sum

## coverage: Run tests with coverage
coverage:
	$(GOTEST) -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

## bench: Run benchmarks
bench:
	$(GOTEST) -bench=. -benchmem ./...

## install: Install the binary
install:
	$(GOCMD) install .

## uninstall: Remove the binary
uninstall:
	rm -f $(GOPATH)/bin/$(BINARY_NAME)

## version: Show version info
version:
	@echo "Go version: $(shell go version)"
	@echo "Binary: $(BINARY_NAME)"
	@echo "Build path: $(BINARY_PATH)"

## help: Show this help message
help:
	@echo "Available targets:"
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' | sed -e 's/^/ /'

# Development database setup for testing
setup-test-db:
	@mkdir -p ./data
	@sqlite3 ./data/test.db < ./migrations/001_create_users_table.up.sql
	@sqlite3 ./data/test.db < ./migrations/002_create_todos_table.up.sql
	@echo "Test database created at ./data/test.db"