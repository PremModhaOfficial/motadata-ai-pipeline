# Software Implementation Phase

> This document is the authoritative reference for all agents in the Implementation phase.
> Core rules (#1-#14) are in [CLAUDE.md](../CLAUDE.md). This file contains phase-specific additions.
>
> **Rule #14 (Implementation Completeness)**: The implementation phase iterates until code is FUNCTIONALLY COMPLETE — not just compilable. Stub methods, unwired handlers, mock-only tests, and zero adapter implementations are NOT acceptable as final output. See CLAUDE.md Rule #14 for exit criteria.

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
- `docs/requirements/platform-foundation/` — User stories (CRITICAL for spec-driven development)

### Phase Output
- `src/` — Compilable, tested Go source code
- `docs/implementation/` — Reports, reviews, coverage data, story specs

### Phase Rules (ALL implementation agents MUST follow)

All rules from the Architecture phase (#1–#12) apply equally to implementation agents, with these phase-specific additions:

1. **Decision Logging**: Same JSON schema as other phases. Append to `docs/implementation/decisions/decision-log.jsonl`. Phase field values: `sdk-impl`, `service-impl`, `story-impl`, `test-impl`, `refactoring`, `build-config`, `review`.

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

10. **Story Traceability (MANDATORY)**: Every implementation file MUST include `// [traces-to: US-FND-XX.X.XX]` linking to the user story it implements. Every test function MUST include `// [traces-to: US-FND-XX.X.XX/TS-XX]` linking to the specific test scenario. The `story-coverage-check` guardrail enforces this.

11. **Spec-Driven Unit of Work**: The unit of implementation is a **user story**, not a service. Services are scaffolded once, then built incrementally story-by-story. Each story adds only the behavior defined in its acceptance criteria.

12. **Cross-Service Contracts Before Code**: For stories that touch multiple services, NATS message contracts MUST be defined (in `cross-service-contracts.json`) BEFORE implementation begins. No story implementation may start without its contracts.

13. **Full-Stack Story Implementation (NON-NEGOTIABLE per CLAUDE.md Rule #14)**: Implementing a story means ALL layers are complete — not just the application service layer with mocks. For each story:
    - **Domain layer**: Real validation rules, real factory functions, real state transitions. Tested with unit tests.
    - **Application layer**: Real orchestration calling port interfaces. Tested with mock-port unit tests.
    - **PostgreSQL adapter**: Real parameterized SQL queries, real transaction handling, real connection routing via TenantRouter. Tested with at minimum mock-row tests, ideally testcontainers integration tests for critical paths.
    - **NATS adapter**: Real message parsing, real subscription registration (QueueSubscribe with queue group), real ACK/NAK, real event publishing. Tested with mock NATS client or embedded NATS server.
    - **cmd/main.go wiring**: All handlers registered, all subscriptions active, graceful shutdown works.
    - A story is NOT done if any method in its call chain returns `ErrNotImplemented`.

14. **Integration Test Requirement for Critical Paths**: The following flows MUST have integration tests using testcontainers (PostgreSQL + embedded NATS):
    - User creation → DB insert → user.created event published
    - Authentication → DB query → session creation → token returned
    - Permission resolution → role query → group query → permission union
    - Tenant provisioning → DB creation → migrations → seed data
    These tests verify the full chain works, not just individual layers.

### Implementation Ownership Matrix

| Domain | Owner | Consulted | Notes |
|---|---|---|---|
| Story-level work breakdown & dependency graph | implementation-planner | implementation-lead | Story ordering, batching, cross-service contracts |
| Per-story test contracts | test-planner | implementation-planner, test-spec-generator | Story AC → test mapping |
| Story spec extraction | story-spec-extractor | implementation-planner, test-planner | Story → implementation spec |
| Feature-level validation | feature-guardian | implementation-lead, code-generator | Cross-story coherence |
| SDK library code (`src/pkg/`) | sdk-implementor | code-generator | Foundation for all services |
| Service scaffold + story implementation (`src/services/`) | code-generator | sdk-implementor, test-spec-generator | Scaffold once, then per-story GREEN |
| Story-level TDD test specifications (RED phase) | test-spec-generator | test-planner, code-generator | Failing tests per story's AC |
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
  implementation-planner (story dependency graph, story-service map, story batches,
                          cross-service contracts, service scaffolds, feature tracking)
  test-planner (per-story TDD test contracts from acceptance criteria,
                per-feature test contracts for feature-guardian)

Wave 1 (Foundations — parallel):
  sdk-implementor, migration-generator, build-config-generator, deployment-generator

Wave 1.5 (SDK Verification Gate):
  implementation-lead runs: go test ./pkg/... -v -count=1 -race

Wave 2A (Service Scaffolds — parallel across services):
  code-generator (SCAFFOLD mode) → lightweight scaffold per service
    - All types, interfaces, constructors for ALL stories targeting the service
    - Method stubs (errNotImplemented) — NO business logic
    - Must compile: go build ./services/<service>/...

Wave 2B (Story-by-Story FULL Implementation — ordered by story dependency, parallel within batches):
  For each story batch (ordered by dependency graph):
    For each story in batch (parallel):
      1. story-spec-extractor → extract implementation spec from user story
      2. test-spec-generator (RED) → failing tests from story AC + test scenarios
         Tests MUST cover ALL THREE layers:
         a. Domain unit tests — validation rules, factory functions, state transitions
         b. Application service tests — orchestration logic with mocked ports
         c. Adapter tests — NATS handler message parsing, PostgreSQL repo SQL execution
            (use testcontainers for integration tests on critical paths)
      3. code-generator (GREEN) → implement ALL layers for this story:
         a. Domain models — real validation, real business rules
         b. Application service — real orchestration, real error handling
         c. PostgreSQL adapter — real SQL queries (parameterized), real transactions
         d. NATS handler — real message parsing, real subscription registration, real ACK/NAK
         e. NATS publisher — real event publishing via outbox (if applicable)
      4. implementation-lead (VERIFY) → go test (story tests + regression check)
         Verification MUST confirm: zero ErrNotImplemented in story's files
      5. if FAIL → code-generator fixes (max 3 retries), else → flag BLOCKED & continue

    At feature boundaries (all stories in a feature complete):
      feature-guardian → validate feature-level behavior, cross-story coherence
      feature-guardian MUST verify:
        - All NATS handlers for the feature are registered as subscribers
        - All PostgreSQL repos execute real queries (not stubs)
        - Cross-story event chains work (e.g., user.created → welcome email)

  After all batches:
    Service completeness check (MANDATORY per Rule #14):
      - grep -r "ErrNotImplemented" src/services/ → MUST be empty
      - grep -r "TODO" src/services/ → MUST be empty (or tracked with story ID)
      - Every handler.go calls QueueSubscribe
      - Every repository method executes SQL
      - go test ./... with -race passes
      - Coverage per package meets test-planner targets

Wave 3 (Quality — parallel):
  code-reviewer, refactoring-agent, documentation-agent

Wave 4 (Guardrails — automated, all parallel):
  import-path-check, gosum-check, compile-check, lint-check, test-check,
  coverage-check, security-scan, secret-scan, license-check, migration-check,
  migration-collision-check, docker-build-check, nats-streams-check, dev-mode-check,
  no-core-nats-check, stream-per-service-check, otel-check, story-coverage-check

Wave 5 (Human Reviews — parallel):
  simulated-senior-engineer, simulated-security-reviewer,
  simulated-qa-engineer, simulated-devops-reviewer

Wave 6 (Resolution — UNBOUNDED iterations per CLAUDE.md Rule #14):
  6.1: implementation-lead checks Rule #14 exit criteria:
       a. Zero ErrNotImplemented in src/services/
       b. All adapters have real SQL/NATS implementations
       c. All NATS handlers registered as subscribers
       d. Coverage meets test-planner targets
       e. All HIGH+ review findings fixed
       f. go build + go test -race pass
  6.2: If ANY exit criterion fails → route to fix agents (code-generator, sdk-implementor, refactoring-agent)
  6.3: Fix agents implement real code (not stubs, not "tracked items")
  6.4: Re-run ALL guardrails (compile, test, lint, coverage, security, story-coverage)
  6.5: Re-run ALL Wave 5 review agents (NON-NEGOTIABLE per Rule #13)
  6.6: Loop back to 6.1 — NO fixed iteration cap
  6.7: Safety valve: same finding stuck after 5 attempts → escalate. Findings not decreasing for 3 iterations → HALT with RCA.
  6.8: When ALL exit criteria pass AND all reviewers APPROVE → write IMPLEMENTATION-REPORT.md

  NOTE: Unelaboated stories (no AC file) remain BLOCKED — they do NOT fail exit criteria.
        But ALL elaborated stories must be fully implemented (not stubbed) for sign-off.
  NOTE: "Fully implemented" means adapter code executes real SQL and NATS operations,
        not just application-layer logic against mocks.
```

### Implementation Skills
| Skill | Purpose | Primary Users |
|---|---|---|
| `/spec-driven-development` | Story-level TDD, story spec extraction, feature validation, cross-service contracts, incremental service building | implementation-planner, implementation-lead, story-spec-extractor, test-spec-generator, code-generator, feature-guardian |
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
src/services/<service-name>/            — Microservice source code (scaffold + story implementations)
docs/implementation/plan/               — implementation-planner outputs
  story-service-map.json                — Story-to-service mapping with cross-service flags
  story-dependency-graph.md             — Visual story dependency graph
  story-batches.json                    — Story execution order (batches)
  cross-service-contracts.json          — NATS contracts for cross-service stories
  service-scaffolds.json                — Per-service scaffold scope
  feature-tracking.json                 — Feature completion tracking for feature-guardian
  risk-assessment.md                    — Per-story risk scores
docs/implementation/test-plan/          — test-planner outputs
  master-test-plan.md                   — Complete test plan
  traceability-matrix.md                — Story AC → test mapping
  per-story/<story-id>.md              — TDD test contract per story
  per-feature/<feature-id>.md          — Feature-level test contract
docs/implementation/specs/              — story-spec-extractor outputs
  <story-id>.json                       — Implementation spec per story
docs/implementation/reviews/            — Review outputs
  feature-<feature-id>.md              — Feature guardian validation reports
docs/implementation/context/            — SHARED: Agent context summaries
docs/implementation/decisions/          — SHARED: Decision log (append-only)
docs/implementation/coverage/           — Test coverage reports
docs/implementation/IMPLEMENTATION-REPORT.md — Final synthesis document
scripts/guardrails/implementation/      — Implementation phase guardrail scripts
  story-coverage-check.sh              — Story traceability verification
scripts/docker/                         — Docker support scripts (NATS seed, migration runner)
docker-compose.yml                      — Local development stack (generated by deployment-generator)
```
