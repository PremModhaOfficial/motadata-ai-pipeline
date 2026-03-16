<!-- Generated: 2026-03-10T05:28:00Z | Run: 4f5f5de0-118c-4e72-8250-9f5498fd4b9a -->

# CTO Architecture Review

## Verdict: APPROVED WITH CONDITIONS

---

## Executive Summary

The architecture is fundamentally sound for a Platform Foundation prototype. Five Go microservices with clear bounded contexts, PostgreSQL RLS for tenant isolation, NATS JetStream for async messaging, and a well-defined API contract layer provide a solid foundation. However, the design over-engineers several aspects for what the PRD explicitly calls a single-tenant prototype: the full multi-tenant machinery (RLS, tenant-scoped NATS subjects, 5-layer isolation) adds significant implementation complexity that will not be validated in the prototype. The $1,395/mo infrastructure cost is reasonable for production but excessive for a prototype. The team must resolve the conditions below before proceeding to detailed design, or risk building a 3-month MVP that takes 5 months.

---

## Blockers (MUST Resolve)

### B1: PRD Says Single-Tenant, Architecture Says Multi-Tenant -- Align the Scope

The PRD (Section 4, Constraints) explicitly states: "Single-tenant prototype. No multi-tenancy, tenant isolation, or account switching." Yet the architecture builds full multi-tenant infrastructure: RLS policies on every table, tenant-scoped NATS subjects, 5-layer tenant isolation, JWT tenant_id claims via Cognito.

The decision log justifies this by citing CLAUDE.md constraints as overriding the PRD. This is a governance problem. The engineering team will spend significant effort implementing and testing multi-tenant machinery that the PRD does not require and the prototype will not validate.

**Resolution required:** Either (a) update the PRD to state multi-tenant is in scope for the prototype, or (b) implement multi-tenant as a structural pattern (tenant_id columns, RLS policies written but not enforced in prototype) without building the full propagation stack. The architecture should clearly distinguish what is "built and tested in prototype" versus "structurally prepared for future."

### B2: No Support Portal Architecture

The PRD defines C8 (Support Portal) as an in-scope capability with 5 sub-capabilities (incident submission, incident list, incident detail with reply, asset list, asset detail). The architecture has zero design for how the portal is served, how it communicates with Incident/Asset modules, or how requester-scoped views are exposed. The account-service owns portal config (announcements, branding), but the actual portal experience is unaddressed.

**Resolution required:** Either (a) add portal architecture (BFF pattern, API gateway routing, or direct service calls from portal frontend) or (b) explicitly descope C8 from this architecture phase and document it as a gap for the next phase.

### B3: No Frontend Architecture

The PRD describes multiple user-facing experiences (admin console, agent workspace, requester portal). The architecture covers only backend services. There is no mention of frontend technology, build pipeline, hosting, or how the frontend authenticates and communicates with the backend services.

**Resolution required:** Add a section on frontend architecture (even if minimal: "SPA hosted on S3/CloudFront, communicates via REST APIs through ALB") or explicitly state that frontend architecture is out of scope for this phase and will be addressed separately.

---

## Major Concerns (SHOULD Resolve)

### M1: Five Services May Be Premature for 8-12 Engineers

Five microservices with gRPC inter-service communication, NATS JetStream, Istio service mesh, outbox pattern, and per-service database schemas is a lot of operational surface for a prototype team. Each service requires its own CI pipeline, Helm chart, health checks, observability config, and deployment strategy.

Consider whether account-service (2 tables, 8 endpoints, singleton-per-tenant data) justifies being a separate service. It could be a package within identity-service or org-structure-service. Similarly, org-structure-service (3 tables, 15 endpoints) is lightweight enough to colocate.

**Recommendation:** Start with 3 services for the prototype (identity-service, access-control-service, platform-service combining org-structure + account + notification), then split when operational maturity justifies it. This cuts deployment units, Helm charts, gRPC contracts, and CI pipelines by 40%.

### M2: gRPC for Internal Calls -- Justify the Complexity

The architecture uses gRPC for all service-to-service calls (12 methods across 5 proto files). gRPC adds protobuf code generation, proto file management, version compatibility tracking, and a different debugging story than REST.

For a prototype with 5 services behind Istio, internal REST calls with the same JSON envelope would be simpler to implement, debug, and trace. The performance argument for protobuf serialization is irrelevant at prototype scale (<1000 concurrent users).

**Recommendation:** Use internal REST for the prototype. Reserve gRPC for the permission resolution hot path (access-control-service) if profiling shows JSON serialization is a bottleneck. This can be introduced later without architectural changes -- hexagonal architecture makes adapter swapping trivial.

### M3: Outbox Pattern on Every Service is Over-Engineering

Four of five services implement the outbox pattern. This means every service needs an outbox table, a background poller goroutine, publish-then-mark-as-sent logic, and outbox retention management. For a prototype where most events go only to observability (not to any subscriber that acts on them), this is excessive.

Only identity-service (user.created -> notification-service) and access-control cache invalidation events have actual subscribers. The rest are observability-only.

**Recommendation:** Implement outbox pattern only for identity-service and access-control-service where event delivery is critical. Other services can publish directly to NATS -- if a publish fails, log it and move on. Add outbox later when event consumers are added.

### M4: Observability Stack is Production-Grade for a Prototype

Two m6i.xlarge nodes ($280/mo) dedicated to observability (Prometheus, Grafana, Loki, Jaeger, OTel Collector) is 20% of the total infrastructure cost. For a prototype with <1000 users, this is disproportionate.

**Recommendation:** For prototype, use a single m6i.large node for observability. Drop Jaeger initially (distributed tracing is valuable but not critical for 5 services at prototype scale). Use stdout JSON logs with CloudWatch Logs instead of Loki. This saves ~$200/mo and reduces operational complexity. Add the full stack when moving to staging/production.

### M5: Redis Cache for Permission Resolution -- Premature Optimization

ElastiCache Redis ($110/mo) is provisioned for permission resolution caching. At prototype scale (<1000 users, <50 roles), permission resolution is a simple SQL join that completes in single-digit milliseconds. Caching adds cache invalidation complexity, stale-cache bugs, and a new infrastructure dependency.

**Recommendation:** Start without Redis. Use in-process caching (Go sync.Map or similar with TTL) for the prototype. If permission resolution latency becomes measurable, add Redis. The pattern-catalog already describes cache-aside, so the code structure supports adding it later.

---

## Cost Analysis

### Current Estimate: $1,395/mo On-Demand

| Category | Cost | % of Total | Assessment |
|---|---|---|---|
| EC2 (7 nodes) | $560 | 40% | Over-provisioned for prototype |
| RDS PostgreSQL | $302 | 22% | Multi-AZ unnecessary for prototype |
| Networking | $228 | 16% | 2 NAT gateways excessive for prototype |
| ElastiCache Redis | $110 | 8% | Premature -- remove for prototype |
| EKS Control Plane | $73 | 5% | Fixed cost, unavoidable |
| Storage | $80 | 6% | Reasonable |
| Other | $42 | 3% | Reasonable |

### Prototype-Optimized Estimate: ~$650/mo

| Optimization | Savings |
|---|---|
| Drop Redis (use in-process cache) | -$110 |
| Single NAT Gateway | -$45 |
| RDS Single-AZ (prototype only) | -$140 |
| Reduce observability to 1x m6i.large | -$210 |
| Reduce async-workers to 1x m6i.medium | -$35 |
| Remove VPC Endpoints (use NAT) | -$44 |
| **Total savings** | **~$584** |
| **Prototype monthly cost** | **~$811** |

Further savings with Graviton (m7g) instances and 1-year reserved: ~$650/mo.

### Cost Verdict

$1,395/mo is defensible for a production workload. For a prototype validating the Platform Foundation with <10 tenants and <1000 users, it is 2x what is needed. The architecture should define two deployment profiles: `prototype` (cost-optimized, single-AZ, minimal observability) and `production` (the current design).

---

## Risk Register

| # | Risk | Likelihood | Impact | Blast Radius | Mitigation |
|---|---|---|---|---|---|
| R1 | Multi-tenant complexity delays MVP delivery by 4-6 weeks | High | High | All services | Resolve B1: clarify multi-tenant scope. If single-tenant prototype, defer RLS enforcement and tenant propagation testing. |
| R2 | gRPC + protobuf learning curve slows team velocity | Medium | Medium | All inter-service calls | M2: Start with internal REST. Add gRPC selectively post-prototype. |
| R3 | Operational burden of 5 services + NATS + Istio + RDS + Redis overwhelms 8-12 person team | Medium | High | Platform reliability | M1: Consolidate to 3 services. M5: Drop Redis. Consider whether Istio is needed for prototype (mTLS can wait). |
| R4 | ABAC permission model proves insufficient for Incident/Asset modules | Medium | High | access-control-service, all consumers | Validate ABAC model against Incident and Asset PRD scenarios before building. If gaps found, extend model before implementation. |
| R5 | SMTP external dependency introduces flaky integration tests and delayed CI | Low | Medium | notification-service, CI pipeline | Use mock SMTP (MailHog/Mailpit) in CI. Test against real SMTP only in staging. |

---

## Over-Engineering Assessment

| Component | Verdict | Rationale |
|---|---|---|
| 5 microservices | Questionable | account-service and org-structure-service are too thin to justify separate deployment units at prototype scale. 3 services would deliver the same capabilities with less operational overhead. |
| gRPC internal | Over-engineered | No performance justification at prototype scale. REST is simpler to implement, debug, and trace. Hexagonal architecture allows swapping later. |
| Outbox pattern (all services) | Over-engineered | Only 2 of 5 services have subscribers that act on events. The rest publish to observability only. Direct NATS publish with error logging is sufficient. |
| Full observability stack | Over-engineered for prototype | Prometheus + Grafana + Loki + Jaeger + OTel on dedicated nodes is production-grade. Prototype needs structured logging + basic metrics. |
| Redis permission cache | Premature | <1000 users, <50 roles. In-process cache sufficient. |
| NATS JetStream 3-node cluster | Appropriate | File-based persistence, 3 replicas for durability. Reasonable even at prototype scale since it replaces Kafka/RabbitMQ. |
| PostgreSQL RLS | Appropriate (structurally) | Even if not enforced in prototype, having tenant_id columns and RLS policy definitions costs nothing and prepares for multi-tenant. |
| Istio service mesh | Questionable for prototype | mTLS, traffic management, and circuit breaking are production concerns. For prototype, Kubernetes NetworkPolicy + basic health checks may suffice. Istio adds significant memory overhead per sidecar. |
| Hexagonal architecture | Appropriate | Low overhead in Go. Enables testability and adapter swapping. Worth the minimal extra package structure. |
| Cursor-based pagination | Appropriate | Correct choice over offset-based. Low implementation cost. |

---

## Team Capability Assessment

**Can 8-12 Go engineers build this in 3 months?**

With the current architecture (5 services, gRPC, NATS, Istio, outbox, Redis, full observability): **Unlikely.** The operational setup alone (EKS, Istio, ArgoCD, NATS cluster, RDS, Redis, observability stack, Terraform modules) will consume 3-4 weeks of 2-3 engineers. That leaves 8-9 weeks for 8 engineers to build 5 services with 65 REST endpoints, 12 gRPC methods, 30 NATS event types, 19 database tables, RLS policies, and an outbox pattern.

With the recommended simplifications (3 services, REST internal, selective outbox, lighter observability, no Redis): **Feasible.** Infrastructure setup drops to 2 weeks. 3 services with internal REST reduces integration complexity significantly. The team can focus on business logic rather than infrastructure plumbing.

**Team structure recommendation (8 engineers):**
- 2 engineers: Infrastructure + DevOps (EKS, CI/CD, observability)
- 2 engineers: identity-service (auth, users, groups -- most complex service)
- 2 engineers: access-control-service (permission model, resolution, caching)
- 2 engineers: platform-service (org-structure, notification, account)

---

## Vendor Lock-in Assessment

| Component | Lock-in Level | Portability |
|---|---|---|
| AWS EKS | Low | Kubernetes is portable. EKS-specific: node groups, IRSA. Migration to GKE/AKS requires Terraform changes, not code changes. |
| AWS Cognito | Medium | JWT-based auth is standard, but Cognito-specific: user pool config, custom claims, hosted UI. Switching to Auth0/Keycloak requires auth middleware changes. Mitigated by hexagonal architecture (Cognito is an adapter). |
| RDS PostgreSQL | Low | Standard PostgreSQL. No Aurora-specific features used. Portable to any PostgreSQL host. |
| ElastiCache Redis | Low | Standard Redis protocol. Portable to any Redis host. |
| AWS Secrets Manager | Medium | Tight coupling via External Secrets Operator. Switching to HashiCorp Vault requires ESO config changes + secret path migration. |
| S3 | Low | Standard object storage. Portable to GCS/Azure Blob with adapter change. |
| NATS JetStream | Low (not AWS) | Self-hosted in EKS. Portable to any Kubernetes cluster. No vendor lock-in. |

**Overall:** Low-to-medium AWS lock-in. The architecture correctly uses managed services for infrastructure (RDS, ElastiCache) while keeping application logic cloud-agnostic. Cognito is the highest lock-in risk but is isolated behind the hexagonal architecture's adapter layer.

---

## Compliance Assessment (SOC2 + GDPR)

| Requirement | Status | Gap |
|---|---|---|
| Data encryption at rest | Covered | RDS encryption, EBS encryption, S3 encryption via KMS |
| Data encryption in transit | Covered | TLS at ALB, Istio mTLS internally |
| Access logging | Covered | ALB access logs, structured audit logs to Loki + S3 |
| Password storage | Covered | bcrypt hashing (implied, not explicitly stated -- verify) |
| Session management | Covered | Token-based with expiry, force logout capability |
| Data deletion (GDPR Art. 17) | Covered | User anonymization procedure documented in multi-tenancy.md |
| Tenant data isolation | Covered | RLS policies, 5-layer isolation model |
| Audit trail retention | Covered | 1-year retention in S3 for SOC2 |
| WAF protection | Covered | AWS WAF v2 with OWASP managed rules |
| Rate limiting | Covered | Per-tenant rate limits at Istio gateway |
| Secrets management | Covered | AWS Secrets Manager + ESO, no plaintext in manifests |
| **GDPR Data Processing Records** | **Gap** | No mention of maintaining Article 30 records of processing activities |
| **Incident Response Plan** | **Gap** | No documented security incident response procedure |

---

## Questions Requiring Answers

1. **Multi-tenant scope:** Is multi-tenant isolation a prototype deliverable, or a structural preparation? This fundamentally changes the implementation timeline.

2. **Frontend technology:** What framework will the admin console, agent workspace, and requester portal use? This affects API design (BFF pattern, GraphQL, etc.).

3. **Password hashing algorithm:** The schemas reference `password_hash` but do not specify the algorithm. Confirm bcrypt/argon2id with appropriate cost factor.

4. **Cognito integration depth:** Is Cognito used only for JWT issuance, or also for user pool management (user CRUD)? The identity-service schema suggests the application manages users independently -- clarify the Cognito boundary.

5. **SMTP provider:** Which SMTP provider will be used for the prototype? This affects notification-service integration testing and CI setup.

6. **Load testing targets:** What are the performance targets for the prototype? The HPA configurations reference specific RPS thresholds (500 for identity, 1000 for access-control) -- are these based on projected load or placeholders?

7. **Deployment environments:** How many environments (dev, staging, prod)? The cost estimate covers one environment. Three environments at $1,395/mo each = $4,185/mo before any optimization.

8. **Istio necessity for prototype:** Has the team operated Istio before? If not, the learning curve is steep. Consider deferring Istio to staging/production and using simpler Kubernetes-native networking for the prototype.

---

## Decision Log Entries

Decisions are logged separately in `docs/architecture/decisions/decision-log.jsonl`.
