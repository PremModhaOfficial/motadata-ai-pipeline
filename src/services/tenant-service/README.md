# tenant-service

Tenant lifecycle management: provisioning, registration, suspension, and schema creation.

## Purpose

The tenant-service is the control-plane service responsible for creating and managing tenant records. When a new tenant is provisioned, the service creates the tenant record in the `_mgmt` schema of `motadata_control`, triggers PostgreSQL schema creation (`t_{8hex}`) across all application databases, and publishes a domain event that other services use to seed default data. Tenant management operations use a special `tenant.mgmt.*` subject namespace (not scoped to an individual tenant).

## Architecture

```
cmd/tenant-service/main.go          — wires dependencies, registers handlers
internal/
  adapters/
    dal/                            — DAL repository implementations
    nats/
      handler.go                    — QueueSubscribe registrations
      publisher.go                  — JetStream event publisher
  application/
    TenantService                   — Provision, get, list, suspend logic
  config/config.go
  domain/                           — Tenant domain types
  ports/
```

## Prerequisites

| Dependency | Version | Notes |
|---|---|---|
| NATS | 2.10+ | JetStream; stream `TENANT` auto-created on startup |
| data-access-layer | — | Must be started before tenant-service |

## Configuration

| Variable | Type | Default | Description |
|---|---|---|---|
| `SERVICE_NAME` | string | `tenant-service` | Service identifier |
| `SERVICE_VERSION` | string | `0.0.0` | Reported in telemetry |
| `ENVIRONMENT` | string | `dev` | Runtime environment |
| `NATS_URL` | string | `nats://nats:4222` | NATS server URL |
| `LOG_LEVEL` | string | `info` | Log verbosity |
| `HEALTH_PORT` | string | `8081` | Health check port |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | string | `otel-collector:4317` | OTLP collector |
| `AUTH_MODE` | string | `""` | `dev` bypasses JWT validation |
| `SHUTDOWN_TIMEOUT` | duration | `15s` | Graceful shutdown timeout |

## Running Locally

```bash
make build SERVICE=tenant-service
make run SERVICE=tenant-service
make test SERVICE=tenant-service
make docker-build SERVICE=tenant-service
```

Or via docker compose:
```bash
docker compose up -d tenant-service
docker compose logs -f tenant-service
```

## NATS Subjects

Wire format for all payloads: **MsgPack**.

Note: Tenant management subjects use `tenant.mgmt.*` instead of the standard `tenant.{tenant_id}.*` pattern because provisioning operations are not scoped to any single tenant.

### Subscribed (RPC — Core NATS QueueSubscribe)

| Subject | Queue Group | Operation |
|---|---|---|
| `tenant.mgmt.tenant.tenant.request.provision` | `tenant-provision` | Create new tenant, provision schemas |
| `tenant.mgmt.tenant.tenant.request.get` | `tenant-get` | Get tenant by ID |
| `tenant.mgmt.tenant.tenant.request.list` | `tenant-list` | List all tenants (paginated) |
| `tenant.mgmt.tenant.tenant.request.suspend` | `tenant-suspend` | Suspend tenant access |

### Published (Events — JetStream, stream `TENANT`)

| Subject | Trigger |
|---|---|
| `tenant.{id}.tenant.tenant.event.provisioned` | New tenant created and schemas initialized |
| `tenant.{id}.tenant.tenant.event.suspended` | Tenant suspended |

## Database

Owns tables in `motadata_control` database, `_mgmt` schema:

- `tenants` — tenant registry (ID, name, schema reference, status, created_at)

Migrations: `src/services/tenant-service/migrations/`.

## Health Check

`GET http://localhost:8081/healthz` — Returns `{"status":"ok"}` (HTTP 200).

## Troubleshooting

**Provisioning fails with `schema already exists`**
A previous provisioning attempt may have created the schema but failed before persisting the tenant record. Manually drop the orphaned schema in each application database and retry: `DROP SCHEMA t_{hex} CASCADE;`

**Tenant not found by other services**
Verify the tenant was provisioned successfully (`tenant.mgmt.tenant.tenant.request.get`). Confirm all application databases have the tenant schema by connecting to PostgreSQL and checking `SELECT schema_name FROM information_schema.schemata WHERE schema_name LIKE 't_%'`.

**`ensure stream failed` on startup**
The JetStream `TENANT` stream could not be created. Verify NATS JetStream is enabled.
