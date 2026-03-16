<!-- Generated: 2026-03-16T10:45:00Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->

# SLO Definitions — Platform Foundation

**Author:** Simulated SRE Lead
**Run:** 858978e0-72d7-4160-8f9a-9494cf138bb9
**Status:** Proposed (pending team review and stakeholder agreement)

Note: All inter-service SLIs use NATS request-reply metrics, not HTTP or gRPC metrics.
HTTP metrics apply only to api-gateway (the sole HTTP service).

---

## SLO Framework

Each SLO follows: SLI (measured metric), SLO (target), Window (rolling 30 days),
Error Budget (allowed failures), and PromQL measurement expression.

---

## 1. api-gateway

The only HTTP-facing service. All external requests pass through here.

### SLO-GW-1: HTTP Availability

| Property | Value |
|---|---|
| SLI | Ratio of non-5xx responses to total HTTP requests |
| SLO | 99.9% (rolling 30 days) |
| Error Budget | 43.2 min downtime equivalent per month |
| PromQL | `sum(rate(http_requests_total{service="api-gateway",status!~"5.."}[30d])) / sum(rate(http_requests_total{service="api-gateway"}[30d]))` |

### SLO-GW-2: HTTP P99 Latency

| Property | Value |
|---|---|
| SLI | P99 of HTTP request duration (all paths) |
| SLO | P99 < 300ms (rolling 30 days) |
| Error Budget | 1% of requests may exceed 300ms |
| PromQL | `histogram_quantile(0.99, rate(http_request_duration_seconds_bucket{service="api-gateway"}[30d]))` |

**Rationale:** Gateway adds JWT validation + NATS request-reply overhead. 300ms P99 is tight but
achievable: NATS request-reply to identity-service + access-control-service cache hit should be
< 20ms combined; remaining 280ms for network, JWT parsing, and NATS publish latency.

### SLO-GW-3: WebSocket Availability

| Property | Value |
|---|---|
| SLI | WebSocket connection establishment success rate |
| SLO | 99.5% (rolling 30 days) |
| Error Budget | 0.5% of WS connection attempts may fail |

---

## 2. identity-service

### SLO-ID-1: Authentication Availability (NATS)

| Property | Value |
|---|---|
| SLI | Ratio of successful NATS request-reply responses on `tenant.*.identity.user.authenticate` to total requests. Timeout or error replies count as failures. |
| SLO | 99.9% (rolling 30 days) |
| Error Budget | 43.2 min equivalent per month |
| PromQL | `sum(rate(nats_request_reply_total{service="identity-service",subject=~".*identity.user.authenticate",status="success"}[30d])) / sum(rate(nats_request_reply_total{service="identity-service",subject=~".*identity.user.authenticate"}[30d]))` |

**Rationale:** Authentication is the front door. Failure means no user can log in.

### SLO-ID-2: Authentication P99 Latency (NATS)

| Property | Value |
|---|---|
| SLI | P99 NATS request-reply latency for `user.authenticate` |
| SLO | P99 < 200ms (rolling 30 days) |
| Error Budget | 1% of auth calls may exceed 200ms |
| PromQL | `histogram_quantile(0.99, rate(nats_request_reply_duration_seconds_bucket{service="identity-service",subject=~".*identity.user.authenticate"}[30d]))` |

### SLO-ID-3: Session Validation Availability

| Property | Value |
|---|---|
| SLI | Ratio of successful `user.validate-session` NATS request-reply responses |
| SLO | 99.95% (rolling 30 days) |
| Error Budget | 21.6 min equivalent per month |

**Rationale:** Session validation is called on every authenticated request via api-gateway.
Failures cascade to all users. Higher target than generic availability.

### SLO-ID-4: User API Availability (NATS)

| Property | Value |
|---|---|
| SLI | Ratio of non-error NATS request-reply responses for all identity user/group subjects |
| SLO | 99.9% (rolling 30 days) |
| Error Budget | 0.1% of user API calls may fail |

---

## 3. access-control-service

This service is on the critical path of every access-controlled operation.

### SLO-AC-1: Permission Check Availability (NATS)

| Property | Value |
|---|---|
| SLI | Ratio of successful NATS request-reply responses on `tenant.*.access.check` to total calls. Timeout or error count as failures. |
| SLO | 99.95% (rolling 30 days) |
| Error Budget | 21.6 min equivalent per month |
| PromQL | `sum(rate(nats_request_reply_total{service="access-control-service",subject=~".*access.check",status="success"}[30d])) / sum(rate(nats_request_reply_total{service="access-control-service",subject=~".*access.check"}[30d]))` |

**Rationale:** Every access-controlled operation calls CheckPermission. 99.95% because failures
cause cascading authorization denials across the entire platform.

### SLO-AC-2: Permission Check P99 Latency (NATS)

| Property | Value |
|---|---|
| SLI | P99 NATS request-reply latency for `access.check` |
| SLO | P99 < 30ms (rolling 30 days) |
| Error Budget | 1% of calls may exceed 30ms |
| PromQL | `histogram_quantile(0.99, rate(nats_request_reply_duration_seconds_bucket{service="access-control-service",subject=~".*access.check"}[30d]))` |

**Rationale:** KV_PERMISSION_CACHE hit (> 90% expected) should return in < 5ms. 30ms P99 covers
cache misses requiring DB lookup + NATS request to identity-service for user roles.

### SLO-AC-3: Permission Resolution Availability (NATS)

| Property | Value |
|---|---|
| SLI | Ratio of successful `access.resolve` NATS request-reply responses |
| SLO | 99.9% (rolling 30 days) |
| Error Budget | 0.1% of resolve calls may fail |

### SLO-AC-4: Cache Hit Ratio

| Property | Value |
|---|---|
| SLI | Permission cache hit ratio (KV_PERMISSION_CACHE hits / total checks) |
| SLO | >= 90% cache hit rate (rolling 24 hours) |
| Error Budget | Cache hit rate below 90% for no more than 2.4 hours/day |
| PromQL | `permission_cache_hit_ratio{service="access-control-service"}` |

---

## 4. org-structure-service

### SLO-ORG-1: API Availability (NATS)

| Property | Value |
|---|---|
| SLI | Ratio of non-error NATS request-reply responses for all org subjects |
| SLO | 99.9% (rolling 30 days) |
| Error Budget | 0.1% of requests may fail |

### SLO-ORG-2: Department Subtree P99 Latency

| Property | Value |
|---|---|
| SLI | P99 NATS request-reply latency for `org.department.subtree` |
| SLO | P99 < 50ms (rolling 30 days) |
| Error Budget | 1% of calls may exceed 50ms |
| PromQL | `histogram_quantile(0.99, rate(nats_request_reply_duration_seconds_bucket{service="org-structure-service",subject=~".*org.department.subtree"}[30d]))` |

**Rationale:** Subtree is called by access-control-service for department-scope ABAC. Closure table
provides O(1) retrieval. 50ms accounts for PgBouncer + RDS latency.

---

## 5. notification-service

### SLO-NOTIF-1: Event Processing Availability

| Property | Value |
|---|---|
| SLI | Ratio of successfully acked NATS events to total events received (across all notification consumers). NAK + DLQ route count as failures. |
| SLO | 99.5% (rolling 30 days) |
| Error Budget | 0.5% of notification events may fail |
| PromQL | `sum(rate(nats_consume_total{service="notification-service",status="ack"}[30d])) / sum(rate(nats_consume_total{service="notification-service"}[30d]))` |

**Rationale:** Notification depends on external SMTP providers with their own SLAs. Lower target
reflects real-world SMTP delivery characteristics.

### SLO-NOTIF-2: Email Delivery P99 Latency

| Property | Value |
|---|---|
| SLI | P99 of NATS receive-to-SMTP-delivery-confirmation duration |
| SLO | P99 < 30 seconds (rolling 30 days) |
| Error Budget | 1% of email deliveries may exceed 30 seconds |
| PromQL | `histogram_quantile(0.99, rate(smtp_delivery_duration_seconds_bucket{service="notification-service"}[30d]))` |

### SLO-NOTIF-3: Consumer Lag

| Property | Value |
|---|---|
| SLI | Maximum pending messages across all notification consumers |
| SLO | < 500 messages 99% of the time (rolling 30 days) |
| Error Budget | Consumer lag may exceed 500 for no more than 7.2 hours/month |

---

## 6. account-service

### SLO-ACCT-1: API Availability (NATS)

| Property | Value |
|---|---|
| SLI | Ratio of non-error NATS request-reply responses for all account subjects |
| SLO | 99.9% (rolling 30 days) |
| Error Budget | 0.1% of requests may fail |

### SLO-ACCT-2: Branding Get P99 Latency

| Property | Value |
|---|---|
| SLI | P99 NATS request-reply latency for `account.branding.get` |
| SLO | P99 < 20ms (rolling 30 days) |
| Error Budget | 1% of branding calls may exceed 20ms |

**Rationale:** KV_BRANDING_CACHE hit returns in < 5ms. 20ms covers cache miss + DB read.

---

## 7. tenant-service

### SLO-TENANT-1: Tenant Resolution Availability (NATS)

| Property | Value |
|---|---|
| SLI | Ratio of successful `tenant.resolve` NATS request-reply responses |
| SLO | 99.9% (rolling 30 days) |
| Error Budget | 0.1% of tenant resolution calls may fail |

**Rationale:** api-gateway calls `tenant.resolve` on every request. Failures mean no request
can proceed for that tenant.

### SLO-TENANT-2: Provisioning Completion Time

| Property | Value |
|---|---|
| SLI | P99 duration from provisioning request to `tenant.provisioned` event |
| SLO | P99 < 60 seconds (rolling 30 days) |
| Error Budget | 1% of provisioning operations may exceed 60 seconds |
| PromQL | `histogram_quantile(0.99, rate(tenant_provisioning_duration_seconds_bucket{service="tenant-service"}[30d]))` |

---

## Platform-Wide SLOs

### SLO-PLATFORM-1: End-to-End HTTP Availability

| Property | Value |
|---|---|
| SLI | Ratio of non-5xx responses across all public HTTP endpoints (api-gateway) |
| SLO | 99.9% (rolling 30 days) |
| Error Budget | 43.2 minutes of 5xx responses per month |

### SLO-PLATFORM-2: End-to-End P95 Latency

| Property | Value |
|---|---|
| SLI | P95 HTTP request duration across all public endpoints |
| SLO | P95 < 500ms (rolling 30 days) |
| Error Budget | 5% of requests may exceed 500ms |

### SLO-PLATFORM-3: NATS Event Processing Rate

| Property | Value |
|---|---|
| SLI | Ratio of successfully acked events to total events across all JetStream streams |
| SLO | 99.9% (rolling 30 days) |
| Error Budget | 0.1% of events may fail processing |

---

## SLO Summary Table

| SLO ID | Service | Indicator | Target | Window |
|---|---|---|---|---|
| SLO-GW-1 | api-gateway | HTTP availability | 99.9% | 30d |
| SLO-GW-2 | api-gateway | HTTP P99 latency | < 300ms | 30d |
| SLO-GW-3 | api-gateway | WebSocket availability | 99.5% | 30d |
| SLO-ID-1 | identity | Auth NATS availability | 99.9% | 30d |
| SLO-ID-2 | identity | Auth NATS P99 latency | < 200ms | 30d |
| SLO-ID-3 | identity | Session validation availability | 99.95% | 30d |
| SLO-ID-4 | identity | User API availability | 99.9% | 30d |
| SLO-AC-1 | access-control | Permission check availability | 99.95% | 30d |
| SLO-AC-2 | access-control | Permission check P99 latency | < 30ms | 30d |
| SLO-AC-3 | access-control | Permission resolve availability | 99.9% | 30d |
| SLO-AC-4 | access-control | Cache hit ratio | >= 90% | 24h |
| SLO-ORG-1 | org-structure | API availability | 99.9% | 30d |
| SLO-ORG-2 | org-structure | Subtree P99 latency | < 50ms | 30d |
| SLO-NOTIF-1 | notification | Event processing availability | 99.5% | 30d |
| SLO-NOTIF-2 | notification | Email delivery P99 latency | < 30s | 30d |
| SLO-NOTIF-3 | notification | Consumer lag | < 500 msgs P99 | 30d |
| SLO-ACCT-1 | account | API availability | 99.9% | 30d |
| SLO-ACCT-2 | account | Branding get P99 latency | < 20ms | 30d |
| SLO-TENANT-1 | tenant | Resolve availability | 99.9% | 30d |
| SLO-TENANT-2 | tenant | Provisioning P99 duration | < 60s | 30d |
| SLO-PLATFORM-1 | all | HTTP availability | 99.9% | 30d |
| SLO-PLATFORM-2 | all | P95 HTTP latency | < 500ms | 30d |
| SLO-PLATFORM-3 | all | NATS event processing | 99.9% | 30d |

---

## Burn-Rate Alert Configuration

For every availability SLO, use multi-window multi-burn-rate alerts:

| Burn Rate | Long Window | Short Window | Severity | Meaning |
|---|---|---|---|---|
| 14.4x | 1 hour | 5 min | Critical (PagerDuty) | 2% of 30d budget consumed in 1 hour |
| 6x | 6 hours | 30 min | Critical (PagerDuty) | 5% of budget in 6 hours |
| 3x | 1 day | 2 hours | Warning (Slack) | 10% of budget in 1 day |
| 1x | 3 days | 6 hours | Info (dashboard) | On track to exhaust budget |

Example for SLO-AC-1 (99.95%): 14.4x fires when error rate > 14.4 * 0.05% = 0.72% for 1 hour.

---

## Implementation Notes

1. **Prometheus recording rules**: Pre-compute SLI ratios as recording rules to avoid expensive
   real-time queries at alert evaluation time.
2. **Grafana SLO dashboard**: One panel per SLO showing current SLI value, error budget remaining
   (as percentage and minutes), and 30-day trend.
3. **Error budget policy**: When error budget drops below 10% of monthly allocation, freeze feature
   work for that service and prioritize reliability improvements until budget recovers.
4. **SLO review cadence**: Quarterly. Tighten latency SLOs as caching warms. Loosen availability
   targets only with explicit stakeholder sign-off.
5. **Tenant-scoped SLOs (future)**: When multi-tenant isolation SLAs are offered, add per-tenant
   error budget tracking. Use `tenant_id` label in all SLI queries.
