---
name: security-threat-modeling
description: >
  STRIDE threat modeling skill for multi-tenant microservice boundaries.
  Applies each STRIDE category (Spoofing, Tampering, Repudiation,
  Information Disclosure, Denial of Service, Elevation of Privilege) per
  service boundary and data flow. Includes threat matrix template, risk
  scoring methodology (likelihood x impact), mitigation patterns for each
  threat type, auth and authz threat patterns specific to AWS Cognito plus
  OPA policy engine, NATS JetStream message security threats, multi-tenant
  data isolation threats for database-per-tenant and connection routing,
  and produces actionable threat reports. Keywords: STRIDE, threat
  modeling, security, Cognito, OPA, NATS, multi-tenant, database isolation,
  JWT, spoofing, tampering, microservice.
---

## When to Activate

Activate when performing threat modeling on service boundaries, reviewing
authentication/authorization flows, assessing multi-tenant data isolation,
or evaluating message bus security for any service.

Used by: simulated-security-architect, simulated-security-engineer.

## STRIDE Categories Applied to Microservices

### Spoofing (Identity)

Can an attacker pretend to be someone or something they are not?

| Boundary | Threat | Mitigation |
|----------|--------|------------|
| Client to ALB | Forged JWT token | Validate JWT signature against Cognito JWKS endpoint; verify `iss`, `exp`, `aud` claims |
| Service to Service | Impersonated service identity | NATS account-level authentication; Kubernetes NetworkPolicy restricting pod traffic; NATS TLS |
| Service to NATS | Unauthorized publisher | NATS account-level authorization; service-specific credentials |
| Service to PostgreSQL | Stolen DB credentials | IRSA-based IAM auth to RDS; rotate credentials via Secrets Manager |

### Tampering (Integrity)

Can an attacker modify data in transit or at rest?

| Boundary | Threat | Mitigation |
|----------|--------|------------|
| Client to API | Modified request body | TLS 1.3 at ALB; request signing for critical operations |
| NATS messages | Altered event payload | NATS TLS; Kubernetes NetworkPolicy restricting pod traffic; event schema validation on consume |
| PostgreSQL | Direct DB modification bypassing app | Restrict DB users to app-level credentials; audit logging; database-per-tenant isolation |
| S3 objects | Modified uploaded files | S3 Object Lock; content hash verification; SSE-KMS encryption |

### Repudiation (Accountability)

Can an attacker deny performing an action?

| Boundary | Threat | Mitigation |
|----------|--------|------------|
| Any API call | User denies making a request | Structured audit log with user ID, tenant ID, action, timestamp, request hash |
| NATS events | Publisher denies sending event | CloudEvents envelope with `source`, `id`, `time`; NATS message headers with publisher identity |
| Data changes | Admin denies modifying data | Database audit trigger table; immutable audit log in separate schema |

### Information Disclosure (Confidentiality)

Can an attacker access data they should not see?

| Boundary | Threat | Mitigation |
|----------|--------|------------|
| Cross-tenant | Tenant A reads Tenant B data | Database-per-tenant isolation; tenant-aware connection routing; integration tests |
| Error responses | Stack traces leak internals | Return only error codes + safe messages; log full errors server-side |
| NATS subjects | Consumer subscribes to another tenant's events | Subject-based authorization; tenant ID in subject hierarchy prevents wildcard abuse |
| Logs | PII in log output | Structured logging with PII redaction; no raw request body logging |
| S3 | Public bucket exposure | Block public access at account level; bucket policy restricts to VPC endpoint |

### Denial of Service (Availability)

Can an attacker degrade or destroy service availability?

| Boundary | Threat | Mitigation |
|----------|--------|------------|
| API gateway | Request flood | WAF rate limiting at ALB; per-tenant rate limits in Redis; circuit breakers |
| NATS | Message flood from compromised publisher | Max message size per stream; per-account publish rate limits; MaxAckPending on consumers |
| PostgreSQL | Expensive query (SELECT *) | Query timeout (statement_timeout = 30s); connection pool limits per service; query analysis |
| EKS | Pod resource exhaustion | CPU/memory limits on all pods; HPA with max replicas; PodDisruptionBudgets |

### Elevation of Privilege (Authorization)

Can an attacker gain permissions beyond what was granted?

| Boundary | Threat | Mitigation |
|----------|--------|------------|
| API authorization | User escalates own role | OPA policies enforce RBAC; role changes require admin JWT claim; audit role mutations |
| Tenant isolation | User accesses admin-only tenant endpoints | OPA policy validates `cognito:groups` claim against required role per endpoint |
| Kubernetes | Container breakout | Non-root containers; read-only root filesystem; PodSecurityStandards (restricted) |
| IRSA | Overprivileged service role | One IAM role per service; least-privilege policies; regular IAM Access Analyzer reviews |

## Threat Matrix Template

Use this template for each service boundary analysis.

```
## Threat Matrix: {Service Name} <-> {External System/Service}

| # | Category | Threat Description | Likelihood | Impact | Risk | Mitigation | Status |
|---|----------|--------------------|-----------|--------|------|------------|--------|
| 1 | Spoofing | ... | L/M/H | L/M/H | Score | ... | Open/Mitigated |
| 2 | Tampering | ... | L/M/H | L/M/H | Score | ... | Open/Mitigated |
| 3 | Repudiation | ... | L/M/H | L/M/H | Score | ... | Open/Mitigated |
| 4 | Info Disclosure | ... | L/M/H | L/M/H | Score | ... | Open/Mitigated |
| 5 | DoS | ... | L/M/H | L/M/H | Score | ... | Open/Mitigated |
| 6 | EoP | ... | L/M/H | L/M/H | Score | ... | Open/Mitigated |
```

## Risk Scoring Methodology

### Likelihood Scale

| Rating | Score | Definition |
|--------|-------|------------|
| Low | 1 | Requires insider access + specialized skill |
| Medium | 2 | Exploitable by authenticated user with moderate skill |
| High | 3 | Exploitable by any authenticated user or automated tool |

### Impact Scale

| Rating | Score | Definition |
|--------|-------|------------|
| Low | 1 | Single user affected; no data breach; service recovers automatically |
| Medium | 2 | Multiple users or one tenant affected; partial data exposure; manual recovery |
| High | 3 | Multiple tenants affected; full data breach; extended downtime; regulatory impact |

### Risk Score

```
Risk = Likelihood x Impact
```

| Score | Level | Action Required |
|-------|-------|-----------------|
| 1-2 | Low | Track; address in next sprint |
| 3-4 | Medium | Address within current iteration |
| 6-9 | High/Critical | STOP; fix before deployment |

## Cognito + OPA Auth/Authz Threat Patterns

### JWT Validation Chain

```
Client -> ALB (TLS) -> API Gateway (JWT validation) -> Service Middleware -> OPA Sidecar
```

Each layer validates a different aspect:

| Layer | Validates |
|-------|-----------|
| ALB | TLS termination; WAF rules |
| API Gateway | JWT signature; `iss` claim matches Cognito User Pool URL |
| Service Middleware | `exp` not expired; `custom:tenant_id` matches X-Tenant-ID header |
| OPA Sidecar | `cognito:groups` claim has required role for endpoint + HTTP method |

### Threat: Token Replay After Logout

```go
// GOOD: Check token against revocation list in Redis
func (m *AuthMiddleware) Validate(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        claims, err := m.validateJWT(r)
        if err != nil {
            writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid token")
            return
        }

        revoked, err := m.redis.Exists(r.Context(), "revoked:"+claims.JTI).Result()
        if err != nil || revoked > 0 {
            writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "token revoked")
            return
        }

        ctx := context.WithValue(r.Context(), ctxTenantKey, claims.TenantID)
        ctx = context.WithValue(ctx, ctxUserKey, claims.Subject)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}
```

### Threat: OPA Policy Bypass

```go
// BAD: Skipping OPA for "internal" endpoints -- attackers can call them
func (m *AuthMiddleware) Validate(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if strings.HasPrefix(r.URL.Path, "/internal/") {
            next.ServeHTTP(w, r)  // BAD: No auth check
            return
        }
        // ... validation ...
    })
}
```

### OPA Policy Example

```yaml
# GOOD: OPA Rego policy for a service
# policies/<service_name>.rego
package <service_name>.authz

default allow = false

# Regular users can read resources
allow {
    input.method == "GET"
    input.groups[_] == "user"
}

# Operators can read and update resources
allow {
    input.method == "PUT"
    input.groups[_] == "operator"
}

# Only admins can delete resources
allow {
    input.method == "DELETE"
    input.groups[_] == "admin"
}

# Tenant ID in path must match JWT claim
tenant_match {
    input.path_tenant_id == input.jwt_tenant_id
}
```

## NATS Message Security Threats

NATS JetStream is the sole inter-service communication mechanism. All
service-to-service data flows through NATS, making NATS security critical.

### NATS-Specific Threat Summary

| Threat | Category | Severity | Mitigation |
|--------|----------|----------|------------|
| Unauthorized subject subscription | Info Disclosure | High | NATS account-level authorization; per-service publish/subscribe permissions |
| Cross-tenant event leakage | Info Disclosure | Critical | Tenant segment in all subjects; per-tenant subscription filters |
| Message tampering in transit | Tampering | Medium | NATS TLS; Kubernetes NetworkPolicy restricting pod traffic; schema validation on consume |
| NATS credential compromise | Spoofing | High | Short-lived credentials; NATS NKey rotation; Kubernetes secret encryption |
| Message replay attack | Spoofing | Medium | CloudEvents ID deduplication; JetStream duplicate_window; consumer-side idempotency table |
| DLQ poisoning | Tampering | Medium | Validate DLQ messages before reprocessing; separate DLQ authorization |
| Request-reply response spoofing | Spoofing | Medium | Use unique inbox subjects (_INBOX.*); verify reply source via NATS account |

### Threat: Cross-Tenant Event Leakage

```go
// GOOD: Consumer filter ensures tenant isolation
sub, err := js.Subscribe(
    fmt.Sprintf("tenant.%s.orders.>", tenantID),  // Scoped to specific tenant
    handler,
    nats.Durable(fmt.Sprintf("svc-%s", tenantID)),
)
```

```go
// BAD: Wildcard subscription receives ALL tenants' events
sub, err := js.Subscribe(
    "tenant.*.orders.>",  // BAD in tenant-facing code
    handler,
)
```

### Threat: Unauthorized Message Publishing

NATS authorization configuration must restrict which services can publish
to which subjects.

```yaml
# GOOD: NATS account authorization
authorization:
  users:
    - user: order-service
      permissions:
        publish:
          allow: ["tenant.*.orders.>"]
          deny: ["tenant.*.products.>", "tenant.*.payments.>"]
        subscribe:
          allow: ["tenant.*.orders.>", "_inbox.order-service.>"]
    - user: notification-service
      permissions:
        publish:
          allow: ["tenant.*.notifications.>"]
        subscribe:
          allow: ["tenant.*.orders.>", "tenant.*.payments.>"]
```

### Threat: Message Payload Injection

```go
// GOOD: Validate event schema before processing
func (h *Handler) onEntityCreated(msg *nats.Msg) {
    var event CloudEvent
    if err := json.Unmarshal(msg.Data, &event); err != nil {
        h.logger.Warn("malformed event", "error", err, "subject", msg.Subject)
        if termErr := msg.Term(); termErr != nil {
            h.logger.Error("failed to term message", "error", termErr)
        }
        return
    }

    if err := h.validator.ValidateCloudEvent(event); err != nil {
        h.logger.Warn("event validation failed", "error", err, "event_id", event.ID)
        if termErr := msg.Term(); termErr != nil {
            h.logger.Error("failed to term message", "error", termErr)
        }
        return
    }

    // Safe to process
    h.process(event)
}
```

## Multi-Tenant Data Isolation Threats

### Defense in Depth Layers

```
Layer 1: JWT claim validation (service middleware)
Layer 2: Tenant-aware connection routing (route to tenant-specific database)
Layer 3: Database-level isolation (separate database per tenant)
Layer 4: Database user per service (schema-level GRANT)
```

### Database-Per-Tenant Isolation Pattern

```go
// GOOD: Route to tenant-specific database via TenantRouter
func (r *EntityRepo) withTenantPool(ctx context.Context, tenantID uuid.UUID) (*pgxpool.Pool, error) {
    pool, err := r.router.GetPool(ctx, tenantID)
    if err != nil {
        return nil, fmt.Errorf("getting tenant pool for %s: %w", tenantID, err)
    }
    return pool, nil
}
```

### Threat: Wrong Database Connection

```go
// BAD: Uses a shared pool -- no tenant isolation
func (r *EntityRepo) FindByID(ctx context.Context, id string) (*Entity, error) {
    row := r.sharedPool.QueryRowContext(ctx,
        "SELECT id, title FROM orders WHERE id = $1", id)
    // Shared pool may point to wrong tenant's database
}

// GOOD: Routes to tenant-specific database
func (r *EntityRepo) FindByID(ctx context.Context, tenantID uuid.UUID, id string) (*Entity, error) {
    pool, err := r.router.GetPool(ctx, tenantID)
    if err != nil {
        return nil, fmt.Errorf("getting tenant pool: %w", err)
    }
    row := pool.QueryRow(ctx,
        "SELECT id, title FROM orders WHERE id = $1", id)
    // Query runs against tenant-specific database -- isolation guaranteed
}
```

## Examples

### GOOD: Complete Threat Matrix for a Service API Boundary

```
## Threat Matrix: Order Service <-> External Client

| # | Category | Threat | L | I | Risk | Mitigation | Status |
|---|----------|--------|---|---|------|------------|--------|
| 1 | Spoofing | Forged JWT to create orders as another user | M | H | 6 | Cognito JWKS validation; API Gateway JWT filter | Mitigated |
| 2 | Tampering | Modified order total in transit | L | M | 2 | TLS 1.3; request validation | Mitigated |
| 3 | Repudiation | Operator denies cancelling an order | M | M | 4 | Audit log with user_id, action, timestamp | Mitigated |
| 4 | Info Disc. | Tenant A reads Tenant B orders via IDOR | H | H | 9 | database-per-tenant isolation; connection routing; integration tests | Mitigated |
| 5 | DoS | Flood of order creation requests | H | M | 6 | WAF + per-tenant rate limit (100 req/min) | Mitigated |
| 6 | EoP | User promotes self to admin | M | H | 6 | OPA policy; role changes need admin JWT | Mitigated |
```

### GOOD: Security Test for Tenant Isolation

```go
func TestCrossTenantIsolation(t *testing.T) {
    // Create entity as Tenant A
    entityID := createEntity(t, tenantAToken, "Tenant A Resource")

    // Attempt to read as Tenant B -- must return 404, not 403
    resp := getEntity(t, tenantBToken, entityID)
    assert.Equal(t, http.StatusNotFound, resp.StatusCode,
        "cross-tenant access must return 404 to avoid leaking existence")
}
```

### BAD: Returning 403 for Cross-Tenant Access

```go
// BAD: 403 reveals the resource exists to the wrong tenant
if entity.TenantID != requestTenantID {
    writeError(w, http.StatusForbidden, "FORBIDDEN", "access denied")
    return
}
```

### GOOD: Threat Report YAML Format

```yaml
# docs/security/threats/<service-name>.yaml
service: order-service
reviewed_by: security-architect
review_date: 2026-03-09
threats:
  - id: TS-001
    category: Spoofing
    description: Attacker replays expired JWT to create resources
    likelihood: 2
    impact: 3
    severity: 6  # High
    mitigation: Validate exp claim; reject tokens older than 15 min
    control: JWT validation middleware in pkg/auth
    status: mitigated
    test: TestExpiredJWTRejected

  - id: TS-002
    category: Information Disclosure
    description: Misconfigured connection routing allows cross-tenant data read
    likelihood: 2
    impact: 3
    severity: 6  # High
    mitigation: Database-per-tenant isolation; tenant-aware connection routing; integration tests
    control: TenantRouter connection routing + database-level isolation
    status: mitigated
    test: TestCrossTenantIsolation
```

### BAD: Incomplete Threat Entry

```yaml
# BAD: No severity score, no control mapping, vague mitigation
- id: TS-001
  category: DoS
  description: Too many requests
  mitigation: Add rate limiting
```

## Common Mistakes

1. **Returning 403 instead of 404 for cross-tenant access.** A 403
   confirms the resource exists. Always return 404 when the tenant ID
   does not match, so attackers cannot enumerate resources.

2. **Validating JWT only at the gateway.** If the gateway is misconfigured
   or bypassed (internal traffic), all services are unprotected. Each
   service must independently validate the JWT.

3. **Trusting X-Tenant-ID header without JWT verification.** The
   X-Tenant-ID header is set by the gateway from the JWT. Services must
   verify it matches the JWT `custom:tenant_id` claim. An attacker who
   bypasses the gateway can set any X-Tenant-ID.

4. **Using wildcard NATS subscriptions in tenant-facing code.** Wildcard
   subscriptions like `tenant.*.<domain>.>` should only be used by
   internal platform services (analytics, audit). Tenant-scoped services
   must filter to a specific tenant ID.

5. **Logging full request/response bodies.** Request bodies may contain
   PII (names, emails, descriptions). Log only structured fields with
   explicit allow-lists. Never log passwords, tokens, or API keys.

6. **Skipping threat modeling for internal service-to-service calls.**
   Internal does not mean trusted. A compromised service can attack
   others. Apply STRIDE to every service boundary, including internal
   ones within the cluster.

7. **Using a shared database pool for tenant data.** In the database-per-tenant
   model, every tenant query must go through the TenantRouter to reach the
   correct database. Using a shared pool bypasses tenant isolation entirely.
