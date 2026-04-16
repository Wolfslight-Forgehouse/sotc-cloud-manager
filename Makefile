export PATH:=/usr/local/go/bin:$(PATH)

BINARY_NAME := swiss-otc-cloud-controller-manager
BIN_DIR := bin
IMAGE := ghcr.io/wolfslight-forgehouse/swiss-otc-cloud-controller-manager
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

default: build

build:
	@echo "Building $(BINARY_NAME) ($(VERSION))"
	@mkdir -p $(BIN_DIR)
	@go build -ldflags="-s -w -X main.version=$(VERSION)" -o $(BIN_DIR)/$(BINARY_NAME) ./cmd/cloud-controller-manager

docker-build:
	@echo "Building Docker image $(IMAGE):$(VERSION)"
	@docker build -t $(IMAGE):$(VERSION) -t $(IMAGE):latest .

docker-push:
	@echo "Pushing $(IMAGE):$(VERSION)"
	@docker push $(IMAGE):$(VERSION)
	@docker push $(IMAGE):latest

test:
	@echo "Running unit tests"
	@go test ./... -v -count=1

fmt:
	@echo "Running go fmt"
	@go fmt ./...

lint:
	@echo "Running golangci-lint"
	@golangci-lint run --timeout=300s

vet:
	@echo "Running go vet"
	@go vet ./...

clean:
	@rm -rf $(BIN_DIR)

.PHONY: build docker-build docker-push test fmt lint vet clean
