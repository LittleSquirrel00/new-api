# New API Makefile

# Variables
APP_NAME := new-api
VERSION := $(shell git describe --tags --always --dirty)
BUILD_TIME := $(shell date -u '+%Y-%m-%d_%H:%M:%S')
GO_VERSION := $(shell go version | awk '{print $$3}')
LDFLAGS := -ldflags "-X main.version=$(VERSION) -X main.build=$(BUILD_TIME)"

# Build directories
BUILD_DIR := build
DIST_DIR := dist

# Go parameters
GOCMD := go
GOBUILD := $(GOCMD) build
GOCLEAN := $(GOCMD) clean
GOTEST := $(GOCMD) test
GOGET := $(GOCMD) get
GOMOD := $(GOCMD) mod
GOFMT := $(GOCMD) fmt
GOVET := $(GOCMD) vet

# Wire parameters
WIRE := wire
WIRE_CMD := $(WIRE) ./internal/wire

# Swagger parameters
SWAG := swag
SWAG_CMD := $(SWAG) init -g cmd/main.go -o docs

# Docker parameters
DOCKER := docker
DOCKER_BUILD := $(DOCKER) build
DOCKER_RUN := $(DOCKER) run
DOCKER_TAG := $(DOCKER) tag

# Default target
.PHONY: all
all: clean wire build

# Help target
.PHONY: help
help:
	@echo "Available targets:"
	@echo "  build       - Build the application"
	@echo "  build-core  - Build the application in core mode"
	@echo "  build-full  - Build the application in full mode"
	@echo "  clean       - Clean build artifacts"
	@echo "  test        - Run tests"
	@echo "  test-race   - Run tests with race detection"
	@echo "  test-coverage - Run tests with coverage"
	@echo "  fmt         - Format code"
	@echo "  vet         - Run go vet"
	@echo "  lint        - Run linter"
	@echo "  wire        - Generate wire dependency injection code"
	@echo "  swagger     - Generate swagger documentation"
	@echo "  docker      - Build Docker image"
	@echo "  docker-core - Build Docker image for core mode"
	@echo "  run         - Run the application"
	@echo "  run-core    - Run the application in core mode"
	@echo "  deps        - Download dependencies"
	@echo "  deps-update - Update dependencies"
	@echo "  deps-tidy   - Tidy dependencies"

# Build targets
.PHONY: build
build: wire
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(APP_NAME) ./cmd

.PHONY: build-core
build-core: wire
	@echo "Building $(APP_NAME) in core mode..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) $(LDFLAGS) -tags core -o $(BUILD_DIR)/$(APP_NAME)-core ./cmd

.PHONY: build-full
build-full: wire
	@echo "Building $(APP_NAME) in full mode..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) $(LDFLAGS) -tags full -o $(BUILD_DIR)/$(APP_NAME)-full ./cmd

# Clean target
.PHONY: clean
clean:
	@echo "Cleaning build artifacts..."
	$(GOCLEAN)
	rm -rf $(BUILD_DIR)
	rm -rf $(DIST_DIR)
	rm -f internal/wire/wire_gen.go

# Test targets
.PHONY: test
test:
	@echo "Running tests..."
	$(GOTEST) -v ./...

.PHONY: test-race
test-race:
	@echo "Running tests with race detection..."
	$(GOTEST) -race -v ./...

.PHONY: test-coverage
test-coverage:
	@echo "Running tests with coverage..."
	$(GOTEST) -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Code quality targets
.PHONY: fmt
fmt:
	@echo "Formatting code..."
	$(GOFMT) ./...

.PHONY: vet
vet:
	@echo "Running go vet..."
	$(GOVET) ./...

.PHONY: lint
lint:
	@echo "Running linter..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not found, installing..."; \
		curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $$(go env GOPATH)/bin v1.54.2; \
		golangci-lint run; \
	fi

# Wire target
.PHONY: wire
wire:
	@echo "Generating wire dependency injection code..."
	@if command -v wire >/dev/null 2>&1; then \
		$(WIRE_CMD); \
	else \
		echo "wire not found, installing..."; \
		$(GOGET) github.com/google/wire/cmd/wire@latest; \
		$(WIRE_CMD); \
	fi

# Swagger target
.PHONY: swagger
swagger:
	@echo "Generating swagger documentation..."
	@if command -v swag >/dev/null 2>&1; then \
		$(SWAG_CMD); \
	else \
		echo "swag not found, installing..."; \
		$(GOGET) github.com/swaggo/swag/cmd/swag@latest; \
		$(SWAG_CMD); \
	fi

# Docker targets
.PHONY: docker
docker:
	@echo "Building Docker image..."
	$(DOCKER_BUILD) -t $(APP_NAME):$(VERSION) .
	$(DOCKER_TAG) $(APP_NAME):$(VERSION) $(APP_NAME):latest

.PHONY: docker-core
docker-core:
	@echo "Building Docker image for core mode..."
	$(DOCKER_BUILD) -f Dockerfile.core -t $(APP_NAME)-core:$(VERSION) .
	$(DOCKER_TAG) $(APP_NAME)-core:$(VERSION) $(APP_NAME)-core:latest

# Run targets
.PHONY: run
run: build
	@echo "Running $(APP_NAME)..."
	./$(BUILD_DIR)/$(APP_NAME)

.PHONY: run-core
run-core: build-core
	@echo "Running $(APP_NAME) in core mode..."
	./$(BUILD_DIR)/$(APP_NAME)-core

# Dependencies targets
.PHONY: deps
deps:
	@echo "Downloading dependencies..."
	$(GOMOD) download

.PHONY: deps-update
deps-update:
	@echo "Updating dependencies..."
	$(GOMOD) get -u ./...

.PHONY: deps-tidy
deps-tidy:
	@echo "Tidying dependencies..."
	$(GOMOD) tidy

# Development targets
.PHONY: dev
dev:
	@echo "Starting development server..."
	$(GOCMD) run ./cmd

.PHONY: dev-core
dev-core:
	@echo "Starting development server in core mode..."
	$(GOCMD) run -tags core ./cmd

# Release targets
.PHONY: release
release: clean test build
	@echo "Creating release packages..."
	@mkdir -p $(DIST_DIR)
	@cp $(BUILD_DIR)/$(APP_NAME) $(DIST_DIR)/
	@cp configs/config.yaml $(DIST_DIR)/
	@cp configs/config-core.yaml $(DIST_DIR)/
	@cp README.md $(DIST_DIR)/
	@echo "Release packages created in $(DIST_DIR)/"

# Install targets
.PHONY: install
install: build
	@echo "Installing $(APP_NAME)..."
	cp $(BUILD_DIR)/$(APP_NAME) /usr/local/bin/

.PHONY: uninstall
uninstall:
	@echo "Uninstalling $(APP_NAME)..."
	rm -f /usr/local/bin/$(APP_NAME)

# Info target
.PHONY: info
info:
	@echo "Application: $(APP_NAME)"
	@echo "Version: $(VERSION)"
	@echo "Build Time: $(BUILD_TIME)"
	@echo "Go Version: $(GO_VERSION)"
	@echo "Build Directory: $(BUILD_DIR)"
	@echo "Distribution Directory: $(DIST_DIR)"