<!-- Generated: 2026-03-10T07:45:00Z | Run: 4f5f5de0-118c-4e72-8250-9f5498fd4b9a -->

# Platform Foundation — Architecture Document

**Run ID:** `4f5f5de0-118c-4e72-8250-9f5498fd4b9a`
**Status:** Final (post-review synthesis)
**Review Verdicts:** CTO — Approved with Conditions | Security — Conditional Pass | SRE — Conditional Pass | Tech Lead — Conditional Approve | Product — Conditional Approval

---

## 1. System Overview

The Platform Foundation is a multi-tenant ITSM platform module providing identity, access control, organizational structure, notifications, and account management. It serves as the base layer for downstream Incident and Asset modules.

**Tech Stack:** Go 1.22+ microservices, PostgreSQL 16 with database-per-tenant isolation, NATS JetStream, AWS EKS with Kubernetes NetworkPolicy + cert-manager, Cognito + OPA, OpenTelemetry.

---

## 2. Service Decomposition

Five Go microservices derived from 8 bounded contexts via DDD analysis.

| # | Service | Bounded Contexts | Tables | REST Endpoints | gRPC Methods |
|---|---|---|---|---|---|
| 1 | **identity-service** | Identity/Auth + User Mgmt + Group Mgmt | 8 | 23 | 6 (GetUser, GetUserRoles, GetUserGroups, GetGroupRoles, GetUsersByGroup, ValidateSession) |
| 2 | **access-control-service** | Access Control | 3 | 9 | 2 (ResolvePermissions, CheckPermission) |
| 3 | **org-structure-service** | Org Structure | 3 | 15 | 2 (GetDepartmentSubtree, GetUserOrgContext) |
| 4 | **notification-service** | Notification | 3 | 10 | 1 (SendNotification) |
| 5 | **account-service** | Account/Branding + Portal | 2 | 8 | 1 (GetBranding) |

**Totals:** 19 tables, 65 REST endpoints, 12 gRPC methods, 28 NATS event types.

### Service Dependency Graph

```
identity-service ─── (async: user.created, password.reset.requested) ──► notification-service ──► External SMTP
       │                                                                         ▲
       │ (sync gRPC: user roles, groups)                               (sync gRPC: GetBranding)
       ▼                                                                         │
access-control-service ── (sync gRPC: dept subtree) ──► org-structure-service    │
                                                               │           account-service
                                                               └─ (gRPC: validate user) ──► identity-service
```

**Deployment order:** identity-service and account-service first (no upstream deps), then access-control, org-structure, notification.

### Co-location Rationale

1. **Identity + User + Group** — Share DB, synchronous coupling on auth. Splitting creates N+1 gRPC calls on every login.
2. **Account + Portal** — Both singleton-per-tenant config, minimal logic, low write frequency.
3. **access-control-service separate** — Hot-path permission resolution needs independent scaling and caching.
4. **notification-service separate** — External SMTP dependency; failures must not cascade to core platform.

---

## 3. Data Architecture

### Schema Overview

Single RDS PostgreSQL 16 instance (db.r6g.large, Multi-AZ), 5 schemas (one per service), separate DB users per schema.

**identity-service (8 tables):** users, sessions, password_reset_tokens, groups, user_role_assignments, user_group_memberships, group_role_assignments, credential_audit_log

**access-control-service (3 tables):** roles, permissions, entity_action_catalog

**org-structure-service (3 tables):** locations, departments, department_closures (closure table for subtree queries)

**notification-service (3 tables):** smtp_configurations, email_templates, delivery_records

**account-service (2 tables):** account_settings, portal_configurations

### Multi-Tenancy (5-Layer Isolation)

| Layer | Mechanism | Enforcement |
|---|---|---|
| 1. JWT Claims | Cognito issues JWT with `tenant_id` claim | Every API request |
| 2. Go Middleware | Extracts tenant_id → `context.Context`, routes to tenant-specific database connection | All services |
| 3. Database-per-Tenant | Each tenant gets a separate PostgreSQL database. Tenant-aware connection pool selects the correct database based on tenant context from JWT. New databases provisioned on tenant onboarding. Migration runner applies schema changes across all tenant databases. | All data access |
| 4. NATS Subjects | `tenant.{tenant_id}.<domain>.<event>` | All events |
| 5. Observability | `tenant_id` in logs, traces, metrics | All telemetry |

Tenant-aware connection pool maps tenant_id to database DSN. Connection pool per tenant database with configurable max connections.

### Key Constraints

- `users.email` globally unique per tenant (UNIQUE on tenant_id, email)
- Soft-delete for users only (status enum, no hard delete — INV-2)
- Roles/groups flat, no hierarchy (INV-4)
- Permission scope levels fixed: me, my_group, my_department, all (INV-6)
- SMTP credentials encrypted at rest (pgcrypto BYTEA), never exposed in API
- Cross-service references by UUID only (no FK enforcement across schemas)

### Migration Strategy

golang-migrate with versioned SQL files. Naming: `NNNNNN_description.{up,down}.sql`. Zero-downtime: additive changes first, remove old columns in later migration.

### Indexing

- B-tree: PKs, FKs, unique constraints, timestamp lookups
- Partial indexes: `WHERE status = 'active'` on users/roles, `WHERE invalidated_at IS NULL` on sessions
- GIN: full-text search on user name/email (tsvector)
- Composite: (tenant_id, email) on users, (tenant_id, user_id) on sessions

---

## 4. API Contracts

### REST API Design

- **Versioning:** URL prefix `/api/v1/`
- **Response envelope:** `{"data": ..., "error": null, "meta": {"page": ...}}`
- **Pagination:** Cursor-based (opaque base64), `limit` (default 20, max 100), `has_more`
- **Auth:** `Authorization: Bearer <JWT>` on all authenticated endpoints
- **Rate limiting:** Per-tenant at API Gateway (100 req/s default; login 20/min; password reset 5/min)
- **Collection mutation:** PUT with full list for roles/permissions/members (idempotent replace)
- **State transitions:** POST for deactivate/toggle actions

Full OpenAPI 3.1 specs: `docs/architecture/api/openapi-specs/<service>.yaml`

### gRPC Internal Contracts

| Proto | Methods | Primary Callers |
|---|---|---|
| identity.proto | GetUser, GetUserRoles, GetUserGroups, GetGroupRoles, GetUsersByGroup, ValidateSession | access-control, org-structure |
| access_control.proto | ResolvePermissions, CheckPermission | All services |
| org_structure.proto | GetDepartmentSubtree, GetUserOrgContext | access-control |
| account.proto | GetBranding | notification |
| notification.proto | SendNotification | identity (future: incident, asset) |

Full proto files: `docs/architecture/api/proto/`

### NATS Event Architecture

**Subject hierarchy:** `tenant.{tenant_id}.<domain>.<event>`

**Subscriber-relevant events (6 of 28 total):**

| Event | Publisher | Subscriber | Purpose |
|---|---|---|---|
| user.created | identity | notification | Welcome email |
| user.deactivated | identity | access-control | Invalidate permission cache |
| user.password.reset.requested | identity | notification | Password reset email |
| group.role.assigned | identity | access-control | Permission cache invalidation |
| group.role.removed | identity | access-control | Permission cache invalidation |
| account.branding.updated | account | notification | Refresh cached branding |

All other events serve observability only.

**Event envelope:** Standard envelope with event ID (idempotency key), type, tenant_id, timestamp, source, data payload.

Full AsyncAPI 2.6 spec: `docs/architecture/api/async-specs/events.yaml`

### Auth Propagation Flow

1. Client sends JWT in `Authorization: Bearer <token>` header
2. Kubernetes NetworkPolicy enforces pod-to-pod network segmentation; cert-manager provides TLS certificates
3. Go middleware validates JWT, extracts `tenant_id` + `user_id` into `context.Context`
4. DB layer: Tenant-aware connection pool routes to the tenant-specific PostgreSQL database based on `tenant_id`
5. NATS messages: JWT propagated via NATS message headers `authorization` key
6. Receiving service extracts `tenant_id` from propagated JWT

---

## 5. ABAC Permission Model

- **Structure:** Permission = entity + action + scope (e.g., `incident.view.my_department`)
- **Scope levels:** `me`, `my_group`, `my_department`, `all` (fixed — INV-6)
- **Resolution:** Union of direct roles + group-inherited roles; broadest scope wins per entity-action pair
- **Additive only, no deny** (INV-3)
- **Roles and groups are flat** (INV-4)
- **Seed roles:** Admin (all scope on everything), Agent (group/dept scoped), End-User (me scope)
- **Entity-action catalog:** Hardcoded for 3 known modules (Foundation, Incident, Asset)

### Permission Resolution Hot Path

```
CheckPermission(userID, entity, action, resourceCtx)
  → Redis cache lookup (sub-ms)
  → [cache miss] identity.GetUserRoles + GetUserGroups + GetGroupRoles (gRPC)
  → repo.GetPermissions for all resolved roles (DB query)
  → org.GetDepartmentSubtree for scope evaluation (gRPC)
  → Cache result in Redis
```

**Review finding (Tech Lead):** Batch identity gRPC calls into a single `GetUserPermissionContext` method to reduce cache-miss round trips from 12 to 3. Accepted — to be implemented in detailed design.

---

## 6. Infrastructure Topology

### EKS Cluster

- Single cluster, us-east-1, 3 AZs, Kubernetes 1.29+
- **3 node groups:**
  - `core-services`: m6i.large x3 (min 2 / max 6) — identity, access-control, org-structure, account
  - `async-workers`: m6i.medium x2 (min 1 / max 4) — notification, NATS JetStream
  - `observability`: m6i.xlarge x2 (tainted) — Prometheus, Grafana, Loki, Jaeger, OTel Collector

### Networking

- VPC `10.0.0.0/16`, 3-tier subnets (public, private-app, private-data), 3 AZs
- 2 NAT Gateways, 6 VPC Endpoints (ECR, S3, Secrets Manager, STS, CloudWatch Logs)
- ALB (public) with TLS termination (ACM) + AWS WAF v2 (OWASP managed rules)
- Kubernetes Ingress (NGINX or AWS ALB Ingress Controller) routes by path prefix
- Kubernetes NetworkPolicy enforces pod-to-pod network segmentation; cert-manager manages TLS certificates for internal communication

### NATS JetStream

- 3-node StatefulSet, file-based storage (50 GiB PVC per node)
- 5 streams (one per service domain), WorkQueue retention, 7-day max age (30 for notification), 3 replicas
- 7 durable pull consumers, explicit ack, max 5 delivery attempts
- DLQ stream for failed messages (30-day retention)
- Per-service NATS user permissions restrict publish/subscribe to owned subjects

### Database

- RDS PostgreSQL 16, db.r6g.large, Multi-AZ, 100 GiB gp3, 7-day automated backups
- Database-per-tenant: each tenant gets a separate PostgreSQL database with identical schema
- Tenant-aware connection pool routes requests to the correct tenant database based on JWT tenant_id
- Database provisioning automated on tenant onboarding; migration runner applies schema changes across all tenant databases

### Caching

- ElastiCache Redis 7.0 (1 primary + 1 replica, cache.r6g.medium)
- Permission resolution cache + session validation cache
- Encryption at rest and in transit

### Observability

- **Traces:** OTel SDK → OTel Collector (DaemonSet) → Jaeger (7-day)
- **Metrics:** OTel SDK + Prometheus scrape → Prometheus (15-day)
- **Logs:** Zap JSON → OTel Collector filelog → Loki (30-day, S3-backed)
- **Dashboards:** 7 Grafana dashboards (platform, per-service, NATS, DB, auth, notification, tenant)
- **Alerts:** 9 rules via AlertManager → PagerDuty (critical) / Slack (warning)
- **Audit:** Structured entries → Loki + S3 (1-year for SOC2)

### CI/CD

- GitHub Actions: build, test, lint, security scan, container build, push to ECR
- ArgoCD: GitOps sync to EKS, RollingUpdate (maxUnavailable=0, maxSurge=1)
- Readiness/liveness probes: `/healthz`, `/livez`

### Cost

| Category | Monthly (On-Demand) |
|---|---|
| EKS + EC2 (7 nodes) | $633 |
| RDS PostgreSQL (Multi-AZ) | $302 |
| Networking (NAT, ALB, VPC EP) | $228 |
| ElastiCache Redis | $110 |
| Storage (EBS, S3) | $84 |
| Other | $38 |
| **Total** | **$1,395/mo** |
| **Optimized (RI + Graviton)** | **~$900/mo** |

---

## 7. Applied Design Patterns

### Cross-Cutting (All Services)

| Pattern | Purpose |
|---|---|
| Hexagonal Architecture | domain/port/app/adapter/cmd package layout; isolates domain from infra |
| Repository Pattern | Abstracts data access; tenant-aware connection pool routes to correct tenant database |
| Outbox Pattern | Reliable NATS event publishing via transactional outbox table |
| Structured Error Hierarchy | `AppError` with typed codes; adapters translate to HTTP/gRPC status |
| Tenant Context Propagation | `context.Context` carries tenant_id through middleware chain |
| Graceful Shutdown | SIGTERM: stop accepting → drain NATS → wait in-flight → close DB → flush telemetry |

### Per-Service Highlights

| Service | Key Patterns |
|---|---|
| identity-service | Aggregate Root (User, Group), Outbox |
| access-control-service | Cache-Aside (Redis), Scope Evaluation, Outbox |
| org-structure-service | Closure Table, Materialized Path, Guard Clause, Outbox |
| notification-service | Pipeline (resolve→render→send), Circuit Breaker, Retry + Backoff, Worker Pool |
| account-service | Singleton-per-Tenant, Read-Through Cache, Default Initialization, Outbox |

### Anti-Patterns Avoided

1. No distributed transactions — Outbox + eventual consistency
2. No shared database — Each service owns its schema
3. No synchronous event publishing — Outbox decouples
4. No cache without invalidation — Event-driven cache invalidation
5. No `init()` functions — Explicit DI wiring
6. No global mutable state — All state in structs via constructors

---

## 8. Security Posture

### Positive Controls

1. 5-layer tenant isolation (JWT → middleware → database-per-tenant → NATS → observability)
2. Database-per-tenant isolation (each tenant has a separate PostgreSQL database, eliminating cross-tenant data leakage risk)
3. Password reset: hashed token, single-use, 1-hour expiry, always-202 response
4. Encryption: KMS for EBS/RDS/ElastiCache/S3; TLS at ALB; cert-manager TLS for internal communication
5. WAF with OWASP managed rules at ALB
6. Secrets: AWS Secrets Manager + External Secrets Operator (5-min sync)
7. Network segmentation: 3-tier subnets, security groups restrict data-tier access

### Security Findings (Must Address)

| ID | Severity | Finding | Resolution |
|---|---|---|---|
| F-01 | CRITICAL | JWT token storage/transmission/refresh undocumented | Document: httpOnly Secure cookies, 15-min access tokens, opaque refresh tokens, Redis-backed session validation |
| F-02 | CRITICAL | OPA policy enforcement points not specified | Document OPA deployment model (sidecar/embedded), create endpoint-to-policy mapping, define self-service boundaries |
| F-03 | HIGH | No account lockout policy | Implement per-account lockout: 5 consecutive failures → 15-min lock |
| F-04 | HIGH | Login endpoint may enable email enumeration | Identical error message and timing for "not found" vs "wrong password" |
| F-05 | HIGH | Redis cache key schema must enforce tenant isolation | Mandate key format: `{service}:{tenant_id}:{entity}:{id}` |

### Compliance

- **SOC2:** Audit logging to Loki + S3 (1-year), encryption at rest/transit, access controls, rate limiting — all covered
- **GDPR:** Data minimization, right to erasure (anonymization flow), privacy by design (database-per-tenant isolation), GDPR Article 30 audit trail (tracked in audit events), breach notification (alerting + PagerDuty) — covered with minor gaps (delivery_records PII masking needed pre-GA)

---

## 9. Operational Readiness

### SRE Blockers (Must Address Pre-Production)

| ID | Finding | Recommendation |
|---|---|---|
| SRE-1 | No canary/progressive delivery | Argo Rollouts for canary releases (Istio removed — use Kubernetes-native progressive delivery) |
| SRE-2 | No documented RTO/RPO, no failover procedure | Define RTO < 5min / RPO = 0 (Multi-AZ), document procedures, quarterly drills |
| SRE-3 | No runbooks or on-call ownership | Create runbooks per alert, define service ownership matrix |

### Service Scaling

| Service | Min/Max Replicas | HPA Trigger |
|---|---|---|
| identity-service | 2/8 | CPU 70%, RPS > 500 |
| access-control-service | 2/8 | CPU 70%, gRPC RPS > 1000 |
| org-structure-service | 1/4 | CPU 70% |
| notification-service | 1/6 | NATS consumer lag > 100 |
| account-service | 1/2 | CPU 70% |

### 10x Growth Path

- PgBouncer required at scale (connection pooling not yet configured)
- Redis sufficient to ~200 tenants; cluster mode beyond
- NATS volume proportional to user actions, not concurrent users — adequate headroom
- Consider per-service RDS at 50x scale

---

## 10. Review Findings & Resolutions

### CTO Blockers

| Blocker | Resolution |
|---|---|
| B1: PRD says single-tenant, architecture says multi-tenant | Multi-tenancy is a CLAUDE.md non-negotiable constraint. Architecture is multi-tenant by design; single-tenant = one tenant_id operationally. Logged as architectural decision. |
| B2: No support portal architecture | Portal (C8) is a presentation layer (INV-11). Foundation provides config APIs. Incident/asset portal views require those modules' APIs — expected gap, not an architecture gap. |
| B3: No frontend architecture | Frontend architecture explicitly out of scope for this phase per constraints.md. Backend APIs are frontend-agnostic (REST + CORS). |

### CTO Recommendations — Assessment

| Recommendation | Assessment | Action |
|---|---|---|
| M1: Consolidate to 3 services | Acknowledged. 5-service decomposition preserves clean bounded contexts. Hexagonal architecture makes future consolidation trivial. | Keep 5 services |
| M2: Internal REST instead of gRPC | Valid for prototype. gRPC adds proto toolchain complexity. | Evaluate during detailed design; hexagonal adapters allow swapping |
| M3: Outbox only on identity + access-control | Accepted. account-service and org-structure events are low-frequency, low-stakes. | Remove outbox from account-service and org-structure-service |
| M4: Lighter observability for prototype | Valid. Full stack is production-grade. | Define prototype deployment profile with reduced observability |
| M5: Drop Redis, use in-process cache | Valid at prototype scale. | Start with in-process cache; add Redis when profiling justifies |

### Tech Lead Simplifications — Accepted

1. **Batch gRPC calls:** Add `GetUserPermissionContext` method to reduce permission resolution from 12 to 3 round trips
2. **Remove outbox from account-service and org-structure-service:** Publish directly to NATS for low-stakes events
3. **Drop CQRS label on access-control:** Keep the code structure, remove the conceptual overhead
4. **Scope evaluation as switch statement:** Replace Strategy pattern for 4 fixed, non-extensible scopes
5. **Standard health check contract:** Add unified `/healthz` response schema
6. **Trigger function deduplication:** Scope `update_updated_at_column()` per schema

### Product Owner Coverage

- **7/8 capabilities FULL coverage.** C8 (Portal) PARTIAL — expected lateral dependency on Incident/Asset modules.
- **11/11 invariants PASS.**
- **4/4 lifecycle flows PASS** (User, Permission Resolution, Email Delivery, Portal Journey).
- **GAP-1 (MEDIUM):** Avatar upload endpoint missing — deferred to user management epic.
- **GAP-2 (LOW):** Locale detection — frontend concern, no API needed.

---

## 11. Risks

| # | Risk | Likelihood | Impact | Mitigation |
|---|---|---|---|---|
| R1 | Multi-tenant complexity delays MVP by 4-6 weeks | High | High | Clarify scope: MT is structural (columns + policies), not full propagation testing for prototype |
| R2 | gRPC + protobuf learning curve slows velocity | Medium | Medium | Consider internal REST for prototype; add gRPC selectively post-profiling |
| R3 | Operational burden of 5 services + NATS overwhelms team | Medium | High | Drop Redis and outbox on 2 services for prototype; Kubernetes NetworkPolicy replaces Istio (simpler operational model) |
| R4 | ABAC model insufficient for Incident/Asset modules | Medium | High | Validate against Incident/Asset PRD scenarios before implementation |
| R5 | Permission resolution chatty on cold cache | Medium | Medium | Batch gRPC calls (GetUserPermissionContext); eager cache population on user creation |

---

## 12. Open Questions

1. ~~**Password hashing algorithm:**~~ **RESOLVED** — argon2id with recommended cost parameters (time=1, memory=64MB, threads=4, keyLen=32).
2. ~~**Cognito integration depth:**~~ **RESOLVED** — Cognito is used for JWT issuance only. identity-service owns all user CRUD operations independently.
3. ~~**SMTP provider:**~~ **RESOLVED** — MailHog for dev environment, AWS SES for staging/prod.
4. **HPA thresholds:** Are RPS targets (500 identity, 1000 access-control) based on projected load or placeholders?
5. ~~**Deployment environments:**~~ **RESOLVED** — 3 environments: dev, staging, prod. Cost estimate ~$4,185/mo pre-optimization for all three.
6. ~~**Istio for prototype:**~~ **RESOLVED** — No Istio. Using Kubernetes NetworkPolicy + cert-manager instead. Simpler operational model.
7. ~~**GDPR Article 30:**~~ **RESOLVED** — Audit trail required. All state changes tracked in audit events via NATS. Records of processing activities maintained.
8. ~~**Incident response plan:**~~ **RESOLVED** — Documented incident response plan required. SOC2 compliance mandated.

---

## 13. Gaps & Degraded Outputs

All 10 agents completed successfully. No degraded outputs.

| Gap | Source | Impact | Resolution Path | Status |
|---|---|---|---|---|
| Frontend architecture | CTO review B3 | No frontend tech/hosting decisions | Frontend Development Phase now exists | **RESOLVED** |
| Portal data views | Product review | C8 incident/asset views | Descoped from Platform Foundation, deferred to module delivery | **RESOLVED** (descoped) |
| Avatar upload endpoint | Product review GAP-1 | Minor UX feature | Add during user management epic | Open |
| Canary deployment | SRE review SRE-1 | No progressive rollout | Argo Rollouts pre-production (no Istio) | Open |
| Runbooks | SRE review SRE-3 | No incident response playbooks | Create before production launch | Open |
| OPA enforcement mapping | Security F-02 | Privilege escalation risk | Document before detailed design | Open |
| JWT token lifecycle | Security F-01 | Token theft window | Document before detailed design | Open |

---

## 14. Artifact Index

| Category | Files |
|---|---|
| Decomposition | `docs/architecture/decomposition/{bounded-contexts,service-map,entity-relationship}.md` |
| Data | `docs/architecture/data/schemas/{identity,access-control,org-structure,notification,account}-service.sql` |
| Data Strategy | `docs/architecture/data/{multi-tenancy,migration-strategy,indexing,data-lifecycle}.md` |
| API Contracts | `docs/architecture/api/contracts.md` |
| OpenAPI Specs | `docs/architecture/api/openapi-specs/{identity,access-control,org-structure,notification,account}-service.yaml` |
| AsyncAPI | `docs/architecture/api/async-specs/events.yaml` |
| Proto Files | `docs/architecture/api/proto/{identity,access_control,org_structure,account,notification}.proto` |
| Infrastructure | `docs/architecture/infrastructure/{eks-topology,networking,nats-design,observability,cost-estimate}.md` |
| Terraform | `docs/architecture/infrastructure/terraform-skeleton/` |
| Patterns | `docs/architecture/patterns/pattern-catalog.md`, `docs/architecture/patterns/per-service/*.md` |
| Reviews | `docs/architecture/reviews/{cto-review,security-review,security-threat-model,sre-review,slo-definitions,tech-lead-review,product-review}.md` |
| Context Summaries | `docs/architecture/context/{decomposition,data,api,infra,pattern}-summary.md` |
| Decision Log | `docs/architecture/decisions/decision-log.jsonl` |
| Run Manifest | `docs/architecture/state/run-manifest.json` |
