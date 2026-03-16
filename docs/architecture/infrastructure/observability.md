<!-- Generated: 2026-03-16T10:16:00Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->

# Observability Architecture

## Overview

OpenTelemetry as the unified instrumentation layer feeding Prometheus (metrics),
Jaeger (traces), and Loki (logs). Grafana for visualization. All telemetry carries
`tenant_id` for multi-tenant filtering. No Istio telemetry -- all service-to-service
observability flows through NATS instrumentation.

```
+------------------------------------------------------------+
| Go Services (all 7)                                        |
|  +-------------+  +-------------+                          |
|  | OTel SDK    |  | Zap Logger  |                          |
|  | (traces +   |  | + otelzap   |                          |
|  |  metrics)   |  |   bridge    |                          |
|  +------+------+  +------+------+                          |
+---------|-----------------|---------------------------------+
          | OTLP/gRPC       | stdout JSON
          v                 v
+------------------------------------------------------------+
| OTel Collector (DaemonSet)                                 |
|  Receivers: otlp, prometheus, filelog                      |
|  Processors: batch, memory_limiter, attributes, filter     |
|  Exporters: prometheusremotewrite, otlp (Jaeger), loki     |
+------+-------------------+-------------------+-------------+
       v                   v                   v
  Prometheus           Jaeger              Loki
  (metrics)           (traces)            (logs)
       |                   |                   |
       +-------------------+-------------------+
                           v
                        Grafana
```

---

## OTel SDK Configuration (Go Services)

```go
// Conceptual -- not runtime code
TracerProvider:
  Resource:
    service.name: "<service-name>"
    service.version: "<git-sha>"
    deployment.environment: "{env}"
    tenant.id: "<from-context>"  // per-request
  Exporter: OTLP gRPC -> otel-collector:4317
  Sampler: ParentBased(TraceIDRatioBased(1.0))  // 100% dev, 0.1 prod
  BatchSpanProcessor:
    MaxQueueSize: 2048
    MaxExportBatchSize: 512
    ScheduleDelay: 5s

MeterProvider:
  Exporter: OTLP gRPC -> otel-collector:4317
  PeriodicReader:
    Interval: 15s
```

### Mandatory Span Attributes

| Attribute | Source | Purpose |
|---|---|---|
| `tenant.id` | `context.Context` | Multi-tenant filtering |
| `service.name` | OTel resource | Service identification |
| `nats.subject` | NATS instrumentation | NATS subject for inter-service calls |
| `nats.stream` | NATS instrumentation | Stream name for event consumption |
| `db.system` | DB instrumentation | Database identification |
| `db.name` | DB instrumentation | Tenant database name |
| `http.method` | api-gateway auto-instrumentation | HTTP operation (gateway only) |
| `http.status_code` | api-gateway auto-instrumentation | HTTP response (gateway only) |

Note: No `rpc.method` or `rpc.grpc.status_code` -- no gRPC in the system.

---

## Metrics (Prometheus)

### Deployment

| Property | Prod | Dev |
|---|---|---|
| Deployment | Helm (kube-prometheus-stack) | Helm (kube-prometheus-stack) |
| Namespace | `platform-observability` | `platform-observability` |
| Storage | 100 GiB PVC (gp3) | 20 GiB PVC |
| Retention | 15 days | 3 days |
| Scrape Interval | 15s | 30s |

### Application Metrics (per service)

| Metric | Type | Labels |
|---|---|---|
| `nats_request_reply_duration_seconds` | Histogram | subject, status, tenant_id |
| `nats_request_reply_total` | Counter | subject, status, tenant_id |
| `nats_publish_total` | Counter | subject, tenant_id |
| `nats_consume_total` | Counter | subject, status, tenant_id |
| `nats_consume_duration_seconds` | Histogram | subject, tenant_id |
| `db_query_duration_seconds` | Histogram | operation, table, tenant_id |
| `db_connection_pool_active` | Gauge | tenant_id |
| `http_request_duration_seconds` | Histogram | method, path, status, tenant_id |
| `http_requests_total` | Counter | method, path, status, tenant_id |

Note: `http_*` metrics are emitted by api-gateway only (the sole HTTP service).

### Service-Specific Metrics

| Service | Metric | Purpose |
|---|---|---|
| access-control-service | `permission_cache_hit_ratio` | KV cache effectiveness |
| access-control-service | `permission_resolution_duration_seconds` | ABAC resolution time |
| notification-service | `smtp_delivery_duration_seconds` | SMTP round-trip |
| notification-service | `smtp_delivery_total{status}` | Success/failure rate |
| notification-service | `notification_queue_depth` | Pending notifications |
| identity-service | `auth_attempts_total{result}` | Login success/failure |
| identity-service | `active_sessions_gauge` | Active session count |
| tenant-service | `tenant_provisioning_duration_seconds` | Provisioning time |
| tenant-service | `tenant_db_count` | Total tenant databases |
| api-gateway | `websocket_connections_active` | Active WS connections |
| PgBouncer | `pgbouncer_pools_server_active` | Active server conns |
| PgBouncer | `pgbouncer_pools_client_waiting` | Client queue depth |

### Infrastructure Metrics (auto-scraped)

| Source | Scrape Target |
|---|---|
| NGINX Ingress | `:10254` metrics endpoint |
| NATS JetStream | NATS Prometheus exporter |
| PgBouncer | PgBouncer metrics exporter `:9127` |
| PostgreSQL (RDS) | CloudWatch -> Prometheus (via yace) |
| ElastiCache Redis | CloudWatch -> Prometheus (via yace) |
| Kubernetes | kube-state-metrics, node-exporter |

---

## Traces (Jaeger)

### Deployment

| Property | Prod | Dev |
|---|---|---|
| Strategy | Production (collector + query) | AllInOne |
| Collector Replicas | 2 | 1 |
| Storage | Elasticsearch (OpenSearch) | In-memory (badger) |
| Retention | 7 days | 1 day |
| Sampling | 10% head-based | 100% |

### Trace Propagation

- W3C TraceContext format (`traceparent`, `tracestate` headers)
- NATS messages carry trace context in message headers
- Go middleware propagates trace context across NATS request-reply
- api-gateway creates root spans from HTTP requests, propagates via NATS

### Cross-Service Trace Flow

```
[Browser] -> [CloudFront] -> [ALB] -> [NGINX] -> [api-gateway]
                                                  |
                                          NATS request-reply
                                                  |
                                       [identity-service]
                                          |           |
                                  [PostgreSQL]    [NATS publish]
                                                      |
                                              [NATS JetStream]
                                                  |        |
                                        [notification]  [access-ctrl]
                                          |                   |
                                  NATS req(branding)   [NATS KV cache]
                                          |
                                  [account-svc]
                                          |
                                    [SMTP send]
```

---

## Logs (Loki)

### Deployment

| Property | Prod | Dev |
|---|---|---|
| Mode | SimpleScalable | SingleBinary |
| Storage | S3 (`platform-loki-{env}`) | Local PVC |
| Retention | 30 days | 3 days |
| Index | BoltDB Shipper -> S3 | BoltDB local |

### Structured Log Format (Zap JSON)

```json
{
  "level": "info",
  "ts": "2026-03-16T10:00:00.000Z",
  "caller": "handler/user.go:42",
  "msg": "user created",
  "service": "identity-service",
  "tenant_id": "uuid",
  "user_id": "uuid",
  "trace_id": "abc123",
  "span_id": "def456",
  "request_id": "ghi789"
}
```

### Mandatory Log Fields

| Field | Source |
|---|---|
| `tenant_id` | Context |
| `trace_id` | OTel context |
| `span_id` | OTel context |
| `service` | Config |
| `request_id` | Middleware |

---

## Grafana Dashboards

| Dashboard | Key Panels |
|---|---|
| Platform Overview | Service status, error rates, P50/P95/P99 latency |
| Service Detail | NATS request rate, latency histogram, error breakdown |
| API Gateway | HTTP request rate, WebSocket connections, response codes |
| NATS JetStream | Stream sizes, consumer lag, delivery rates, DLQ depth |
| Database | PgBouncer pool stats, tenant DB count, query latency |
| Auth & Security | Login attempts, failures, session counts, rate limits |
| Notification Pipeline | Queue depth, SMTP latency, delivery success/failure |
| Tenant Overview | Request rate/error rate/latency by tenant |

---

## Alert Rules (Prometheus AlertManager)

| Alert | Condition | Severity | Runbook |
|---|---|---|---|
| HighErrorRate | 5xx > 5% for 5 min | Critical | `runbook/high-error-rate.md` |
| HighLatency | P99 > 2s for 10 min | Warning | `runbook/high-latency.md` |
| PodCrashLoop | Restarts > 3 in 15 min | Critical | `runbook/pod-crash-loop.md` |
| NATSConsumerLag | Pending > 1000, 5 min | Warning | `runbook/nats-consumer-lag.md` |
| NATSDLQGrowth | DLQ msg count increasing | Warning | `runbook/nats-dlq.md` |
| PgBouncerPoolExhausted | client_waiting > 10, 5 min | Critical | `runbook/pgbouncer-pool.md` |
| TenantDBConnExhausted | Active > 80% pool, 5 min | Critical | `runbook/tenant-db-conn.md` |
| SMTPDeliveryFailure | Failure > 10%, 10 min | Warning | `runbook/smtp-failure.md` |
| CertificateExpiry | Expires < 14 days | Warning | `runbook/cert-expiry.md` |
| DiskSpaceLow | PVC > 85% | Warning | `runbook/disk-space.md` |

**Notification channels:**
- Critical -> PagerDuty
- Warning -> Slack #platform-alerts

---

## Audit Trail (SOC2 / GDPR)

### Audit Event Schema

| Field | Value |
|---|---|
| `audit.action` | CREATE, UPDATE, DELETE, DEACTIVATE |
| `audit.entity_type` | user, role, group, template, tenant |
| `audit.entity_id` | UUID |
| `audit.actor_id` | UUID |
| `audit.tenant_id` | Tenant context |
| `audit.timestamp` | ISO-8601 |
| `audit.changes` | JSON diff (for updates) |

### Retention

| Env | Retention | Storage |
|---|---|---|
| prod | 1 year (SOC2) | Loki + S3 (Glacier at 90d) |
| staging | 30 days | Loki only |
| dev | 7 days | Loki only |

---

## Runbook Stubs

Each critical alert has a corresponding runbook stub:

| Runbook | Covers |
|---|---|
| `high-error-rate.md` | Identify failing service, check NATS connectivity, check DB connectivity |
| `pod-crash-loop.md` | Check logs, verify secrets mounted, check resource limits, check liveness probe |
| `pgbouncer-pool.md` | Check tenant count, connection limits, idle timeout, scale PgBouncer |
| `tenant-db-conn.md` | Check per-tenant pool size, identify hot tenants, increase PgBouncer limits |
| `nats-consumer-lag.md` | Identify lagging consumer, scale consumer service, check ack timeouts |
| `nats-dlq.md` | Inspect DLQ messages, identify root cause, replay after fix |
| `smtp-failure.md` | Check SMTP credentials, test connectivity, check rate limits, circuit breaker status |
| `cert-expiry.md` | Verify cert-manager issuer, check renewal logs, manual renewal if needed |

---

## Revision History

| Date | Run | Change |
|---|---|---|
| 2026-03-16 | 858978e0 | Full rewrite: removed gRPC metrics, added NATS request-reply metrics, added PgBouncer metrics, added tenant-service metrics, added api-gateway HTTP/WS metrics, added runbook stubs (SRE-1 fix), added per-environment sizing, added DLQ growth alert |
| 2026-03-10 | 4f5f5de0 | Initial observability. gRPC and HTTP metrics for all services. |
