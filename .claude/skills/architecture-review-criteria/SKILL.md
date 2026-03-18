---
name: architecture-review-criteria
description: >
  Standardizes architecture review verdicts, blocker classification, and risk
  register format for Wave 3 review agents in multi-tenant platform designs.
  Covers APPROVE/CONDITIONAL/BLOCK verdict format with justification, blocker
  severity (BLOCKER/CONCERN/SUGGESTION), risk register entries with likelihood
  and impact scoring, multi-tenancy review checklist, scalability review for
  horizontal scaling and statelessness, security review for auth and data
  isolation, cost review with resource estimation, and SOC2/GDPR compliance
  checks. Produces structured review documents for Go 1.26+ microservices on
  AWS EKS with PostgreSQL 16 database-per-tenant and NATS JetStream.
---

# Architecture Review Criteria

Provides the canonical review format, verdict taxonomy, and domain-agnostic checklists for all Wave 3 review agents evaluating a multi-tenant platform architecture.

## When to Activate
- When a review agent needs to issue an APPROVE, CONDITIONAL, or BLOCK verdict
- When classifying findings as BLOCKER, CONCERN, or SUGGESTION
- When building a risk register entry for an identified risk
- When reviewing multi-tenancy, scalability, security, or cost aspects
- When checking SOC2 or GDPR compliance of an architecture decision
- When writing a structured review to `docs/architecture/reviews/`
- Used by: simulated-cto, simulated-security-architect, simulated-sre, simulated-tech-lead, simulated-product-owner

## Review Verdict Format

Every review document MUST end with a verdict block in this exact format:

```yaml
verdict: APPROVE | CONDITIONAL | BLOCK
justification: >
  One to three sentences explaining the overall assessment.
blockers:
  - id: B-001
    description: "..."
    owner: "<agent-name>"
concerns:
  - id: C-001
    description: "..."
suggestions:
  - id: S-001
    description: "..."
```

### Verdict Definitions

| Verdict | Meaning | Action Required |
|---------|---------|-----------------|
| `APPROVE` | Design is sound, no blockers found | Proceed to next phase |
| `CONDITIONAL` | Design is viable but has issues that must be addressed | Fix blockers, then proceed without re-review |
| `BLOCK` | Fundamental design flaw prevents proceeding | Rework required, re-review mandatory |

### Verdict Selection Rules

- Issue a `BLOCK` if ANY finding has severity `BLOCKER`
- Issue a `CONDITIONAL` if no `BLOCKER` exists but one or more `CONCERN` findings exist
- Issue an `APPROVE` only when all findings are `SUGGESTION` severity or no findings exist

## Blocker Classification

Every finding in a review MUST be classified into exactly one severity level.

| Severity | Tag | Criteria | Example |
|----------|-----|----------|---------|
| BLOCKER | `B-NNN` | Must fix before proceeding; failure to fix causes data loss, security breach, or architectural dead-end | Missing tenant database routing for tenant-scoped service |
| CONCERN | `C-NNN` | Should fix but design can proceed; increases technical debt or operational risk | No circuit breaker on external API calls |
| SUGGESTION | `S-NNN` | Nice-to-have improvement; no risk if deferred | Rename variable for clarity |

### Finding Entry Format

```yaml
- id: B-001
  severity: BLOCKER
  category: security | multi-tenancy | scalability | cost | compliance | reliability
  component: "<service-name or cross-cutting>"
  description: "What is wrong"
  impact: "What happens if not fixed"
  recommendation: "How to fix it"
  owner: "<agent-that-should-fix>"
```

## Risk Register Format

Review agents identify risks and log them in a structured risk register within their review document.

```yaml
risks:
  - id: R-001
    description: "Single PostgreSQL instance is a SPOF for all tenants"
    likelihood: high | medium | low
    impact: critical | high | medium | low
    risk_score: "<likelihood x impact matrix value>"
    mitigation: "Deploy RDS Multi-AZ with automated failover"
    owner: infrastructure-architect
    status: open | mitigated | accepted
```

### Risk Score Matrix

| | Impact: Low | Impact: Medium | Impact: High | Impact: Critical |
|---|---|---|---|---|
| **Likelihood: High** | Medium | High | Critical | Critical |
| **Likelihood: Medium** | Low | Medium | High | Critical |
| **Likelihood: Low** | Low | Low | Medium | High |

- `Critical` risk score triggers a `BLOCKER` finding automatically
- `High` risk score triggers a `CONCERN` finding

## Multi-Tenancy Review Checklist

Every review agent MUST evaluate these tenant isolation criteria:

```yaml
multi_tenancy_checklist:
  - check: "All domain structs include TenantID field"
    status: PASS | FAIL
    notes: ""
  - check: "Database-per-tenant isolation with tenant-aware connection routing"
    status: PASS | FAIL
    notes: ""
  - check: "TenantID extracted from JWT, never from request body"
    status: PASS | FAIL
    notes: ""
  - check: "NATS subjects include tenant segment"
    status: PASS | FAIL
    notes: ""
  - check: "Tenant-specific database pool selected via TenantRouter"
    status: PASS | FAIL
    notes: ""
  - check: "Logs include tenant_id in structured fields"
    status: PASS | FAIL
    notes: ""
  - check: "Cache keys are tenant-scoped"
    status: PASS | FAIL
    notes: ""
  - check: "No cross-tenant data leakage in error messages"
    status: PASS | FAIL
    notes: ""
```

Any `FAIL` on this checklist is an automatic `BLOCKER`.

## Scalability Review Criteria

```yaml
scalability_checklist:
  - check: "Services are stateless (no in-memory session state)"
    status: PASS | FAIL
  - check: "Horizontal scaling supported (no singleton assumptions)"
    status: PASS | FAIL
  - check: "Database connection pooling configured (pgxpool)"
    status: PASS | FAIL
  - check: "Caching strategy defined (Redis/ElastiCache)"
    status: PASS | FAIL
  - check: "NATS consumer groups allow parallel processing"
    status: PASS | FAIL
  - check: "No synchronous calls in hot paths that block scaling"
    status: PASS | FAIL
  - check: "Rate limiting configured per tenant"
    status: PASS | FAIL
  - check: "Graceful shutdown handles in-flight requests"
    status: PASS | FAIL
```

## Security Review Criteria

```yaml
security_checklist:
  - category: Authentication
    checks:
      - "AWS Cognito OIDC token validation on all endpoints"
      - "Token refresh flow handles expiry gracefully"
      - "All inter-service communication uses NATS with TLS; NetworkPolicy restricts pod traffic"
  - category: Authorization
    checks:
      - "OPA policies enforce RBAC on every endpoint"
      - "Tenant-scoped ABAC rules prevent cross-tenant access"
      - "Admin endpoints require elevated permissions"
  - category: Data Protection
    checks:
      - "Encryption at rest (RDS, S3)"
      - "Encryption in transit (TLS 1.3 minimum)"
      - "PII fields identified and encrypted at application level"
  - category: Secret Management
    checks:
      - "No hardcoded secrets in source code"
      - "AWS Secrets Manager or Parameter Store used"
      - "Secret rotation policy defined"
```

## Cost Review Criteria

```yaml
cost_review:
  - resource: "EKS cluster"
    estimated_monthly: "$X"
    optimization: "Use Spot instances for non-critical workloads"
  - resource: "RDS PostgreSQL"
    estimated_monthly: "$X"
    optimization: "Right-size instance, use Reserved Instances"
  - resource: "NATS JetStream"
    estimated_monthly: "$X"
    optimization: "Tune stream retention and replica count"
  - resource: "Data transfer"
    estimated_monthly: "$X"
    optimization: "Keep traffic within AZ where possible"
  total_estimated: "$X/month"
  cost_per_tenant_at_100: "$X/tenant/month"
  cost_per_tenant_at_1000: "$X/tenant/month"
```

## SOC2 / GDPR Compliance Checks

```yaml
compliance_checklist:
  soc2:
    - "Audit logging captures all data access events"
    - "Access controls enforce least-privilege principle"
    - "Change management process documented"
    - "Incident response plan exists"
    - "Data retention policies defined per table"
  gdpr:
    - "Data subject access request (DSAR) flow implemented"
    - "Right to deletion (data erasure) supported per tenant"
    - "Consent management integrated with identity provider"
    - "Data processing agreements reference tenant isolation"
    - "Cross-border data transfer compliance (EU data stays in EU)"
    - "PII inventory documented with retention periods"
```

## Review Document Structure

Every review document written to `docs/architecture/reviews/` MUST follow this structure:

```markdown
# <Role> Review -- <Run ID>
<!-- Generated: ISO-8601 | Run: run_id -->

## Scope
What was reviewed (list of input files read).

## Findings
### Blockers
- B-001: ...
### Concerns
- C-001: ...
### Suggestions
- S-001: ...

## Risk Register
(see format above)

## Checklist Results
(applicable checklists from above)

## Verdict
(see verdict format above)
```

## Examples

### GOOD

```yaml
verdict: CONDITIONAL
justification: >
  The service decomposition is well-structured with clear bounded contexts.
  Two multi-tenancy gaps must be addressed before proceeding: the
  notification-service lacks tenant database routing, and cache keys are not
  tenant-scoped in the inventory-service.
blockers:
  - id: B-001
    severity: BLOCKER
    category: multi-tenancy
    component: notification-service
    description: "No tenant database routing for notification-service"
    impact: "Cross-tenant notification leakage"
    recommendation: "Add TenantRouter-based connection routing for notification-service"
    owner: database-architect
  - id: B-002
    severity: BLOCKER
    category: multi-tenancy
    component: inventory-service
    description: "Redis cache keys do not include tenant_id prefix"
    impact: "Tenant A could receive cached data from Tenant B"
    recommendation: "Prefix all cache keys with tenant:{tenant_id}:"
    owner: infrastructure-architect
concerns:
  - id: C-001
    severity: CONCERN
    category: reliability
    component: order-service
    description: "No circuit breaker on payment gateway calls"
    impact: "Cascading failure if payment service is unavailable"
    recommendation: "Add circuit breaker with fallback to queued processing"
suggestions:
  - id: S-001
    severity: SUGGESTION
    category: scalability
    component: reporting-service
    description: "Consider read replicas for heavy reporting queries"
    recommendation: "Route reporting queries to an RDS read replica"
```

### BAD

```yaml
verdict: APPROVE
justification: "Looks good to me."
```

Why it is wrong: No findings listed, no checklists evaluated, no risk register. A verdict without evidence is meaningless. Every review must document what was checked even if no issues were found.

### BAD

```yaml
verdict: CONDITIONAL
blockers:
  - "Missing tenant database routing on some services"
```

Why it is wrong: Blocker entries lack the required fields (id, severity, category, component, impact, recommendation, owner). Unstructured text cannot be tracked or assigned for resolution.

## Common Mistakes

1. **Issuing APPROVE with outstanding BLOCKER findings** -- If any finding is classified as BLOCKER, the verdict MUST be BLOCK or CONDITIONAL, never APPROVE. Review the severity of all findings before setting the verdict.

2. **Missing the multi-tenancy checklist** -- Every review agent must evaluate tenant isolation regardless of their primary focus area. A security reviewer still checks database-per-tenant isolation; an SRE reviewer still checks tenant-scoped caching.

3. **Unstructured finding descriptions** -- Findings like "needs improvement" without specifying the component, impact, or recommendation are not actionable. Use the full finding entry format with all required fields.

4. **Omitting the risk register** -- Even if no risks are identified, include an empty risk register section (`risks: []`) to confirm risks were evaluated, not overlooked.

5. **Not assigning an owner to blockers** -- Every BLOCKER and CONCERN must have an `owner` field pointing to the agent responsible for fixing it. Without an owner, findings are never resolved.

6. **Skipping cost review for infrastructure decisions** -- The simulated-cto and simulated-sre agents must include cost estimates. Architectures without cost awareness lead to budget overruns in production.
