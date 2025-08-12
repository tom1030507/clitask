# Makefile for clitask project

# Variables
BINARY_NAME=clitask
COVERAGE_FILE=coverage.out

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# Build the binary
build:
	$(GOBUILD) -o $(BINARY_NAME) -v ./cmd/clitask

# Run tests
test:
	$(GOTEST) -v ./...

# Run tests with coverage
test-coverage:
	$(GOTEST) -v -cover ./...

# Generate coverage report
coverage:
	$(GOTEST) -coverprofile=$(COVERAGE_FILE) ./internal/todo ./internal/habit ./internal/storage ./internal/export
	$(GOCMD) tool cover -html=$(COVERAGE_FILE)

# Run specific package tests
test-todo:
	$(GOTEST) -v ./internal/todo

test-habit:
	$(GOTEST) -v ./internal/habit

test-storage:
	$(GOTEST) -v ./internal/storage

# Clean build artifacts
clean:
	$(GOCLEAN)
	rm -f $(BINARY_NAME)
	rm -f $(COVERAGE_FILE)

# Install dependencies
deps:
	$(GOMOD) download
	$(GOMOD) tidy

# Run the application
run: build
	./$(BINARY_NAME)

# Run with init
init: build
	./$(BINARY_NAME) init

# Cross compilation
build-all:
	GOOS=windows GOARCH=amd64 $(GOBUILD) -o $(BINARY_NAME).exe -v ./cmd/clitask
	GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(BINARY_NAME)-linux -v ./cmd/clitask
	GOOS=darwin GOARCH=amd64 $(GOBUILD) -o $(BINARY_NAME)-mac -v ./cmd/clitask

# Format code
fmt:
	$(GOCMD) fmt ./...

# Vet code
vet:
	$(GOCMD) vet ./...

# Run linter (requires golangci-lint)
lint:
	golangci-lint run

# Run all checks
check: fmt vet test

.PHONY: build test test-coverage coverage test-todo test-habit test-storage clean deps run init build-all fmt vet lint check
