# IsoGuard Makefile

BINARY_NAME=isoguard
BUILD_DIR=bin

.PHONY: all build run test clean docker-build docker-run help

# Default target
all: build

help:
	@echo "IsoGuard Build Tools"
	@echo ""
	@echo "Usage:"
	@echo "  make build         - Build the application"
	@echo "  make run           - Run the application locally"
	@echo "  make test          - Run all tests"
	@echo "  make docker-build  - Build docker image"
	@echo "  make docker-run    - Run application using docker-compose"
	@echo "  make clean         - Clean build artifacts"

# Build the application
build:
	@echo "Building IsoGuard..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(BINARY_NAME) cmd/server/main.go
	@echo "Done: $(BUILD_DIR)/$(BINARY_NAME)"

# Run the application
run: build
	@echo "Running IsoGuard..."
	@./$(BUILD_DIR)/$(BINARY_NAME)

# Run tests
test:
	@echo "Running tests..."
	@go test ./... -v

# Clean build files
clean:
	@echo "Cleaning up..."
	@rm -rf $(BUILD_DIR)
	@rm -f coverage.out coverage.html
	@go clean -cache

# Docker build
docker-build:
	@echo "Building Docker image..."
	@docker build -t isoguard:latest .

# Docker run
docker-run:
	@echo "Starting IsoGuard with docker-compose..."
	@docker-compose up -d

# Show current status
status:
	@docker-compose ps
