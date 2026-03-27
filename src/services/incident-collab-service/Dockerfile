# incident-collab-service — Multi-stage Dockerfile
# Build context: src/ (where go.mod lives)
# Build: docker build --build-arg SERVICE=incident-collab-service -t incident-collab-service:latest -f src/services/incident-collab-service/Dockerfile src/

ARG GO_VERSION=1.26

# Stage 1: Builder
FROM golang:${GO_VERSION}-alpine AS builder

RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /build

# Cache dependency download layer
COPY go.mod go.sum ./
RUN go mod download

# Copy all source
COPY . .

ARG SERVICE=incident-collab-service
ENV CGO_ENABLED=0 GOOS=linux GOARCH=amd64

RUN go build -trimpath -ldflags="-s -w" \
    -o /bin/${SERVICE} \
    ./services/${SERVICE}/cmd/...

# Stage 2: Runtime
FROM alpine:3.19 AS runtime

RUN apk add --no-cache ca-certificates tzdata && \
    addgroup -S nonroot && adduser -S nonroot -G nonroot

ARG SERVICE=incident-collab-service

COPY --from=builder /bin/${SERVICE} /service
COPY --from=builder /build/services/${SERVICE}/migrations /migrations

USER nonroot:nonroot

ENV NATS_URL=nats://nats:4222 \
    DATABASE_URL="" \
    LOG_LEVEL=info \
    SERVICE_NAME=incident-collab-service

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD ["/service", "-health-check"]

ENTRYPOINT ["/service"]
