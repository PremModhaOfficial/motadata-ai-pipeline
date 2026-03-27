# incident-collab-service

Incident collaboration: conversations, worklogs, watchlist subscriptions, and sub-tasks.

## Purpose

The incident-collab-service owns all human collaboration activity on incidents. It stores public replies and internal notes (conversations), agent time entries (worklogs), notification subscriptions (watchlist), and actionable sub-tasks. It publishes collaboration domain events consumed by notification services and the incident-core-service.

## Architecture

Hexagonal (ports & adapters) layered as:

```
cmd/main.go
internal/
  domain/          — ConversationEntry, WorklogEntry, WatchlistEntry, Task, domain Service,
  |                  domain errors (visibility, content type, task status constants)
  ports/           — Repository and EventPublisher interfaces
  application/     — ConversationAppService, WorklogAppService, WatchlistAppService, TaskAppService
  adapters/
    nats/          — NATS RPC handlers (handler.go, handler_conversation.go, handler_worklog.go,
    |                handler_watchlist.go, handler_task.go), JetStream publisher (publisher.go)
    postgres/      — ConversationRepo, WorklogRepo, WatchlistRepo, TaskRepo, helpers
    identity/      — identity-service client for user lookups
```

## Prerequisites

| Dependency | Purpose |
|---|---|
| PostgreSQL 18 (`duckdb/duckdb:latest`) | Primary data store; `motadata_incident` database |
| NATS JetStream | RPC subscriptions + collaboration event publishing |
| incident-core-service | Incident existence checks; receives collab events |
| identity-service | User lookup for watcher resolution |

## Configuration

| Variable | Type | Default | Description |
|---|---|---|---|
| `NATS_URL` | string | `nats://localhost:4222` | NATS server connection URL |
| `DATABASE_URL` | string | `postgres://localhost:5432/motadata_incident?sslmode=disable` | PostgreSQL DSN |
| `OTEL_ENDPOINT` | string | `localhost:4318` | OpenTelemetry OTLP HTTP endpoint |
| `ENVIRONMENT` | string | _(unset)_ | `production` or `staging` sets stream replicas to 3 |

## Running Locally

```bash
make build
make run
make test
make docker-build
```

Or with Docker Compose:

```bash
docker compose up incident-collab
```

## Database

**App database**: `motadata_incident`
**Migration tracking table**: `schema_migrations_incident_collab`

| Table | Description |
|---|---|
| `{schema}.conversation_entries` | Public replies and internal notes with visibility control |
| `{schema}.worklog_entries` | Time entries per agent per incident |
| `{schema}.watchlist_entries` | Per-user watch subscriptions with notification preference |
| `{schema}.tasks` | Sub-tasks linked to incidents with status transitions |

Run migrations:

```bash
migrate -path ./migrations -database "$DATABASE_URL" -table schema_migrations_incident_collab up
```

## NATS Subjects

**JetStream stream owned**: `INCIDENT_COLLAB`
Subjects captured: `tenant.*.incident-collab.*.event.>`

### RPC Subscriptions (core NATS `QueueSubscribe`)

**Conversations**

| Subject | Queue Group | Description |
|---|---|---|
| `tenant.*.incident-collab.conversation.request.create` | `collab-conv-create` | Add a reply or internal note |
| `tenant.*.incident-collab.conversation.request.list` | `collab-conv-list` | List entries for an incident |
| `tenant.*.incident-collab.conversation.request.update` | `collab-conv-update` | Edit a conversation entry |
| `tenant.*.incident-collab.conversation.request.delete` | `collab-conv-delete` | Soft-delete an entry |
| `tenant.*.incident-collab.conversation.request.count` | `collab-conv-count` | Count entries for an incident |
| `tenant.*.incident-collab.conversation.request.toggle-visibility` | `collab-conv-toggle-vis` | Switch public/internal |

**Worklogs**

| Subject | Queue Group | Description |
|---|---|---|
| `tenant.*.incident-collab.worklog.request.create` | `collab-wl-create` | Log time on an incident |
| `tenant.*.incident-collab.worklog.request.list` | `collab-wl-list` | List worklog entries |
| `tenant.*.incident-collab.worklog.request.update` | `collab-wl-update` | Edit a worklog entry |
| `tenant.*.incident-collab.worklog.request.delete` | `collab-wl-delete` | Delete a worklog entry |
| `tenant.*.incident-collab.worklog.request.total-time` | `collab-wl-total` | Sum of time_spent_seconds |
| `tenant.*.incident-collab.worklog.request.time-rollup` | `collab-wl-rollup` | Per-agent time rollup |

**Watchlist**

| Subject | Queue Group | Description |
|---|---|---|
| `tenant.*.incident-collab.watchlist.request.add` | `collab-watch-add` | Subscribe a user as watcher |
| `tenant.*.incident-collab.watchlist.request.remove` | `collab-watch-remove` | Remove a watcher |
| `tenant.*.incident-collab.watchlist.request.list` | `collab-watch-list` | List watchers for an incident |
| `tenant.*.incident-collab.watchlist.request.exists` | `collab-watch-exists` | Check if user is watching |
| `tenant.*.incident-collab.watchlist.request.bulk-add` | `collab-watch-bulk` | Add multiple watchers |
| `tenant.*.incident-collab.watchlist.request.notify` | `collab-watch-notify` | Trigger watcher notifications |

**Tasks**

| Subject | Queue Group | Description |
|---|---|---|
| `tenant.*.incident-collab.task.request.create` | `collab-task-create` | Create a sub-task |
| `tenant.*.incident-collab.task.request.list` | `collab-task-list` | List tasks for an incident |
| `tenant.*.incident-collab.task.request.update` | `collab-task-update` | Update task fields |
| `tenant.*.incident-collab.task.request.delete` | `collab-task-delete` | Soft-delete a task |
| `tenant.*.incident-collab.task.request.transition` | `collab-task-transition` | Change task status |
| `tenant.*.incident-collab.task.request.completion` | `collab-task-completion` | Get completion stats |

### Events Published (JetStream)

| Subject | Trigger |
|---|---|
| `tenant.{tid}.incident-collab.conversation.event.created` | New reply or note |
| `tenant.{tid}.incident-collab.worklog.event.created` | Time entry logged |
| `tenant.{tid}.incident-collab.watchlist.event.changed` | Watcher added or removed |
| `tenant.{tid}.incident-collab.task.event.updated` | Task status changed |

Tenant ID is extracted from NATS message headers (`X-Tenant-Id`) or from subject position 2.

## Health Check

```
GET http://localhost:8080/health
```

Expected response: `200 OK` with `{"status":"ok"}`

## Troubleshooting

| Symptom | Cause | Resolution |
|---|---|---|
| `failed to connect to NATS` on startup | NATS server unreachable | Verify `NATS_URL`; check NATS container |
| Conversations showing for wrong tenant | Header extraction falling back to subject | Ensure API gateway sets `X-Tenant-Id` header on all NATS messages |
| Task status transition rejected | Domain validation failed | Valid task statuses: `open`, `in_progress`, `completed` |
| Time rollup returns zero | No worklog entries exist | Confirm `worklog_entries` table has rows for the incident |
| Watcher notification not firing | `notify` subject not called | Callers must explicitly send to `watchlist.request.notify` after state-changing operations |
