# Makefile for api-gateway
# Usage: make <target>

SERVICE     := api-gateway
MODULE_ROOT := $(shell cd ../../ && pwd)/src
BIN_DIR     := bin
DATABASE_URL ?= postgres://postgres:postgres@localhost:5432/$(SERVICE)_dev?sslmode=disable

.PHONY: build test test-coverage lint fmt vet run docker-build clean migrate-up migrate-down help

## build: Compile the service binary (CGO_ENABLED=0, -ldflags strip symbols)
build:
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" \
		-o $(BIN_DIR)/$(SERVICE) ./cmd/$(SERVICE)/...

## test: Run tests with race detector
test:
	go test -v -count=1 -race ./...

## test-coverage: Run tests and report per-function coverage
test-coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

## lint: Run golangci-lint
lint:
	golangci-lint run ./...

## fmt: Format source files with gofumpt
fmt:
	gofumpt -l -w .

## vet: Run go vet
vet:
	go vet ./...

## run: Run the service locally
run:
	go run ./cmd/$(SERVICE)/...

## docker-build: Build the Docker image for this service
docker-build:
	docker build \
		--build-arg SERVICE=$(SERVICE) \
		-t $(SERVICE):latest \
		-f Dockerfile \
		../..

## clean: Remove build artifacts
clean:
	rm -rf $(BIN_DIR)/ coverage.out

## migrate-up: Apply all pending migrations (requires DATABASE_URL)
migrate-up:
	migrate -path migrations -database "$(DATABASE_URL)" up

## migrate-down: Roll back last migration (requires DATABASE_URL)
migrate-down:
	migrate -path migrations -database "$(DATABASE_URL)" down 1

## help: Print available targets
help:
	@grep -E '^## ' Makefile | sed 's/## //'
