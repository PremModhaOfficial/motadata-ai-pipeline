# Phase 6: Deployment

## Purpose
Build, validate, and deploy the full Motadata platform stack locally using Docker Compose. This phase ensures all services compile, all images build, all infrastructure starts, and the system is healthy end-to-end.

## One-Click Deployment

```bash
./deploy.sh              # Full deployment (infra + build + services)
./deploy.sh services     # Rebuild and redeploy services only (infra stays running)
./deploy.sh frontend     # Rebuild and redeploy frontend only
./deploy.sh infra        # Start/restart infrastructure only
./deploy.sh status       # Health check all services
./deploy.sh logs [svc]   # Tail logs
./deploy.sh down         # Stop everything
./deploy.sh clean        # Stop + remove volumes (fresh start)

# With observability stack:
OBSERVABILITY=1 ./deploy.sh
```

## Architecture

```
Browser → nginx (:3000) → api-gateway (:8080) → NATS JetStream → backend services → PostgreSQL
                │                    │
                │                    ├── HTTP /v1/* translated to NATS messages
                │                    ├── Reply router on api-gateway._reply.>
                │                    └── NATS response returned as HTTP response
                │
                └── Serves React SPA (index.html + JS/CSS from dist/)
                    Proxies /v1/* → api-gateway:8080
                    Proxies /ws/* → api-gateway:8080 (WebSocket)
```

**API Gateway** is the ONLY HTTP service. It is the HTTP→NATS bridge:
- Receives HTTP requests from frontend (via nginx proxy)
- Publishes to NATS JetStream subject (e.g., `tenant.{id}.identity.user.request.sign-in`)
- Sets `Reply-Subject` header to `api-gateway._reply.{correlationId}`
- Waits for response on reply subject
- Returns response as HTTP

**Frontend** is a React SPA:
- Built by Vite into static assets (dist/)
- Served by nginx on port 3000
- nginx proxies `/v1/*` to api-gateway:8080 (Docker internal DNS)
- All API calls are relative (`/v1/...`), never absolute URLs

## Prerequisites
- Phases 1–4 (Architecture, Detailed Design, Implementation, Testing) must have produced compilable source code for both backend and frontend
- Docker 24+ and Docker Compose v2 must be available
- Go 1.26 must be used in all build artifacts (enforced by `go-version-check.sh`)

## Go Version Constraint
**Go 1.26 is PINNED** across the entire deployment:
- `src/go.mod` declares `go 1.26`
- `Dockerfile.services` uses `ARG GO_VERSION=1.26`
- `.github/workflows/ci.yml` uses `GO_VERSION: "1.26.x"`

## What deploy.sh Does

### Step 1: Pre-Flight Checks
1. Verify `docker` and `docker compose` are available
2. Verify Go 1.26 in go.mod
3. Verify all 6 service entry points exist (`cmd/<service>/main.go`)
4. Verify `src/frontend/package.json` exists

### Step 2: Build Backend
1. `cd src && go mod tidy -e` (sync dependencies)
2. `cd src && go mod vendor` (vendor if needed)
3. `cd src && go build ./...` (verify ALL services compile)

### Step 3: Build Docker Images
1. Build all 6 backend service images using `Dockerfile.services` (multi-stage: Go 1.26 build → distroless runtime)
2. Build frontend image using `src/frontend/Dockerfile` (multi-stage: Node 20 build → nginx serve)

### Step 4: Start Infrastructure (static, rarely rebuilt)
```bash
docker compose up -d postgres nats mailhog
```
Wait for health checks:
- PostgreSQL: `pg_isready` (5s interval)
- NATS: HTTP healthz (5s interval)
- MailHog: API check (10s interval)

### Step 5: Run Init Containers
```bash
docker compose up migrate     # Database migrations (per-service isolation)
docker compose up nats-seed   # NATS KV bucket creation
```
- **migrate**: Creates control-plane DB (`motadata_control`), dev tenant DB (`motadata_tenant_dev`), runs all service migrations
- **nats-seed**: Creates KV buckets (`tenant-connections`, `permission-cache`, `branding-cache`), seeds dev tenant

### Step 6: Start Application Services
```bash
docker compose up -d tenant-service identity-service access-control-service organization-service notification-service api-gateway
docker compose up -d frontend
```
Frontend depends on api-gateway being healthy (health check on `/health`).

### Step 7: Health Verification

| Service | URL | Check |
|---------|-----|-------|
| API Gateway | http://localhost:8080/health | `{"status":"ok"}` |
| Frontend | http://localhost:3000 | 200 |
| PostgreSQL | localhost:5432 | pg_isready |
| NATS | http://localhost:8222/healthz | `ok` |
| MailHog | http://localhost:8025 | 200 |
| Backend services | — | Container running |

### Step 8 (Optional): Observability Stack
When `OBSERVABILITY=1`:
```bash
docker compose --profile observability up -d
```

| Service | URL | Purpose |
|---------|-----|---------|
| OTel Collector | localhost:4317/4318 | OTLP receiver (gRPC/HTTP) |
| Prometheus | http://localhost:9090 | Metrics storage |
| Jaeger | http://localhost:16686 | Trace viewer |
| Loki | http://localhost:3100 | Log aggregation |
| Grafana | http://localhost:3001 | Dashboards (admin/admin) |

When observability is enabled, set `OTLP_ENDPOINT=otel-collector:4317` in service env vars. The deploy.sh handles this automatically.

## Service Ports

| Service | Port | Purpose |
|---------|------|---------|
| API Gateway | 8080 | External API entry point (HTTP→NATS bridge) |
| Frontend | 3000 | React SPA (nginx) |
| PostgreSQL | 5432 | Database |
| NATS | 4222/8222 | Messaging / monitoring |
| MailHog | 8025/1025 | Dev email UI / SMTP |
| Grafana | 3001 | Observability dashboards (optional) |
| Prometheus | 9090 | Metrics (optional) |
| Jaeger | 16686 | Traces (optional) |
| Loki | 3100 | Logs (optional) |
| OTel Collector | 4317/4318 | OTLP receiver (optional) |

## Docker Compose Structure

```
docker-compose.yml
├── Infrastructure (always running, rarely rebuilt)
│   ├── duckdb/duckdb:latest (PG18 + pg_duckdb)
│   ├── nats:2.10-alpine
│   └── mailhog
├── Init containers (run once)
│   ├── migrate (duckdb/duckdb:latest + golang-migrate)
│   └── nats-seed (natsio/nats-box)
├── API Gateway (infrastructure — rarely rebuilt)
│   └── api-gateway (ONLY HTTP service, generic HTTP→NATS proxy)
│       Uses Dockerfile.gateway, source at src/gateway/
├── Application services (rebuilt on code changes)
│   ├── tenant-service
│   ├── identity-service
│   ├── access-control-service
│   ├── organization-service
│   ├── notification-service
│   └── frontend (nginx SPA)
└── Observability (optional, --profile observability)
    ├── otel-collector
    ├── prometheus
    ├── jaeger
    ├── loki
    └── grafana
```

## Rebuilding Only Changed Services

To rebuild only application services without touching infrastructure:
```bash
./deploy.sh services     # Rebuilds all service images + redeploys
./deploy.sh frontend     # Rebuilds frontend image + redeploys
```

Infrastructure (postgres, nats, mailhog) stays running with existing data.

## Failure Handling
- If any service fails to start: `./deploy.sh logs <service-name>`
- If migrations fail: `docker compose logs migrate`
- If NATS seed fails: `docker compose logs nats-seed`
- Fresh start: `./deploy.sh clean` (removes all volumes)
- If OTel disabled (logs show `otel tracing disabled`): set `OBSERVABILITY=1` and redeploy

## Outputs
- `docs/deployment/DEPLOYMENT-REPORT.md` — deployment status, health check results
- All Docker containers running and healthy
