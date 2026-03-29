# incident-service

Incident lifecycle management, categories, custom fields, collaboration, and task tracking.

## Purpose

The incident-service is the core domain service of the ITSM platform. It owns the full incident lifecycle from creation through resolution and closure: status transitions, assignment, priority escalation, category taxonomy, custom field definitions, conversation threads, work logs, task checklists, incident linking, watcher subscriptions, and advanced list filtering. All database access flows through the data-access-layer via NATS request-reply. The service publishes domain events consumed by sla-service and notification-service.

## Architecture

```
cmd/incident-service/main.go        — wires dependencies, registers handlers
internal/
  adapters/
    dal/                            — DAL repository implementations (IncidentDALRepo, CategoryDALRepo, …)
    nats/
      handler.go                    — QueueSubscribe registrations for all RPC subjects
      publisher.go                  — JetStream event publisher
  application/                      — Domain services (IncidentService, CategoryService,
  |                                   CustomFieldService, AuditService, CollaborationService,
  |                                   TaskService, LinkService, IncidentViewService, FilterPresetService)
  config/config.go
  domain/                           — Incident, Category, CustomField, Audit, Watcher domain types
  ports/
    publisher.go
    repository.go
```

## Prerequisites

| Dependency | Version | Notes |
|---|---|---|
| NATS | 2.10+ | JetStream; stream `INCIDENT` auto-created on startup |
| data-access-layer | — | Must be started before incident-service |

## Configuration

| Variable | Type | Default | Description |
|---|---|---|---|
| `SERVICE_NAME` | string | `incident-service` | Service identifier |
| `SERVICE_VERSION` | string | `0.0.0` | Reported in telemetry |
| `ENVIRONMENT` | string | `dev` | Runtime environment |
| `NATS_URL` | string | `nats://nats:4222` | NATS server URL |
| `LOG_LEVEL` | string | `info` | Log verbosity |
| `HEALTH_PORT` | string | `8081` | Health check port |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | string | `otel-collector:4317` | OTLP collector |
| `AUTH_MODE` | string | `""` | `dev` bypasses JWT validation |
| `L1_CACHE_SIZE_MB` | int | `64` | freecache in-process cache size (MB) |
| `L1_CACHE_TTL` | duration | `60s` | L1 cache entry TTL |
| `SHUTDOWN_TIMEOUT` | duration | `15s` | Graceful shutdown timeout |

## Running Locally

```bash
make build SERVICE=incident-service
make run SERVICE=incident-service
make test SERVICE=incident-service
make docker-build SERVICE=incident-service
```

Or via docker compose:
```bash
docker compose up -d incident-service
docker compose logs -f incident-service
```

## NATS Subjects

Wire format for all payloads: **MsgPack**.

### Subscribed (RPC — Core NATS QueueSubscribe)

| Subject | Queue Group | Operation |
|---|---|---|
| `tenant.*.incident.incident.request.create` | `incident-create` | Create incident |
| `tenant.*.incident.incident.request.get` | `incident-get` | Get incident by ID |
| `tenant.*.incident.incident.request.update` | `incident-update` | Update incident fields |
| `tenant.*.incident.incident.request.list` | `incident-list` | Paginated incident list |
| `tenant.*.incident.incident.request.assign` | `incident-assign` | Assign incident to user/group |
| `tenant.*.incident.incident.request.transition` | `incident-transition` | Change incident status |
| `tenant.*.incident.incident.request.list_advanced` | `incident-list-adv` | Advanced list with filters |
| `tenant.*.incident.incident.request.kanban` | `incident-kanban` | Kanban board view |
| `tenant.*.incident.incident.request.search` | `incident-search` | Full-text search |
| `tenant.*.incident.incident.request.export` | `incident-export` | Export incidents to CSV/MsgPack |
| `tenant.*.incident.category.request.create` | `incident-cat-create` | Create category |
| `tenant.*.incident.category.request.get` | `incident-cat-get` | Get category by ID |
| `tenant.*.incident.category.request.update` | `incident-cat-update` | Update category |
| `tenant.*.incident.category.request.delete` | `incident-cat-delete` | Delete category |
| `tenant.*.incident.category.request.tree` | `incident-cat-tree` | Category hierarchy tree |
| `tenant.*.incident.category.request.list` | `incident-cat-list` | List categories |
| `tenant.*.incident.customfield.request.create` | `incident-cf-create` | Create custom field definition |
| `tenant.*.incident.customfield.request.get` | `incident-cf-get` | Get custom field |
| `tenant.*.incident.customfield.request.update` | `incident-cf-update` | Update custom field |
| `tenant.*.incident.customfield.request.delete` | `incident-cf-delete` | Delete custom field |
| `tenant.*.incident.customfield.request.list` | `incident-cf-list` | List custom fields |
| `tenant.*.incident.audit.request.list` | `incident-audit-list` | Audit trail for an incident |
| `tenant.*.incident.conversation.request.add` | `incident-conv-add` | Add conversation entry |
| `tenant.*.incident.conversation.request.edit` | `incident-conv-edit` | Edit conversation entry |
| `tenant.*.incident.conversation.request.delete` | `incident-conv-delete` | Delete conversation entry |
| `tenant.*.incident.conversation.request.list` | `incident-conv-list` | List conversation entries |
| `tenant.*.incident.worklog.request.add` | `incident-wl-add` | Add work log entry |
| `tenant.*.incident.worklog.request.edit` | `incident-wl-edit` | Edit work log entry |
| `tenant.*.incident.worklog.request.delete` | `incident-wl-delete` | Delete work log entry |
| `tenant.*.incident.worklog.request.list` | `incident-wl-list` | List work log entries |
| `tenant.*.incident.watcher.request.add` | `incident-watch-add` | Subscribe user as watcher |
| `tenant.*.incident.watcher.request.remove` | `incident-watch-rm` | Unsubscribe watcher |
| `tenant.*.incident.watcher.request.list` | `incident-watch-list` | List watchers |
| `tenant.*.incident.task.request.create` | `incident-task-create` | Create task on incident |
| `tenant.*.incident.task.request.update` | `incident-task-update` | Update task |
| `tenant.*.incident.task.request.delete` | `incident-task-delete` | Delete task |
| `tenant.*.incident.task.request.transition` | `incident-task-transition` | Change task status |
| `tenant.*.incident.task.request.list` | `incident-task-list` | List tasks for incident |
| `tenant.*.incident.link.request.add` | `incident-link-add` | Link two incidents |
| `tenant.*.incident.link.request.remove` | `incident-link-rm` | Remove link |
| `tenant.*.incident.link.request.list` | `incident-link-list` | List linked incidents |
| `tenant.*.incident.preset.request.save` | `incident-preset-save` | Save filter preset |
| `tenant.*.incident.preset.request.list` | `incident-preset-list` | List saved filter presets |
| `tenant.*.incident.preset.request.delete` | `incident-preset-del` | Delete filter preset |

### Subscribed (Events — JetStream QueueSubscribe)

| Subject | Queue Group | Purpose |
|---|---|---|
| `tenant.*.dal.cache.event.invalidated` | `incident-cache-invalidation` | Clear L1 cache on DAL write |

### Published (Events — JetStream, stream `INCIDENT`)

| Subject | Trigger |
|---|---|
| `tenant.{id}.incident.incident.event.created` | Incident created |
| `tenant.{id}.incident.incident.event.status_changed` | Status transition |
| `tenant.{id}.incident.incident.event.assigned` | Incident assigned/reassigned |
| `tenant.{id}.incident.incident.event.resolved` | Incident resolved |
| `tenant.{id}.incident.incident.event.closed` | Incident closed |
| `tenant.{id}.incident.watcher.event.notification_requested` | Watcher notification needed |

## Database

Owns tables in `motadata_incident` database, schema `t_{tenant_hex}`:

- `incidents` — incident master records
- `incident_categories` — category taxonomy (tree)
- `custom_fields` — custom field definitions
- `audit_log` — immutable change history
- `conversations` — threaded discussion entries
- `worklogs` — time-tracked work entries
- `watchers` — incident subscribers
- `tasks` — checklist tasks per incident
- `incident_links` — incident-to-incident relationships
- `filter_presets` — saved list-view filter configurations

Migrations: `src/services/incident-service/migrations/`.

## Health Check

`GET http://localhost:8081/healthz` — Returns `{"status":"ok"}` (HTTP 200).

## Troubleshooting

**Incident transitions fail with `INVALID_TRANSITION`**
The domain model enforces a valid state machine. Check the transition is allowed from the current status (e.g., `Closed` cannot transition to `In Progress`).

**L1 cache returning stale data**
Verify the service is subscribed to `tenant.*.dal.cache.event.invalidated`. Restart the service to reset the in-process cache.

**`ensure stream failed` on startup**
The JetStream `INCIDENT` stream could not be created. Verify NATS JetStream is enabled.

**Kanban/advanced list returns empty results**
These endpoints use the DAL's DuckDB analytics path. Ensure the `motadata_incident` database is initialized and the incident tables contain data for the tenant schema.
