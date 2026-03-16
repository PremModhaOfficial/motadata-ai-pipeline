<!-- Generated: 2026-03-16T10:45:00Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->

# SRE Operational Readiness Review

**Reviewer:** Simulated SRE Lead
**Run:** 858978e0-72d7-4160-8f9a-9494cf138bb9
**Date:** 2026-03-16
**Verdict:** CONDITIONAL PASS — 2 CRITICAL, 8 HIGH, 7 MEDIUM gaps

---

## Executive Summary

Significant progress from run `4f5f5de0`. All three previous blockers (deployment strategy,
RTO/RPO targets, runbook stubs) are resolved. NATS-only inter-service communication is fully
enforced. Database-per-tenant with PgBouncer and automated provisioning is a well-considered
design. The primary new operational risks introduced in this run are: (1) incomplete NATS upgrade
procedure, (2) tenant DB restore runbook is not executable at 3 AM, (3) RDS connection headroom
exhausted at 50 tenants, and (4) OTel Collector failures are silent. These must be resolved before
a production launch.

---

## Event-Driven Gate

PASS. All inter-service communication uses NATS JetStream exclusively. The decomposition summary,
NATS design, and infrastructure summary all confirm no HTTP between services and no gRPC anywhere.
The API gateway is the sole HTTP entry point, translating external HTTP to NATS request-reply.
The canary AnalysisTemplate correctly queries `nats_request_reply_total` (not HTTP metrics),
confirming backend services have no HTTP endpoints. Per-service NATS credential isolation enforces
domain boundaries at the transport layer. No NATS-only violations detected.

---

## 1. Deployment Safety

### Present

Argo Rollouts canary is defined for api-gateway, identity-service, and access-control-service with
a 10/30/60/100% step progression and 5-minute pauses. An AnalysisTemplate gates promotion on NATS
request-reply success rate >= 95% checked every 60 seconds. Non-critical services use
`maxUnavailable: 0, maxSurge: 1`. ArgoCD GitOps auto-sync with self-heal is configured with retry
backoff up to 3 minutes. A pre-deployment checklist requiring staging test pass and migration
verification is defined.

### Gaps

**CRITICAL (SRE-C1): NATS StatefulSet uses OnDelete strategy with no documented rolling procedure.**
OnDelete is correct for a Raft StatefulSet to prevent simultaneous replacement, but the design
does not document how to safely perform a NATS upgrade: which pod to drain first, how to verify
Raft consensus before proceeding to the next pod, what the minimum cluster health state is to
continue. An on-call engineer performing a security patch on NATS at 3 AM has no procedure to
follow. Simultaneous manual deletion of two NATS pods would drop below quorum (R=3 needs 2 alive),
risking a window where JetStream is unavailable and services begin failing NATS health probes.

**HIGH (SRE-H1): No automated migration gate in the canary pipeline.**
The pre-deployment checklist includes "Database migrations tested on staging" as a manual checkbox.
An emergency patch deployment at 3 AM may bypass this check. The migration safety rules
(backwards-compatible, `lock_timeout = 5s`, `statement_timeout = 30s`) are defined in the
tenant-infrastructure doc but not enforced by the CI pipeline. A migration compatibility validator
(e.g., a job that dry-runs the migration against a staging copy before promoting) would close this.

**HIGH (SRE-H2): No feature flags for targeted rollback.**
Canary rollback reverts the entire service. A bug in notification template rendering rolls back all
of notification-service, including unrelated SMTP routing logic. The NATS KV infrastructure (already
deployed for permission-cache and branding-cache) could host a `KV_FEATURE_FLAGS` bucket at zero
incremental cost. This is especially important for tenant-service, where a provisioning rollback
mid-execution leaves an orphaned `tenant_{id}` database.

**MEDIUM (SRE-M1): Canary analysis is statistically weak at 10% initial weight.**
The AnalysisTemplate uses a 5-minute rate window (`[5m]`) for the success rate query. At `setWeight: 10`,
only 10% of traffic hits the canary. For a service handling 100 req/min, the canary receives 10
req/min — 50 requests in the 5-minute window — which is insufficient to detect a 2% error rate
with statistical confidence. `startingStep: 1` means analysis begins immediately at this weak
signal level. Increasing `pause` to 10 minutes or setting `startingStep: 2` (start analysis at
30% weight) would improve signal quality.

---

## 2. Observability

### Present

OTel SDK feeds metrics (Prometheus), traces (Jaeger), and logs (Loki) via an OTel Collector
DaemonSet. All telemetry carries `tenant_id`. Span attributes include `nats.subject` and
`nats.stream`. Eight Grafana dashboards exist including a NATS JetStream dashboard with consumer
lag panels and a PgBouncer pool stats dashboard. Ten alert rules with PagerDuty (Critical) and
Slack (Warning) routing. Eight runbook stubs covering all critical conditions.

### Gaps

**HIGH (SRE-H3): OTel Collector DaemonSet failure is silent — no self-monitoring alert.**
One OTel Collector per node means a crashing collector silently stops all telemetry from that
node's pods. Metrics stop incrementing, traces are dropped, logs stop shipping. No alert is defined
for "OTel Collector is not reporting." An on-call engineer debugging a production incident cannot
distinguish "service is healthy but its collector crashed" from "service has no traffic." Recommend
adding a `otel_collector_up` scrape target and a `OTelCollectorDown` alert with Critical severity,
plus a Prometheus health check on the Collector's own `/metrics` endpoint.

**HIGH (SRE-H4): 10% head-based Jaeger sampling will miss errors on low-traffic tenants.**
With head-based sampling at 10%, a P99 latency spike on `tenant.*.access.resolve` during a
low-traffic period will produce zero traces for most tenants. The OTel Collector supports a
tail-sampling processor that can capture 100% of traces where any span has status=error or
duration > 500ms. This is not configured. For a multi-tenant platform where one tenant's anomalous
behavior must be diagnosable independently, tail-based sampling on errors is a requirement.

**MEDIUM (SRE-M2): NATSDLQGrowth alert threshold is "increasing" — not a numeric condition.**
The alert fires when "DLQ msg count increasing," which fires on any non-zero growth regardless of
magnitude. A DLQ depth of 1 growing to 2 triggers PagerDuty noise. The threshold should be a
minimum floor (> 10 messages) combined with a growth rate (> 5 new messages per minute sustained
for 10 minutes). A stable DLQ of a few stale messages from a past incident should not page on-call.

**MEDIUM (SRE-M3): No per-tenant connection saturation alert.**
The tenant-overview dashboard shows per-tenant metrics but no alert fires when a single tenant
consumes a disproportionate share of PgBouncer connections. A "hot tenant" exhausting 80% of the
500-connection pool blocks all other tenants before the global `PgBouncerPoolExhausted` alert
fires. A per-tenant alert (`pgbouncer_pools_server_active{database=~"tenant_.*"} / 500 > 0.3`)
would enable proactive throttling before global saturation.

---

## 3. Disaster Recovery

### Present

Six DR scenarios are documented with RTO/RPO targets. RPO = 5 minutes (RDS PITR). RTO = 15 minutes
(Multi-AZ automatic failover), 30 minutes (tenant PITR restore). NATS partial recovery = 5 minutes
(Raft leader election), full recovery = 15 minutes. Region failure is accepted risk with 4-6 hour
manual RTO. NATS KV R=3 replication provides RPO = 0 for caches.

### Gaps

**CRITICAL (SRE-C2): Tenant database restore procedure is not executable at 3 AM.**
Scenario 5 (tenant DB corruption) describes the recovery as "Create temporary RDS instance from
snapshot, pg_dump the specific tenant database, pg_restore into production RDS." This omits
the critical operational decisions required at 3 AM: (a) which AWS CLI command initiates PITR to a
specific timestamp, (b) how to identify the correct restore time from error logs, (c) whether to
suspend the tenant (blocking writes) before the restore or allow divergent writes during the
restoration window, (d) the exact `pg_dump --dbname` connection string targeting a single database
on the temporary RDS instance, and (e) how to verify data integrity post-restore. The stated
30-minute RTO is only achievable with a complete, executable runbook — not a prose description.

**HIGH (SRE-H5): Monthly cross-region snapshots create GDPR Article 17 residual data exposure.**
Cross-region snapshots copy to us-west-2 monthly. If a tenant requests GDPR deletion and data
exists in a cross-region snapshot taken up to 30 days prior, that data persists in us-west-2 for
up to 60 days post-deletion. GDPR Article 17 requires erasure "without undue delay." The
architecture must either increase cross-region snapshot frequency, implement cross-region snapshot
deletion on tenant offboarding, or formally document the residual retention period in the privacy
policy with customer notification. This is a legal compliance gap, not a preference.

**MEDIUM (SRE-M4): NATS PVC EBS snapshot schedule is not defined.**
Scenario 4 (NATS full cluster loss) cites "Restore NATS PVCs from EBS snapshots" but the backup
strategy covers only RDS. The NATS StatefulSet uses 50 GiB `gp3` PVCs per node. Without an AWS
Data Lifecycle Manager policy scheduling daily EBS snapshots for these PVCs, full NATS cluster
recovery falls back to "accept message loss." WorkQueue retention means in-flight unacked messages
may be lost, which for `notif-user-welcome` (max_deliver=5) means some welcome emails are never
sent during a full NATS cluster loss.

---

## 4. Capacity Planning

### Present

Cost projections extend to 50-200 tenants. HPA uses both CPU and NATS-specific custom metrics
(consumer lag > 100 for notification-service, request RPS > 500/1000 for gateway/identity/access).
PgBouncer scaling guidance is tiered by tenant count. NATS stream `max_bytes` limits prevent
unbounded growth. CloudFront handles CDN traffic scaling automatically.

### Gaps

**HIGH (SRE-H6): RDS connection headroom is exhausted at 50 tenants.**
PgBouncer `max_db_connections = 500` with 2 PgBouncer pods = 1000 total attempts to RDS, but RDS
`max_connections = 500` per the custom parameter group. At 50 tenants x 5 connections/tenant = 250
connections per PgBouncer pod x 2 pods = 500 connections total — exactly at the RDS limit with
zero headroom for spikes or control-plane connections. Adding `platform-pgbouncer` load to the
calculation: the control-plane database also needs connections. At peak, a single burst tenant
can push the system over the 500-connection limit, causing `FATAL: sorry, too many clients already`
for all tenants. The alert `PgBouncerPoolExhausted` watches client_waiting, not server-side
exhaustion. An additional alert on `pg_stat_activity count > 450` on the RDS side is needed.

**HIGH (SRE-H7): NATS stream capacity runbook is absent for the largest streams.**
STREAM_NOTIFICATION and STREAM_IDENTITY are capped at 1 GiB each. With WorkQueue retention,
steady-state size equals (unacked messages x average message size). If notification-service is
degraded (e.g., SMTP provider outage), NATS consumer lag grows and STREAM_NOTIFICATION fills.
When `max_bytes` is reached with `Discard: Old`, NATS drops the oldest unacked messages silently.
Welcome emails and password reset emails are lost without a DLQ route. The alert
`nats_jetstream_stream_bytes > 80%` fires, but the runbook for `nats-consumer-lag.md` covers lag
scaling, not what to do when the stream is full and messages are being dropped.

**MEDIUM (SRE-M5): org-structure-service has min=1 with no PDB and is on the ABAC hot path.**
org-structure-service serves `tenant.*.org.department.subtree` which access-control-service calls
for every "my_department" scope ABAC resolution. With min=1 and no Pod Disruption Budget defined
(PDB table shows api-gateway, identity, access-control, NATS, and PgBouncer — not org-structure),
a node drain evicts the single pod and its replacement takes 30-60 seconds. During this window,
all ABAC checks involving department scope return errors. Setting min=2 and adding a
`minAvailable: 1` PDB costs ~100m CPU and 128Mi memory — negligible compared to the impact.

---

## 5. Incident Response

### Present

PagerDuty for Critical and Slack for Warning alerts. Ten alert rules. Eight runbook stubs
describing the scope of each runbook. Pre-deployment checklist. Tenant ID in all telemetry enables
rapid scoping. NATS dashboard shows per-stream consumer lag and DLQ depth.

### Gaps

**HIGH (SRE-H8): On-call ownership is not defined per service or alert.**
Runbook stubs describe what to investigate but do not specify who receives the alert, who owns
the service, who can authorize emergency remediations (e.g., increase RDS connection limit, restart
PgBouncer, drain a NATS node), or what the escalation path is when the primary responder cannot
resolve the incident. A service ownership table mapping each service to a primary team, primary
on-call contact, and escalation path must exist in the runbook repository before production launch.
Without it, a 3 AM `TenantDBConnExhausted` alert may result in 30 minutes of responder confusion
before the right person is engaged.

**MEDIUM (SRE-M6): Runbook stubs are single-sentence descriptions, not executable procedures.**
Each runbook is described as a one-line summary (e.g., "Check tenant count, connection limits,
idle timeout, scale PgBouncer"). An on-call engineer at 3 AM needs: (1) a diagnostic PromQL/LogQL
query to copy and run, (2) a decision tree, (3) the exact kubectl or AWS CLI command to execute a
remediation, and (4) a rollback command if the remediation worsens the situation. Stubs are a
prerequisite, not a runbook. Stubs should be elevated to full runbooks before production.

---

## 6. NATS Operations

### Present

14 durable pull consumers with explicit ack. Consumer lag alert at > 1000 pending. DLQ stream with
30-day retention. Per-service NATS credential isolation (services can only publish/subscribe to
their own domain subjects plus `dlq.>`). KV TTL-based eviction for session and permission caches.
Subject naming verified against decomposition summary.

### Gaps

**HIGH (SRE-H3 supplement): Messages that exhaust max_deliver are not automatically routed to DLQ.**
When a consumer like `notif-user-welcome` reaches `max_deliver: 5`, NATS stops delivering the
message but does not move it to `dlq.>`. With WorkQueue retention the message remains in
STREAM_IDENTITY consuming storage and contributing to the pending count. The `NATSDLQGrowth` alert
only covers messages explicitly published to `dlq.*` by application code. Messages exhausting
max_deliver without an application-level DLQ route are invisible to all current alerts. Each
consumer's message handler must explicitly publish to `dlq.{stream}.{subject}` upon final failure
detection. This is an implementation requirement, not an infrastructure one.

**MEDIUM (SRE-M7): NATS KV tenant offboarding is manual and O(session count) per tenant.**
The offboarding procedure lists "Invalidate NATS KV cache entries for the tenant" as a step, but
NATS KV has no bulk-delete-by-prefix operation. For `KV_SESSION_CACHE` keyed `{tenant_id}.{token_hash}`,
offboarding a tenant with 500 sessions requires scanning all keys with `KV.Keys()` and deleting
each individually. This is O(N) blocking I/O in the offboarding goroutine and may take 10-30
seconds for large tenants. The offboarding sequence must use a pagination-aware batch delete with
a timeout, and the operation should be a background goroutine with progress tracking.

---

## 7. Database-Per-Tenant Operations

### Present

PgBouncer dynamic ConfigMap with RELOAD after provisioning. Coordinated migration with batch-of-5
parallel execution, rollback on failure, and migration monitoring metrics
(`tenant_migration_pending_count`, `tenant_migration_failures_total`). Tenant lifecycle states
(provisioning, active, suspended, failed) with PgBouncer behavior per state documented.
PITR-based backup with 5-minute granularity and per-tenant restore procedure.

### Gaps

**HIGH (SRE-H9): PgBouncer RELOAD during provisioning has a race condition window.**
The provisioning sequence adds a new database entry to the PgBouncer ConfigMap and then triggers
RELOAD. Between ConfigMap update and RELOAD completion (which can take 1-5 seconds), new requests
for the tenant receive "no such database" errors from PgBouncer. The provisioning flow must include
a post-RELOAD readiness wait (e.g., retry a test connection up to 30 seconds) before publishing
`tenant.provisioned`. Additionally, if a PgBouncer pod is undergoing a rolling update concurrently
with provisioning, the new pod may miss the ConfigMap update until its next sync cycle. This race
condition has no documented mitigation or test coverage requirement.

**HIGH (SRE-H10): Migration failure leaves tenants in an unknown version state with no query.**
When migration batch processing stops on failure, tenants 4 and 5 in a batch of 5 are unmigrated,
but the control-plane tenant registry has no `schema_version` column shown in the design. The alert
`tenant_migration_failures_total` fires but the on-call engineer cannot query "which tenants are
on migration version N vs N-1" without direct access to each tenant's schema_migrations table.
A `current_migration_version` field in the control-plane tenants table must be updated atomically
with each successful migration, and the ops runbook must include the query:
`SELECT id, name, current_migration_version FROM tenants WHERE current_migration_version < $latest`.

---

## Summary

| ID | Severity | Area | Finding |
|---|---|---|---|
| SRE-C1 | CRITICAL | Deployment | NATS OnDelete upgrade procedure not documented |
| SRE-C2 | CRITICAL | DR | Tenant DB restore procedure is not executable at 3 AM |
| SRE-H1 | HIGH | Deployment | No automated migration gate in canary pipeline |
| SRE-H2 | HIGH | Deployment | No feature flags for sub-service targeted rollback |
| SRE-H3 | HIGH | Observability | OTel Collector failure is silent, no health alert |
| SRE-H4 | HIGH | Observability | 10% Jaeger sampling misses errors on low-traffic tenants |
| SRE-H5 | HIGH | DR | Monthly cross-region copies create GDPR Article 17 exposure |
| SRE-H6 | HIGH | Capacity | RDS 500-connection limit exhausted at 50 tenants |
| SRE-H7 | HIGH | Capacity | No runbook for NATS stream full / message drop scenario |
| SRE-H8 | HIGH | Incident Response | On-call ownership table not defined |
| SRE-H9 | HIGH | Tenant Ops | PgBouncer RELOAD race during tenant provisioning |
| SRE-H10 | HIGH | Tenant Ops | No per-tenant migration version query for incident triage |
| SRE-M1 | MEDIUM | Deployment | Canary analysis statistically weak at 10% weight |
| SRE-M2 | MEDIUM | Observability | NATSDLQGrowth alert threshold undefined ("increasing") |
| SRE-M3 | MEDIUM | Observability | No per-tenant connection saturation alert |
| SRE-M4 | MEDIUM | DR | NATS PVC EBS snapshot schedule not defined |
| SRE-M5 | MEDIUM | Capacity | org-structure-service min=1 with no PDB, on ABAC hot path |
| SRE-M6 | MEDIUM | Incident Response | Runbook stubs are descriptions, not executable procedures |
| SRE-M7 | MEDIUM | NATS Ops | KV tenant offboarding is O(sessions), may block offboarding |

---

## Previous Run Blockers — Verification

| Previous ID | Previous Finding | Status |
|---|---|---|
| SRE-1 | No canary/progressive delivery | RESOLVED — Argo Rollouts canary with AnalysisTemplate |
| SRE-2 | No RTO/RPO targets | RESOLVED — Component and service-level targets across 6 scenarios |
| SRE-3 | No runbooks | RESOLVED (PARTIAL) — Stubs exist; full runbooks still needed (see SRE-M6) |
