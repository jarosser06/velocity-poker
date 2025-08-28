.PHONY: build test lint clean install deps run-tests coverage help

# Build variables
BINARY_NAME=vp
BUILD_DIR=./bin
MAIN_PATH=./cmd/vp

# Go variables
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOCLEAN=$(GOCMD) clean
GOMOD=$(GOCMD) mod

# Default target
help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Build the binary
build: ## Build the velocity-poker binary
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PATH)
	@echo "Built $(BUILD_DIR)/$(BINARY_NAME)"

# Install dependencies
deps: ## Download and tidy dependencies
	@echo "Installing dependencies..."
	$(GOGET) -d ./...
	$(GOMOD) tidy
	@echo "Dependencies installed"

# Run tests
test: ## Run all tests
	@echo "Running tests..."
	$(GOTEST) -v ./...

# Run tests with coverage
coverage: ## Run tests with coverage report
	@echo "Running tests with coverage..."
	$(GOTEST) -v -race -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run tests with race detection
run-tests: ## Run tests with race detection and verbose output
	@echo "Running tests with race detection..."
	$(GOTEST) -v -race ./...

# Lint the code
lint: ## Run linting checks
	@echo "Running linting checks..."
	@command -v gocritic >/dev/null 2>&1 || { echo "gocritic not installed. Installing..."; go install github.com/go-critic/go-critic/cmd/gocritic@latest; }
	gocritic check ./...

# Format code
fmt: ## Format Go code
	@echo "Formatting code..."
	$(GOCMD) fmt ./...

# Vet code
vet: ## Run go vet
	@echo "Running go vet..."
	$(GOCMD) vet ./...

# Run all quality checks
check: fmt vet lint test ## Run all quality checks (fmt, vet, lint, test)

# Clean build artifacts
clean: ## Clean build artifacts and test cache
	@echo "Cleaning..."
	$(GOCLEAN)
	@rm -rf $(BUILD_DIR)
	@rm -f coverage.out coverage.html
	@echo "Cleaned"

# Install the binary to $GOPATH/bin or $GOBIN
install: ## Install the binary
	@echo "Installing $(BINARY_NAME)..."
	$(GOCMD) install $(MAIN_PATH)
	@echo "Installed $(BINARY_NAME)"

# Development build and install
dev-install: build install ## Build and install for development

# Generate mod file
mod: ## Initialize or update go.mod
	@echo "Updating go.mod..."
	$(GOMOD) tidy
	$(GOMOD) verify

# Run the program with example args
demo: build ## Build and run a demo
	@echo "Running demo..."
	@echo "1. Initialize game:"
	./$(BUILD_DIR)/$(BINARY_NAME) init --scope-level tasks --block-duration 4
	@echo "2. Show rules:"
	./$(BUILD_DIR)/$(BINARY_NAME) rules show
	@echo "3. Start a round:"
	./$(BUILD_DIR)/$(BINARY_NAME) round start
	@echo "4. Round status:"
	./$(BUILD_DIR)/$(BINARY_NAME) round status

# Check if required tools are installed
check-tools: ## Check if required development tools are installed
	@echo "Checking for required tools..."
	@command -v go >/dev/null 2>&1 || { echo "Go is not installed"; exit 1; }
	@echo "Go: $(shell go version)"
	@command -v gocritic >/dev/null 2>&1 || { echo "gocritic not found - will be installed automatically"; }
	@echo "Development tools check complete"

# Quick development cycle
dev: clean deps check build ## Full development cycle: clean, deps, check, build

# Release build with optimizations
release: ## Build optimized release binary
	@echo "Building release binary..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -ldflags="-w -s" -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 $(MAIN_PATH)
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 $(GOBUILD) -ldflags="-w -s" -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 $(MAIN_PATH)
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GOBUILD) -ldflags="-w -s" -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe $(MAIN_PATH)
	@echo "Release binaries built in $(BUILD_DIR)/"
