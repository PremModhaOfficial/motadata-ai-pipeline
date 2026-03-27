# syntax=docker/dockerfile:1.6
# Multi-stage Dockerfile for api-gateway
# Build context: src/  (the directory containing go.mod)
# Usage: docker build --build-arg SERVICE=api-gateway -t api-gateway:latest -f services/api-gateway/Dockerfile .

ARG GO_VERSION=1.26
ARG SERVICE=api-gateway

# ---- Builder ---------------------------------------------------------------
FROM golang:${GO_VERSION}-alpine AS builder

ARG SERVICE
WORKDIR /build

# Download dependencies first (cache-friendly layer)
COPY go.mod go.sum* ./
RUN go mod download

# Copy full source tree
COPY . .

# Compile: static binary, no debug symbols, no CGO
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" \
    -o /bin/service \
    ./services/${SERVICE}/cmd/${SERVICE}/...

# ---- Runtime ---------------------------------------------------------------
FROM gcr.io/distroless/static-debian12:nonroot

ARG SERVICE
LABEL org.opencontainers.image.title="${SERVICE}" \
      org.opencontainers.image.source="https://github.com/motadata/platform" \
      org.opencontainers.image.description="Motadata Platform Foundation — ${SERVICE}"

COPY --from=builder /bin/service /service

USER nonroot:nonroot

EXPOSE 8080

ENTRYPOINT ["/service"]
