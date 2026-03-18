---
name: run-deployment
description: >
  Run the Deployment phase. Builds all Docker images, runs Go version checks,
  starts the full stack (backend + frontend + observability), and verifies health.
  Use /run-deployment to deploy the generated system.
user_invocable: true
---

# Run Deployment Phase

You are orchestrating the **Deployment phase**. This builds, deploys, and verifies the full Motadata platform stack locally using Docker Compose.

## Pre-Flight Checks

1. Verify Docker and Docker Compose are available:
   ```bash
   docker --version && docker compose version
   ```
2. Run Go version guardrail:
   ```bash
   cd /home/motadata/nextgen/motadata-ai-pipeline && bash scripts/guardrails/go-version-check.sh
   ```
   If this FAILS, fix the version mismatches before proceeding.
3. Verify backend service entry points exist:
   ```bash
   for svc in api-gateway identity-service tenant-service notification-service; do
     test -f src/cmd/$svc/main.go || echo "MISSING: src/cmd/$svc/main.go"
   done
   ```

## Execution Plan

### Step 1: Vendor Dependencies
```bash
cd src && go mod tidy -e && go mod vendor
```

### Step 2: Compile All Services (verify before Docker build)
```bash
for svc in api-gateway identity-service tenant-service notification-service; do
  go build -mod=vendor ./cmd/$svc/ && echo "OK: $svc" || echo "FAIL: $svc"
done
```
If any service fails to compile, fix the errors before proceeding.

### Step 3: Build Frontend
```bash
cd src/frontend
npm install --legacy-peer-deps --ignore-scripts
npx vite build
```

### Step 4: Build Docker Images
```bash
cd /home/motadata/nextgen/motadata-ai-pipeline
docker compose build
```

### Step 5: Clean Start
```bash
docker compose down -v  # Remove old containers and volumes
docker compose up -d    # Start everything
```

### Step 6: Health Verification
Wait 15 seconds for services to start, then verify:
```bash
sleep 15
echo "API Gateway:" && curl -s http://localhost:8080/healthz
echo "Frontend:" && curl -s -o /dev/null -w "%{http_code}" http://localhost:3000/
echo "Grafana:" && curl -s -o /dev/null -w "%{http_code}" http://localhost:3001/api/health
echo "Prometheus:" && curl -s -o /dev/null -w "%{http_code}" http://localhost:9090/-/healthy
echo "Jaeger:" && curl -s -o /dev/null -w "%{http_code}" http://localhost:16686/
echo "Loki:" && curl -s http://localhost:3100/ready
echo "OTel Collector:" && curl -s -o /dev/null -w "%{http_code}" http://localhost:13133/
echo "NATS:" && curl -s http://localhost:8222/healthz
```

### Step 7: Verify OTel Pipeline
Check that services report `otel tracing enabled`:
```bash
for svc in identity-service tenant-service notification-service api-gateway; do
  echo "$svc:" && docker logs motadata-$svc 2>&1 | grep -o "otel tracing.*"
done
```

Verify Grafana datasources:
```bash
curl -s http://admin:admin@localhost:3001/api/datasources | python3 -c "import sys,json; ds=json.load(sys.stdin); print(f'{len(ds)} datasources: ' + ', '.join(d['name'] for d in ds))"
```

### Step 8: Report Status
Show final `docker compose ps` and summarize:
- Which services are running
- Which health checks pass
- Any services in restart loop
- OTel pipeline status

## Failure Handling
- If a backend service restarts, check `docker logs motadata-<service>` for errors
- Common issues: missing `CONTROL_PLANE_DB_URL`, NATS connection refused, OTel endpoint misconfigured
- If frontend build fails, check npm install errors and vite config
- Run `docker compose down -v` for a clean restart
