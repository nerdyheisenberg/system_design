# ConfigWave Makefile
# ==================
# Build, test, and development automation for the ConfigWave project.

# Variables
BINARY_SERVER = configwave-server
BINARY_AGENT  = configwave-agent
BINARY_CLI    = cwctl
VERSION       ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME    = $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS       = -ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME)"

GO            = go
GOTEST        = $(GO) test
GOBUILD       = $(GO) build
GOVET         = $(GO) vet
GOMOD         = $(GO) mod

# Proto generation
PROTO_DIR     = api/proto
PROTO_OUT     = api/v1

.PHONY: all build test clean proto lint vet fmt tidy run-server run-agent help

# Default target
all: tidy vet test build

## help: Show this help message
help:
	@echo "ConfigWave Makefile"
	@echo "==================="
	@echo ""
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@sed -n 's/^## //p' $(MAKEFILE_LIST) | column -t -s ':' | sed 's/^/  /'

# ==================
# Build targets
# ==================

## build: Build all binaries
build: build-server build-agent build-cli

## build-server: Build the control plane server
build-server:
	@echo "Building ConfigWave server..."
	$(GOBUILD) $(LDFLAGS) -o bin/$(BINARY_SERVER) ./cmd/server/

## build-agent: Build the data plane agent
build-agent:
	@echo "Building ConfigWave agent..."
	$(GOBUILD) $(LDFLAGS) -o bin/$(BINARY_AGENT) ./cmd/agent/

## build-cli: Build the CLI tool
build-cli:
	@echo "Building cwctl CLI..."
	$(GOBUILD) $(LDFLAGS) -o bin/$(BINARY_CLI) ./cmd/cwctl/

# ==================
# Test targets
# ==================

## test: Run all tests
test:
	@echo "Running tests..."
	$(GOTEST) -v -race -count=1 ./...

## test-short: Run tests without race detector (faster)
test-short:
	@echo "Running tests (short mode)..."
	$(GOTEST) -v -short ./...

## test-cover: Run tests with coverage report
test-cover:
	@echo "Running tests with coverage..."
	$(GOTEST) -v -race -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

## bench: Run benchmarks
bench:
	@echo "Running benchmarks..."
	$(GOTEST) -bench=. -benchmem ./...

# ==================
# Code quality
# ==================

## vet: Run go vet
vet:
	@echo "Running go vet..."
	$(GOVET) ./...

## fmt: Format all Go code
fmt:
	@echo "Formatting code..."
	gofmt -s -w .

## lint: Run golangci-lint (requires golangci-lint installed)
lint:
	@echo "Running linter..."
	golangci-lint run ./...

## tidy: Tidy and verify go.mod
tidy:
	@echo "Tidying go.mod..."
	$(GOMOD) tidy

# ==================
# Proto generation
# ==================

## proto: Generate Go code from Protobuf definitions
proto:
	@echo "Generating protobuf code..."
	@mkdir -p $(PROTO_OUT)
	protoc \
		--proto_path=$(PROTO_DIR) \
		--go_out=$(PROTO_OUT) \
		--go_opt=paths=source_relative \
		--go-grpc_out=$(PROTO_OUT) \
		--go-grpc_opt=paths=source_relative \
		$(PROTO_DIR)/*.proto
	@echo "Protobuf code generated in $(PROTO_OUT)/"

# ==================
# Run targets
# ==================

## run-server: Run the server with in-memory store (development)
run-server: build-server
	@echo "Starting ConfigWave server (memory store)..."
	CONFIGWAVE_LOG_LEVEL=debug ./bin/$(BINARY_SERVER)

## run-server-etcd: Run the server with etcd store
run-server-etcd: build-server
	@echo "Starting ConfigWave server (etcd store)..."
	CONFIGWAVE_STORE_TYPE=etcd CONFIGWAVE_LOG_LEVEL=debug ./bin/$(BINARY_SERVER)

## run-agent: Run the agent
run-agent: build-agent
	@echo "Starting ConfigWave agent..."
	./bin/$(BINARY_AGENT)

# ==================
# Docker targets
# ==================

## docker-build: Build Docker images
docker-build:
	@echo "Building Docker images..."
	docker build -f deploy/docker/Dockerfile.server -t configwave-server:$(VERSION) .
	docker build -f deploy/docker/Dockerfile.agent -t configwave-agent:$(VERSION) .

## docker-up: Start the full stack with Docker Compose
docker-up:
	@echo "Starting full stack..."
	docker-compose -f deploy/docker/docker-compose.yml up -d

## docker-down: Stop the Docker Compose stack
docker-down:
	docker-compose -f deploy/docker/docker-compose.yml down

# ==================
# Cleanup
# ==================

## clean: Remove build artifacts
clean:
	@echo "Cleaning..."
	rm -rf bin/
	rm -f coverage.out coverage.html
	rm -rf $(PROTO_OUT)/*.go
