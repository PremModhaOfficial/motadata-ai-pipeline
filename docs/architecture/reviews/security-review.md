<!-- Generated: 2026-03-16T10:55:00Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->

# Security Architecture Review -- Findings

**Reviewer:** Simulated Security Architect
**Scope:** 6 backend services + API Gateway + tenant-service + NATS JetStream + database-per-tenant
**Verdict:** CONDITIONAL PASS -- 0 CRITICAL blockers, 3 HIGH, 9 MEDIUM findings

**Previous Run Status:** F-01 (JWT token storage) RESOLVED. F-02 (OPA policy mapping) RESOLVED. F-05 (Redis cache isolation) RESOLVED (NATS KV with tenant-scoped keys). Previous gRPC/Istio mTLS controls removed; replacement controls assessed.

---

## Event-Driven Gate: NATS-Only Verification

**RESULT: PASS -- No inter-service HTTP or gRPC found.**

All inter-service communication flows through NATS JetStream (request-reply or pub/sub). HTTP exists only at the API Gateway boundary. No gRPC anywhere. Verified across:
- decomposition-summary.md: dependency graph shows NATS req/reply and events only
- api-summary.md: explicitly states "ALL inter-service communication is NATS JetStream only"
- infra-summary.md: "All services communicate via NATS only. No HTTP between services."
- networking.md: NGINX routes only to api-gateway; backend services have zero HTTP listeners
- nats-design.md: per-service NATS permissions confirm NATS as sole transport
- pattern-summary.md: anti-pattern table flags HTTP and gRPC between services as CRITICAL

---

## Finding Summary

| ID | Severity | Category | Title | Service(s) |
|---|---|---|---|---|
| F-01 | HIGH | Data Isolation | NATS wildcard permissions allow cross-tenant event injection | All services |
| F-02 | HIGH | Data Protection | Database migration and app user separation undocumented | All services |
| F-03 | HIGH | Auth | Account lockout policy missing | identity-service |
| F-04 | MEDIUM | Info Disclosure | Login endpoint may enable email enumeration | identity-service |
| F-05 | MEDIUM | Injection | Template rendering engine must prevent SSTI | notification-service |
| F-06 | MEDIUM | Info Disclosure | Sensitive field exclusion not enforced at serialization | identity, notification |
| F-07 | MEDIUM | Privacy | PII in delivery records and logs without masking | notification-service |
| F-08 | MEDIUM | Input Validation | SVG upload sanitization required | account-service |
| F-09 | MEDIUM | Data Isolation | WebSocket bridge tenant scoping needs verification | api-gateway |
| F-10 | MEDIUM | Secrets | tenant.resolve exposes DB connection metadata | tenant-service |
| F-11 | MEDIUM | Auth | Tenant suspension enforcement gap during JWT validity | api-gateway, all services |
| F-12 | MEDIUM | Network | No mTLS between pods (Istio removed) | All services |

---

## HIGH Findings

### F-01: NATS Wildcard Permissions Allow Cross-Tenant Event Injection

**Category:** Data Isolation
**STRIDE:** I-NATS-4
**Affected:** All services

**Description:**
NATS per-service permissions use `tenant.*` wildcard patterns (e.g., identity-service publishes to `tenant.*.identity.>`). A compromised service instance could publish events for ANY tenant, not just the tenant of the current request. The tenant_id segment in the NATS subject is set by the publishing service from its context, not enforced by the NATS server.

**Risk:** A compromised or buggy service could inject events for other tenants -- causing incorrect cache invalidation, unauthorized email notifications, or permission cache poisoning. Impact is bounded: the database is per-tenant (physical isolation), so data corruption requires both NATS injection AND TenantDBResolver compromise.

**Recommendation:**
- Accept as known limitation of shared NATS infrastructure (per-tenant NATS accounts are operationally infeasible at scale)
- MANDATORY: Every NATS consumer MUST validate that the `X-Tenant-ID` header matches the tenant segment extracted from the subject
- Add a `ValidateTenantSubject(msg *nats.Msg)` middleware in the SDK that rejects mismatched messages
- Add integration tests for this validation
- Document this trust boundary explicitly in the architecture

---

### F-02: Database Migration and App User Separation Undocumented

**Category:** Data Protection
**STRIDE:** T-DB-2
**Affected:** All services

**Description:**
The migration strategy documents `golang-migrate` running on tenant databases, but does not specify separate PostgreSQL roles for migration vs runtime. If the application connects with a role that has DDL privileges (CREATE TABLE, ALTER TABLE, DROP), a SQL injection vulnerability could escalate to schema destruction.

**Risk:** A compromised application connection could DROP tables or ALTER schemas if using the migration role.

**Recommendation:**
- Create separate PostgreSQL roles: `app_role` (DML only: SELECT, INSERT, UPDATE, DELETE) and `migration_role` (DDL privileges)
- Application services connect via PgBouncer as `app_role`
- golang-migrate connects directly (not via PgBouncer) as `migration_role`
- Document this in multi-tenancy.md or migration-strategy.md
- Ensure PgBouncer `auth_query` uses `app_role` for service connections

---

### F-03: Account Lockout Policy Missing

**Category:** Authentication
**STRIDE:** S-ID-1
**Affected:** identity-service

**Description:**
Rate limiting exists (10/min/IP for login), but there is no per-account lockout:
- No threshold for consecutive failed attempts before temporary lock
- No progressive delay (exponential backoff)
- An attacker targeting one account within a high-traffic tenant may not hit per-IP limits when using distributed IPs

**Risk:** Credential stuffing against individual accounts.

**Recommendation:**
- Lock account for 15 minutes after 5 consecutive failed attempts
- Add `account_locked` event type to credential_audit_log
- Track failed_attempt_count per user (reset on success)
- Consider per-account rate limiting in addition to per-IP

---

## MEDIUM Findings

### F-04: Login Endpoint May Enable Email Enumeration

**Category:** Information Disclosure
**STRIDE:** I-ID-2
**Affected:** identity-service

**Description:**
Password reset correctly returns 200 always. But the login endpoint returns 401, and the architecture does not mandate identical error messages and timing for "user not found" vs "wrong password."

**Recommendation:**
- Login 401 MUST use identical error message for both cases
- Use constant-time comparison for argon2id verify (argon2id libraries typically do this)
- Add a deliberate small random delay (50-200ms) to normalize response times

---

### F-05: Template Rendering Engine Must Prevent SSTI

**Category:** Injection
**STRIDE:** T-NF-1
**Affected:** notification-service

**Description:**
Email templates use merge-field placeholders. If Go `text/template` with function maps is used, admin-authored templates could execute arbitrary logic.

**Recommendation:**
- Use a restricted template engine: variable substitution only, no function calls or control flow
- Validate templates on save: reject any patterns not in the allowed merge-field set
- Sanitize rendered HTML output before SMTP delivery

---

### F-06: Sensitive Field Exclusion Not Enforced at Serialization

**Category:** Information Disclosure
**STRIDE:** I-ID-1, T-NF-2
**Affected:** identity-service, notification-service

**Description:**
password_hash and SMTP password_encrypted must never appear in API responses. The architecture requires separate read/write DTOs, but no enforcement mechanism (e.g., `json:"-"` tags, compilation-time checks) is documented.

**Recommendation:**
- Separate read/write DTO structs: response DTOs must never include sensitive fields
- `json:"-"` on all sensitive struct fields as defense-in-depth
- SMTP GET response replaces password with mask `"********"`
- Unit test: serialize each response DTO, assert no sensitive fields present

---

### F-07: PII in Delivery Records and Logs Without Masking

**Category:** Privacy / GDPR
**STRIDE:** I-NF-1
**Affected:** notification-service

**Description:**
delivery_records stores recipient_email in plaintext. Under GDPR, email is PII. The GDPR anonymization procedure covers users table but does not explicitly address delivery_records.

**Recommendation:**
- Mask recipient_email in API responses for non-admin roles (e.g., `j***@example.com`)
- GDPR anonymization procedure must also UPDATE delivery_records SET recipient_email = anonymized
- Structured logging must mask email addresses (log `j***@example.com`, not full email)

---

### F-08: SVG Upload Sanitization Required

**Category:** Input Validation
**STRIDE:** T-AS-1
**Affected:** account-service

**Description:**
Logo upload accepts SVG. SVGs can contain `<script>`, `<foreignObject>`, event handlers, and external entity references. A malicious SVG served as a logo could execute XSS.

**Recommendation:**
- PREFERRED: Reject SVG uploads entirely (accept PNG/JPG only)
- ALTERNATIVE: Sanitize SVGs by stripping script, foreignObject, event handlers, external references
- Set Content-Security-Policy header on logo responses that blocks script execution
- Validate file content matches declared MIME type (magic bytes check)

---

### F-09: WebSocket Bridge Tenant Scoping Needs Verification

**Category:** Data Isolation
**STRIDE:** I-GW-2
**Affected:** api-gateway

**Description:**
The WebSocket bridge subscribes to `tenant.{tenant_id}.>` and forwards events to connected clients. The architecture states the tenant_id comes from the JWT used during the WebSocket upgrade. However:
1. If the subscription is not properly scoped (e.g., uses `tenant.>` instead of `tenant.{specific_tid}.>`), cross-tenant events could leak
2. The JWT expires after 1h, but WebSocket connections may persist longer

**Recommendation:**
- WebSocket subscription MUST use the specific tenant_id, not wildcards
- Implement periodic JWT re-validation on active WebSocket connections (every 5 min)
- Disconnect WebSocket immediately on `tenant.suspended` event for the tenant
- Add integration test: connect WS as Tenant A, verify no events from Tenant B are received

---

### F-10: tenant.resolve Exposes DB Connection Metadata

**Category:** Secrets Management
**STRIDE:** I-TS-1, T-TS-3
**Affected:** tenant-service

**Description:**
The `tenant.resolve` subject returns database connection info (db_host, db_port, db_name) via NATS request-reply. This subject has no tenant_id prefix (pre-auth). While NATS permissions restrict who can call it, any service in the platform namespace could query this subject.

**Risk:** DB hostname and database names are semi-sensitive operational data. Combined with a credential leak, this provides full DB access.

**Recommendation:**
- Return only a tenant_id-to-pool-name mapping, not raw connection strings
- Keep db_host/db_port in service configuration, not in NATS responses
- Restrict NATS subscribe permission for `tenant.resolve` to api-gateway only (currently all services could subscribe via `_INBOX.>`)
- Encrypt db_credentials_encrypted and decrypt only within tenant-service process memory

---

### F-11: Tenant Suspension Enforcement Gap During JWT Validity

**Category:** Authorization
**STRIDE:** E-TS-1
**Affected:** api-gateway, all services

**Description:**
When a tenant is suspended, api-gateway adds the tenant_id to an in-memory deny set based on the `tenant.suspended` event. However:
1. If api-gateway pods are restarting during the event, the deny set may not be populated
2. There is no persistent store for the deny set; it relies on NATS event delivery
3. Maximum gap: until the next validate-session call detects suspension

**Recommendation:**
- On api-gateway startup, query tenant-service for list of suspended tenants (NATS request-reply)
- Persist deny set to NATS KV (`KV_TENANT_REGISTRY` already exists -- add a `status` field)
- validate-session in identity-service should also check tenant status
- Document the maximum suspension enforcement delay

---

### F-12: No mTLS Between Pods (Istio Removed)

**Category:** Network Security
**STRIDE:** S-NET-1
**Affected:** All services

**Description:**
Istio was removed in this run. NetworkPolicy + cert-manager replaces it. However:
- Services communicate ONLY via NATS (which uses TLS via cert-manager)
- Services connect to PgBouncer (TLS to RDS is required in prod)
- OTel collector scrapes metrics on port 9090 (no TLS documented)

Since all inter-service communication flows through NATS (which has TLS), the lack of pod-to-pod mTLS is mitigated for the data plane. The remaining gap is the metrics scraping path.

**Recommendation:**
- Document that NATS TLS replaces Istio mTLS for inter-service communication
- Enable TLS on OTel metrics endpoints (port 9090) or use mTLS for observability scraping
- Ensure PgBouncer-to-RDS connections require TLS (`server_tls_sslmode = require` -- already documented)
- Consider adding Calico/Cilium encryption for all pod-to-pod traffic as defense-in-depth

---

## Resolved Findings from Previous Run

| Previous ID | Status | Resolution |
|---|---|---|
| F-01 (JWT storage) | RESOLVED | Access token in memory; refresh token in httpOnly cookie; documented in auth-flow.md |
| F-02 (OPA mapping) | RESOLVED | x-opa-policy annotations on every mutating endpoint in OpenAPI spec |
| F-05 (Redis cache keys) | RESOLVED | NATS KV replaces Redis; keys include tenant_id: `{tenant_id}.{user_id}` |

---

## Auth/AuthZ Review

### JWT Lifecycle -- PASS with notes

- Access token: memory only (Redux), 1h expiry -- GOOD
- Refresh token: httpOnly, Secure, SameSite=Strict cookie, rotated on use -- GOOD
- Session validation: NATS req-reply to identity-svc, cached in NATS KV (5 min TTL) -- GOOD
- JWKS caching with rotation-triggered refresh -- GOOD
- Password reset: SHA-256 hash, single-use, 1h expiry, constant 200 response -- GOOD
- Argon2id for password hashing -- GOOD (replaces bcrypt from previous implied design)

**Note:** Cognito User Pool is shared across tenants with `custom:tenant_id` attribute. For stronger isolation post-prototype, consider per-tenant User Pools.

### OPA Authorization -- PASS

OPA policy annotations are now documented on every mutating endpoint. Self-service boundary (own profile update, own logout) uses identity-only check. Admin operations require explicit permissions. The `platform.tenant.provision` policy operates at system level (no tenant context).

---

## NATS Security Assessment

| Control | Status | Notes |
|---|---|---|
| Authentication | PASS | Token-based per-service auth |
| Authorization (pub/sub ACLs) | PASS | Per-service publish/subscribe restrictions documented |
| TLS in transit | PASS | cert-manager internal CA certificates |
| Per-tenant isolation | CONDITIONAL | Wildcard `tenant.*` allows cross-tenant injection by compromised service (F-01) |
| Message integrity | PASS | TLS prevents wire tampering; CloudEvents envelope with event_id |
| DLQ monitoring | PASS | Alert on DLQ stream size > 80% |

---

## Compliance Mapping

### SOC2 Trust Service Criteria

| Control Area | Architecture Coverage | Status |
|---|---|---|
| CC6.1 Logical Access | JWT + OPA + database-per-tenant | PASS |
| CC6.2 Authentication | Cognito + argon2id + session management + lockout needed | CONDITIONAL (F-03) |
| CC6.3 Authorization | ABAC model + OPA policy annotations | PASS |
| CC6.6 System Boundaries | VPC + NetworkPolicy + WAF + NATS TLS | PASS |
| CC7.1 Change Management | ArgoCD GitOps + golang-migrate | PASS |
| CC7.2 Monitoring | OTel + Prometheus + Grafana + alerting | PASS |
| CC8.1 Availability | Multi-AZ + HPA + circuit breakers | PASS |
| A1.2 Audit Trail | credential_audit_log + Loki + S3 (1yr hot, 3yr total) | PASS |

### GDPR

| Requirement | Architecture Coverage | Status |
|---|---|---|
| Art. 5 Data Minimization | Schemas collect only necessary PII | PASS |
| Art. 15 Right to Access | Export procedure documented | PASS |
| Art. 17 Right to Erasure | User anonymization + tenant DB DROP | CONDITIONAL (F-07: delivery_records) |
| Art. 25 Privacy by Design | Database-per-tenant + encrypted at rest/transit | PASS |
| Art. 30 Records of Processing | credential_audit_log + delivery_records + S3 archive | PASS |
| Art. 32 Security of Processing | TLS + KMS + WAF + rate limiting | PASS |
| Art. 33 Breach Notification | Alerting + PagerDuty | PASS (operational procedure needed) |

### HIPAA (if applicable in future)

| Control | Coverage | Gap |
|---|---|---|
| Access Control (164.312a1) | JWT + OPA + database-per-tenant | None |
| Audit Controls (164.312b) | credential_audit_log + Loki + S3 | None |
| Integrity Controls (164.312c1) | TLS + KMS + parameterized queries | None |
| Transmission Security (164.312e1) | TLS at ALB, NATS TLS, RDS TLS | F-12: metrics scraping unencrypted |

---

## Secrets Management Assessment

| Secret Type | Storage | Rotation | Status |
|---|---|---|---|
| Database credentials | AWS Secrets Manager | ESO 5-min sync | PASS |
| NATS auth tokens | AWS Secrets Manager | ESO sync | PASS |
| SMTP credentials | PostgreSQL BYTEA (encrypted) | Manual via admin API | CONDITIONAL -- no automated rotation |
| JWT signing keys | Cognito managed | Auto-rotation | PASS |
| TLS certs (NATS) | cert-manager | Auto-rotation | PASS |
| TLS certs (external) | Let's Encrypt via cert-manager | Auto-rotation | PASS |
| PgBouncer credentials | Kubernetes Secret (ESO) | ESO sync | PASS |

---

## Positive Security Controls (Well Designed)

1. **Database-per-tenant** is the strongest multi-tenant isolation possible -- cross-tenant queries are structurally impossible at the database level
2. **5-layer tenant isolation** (JWT + middleware + DB routing + NATS subjects + observability) provides defense-in-depth
3. **NATS-only inter-service transport** eliminates HTTP and gRPC attack surface between services; the only HTTP listener is api-gateway
4. **NATS per-service publish/subscribe ACLs** enforce domain boundaries at the messaging layer
5. **httpOnly cookie for refresh token** with SameSite=Strict prevents XSS and CSRF attacks
6. **OPA policy annotations on every mutating endpoint** makes authorization machine-auditable
7. **Outbox pattern** for identity-service and tenant-service ensures reliable event delivery without distributed transactions
8. **GDPR anonymization procedure** with per-field SQL and cross-service coordination
9. **CloudEvents envelope** with correlation IDs enables end-to-end request tracing
10. **Encryption at rest** (KMS for EBS/RDS/ElastiCache/S3) and in transit (TLS at all layers)

---

## Recommendations Priority

| Priority | Finding | Effort | Blocks Production? |
|---|---|---|---|
| 1 | F-01: NATS consumer tenant validation middleware | Medium | Pre-GA |
| 2 | F-02: Separate migration/app DB roles | Low | YES |
| 3 | F-03: Account lockout policy | Low | YES |
| 4 | F-04: Normalize login error responses | Low | Recommended |
| 5 | F-05: Restrict template engine | Medium | Recommended |
| 6 | F-06: Enforce DTO separation for sensitive fields | Low | Recommended |
| 7 | F-07: PII masking in delivery records and logs | Low | Pre-GA (GDPR) |
| 8 | F-08: SVG sanitization or rejection | Low | Recommended |
| 9 | F-09: WebSocket tenant scoping verification | Low | Pre-GA |
| 10 | F-10: Restrict tenant.resolve response content | Low | Pre-GA |
| 11 | F-11: Persist tenant suspension deny set | Low | Pre-GA |
| 12 | F-12: TLS on metrics scraping | Low | Recommended |

---

## Revision History

- 2026-03-16T10:55:00Z (Run 858978e0): Full rewrite. Database-per-tenant (stronger than RLS). No Istio (new F-12). NATS-only (Event-Driven Gate PASS). F-01/F-02/F-05 from previous run resolved. New findings: F-01 NATS wildcard, F-02 DB role separation, F-09 WebSocket scoping, F-10 tenant.resolve exposure, F-11 suspension gap. Compliance mapping updated for database-per-tenant. 12 total findings (0 CRITICAL, 3 HIGH, 9 MEDIUM).
- 2026-03-10T05:30:00Z (Run 4f5f5de0): Initial review. 10 findings (2 CRITICAL, 3 HIGH, 5 MEDIUM). gRPC+Istio+RLS architecture.
