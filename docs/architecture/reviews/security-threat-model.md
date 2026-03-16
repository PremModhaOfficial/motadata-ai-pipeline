<!-- Generated: 2026-03-16T10:50:00Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->

# Security Threat Model -- STRIDE Analysis

## Methodology

STRIDE threat modeling applied per service boundary and critical data flow. Each threat is assessed for likelihood (L), impact (I), and overall risk (R = L x I) on a 1-5 scale. Mitigations reference controls present in the architecture; gaps are flagged as findings in `security-review.md`.

**Key changes from previous run (4f5f5de0):**
- Database-per-tenant replaces RLS (stronger isolation, different threat surface)
- No Istio mTLS (NetworkPolicy + cert-manager replaces it)
- NATS-only inter-service (no gRPC, no HTTP between services)
- OPA policy annotations now documented (F-02 resolved)
- JWT token storage documented (F-01 resolved)

---

## 1. API Gateway (HTTP-to-NATS Bridge)

### 1.1 Spoofing

| ID | Threat | L | I | R | Mitigation | Gap? |
|---|---|---|---|---|---|---|
| S-GW-1 | Attacker forges JWT to bypass authentication | 1 | 5 | 5 | RS256 signature validation via JWKS; Cognito-managed key rotation; `kid` not-found triggers refresh | No |
| S-GW-2 | Stolen access token replayed from another client | 3 | 4 | 12 | 1h expiry bounds window; session validation via NATS req-reply to identity-svc; session cache in NATS KV (5 min TTL) | No |
| S-GW-3 | CSRF on refresh endpoint | 2 | 4 | 8 | SameSite=Strict cookie; no body needed (cookie auto-sent); HTTPS-only (Secure flag) | No |

### 1.2 Tampering

| ID | Threat | L | I | R | Mitigation | Gap? |
|---|---|---|---|---|---|---|
| T-GW-1 | Modify NATS headers after gateway sets them | 1 | 5 | 5 | Backend services trust only headers set by gateway; NATS TLS prevents wire tampering | No |
| T-GW-2 | WAF bypass for injection attacks | 2 | 4 | 8 | AWS WAF v2 OWASP Core Rule Set + application-level input validation | No |

### 1.3 Repudiation

| ID | Threat | L | I | R | Mitigation | Gap? |
|---|---|---|---|---|---|---|
| R-GW-1 | Requests not traceable to user | 1 | 3 | 3 | X-Correlation-ID, X-User-ID, X-Tenant-ID on every NATS message; ALB access logs | No |

### 1.4 Information Disclosure

| ID | Threat | L | I | R | Mitigation | Gap? |
|---|---|---|---|---|---|---|
| I-GW-1 | Error responses leak internal details | 2 | 3 | 6 | Standard error envelope with error codes; 500 errors use INTERNAL_ERROR, no stack traces | Verify |
| I-GW-2 | WebSocket bridge leaks cross-tenant events | 2 | 5 | 10 | WS subscribes to `tenant.{tid}.>` scoped to authenticated tenant; tenant from JWT | **YES -- F-09** |

### 1.5 Denial of Service

| ID | Threat | L | I | R | Mitigation | Gap? |
|---|---|---|---|---|---|---|
| D-GW-1 | DDoS on ALB | 3 | 3 | 9 | AWS Shield Standard; WAF rate limiting; NGINX rate limits per IP and per tenant | No |
| D-GW-2 | WebSocket connection exhaustion | 3 | 3 | 9 | 10 concurrent WS/user limit; HPA scales gateway | No |

### 1.6 Elevation of Privilege

| ID | Threat | L | I | R | Mitigation | Gap? |
|---|---|---|---|---|---|---|
| E-GW-1 | Bypass OPA by accessing NATS directly | 1 | 5 | 5 | NATS NetworkPolicy only allows platform namespace; per-service NATS auth tokens | No |
| E-GW-2 | tenant.resolve called with spoofed slug | 2 | 3 | 6 | Returns only DB metadata; requires subsequent JWT validation for data access | No |

---

## 2. identity-service

### 2.1 Spoofing

| ID | Threat | L | I | R | Mitigation | Gap? |
|---|---|---|---|---|---|---|
| S-ID-1 | Credential stuffing on login | 4 | 4 | 16 | Rate limit 10/min/IP on login; credential_audit_log; argon2id hash | Partial -- **F-03** |
| S-ID-2 | Password reset token brute force | 2 | 5 | 10 | SHA-256 hash stored; single-use; 1h expiry; 3/min/IP rate limit; always-200 response | No |
| S-ID-3 | Session fixation via stolen token | 2 | 4 | 8 | token_hash in DB (not raw token); session bound to user_id; validate-session checks invalidated_at | No |

### 2.2 Tampering

| ID | Threat | L | I | R | Mitigation | Gap? |
|---|---|---|---|---|---|---|
| T-ID-1 | SQL injection on user search | 2 | 5 | 10 | Parameterized queries via repository pattern; database-per-tenant limits blast radius | No |
| T-ID-2 | Password hash injection via update API | 1 | 5 | 5 | UpdateUser DTO excludes password_hash; password only via reset flow | No |

### 2.3 Repudiation

| ID | Threat | L | I | R | Mitigation | Gap? |
|---|---|---|---|---|---|---|
| R-ID-1 | Admin denies performing user deactivation | 2 | 3 | 6 | credential_audit_log: event_type, user_id, IP, user_agent; archived to S3 (3-year retention) | No |

### 2.4 Information Disclosure

| ID | Threat | L | I | R | Mitigation | Gap? |
|---|---|---|---|---|---|---|
| I-ID-1 | Password hash in API response | 2 | 5 | 10 | Separate read/write DTOs required; `json:"-"` on sensitive fields | **F-06** |
| I-ID-2 | Email enumeration via login timing | 3 | 3 | 9 | Login 401 MUST use identical message/timing for missing user vs wrong password | **F-04** |

### 2.5 Denial of Service

| ID | Threat | L | I | R | Mitigation | Gap? |
|---|---|---|---|---|---|---|
| D-ID-1 | Mass password reset requests | 3 | 2 | 6 | 3/min/IP rate limit; async email via NATS (non-blocking) | No |

### 2.6 Elevation of Privilege

| ID | Threat | L | I | R | Mitigation | Gap? |
|---|---|---|---|---|---|---|
| E-ID-1 | User assigns self Admin role | 2 | 5 | 10 | OPA `platform.users.manage` policy on role assignment endpoints; x-opa annotations present | No (F-02 resolved) |
| E-ID-2 | Deactivated user continues access | 2 | 4 | 8 | Session validation checks user status; deactivation invalidates all sessions; max 1h JWT gap | No |

---

## 3. access-control-service

### 3.1 Spoofing

| ID | Threat | L | I | R | Mitigation | Gap? |
|---|---|---|---|---|---|---|
| S-AC-1 | Unauthorized NATS message impersonates gateway | 1 | 5 | 5 | Per-service NATS auth tokens; NetworkPolicy restricts NATS access to platform namespace | No |

### 3.2 Tampering

| ID | Threat | L | I | R | Mitigation | Gap? |
|---|---|---|---|---|---|---|
| T-AC-1 | Unauthorized role/permission modification | 2 | 5 | 10 | OPA `platform.roles.manage` on all mutating endpoints; seed roles protected (is_seed=true, app blocks DELETE) | No (F-02 resolved) |
| T-AC-2 | Permission cache poisoning via NATS | 2 | 5 | 10 | NATS permissions restrict publish to `tenant.*.access.>` for this service only; cache TTL 5 min safety net | No |

### 3.3 Information Disclosure

| ID | Threat | L | I | R | Mitigation | Gap? |
|---|---|---|---|---|---|---|
| I-AC-1 | Cross-tenant permission data via cache | 1 | 5 | 5 | NATS KV key: `{tenant_id}.{user_id}`; database-per-tenant makes DB cross-leak impossible | No |

### 3.4 Elevation of Privilege

| ID | Threat | L | I | R | Mitigation | Gap? |
|---|---|---|---|---|---|---|
| E-AC-1 | Stale cache grants revoked permissions | 3 | 4 | 12 | Event-driven invalidation on role/group changes + 5-min TTL; worst case 5 min stale | Acceptable risk |
| E-AC-2 | User escalates scope from "me" to "all" | 2 | 5 | 10 | Scope set by admin only; resolution is read-only union; OPA prevents self-modification | No |

---

## 4. org-structure-service

| ID | Threat | L | I | R | Mitigation | Gap? |
|---|---|---|---|---|---|---|
| T-OS-1 | Dept tree manipulation to widen ABAC scope | 2 | 4 | 8 | OPA `platform.org.manage` policy; closure table integrity enforced at app layer | No |
| I-OS-1 | Cross-tenant org data visible | 1 | 4 | 4 | Database-per-tenant; structurally impossible cross-tenant query | No |
| D-OS-1 | Deep tree creates closure table explosion | 2 | 3 | 6 | Practical max depth < 10; add max depth guard (recommended) | Low risk |

---

## 5. notification-service

| ID | Threat | L | I | R | Mitigation | Gap? |
|---|---|---|---|---|---|---|
| S-NF-1 | Forged NATS event triggers unauthorized email | 2 | 4 | 8 | NATS permissions: only identity-svc publishes user.created events | No |
| T-NF-1 | Server-side template injection (SSTI) | 3 | 4 | 12 | Templates use merge-field placeholders; rendering MUST use safe substitution only | **F-05** |
| T-NF-2 | SMTP credential exfiltration via API | 2 | 5 | 10 | password_encrypted BYTEA; GET must never return password | **F-06** |
| I-NF-1 | PII (recipient_email) in logs | 3 | 3 | 9 | Structured logging; must mask email in log output | **F-07** |
| I-NF-2 | SMTP credentials in error messages | 2 | 5 | 10 | Circuit breaker wraps SMTP; errors must not include credentials | Verify |
| D-NF-1 | Notification storm overwhelms SMTP | 3 | 3 | 9 | Worker pool; circuit breaker; retry+backoff; DLQ | No |

---

## 6. account-service

| ID | Threat | L | I | R | Mitigation | Gap? |
|---|---|---|---|---|---|---|
| T-AS-1 | Malicious SVG logo upload (XSS, XXE) | 3 | 4 | 12 | File type validation (PNG/JPG/SVG, 2MB max); SVG MUST be sanitized or rejected | **F-08** |
| I-AS-1 | Branding endpoint leaks tenant existence | 2 | 2 | 4 | Low sensitivity (logo, colors); tenant UUID not guessable | Acceptable |

---

## 7. tenant-service (Control Plane)

| ID | Threat | L | I | R | Mitigation | Gap? |
|---|---|---|---|---|---|---|
| S-TS-1 | Unauthorized tenant provisioning | 1 | 5 | 5 | OPA `platform.tenant.provision`; system-level auth; 5/min rate limit | No |
| T-TS-2 | Control-plane DB SQL injection | 2 | 5 | 10 | Parameterized queries; control-plane DB accessible only to tenant-service | No |
| T-TS-3 | Tenant DB credential leak from control-plane | 2 | 5 | 10 | db_credentials_encrypted BYTEA; tenant.resolve returns DB info only via NATS (internal) | **F-10** |
| I-TS-1 | tenant.resolve leaks DB connection info | 2 | 4 | 8 | Subject pre-auth; returns db_host/db_name; NATS perms restrict subscribe | **F-10** |
| D-TS-1 | Provisioning creates dangling DBs on crash | 2 | 3 | 6 | status=provisioning; cleanup job for stuck > 30 min | No |
| E-TS-1 | Suspended tenant continues accessing data | 2 | 5 | 10 | api-gateway in-memory deny set on tenant.suspended event; services reject X-Tenant-ID of suspended tenant | **F-11** |

---

## 8. Cross-Cutting: NATS JetStream

| ID | Threat | L | I | R | Mitigation | Gap? |
|---|---|---|---|---|---|---|
| S-NATS-1 | Unauthorized service publishes to foreign subject | 1 | 5 | 5 | Per-service NATS user permissions (publish/subscribe ACLs) | No |
| T-NATS-2 | Message replay attack | 2 | 3 | 6 | event_id deduplication; NATS Duplicate Window 2 min | No |
| T-NATS-3 | NATS message body tampering in transit | 1 | 5 | 5 | TLS via cert-manager internal CA on all NATS connections | No |
| I-NATS-4 | Cross-tenant event leakage via wildcard permissions | 2 | 5 | 10 | Subject includes tenant_id; NATS perms use `tenant.*` wildcard (not per-tenant) | **F-01** |
| D-NATS-5 | DLQ overflow | 2 | 2 | 4 | 30-day retention; 512 MiB max; alert at 80% | No |
| D-NATS-6 | NATS cluster failure halts all communication | 2 | 5 | 10 | R=3 Raft cluster; file-based storage survives restarts; circuit breaker on publish | No |

---

## 9. Cross-Cutting: Database (PostgreSQL)

| ID | Threat | L | I | R | Mitigation | Gap? |
|---|---|---|---|---|---|---|
| T-DB-1 | TenantDBResolver returns wrong pool | 1 | 5 | 5 | tenant_id from context; pool keyed by tenant UUID; lazy init from tenant-service | No |
| T-DB-2 | Migration user retains runtime privileges | 2 | 5 | 10 | Separate migration user from app user required | **F-02** |
| I-DB-3 | Backup exposes all tenant data | 2 | 5 | 10 | RDS encryption at rest (KMS); backup access via IAM roles; all tenant DBs on same instance | Acceptable |
| I-DB-4 | PgBouncer credential exposure | 2 | 4 | 8 | Credentials in Kubernetes Secret (External Secrets Operator); ConfigMap has DB names only | No |

---

## 10. Cross-Cutting: Network

| ID | Threat | L | I | R | Mitigation | Gap? |
|---|---|---|---|---|---|---|
| S-NET-1 | Man-in-the-middle between pods | 2 | 5 | 10 | No Istio mTLS; NATS uses TLS; services only talk via NATS; NetworkPolicy default deny | Partial -- **F-12** |
| T-NET-2 | NetworkPolicy bypass via pod compromise | 2 | 4 | 8 | Default-deny ingress; explicit allow rules; CNI enforces (Calico/Cilium required) | No |
| I-NET-3 | ALB access logs expose request data | 2 | 3 | 6 | Logs to S3 restricted access; logs contain headers, not bodies | No |

---

## Risk Summary

| Risk Level | Count | Key IDs |
|---|---|---|
| **CRITICAL (R >= 15)** | 1 | S-ID-1 (credential stuffing, R=16) |
| **HIGH (R 10-14)** | 12 | S-GW-2, T-NF-1, T-AS-1, E-AC-1, T-TS-2, various info disclosure |
| **MEDIUM (R 6-9)** | 11 | Various |
| **LOW (R < 6)** | 8 | Various |

## Revision History

- 2026-03-16T10:50:00Z (Run 858978e0): Full rewrite. Database-per-tenant eliminates RLS threats; No Istio creates new inter-pod TLS gap; NATS-only transport eliminates gRPC/HTTP inter-service threats but adds NATS-specific threats; API Gateway and tenant-service STRIDE added; F-01/F-02 from previous run resolved.
- 2026-03-10T05:28:00Z (Run 4f5f5de0): Initial STRIDE analysis. 5 services, RLS, Istio mTLS, gRPC.
