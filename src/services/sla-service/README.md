# sla-service

SLA policy management, business hours configuration, timer lifecycle, and escalation rules.

## Purpose

The sla-service enforces service level agreements on incidents. It manages SLA policy definitions with priority-tiered targets, business hour schedules with holiday calendars, real-time SLA timers (start/pause/resume/breach), and escalation rule chains. The service reacts to incident lifecycle events from the INCIDENT JetStream stream to automatically start and stop timers. When a breach or escalation threshold is crossed, it publishes events consumed by the notification-service.

## Architecture

```
cmd/sla-service/main.go             — wires dependencies, registers handlers, starts timer tick loop
internal/
  adapters/
    dal/                            — DAL repository implementations
    nats/
      handler.go                    — QueueSubscribe (RPC) + JetStreamQueueSubscribe (events)
      publisher.go                  — JetStream event publisher
  application/
    BusinessHoursService            — Schedule and holiday CRUD
    SLAPolicyService                — Policy and target management
    SLATimerService                 — Timer CRUD and status
    EscalationService               — Escalation rule CRUD
    TimerRuntimeService             — Tick loop, breach detection, incident event handlers
  config/config.go
  domain/                           — SLAPolicy, BusinessHours, SLATimer, EscalationRule domain types
  ports/
```

## Prerequisites

| Dependency | Version | Notes |
|---|---|---|
| NATS | 2.10+ | JetStream; stream `SLA` auto-created on startup |
| data-access-layer | — | Must be started before sla-service |
| incident-service | — | Must be started for event subscriptions to resolve |

## Configuration

| Variable | Type | Default | Description |
|---|---|---|---|
| `SERVICE_NAME` | string | `sla-service` | Service identifier |
| `SERVICE_VERSION` | string | `0.0.0` | Reported in telemetry |
| `ENVIRONMENT` | string | `dev` | Runtime environment |
| `NATS_URL` | string | `nats://nats:4222` | NATS server URL |
| `LOG_LEVEL` | string | `info` | Log verbosity |
| `HEALTH_PORT` | string | `8081` | Health check port |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | string | `otel-collector:4317` | OTLP collector |
| `AUTH_MODE` | string | `""` | `dev` bypasses JWT validation |
| `SLA_TICK_INTERVAL` | duration | `30s` | Timer evaluation tick (shorter in dev) |
| `BH_EVAL_WINDOW` | duration | `1m` | Business hours window evaluation interval |
| `L1_CACHE_SIZE_MB` | int | `16` | freecache in-process cache size (MB) |
| `L1_CACHE_TTL` | duration | `60s` | L1 cache entry TTL |
| `SHUTDOWN_TIMEOUT` | duration | `15s` | Graceful shutdown timeout |

## Running Locally

```bash
make build SERVICE=sla-service
make run SERVICE=sla-service
make test SERVICE=sla-service
make docker-build SERVICE=sla-service
```

Or via docker compose:
```bash
docker compose up -d sla-service
docker compose logs -f sla-service
```

## NATS Subjects

Wire format for all payloads: **MsgPack**.

### Subscribed (RPC — Core NATS QueueSubscribe)

| Subject | Queue Group | Operation |
|---|---|---|
| `tenant.*.sla.businesshours.request.create` | `sla-bh-create` | Create business hours schedule |
| `tenant.*.sla.businesshours.request.get` | `sla-bh-get` | Get schedule by ID |
| `tenant.*.sla.businesshours.request.update` | `sla-bh-update` | Update schedule |
| `tenant.*.sla.businesshours.request.delete` | `sla-bh-delete` | Delete schedule |
| `tenant.*.sla.businesshours.request.list` | `sla-bh-list` | List schedules |
| `tenant.*.sla.holiday.request.create` | `sla-holiday-create` | Add holiday to schedule |
| `tenant.*.sla.holiday.request.list` | `sla-holiday-list` | List holidays for schedule |
| `tenant.*.sla.policy.request.create` | `sla-policy-create` | Create SLA policy |
| `tenant.*.sla.policy.request.get` | `sla-policy-get` | Get policy by ID |
| `tenant.*.sla.policy.request.update` | `sla-policy-update` | Update policy |
| `tenant.*.sla.policy.request.delete` | `sla-policy-delete` | Delete policy |
| `tenant.*.sla.policy.request.list` | `sla-policy-list` | List policies |
| `tenant.*.sla.policy.request.default` | `sla-policy-default` | Get default policy for tenant |
| `tenant.*.sla.target.request.set` | `sla-target-set` | Set SLA targets for a policy/priority |
| `tenant.*.sla.target.request.list` | `sla-target-list` | List targets for a policy |
| `tenant.*.sla.escalation.request.create` | `sla-esc-create` | Create escalation rule |
| `tenant.*.sla.escalation.request.get` | `sla-esc-get` | Get escalation rule |
| `tenant.*.sla.escalation.request.update` | `sla-esc-update` | Update escalation rule |
| `tenant.*.sla.escalation.request.delete` | `sla-esc-delete` | Delete escalation rule |
| `tenant.*.sla.escalation.request.list` | `sla-esc-list` | List escalation rules |
| `tenant.*.sla.escalation.request.activate` | `sla-esc-activate` | Activate escalation rule |
| `tenant.*.sla.escalation.request.deactivate` | `sla-esc-deactivate` | Deactivate escalation rule |
| `tenant.*.sla.escalation.request.reorder` | `sla-esc-reorder` | Reorder escalation rule priority |
| `tenant.*.sla.timer.request.status` | `sla-timer-status` | Get timer status for an incident |

### Subscribed (Events — JetStream QueueSubscribe, from INCIDENT stream)

| Subject | Queue Group | Reaction |
|---|---|---|
| `tenant.*.incident.incident.event.created` | `sla-incident-created` | Start SLA timer for new incident |
| `tenant.*.incident.incident.event.status_changed` | `sla-incident-status` | Pause/resume timer on hold/reopen |
| `tenant.*.incident.incident.event.assigned` | `sla-incident-assigned` | Update timer context |
| `tenant.*.incident.incident.event.resolved` | `sla-incident-resolved` | Stop SLA timer on resolution |

### Published (Events — JetStream, stream `SLA`)

| Subject | Trigger |
|---|---|
| `tenant.{id}.sla.timer.event.breached` | SLA breach threshold crossed |
| `tenant.{id}.sla.escalation.event.triggered` | Escalation rule fired |

## Database

Shares `motadata_incident` database with incident-service, schema `t_{tenant_hex}`:

- `business_hours` — weekly schedule definitions
- `holidays` — holiday dates per schedule
- `sla_policies` — policy definitions
- `sla_targets` — response/resolve targets per policy and priority
- `sla_timers` — active and historical timer records
- `escalation_rules` — escalation chain definitions

Migrations: `src/services/sla-service/migrations/` (runs against `motadata_incident` database).

## Health Check

`GET http://localhost:8081/healthz` — Returns `{"status":"ok"}` (HTTP 200).

## Troubleshooting

**SLA timers not starting for new incidents**
Verify the `SLA` stream and the `INCIDENT` stream both exist in NATS. Check the `sla-incident-created` JetStream subscription. Confirm incident-service is publishing `incident.incident.event.created`.

**Timers tick too slowly in dev**
Set `SLA_TICK_INTERVAL=5s` for faster breach detection during local testing.

**Business hours calculation seems wrong**
Holiday calendars are evaluated against UTC dates. Ensure the business hours schedule timezone matches the tenant's locale. Check the `BH_EVAL_WINDOW` interval.

**Escalation not firing**
Confirm the escalation rule is `active` (use `sla.escalation.request.list`). Check that the `notif-escalation` JetStream subscription in notification-service is running.
