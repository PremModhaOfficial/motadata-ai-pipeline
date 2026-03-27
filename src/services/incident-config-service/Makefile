# incident-config-service Makefile
# Usage: make <target>
# All paths are relative to src/services/incident-config-service/

SERVICE  := incident-config-service
BIN_DIR  := bin
BINARY   := $(BIN_DIR)/$(SERVICE)
PKG      := ./cmd/...
SRC_ROOT := ../../../

.PHONY: build test test-unit test-integration test-coverage lint run docker-build clean migrate-up migrate-down

## build: Compile the service binary
build:
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $(BINARY) $(PKG)

## test: Run all tests with race detector
test:
	go test -v -count=1 -race ./...

## test-unit: Run unit tests only (skip integration tags)
test-unit:
	go test -v -count=1 -race -short ./...

## test-integration: Run integration tests (requires running PostgreSQL and NATS)
test-integration:
	go test -v -count=1 -race -run Integration ./...

## test-coverage: Generate coverage report
test-coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

## lint: Run golangci-lint
lint:
	golangci-lint run ./...

## run: Run service locally (requires NATS_URL and DATABASE_URL env vars)
run:
	go run $(PKG)

## docker-build: Build Docker image for this service
docker-build:
	docker build \
		--build-arg SERVICE=$(SERVICE) \
		-t $(SERVICE):latest \
		-f Dockerfile \
		$(SRC_ROOT)

## clean: Remove build artifacts
clean:
	rm -rf $(BIN_DIR)/ coverage.out

## migrate-up: Run database migrations up (requires DATABASE_URL)
migrate-up:
	migrate -path migrations -database "$(DATABASE_URL)" up

## migrate-down: Roll back last database migration
migrate-down:
	migrate -path migrations -database "$(DATABASE_URL)" down 1
