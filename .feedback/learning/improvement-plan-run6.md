<!-- Generated: 2026-03-29T18:15:00Z | Run: f6199858-d1c6-4fa6-a795-8e09393ab42c -->
# Improvement Plan — Run 6

Based on root cause analysis of 21 backpatch entries across 8 HIGH defects, 3 SDET BLOCKER/HIGH findings, and 3 story-gap/compliance entries.

---

## Category 1: Prompt Patches (Agent Prompt Updates)

### IMP-001: code-generator — Gateway Security Middleware
**Confidence**: HIGH | **Safe to auto-apply**: YES
**What**: Add to code-generator learned patterns: "When generating API Gateway code, ALWAYS include: (1) SecurityHeaders middleware (CSP, HSTS, X-Frame-Options, X-Content-Type-Options, Referrer-Policy), (2) RateLimiter middleware (golang.org/x/time/rate, 10 req/min for auth, 100 req/min general), (3) CORS middleware (configured from ALLOWED_ORIGINS env var), (4) MaxBytesReader body size limit (10MB default). These go in NEW files — never modify proxy.go or router.go."
**Prevents**: DEF-001, DEF-002, DEF-003, DEF-005
**Prior run status**: NEW — gateway security was not previously addressed

### IMP-002: code-generator — No Empty Collection Stubs
**Confidence**: HIGH | **Safe to auto-apply**: YES
**What**: Add to code-generator learned patterns: "NEVER return hardcoded empty collections ([]string{}, []Type{}) as placeholder implementations. If a function's data source is not yet available, return an error: fmt.Errorf('tenant discovery not implemented: requires NATS RPC to tenant-service'). Empty-result stubs are worse than ErrNotImplemented because they silently pass all guardrails."
**Prevents**: DEF-007 (SLA timer)
**Prior run status**: NEW

### IMP-003: code-generator — Event Publish Error Handling
**Confidence**: HIGH | **Safe to auto-apply**: YES
**What**: Add to code-generator learned patterns: "Event publication errors MUST NOT be discarded with '_'. Use: if err := s.pub.PublishEvent(...); err != nil { s.logger.Warn('event publication failed', 'subject', subject, 'error', err) }. For critical events (breach, escalation, password reset), return the error to the caller."
**Prevents**: DEF-015 (98 discarded errors)
**Prior run status**: Run 5 flagged errcheck — NOT RESOLVED (persistent)

### IMP-004: code-generator — L1 Freecache Mandatory
**Confidence**: HIGH | **Safe to auto-apply**: YES
**What**: Add to code-generator learned patterns: "Every entity service main.go MUST initialize L1 freecache: l1Cache := cache.NewCache(cfg.L1CacheSize). Pass to all repos. Subscribe to tenant.*.dal.cache.event.invalidated. No exceptions — even scaffold services need L1 cache."
**Prevents**: DEF-008, DEF-009 (notification + tenant cache missing)
**Prior run status**: Run 5 flagged — NOT RESOLVED (persistent)

### IMP-005: integration-test-agent — Test Quality Rules
**Confidence**: HIGH | **Safe to auto-apply**: YES
**What**: Add to integration-test-agent prompt: "(1) ALWAYS use duckdb/duckdb:latest for PostgreSQL testcontainers — NEVER override with postgres:XX. (2) NEVER use time.Sleep for async assertions — use require.Eventually or testutil.WaitForMessage. (3) Use canonical test helpers from src/tests/containers/ — NEVER create local embedded server setups."
**Prevents**: TS-001, TS-002, TS-003
**Prior run status**: TS-001 was NEW in run 5, fixed but persisted into run 6

### IMP-006: code-reviewer — Empty Stub Detection
**Confidence**: HIGH | **Safe to auto-apply**: YES
**What**: Add to code-reviewer checks: "Verify no functions return hardcoded empty collections as placeholder implementations. Flag any 'return []string{}' or 'return []Type{}' in application layer as HIGH finding."
**Prevents**: DEF-007 pattern
**Prior run status**: NEW

### IMP-007: implementation-planner — Infrastructure Stories
**Confidence**: MEDIUM | **Safe to auto-apply**: YES
**What**: Add to implementation-planner prompt: "For every service in service-scaffolds.json that has 0 user stories, generate an infrastructure story: 'As a platform operator, I need {service} to be production-ready with L1 cache, health endpoint, graceful shutdown, and NATS subscriptions wired.' Assign to the first 3 batches to ensure minimum coverage."
**Prevents**: BP-019 (tenant-service 0 stories)
**Prior run status**: NEW

### IMP-008: test-spec-generator — Test Quality Template
**Confidence**: HIGH | **Safe to auto-apply**: YES
**What**: Add to test-spec-generator template: "(1) Add t.Parallel() to every test function using mock-only dependencies. (2) Use 3-part naming: Test<Subject>_<Scenario>_<Expected>. (3) Every assertion includes a context message. (4) NEVER use time.Sleep — use require.Eventually for async."
**Prevents**: TS-002, TS-004, TS-006, TS-009
**Prior run status**: Partially addressed in run 5 (naming only)

---

## Category 2: Skill Updates

### IMP-009: testing-patterns skill — Ban time.Sleep
**Confidence**: HIGH | **Safe to auto-apply**: YES
**What**: Add to testing-patterns skill: "NEVER use time.Sleep in test files for async assertions. Use require.Eventually(t, func() bool { ... }, timeout, interval). time.Sleep causes flaky tests and is a BLOCKER finding."
**Prevents**: TS-002
**Prior run status**: Not in skill

### IMP-010: testcontainers-setup skill — Already Updated
**Confidence**: HIGH | **Safe to auto-apply**: ALREADY DONE
**What**: Skill already references duckdb/duckdb:latest. Agent overrode it. No skill change needed — the prompt patch (IMP-005) is the fix.
**Status**: Skill correct, agent behavior incorrect

### IMP-011: guardrail-validation skill — New Gates
**Confidence**: HIGH | **Safe to auto-apply**: YES
**What**: Add 7 new guardrail definitions to the guardrail-validation skill:
1. `security-headers-gate`: grep for X-Content-Type-Options in gateway — BLOCKER
2. `rate-limit-gate`: grep for rate limiter on auth routes — BLOCKER
3. `time-sleep-ban`: grep for time.Sleep in *_test.go — WARNING
4. `pg-image-check`: grep for `postgres:` without duckdb in test containers — BLOCKER
5. `empty-stub-check`: grep for `return \[\].*\{\}` in application layer — WARNING
6. `min-tests-per-service`: count test functions per service >= 5 — FAIL
7. `l1-cache-check`: grep for cache.NewCache in every service main.go — WARNING
**Prevents**: DEF-001, DEF-002, DEF-005, DEF-007, TS-001, TS-002, DEF-008/009
**Prior run status**: Some proposed in run 5 (pg-image-check) but NOT implemented

### IMP-012: openapi-spec-design skill — Rate Limit Extension
**Confidence**: MEDIUM | **Safe to auto-apply**: YES
**What**: Add to openapi-spec-design skill: "Every auth endpoint MUST include x-rate-limit extension specifying requests/window. Example: x-rate-limit: {requests: 10, window: 60s}"
**Prevents**: DEF-005
**Prior run status**: NEW

### IMP-013: code-design-review-criteria skill — Security Middleware Checklist
**Confidence**: HIGH | **Safe to auto-apply**: YES
**What**: Add to code-design-review-criteria skill: "Every HTTP-facing service MUST have: (1) Security headers middleware, (2) Rate limiting middleware, (3) CORS configuration, (4) Request body size limit. Missing any of these is a BLOCKER finding."
**Prevents**: DEF-001, DEF-002, DEF-003, DEF-005
**Prior run status**: NEW

---

## Category 3: Process Changes

### IMP-014: Architecture Review Finding Conversion
**Confidence**: HIGH | **Safe to auto-apply**: NO (requires human review)
**What**: Add to architecture-lead synthesis step: "After collecting all review findings, create a 'Review Finding Action Items' section in ARCHITECTURE.md. Every HIGH+ review finding that requires a new component (not just a design adjustment) must be converted to an explicit component requirement with: finding ID, component name, owner (which detailed-design agent), and acceptance criteria. LOW findings may be noted but do not require action items."
**Why**: 4 defects (DEF-001/002/003/005) trace back to architecture review findings that were never converted to design requirements. The current process treats reviews as advisory with no feedback loop to design.
**Prevents**: BP-005, BP-021
**Prior run status**: Identified in run 4 RCA but NOT implemented

### IMP-015: Testing-Lead Wave Completion Verification
**Confidence**: HIGH | **Safe to auto-apply**: NO (requires human review)
**What**: Testing-lead MUST verify before marking any wave complete: (1) All agent statuses are "completed" (not "in-progress"), (2) Every completed agent has at least 1 output file, (3) Any agent still "in-progress" gets 1 retry before the wave is marked complete. Add to testing-lead prompt.
**Why**: Wave 2 was marked "completed" despite unit-test-agent being "in-progress" with 0 outputs.
**Prevents**: BP-020
**Prior run status**: NEW

### IMP-016: Detailed Design Must Include Gateway Security Component
**Confidence**: HIGH | **Safe to auto-apply**: NO (requires human review)
**What**: Add to detailed-design-lead Wave 1 task list: "Assign component-designer to produce gateway-security-middleware component spec. Required components: SecurityHeaders, RateLimiter, CORSHandler, BodySizeLimiter. Each must have Go struct/interface design, config options, and wiring instructions for router.go."
**Why**: No gateway security middleware was ever designed — the gateway was treated as implementation-complete after proxy.go.
**Prevents**: DEF-001, DEF-002, DEF-003, DEF-005
**Prior run status**: NEW

---

## Category 4: Guardrail Scripts (New)

### IMP-017: scripts/guardrails/implementation/empty-stub-check.sh
**Confidence**: HIGH | **Safe to auto-apply**: YES
```bash
#!/bin/bash
# Detect functional stubs returning hardcoded empty collections
count=$(grep -rn 'return \[\].*{}' src/services/*/internal/application/ --include="*.go" | wc -l)
if [ "$count" -gt 0 ]; then
  echo "FAIL: $count empty-collection stubs found in application layer"
  grep -rn 'return \[\].*{}' src/services/*/internal/application/ --include="*.go"
  exit 1
fi
echo "PASS: No empty-collection stubs"
```
**Prevents**: DEF-007

### IMP-018: scripts/guardrails/implementation/l1-cache-check.sh
**Confidence**: HIGH | **Safe to auto-apply**: YES
```bash
#!/bin/bash
# Verify every service initializes L1 freecache
for main in src/services/*/cmd/*/main.go; do
  service=$(echo "$main" | cut -d'/' -f3)
  if [ "$service" = "data-access-layer" ]; then continue; fi
  if ! grep -q "cache.NewCache\|freecache.NewCache" "$main"; then
    echo "FAIL: $service missing L1 freecache initialization in $main"
    exit 1
  fi
done
echo "PASS: All entity services initialize L1 cache"
```
**Prevents**: DEF-008, DEF-009

### IMP-019: scripts/guardrails/testing/time-sleep-ban.sh
**Confidence**: HIGH | **Safe to auto-apply**: YES
```bash
#!/bin/bash
# Ban time.Sleep in test files
count=$(grep -rn 'time\.Sleep' src/ --include="*_test.go" | wc -l)
if [ "$count" -gt 0 ]; then
  echo "WARNING: $count time.Sleep occurrences in test files"
  grep -rn 'time\.Sleep' src/ --include="*_test.go"
  exit 1
fi
echo "PASS: No time.Sleep in tests"
```
**Prevents**: TS-002

### IMP-020: scripts/guardrails/implementation/errcheck-gate.sh
**Confidence**: MEDIUM | **Safe to auto-apply**: YES
```bash
#!/bin/bash
# Check for discarded error returns on critical functions
count=$(grep -rn '_ = .*\.Publish\|_ = .*\.Respond\|_ = .*\.Request' src/services/ --include="*.go" | wc -l)
if [ "$count" -gt 0 ]; then
  echo "WARNING: $count discarded error returns on NATS operations"
  exit 1
fi
echo "PASS: No discarded NATS errors"
```
**Prevents**: DEF-015, DEF-016

---

## Comparison with Prior Improvement Plans

| Improvement | Run 4 | Run 5 | Run 6 | Status |
|-------------|-------|-------|-------|--------|
| Frontend stub detection | Proposed | Proposed | RESOLVED (pages implemented) | Fixed |
| postgres:16 image check | — | Proposed | Skill updated, agent still overrode | Partially fixed |
| errcheck linter | — | Proposed | Still needed (98 occurrences) | PERSISTENT |
| L1 cache guardrail | — | Proposed | Still needed (2 services) | PERSISTENT |
| NATS trace propagation | — | Proposed | Still deferred (DEF-011) | PERSISTENT |
| Gateway security middleware | — | — | NEW (4 defects) | New issue |
| Functional stub detection | — | — | NEW (1 P0) | New issue |
| Infra story generation | — | — | NEW | New issue |
| Review→requirements pipeline | Proposed | — | Re-proposed (IMP-014) | PERSISTENT |

**Resolved from prior runs**: 2 (frontend stubs, PG image skill)
**Persistent from prior runs**: 4 (errcheck, L1 cache, trace propagation, review→requirements)
**New in run 6**: 4 (gateway security, functional stubs, infra stories, wave completion verification)

---

## Priority Matrix

| Priority | Count | IDs |
|----------|-------|-----|
| P0 (apply before next run) | 7 | IMP-001, IMP-002, IMP-003, IMP-005, IMP-011, IMP-017, IMP-019 |
| P1 (apply in next sprint) | 8 | IMP-004, IMP-006, IMP-007, IMP-008, IMP-013, IMP-014, IMP-018, IMP-020 |
| P2 (backlog) | 5 | IMP-009, IMP-012, IMP-015, IMP-016, IMP-010 (no-op) |

---

*Generated by root-cause-tracer + improvement planning | Run: f6199858-d1c6-4fa6-a795-8e09393ab42c*
