# KubeVigil Makefile
# ==================

BINARY_NAME=kubevigil
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
DATE    ?= $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")

LDFLAGS=-ldflags "-X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.date=$(DATE)"

GO=go
GOFLAGS=-trimpath

.PHONY: all build clean test lint fmt help

## help: Show this help message
help:
	@echo "KubeVigil - AI-Powered K8s Watchdog"
	@echo ""
	@echo "Usage:"
	@echo "  make build       Build the binary"
	@echo "  make run         Build and run"
	@echo "  make test        Run tests"
	@echo "  make lint        Run linter"
	@echo "  make fmt         Format code"
	@echo "  make docker      Build Docker image"
	@echo "  make clean       Remove build artifacts"
	@echo "  make init-config Generate default config file"
	@echo ""

## build: Build the kubevigil binary
build:
	$(GO) build $(GOFLAGS) $(LDFLAGS) -o bin/$(BINARY_NAME) ./cmd/kubevigil/

## run: Build and run kubevigil
run: build
	./bin/$(BINARY_NAME) $(ARGS)

## test: Run all tests
test:
	$(GO) test -race -coverprofile=coverage.txt -covermode=atomic ./...

## lint: Run golangci-lint
lint:
	golangci-lint run ./...

## fmt: Format all Go files
fmt:
	$(GO) fmt ./...
	goimports -w .

## docker: Build Docker image
docker:
	docker build -t kubevigil:$(VERSION) -f deploy/docker/Dockerfile .

## docker-compose: Start all services with Docker Compose
docker-compose:
	docker-compose -f deploy/docker-compose.yaml up -d

## clean: Remove build artifacts
clean:
	rm -rf bin/ dist/ coverage.txt

## init-config: Generate default config file
init-config: build
	./bin/$(BINARY_NAME) init

## proto: Generate gRPC code from proto files
proto:
	protoc --go_out=. --go-grpc_out=. proto/*.proto

## all: Format, lint, test, and build
all: fmt lint test build
