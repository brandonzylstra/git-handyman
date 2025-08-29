# Git Handyman Makefile
# Standalone project for creating fixup commits from unstaged changes

# Variables
BINARY_NAME=git-handyman
VERSION=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME=$(shell date +%FT%T%z)
LDFLAGS=-ldflags "-X main.Version=${VERSION} -X main.BuildTime=${BUILD_TIME}"

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOMOD=$(GOCMD) mod
GOFMT=gofmt
GOVET=$(GOCMD) vet

# Default target
.PHONY: all
all: build

# Build the binary
.PHONY: build
build:
	$(GOBUILD) $(LDFLAGS) -o $(BINARY_NAME) -v
	chmod u+x $(BINARY_NAME)

# Build for multiple platforms
.PHONY: build-all
build-all: build-linux build-windows build-darwin

.PHONY: build-linux
build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BINARY_NAME)-linux -v

.PHONY: build-windows
build-windows:
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BINARY_NAME)-windows.exe -v

.PHONY: build-darwin
build-darwin:
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BINARY_NAME)-darwin -v

# Test the application
.PHONY: test
test:
	$(GOTEST) -v ./...

# Run unit tests only
.PHONY: test-unit
test-unit:
	$(GOTEST) -v . -run "^Test.*[^Integration]$$"

# Run integration tests only  
.PHONY: test-integration
test-integration:
	$(GOTEST) -v . -run "TestIntegration"

# Run tests in short mode (skip performance tests)
.PHONY: test-short
test-short:
	$(GOTEST) -v -short ./...

# Run tests with coverage
.PHONY: test-coverage
test-coverage:
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Clean build artifacts
.PHONY: clean
clean:
	$(GOCLEAN)
	rm -f $(BINARY_NAME)
	rm -f $(BINARY_NAME)-linux
	rm -f $(BINARY_NAME)-windows.exe
	rm -f $(BINARY_NAME)-darwin
	rm -f coverage.out
	rm -f coverage.html

# Clean test artifacts and scenarios
.PHONY: clean-tests
clean-tests:
	rm -rf tests/scenarios/*
	rm -f coverage.out coverage.html

# Install dependencies
.PHONY: deps
deps:
	$(GOMOD) download
	$(GOMOD) tidy

# Update dependencies
.PHONY: deps-update
deps-update:
	$(GOMOD) tidy

# Format code
.PHONY: fmt
fmt:
	$(GOFMT) -s -w .

# Lint code
.PHONY: lint
lint:
	@command -v golangci-lint >/dev/null 2>&1 || { echo "Installing golangci-lint..."; go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest; }
	golangci-lint run

# Vet code
.PHONY: vet
vet:
	$(GOVET) ./...

# Check code quality
.PHONY: check
check: fmt vet test

# Install the binary to /usr/local/bin (requires sudo)
.PHONY: install
install: build
	sudo cp $(BINARY_NAME) /usr/local/bin/

# Uninstall the binary from /usr/local/bin (requires sudo)
.PHONY: uninstall
uninstall:
	sudo rm -f /usr/local/bin/$(BINARY_NAME)

# Development build with debug info
.PHONY: dev
dev:
	$(GOBUILD) -gcflags="all=-N -l" -o $(BINARY_NAME)-dev -v

# Run the application with a sample file
.PHONY: run
run: build
	@echo "Usage: ./$(BINARY_NAME) <filename>"
	@echo "Example: ./$(BINARY_NAME) README.md"

# Create release archives
.PHONY: release
release: build-all
	@echo "Creating release archives..."
	@mkdir -p releases
	@tar -czf releases/$(BINARY_NAME)-linux-amd64-$(VERSION).tar.gz $(BINARY_NAME)-linux README.md
	@zip -r releases/$(BINARY_NAME)-windows-amd64-$(VERSION).zip $(BINARY_NAME)-windows.exe README.md
	@tar -czf releases/$(BINARY_NAME)-darwin-amd64-$(VERSION).tar.gz $(BINARY_NAME)-darwin README.md
	@echo "Release archives created in releases/"

# Check if required tools are installed
.PHONY: check-tools
check-tools:
	@echo "Checking for required tools..."
	@command -v git >/dev/null 2>&1 || { echo "Error: git is required but not installed."; exit 1; }
	@command -v go >/dev/null 2>&1 || { echo "Error: go is required but not installed."; exit 1; }
	@echo "All required tools are installed."

# Show help
.PHONY: help
help:
	@echo "Git Handyman Makefile"
	@echo ""
	@echo "Available targets:"
	@echo "  build          - Build the binary"
	@echo "  build-all      - Build for all platforms (Linux, Windows, macOS)"
	@echo "  build-linux    - Build for Linux"
	@echo "  build-windows  - Build for Windows"
	@echo "  build-darwin   - Build for macOS"
	@echo "  test           - Run all tests"
	@echo "  test-unit      - Run unit tests only"
	@echo "  test-integration - Run integration tests only"
	@echo "  test-short     - Run tests in short mode (skip performance tests)"
	@echo "  test-coverage  - Run tests with coverage report"
	@echo "  clean          - Clean build artifacts"
	@echo "  clean-tests    - Clean test artifacts and scenarios"
	@echo "  deps           - Install dependencies"
	@echo "  deps-update    - Update dependencies"
	@echo "  fmt            - Format code"
	@echo "  lint           - Lint code (installs golangci-lint if needed)"
	@echo "  vet            - Vet code"
	@echo "  check          - Run format, vet, and test"
	@echo "  install        - Install binary to /usr/local/bin (requires sudo)"
	@echo "  uninstall      - Remove binary from /usr/local/bin (requires sudo)"
	@echo "  dev            - Build development version with debug symbols"
	@echo "  run            - Show usage example"
	@echo "  release        - Create release archives for all platforms"
	@echo "  check-tools    - Check if required tools are installed"
	@echo "  help           - Show this help message"
	@echo ""
	@echo "Usage:"
	@echo "  make build && ./$(BINARY_NAME) <filename>"

.DEFAULT_GOAL := help
