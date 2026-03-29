# data-access-layer

Centralized database access layer — the sole PostgreSQL client for the entire platform.

## Purpose

The data-access-layer (DAL) is infrastructure, not a domain service. It owns all PostgreSQL connections and is the only service that imports `pgx`/`pgxpool`. Entity services build a `QueryStruct` DSL object, serialize it to MsgPack, and send it to DAL via NATS request-reply. DAL parses the QueryStruct, compiles it to parameterized SQL, routes to OLTP or DuckDB (analytics), executes against the tenant's schema, and returns column-oriented MsgPack results. DAL also manages the L2 Dragonfly cache and publishes cache-invalidation events after writes.

## Architecture

```
cmd/data-access-layer/main.go
internal/
  parser/         — MsgPack QueryStruct → internal QuerySpec types
  compiler/       — QuerySpec → parameterized SQL (SELECT, INSERT, UPDATE, DELETE, BATCH)
  executor/
    router.go     — Routes queries to OLTP or DuckDB engine
    oltp.go       — pgxpool execution (SELECT/INSERT/UPDATE/DELETE)
    analytics.go  — DuckDB execution (GROUP BY / aggregation via pg_duckdb)
    batch.go      — Transactional multi-op batch execution
  pool/
    manager.go    — One pgxpool.Pool per app-database (not per tenant)
    tenant.go     — Tenant schema resolution, AcquireForTenant
  cache/
    dragonfly.go  — L2 Dragonfly (Redis-compatible) client
    invalidator.go — Cache invalidation on writes, publishes NATS invalidation event
  encoding/
    columnar.go   — Column-oriented MsgPack result encoding
    single.go     — Single-row MsgPack result encoding
  crossjoin/
    resolver.go   — Cross-entity join resolution via bounded worker pool
  tenant/
    provisioner.go — Schema creation on tenant.provisioned event
    registry.go   — In-memory tenant schema cache
  migration/
    runner.go     — golang-migrate runner for per-service schema initialization
  handler/
    handler.go    — NATS QueueSubscribe registrations
  config/config.go
```

## Prerequisites

| Dependency | Version | Notes |
|---|---|---|
| PostgreSQL 18 + pg_duckdb | `duckdb/duckdb:latest` | Analytics queries use DuckDB engine |
| NATS | 2.10+ | Core NATS only (no JetStream stream ownership for DAL) |
| Dragonfly | latest | Redis-compatible L2 shared cache |

## Configuration

| Variable | Type | Default | Description |
|---|---|---|---|
| `SERVICE_NAME` | string | `data-access-layer` | Service identifier |
| `SERVICE_VERSION` | string | `0.0.0` | Reported in telemetry |
| `ENVIRONMENT` | string | `dev` | Runtime environment |
| `NATS_URL` | string | `nats://nats:4222` | NATS server URL |
| `LOG_LEVEL` | string | `info` | Log verbosity |
| `HEALTH_PORT` | string | `8081` | Health check port |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | string | `otel-collector:4317` | OTLP collector |
| `CONTROL_DB_URL` | string | *(required)* | DSN for `motadata_control` |
| `IDENTITY_DB_URL` | string | *(required)* | DSN for `motadata_identity` |
| `INCIDENT_DB_URL` | string | *(required)* | DSN for `motadata_incident` |
| `NOTIFICATION_DB_URL` | string | *(required)* | DSN for `motadata_notification` |
| `DRAGONFLY_URL` | string | `dragonfly:6379` | Dragonfly address (`host:port`) |
| `DRAGONFLY_CACHE_TTL` | duration | `300s` | L2 cache entry TTL |
| `DB_MIN_CONNS` | int | `2` | Min connections per pool |
| `DB_MAX_CONNS` | int | `10` | Max connections per pool |
| `SHUTDOWN_TIMEOUT` | duration | `15s` | Graceful shutdown timeout |

## Running Locally

```bash
make build SERVICE=data-access-layer
make run SERVICE=data-access-layer
make test SERVICE=data-access-layer
make docker-build SERVICE=data-access-layer
```

Or via docker compose:
```bash
docker compose up -d data-access-layer
docker compose logs -f data-access-layer
```

**Startup order**: DAL must start after PostgreSQL is healthy and migrations are complete. Entity services depend on DAL being started.

## NATS Subjects

Wire format for all payloads: **MsgPack**. DAL does NOT own a JetStream stream.

### Subscribed (RPC — Core NATS QueueSubscribe)

| Subject | Queue Group | Operation |
|---|---|---|
| `tenant.*.dal.query.request.execute` | `dal-execute` | Execute single QueryStruct |
| `tenant.*.dal.query.request.batch` | `dal-batch` | Execute transactional batch of QueryStructs |

### Published (Events — Core NATS Publish, no stream)

| Subject | Trigger |
|---|---|
| `tenant.*.dal.cache.event.invalidated` | Write operation completed; entity services clear L1 |

### QueryStruct DSL (MsgPack wire format)

Entity services send a MsgPack-encoded `QueryStruct` to `dal.query.request.execute`. Key fields:

| Field | Type | Description |
|---|---|---|
| `table` | string | Target table name (without schema prefix) |
| `op` | string | `select`, `insert`, `update`, `delete`, `aggregate` |
| `columns` | []string | Columns to select or insert/update |
| `where` | []Condition | Filter conditions (field, op, value) |
| `order_by` | []OrderBy | Sort specification |
| `limit` | int | Pagination limit |
| `offset` | int | Pagination offset |
| `values` | map | Insert/update values |
| `db` | string | Target database name |

DAL returns column-oriented MsgPack: `{"columns": ["id","name"], "rows": [[...], [...]]}`.

## Database

DAL manages connection pools for all application databases. It does not own schema objects directly — it executes queries on behalf of entity services in their respective schemas.

Databases managed:
- `motadata_control` — tenant registry
- `motadata_identity` — identity service tables
- `motadata_incident` — incident and SLA tables
- `motadata_notification` — notification service tables

## Health Check

`GET http://localhost:8081/healthz` — Returns `{"status":"ok"}` (HTTP 200).

Checks: NATS connection, all pgxpool connections (ping each database), Dragonfly ping.

## Troubleshooting

**`motadata_identity` connection refused**
Verify `IDENTITY_DB_URL` DSN. Ensure the database was created by the `migrate` init container. Check `docker compose logs migrate`.

**L2 cache not working**
Dragonfly must be reachable at `DRAGONFLY_URL`. Test with: `docker compose exec dragonfly redis-cli ping`. Expect `PONG`.

**Analytics queries return wrong results**
Analytics path uses `SET force_duckdb_execution = true`. Ensure `pg_duckdb` extension is installed: `SELECT * FROM pg_extension WHERE extname = 'duckdb';`

**Cross-entity joins timing out**
The `crossjoin` resolver uses a bounded worker pool. If many concurrent cross-entity queries are running, they may queue. Increase `DB_MAX_CONNS` and check for N+1 query patterns in calling services.

**Entity service receives `BAD_REQUEST: parse error`**
The QueryStruct MsgPack sent by the entity service is malformed. Verify the `pkg/dal` client is constructing a valid QueryStruct. Check the MsgPack tags on the struct fields.
