# notification-service

SMTP configuration, email template management, and event-driven email delivery.

## Purpose

The notification-service is responsible for all outbound email communication within the ITSM platform. It manages per-tenant SMTP configurations, reusable email templates with variable substitution, and delivers emails in response to domain events: password reset requests from identity-service, watcher notifications from incident-service, and SLA escalation events from sla-service. It does not expose any polling endpoints — all email delivery is triggered by JetStream events.

## Architecture

```
cmd/notification-service/main.go    — wires dependencies, registers handlers
internal/
  adapters/
    dal/                            — DAL repository implementations
    nats/
      handler.go                    — QueueSubscribe (RPC) + JetStreamQueueSubscribe (events)
      publisher.go                  — JetStream event publisher
  application/
    SMTPService                     — SMTP config CRUD and test-connection
    TemplateService                 — Template CRUD with variable substitution
    EmailDeliveryService            — Outbound email dispatch
  config/config.go
  domain/                           — SMTPConfig, EmailTemplate, EmailDelivery domain types
  ports/
```

## Prerequisites

| Dependency | Version | Notes |
|---|---|---|
| NATS | 2.10+ | JetStream; stream `NOTIFICATION` auto-created on startup |
| data-access-layer | — | Must be started before notification-service |
| MailHog (dev) / AWS SES (prod) | — | SMTP relay |

## Configuration

| Variable | Type | Default | Description |
|---|---|---|---|
| `SERVICE_NAME` | string | `notification-service` | Service identifier |
| `SERVICE_VERSION` | string | `0.0.0` | Reported in telemetry |
| `ENVIRONMENT` | string | `dev` | Runtime environment |
| `NATS_URL` | string | `nats://nats:4222` | NATS server URL |
| `LOG_LEVEL` | string | `info` | Log verbosity |
| `HEALTH_PORT` | string | `8081` | Health check port |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | string | `otel-collector:4317` | OTLP collector |
| `AUTH_MODE` | string | `""` | `dev` bypasses JWT validation |
| `SMTP_HOST` | string | `mailhog` | Default SMTP host (per-tenant config overrides this) |
| `SMTP_PORT` | string | `1025` | Default SMTP port |
| `SMTP_FROM` | string | `noreply@motadata.dev` | Default sender address |
| `SMTP_TLS_ENABLED` | bool | `false` | Enable STARTTLS on default SMTP |
| `SHUTDOWN_TIMEOUT` | duration | `15s` | Graceful shutdown timeout |

## Running Locally

```bash
make build SERVICE=notification-service
make run SERVICE=notification-service
make test SERVICE=notification-service
make docker-build SERVICE=notification-service
```

Or via docker compose:
```bash
docker compose up -d notification-service
# View captured emails in dev:
open http://localhost:8025
```

## NATS Subjects

Wire format for all payloads: **MsgPack**.

### Subscribed (RPC — Core NATS QueueSubscribe)

| Subject | Queue Group | Operation |
|---|---|---|
| `tenant.*.notification.smtp.request.configure` | `notif-smtp-config` | Create/update SMTP configuration |
| `tenant.*.notification.smtp.request.get` | `notif-smtp-get` | Get SMTP configuration |
| `tenant.*.notification.smtp.request.test` | `notif-smtp-test` | Send test email to verify SMTP config |
| `tenant.*.notification.template.request.create` | `notif-tmpl-create` | Create email template |
| `tenant.*.notification.template.request.get` | `notif-tmpl-get` | Get template by ID |
| `tenant.*.notification.template.request.update` | `notif-tmpl-update` | Update template |
| `tenant.*.notification.template.request.delete` | `notif-tmpl-delete` | Delete template |
| `tenant.*.notification.template.request.list` | `notif-tmpl-list` | List templates |
| `tenant.*.notification.email.request.send` | `notif-email-send` | Send ad-hoc email (internal) |

### Subscribed (Events — JetStream QueueSubscribe)

| Subject | Queue Group | Reaction |
|---|---|---|
| `tenant.*.identity.user.event.password_reset_requested` | `notif-pw-reset` | Deliver password reset email |
| `tenant.*.incident.watcher.event.notification_requested` | `notif-watcher` | Notify incident watchers |
| `tenant.*.sla.escalation.event.triggered` | `notif-escalation` | Send escalation notification email |

### Published (Events — JetStream, stream `NOTIFICATION`)

| Subject | Trigger |
|---|---|
| `tenant.{id}.notification.email.event.delivered` | Email sent successfully |
| `tenant.{id}.notification.email.event.failed` | Email delivery failed |

## Database

Owns tables in `motadata_notification` database, schema `t_{tenant_hex}`:

- `smtp_configs` — per-tenant SMTP server configuration
- `email_templates` — reusable templates with variable placeholders
- `email_deliveries` — delivery log (status, timestamps, error messages)

Migrations: `src/services/notification-service/migrations/`.

## Health Check

`GET http://localhost:8081/healthz` — Returns `{"status":"ok"}` (HTTP 200).

## Troubleshooting

**Password reset emails not delivered**
In dev mode, all emails are captured by MailHog at `http://localhost:8025`. Confirm notification-service is subscribed to the `IDENTITY` stream's `password_reset_requested` event. Check `notif-pw-reset` queue group.

**`smtp.request.test` returns a connection error**
Verify `SMTP_HOST` and `SMTP_PORT`. In dev, MailHog must be running (`docker compose ps mailhog`). Ensure `SMTP_TLS_ENABLED=false` in dev.

**Watcher notifications not firing**
Confirm incident-service publishes `watcher.event.notification_requested` when a watcher action occurs. Check the `notif-watcher` JetStream subscription is registered.

**Template variable substitution returns raw placeholder text**
Template variables use `{{.VarName}}` Go template syntax. Ensure the event payload includes all expected variables defined in the template.
