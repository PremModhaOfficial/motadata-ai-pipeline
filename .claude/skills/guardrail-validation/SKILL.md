---
name: guardrail-validation
description: >
  Defines 10 automated quality checks with PASS/FAIL criteria for the
  multi-tenant platform detailed design phase. Covers Go naming conventions
  (no stuttering, acronym casing), TenantID presence in domain structs,
  context.Context as first parameter, database-per-tenant isolation
  verification on tenant-scoped tables, godoc comments on public types,
  error wrapping with fmt.Errorf %w, no init() functions, no global mutable
  state, migration file up/down pairs, and dependency cycle detection between
  services. Includes guardrail report format, script mapping in
  scripts/guardrails/, severity classification (BLOCKER/WARNING), and
  auto-fix suggestions for common failures.
---

# Guardrail Validation

Defines the 10 automated quality checks that the guardrail-validator agent runs against all detailed design outputs. Each check has deterministic PASS/FAIL criteria, a severity level, and an auto-fix suggestion.

## When to Activate
- When the guardrail-validator agent runs its validation pass
- When the detailed-design-lead reviews guardrail compliance
- When any design agent wants to self-check before submitting output
- When adding a new guardrail check to the validation suite
- When interpreting guardrail report results
- Used by: guardrail-validator, detailed-design-lead

## Guardrail Checks

### GR-001: Go Naming Conventions

**What to look for:** Package-qualified name stuttering and incorrect acronym casing in struct, interface, method, and field names.

**PASS criteria:**
- No stuttering: `order.Service` (not `order.OrderService`)
- Correct acronyms: `TenantID`, `HTTPURL`, `APIURL`, `JSONRPC`
- Interfaces named without `I` prefix: `Repository` (not `IRepository`)

**FAIL criteria:**
- Stuttering detected: `order.OrderRepository`, `user.UserService`
- Wrong casing: `TenantId`, `HttpUrl`, `ApiUrl`, `JsonRpc`
- `I`-prefixed interface: `INotifier`, `IEventPublisher`

**Severity:** WARNING

**Auto-fix suggestion:** Rename the type to remove the package name prefix. For acronyms, use all-caps for the entire acronym (`ID`, `URL`, `HTTP`, `API`, `JSON`, `SQL`).

**Script:** `scripts/guardrails/check_naming.sh`

```bash
#!/usr/bin/env bash
# Detect stuttering: type names that repeat the package name
find "$1" -name "*.go" -print0 | while IFS= read -r -d '' f; do
  pkg=$(basename "$(dirname "$f")")
  grep -Pn "type ${pkg^}\w+ (struct|interface)" "$f" && echo "FAIL: $f stuttering"
done
# Detect wrong acronym casing
grep -rPn '(Tenant|Http|Url|Api|Json|Sql)(Id|Url|Api|Rpc)\b' \
  "$1" --include="*.go"
```

---

### GR-002: TenantID Presence in Domain Structs

**What to look for:** Every struct in `domain/model/` that represents a persistent entity must include a `TenantID` field of type `uuid.UUID`. Even with database-per-tenant isolation, TenantID is required in Go structs for connection routing, NATS subject construction, logging, and tracing.

**PASS criteria:**
- Struct has `TenantID uuid.UUID` field
- Field is not a pointer (tenant context is always required)

**FAIL criteria:**
- Struct represents a persistent entity but has no `TenantID` field
- TenantID is a `string` instead of `uuid.UUID`

**Severity:** BLOCKER

**Auto-fix suggestion:** Add `TenantID uuid.UUID` as the second field (after `ID`) in the struct definition.

**Script:** `scripts/guardrails/check_tenant_id.sh`

```bash
#!/usr/bin/env bash
# Find domain model structs missing TenantID
for f in $(find "$1" -path "*/domain/model/*.go" -name "*.go"); do
  if grep -q 'type .* struct' "$f" && ! grep -q 'TenantID' "$f"; then
    echo "FAIL: $f missing TenantID in domain struct"
  fi
done
```

---

### GR-003: context.Context as First Parameter

**What to look for:** Every exported method and function that performs I/O or crosses a boundary must accept `context.Context` as its first parameter.

**PASS criteria:**
- `func (s *Service) Create(ctx context.Context, ...) error`
- `func NewHandler(ctx context.Context, ...) *Handler` (for constructors that do I/O)

**FAIL criteria:**
- `func (s *Service) Create(entity Entity, ctx context.Context) error`
- `func (s *Service) Create(entity Entity) error` (no context at all)

**Severity:** BLOCKER

**Auto-fix suggestion:** Move `ctx context.Context` to be the first parameter. If context is missing entirely, add it.

**Script:** `scripts/guardrails/check_context_param.sh`

```bash
#!/usr/bin/env bash
# Find exported methods where context.Context is not the first parameter
grep -rPn 'func \(\w+ \*?\w+\) [A-Z]\w+\([^)]*\)' "$1" \
  --include="*.go" | grep -v 'ctx context.Context' | grep -v '_test.go'
```

---

### GR-004: Database-Per-Tenant Isolation Verification

**What to look for:** Tenant-scoped services must use the TenantRouter for database connection routing. No service should use a shared database pool for tenant data. Verify that repository implementations accept a tenant-routed pool or use the TenantRouter.

**PASS criteria:**
- Repository constructors accept `*TenantRouter` or obtain pools via tenant context
- No hardcoded shared pool usage for tenant-scoped data
- Migration runner applies migrations across all tenant databases

**FAIL criteria:**
- Repository uses a single shared `*pgxpool.Pool` for tenant-scoped data
- Service code accesses tenant data without going through TenantRouter
- Migration files contain `tenant_id` columns (redundant in database-per-tenant)

**Severity:** BLOCKER

**Auto-fix suggestion:** Replace shared pool usage with `TenantRouter.GetPool(ctx, tenantID)` for tenant-scoped repositories. Remove any `tenant_id` columns from per-tenant database migrations.

**Script:** `scripts/guardrails/check_tenant_isolation.sh`

```bash
#!/usr/bin/env bash
# Find migration files that incorrectly include tenant_id columns
for f in $(find "$1" -name "*.up.sql"); do
  if grep -q 'tenant_id' "$f"; then
    echo "FAIL: $f contains tenant_id column (unnecessary in database-per-tenant model)"
  fi
done
# Find repositories using shared pools without tenant routing
grep -rPn 'pool \*pgxpool\.Pool' "$1" --include="*.go" | grep -v 'TenantRouter' | grep -v '_test.go' | \
  grep -v 'management' | grep -v 'registry' && echo "WARNING: possible shared pool for tenant data"
```

---

### GR-005: Godoc Comments on Public Types

**What to look for:** Every exported type (`type Foo struct`, `type Bar interface`), function, and method must have a godoc comment starting with the type/function name.

**PASS criteria:**
- `// EntityService handles entity lifecycle operations.`
- Comment starts with the exported name

**FAIL criteria:**
- Exported type with no preceding comment
- Comment does not start with the type name (e.g., `// Handles entities`)

**Severity:** WARNING

**Auto-fix suggestion:** Add `// <TypeName> <brief description>.` immediately above the type declaration.

**Script:** `scripts/guardrails/check_godoc.sh`

```bash
#!/usr/bin/env bash
# Find exported types without godoc comments
grep -rPnB1 '^type [A-Z]\w+ (struct|interface)' "$1" \
  --include="*.go" | grep -v '^--$' | \
  awk '/^[^\/].*type [A-Z]/{print "FAIL: " $0 " missing godoc"}'
```

---

### GR-006: Error Wrapping with %w

**What to look for:** All `fmt.Errorf` calls must use `%w` to wrap the original error, preserving the error chain for `errors.Is()` and `errors.As()`.

**PASS criteria:**
- `return fmt.Errorf("creating entity: %w", err)`
- Wrapping verb is `%w`, not `%v` or `%s`

**FAIL criteria:**
- `return fmt.Errorf("creating entity: %v", err)` (loses error chain)
- `return fmt.Errorf("creating entity: %s", err.Error())` (loses error chain)
- `return errors.New("creating entity: " + err.Error())` (loses error chain)

**Severity:** BLOCKER

**Auto-fix suggestion:** Replace `%v` or `%s` with `%w` in the `fmt.Errorf` format string. Replace string concatenation with `fmt.Errorf("...: %w", err)`.

**Script:** `scripts/guardrails/check_error_wrapping.sh`

```bash
#!/usr/bin/env bash
# Find fmt.Errorf calls using %v or %s instead of %w for error wrapping
grep -rPn 'fmt\.Errorf\([^)]*(%v|%s)[^)]*,\s*err' "$1" --include="*.go"
# Find error string concatenation
grep -rPn 'errors\.New\([^)]*\+\s*err' "$1" --include="*.go"
```

---

### GR-007: No init() Functions

**What to look for:** The `func init()` pattern in any Go file. Per CLAUDE.md rule #4, all initialization must be explicit.

**PASS criteria:**
- No `func init()` declarations in any `.go` file
- Initialization done in constructors or `main()`

**FAIL criteria:**
- Any `func init() { ... }` declaration

**Severity:** BLOCKER

**Auto-fix suggestion:** Move the init() body into a named function and call it explicitly from `main()` or a constructor. For validator registration, use a `NewValidator()` constructor.

**Script:** `scripts/guardrails/check_no_init.sh`

```bash
#!/usr/bin/env bash
# Find init() function declarations
grep -rPn '^func init\(\)' "$1" --include="*.go" && exit 1 || exit 0
```

---

### GR-008: No Global Mutable State

**What to look for:** Package-level `var` declarations that hold mutable state (database connections, caches, configuration). Immutable package-level constants and read-only singletons (like a compiled regex) are acceptable.

**PASS criteria:**
- Dependencies injected via struct fields
- Package-level `var` only for compile-time interface checks or sentinel errors

**FAIL criteria:**
- `var db *pgxpool.Pool` at package level
- `var cache = make(map[string]interface{})` at package level
- `var cfg Config` modified after initialization

**Severity:** BLOCKER

**Auto-fix suggestion:** Move the variable into a struct field and inject it via constructor. Use the composition root (`cmd/main.go`) to wire dependencies.

**Script:** `scripts/guardrails/check_global_state.sh`

```bash
#!/usr/bin/env bash
# Find package-level var declarations that are likely mutable state
# Excludes: interface checks (var _ Interface = ...), errors (var Err...)
grep -rPn '^var\s+(?!_\s|Err)\w+\s+\*?(pgxpool|sql|nats|http\.Client|map\[)' \
  "$1" --include="*.go"
```

---

### GR-009: Migration File Completeness

**What to look for:** Every `.up.sql` migration file must have a corresponding `.down.sql` file with the same numeric prefix.

**PASS criteria:**
- `000001_create_entities.up.sql` has matching `000001_create_entities.down.sql`
- Down migration reverses the up migration (DROP TABLE, DROP INDEX, etc.)

**FAIL criteria:**
- `.up.sql` file exists without a matching `.down.sql`
- `.down.sql` is empty or contains only comments

**Severity:** BLOCKER

**Auto-fix suggestion:** Create the missing `.down.sql` file with the inverse operations (DROP TABLE for CREATE TABLE, DROP INDEX for CREATE INDEX).

**Script:** `scripts/guardrails/check_migrations.sh`

```bash
#!/usr/bin/env bash
# Find .up.sql files without matching .down.sql
for up in $(find "$1" -name "*.up.sql"); do
  down="${up%.up.sql}.down.sql"
  if [ ! -f "$down" ]; then
    echo "FAIL: Missing down migration for $up"
  elif [ ! -s "$down" ]; then
    echo "FAIL: Empty down migration $down"
  fi
done
```

---

### GR-010: Dependency Cycle Detection

**What to look for:** Import cycles between service packages. Service A must not import Service B if Service B imports Service A. Shared types belong in a common package.

**PASS criteria:**
- No circular import paths between service packages
- Shared types in `internal/shared/` or `pkg/` packages

**FAIL criteria:**
- Service A imports Service B's internal types, and Service B imports Service A
- Domain package imports application or adapter packages

**Severity:** BLOCKER

**Auto-fix suggestion:** Extract shared types into a `pkg/shared/` or `internal/shared/` package that both services can import. Use interfaces at service boundaries instead of concrete types.

**Script:** `scripts/guardrails/check_cycles.sh`

```bash
#!/usr/bin/env bash
# Build a dependency graph from import statements and detect cycles
for f in $(find "$1" -name "*.go" -path "*/internal/*"); do
  pkg=$(dirname "$f" | sed 's|.*/internal/||')
  imports=$(grep -Po '"[^"]*internal/\K[^"]+' "$f" 2>/dev/null)
  for imp in $imports; do
    echo "$pkg $imp"
  done
done | sort -u | tsort 2>&1 | grep -i "cycle" && exit 1 || exit 0
```

## Guardrail Report Format

The guardrail-validator agent produces a report in this exact format:

```yaml
guardrail_report:
  run_id: "<from-run-manifest>"
  timestamp: "<ISO-8601>"
  agent: "guardrail-validator"
  summary:
    total_checks: 10
    passed: 8
    failed: 2
    blockers: 1
    warnings: 1
  checks:
    - id: GR-001
      name: "Go Naming Conventions"
      severity: WARNING
      status: PASS
      findings: []
    - id: GR-002
      name: "TenantID Presence"
      severity: BLOCKER
      status: FAIL
      findings:
        - file: "docs/detailed-design/components/notification-service/domain/model/preference.go"
          line: 12
          description: "Struct NotificationPreference missing TenantID field"
          auto_fix: "Add TenantID uuid.UUID as second field"
    # ... remaining checks
  verdict: BLOCK | CONDITIONAL | PASS
  verdict_rule: >
    BLOCK if any BLOCKER check has status FAIL.
    CONDITIONAL if only WARNING checks have status FAIL.
    PASS if all checks have status PASS.
```

## Script-to-Check Mapping

| Check | Script Path | Run Command |
|-------|-------------|-------------|
| GR-001 | `scripts/guardrails/check_naming.sh` | `bash scripts/guardrails/check_naming.sh docs/detailed-design/` |
| GR-002 | `scripts/guardrails/check_tenant_id.sh` | `bash scripts/guardrails/check_tenant_id.sh docs/detailed-design/` |
| GR-003 | `scripts/guardrails/check_context_param.sh` | `bash scripts/guardrails/check_context_param.sh docs/detailed-design/` |
| GR-004 | `scripts/guardrails/check_tenant_isolation.sh` | `bash scripts/guardrails/check_tenant_isolation.sh docs/detailed-design/` |
| GR-005 | `scripts/guardrails/check_godoc.sh` | `bash scripts/guardrails/check_godoc.sh docs/detailed-design/` |
| GR-006 | `scripts/guardrails/check_error_wrapping.sh` | `bash scripts/guardrails/check_error_wrapping.sh docs/detailed-design/` |
| GR-007 | `scripts/guardrails/check_no_init.sh` | `bash scripts/guardrails/check_no_init.sh docs/detailed-design/` |
| GR-008 | `scripts/guardrails/check_global_state.sh` | `bash scripts/guardrails/check_global_state.sh docs/detailed-design/` |
| GR-009 | `scripts/guardrails/check_migrations.sh` | `bash scripts/guardrails/check_migrations.sh docs/detailed-design/` |
| GR-010 | `scripts/guardrails/check_cycles.sh` | `bash scripts/guardrails/check_cycles.sh docs/detailed-design/` |

All scripts accept a directory path as the first argument and exit with code 0 (PASS) or 1 (FAIL). Output is one finding per line in the format: `FAIL: <file>:<line> <description>`.

## Examples

### GOOD

```yaml
guardrail_report:
  run_id: "f47ac10b-58cc-4372-a567-0e02b2c3d479"
  timestamp: "2026-03-09T18:00:00Z"
  agent: "guardrail-validator"
  summary:
    total_checks: 10
    passed: 10
    failed: 0
    blockers: 0
    warnings: 0
  checks:
    - id: GR-001
      name: "Go Naming Conventions"
      severity: WARNING
      status: PASS
      findings: []
    - id: GR-002
      name: "TenantID Presence"
      severity: BLOCKER
      status: PASS
      findings: []
    # ... all 10 checks with status PASS
  verdict: PASS
  verdict_rule: "All checks passed."
```

### BAD

```yaml
guardrail_report:
  checks:
    - id: GR-002
      status: FAIL
  verdict: PASS
```

Why it is wrong: A BLOCKER check (GR-002) has status FAIL, but the verdict is PASS. When any BLOCKER fails, the verdict must be BLOCK. Also, the report is missing run_id, timestamp, summary counts, finding details, and 9 of 10 checks.

### BAD

```yaml
guardrail_report:
  summary:
    total_checks: 5
  checks:
    - id: GR-001
    - id: GR-003
    - id: GR-005
    - id: GR-007
    - id: GR-009
  verdict: PASS
```

Why it is wrong: Only 5 of 10 checks were run. All 10 guardrail checks are mandatory. Skipping checks does not mean they pass.

## Common Mistakes

1. **Running only a subset of checks** -- All 10 guardrail checks must be executed on every validation pass. Skipping checks because "they probably pass" masks regressions. The report must show all 10 checks with explicit PASS/FAIL status.

2. **Classifying GR-002 (TenantID) as WARNING instead of BLOCKER** -- Missing TenantID in a domain struct breaks multi-tenancy at the application layer. This is always a BLOCKER because downstream connection routing, NATS subjects, and logging depend on it.

3. **Ignoring the auto-fix suggestion** -- Each FAIL finding includes an auto-fix suggestion. The guardrail-validator should include these in the report so the owning agent can apply the fix without re-analysis.

4. **Not mapping findings to owning agents** -- Each finding should reference the agent whose output contains the violation, so the detailed-design-lead can route fixes to the correct agent.

5. **Treating an empty .down.sql as a PASS for GR-009** -- A down migration file that exists but contains no SQL statements is functionally equivalent to a missing file. Both are FAIL conditions.

6. **Missing the database isolation check in GR-004** -- Verifying that repositories use tenant-routed connections (via TenantRouter) rather than a single shared pool is critical. Without this check, tenant data could be written to the wrong database.

## GR-011: No Inter-Service HTTP Imports (Communication Guardrail)

**What to look for:** Domain service code (not API Gateway) importing `net/http` for inter-service communication, or any HTTP client usage for calling other internal services.

**PASS criteria:**
- Domain services use NATS adapters (`adapters/inbound/nats/`, `adapters/outbound/nats/`) for inter-service communication
- No `net/http` imports in domain service outbound adapters (except API Gateway)
- No `http.Client` usage for calling internal services
- All inter-service query patterns use NATS request-reply

**FAIL criteria:**
- Domain service outbound adapter imports `net/http` for inter-service calls
- `http.Client` or `http.Get`/`http.Post` used to call another internal service
- `google.golang.org/grpc` imported anywhere (gRPC is not used in this platform)

**Severity:** BLOCKER

**Auto-fix suggestion:** Replace HTTP client calls with NATS request-reply via the `ServiceQuerier` port interface. Replace gRPC stubs with NATS request-reply responders.

```bash
#!/usr/bin/env bash
# Verify no inter-service HTTP imports in domain services
for svc in $(find "$1" -path "*/services/*" -name "*.go" ! -path "*/api-gateway/*"); do
  if grep -Pn 'net/http' "$svc" | grep -v '_test.go' | grep -v 'healthz'; then
    echo "FAIL: $svc imports net/http (only API Gateway may use HTTP for business endpoints)"
  fi
done
# Verify no gRPC imports anywhere
grep -rPn 'google.golang.org/grpc' "$1" --include="*.go" && echo "FAIL: gRPC import detected (use NATS instead)"
```
