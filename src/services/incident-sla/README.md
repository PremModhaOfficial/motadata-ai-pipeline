# incident-sla-service

SLA management: business hours schedules, SLA targets, per-incident timers, and escalation rules.

## Purpose

The incident-sla-service owns all SLA tracking for the incident module. It maintains business hours schedules (with holiday calendars), SLA target definitions per priority and type, real-time SLA timers per incident, and multi-level escalation rules. It reacts to incident lifecycle events from incident-core-service to start, pause, resume, and complete timers. A 30-second ticker goroutine evaluates running timers for breach and escalation threshold conditions.

## Architecture

Hexagonal (ports & adapters) layered as:

```
cmd/main.go                  — Wires deps; starts ticker goroutine; graceful shutdown
internal/
  domain/                    — BusinessHours, Holiday, SLATarget, SLATimer, EscalationRule,
  |                             EscalationLevel, EscalationAction; business hours calculator;
  |                             timer/escalation domain service; domain errors
  ports/                     — Repository and EventPublisher interfaces
  application/               — BusinessHoursAppService, SLATargetAppService, SLATimerAppService,
  |                             EscalationRuleAppService, helpers, slatimer_bulk (batch tick)
  adapters/
    nats/                    — NATS RPC handlers (handler.go, handler_bh.go, handler_target.go,
    |                           handler_timer.go, handler_escalation.go), event subscriber
    |                           (event_handler.go), JetStream publisher (publisher.go)
    postgres/                — BusinessHoursRepo, HolidayRepo, SLATargetRepo, SLATimerRepo,
    |                           EscalationRuleRepo, EscalationLevelRepo, EscalationActionRepo
    core/                    — incident-core-service client for SLA status updates
```

## Prerequisites

| Dependency | Purpose |
|---|---|
| PostgreSQL 18 (`duckdb/duckdb:latest`) | Primary data store; `motadata_incident` database |
| NATS JetStream | RPC + event pub/sub |
| incident-core-service | Publishes `incident.created`, `status-changed`, `priority-changed` events; receives SLA status updates |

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
docker compose up incident-sla
```

## Database

**App database**: `motadata_incident`
**Migration tracking table**: `schema_migrations_incident_sla`

| Table | Description |
|---|---|
| `{schema}.business_hours_schedules` | Named working-day/time schedules with timezone |
| `{schema}.business_hours_days` | Per-day open/close windows for each schedule |
| `{schema}.holidays` | Holiday dates associated with a schedule |
| `{schema}.sla_targets` | Admin-configured targets per priority and SLA type |
| `{schema}.sla_timers` | Per-incident per-type live SLA timers |
| `{schema}.escalation_rules` | Named rule sets per priority and SLA type |
| `{schema}.escalation_levels` | Threshold definitions per rule |
| `{schema}.escalation_actions` | Actions to execute at each escalation level |

Seed migration (`000005_seed_data.up.sql`) seeds default P1–P4 SLA targets.

Run migrations:

```bash
migrate -path ./migrations -database "$DATABASE_URL" -table schema_migrations_incident_sla up
```

## NATS Subjects

**JetStream stream owned**: `INCIDENT_SLA`
Subjects captured: `tenant.*.incident-sla.*.event.>`

### RPC Subscriptions (core NATS `QueueSubscribe`)

**Business Hours**

| Subject | Queue Group | Description |
|---|---|---|
| `tenant.*.incident-sla.business-hours.request.create` | `sla-bh-create` | Create a business hours schedule |
| `tenant.*.incident-sla.business-hours.request.get` | `sla-bh-get` | Fetch schedule by ID |
| `tenant.*.incident-sla.business-hours.request.update` | `sla-bh-update` | Update schedule |
| `tenant.*.incident-sla.business-hours.request.delete` | `sla-bh-delete` | Delete schedule |
| `tenant.*.incident-sla.business-hours.request.list` | `sla-bh-list` | List all schedules |
| `tenant.*.incident-sla.holiday.request.create` | `sla-holiday-create` | Add holiday to a schedule |
| `tenant.*.incident-sla.holiday.request.delete` | `sla-holiday-delete` | Remove a holiday |
| `tenant.*.incident-sla.holiday.request.list` | `sla-holiday-list` | List holidays for a schedule |

**SLA Targets**

| Subject | Queue Group | Description |
|---|---|---|
| `tenant.*.incident-sla.sla-target.request.create` | `sla-target-create` | Define an SLA target |
| `tenant.*.incident-sla.sla-target.request.get` | `sla-target-get` | Fetch target by ID |
| `tenant.*.incident-sla.sla-target.request.update` | `sla-target-update` | Update target seconds |
| `tenant.*.incident-sla.sla-target.request.list` | `sla-target-list` | List targets (filter by priority/type) |

**SLA Timers**

| Subject | Queue Group | Description |
|---|---|---|
| `tenant.*.incident-sla.sla-timer.request.get` | `sla-timer-get` | Get current timer state for an incident |

**Escalation Rules**

| Subject | Queue Group | Description |
|---|---|---|
| `tenant.*.incident-sla.escalation-rule.request.create` | `sla-esc-create` | Create escalation rule |
| `tenant.*.incident-sla.escalation-rule.request.get` | `sla-esc-get` | Fetch rule by ID |
| `tenant.*.incident-sla.escalation-rule.request.update` | `sla-esc-update` | Update rule |
| `tenant.*.incident-sla.escalation-rule.request.delete` | `sla-esc-delete` | Delete rule |
| `tenant.*.incident-sla.escalation-rule.request.list` | `sla-esc-list` | List rules |

### Events Published (JetStream)

| Subject | Trigger |
|---|---|
| `tenant.{tid}.incident-sla.sla.event.breached` | SLA timer crosses `target_seconds` |
| `tenant.{tid}.incident-sla.sla.event.threshold-warning` | Timer reaches configured percent threshold |
| `tenant.{tid}.incident-sla.escalation.event.executed` | Escalation action fired |

### Events Subscribed (JetStream)

| Stream | Subject | Queue Group | Handler |
|---|---|---|---|
| `INCIDENT_CORE` | `tenant.*.incident-core.incident.event.created` | `sla-inc-created` | Start SLA timers for the incident |
| `INCIDENT_CORE` | `tenant.*.incident-core.incident.event.status-changed` | `sla-inc-status-changed` | Pause/resume/complete timers |
| `INCIDENT_CORE` | `tenant.*.incident-core.incident.event.priority-changed` | `sla-inc-priority-changed` | Recalculate target on priority change |

## SLA Timer Lifecycle

```
incident.created  → timers created (status: not_started → running)
status → pending  → timers paused
status → in_progress (from pending) → timers resumed
status → resolved/closed → timers completed (status: met or breached)
```

The 30-second ticker evaluates all `running` timers across all active tenant schemas to detect breaches and fire escalation thresholds.

## Health Check

```
GET http://localhost:8080/health
```

Expected response: `200 OK` with `{"status":"ok"}`

## Troubleshooting

| Symptom | Cause | Resolution |
|---|---|---|
| Timers not starting on incident creation | `INCIDENT_CORE` stream not yet created | Ensure incident-core-service starts before incident-sla-service |
| SLA breach events not firing | Ticker not evaluating tenants | In dev mode, breach detection depends on events; check ticker logs at DEBUG level |
| `target_seconds` always zero | No SLA target defined for priority | Create targets via `sla-target.request.create` for all P1–P4 priorities |
| Timer shows `not_started` after incident created | Priority changed before timer evaluation | Check `INCIDENT_CORE` event subscription connectivity |
| Business hours calculation off | Wrong timezone in schedule | Verify `timezone` field uses IANA format (e.g., `Asia/Kolkata`, `UTC`) |
