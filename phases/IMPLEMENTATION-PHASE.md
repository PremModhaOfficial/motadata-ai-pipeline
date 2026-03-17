# Software Implementation Phase

> This document is the authoritative reference for all agents in the Implementation phase.
> Core rules (#1-#12) are in [CLAUDE.md](../CLAUDE.md). This file contains phase-specific additions.

## Software Implementation Phase

### Phase Input
All files in `docs/detailed-design/` serve as input for this phase. Agents MUST read the detailed design outputs before generating code.

Critical input files:
- `docs/detailed-design/DETAILED-DESIGN.md` — Final detailed design document
- `docs/detailed-design/components/` — Go package structure, structs, interfaces per service
- `docs/detailed-design/interfaces/` — DTOs, validation rules, error types, middleware
- `docs/detailed-design/data-models/` — Detailed PostgreSQL schemas, migrations, queries
- `docs/detailed-design/algorithms/` — Workflow engines, scheduling, routing algorithms
- `docs/detailed-design/concurrency/` — Worker pools, NATS consumers, race analysis
- `docs/detailed-design/sdk/` — Internal SDK library designs
- `docs/detailed-design/coding-guidelines/` — Project coding standards

### Phase Output
- `src/` — Compilable, tested Go source code
- `docs/implementation/` — Reports, reviews, coverage data

### Phase Rules (ALL implementation agents MUST follow)

All rules from the Architecture phase (#1–#12) apply equally to implementation agents, with these phase-specific additions:

1. **Decision Logging**: Same JSON schema as other phases. Append to `docs/implementation/decisions/decision-log.jsonl`. Phase field values: `sdk-impl`, `service-impl`, `test-impl`, `refactoring`, `build-config`, `review`.

2. **Context Sharing**: Read `docs/implementation/context/` before starting. Write `docs/implementation/context/<agent-name>-summary.md` when done.

3. **Code Must Compile**: `go build ./...` must pass before any task is marked complete.

4. **Code Must Be Tested**: Every exported function must have at least one test. Target ≥80% coverage per package.

5. **Code Must Be Linted**: `golangci-lint run` must pass with zero errors.

6. **All Code Follows Coding Guidelines**: Adhere to `docs/detailed-design/coding-guidelines/` for naming, error handling, logging, and patterns.

7. **SDK Before Services**: SDK packages (`src/pkg/`) are implemented before services (`src/services/`). Services import SDK packages.

8. **Go-Specific Requirements**:
   - Every Go file must have a header comment: `// Package <name> <description>`
   - Every data-bearing struct must include TenantID
   - Every method doing I/O must take `context.Context` as first parameter
   - Every error must be wrapped with `fmt.Errorf("<context>: %w", err)` or project error type
   - No `init()` functions, no global mutable state, no `panic()` in library code

9. **Guardrail Compliance**: Scripts in `scripts/guardrails/implementation/` MUST all pass before the phase is marked complete.

### Implementation Ownership Matrix

| Domain | Owner | Consulted | Notes |
|---|---|---|---|
| Work breakdown & task decomposition | implementation-planner | implementation-lead | Dependency graph, parallel groups |
| Test plan & TDD test contracts | test-planner | implementation-planner, test-spec-generator | Per-service test specs for TDD |
| SDK library code (`src/pkg/`) | sdk-implementor | code-generator | Foundation for all services |
| Service skeleton + implementation (`src/services/`) | code-generator | sdk-implementor, test-spec-generator | Two-phase: skeleton then GREEN |
| TDD test specifications (RED phase) | test-spec-generator | test-planner, code-generator | Failing tests that define behavior |
| TDD verification (`go test` execution) | implementation-lead | code-generator, test-spec-generator | Runs tests, manages fix loop |
| DB migration files | migration-generator | code-generator | From detailed schemas |
| Build config (Dockerfiles, CI, lint) | build-config-generator | code-generator | Cross-service infra |
| Code quality reviews | code-reviewer | ALL | Read-only review |
| Refactoring execution | refactoring-agent | code-reviewer, code-generator | Post-review fixes, `src/services/` only (NOT `src/pkg/`) |
| Documentation (godoc, READMEs, runbooks) | documentation-agent | code-generator, sdk-implementor | Adds comments only, never modifies code logic |
| Deployment config (docker-compose, NATS seeds, migration runner) | deployment-generator | build-config-generator | Local dev stack, stream provisioning |
| Final implementation report | implementation-lead | ALL | Only writer of IMPLEMENTATION-REPORT.md |

### Implementation Wave Model

```
Wave 0 (Planning — parallel):
  implementation-planner (work breakdown, dependency graph, parallel groups)
  test-planner (master test plan, per-service TDD test contracts)

Wave 1 (Foundations — parallel):
  sdk-implementor, migration-generator, build-config-generator, deployment-generator

Wave 1.5 (SDK Verification Gate):
  implementation-lead runs: go test ./pkg/... -v -count=1 -race

Wave 2 (Per-Service TDD — parallel across groups, sequential within TDD cycle):
  For each service (grouped by dependency):
    A. code-generator (SKELETON) → compiles but stubs return nil/error
    B. test-spec-generator (RED)  → compilable tests that FAIL against stubs
    C. code-generator (GREEN)     → real implementations to PASS tests
    D. implementation-lead (VERIFY) → go test ./services/<svc>/... -race
    E. if FAIL → code-generator fixes (max 2 retries), else → flag BLOCKED & continue

Wave 3 (Quality — parallel):
  code-reviewer, refactoring-agent, documentation-agent

Wave 4 (Guardrails — automated, all parallel):
  import-path-check, gosum-check, compile-check, lint-check, test-check,
  coverage-check, security-scan, secret-scan, license-check, migration-check,
  migration-collision-check, docker-build-check, nats-streams-check, dev-mode-check,
  no-core-nats-check, stream-per-service-check, otel-check

Wave 5 (Human Reviews — parallel):
  simulated-senior-engineer, simulated-security-reviewer,
  simulated-qa-engineer, simulated-devops-reviewer

Wave 6 (Resolution):
  implementation-lead resolves failures, re-runs guardrails, writes report
  NOTE: If blocked_services is non-empty, report is marked NOT READY FOR SIGN-OFF
```

### Implementation Skills
| Skill | Purpose | Primary Users |
|---|---|---|
| `/tdd-patterns` | TDD cycle, skeleton→RED→GREEN→VERIFY, fix loop, assertion-first | test-spec-generator, code-generator, implementation-lead |
| `/go-service-scaffold` | Go microservice boilerplate, DI wiring, graceful shutdown | code-generator, sdk-implementor |
| `/nats-patterns` | NATS JetStream pub/sub with queue groups, request-reply via reply topics, per-service streams, auto-stream creation, tenant subjects | sdk-implementor, code-generator |
| `/nats-jetstream-impl` | Concrete Go implementation patterns for JetStream-only communication: reply router, stream bootstrapping, queue group subscribers, no core NATS | sdk-implementor, code-generator, test-spec-generator |
| `/testing-patterns` | Table-driven tests, testcontainers, mocks, httptest | test-spec-generator, simulated-qa-engineer |
| `/error-handling` | Error wrapping, AppError, sentinel errors, error catalog | sdk-implementor, code-generator |
| `/postgres-patterns` | Repository pattern, tenant-aware connections, transactions, migrations | code-generator, migration-generator |
| `/auth-middleware` | Cognito JWT, JWKS caching, OPA integration, tenant extraction | sdk-implementor, code-generator |
| `/go-module-paths` | Go module import path derivation from go.mod | code-generator, sdk-implementor, build-config-generator |
| `/dev-mode-patterns` | Dev-mode fallbacks for Cognito, encryption, SMTP, OTel | code-generator, deployment-generator |
| `/cross-service-migration-coordination` | Table name collisions, per-service migration tracking | migration-generator, deployment-generator |
| `/otel-instrumentation` | OTel SDK patterns: TracerProvider, MeterProvider, NATS trace propagation, tenant-scoped metrics | sdk-implementor, code-generator |
| `/grafana-observability-stack` | OTel Collector config, Grafana stack docker-compose, dashboard templates | deployment-generator |

### Implementation Directory Reference
```
src/pkg/                                — SDK libraries (shared across services)
src/services/<service-name>/            — Microservice source code (+ TDD test files)
docs/implementation/plan/               — implementation-planner outputs (work breakdown, parallel groups)
docs/implementation/test-plan/          — test-planner outputs (master plan, per-service TDD contracts)
docs/implementation/test-plan/per-service/ — Per-service TDD test contracts
docs/implementation/context/            — SHARED: Agent context summaries
docs/implementation/decisions/          — SHARED: Decision log (append-only)
docs/implementation/reviews/            — Review outputs (code review, human reviews, guardrails)
docs/implementation/coverage/           — Test coverage reports
docs/implementation/IMPLEMENTATION-REPORT.md — Final synthesis document
scripts/guardrails/implementation/      — Implementation phase guardrail scripts
scripts/docker/                         — Docker support scripts (NATS seed, migration runner)
docker-compose.yml                      — Local development stack (generated by deployment-generator)
```
