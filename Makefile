# IsoGuard Makefile

BUILD_DIR = bin

.PHONY: all build build-server build-client \
        build-client-linux build-client-darwin build-client-windows \
        run test clean docker-build docker-run help

all: build

help:
	@echo "IsoGuard Build Tools"
	@echo ""
	@echo "Server:"
	@echo "  make build-server              - Build server binary (linux/amd64)"
	@echo "  make run                       - Build and run server locally"
	@echo ""
	@echo "Client:"
	@echo "  make build-client              - Build client for current platform"
	@echo "  make build-client-linux        - Cross-compile: linux/amd64"
	@echo "  make build-client-darwin       - Cross-compile: darwin/amd64"
	@echo "  make build-client-darwin-arm   - Cross-compile: darwin/arm64 (Apple Silicon)"
	@echo "  make build-client-windows      - Cross-compile: windows/amd64"
	@echo ""
	@echo "Other:"
	@echo "  make test                      - Run all tests"
	@echo "  make clean                     - Remove build artifacts"
	@echo "  make docker-build              - Build Docker image (server)"
	@echo "  make docker-run                - Run server via docker-compose"

# ── Server ────────────────────────────────────────────────────────────────────

build: build-server

build-server:
	@echo "Building IsoGuard server..."
	@mkdir -p $(BUILD_DIR)
	@go build -ldflags="-s -w" -o $(BUILD_DIR)/isoguard-server ./cmd/server
	@echo "Done: $(BUILD_DIR)/isoguard-server"

run: build-server
	@echo "Running IsoGuard server..."
	@./$(BUILD_DIR)/isoguard-server

# ── Client ────────────────────────────────────────────────────────────────────

build-client:
	@echo "Building IsoGuard client (current platform)..."
	@mkdir -p $(BUILD_DIR)
	@go build -ldflags="-s -w" -o $(BUILD_DIR)/isoguard-client ./cmd/client
	@echo "Done: $(BUILD_DIR)/isoguard-client"

build-client-linux:
	@echo "Building IsoGuard client: linux/amd64..."
	@mkdir -p $(BUILD_DIR)
	@GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" \
		-o $(BUILD_DIR)/isoguard-client-linux-amd64 ./cmd/client
	@echo "Done: $(BUILD_DIR)/isoguard-client-linux-amd64"

build-client-darwin:
	@echo "Building IsoGuard client: darwin/amd64..."
	@mkdir -p $(BUILD_DIR)
	@GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" \
		-o $(BUILD_DIR)/isoguard-client-darwin-amd64 ./cmd/client
	@echo "Done: $(BUILD_DIR)/isoguard-client-darwin-amd64"

build-client-darwin-arm:
	@echo "Building IsoGuard client: darwin/arm64 (Apple Silicon)..."
	@mkdir -p $(BUILD_DIR)
	@GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" \
		-o $(BUILD_DIR)/isoguard-client-darwin-arm64 ./cmd/client
	@echo "Done: $(BUILD_DIR)/isoguard-client-darwin-arm64"

build-client-windows: fetch-wintun
	@echo "Building IsoGuard client: windows/amd64..."
	@mkdir -p $(BUILD_DIR)
	@GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" \
		-o $(BUILD_DIR)/isoguard-client-windows-amd64.exe ./cmd/client
	@echo "Done: $(BUILD_DIR)/isoguard-client-windows-amd64.exe"
	@echo "NOTE: ship wintun.dll alongside the .exe (auto-downloaded on first run if missing)"

WINTUN_VERSION = 0.14.1
WINTUN_URL = https://www.wintun.net/builds/wintun-$(WINTUN_VERSION).zip

fetch-wintun:
	@if [ ! -f $(BUILD_DIR)/wintun.dll ]; then \
		echo "Downloading wintun.dll v$(WINTUN_VERSION)..."; \
		mkdir -p $(BUILD_DIR); \
		curl -sL -o /tmp/wintun.zip $(WINTUN_URL); \
		unzip -o -j /tmp/wintun.zip "wintun/bin/amd64/wintun.dll" -d $(BUILD_DIR); \
		rm -f /tmp/wintun.zip; \
		echo "wintun.dll ready in $(BUILD_DIR)/"; \
	fi

build-all-clients: build-client-linux build-client-darwin build-client-darwin-arm build-client-windows
	@echo "All client binaries built in $(BUILD_DIR)/"

# ── Tests & Cleanup ───────────────────────────────────────────────────────────

test:
	@echo "Running tests..."
	@go test ./... -v

vet:
	@go vet ./...

clean:
	@echo "Cleaning up..."
	@rm -rf $(BUILD_DIR)
	@rm -f coverage.out coverage.html
	@go clean -cache

# ── Docker ────────────────────────────────────────────────────────────────────

docker-build:
	@echo "Building Docker image (server)..."
	@docker build -t isoguard:latest .

docker-run:
	@echo "Starting IsoGuard server with docker-compose..."
	@docker-compose up -d

status:
	@docker-compose ps
