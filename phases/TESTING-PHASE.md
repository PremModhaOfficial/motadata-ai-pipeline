# Unified Cross-Cutting Testing Phase

> This document is the authoritative reference for all agents in the Testing phase.
> Core rules (#1-#16) are in [CLAUDE.md](../CLAUDE.md). This file contains phase-specific additions.

## Unified Cross-Cutting Testing Phase

This phase covers comprehensive cross-cutting testing for both **backend (Go)** and **frontend (React/TypeScript)** after the unified implementation phase. It fills coverage gaps, adds integration/E2E/performance/security/contract/observability tests, and validates accessibility and frontend quality.

### Phase Input

All files in `src/` (Go + React source code), `docs/detailed-design/` (designs to test against), `docs/requirements/` (requirements for traceability), and `docs/implementation/` (implementation reports) serve as input for this phase.

Critical input files:
- `docs/implementation/IMPLEMENTATION-REPORT.md` — Implementation completion report (includes TDD metrics per service AND frontend coverage)
- `docs/implementation/test-plan/master-test-plan.md` — Master test plan (written by test-planner in Implementation Wave 0, covers both stacks)
- `docs/implementation/test-plan/traceability-matrix.md` — Requirement-to-test mapping (backend + frontend)
- `docs/implementation/test-plan/risk-assessment.md` — Risk scores per service and per feature
- `src/pkg/` and `src/services/` — Go source code to test (includes TDD tests from implementation)
- `src/frontend/` — React source code to test (includes TDD tests from implementation)
- `e2e/` — Existing Playwright E2E tests (if any from implementation)
- `docs/requirements/platform-foundation/` — Requirements for traceability
- `docs/detailed-design/coding-guidelines/` — Testing guidelines
- `docs/architecture/reviews/slo-definitions.md` — SLO targets for performance tests

### Phase Output
- Backend test code in `src/tests/` and per-service test directories
- Frontend test code in `src/frontend/` (colocated) and `e2e/`
- Reports and analysis in `docs/testing/`
- `docs/testing/TESTING-REPORT.md` — Final synthesis with release readiness verdict

### Phase Rules (ALL testing agents MUST follow)

All rules from CLAUDE.md (#1–#16) apply equally to testing agents, with these phase-specific additions:

1. **Decision Logging**: Same JSON schema as other phases. Append to `docs/testing/decisions/decision-log.jsonl`. Phase field values: `test-planning`, `unit-test`, `integration-test`, `e2e-test`, `performance-test`, `security-test`, `contract-test`, `test-data`, `mutation-test`, `observability-test`, `frontend-test`, `frontend-e2e`, `a11y-test`, `defect-analysis`, `review`.

2. **Context Sharing**: Read `docs/testing/context/` before starting. Write `docs/testing/context/<agent-name>-summary.md` when done.

3. **Defect Logging**: All test failures MUST be logged to `docs/testing/defects/defect-log.jsonl` with schema:
   ```json
   {"id":"<DEF-NNN>","timestamp":"<ISO>","found_by":"<agent>","severity":"critical|high|medium|low","priority":"P0|P1|P2|P3","category":"functional|performance|security|data|concurrency|integration|accessibility|ui","service":"<service-or-feature>","stack":"backend|frontend|full-stack","title":"<short>","description":"<detail>","steps_to_reproduce":"<steps>","expected":"<expected>","actual":"<actual>","root_cause":"<cause>","suggested_fix":"<fix>","status":"open|in-progress|fixed|verified|wont-fix","test_level":"unit|integration|e2e|performance|security|a11y"}
   ```

4. **Test Naming**: Backend: `Test<Function>_<Scenario>_<Expected>` (e.g., `TestCreateUser_DuplicateEmail_ReturnsConflict`). Frontend: `describe('<Component>') → it('should <behavior> when <condition>')`.

5. **Table-Driven Tests REQUIRED**: Backend: For any function with >2 test cases, use table-driven tests with `t.Run` subtests. Frontend: Use `it.each` or `describe.each` for parameterized tests.

6. **Test Independence**: Every test must be independent — no shared mutable state between tests. Backend: integration tests clean up with `t.Cleanup` / `defer` teardown. Frontend: each test renders fresh with cleanup.

7. **Race Detection**: Backend: All tests MUST pass with `-race` flag enabled. Frontend: Tests must handle async operations properly with `waitFor`.

8. **Multi-Tenant Isolation**: Must be explicitly tested in every service. Tenant A data must never be accessible with Tenant B context. Frontend: verify tenant context in API calls and DuckDB queries.

9. **Performance Thresholds**: Performance tests must define pass/fail thresholds (SLO-based), not just measure. Frontend: Lighthouse scores, bundle size limits, LCP/FID/CLS thresholds.

10. **Flaky Tests Are BUGS**: Quarantine immediately. Do not merge flaky tests. Fix within 24h equivalent.

11. **Build Tags**: Backend: `//go:build integration`, `//go:build e2e`, `//go:build security`, `//go:build contract`, `//go:build observability`. Frontend: separate Vitest/Playwright config files for test levels.

12. **Coverage Targets**: Backend: ≥85% branch coverage per package (WARN below 85%, BLOCK below 70%). ≥70% mutation score on critical business logic. Frontend: ≥85% branch coverage per feature (WARN below 85%, BLOCK below 70%).

13. **Accessibility Testing (Frontend)**: WCAG 2.1 AA compliance verified with axe-core. Keyboard navigation tested. Focus management tested. Screen reader announcements tested.

14. **PostgreSQL Data Constraints Testing**: Tests MUST verify these platform constraints:
    - **No FK constraints**: Integration tests verify app-layer referential integrity (orphan detection, cascade behavior)
    - **Optimistic locking**: Tests verify concurrent update conflict detection (`version` mismatch → 409 Conflict)
    - **Soft delete**: Tests verify `is_deleted` filtering, no hard DELETEs in SQL
    - **Schema-per-tenant isolation**: Cross-tenant isolation tests verify one tenant cannot access another's data
    - **QueryStruct MsgPack DSL**: Tests verify parameterized SQL generation, no SQL injection via DSL. Tests verify QueryStruct payloads are MsgPack-encoded (not JSON)
    - **MsgPack columnar encoding**: Tests verify `EncodeColumnar()` / `DecodeColumnar()` round-trip fidelity
    - **MsgPack-only NATS payloads**: Tests verify all NATS message handlers use `msgpack.Unmarshal` (not `json.Unmarshal`). Tests verify all NATS publishers use `msgpack.Marshal` (not `json.Marshal`). `encoding/json` is forbidden in NATS adapter code
    - **pg_duckdb analytics**: Tests verify GROUP BY queries route to DuckDB engine

### Testing Ownership Matrix

**NOTE**: test-planner runs in Implementation Phase Wave 0, NOT in this phase. Its outputs are read from `docs/implementation/test-plan/`.

#### Backend Testing Ownership

| Domain | Owner | Consulted | Notes |
|---|---|---|---|
| Unit test gap-filling (85%+ coverage) | unit-test-agent | test-data-agent | Enhances TDD tests from implementation |
| Cross-service integration tests | integration-test-agent | test-data-agent | Testcontainers, tenant isolation verification |
| Backend E2E tests | e2e-test-agent | test-data-agent | Multi-service user journeys |
| Performance tests | performance-test-agent | testing-lead | k6 scripts, benchmarks |
| Security tests | security-test-agent | testing-lead | DAST, fuzzing, auth bypass |
| Contract tests | contract-test-agent | testing-lead | Pact, event schemas |
| Test data & factories | test-data-agent | ALL test agents | Factory functions, fixtures |
| Mutation testing | mutation-test-agent | unit-test-agent | Critical logic mutation score |
| Observability tests | observability-test-agent | integration-test-agent | OTel traces, metrics, logs |

#### Frontend Testing Ownership

| Domain | Owner | Consulted | Notes |
|---|---|---|---|
| Frontend test gap-filling (85%+ coverage) | frontend-test-generator | test-data-agent | Vitest + RTL, fills gaps from implementation TDD |
| Frontend E2E tests (Playwright) | frontend-test-generator | testing-lead | Page Object Model, cross-page flows |
| Accessibility audit | a11y-auditor | frontend-code-reviewer | WCAG 2.1 AA, axe-core, keyboard nav |
| Frontend code quality review | frontend-code-reviewer | ALL | Read-only review |

#### Cross-Cutting Ownership

| Domain | Owner | Consulted | Notes |
|---|---|---|---|
| Defect analysis | defect-analyzer | ALL test agents | Failure classification (backend + frontend) |
| Final test report | testing-lead | ALL | Only writer of TESTING-REPORT.md |

### Testing Wave Model

```
NOTE: test-planner already ran in Implementation Wave 0.
      TDD tests (60-70% coverage) already exist for BOTH backend and frontend from Implementation Wave 2B.
      This phase focuses on cross-cutting concerns and coverage gap-filling for both stacks.

Wave 1 (Test Infrastructure — parallel):
  ├── test-data-agent          → Factory functions, fixtures, seed data generators (backend + frontend mock data)
  └── contract-test-agent      → Pact consumer/provider tests, event schema contracts

Wave 2 (Cross-Cutting Test Generation — parallel):
  Backend:
  ├── unit-test-agent          → Fill backend coverage gaps to reach 85%+ (reads existing TDD tests first)
  ├── integration-test-agent   → Cross-service integration tests (DB, NATS, cache)
  ├── e2e-test-agent           → End-to-end backend user journey tests
  ├── performance-test-agent   → k6 load scripts, benchmarks, stress test configs
  └── security-test-agent      → ZAP automation, fuzz inputs, auth bypass tests

  Frontend:
  ├── frontend-test-generator  → Fill frontend coverage gaps to 85%+, Playwright E2E tests,
  │                               smoke tests, Page Object Models, fixtures
  └── a11y-auditor             → WCAG 2.1 AA audit: axe-core, keyboard nav, focus management, ARIA

Wave 3 (Advanced Analysis — parallel):
  ├── mutation-test-agent      → Mutation testing on critical backend business logic
  ├── observability-test-agent → OTel trace/metric/log instrumentation verification
  ├── defect-analyzer          → Analyze failures from Wave 2, classify, suggest fixes (both stacks)
  └── frontend-code-reviewer   → Code quality review: React idioms, performance, security, a11y, i18n

Wave 4 (Guardrails — automated, all parallel):
  Backend guardrails:
    unit-test-gate, coverage-gate, integration-test-gate, contract-test-gate,
    performance-gate, security-scan-gate, fuzz-gate, goroutine-leak-gate,
    flaky-detector, tenant-isolation-gate, migration-test-gate,
    mutation-score-gate, traceability-gate, observability-test-gate

  Frontend guardrails:
    vitest-gate, frontend-coverage-gate, playwright-gate, a11y-gate,
    frontend-flaky-detector, frontend-traceability-gate, bundle-size-gate

  Full-stack enforcement guardrails (Rule #15 — BLOCKING):
    frontend-existence-check (designs exist → code must exist with tests),
    api-contract-alignment-check (handleResponse unwraps envelope, no hardcoded URLs),
    frontend-null-safety-check (no .length/.map on undefined without ?? guard),
    api-envelope-check (no double-unwrap, no raw <a href> for SPA navigation)

  Story-level completion guardrails (Rule #16 — BLOCKING):
    story-completion-check (every story in plan has backend handler + frontend component + test),
    design-impl-traceability-check (every story spec has matching implementation artifacts),
    contract-handler-coverage-check (every NATS subject in contracts has a registered handler)

Wave 5 (Human Reviews — parallel):
  Backend reviewers:
    simulated-qa-manager, simulated-performance-engineer,
    simulated-security-tester, simulated-uat-stakeholder, simulated-sdet-lead

  Frontend reviewers:
    simulated-frontend-lead (test quality, React testing patterns, coverage strategy)
    simulated-ux-reviewer (E2E scenario completeness, user journey coverage)

Wave 6 (Resolution — MANDATORY post-iteration review per CLAUDE.md Rule #13):
  6.1: testing-lead routes review findings to fix agents (backend or frontend)
  6.2: Fix agents apply targeted changes
  6.3: Re-run ALL guardrails (backend + frontend)
  6.4: Re-run ALL Wave 5 review agents against updated artifacts (NON-NEGOTIABLE)
  6.5: If new blockers found AND iteration < max → loop back to 6.1
  6.6: If no blockers → write TESTING-REPORT.md
  6.7: If iteration >= max → log unresolved items, write report
```

### Frontend Performance Test Thresholds (Testing agents MUST verify these)

These thresholds are from the 3-tier performance model defined in [IMPLEMENTATION-PHASE.md](IMPLEMENTATION-PHASE.md). Testing agents verify them:

#### Build-Time Metrics (CI Gates — `frontend-test-generator` + `a11y-auditor` verify)

| Metric | WARNING | BLOCKER | Tool |
|---|---|---|---|
| Initial JS bundle (gzipped) | > 200KB | > 300KB | `vite build` analysis |
| Per-route chunk (gzipped) | > 50KB | > 100KB | Vite build output |
| Lighthouse Performance score | < 90 | < 80 | `@lhci/cli` |
| Lighthouse Accessibility score | < 95 | < 90 | `@lhci/cli` |

#### Runtime Metrics (E2E Performance Tests — `frontend-test-generator` writes these)

| Metric | Good | Needs Work | Poor |
|---|---|---|---|
| LCP (Largest Contentful Paint) | < 2.5s | 2.5–4s | > 4s |
| INP (Interaction to Next Paint) | < 200ms | 200–500ms | > 500ms |
| CLS (Cumulative Layout Shift) | < 0.1 | 0.1–0.25 | > 0.25 |
| DuckDB query (10K rows) | < 50ms | 50–200ms | > 200ms |
| WebSocket event processing | < 10ms | 10–50ms | > 50ms |
| Memory after 10 navigations | < 100MB | 100–150MB | > 150MB |
| Memory leak (heap growth after GC) | 0 growth | < 5MB growth | > 5MB growth |

### Testing Skills

#### Backend Skills
| Skill | Purpose | Primary Users |
|---|---|---|
| `/table-driven-tests` | Go table-driven test patterns, subtests, naming | unit-test-agent, integration-test-agent |
| `/testcontainers-setup` | PostgreSQL, NATS, Redis testcontainers lifecycle | integration-test-agent, e2e-test-agent |
| `/mock-patterns` | gomock usage, custom matchers, mock vs fake vs stub | unit-test-agent, contract-test-agent |
| `/k6-load-tests` | k6 script patterns, ramping VUs, thresholds, tenant-scoped load | performance-test-agent |
| `/pact-contracts` | Pact consumer/provider tests, broker integration, versioning | contract-test-agent |
| `/e2e-patterns` | Multi-service E2E orchestration, API chaining, cleanup | e2e-test-agent |
| `/fuzz-patterns` | Go native fuzzing, corpus management, crash triage | security-test-agent, unit-test-agent |
| `/otel-instrumentation` | OTel SDK patterns for verifying instrumentation correctness | observability-test-agent |
| `/observability-test-patterns` | In-memory OTel exporters, span matchers, tenant_id propagation tests | observability-test-agent |
| `/grafana-observability-stack` | Grafana stack patterns for test environment setup | observability-test-agent |

#### Frontend Skills
| Skill | Purpose | Primary Users |
|---|---|---|
| `/vitest-rtl-patterns` | Component testing, userEvent, async testing, mocks, coverage | frontend-test-generator |
| `/playwright-e2e-patterns` | POM pattern, fixtures, network mocking, visual regression | frontend-test-generator |
| `/frontend-a11y-patterns` | WCAG 2.1 AA checklist, ARIA patterns, focus management | a11y-auditor, frontend-test-generator |
| `/frontend-security-patterns` | XSS prevention, CSP, token handling, input sanitization | frontend-code-reviewer |
| `/frontend-review-criteria` | Review checklist, scoring rubric, verdict rules | simulated-ux-reviewer, simulated-frontend-lead |

### Testing Directory Reference
```
docs/testing/
  ├── context/                    — SHARED: Agent context summaries
  ├── decisions/                  — SHARED: Decision log (append-only)
  ├── state/                      — Run manifest & workflow state
  ├── test-plan/                  — Test strategy, traceability, risk assessment
  ├── test-cases/                 — Test case specs per level
  │   ├── backend/                   — Backend test cases (unit/integration/e2e/perf/security/contract)
  │   └── frontend/                  — Frontend test cases (unit/component/e2e/a11y)
  ├── test-data/                  — Factory specs, fixture definitions, seed data (both stacks)
  ├── test-results/               — Coverage, performance baselines, mutation reports, security reports
  │   ├── backend/                   — Go coverage, mutation scores, perf baselines
  │   └── frontend/                  — Vitest coverage, Playwright results, a11y reports, Lighthouse scores
  ├── defects/                    — Defect log and analysis (both stacks)
  │   └── defect-log.jsonl           — Unified defect log (includes "stack" field)
  ├── reviews/                    — Human review outputs and guardrail report
  │   ├── backend/                   — Backend review outputs
  │   └── frontend/                  — Frontend review outputs
  └── TESTING-REPORT.md           — Final synthesis (testing-lead only)

src/tests/                        — Shared backend test infrastructure code
e2e/                              — Playwright E2E tests (from implementation + testing phases)
scripts/guardrails/testing/       — Backend testing guardrail scripts
scripts/guardrails/frontend/      — Frontend testing guardrail scripts
```
