# Go application Makefile
ROOT_DIR := $(dir $(realpath $(lastword $(MAKEFILE_LIST))))
APP_NAME ?= auth
BINARY_NAME ?= $(ROOT_DIR)bin/$(APP_NAME)
MAIN_PATH ?= $(ROOT_DIR)cmd/$(APP_NAME)
VERSION ?= $(shell git -C $(ROOT_DIR) describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME ?= $(shell date -u '+%Y-%m-%d_%H_%M_%S')
LDFLAGS ?= -ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME)"

# Default target
.DEFAULT_GOAL := build

# Build the application
build:
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(ROOT_DIR)bin
	go build $(LDFLAGS) -o $(BINARY_NAME) $(MAIN_PATH)

# Run without building (if binary exists)
run-only:
	@echo "Running $(APP_NAME)..."
	$(BINARY_NAME)

# Run the application
run: build run-only

# Install dependencies
deps:
	@echo "Installing dependencies..."
	cd $(ROOT_DIR) && go mod download && go mod tidy

# Update dependencies
deps-update:
	@echo "Updating dependencies..."
	cd $(ROOT_DIR) && go get -u ./... && go mod tidy

# Format code
fmt:
	@echo "Formatting code..."
	gofmt -s -w $(ROOT_DIR)
	gofumpt -l -w -s $(ROOT_DIR)
	goimports -l -w $(ROOT_DIR)

# Run linter
lint:
	@echo "Running linter..."
	golangci-lint run --timeout=10m -v $(ROOT_DIR)...

# Running tests
test:
	@echo "Running tests..."
	go test -v -race $(ROOT_DIR)...

# Run test with coverage
test-coverage:
	@echo "Running tests with coverage..."
	go test -v -race -covermode=atomic -coverprofile=$(ROOT_DIR)coverage.out $(ROOT_DIR)...
	go tool cover -html=$(ROOT_DIR)coverage.out -o $(ROOT_DIR)coverage.html
	@echo "Coverage report generated: $(ROOT_DIR)coverage.html"

# Run benchmarks
bench:
	@echo "Running benchmarks..."
	go test -bench=. -run=^$$ $(ROOT_DIR)...

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf $(ROOT_DIR)bin/
	rm -f $(ROOT_DIR)coverage.out $(ROOT_DIR)coverage.html

# Install the application
install: build
	@echo "Installing $(APP_NAME)..."
	go install $(LDFLAGS) $(MAIN_PATH)

# Generate documentation
docs:
	@echo "Generating documentation..."
	godoc -http=:6060

# Show help
help:
	@echo "Available targets:"
	@echo "  build			- Build the application"
	@echo "  run			- Build and run the application"
	@echo "  run-only		- Run the application (without building)"
	@echo "  deps			- Install dependencies"
	@echo "  deps-update	- Update dependencies"
	@echo "  fmt			- Format code"
	@echo "  lint			- Run linter"
	@echo "  test			- Run tests"
	@echo "  test-coverage	- Run tests with coverage report"
	@echo "  bench			- Run benchmarks"
	@echo "  clean			- Clean build artifacts"
	@echo "  install		- Install the application"
	@echo "  docs			- Generate documentation"
	@echo "  help			- Show this help"

# Development workflow
dev: fmt lint test build

# CI/CD workflow
ci: deps fmt lint test build

.PHONY: build run run-only deps deps-update fmt lint test test-coverage bench clean install docs help dev ci
