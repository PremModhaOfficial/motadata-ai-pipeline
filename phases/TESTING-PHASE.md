# Software Testing Phase

> This document is the authoritative reference for all agents in the Testing phase.
> Core rules (#1-#12) are in [CLAUDE.md](../CLAUDE.md). This file contains phase-specific additions.

## Software Testing Phase

### Phase Input
All files in `src/` (Go source code), `docs/detailed-design/` (designs to test against), `docs/requirements/` (requirements for traceability), and `docs/implementation/` (implementation reports) serve as input for this phase.

Critical input files:
- `docs/implementation/IMPLEMENTATION-REPORT.md` — Implementation completion report (includes TDD metrics per service)
- `docs/implementation/test-plan/master-test-plan.md` — Master test plan (written by test-planner in Implementation Wave 0)
- `docs/implementation/test-plan/traceability-matrix.md` — Requirement-to-test mapping
- `docs/implementation/test-plan/risk-assessment.md` — Risk scores per service
- `src/pkg/` and `src/services/` — Go source code to test (includes TDD tests from implementation)
- `docs/requirements/platform-foundation/` — Requirements for traceability
- `docs/detailed-design/coding-guidelines/` — Testing guidelines
- `docs/architecture/reviews/slo-definitions.md` — SLO targets for performance tests

### Phase Output
- Test code in `src/tests/` and per-service test directories
- Reports and analysis in `docs/testing/`
- `docs/testing/TESTING-REPORT.md` — Final synthesis with release readiness verdict

### Phase Rules (ALL testing agents MUST follow)

All rules from the Architecture phase (#1–#12) apply equally to testing agents, with these phase-specific additions:

1. **Decision Logging**: Same JSON schema as other phases. Append to `docs/testing/decisions/decision-log.jsonl`. Phase field values: `test-planning`, `unit-test`, `integration-test`, `e2e-test`, `performance-test`, `security-test`, `contract-test`, `test-data`, `mutation-test`, `observability-test`, `defect-analysis`, `review`.

2. **Context Sharing**: Read `docs/testing/context/` before starting. Write `docs/testing/context/<agent-name>-summary.md` when done.

3. **Defect Logging**: All test failures MUST be logged to `docs/testing/defects/defect-log.jsonl` with schema:
   ```json
   {"id":"<DEF-NNN>","timestamp":"<ISO>","found_by":"<agent>","severity":"critical|high|medium|low","priority":"P0|P1|P2|P3","category":"functional|performance|security|data|concurrency|integration","service":"<service>","title":"<short>","description":"<detail>","steps_to_reproduce":"<steps>","expected":"<expected>","actual":"<actual>","root_cause":"<cause>","suggested_fix":"<fix>","status":"open|in-progress|fixed|verified|wont-fix","test_level":"unit|integration|e2e|performance|security"}
   ```

4. **Test Naming**: `Test<Function>_<Scenario>_<Expected>` (e.g., `TestCreateUser_DuplicateEmail_ReturnsConflict`)

5. **Table-Driven Tests REQUIRED**: For any function with >2 test cases, use table-driven tests with `t.Run` subtests.

6. **Test Independence**: Every test must be independent — no shared mutable state between tests. Every integration test must clean up its own data (`t.Cleanup` / `defer` teardown).

7. **Race Detection**: All tests MUST pass with `-race` flag enabled.

8. **Multi-Tenant Isolation**: Must be explicitly tested in every service. Tenant A data must never be accessible with Tenant B context.

9. **Performance Thresholds**: Performance tests must define pass/fail thresholds (SLO-based), not just measure.

10. **Flaky Tests Are BUGS**: Quarantine immediately. Do not merge flaky tests. Fix within 24h equivalent.

11. **Build Tags**: Integration tests use `//go:build integration`, E2E tests use `//go:build e2e`, security tests use `//go:build security`, contract tests use `//go:build contract`, observability tests use `//go:build observability`.

12. **Coverage Targets**: ≥85% branch coverage per package (WARN below 85%, BLOCK below 70%). ≥70% mutation score on critical business logic.

### Testing Ownership Matrix

**NOTE**: test-planner runs in Implementation Phase Wave 0, NOT in this phase. Its outputs are read from `docs/implementation/test-plan/`.

| Domain | Owner | Consulted | Notes |
|---|---|---|---|
| Unit test gap-filling (85%+ coverage) | unit-test-agent | test-data-agent | Enhances TDD tests from implementation |
| Cross-service integration tests | integration-test-agent | test-data-agent | Testcontainers, tenant isolation verification |
| E2E tests | e2e-test-agent | test-data-agent | Multi-service user journeys |
| Performance tests | performance-test-agent | testing-lead | k6 scripts, benchmarks |
| Security tests | security-test-agent | testing-lead | DAST, fuzzing, auth bypass |
| Contract tests | contract-test-agent | testing-lead | Pact, event schemas |
| Test data & factories | test-data-agent | ALL test agents | Factory functions, fixtures |
| Mutation testing | mutation-test-agent | unit-test-agent | Critical logic mutation score |
| Observability tests | observability-test-agent | integration-test-agent | OTel traces, metrics, logs, NATS propagation |
| Defect analysis | defect-analyzer | ALL test agents | Failure classification |
| Final test report | testing-lead | ALL | Only writer of TESTING-REPORT.md |

### Testing Wave Model

```
NOTE: test-planner already ran in Implementation Wave 0.
      TDD tests (60-70% coverage) already exist from Implementation Wave 2.
      This phase focuses on cross-cutting concerns and coverage gap-filling.

Wave 1 (Test Infrastructure — parallel):
  ├── test-data-agent          → Factory functions, fixtures, seed data generators
  └── contract-test-agent      → Pact consumer/provider tests, event schema contracts

Wave 2 (Cross-Cutting Test Generation — parallel):
  ├── unit-test-agent          → Fill coverage gaps to reach 85%+ (reads existing TDD tests first)
  ├── integration-test-agent   → Cross-service integration tests (DB, NATS, cache)
  ├── e2e-test-agent           → End-to-end user journey tests
  ├── performance-test-agent   → k6 load scripts, benchmarks, stress test configs
  └── security-test-agent      → ZAP automation, fuzz inputs, auth bypass tests

Wave 3 (Advanced Analysis — parallel):
  ├── mutation-test-agent      → Mutation testing on critical business logic
  ├── observability-test-agent → OTel trace/metric/log instrumentation verification
  └── defect-analyzer          → Analyze failures from Wave 2, classify, suggest fixes

Wave 4 (Guardrails — automated, all parallel):
  unit-test-gate, coverage-gate, integration-test-gate, contract-test-gate,
  performance-gate, security-scan-gate, fuzz-gate, goroutine-leak-gate,
  flaky-detector, tenant-isolation-gate, migration-test-gate,
  mutation-score-gate, traceability-gate, observability-test-gate

Wave 5 (Human Reviews — parallel):
  simulated-qa-manager, simulated-performance-engineer,
  simulated-security-tester, simulated-uat-stakeholder, simulated-sdet-lead

Wave 6 (Resolution — MANDATORY post-iteration review per CLAUDE.md Rule #13):
  6.1: testing-lead routes review findings to fix agents
  6.2: Fix agents apply targeted changes
  6.3: Re-run ALL guardrails
  6.4: Re-run ALL Wave 5 review agents against updated artifacts (NON-NEGOTIABLE)
  6.5: If new blockers found AND iteration < max → loop back to 6.1
  6.6: If no blockers → write TESTING-REPORT.md
  6.7: If iteration >= max → log unresolved items, write report
```

### Testing Skills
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
| `/grafana-observability-stack` | Grafana stack patterns for test environment | observability-test-agent |

### Testing Directory Reference
```
docs/testing/context/                    — SHARED: Agent context summaries
docs/testing/decisions/                  — SHARED: Decision log (append-only)
docs/testing/test-plan/                  — Test strategy, traceability, risk assessment
docs/testing/test-cases/                 — Test case specs per level (unit/integration/e2e/perf/security/contract)
docs/testing/test-data/                  — Factory specs, fixture definitions, seed data
docs/testing/test-results/               — Coverage, performance baselines, mutation reports, security reports
docs/testing/defects/                    — Defect log and analysis
docs/testing/reviews/                    — Human review outputs and guardrail report
docs/testing/TESTING-REPORT.md           — Final synthesis (testing-lead only)
src/tests/                               — Shared test infrastructure code
scripts/guardrails/testing/              — Testing phase guardrail scripts
```
