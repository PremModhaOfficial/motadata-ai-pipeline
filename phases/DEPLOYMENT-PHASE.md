# Phase 7: Deployment

## Purpose
Build, validate, and deploy the full Motadata platform stack locally using Docker Compose. This phase ensures all services compile, all images build, all infrastructure starts, and the system is healthy end-to-end.

## Prerequisites
- Phases 1–4 (backend) and Phase 5 (frontend) must have produced compilable source code
- Docker and Docker Compose must be available
- Go 1.26 must be used in all build artifacts (enforced by `go-version-check.sh`)

## Go Version Constraint
**Go 1.26 is PINNED** across the entire deployment:
- `src/go.mod` declares `go 1.26`
- `Dockerfile.services` uses `ARG GO_VERSION=1.26`
- `.github/workflows/ci.yml` uses `GO_VERSION: "1.26.x"`
- All skills and agent references use Go 1.26+

The `scripts/guardrails/go-version-check.sh` guardrail enforces this. It runs as a pre-deployment gate.

## Execution Steps

### Step 1: Pre-Flight Checks
1. Run `scripts/guardrails/go-version-check.sh` — verify Go 1.26 across all artifacts
2. Verify `docker` and `docker compose` are available
3. Verify all 4 backend service cmd/ entry points exist
4. Verify frontend `dist/` is built (or can be built)

### Step 2: Vendor Dependencies
```bash
cd src && go mod tidy -e && go mod vendor
```

### Step 3: Compile All Services
```bash
for svc in api-gateway identity-service tenant-service notification-service; do
  go build -mod=vendor ./cmd/$svc/ || exit 1
done
```

### Step 4: Build Frontend
```bash
cd src/frontend && npm install --legacy-peer-deps --ignore-scripts && npx vite build
```

### Step 5: Build Docker Images
```bash
docker compose build
```
All backend services use `Dockerfile.services` with `GO_VERSION=1.26`. Frontend uses `src/frontend/Dockerfile`.

### Step 6: Start Infrastructure
```bash
docker compose up -d postgres nats mailhog prometheus jaeger loki grafana otel-collector
```
Wait for postgres and nats healthchecks, then:
```bash
docker compose up -d migrations nats-seed
```

### Step 7: Start Application Services
```bash
docker compose up -d tenant-service identity-service notification-service api-gateway frontend
```

### Step 8: Health Verification
| Service | Check | Expected |
|---------|-------|----------|
| API Gateway | `curl http://localhost:8080/healthz` | `{"status":"ok"}` |
| Frontend | `curl -o /dev/null -w "%{http_code}" http://localhost:3000/` | 200 |
| Grafana | `curl -o /dev/null -w "%{http_code}" http://localhost:3001/api/health` | 200 |
| Prometheus | `curl -o /dev/null -w "%{http_code}" http://localhost:9090/-/healthy` | 200 |
| Jaeger | `curl -o /dev/null -w "%{http_code}" http://localhost:16686/` | 200 |
| Loki | `curl http://localhost:3100/ready` | `ready` |
| OTel Collector | `curl -o /dev/null -w "%{http_code}" http://localhost:13133/` | 200 |
| NATS | `curl http://localhost:8222/healthz` | `{"status":"ok"}` |
| PostgreSQL | `pg_isready -h localhost -p 5432` | accepting connections |

### Step 9: Verify OTel Pipeline
- Check service logs for `otel tracing enabled` (not `disabled`)
- Verify Grafana has 3 datasources: Prometheus, Jaeger, Loki

## Service Ports

| Service | Port | Purpose |
|---------|------|---------|
| API Gateway | 8080 | External API entry point |
| Frontend | 3000 | React SPA |
| Grafana | 3001 | Observability dashboards |
| Prometheus | 9090 | Metrics |
| Jaeger | 16686 | Trace viewer |
| Loki | 3100 | Log aggregation |
| OTel Collector | 4317/4318 | OTLP gRPC/HTTP receiver |
| NATS | 4222/8222 | Messaging / monitoring |
| PostgreSQL | 5432 | Database |
| MailHog | 8025/1025 | Dev email UI / SMTP |

## Outputs
- `docs/deployment/DEPLOYMENT-REPORT.md` — deployment status, health check results
- All Docker containers running and healthy

## Failure Handling
- If any service fails to start, check `docker logs <container>` for the specific error
- If OTel is disabled (logs show `otel tracing disabled`), verify `OTEL_ENABLED=true` and `OTEL_EXPORTER_OTLP_ENDPOINT` in docker-compose.yml
- If migrations fail, check PostgreSQL connectivity and migration file syntax
- Run `docker compose down -v` to start fresh with clean volumes
