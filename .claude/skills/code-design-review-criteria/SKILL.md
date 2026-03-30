---
name: code-design-review-criteria
description: >
  Standardizes code-level and detailed design review criteria for Wave 4
  review agents in multi-tenant platform designs. Covers Go idiom checklist
  (error wrapping with %w, context.Context first param, no init(), no global
  mutable state, interface naming), testability review (dependency injection,
  interface boundaries, table-driven tests), DBA review criteria (query
  performance, N+1 detection, index coverage, schema-per-tenant isolation
  verification), security review (OWASP Top 10 for Go, SQL injection
  prevention, XSS, secret handling), complexity assessment (cyclomatic
  complexity, function length, nesting depth), and QA review (test coverage
  targets, edge cases, error paths, boundary conditions). Produces structured
  review findings for Go 1.26+ services with PostgreSQL 18
  schema-per-tenant isolation.
---

# Code & Design Review Criteria

Provides the canonical code-level review checklists and severity classifications for all Wave 4 review agents evaluating detailed designs of multi-tenant microservices.

## When to Activate
- When reviewing Go struct definitions, interfaces, or method signatures
- When evaluating SQL schema designs, queries, or migration files
- When assessing test coverage, testability, or test strategy
- When checking security posture of detailed component designs
- When measuring code complexity in proposed implementations
- When writing a structured review to `docs/detailed-design/reviews/`
- Used by: simulated-senior-developer, simulated-dba, simulated-qa-lead, simulated-security-engineer

## Go Idiom Checklist

The simulated-senior-developer agent evaluates every Go code artifact against these idioms.

```yaml
go_idiom_checklist:
  - id: GO-001
    check: "Errors wrapped with fmt.Errorf and %w verb"
    severity: BLOCKER
    pass: 'return fmt.Errorf("finding entity: %w", err)'
    fail: 'return fmt.Errorf("finding entity: %s", err.Error())'
  - id: GO-002
    check: "context.Context is the first parameter of every method"
    severity: BLOCKER
    pass: "func (s *Service) Create(ctx context.Context, e Entity) error"
    fail: "func (s *Service) Create(e Entity, ctx context.Context) error"
  - id: GO-003
    check: "No init() functions anywhere in codebase"
    severity: BLOCKER
    pass: "Explicit initialization in main() or constructor"
    fail: "func init() { db = connectDB() }"
  - id: GO-004
    check: "No global mutable state"
    severity: BLOCKER
    pass: "Dependencies injected via struct fields"
    fail: "var globalDB *pgxpool.Pool"
  - id: GO-005
    check: "Interface names do not use I prefix"
    severity: CONCERN
    pass: "type EntityRepository interface { ... }"
    fail: "type IEntityRepository interface { ... }"
  - id: GO-006
    check: "Interfaces defined where they are consumed, not where implemented"
    severity: CONCERN
    pass: "Interface in application/ package, implementation in adapters/"
    fail: "Interface in adapters/postgres/ next to its only implementation"
  - id: GO-007
    check: "Exported types have godoc comments"
    severity: CONCERN
    pass: "// EntityService handles entity lifecycle operations."
    fail: "type EntityService struct { ... } // no comment"
  - id: GO-008
    check: "Acronyms use correct casing (ID not Id, URL not Url, HTTP not Http)"
    severity: CONCERN
    pass: "TenantID, HTTPURL, APIURL"
    fail: "TenantId, HttpUrl, ApiUrl"
  - id: GO-009
    check: "No stuttering in package-qualified names"
    severity: CONCERN
    pass: "order.Service (not order.OrderService)"
    fail: "order.OrderService, user.UserRepository"
  - id: GO-010
    check: "Compile-time interface satisfaction checks present"
    severity: CONCERN
    pass: "var _ outbound.EntityRepository = (*EntityRepo)(nil)"
    fail: "No compile-time check; broken adapter found at runtime"
```

## Testability Review

```yaml
testability_checklist:
  - id: TEST-001
    check: "All dependencies injected via constructor parameters"
    severity: BLOCKER
    rationale: "Hard-wired dependencies make unit testing impossible"
  - id: TEST-002
    check: "Port interfaces exist for all external dependencies"
    severity: BLOCKER
    rationale: "Without interfaces, mocking requires integration tests"
  - id: TEST-003
    check: "Table-driven tests used for functions with multiple input cases"
    severity: CONCERN
    rationale: "Table-driven tests are the Go standard for exhaustive coverage"
  - id: TEST-004
    check: "Test files co-located with source (foo_test.go next to foo.go)"
    severity: CONCERN
    rationale: "Go convention; simplifies navigation and test discovery"
  - id: TEST-005
    check: "No test dependencies on external services (DB, NATS, HTTP)"
    severity: CONCERN
    rationale: "Unit tests must run without infrastructure"
```

### Table-Driven Test Pattern

```go
func TestEntityValidation(t *testing.T) {
    tests := []struct {
        name     string
        input    CreateEntityRequest
        wantErr  bool
        errField string
    }{
        {
            name:    "valid request",
            input:   CreateEntityRequest{Name: "My Entity", Priority: "high"},
            wantErr: false,
        },
        {
            name:     "empty name rejected",
            input:    CreateEntityRequest{Name: "", Priority: "high"},
            wantErr:  true,
            errField: "Name",
        },
        {
            name:     "invalid priority rejected",
            input:    CreateEntityRequest{Name: "My Entity", Priority: "urgent"},
            wantErr:  true,
            errField: "Priority",
        },
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            errs := ValidateRequest(tt.input)
            if tt.wantErr && len(errs) == 0 {
                t.Errorf("expected validation error on field %s", tt.errField)
            }
            if !tt.wantErr && len(errs) > 0 {
                t.Errorf("unexpected validation errors: %v", errs)
            }
        })
    }
}
```

## DBA Review Criteria

The simulated-dba agent evaluates all SQL schemas, queries, and migrations.

```yaml
dba_checklist:
  - id: DBA-001
    check: "Every tenant-scoped service uses TenantRouter for database connection routing"
    severity: BLOCKER
    detail: "Each tenant must connect to its dedicated database via TenantRouter.GetPool()"
  - id: DBA-002
    check: "Per-tenant schema tables do NOT contain tenant_id columns"
    severity: CONCERN
    detail: "Schema-per-tenant isolation means each schema is single-tenant; tenant_id columns are redundant"
  - id: DBA-003
    check: "No N+1 query patterns in repository methods"
    severity: BLOCKER
    detail: "Use JOINs or batch queries instead of loop-per-row"
  - id: DBA-004
    check: "All _id reference columns have indexes for query performance (no FOREIGN KEY constraints exist — platform uses app-layer referential integrity)"
    severity: CONCERN
    detail: "Unindexed reference columns cause full table scans on cross-join batch queries"
  - id: DBA-005
    check: "Migration files exist as up/down pairs"
    severity: BLOCKER
    detail: "Every .up.sql file must have a matching .down.sql"
  - id: DBA-006
    check: "No raw string concatenation in SQL queries"
    severity: BLOCKER
    detail: "Use parameterized queries ($1, $2) exclusively"
  - id: DBA-007
    check: "Appropriate column types (UUID for IDs, TIMESTAMPTZ for times)"
    severity: CONCERN
    detail: "TIMESTAMP without TZ causes timezone bugs in multi-region"
```

### N+1 Detection Pattern

```go
// BAD: N+1 query pattern -- 1 query for entities + N queries for owners
func (r *Repo) ListWithOwners(ctx context.Context, tenantID uuid.UUID) ([]EntityWithOwner, error) {
    entities, _ := r.ListEntities(ctx, tenantID)
    var results []EntityWithOwner
    for _, e := range entities {
        owner, _ := r.GetUser(ctx, e.OwnerID) // N queries!
        results = append(results, EntityWithOwner{Entity: e, Owner: owner})
    }
    return results, nil
}

// GOOD: Use DAL cross-join (no SQL JOIN, no N+1 — DAL resolves via batch query)
func (s *EntityService) ListWithOwners(ctx context.Context, filter EntityFilter) ([]byte, error) {
    qs := dal.QueryStruct{
        Operation: "select",
        From:      "entities",
        Columns:   "id,name,status,owner.name,owner.email",
        CrossJoin: []string{"owner"},
        OrderBy:   map[string]string{"created_at": "desc"},
    }
    // DAL runs primary query, then batch-resolves owner_id → users table
    // No SQL JOIN, no FOREIGN KEY — just WHERE id = ANY($1) batch query
    return s.dal.List(ctx, "entities", qs)
}
```

### Schema-Per-Tenant Isolation Pattern

```go
// Every repository that accesses tenant data MUST obtain the pool
// from TenantRouter, not from a shared pool.
func (r *EntityRepo) FindByID(ctx context.Context, tenantID, entityID uuid.UUID) (*Entity, error) {
    pool, err := r.router.GetPool(ctx, tenantID)
    if err != nil {
        return nil, fmt.Errorf("getting tenant pool: %w", err)
    }
    // Query runs against tenant-specific database (no tenant_id in WHERE)
    row := pool.QueryRow(ctx, `SELECT id, name, status FROM entities WHERE id = $1`, entityID)
    // ...
}
```

## Security Review Criteria

The simulated-security-engineer evaluates OWASP Top 10 applicability to Go services.

```yaml
security_checklist:
  - id: SEC-001
    check: "SQL injection prevention -- parameterized queries only"
    severity: BLOCKER
    owasp: "A03:2021 Injection"
    pass: "r.pool.Query(ctx, `SELECT ... WHERE id = $1`, id)"
    fail: "r.pool.Query(ctx, fmt.Sprintf(`SELECT ... WHERE id = '%s'`, id))"
  - id: SEC-002
    check: "XSS prevention -- HTML stripped from user input"
    severity: BLOCKER
    owasp: "A03:2021 Injection"
    pass: "sanitize.StripTags(input) in ToDomain() mapping"
    fail: "Storing raw user input without sanitization"
  - id: SEC-003
    check: "No secrets in source code"
    severity: BLOCKER
    owasp: "A07:2021 Identification and Authentication Failures"
    pass: "os.Getenv(\"DB_PASSWORD\") or AWS Secrets Manager"
    fail: "const dbPassword = \"p@ssw0rd\""
  - id: SEC-004
    check: "Error messages do not leak internal details"
    severity: CONCERN
    owasp: "A04:2021 Insecure Design"
    pass: "AppError with user-safe message, internal details in logs"
    fail: "http.Error(w, err.Error(), 500) -- exposes stack trace"
  - id: SEC-005
    check: "Rate limiting configured on all public endpoints"
    severity: CONCERN
    owasp: "A04:2021 Insecure Design"
  - id: SEC-006
    check: "TenantID extracted from JWT, never from request body"
    severity: BLOCKER
    owasp: "A01:2021 Broken Access Control"
  - id: SEC-007
    check: "Sensitive data encrypted at rest (PII fields)"
    severity: CONCERN
    owasp: "A02:2021 Cryptographic Failures"
```

## Complexity Assessment

```yaml
complexity_thresholds:
  - metric: "Cyclomatic complexity per function"
    warning: 10
    blocker: 15
    tool: "gocyclo"
  - metric: "Function length (lines)"
    warning: 50
    blocker: 80
    tool: "manual review"
  - metric: "Nesting depth"
    warning: 3
    blocker: 5
    tool: "manual review"
  - metric: "File length (lines)"
    warning: 400
    blocker: 800
    tool: "wc -l"
  - metric: "Parameters per function"
    warning: 4
    blocker: 6
    tool: "manual review"
```

### Reducing Complexity

```go
// BAD: Deep nesting (4 levels) with high cyclomatic complexity
func (s *Service) ProcessEntity(ctx context.Context, e Entity) error {
    if e.Status == "created" {
        if e.Priority == "critical" {
            if e.OwnerID != "" {
                if s.isAvailable(ctx, e.OwnerID) {
                    // actual logic buried here
                }
            }
        }
    }
    return nil
}

// GOOD: Early returns, guard clauses
func (s *Service) ProcessEntity(ctx context.Context, e Entity) error {
    if e.Status != "created" {
        return nil
    }
    if e.Priority != "critical" {
        return nil
    }
    if e.OwnerID == "" {
        return fmt.Errorf("processing entity %s: %w", e.ID, ErrNoOwner)
    }
    available, err := s.isAvailable(ctx, e.OwnerID)
    if err != nil {
        return fmt.Errorf("checking owner availability: %w", err)
    }
    if !available {
        return fmt.Errorf("owner %s unavailable: %w", e.OwnerID, ErrOwnerUnavailable)
    }
    // actual logic at top level
    return nil
}
```

## QA Review Criteria

The simulated-qa-lead evaluates test strategy and coverage.

```yaml
qa_checklist:
  - id: QA-001
    check: "Unit test coverage >= 80% for domain and application packages"
    severity: BLOCKER
  - id: QA-002
    check: "All error return paths have corresponding test cases"
    severity: BLOCKER
  - id: QA-003
    check: "Boundary conditions tested (empty input, max length, zero values)"
    severity: CONCERN
  - id: QA-004
    check: "Integration tests exist for repository adapters"
    severity: CONCERN
  - id: QA-005
    check: "Multi-tenant test cases verify data isolation"
    severity: BLOCKER
    detail: "Test that Tenant A cannot read Tenant B data via the same repository"
  - id: QA-006
    check: "Concurrent access tested for shared resources"
    severity: CONCERN
  - id: QA-007
    check: "Negative test cases cover invalid input, unauthorized access"
    severity: CONCERN
```

### Multi-Tenant Test Pattern

```go
func TestEntityRepo_TenantIsolation(t *testing.T) {
    ctx := context.Background()
    tenantA := uuid.New()
    tenantB := uuid.New()

    // Create entity for Tenant A
    // Create entity in Tenant A's database
    entityA := &model.Entity{ID: uuid.New(), TenantID: tenantA, Name: "A's entity"}
    err := repoA.Create(ctx, entityA) // repoA uses Tenant A's database pool
    require.NoError(t, err)

    // Tenant B's database must NOT contain Tenant A's entity
    result, err := repoB.FindByID(ctx, tenantB, entityA.ID) // repoB uses Tenant B's database pool
    assert.Nil(t, result, "Tenant B must not access Tenant A's entity")
    assert.Error(t, err)
}
```

## Review Document Structure

Every Wave 4 review document written to `docs/detailed-design/reviews/` follows this structure:

```markdown
# <Role> Review -- <Run ID>
<!-- Generated: ISO-8601 | Run: run_id -->

## Scope
Components and files reviewed.

## Checklist Results
(applicable checklists with PASS/FAIL per item)

## Findings
### Blockers
### Concerns
### Suggestions

## Verdict
verdict: APPROVE | CONDITIONAL | BLOCK
justification: ...
```

## Examples

### GOOD

```yaml
# Go Idiom Findings
- id: GO-001
  severity: BLOCKER
  component: order-service/internal/adapters/postgres/order_repo.go
  check: "Error wrapping with %w"
  description: >
    FindByID returns fmt.Errorf("query failed: %s", err.Error()) which
    discards the error chain. Callers cannot use errors.Is() or errors.As()
    to inspect the underlying error.
  recommendation: >
    Change to fmt.Errorf("finding order %s: %w", orderID, err) to
    preserve the error chain for upstream handling.
  owner: component-designer
```

### BAD

```yaml
- description: "Error handling needs improvement"
```

Why it is wrong: Missing id, severity, component, check reference, and recommendation. Unstructured findings cannot be tracked, prioritized, or assigned for resolution.

### BAD

```yaml
verdict: APPROVE
justification: "No issues found"
# But the go_idiom_checklist was never evaluated
```

Why it is wrong: Claiming no issues without evaluating the mandatory checklists. Every checklist must be run and results documented, even when all items pass.

## Common Mistakes

1. **Skipping the multi-tenant test check** -- The simulated-qa-lead must verify that test designs include tenant isolation tests. Without them, cross-tenant data leakage goes undetected until production.

2. **Reporting N+1 queries as CONCERN instead of BLOCKER** -- N+1 queries cause O(N) database round-trips and are a performance and reliability risk at scale. Always classify as BLOCKER (DBA-003).

3. **Not checking for init() functions** -- Go's `init()` runs before `main()` with no control over ordering and makes testing difficult. Every occurrence is a BLOCKER (GO-003) per CLAUDE.md rule #4.

4. **Accepting interfaces at the implementation site** -- Interfaces should be defined where they are consumed (in `application/` or `ports/`), not where they are implemented. Defining an interface next to its only implementation defeats the purpose of abstraction.

5. **Missing compile-time interface checks** -- Without `var _ Port = (*Adapter)(nil)`, interface drift between a port and its adapter goes undetected until runtime. Flag every missing check as a CONCERN.

6. **Ignoring cyclomatic complexity in review** -- Functions with complexity above 15 are hard to test and maintain. The reviewer must flag them even if the logic is "correct," because correctness degrades as complexity increases.
