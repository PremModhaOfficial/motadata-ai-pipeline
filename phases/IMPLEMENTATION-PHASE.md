# Unified Implementation Phase

> This document is the authoritative reference for all agents in the Implementation phase.
> Core rules (#1-#16) are in [CLAUDE.md](../CLAUDE.md). This file contains phase-specific additions.
>
> **Rule #14 (Implementation Completeness)**: The implementation phase iterates until code is FUNCTIONALLY COMPLETE — not just compilable. Stub methods, unwired handlers, mock-only tests, and zero adapter implementations are NOT acceptable as final output. See CLAUDE.md Rule #14 for exit criteria.

## Unified Implementation Phase

This phase produces **full-stack, per-story implementations** for both backend (Go) and frontend (React/TypeScript) using spec-driven TDD. Each user story drives a full-stack TDD cycle: backend Go code + frontend React components, tested together.

### Implementation Philosophy: Full-Stack Story TDD

The unit of implementation is the **user story** — each story gets both its backend and frontend implemented together:

1. **Full-stack per story**: Each story's TDD cycle produces backend Go code AND frontend React code
2. **Story-spec-extractor produces unified specs**: One spec per story covering backend domain ops, API endpoints, NATS events, AND frontend components, forms, routing, i18n
3. **Parallel RED phase**: Go test specs and Vitest/RTL test specs are generated simultaneously
4. **Parallel GREEN phase**: Backend code-generator and frontend component/page/form-generators work simultaneously
5. **Unified verification**: Both `go test` and `vitest` must pass for the story to be marked GREEN
6. **Feature-level coherence**: feature-guardian validates both backend and frontend behavior across all stories in a feature

### Parallelization Model

The implementation-lead uses `Agent`, `SendMessage`, `TaskCreate`, `TaskUpdate`, `TeamCreate` tools to achieve real parallelism:

- **Wave-level parallelism**: All agents within a wave spawned concurrently using multiple Agent tool calls
- **Cross-stack parallelism**: Backend foundations (Wave 1) and frontend foundations (Wave 1F) run simultaneously. Backend scaffolds (Wave 2A) and frontend scaffolds (Wave 2AF) run simultaneously.
- **Story-level parallelism**: Within each story batch, ALL story TDD cycles run concurrently
- **Per-story RED parallelism**: Go test-spec-generator and Vitest frontend-test-spec-generator run simultaneously
- **Per-story GREEN parallelism**: Backend code-generator and frontend component/page/form-generators run simultaneously
- **Per-story validation gate**: After each story's GREEN phase, compile + tests + guardrails + lightweight review run before story is marked complete

### Output Isolation Rule (CRITICAL for parallel execution)
Stories within a batch are dependency-independent and produce ADDITIVE outputs:
- Scaffold creates ALL types/interfaces/stubs for ALL stories targeting a service/feature
- Each story only FILLS its own stubs — never modifies another story's implementations
- Stories write to real file paths but only ADD new methods/handlers/components — never modify existing ones from other stories
- If a story extends an entity from a prior batch, it ADDS new fields/methods — never rewrites existing ones

### Per-Story Validation Gate (MANDATORY after each story's GREEN phase)
After GREEN agents complete for a story, ALL checks must pass:

**Backend validation:**
1. `go build ./services/<service>/...` — must compile
2. `go test ./services/<service>/... -v -count=1 -race` — story tests + regression check
3. Story-scoped guardrails: no ErrNotImplemented in story's methods, traceability present, no core NATS, error wrapping with %w, context.Context first param, TenantID in data structs

**Frontend validation:**
1. `npx tsc --noEmit` — must compile
2. `npx vitest run --reporter=verbose` — story tests + regression check
3. Story-scoped guardrails: no placeholder-only components, traceability present, no hardcoded strings, valid library imports
4. **Stub detection (BLOCKER)**: For each page file in the story, verify it has >30 lines AND contains at least one of: `useForm`, `useQuery`, `useMutation`, `useDuckDB`, `onClick`, `onSubmit`, `onChange`. A page that only renders static text or a PLACEHOLDER comment is NOT a real implementation — route back to GREEN agent. This prevents the Wave 2AF scaffold from being accepted as Wave 2B output.
5. **API path check**: All `fetch`/`apiClient` calls in service files must use `/v1/` prefix (not `/api/v1/`). Verify paths match `routes.go` entries (method + path).

**Lightweight automated review:**
- Backend: function length < 50 lines, no panic() in library code
- Frontend: component files < 400 lines, page files < 200 lines, forwardRef + displayName present
- Frontend: no auth tokens/credentials in Redux state (check for `tokens` or `password` in slice initial state)

If ANY check fails → route to responsible GREEN agent (max 3 retries). If all pass → story marked complete.

### Phase Input

All files in `docs/detailed-design/` serve as input for this phase. Agents MUST read the detailed design outputs before generating code.

Critical input files:
- `docs/detailed-design/DETAILED-DESIGN.md` — Final detailed design document
- `docs/detailed-design/components/` — Go package structure, structs, interfaces per story
- `docs/detailed-design/interfaces/` — DTOs, validation rules, error types per story
- `docs/detailed-design/data-models/` — Detailed PostgreSQL schemas, migrations per story
- `docs/detailed-design/algorithms/` — Workflow engines, scheduling, routing algorithms per story
- `docs/detailed-design/concurrency/` — Worker pools, NATS consumers, race analysis
- `docs/detailed-design/sdk/` — Internal SDK library designs
- `docs/detailed-design/coding-guidelines/` — Project coding standards
- `docs/detailed-design/frontend/ui-architecture/` — Component hierarchy, routing, state strategy
- `docs/detailed-design/frontend/theme/` — Theme tokens, dark/light mode config
- `docs/detailed-design/frontend/state/` — Redux slices, DuckDB schemas, SyncManager config
- `docs/detailed-design/frontend/api-hooks/` — TypeScript types + TanStack Query hooks
- `docs/detailed-design/frontend/i18n/` — Translation infrastructure
- `docs/detailed-design/frontend/build-config/` — Frontend build configuration
- `docs/detailed-design/frontend/per-story/` — Per-story frontend design specs
- `docs/detailed-design/specs/` — Full-stack story design specs
- `docs/requirements/platform-foundation/` — User stories (CRITICAL for spec-driven development)

### Phase Output

**Backend code:**
- `src/pkg/` — SDK libraries (shared across services)
- `src/gateway/` — API Gateway (HTTP→NATS proxy, PROTECTED — not generated per story)
- `src/services/` — Business microservices (scaffold + story implementations)

**Frontend code:**
- `src/frontend/` — React source code (components, pages, hooks, services, store, i18n)
- `e2e/` — Playwright E2E tests

**Reports:**
- `docs/implementation/` — Reports, reviews, coverage data, story specs
- `docs/implementation/IMPLEMENTATION-REPORT.md` — Final synthesis document

### Phase Rules (ALL implementation agents MUST follow)

All rules from CLAUDE.md (#1–#16) apply equally to implementation agents, with these phase-specific additions:

1. **Decision Logging**: Same JSON schema as other phases. Append to `docs/implementation/decisions/decision-log.jsonl`. Phase field values: `sdk-impl`, `service-impl`, `story-impl`, `test-impl`, `frontend-impl`, `frontend-test`, `refactoring`, `build-config`, `review`.

2. **Context Sharing**: Read `docs/implementation/context/` before starting. Write `docs/implementation/context/<agent-name>-summary.md` when done.

3. **Code Must Compile**: Backend: `go build ./...` must pass. Frontend: `npx tsc --noEmit` must pass. Both checked before any task is marked complete.

4. **Code Must Be Tested**: Backend: Every exported function must have at least one test. Target ≥80% coverage per package. Frontend: Target ≥85% branch coverage per feature.

5. **Code Must Be Linted**: Backend: `golangci-lint run` with zero errors. Frontend: `npx eslint` with zero errors.

6. **All Code Follows Design Outputs**: Adhere to `docs/detailed-design/coding-guidelines/` for Go naming, error handling, logging, and patterns. Adhere to `docs/detailed-design/frontend/` for component conventions, state management, and styling.

7. **SDK Before Services, Foundation Before Stories**: Backend SDK packages (`src/pkg/`) and frontend foundation (`src/frontend/app/`, `src/frontend/services/`, `src/frontend/store/`) are implemented before story-level code.

8. **Go-Specific Requirements**:
   - Every Go file must have a header comment: `// Package <name> <description>`
   - Every data-bearing struct must include TenantID
   - Every method doing I/O must take `context.Context` as first parameter
   - Every error must be wrapped with `fmt.Errorf("<context>: %w", err)` or project error type
   - No `init()` functions, no global mutable state, no `panic()` in library code

9. **Frontend-Specific Requirements**:
   - Library First: Use `motadata-react-library` components wherever possible
   - All components use `forwardRef` + `displayName`
   - All styling via Tailwind `mdt-` prefix + CVA + `cn()`
   - WCAG 2.1 AA accessibility on every component
   - No hardcoded user-facing strings — all text through i18n (English + Hindi)
   - Dark/light mode on every component
   - Data Layer Discipline: DuckDB for listings, TanStack Query for CRUD, Redux for UI only
   - File Size Limits: Components max 400 lines, pages max 200 lines, Redux slices max 300 lines
   - Performance: `React.lazy()` + `Suspense` on every route, 300ms debounce on search/filter
   - Missing Component Logging: Log to `docs/implementation/missing-components-log.md`
   - SonarQube Compliance: Max cognitive complexity 15 per function, max 50 lines per function, no code duplication >3 lines. Use `/sonarqube-compliance` skill. `frontend-build-config` generates `sonar-project.properties`

10. **Guardrail Compliance**: Scripts in `scripts/guardrails/implementation/` MUST all pass before the phase is marked complete.

11. **Story Traceability (MANDATORY)**: Every implementation file (Go and React) MUST include `// [traces-to: US-FND-XX.X.XX]` linking to the user story it implements. Every test function MUST include `// [traces-to: US-FND-XX.X.XX/TS-XX]` linking to the specific test scenario. The `story-coverage-check` guardrail enforces this for both backend and frontend.

12. **Spec-Driven Unit of Work**: The unit of implementation is a **user story**, not a service or feature. Services and frontend features are scaffolded once, then built incrementally story-by-story. Each story adds only the behavior defined in its acceptance criteria — backend AND frontend together.

13. **Cross-Service Contracts Before Code**: For stories that touch multiple services, NATS message contracts MUST be defined (in `cross-service-contracts.json`) BEFORE implementation begins. No story implementation may start without its contracts.

14. **Full-Stack Story Implementation (NON-NEGOTIABLE per CLAUDE.md Rule #14)**: Implementing a story means ALL layers are complete — backend and frontend. For each story:

    **Backend layers:**
    - **Domain layer**: Real validation rules, real factory functions, real state transitions. Tested with unit tests.
    - **Application layer**: Real orchestration calling port interfaces. Tested with mock-port unit tests.
    - **PostgreSQL adapter**: Real parameterized SQL queries, real transaction handling, real connection routing via TenantRouter. Tested with at minimum mock-row tests, ideally testcontainers integration tests for critical paths.
    - **NATS adapter**: Real message parsing, real subscription registration (QueueSubscribe with queue group), real ACK/NAK, real event publishing. Tested with mock NATS client or embedded NATS server.
    - **cmd/main.go wiring**: All handlers registered, all subscriptions active, graceful shutdown works.

    **Frontend layers:**
    - **Components**: Real rendering, real props handling, real event handlers. Tested with Vitest + RTL.
    - **Pages**: Real routing, real layout composition, real data fetching integration. Tested with Vitest + RTL.
    - **Forms**: Real React Hook Form + Zod validation, real submission handling. Tested with Vitest + RTL.
    - **State**: Real Redux actions/selectors (UI state), real TanStack Query hooks (server state), real DuckDB queries (listings).
    - **i18n**: Real translation keys for English + Hindi.

    A story is NOT done if any backend method returns `ErrNotImplemented` OR any frontend component renders only placeholder content.

15. **API Gateway Proxy is PROTECTED**: The api-gateway contains a generic HTTP→NATS proxy (`proxy.go`, `router.go`, `routes.go`). The code-generator MUST NOT overwrite these files. To add new API endpoints, the code-generator appends `Route` entries to `routes.go` only. See CLAUDE.md "API Gateway Proxy" section for details.

16. **Integration Test Requirement for Critical Paths**: The following flows MUST have integration tests:
    - Backend: testcontainers (PostgreSQL + embedded NATS) for user creation, auth, permission resolution, tenant provisioning
    - Frontend: Vitest + RTL with mocked API for form submission, error handling, routing guards

### Implementation Ownership Matrix

#### Backend Implementation Ownership

| Domain | Owner | Consulted | Notes |
|---|---|---|---|
| SDK library code (`src/pkg/`) | sdk-implementor | code-generator | Foundation for all services |
| Service scaffold + story implementation (`src/services/`) | code-generator | sdk-implementor, test-spec-generator | Scaffold once, then per-story GREEN |
| Story-level Go TDD test specs (RED phase) | test-spec-generator | test-planner, code-generator | Failing Go tests per story's AC |
| DB migration files | migration-generator | code-generator | From detailed schemas |
| Build config (Dockerfiles, CI, lint) | build-config-generator | code-generator | Cross-service infra |
| Code quality reviews | code-reviewer | ALL | Read-only review |
| Refactoring execution | refactoring-agent | code-reviewer, code-generator | Post-review fixes, `src/services/` only |
| Documentation (godoc, READMEs, runbooks) | documentation-agent | code-generator, sdk-implementor | Adds comments only |
| Deployment config (docker-compose, NATS seeds, migration runner) | deployment-generator | build-config-generator | Local dev stack |

#### Frontend Implementation Ownership

| Domain | Owner | Consulted | Notes |
|---|---|---|---|
| Frontend project initialization | frontend-scaffolder | frontend-build-config | One-time setup, skips if exists |
| Page-level React components (SCAFFOLD + STORY GREEN) | page-generator | component-generator | Scaffold once, then per-story GREEN |
| Project-level components (SCAFFOLD + STORY GREEN) | component-generator | page-generator | Scaffold once, then per-story GREEN |
| Form schemas and validation (SCAFFOLD + STORY GREEN) | form-generator | page-generator | Zod in scaffold, per-story RHF wiring |
| WebSocket implementation | websocket-handler | state-architect | Real-time features (conditional) |
| Story-level frontend TDD test specs (RED phase) | frontend-test-spec-generator | frontend-test-planner, component-generator | Failing Vitest/RTL tests per story's AC |
| Frontend code quality review | frontend-code-reviewer | ALL | Read-only review |
| Accessibility audit | a11y-auditor | frontend-code-reviewer | Read-only audit |
| Frontend build config | frontend-build-config | frontend-code-reviewer | ESLint, Prettier, TS, CI, Docker, nginx |

#### Cross-Cutting Ownership

| Domain | Owner | Consulted | Notes |
|---|---|---|---|
| Story-level work breakdown & dependency graph | implementation-planner | implementation-lead | Story ordering, batching, full-stack coordination |
| Per-story test contracts (backend + frontend) | test-planner | implementation-planner, test-spec-generator, frontend-test-spec-generator | Story AC → test mapping for both stacks |
| Story spec extraction (full-stack) | story-spec-extractor | implementation-planner, test-planner | Story → full-stack implementation spec |
| Feature-level validation (backend + frontend) | feature-guardian | implementation-lead | Cross-story coherence, both stacks |
| TDD verification (backend `go test` + frontend `vitest`) | implementation-lead | code-generator, test-spec-generator | Runs tests, manages fix loop |
| Final implementation report | implementation-lead | ALL | Only writer of IMPLEMENTATION-REPORT.md |

### Implementation Wave Model

```
Wave 0 (Planning — parallel):
  implementation-planner (story dependency graph, story-service map, story batches,
                          cross-service contracts, service scaffolds, feature tracking,
                          full-stack story coordination — maps stories to backend services
                          AND frontend features)
  test-planner (per-story TDD test contracts from acceptance criteria — BOTH
                Go test contracts AND Vitest/RTL test contracts per story,
                per-feature test contracts for feature-guardian)

Wave 1 (Backend Foundations — parallel):
  sdk-implementor, migration-generator, build-config-generator, deployment-generator

Wave 1F (Frontend Foundations — parallel, runs concurrently with Wave 1):
  frontend-scaffolder (project init if needed — folder structure, entry points, providers)
  frontend-build-config (ESLint, Prettier, TS config, CI, Docker, nginx, guardrails)

  NOTE: Wave 1 and 1F run in PARALLEL.

Wave 1.5 (Foundation Verification Gate):
  implementation-lead runs:
    Backend: go test ./pkg/... -v -count=1 -race
    Frontend: npx tsc --noEmit (type check passes)

Wave 2A (Backend Service Scaffolds — parallel across services):
  code-generator (SCAFFOLD mode) → lightweight scaffold per service
    - All types, interfaces, constructors for ALL stories targeting the service
    - Method stubs (errNotImplemented) — NO business logic
    - Must compile: go build ./services/<service>/...

Wave 2AF (Frontend Feature Scaffolds — parallel across features, concurrent with Wave 2A):
  component-generator + page-generator + form-generator (SCAFFOLD mode)
    - Types/props/interfaces for ALL stories in each feature
    - Placeholder rendering, compiles but no behavior
    - npx tsc --noEmit MUST pass
  websocket-handler (conditional — only if stories require real-time features)

  NOTE: Wave 2A and 2AF run in PARALLEL.

Wave 2A-SYNC (Contract Alignment Gate — after Wave 2A + 2AF, before Wave 2B):
  implementation-lead generates `docs/implementation/plan/api-route-manifest.json` by reading:
    - `src/gateway/internal/adapters/http/routes.go` — every Route entry (method, path, NATS subject)
    - `src/services/*/internal/adapters/nats/*_handler.go` — registered NATS subjects

  The manifest contains the EXACT HTTP method + path + request/response types for every backend endpoint:
  ```json
  {
    "routes": [
      { "method": "POST", "path": "/v1/auth/sign-in", "nats_subject": "tenant.{id}.identity.auth.request.sign-in" },
      { "method": "PATCH", "path": "/v1/users/{userId}", "nats_subject": "tenant.{id}.identity.user.request.update" }
    ]
  }
  ```

  **Frontend agents in Wave 2B MUST read this manifest before generating API service files.**
  If the manifest differs from design-phase api-hooks, the implementation-lead re-runs api-hook-generator
  to regenerate TypeScript hooks matching the actual backend routes.

  **This gate prevents the #1 frontend bug**: API path mismatches (/api/v1/ vs /v1/, PUT vs PATCH).

Wave 2B (Story-by-Story FULL-STACK Implementation — ordered by dependency, parallel within batches):
  For each story batch (ordered by dependency graph):
    For each story in batch (parallel):

      1. story-spec-extractor → extract FULL-STACK implementation spec from user story
         Produces: docs/implementation/specs/<story-id>.json
         Contains: backend (domain ops, SQL, NATS, events) +
                   frontend (components, forms, routing, i18n, a11y)

      2. PARALLEL RED PHASE:
         a. test-spec-generator (backend RED) → failing Go tests from story AC
            Tests MUST cover ALL THREE backend layers:
            - Domain unit tests — validation rules, factory functions, state transitions
            - Application service tests — orchestration logic with mocked ports
            - Adapter tests — NATS handler message parsing, PostgreSQL repo SQL execution
         b. frontend-test-spec-generator (frontend RED) → failing Vitest + RTL tests from story AC
            Tests MUST cover:
            - Component rendering and interaction tests
            - Form validation and submission tests
            - Page routing and data loading tests
            Every test: // [traces-to: <story-id>/<TS-XX>]

      3. PARALLEL GREEN PHASE:
         a. code-generator (backend GREEN) → implement ALL backend layers for this story:
            - Domain models — real validation, real business rules
            - Application service — real orchestration, real error handling
            - PostgreSQL adapter — real SQL queries (parameterized), real transactions
            - NATS handler — real message parsing, real subscription registration, real ACK/NAK
            - NATS publisher — real event publishing via outbox (if applicable)
         b. component-generator + page-generator + form-generator (frontend GREEN) →
            implement ONLY this story's frontend behavior:
            - Components — real rendering, real event handlers
            - Pages — real routing, real data fetching
            - Forms — real validation, real submission
            - i18n — real translation keys (English + Hindi)
            - // [traces-to: <story-id>] in every file

      4. implementation-lead (VERIFY) → BOTH stacks:
         Backend: go test (story tests + regression check)
           Verification MUST confirm: zero ErrNotImplemented in story's files
         Frontend: npx vitest run --reporter=verbose (story tests + regression check)
           Verification MUST confirm: no placeholder-only components in story's files

      5. if FAIL → respective GREEN agents fix (max 3 retries), else → flag BLOCKED & continue

    At feature boundaries (all stories in a feature complete):
      feature-guardian → validate FULL-STACK feature-level behavior:
        Backend checks:
          - All NATS handlers for the feature are registered as subscribers
          - All PostgreSQL repos execute real queries (not stubs)
          - Cross-story event chains work (e.g., user.created → welcome email)
        Frontend checks:
          - Routing completeness (all pages reachable)
          - Form validation consistency across stories
          - i18n coverage (all strings translated)
          - Accessibility compliance (keyboard nav, ARIA)
          - State management coherence (Redux/DuckDB/TanStack Query)
        Verdict: PASS / NEEDS-FIX / BLOCKED

  After all batches:
    Service + frontend completeness check (MANDATORY per Rule #14):
      Backend:
        - grep -r "ErrNotImplemented" src/services/ → MUST be empty
        - grep -r "TODO" src/services/ → MUST be empty (or tracked with story ID)
        - Every handler.go calls QueueSubscribe
        - Every repository method executes SQL
        - go test ./... with -race passes
        - Coverage per package meets test-planner targets
      Frontend:
        - npx tsc --noEmit passes
        - npx vitest run passes (all story tests + regression)
        - No placeholder-only components remain
        - All routes render real content
        - Coverage per feature meets test-planner targets

Wave 3 (Quality — parallel):
  Backend: code-reviewer, refactoring-agent, documentation-agent
  Frontend: frontend-code-reviewer, a11y-auditor

Wave 4 (Guardrails — automated, all parallel):
  Backend guardrails:
    import-path-check, gosum-check, compile-check, lint-check, test-check,
    coverage-check, security-scan, secret-scan, license-check, migration-check,
    migration-collision-check, docker-build-check, nats-streams-check, dev-mode-check,
    no-core-nats-check, stream-per-service-check, otel-check, story-coverage-check

  Frontend guardrails:
    tsc-check, eslint-check, vitest-check, frontend-coverage-check, bundle-check,
    frontend-license-check, frontend-secret-scan, build-verification (vite build → dist/),
    import-check (library import validation), i18n-check (translation key cross-reference),
    frontend-story-coverage-check,
    frontend-api-alignment-check (frontend API paths match backend routes.go),
    frontend-stub-detection-check (no stub/placeholder pages with TODO comments),
    i18n-completeness-check (EN + HI JSON files exist for all namespaces),
    frontend-test-coverage-check (every feature directory has tests),
    sonarqube-check (cognitive complexity ≤15, function length ≤50 lines, no duplication >3 lines),
    behavioral-test-check (every test file must have interaction tests, not just render checks)

  Full-stack enforcement guardrails (Rule #15 — BLOCKING):
    frontend-existence-check (designs exist → code must exist with tests),
    api-contract-alignment-check (handleResponse unwraps envelope, no hardcoded URLs),
    frontend-null-safety-check (no .length/.map on undefined without ?? guard),
    api-envelope-check (no double-unwrap, no raw <a href> for SPA navigation)

  Story-level completion guardrails (Rule #16 — BLOCKING):
    story-completion-check (every story in plan has backend handler + frontend component + test),
    design-impl-traceability-check (every story spec has matching implementation artifacts),
    contract-handler-coverage-check (every NATS subject in contracts has a registered handler),
    requirements-traceability-check (every story in docs/requirements/ has design spec + code evidence)

Wave 5 (Human Reviews — parallel):
  Backend reviewers:
    simulated-senior-engineer, simulated-security-reviewer,
    simulated-qa-engineer, simulated-devops-reviewer

  Frontend reviewers:
    simulated-frontend-lead (React idioms, performance, state, architecture)
    simulated-ux-reviewer (design fidelity, usability, responsive behavior)

Wave 6 (Resolution — UNBOUNDED iterations per CLAUDE.md Rule #14):
  6.1: implementation-lead checks Rule #14 exit criteria:
       Backend:
         a. Zero ErrNotImplemented in src/services/
         b. All adapters have real SQL/NATS implementations
         c. All NATS handlers registered as subscribers
         d. Coverage meets test-planner targets
         e. go build + go test -race pass
       Frontend:
         f. No placeholder-only components remain
         g. npx tsc --noEmit passes
         h. npx vitest run passes
         i. Coverage meets test-planner targets
         j. All routes render real content
       Cross-cutting:
         k. All HIGH+ review findings (backend AND frontend) fixed
  6.2: If ANY exit criterion fails → route to fix agents
       Backend: code-generator, sdk-implementor, refactoring-agent
       Frontend: component-generator, page-generator, form-generator
  6.3: Fix agents implement real code (not stubs, not placeholders)
  6.4: Re-run ALL guardrails (backend + frontend)
  6.5: Re-run ALL Wave 5 review agents (NON-NEGOTIABLE per Rule #13)
  6.6: Loop back to 6.1 — NO fixed iteration cap
  6.7: Safety valve: same finding stuck after 5 attempts → escalate.
       Findings not decreasing for 3 iterations → HALT with RCA.
  6.8: When ALL exit criteria pass AND all reviewers APPROVE → write IMPLEMENTATION-REPORT.md

  NOTE: Unelaborated stories (no AC file) remain BLOCKED — they do NOT fail exit criteria.
        But ALL elaborated stories must be fully implemented (not stubbed) for sign-off.
  NOTE: "Fully implemented" means:
        - Backend adapter code executes real SQL and NATS operations
        - Frontend components render real UI with real behavior
        - Both stacks have passing tests covering the story's AC
```

### Backend PostgreSQL Data Access Patterns (Non-Negotiable — ALL implementation agents MUST enforce)

These constraints from CLAUDE.md apply to every repository, migration, and query implementation:

| Constraint | Rule | Skill Reference |
|---|---|---|
| **No FK constraints** | App enforces referential integrity at runtime. No FOREIGN KEY in any DDL or migration | `pg-schema-conventions` |
| **No SQL JOINs across entities** | Cross-entity data resolved at app layer via bounded worker pool (`ResolveCrossJoins()`) | `pg-crossjoin-worker` |
| **QueryStruct MsgPack DSL** | All dynamic queries go through `Compile()` — no raw SQL from service callers. QueryStruct payloads are MsgPack-encoded for NATS transport | `pg-querybuilder-dsl` |
| **MsgPack-only NATS payloads** | `encoding/json` is FORBIDDEN for NATS payloads. All inter-service messages use `msgpack.Marshal`/`msgpack.Unmarshal`. JSON is permitted ONLY for external APIs (OPA, Cognito) and config files | `pg-result-encoding`, `dal-service-patterns` |
| **Column-oriented MsgPack encoding** | All query results use `EncodeColumnar()` — row-based JSON for result sets is forbidden | `pg-result-encoding` |
| **pg_duckdb analytics routing** | GROUP BY queries use `SET force_duckdb_execution = true` on acquired connection | `pg-analytics-duckdb` |
| **Optimistic locking** | Every UPDATE: `WHERE id = $1 AND version = $2`, increment version on success | `pg-table-template` |
| **Soft delete only** | Never hard DELETE — `SET is_deleted = true, deleted_at = NOW()` | `pg-repository-crud` |
| **Dual-layer isolation** | **Physical**: separate databases per application (one `pgxpool.Pool` per app-database, NOT per tenant). **Logical**: schema-per-tenant `t_{8hex}`, `AcquireForTenant()` sets `search_path` per connection. Cross-database data resolved at app layer | `pg-repository-crud`, `pg-crossjoin-worker` |
| **Migration `:schema` placeholder** | All SQL migrations use `:schema.table_name` — runner substitutes tenant schema | `pg-migrations` |

### Frontend Event-Driven Data Architecture (LOCKED)

The frontend follows an event-driven architecture aligned with the backend's NATS JetStream messaging. Data flows through four distinct layers, each with a clear responsibility. **All frontend agents MUST follow this architecture.**

#### Core Services (MUST be built in Wave 1F / Wave 2AF)

These three services form the data layer foundation. They live in `src/frontend/services/`:

| Service | Responsibility | Built By |
|---|---|---|
| `DuckDBManager` | DuckDB WASM initialization, table creation/migration, query execution, batch inserts, schema versioning | state-architect (design), frontend-scaffolder (implementation) |
| `WebSocketManager` | Connection lifecycle, reconnect with exponential backoff, auth token injection, heartbeat ping/pong, event routing to handlers | websocket-handler |
| `SyncManager` | Bridges WebSocket events to DuckDB updates. Version tracking per table, conflict resolution (server wins), offline event queue, full re-sync trigger when version gap detected | state-architect + websocket-handler |

#### Listing Page Lifecycle (Core Pattern — ALL listing pages MUST follow)

```text
Step 1: Component Mounts
  │
  ├── Check DuckDB: table exists AND sync_metadata.last_sync < 5 min?
  │     YES → Read from DuckDB directly (instant render, zero network)
  │     NO  → Step 2
  │
Step 2: Initial Fetch
  │  GET /api/v1/{resource}?full=true
  │  Response: { data: [...], version: "v42", timestamp: "..." }
  │
  ├── INSERT INTO DuckDB {resource}_list (full dataset, batch insert)
  ├── UPDATE sync_metadata SET last_sync = now(), version = "v42"
  └── Render from DuckDB
  │
Step 3: WebSocket Subscription (automatic on mount)
  │  Subscribe: "tenant.{tid}.{resource}.created"
  │              "tenant.{tid}.{resource}.updated"
  │              "tenant.{tid}.{resource}.deleted"
  │
Step 4: Diff Event Arrives
  │  { event: "user.updated", payload: { id: "u123", name: "New" }, version: "v43" }
  │
  ├── Version check: v43 > v42? → Apply
  ├── DuckDB: UPDATE {resource}_list SET name = 'New' WHERE id = 'u123'
  ├── Notify subscribed React components → re-render
  └── UPDATE sync_metadata SET version = "v43"
  │
Step 5: Client-Side Sort/Filter/Search (NO API call)
  │  DuckDB: SELECT * FROM users_list WHERE status = 'active' ORDER BY name
  └── Instant result from local DB
```

#### WebSocket Event Format

All WebSocket messages from the backend follow this structure:

```json
{
  "event": "user.updated",
  "tenant_id": "t-123",
  "version": 43,
  "timestamp": "2026-03-11T10:00:00Z",
  "payload": { "id": "u-456", "name": "Updated Name", "status": "active" },
  "diff": { "name": { "old": "Old Name", "new": "Updated Name" } }
}
```

Event types per resource: `{resource}.created`, `{resource}.updated`, `{resource}.deleted`.

#### Agent Decision Tree for Data Storage

When a story requires data display, agents use this decision tree:

```text
Story has data display?
  │
  ├── Listing page? (table, grid, list — 50+ records possible)
  │     → DuckDB pattern (initial fetch → store → WebSocket diffs → client-side queries)
  │     → TanStack Query ONLY for the initial fetch call
  │
  ├── Detail page? (single record view/edit)
  │     → TanStack Query (simple GET with cache, mutation for updates)
  │     → WebSocket for live field updates (optional, per story requirement)
  │
  ├── Form submission? (create/update/delete)
  │     → TanStack Query mutation (POST/PUT/DELETE)
  │     → On success: update DuckDB locally if listing table exists
  │     → WebSocket event confirms to other tabs/users
  │
  └── Dashboard / analytics? (charts, counts, aggregations)
        → DuckDB (SQL aggregation queries client-side)
        → Example: SELECT count(*), status FROM incidents GROUP BY status
```

#### Offline and Reconnection Behavior

| Scenario | Behavior |
|---|---|
| WebSocket disconnects | SyncManager queues UI writes. WebSocketManager reconnects with exponential backoff (1s, 2s, 4s, 8s, max 30s). On reconnect, SyncManager checks version gap |
| Version gap detected (missed events) | SyncManager triggers full re-fetch for affected tables. Replaces DuckDB data. Resets version |
| Browser tab hidden (visibility API) | WebSocket stays connected but skips UI re-renders. On tab visible, batch-apply pending DuckDB changes |
| Browser offline (navigator.onLine) | WebSocketManager pauses reconnect attempts. On online event, reconnect immediately |

### Frontend Performance Standards (3-Tier Model — LOCKED)

Performance metrics are enforced at three levels. Each tier has different enforcement mechanisms.

#### Tier 1 — Code-Time Enforceable (Agents MUST guarantee)

These patterns are enforced during code generation. `frontend-code-reviewer` will BLOCK code that violates them.

| Pattern | Enforcement | Agent Responsible |
|---|---|---|
| axe-core 0 critical/serious violations | a11y-auditor runs axe checks | a11y-auditor |
| Memory leak prevention (useEffect cleanup, event listener removal, subscription teardown) | Code review check | frontend-code-reviewer |
| DuckDB queries use indexed columns and parameterized filters | Skill pattern compliance | state-architect |
| Every route uses `React.lazy()` + `Suspense` for code splitting | Page structure check | page-generator |
| Every async component has `Skeleton` loading state (CLS prevention) | Component structure check | component-generator |
| TanStack Query hooks set explicit `staleTime` and `gcTime` | Hook generation check | api-hook-generator |
| Named imports only, never `import *` (tree-shaking) | Code review check | frontend-code-reviewer |
| Lists with 50+ items MUST use virtualization (`@tanstack/react-virtual`) | Component pattern check | page-generator |
| Search/filter inputs use 300ms debounce | Form pattern check | form-generator |
| WebSocket subscriptions cleaned up on component unmount | Code review check | websocket-handler |
| No inline object/array creation in JSX props (re-render prevention) | Code review check | frontend-code-reviewer |
| `useMemo`/`useCallback` for expensive computations and callback props | Code review check | frontend-code-reviewer |

#### Tier 2 — Build-Time Measurable (CI Pipeline Gates)

| Metric | WARNING | BLOCKER | Tool |
|---|---|---|---|
| Initial JS bundle (gzipped) | > 200KB | > 300KB | `vite build` + `rollup-plugin-visualizer` |
| Per-route chunk (gzipped) | > 50KB | > 100KB | Vite build output analysis |
| CSS bundle (gzipped) | > 50KB | > 80KB | Build output |
| Lighthouse Performance score | < 90 | < 80 | `@lhci/cli` in GitHub Actions |
| Lighthouse Accessibility score | < 95 | < 90 | `@lhci/cli` in GitHub Actions |
| Unused dependencies | Any found | — | `depcheck` in CI |
| TypeScript strict mode errors | — | Any error | `tsc --noEmit` |

#### Tier 3 — Runtime Measurable (E2E Performance Tests)

| Metric | Good | Needs Work | Poor |
|---|---|---|---|
| LCP (Largest Contentful Paint) | < 2.5s | 2.5–4s | > 4s |
| INP (Interaction to Next Paint) | < 200ms | 200–500ms | > 500ms |
| CLS (Cumulative Layout Shift) | < 0.1 | 0.1–0.25 | > 0.25 |
| DuckDB query (10K rows filter/sort) | < 50ms | 50–200ms | > 200ms |
| WebSocket event processing | < 10ms | 10–50ms | > 50ms |
| Component render (React Profiler) | < 16ms | 16–50ms | > 50ms |
| Memory after 10 page navigations | < 100MB | 100–150MB | > 150MB |

### Frontend Dependency Decision Rule (LOCKED)

```text
Step 1: Can a built-in browser API handle it?
  (Intl.DateTimeFormat, fetch, WebSocket, IntersectionObserver, etc.)
  YES → Use built-in. No dependency added.
  NO  → Step 2

Step 2: Can existing library components be composed to solve it?
  YES → Compose. No dependency added.
  NO  → Step 3

Step 3: A third-party dependency is needed. Check ALL of:
  ✅ License is MIT, Apache-2.0, BSD-2-Clause, BSD-3-Clause, ISC, or 0BSD
  ✅ Bundle size < 50KB gzipped
  ✅ Actively maintained (commit within last 6 months)
  ✅ No known security vulnerabilities (npm audit)

  ALL PASS → Add dependency. Log in decision-log.jsonl.
  ANY FAIL → HALT. Request approval before adding.

Step 4: Will this dependency be used across 3+ features?
  YES → Create a skill to standardize usage.
  NO  → No skill needed.
```

### Missing Component Decision Rule (LOCKED)

```text
Component needed but NOT in motadata-react-library?
  │
  ├── Can compose from existing library components?
  │     YES → Compose. No new component.
  │
  ├── Project-specific component needed?
  │     YES → Create in src/frontend/components/common/
  │             Use Radix UI primitives + Tailwind + CVA
  │             Follow library patterns (forwardRef, displayName, cn())
  │             LOG to docs/implementation/missing-components-log.md
  │
  └── Core design system primitive needed?
        YES → Create in src/frontend/components/common/ (same as above)
               LOG to docs/implementation/missing-components-log.md
```

### Library Component Patterns (ALL frontend agents MUST follow)

These patterns mirror the `motadata-react-library` conventions. Project-level components MUST follow them:

1. **CVA for all styling** — Use `cva()` with variants, not inline conditional classes
2. **forwardRef + displayName** — All components must forward refs and set displayName
3. **Sub-component pattern** — Complex components export composable parts (Dialog, Sheet, etc.)
4. **Controlled + Uncontrolled** — Support both via `value`/`defaultValue`
5. **Polymorphic `as` prop** — Layout components (Flex, Grid, Stack) render as custom elements
6. **`cn()` for class merging** — Never raw string concatenation for classes
7. **Semantic color tokens** — Never hardcoded hex/hsl, always CSS variables
8. **`mdt-` prefix** — All Tailwind utilities use the library's prefix
9. **Size variants** — `'xs' | 'sm' | 'md' | 'lg' | 'xl'` standard across components
10. **Intent variants** — `'primary' | 'secondary' | 'destructive' | 'success' | 'warning' | 'info'`

### Implementation Skills

#### Backend Skills
| Skill | Purpose | Primary Users |
|---|---|---|
| `/spec-driven-development` | Story-level TDD, story spec extraction, feature validation, cross-service contracts, incremental service building | implementation-planner, implementation-lead, story-spec-extractor, test-spec-generator, code-generator, feature-guardian |
| `/tdd-patterns` | TDD cycle, skeleton→RED→GREEN→VERIFY, fix loop, assertion-first | test-spec-generator, code-generator, implementation-lead |
| `/go-service-scaffold` | Go microservice boilerplate, DI wiring, graceful shutdown | code-generator, sdk-implementor |
| `/nats-patterns` | NATS JetStream pub/sub with queue groups, request-reply via reply topics | sdk-implementor, code-generator |
| `/nats-jetstream-impl` | Concrete Go implementation patterns for JetStream-only communication | sdk-implementor, code-generator, test-spec-generator |
| `/testing-patterns` | Table-driven tests, testcontainers, mocks, httptest | test-spec-generator, simulated-qa-engineer |
| `/error-handling` | Error wrapping, AppError, sentinel errors, error catalog | sdk-implementor, code-generator |
| `/postgres-patterns` | Repository pattern, tenant-aware connections, transactions, migrations | code-generator, migration-generator |
| `/auth-middleware` | Cognito JWT, JWKS caching, OPA integration, tenant extraction | sdk-implementor, code-generator |
| `/cmd-entry-point-generator` | Standard cmd/main.go templates | sdk-implementor, code-generator |
| `/go-module-paths` | Go module import path derivation from go.mod | code-generator, sdk-implementor, build-config-generator |
| `/dev-mode-patterns` | Dev-mode fallbacks for Cognito, encryption, SMTP, OTel | code-generator, deployment-generator |
| `/cross-service-migration-coordination` | Table name collisions, per-service migration tracking | migration-generator, deployment-generator |
| `/otel-instrumentation` | OTel SDK: TracerProvider, MeterProvider, NATS trace propagation | sdk-implementor, code-generator |
| `/grafana-observability-stack` | OTel Collector config, Grafana stack docker-compose | deployment-generator |

#### Frontend Skills
| Skill | Purpose | Primary Users |
|---|---|---|
| `/design-system` | Motadata React Library catalog, props API, variants | ALL frontend agents |
| `/library-sop` | Library SOP: export verification, import rules | ALL frontend agents |
| `/react-component-patterns` | React 18+ patterns: forwardRef, composition, Suspense, lazy | component-generator, page-generator |
| `/tailwind-cva-patterns` | Tailwind `mdt-` prefix, CVA variants, `cn()`, dark mode | component-generator |
| `/tanstack-query-patterns` | Query/mutation hooks, cache invalidation, optimistic updates | api-hook-generator |
| `/react-hook-form-zod` | Form setup, Zod schemas, field arrays, validation timing | form-generator |
| `/redux-toolkit-patterns` | Slice design, selectors, listener middleware | state-architect |
| `/react-router-patterns` | Route config, nested layouts, lazy routes, guards | page-generator, ui-architect |
| `/duckdb-patterns` | DuckDB WASM init, table schemas, batch inserts, sync_metadata | state-architect, page-generator |
| `/websocket-patterns` | Connection lifecycle, reconnect, heartbeat, event routing | websocket-handler |
| `/vitest-rtl-patterns` | Component testing, userEvent, async testing, mocks | frontend-test-spec-generator |
| `/frontend-a11y-patterns` | WCAG 2.1 AA checklist, ARIA patterns, focus management | a11y-auditor, frontend-code-reviewer |
| `/frontend-security-patterns` | XSS prevention, CSP, token handling | frontend-code-reviewer |
| `/i18n-patterns` | Translation keys, pluralization, formatting, lazy loading | i18n-generator |
| `/playwright-e2e-patterns` | POM pattern, fixtures, network mocking | frontend-test-generator |
| `/frontend-review-criteria` | Review checklist, scoring rubric, verdict rules | simulated-ux-reviewer, simulated-frontend-lead |
| `/frontend-page-assembly` | 6-step incremental page building (API hooks → library → forms → i18n → states → verify) | page-generator, component-generator, form-generator, frontend-code-reviewer |
| `/sonarqube-compliance` | Cognitive complexity (max 15), code smells, duplication, naming, dead code, security hotspots | frontend-code-reviewer, frontend-build-config, component-generator, page-generator |

### Implementation Directory Reference
```
src/pkg/                                — SDK libraries (shared across services)
src/gateway/                            — API Gateway (HTTP→NATS proxy, PROTECTED — not rebuilt per story)
src/services/<service-name>/            — Business microservices (scaffold + story implementations)
src/frontend/                           — React SPA source code
  ├── app/                              — App root, providers, router config
  ├── components/
  │   ├── common/                       — Project-level reusable components
  │   └── layouts/                      — Layout components (AuthLayout, DashboardLayout)
  ├── features/
  │   └── <feature-name>/
  │       ├── components/               — Feature-specific components
  │       ├── hooks/                    — Feature-specific hooks
  │       ├── pages/                    — Page components
  │       ├── services/                 — API hooks (TanStack Query)
  │       ├── store/                    — Redux slice
  │       ├── types/                    — Feature types
  │       └── utils/                    — Feature utilities
  ├── hooks/                            — Global custom hooks
  ├── i18n/
  │   ├── en/                           — English translations
  │   └── hi/                           — Hindi translations
  ├── services/                         — Global services (api-client, duckdb, websocket, sync)
  ├── store/                            — Redux store config, root reducer
  ├── styles/                           — Global styles, theme overrides
  ├── types/                            — Global TypeScript types
  └── utils/                            — Global utilities

e2e/                                    — Playwright E2E tests
  ├── pages/                            — Page Object Models
  └── <feature>/                        — Feature E2E test specs

docs/implementation/
  ├── plan/                             — implementation-planner outputs
  │   ├── story-service-map.json           — Story → services + frontend features mapping
  │   ├── story-dependency-graph.md        — Visual story dependency graph
  │   ├── story-batches.json               — Story execution order (batches)
  │   ├── cross-service-contracts.json     — NATS contracts for cross-service stories
  │   ├── service-scaffolds.json           — Per-service scaffold scope
  │   ├── frontend-scaffolds.json          — Per-feature frontend scaffold scope
  │   ├── feature-tracking.json            — Feature completion tracking for feature-guardian
  │   └── risk-assessment.md               — Per-story risk scores
  ├── test-plan/                        — test-planner outputs
  │   ├── master-test-plan.md              — Complete test plan (backend + frontend)
  │   ├── traceability-matrix.md           — Story AC → test mapping (both stacks)
  │   ├── per-story/<story-id>.md         — TDD test contract per story (Go + Vitest)
  │   └── per-feature/<feature-id>.md     — Feature-level test contract
  ├── specs/                            — story-spec-extractor outputs
  │   └── <story-id>.json                 — Full-stack implementation spec per story
  ├── reviews/                          — Review outputs (backend + frontend)
  │   ├── feature-<feature-id>.md         — Feature guardian validation reports
  │   ├── <backend-reviewer>-findings.md  — Backend review findings
  │   └── <frontend-reviewer>-findings.md — Frontend review findings
  ├── context/                          — SHARED: Agent context summaries
  ├── decisions/                        — SHARED: Decision log (append-only)
  ├── coverage/                         — Test coverage reports (Go + frontend)
  ├── missing-components-log.md         — Frontend components that should be in library
  └── IMPLEMENTATION-REPORT.md          — Final synthesis document

scripts/guardrails/implementation/      — Backend guardrail scripts
scripts/guardrails/frontend/            — Frontend guardrail scripts
scripts/docker/                         — Docker support scripts (NATS seed, migration runner)

nginx.conf                              — Nginx SPA configuration
docker-compose.yml                      — Local development stack
docker-compose.frontend.yml             — Frontend-only Docker Compose
docker-compose.e2e.yml                  — Full-stack E2E Docker Compose
```
