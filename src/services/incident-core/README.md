# incident-core-service

Core incident lifecycle management: create, update, assign, status transitions, links, and audit trail.

## Purpose

The incident-core-service is the aggregate root owner for all incident data. It manages the full lifecycle of incidents from creation through closure, enforces valid status transitions, owns the audit trail, and maintains incident-to-incident and incident-to-asset links. All other incident services depend on events published by this service.

## Architecture

Hexagonal (ports & adapters) layered as:

```
cmd/main.go
internal/
  domain/          — Incident aggregate, AuditEntry, IncidentLink, SavedFilterPreset,
  |                  domain Service (transition + validation rules), domain errors
  ports/           — Repository and EventPublisher interfaces
  application/     — IncidentAppService, AuditAppService, LinkAppService, FilterPresetAppService
  adapters/
    nats/          — NATS RPC handler (handler.go), event subscriber (event_handler.go),
    |                JetStream publisher (publisher.go)
    postgres/      — IncidentRepo, AuditRepo, LinkRepo, FilterPresetRepo, pagination helpers
    config/        — incident-config-service client (via NATS RPC)
    identity/      — identity-service client (via NATS RPC)
```

## Prerequisites

| Dependency | Purpose |
|---|---|
| PostgreSQL 18 (`duckdb/duckdb:latest`) | Primary data store; separate `motadata_incident` database |
| NATS JetStream | RPC subscriptions + event publishing |
| incident-config-service | Category validation on create/update |
| identity-service | User and group existence checks for assignment |

## Configuration

| Variable | Type | Default | Description |
|---|---|---|---|
| `NATS_URL` | string | `nats://localhost:4222` | NATS server connection URL |
| `DATABASE_URL` | string | `postgres://localhost:5432/motadata_incident?sslmode=disable` | PostgreSQL DSN for the incident app database |
| `AUTH_MODE` | string | `dev` | `dev` skips JWT validation; `prod` enforces Cognito JWT |
| `OTEL_ENDPOINT` | string | `localhost:4318` | OpenTelemetry OTLP HTTP endpoint |
| `ENVIRONMENT` | string | _(unset)_ | `production` or `staging` sets NATS stream replicas to 3 |

## Running Locally

```bash
# Build the binary
make build

# Run with local config (requires NATS and PostgreSQL running)
make run

# Run tests
make test

# Build Docker image
make docker-build
```

Or with Docker Compose from the project root:

```bash
docker compose up incident-core
```

## Database

**App database**: `motadata_incident`
**Migration tracking table**: `schema_migrations_incident_core` (per tenant schema)

| Table | Description |
|---|---|
| `{schema}.incidents` | Central incident aggregate; JSONB custom_field_values |
| `{schema}.audit_entries` | Immutable audit log, partitioned by month (RANGE on `created_at`) |
| `{schema}.incident_links` | Incident-to-incident and incident-to-asset links |
| `{schema}.saved_filter_presets` | Per-agent saved filter configurations |
| `{schema}.core_outbox_events` | Transactional outbox for reliable NATS publishing |

Run migrations:

```bash
migrate -path ./migrations -database "$DATABASE_URL" -table schema_migrations_incident_core up
```

## NATS Subjects

**JetStream stream owned**: `INCIDENT_CORE`
Subjects captured: `tenant.*.incident-core.*.event.>`

### RPC Subscriptions (core NATS `QueueSubscribe`)

| Subject | Queue Group | Description |
|---|---|---|
| `tenant.*.incident-core.incident.request.create` | `incident-core-incident-create` | Create a new incident |
| `tenant.*.incident-core.incident.request.get` | `incident-core-incident-get` | Fetch incident by ID |
| `tenant.*.incident-core.incident.request.update` | `incident-core-incident-update` | Update incident fields |
| `tenant.*.incident-core.incident.request.list` | `incident-core-incident-list` | List/filter incidents (QueryStruct) |
| `tenant.*.incident-core.incident.request.delete` | `incident-core-incident-delete` | Soft-delete an incident |
| `tenant.*.incident-core.incident.request.transition` | `incident-core-incident-transition` | Status transition |
| `tenant.*.incident-core.incident.request.assign` | `incident-core-incident-assign` | Assign agent/group |
| `tenant.*.incident-core.incident.request.unassign` | `incident-core-incident-unassign` | Remove assignment |
| `tenant.*.incident-core.audit.request.list` | `incident-core-audit-list` | List audit entries for an incident |
| `tenant.*.incident-core.link.request.create` | `incident-core-link-create` | Create an incident link |
| `tenant.*.incident-core.link.request.delete` | `incident-core-link-delete` | Delete a link |
| `tenant.*.incident-core.link.request.list` | `incident-core-link-list` | List links for an incident |
| `tenant.*.incident-core.preset.request.create` | `incident-core-preset-create` | Save a filter preset |
| `tenant.*.incident-core.preset.request.list` | `incident-core-preset-list` | List presets for an owner |
| `tenant.*.incident-core.preset.request.delete` | `incident-core-preset-delete` | Delete a preset |

### Events Published (JetStream)

| Subject | Trigger |
|---|---|
| `tenant.{tid}.incident-core.incident.event.created` | Incident created |
| `tenant.{tid}.incident-core.incident.event.updated` | Incident fields updated |
| `tenant.{tid}.incident-core.incident.event.status-changed` | Status transition completed |
| `tenant.{tid}.incident-core.incident.event.assigned` | Assignee or group changed |
| `tenant.{tid}.incident-core.incident.event.deleted` | Incident soft-deleted |

### Events Subscribed (JetStream)

| Stream | Subject | Description |
|---|---|---|
| `INCIDENT_COLLAB` | `tenant.*.incident-collab.*.event.*` | Collab events (informational) |
| `INCIDENT_SLA` | `tenant.*.incident-sla.*.event.*` | SLA breach/warning events |

**Request payload schema** (all requests):
```json
{ "id": "<uuid>", "version": <int>, ... }
```
Tenant ID is extracted from the NATS subject position 2 (`tenant.{tenant_id}.…`).

## Health Check

The health server is registered via `health.NewHealthServer(nc, pool)`. It checks NATS connectivity and PostgreSQL pool liveness.

```
GET http://localhost:8080/health
```

Expected response: `200 OK` with `{"status":"ok"}`

## Troubleshooting

| Symptom | Cause | Resolution |
|---|---|---|
| `failed to connect to NATS` on startup | NATS server not reachable | Verify `NATS_URL`; confirm NATS is running |
| `failed to create database pool` | Wrong DSN or PostgreSQL down | Check `DATABASE_URL`; verify PG18 container is healthy |
| `failed to ensure stream` | NATS JetStream disabled | Enable JetStream in NATS config (`jetstream: enabled`) |
| `tenant ID missing from subject` in logs | Malformed NATS subject from API gateway | Verify gateway route table uses `tenant.{tenant_id}.incident-core.…` |
| `invalid status transition` errors | Caller sends disallowed transition | Valid transitions: `new→in_progress`, `in_progress→pending/resolved`, `pending→in_progress`, `resolved→closed/in_progress`, `closed→in_progress` |
| Migration fails with `relation already exists` | Migration re-run without idempotency | Migrations use `CREATE TABLE IF NOT EXISTS`; check `schema_migrations_incident_core` tracking table |
