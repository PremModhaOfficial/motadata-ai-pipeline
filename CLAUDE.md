# Motadata Multi-Agent Fleet

## Project Context
Multi-tenant SaaS platform built on:

**Backend:**
- **Language**: Go 1.26 microservices (pinned — all phases, builds, and deployments MUST use Go 1.26)
- **Architecture**: Fully event-driven — ALL inter-service communication via NATS JetStream
- **Orchestration**: AWS EKS with Kubernetes NetworkPolicy + cert-manager
- **Messaging**: NATS (hybrid model) — Core NATS `nc.Request()` for synchronous RPC, JetStream WorkQueue streams for durable async events. KV Store and Object Store available as optional utilities but NOT for inter-service communication
- **Database**: PostgreSQL 18 via `duckdb/duckdb:latest` image (PG18 + pg_duckdb pre-installed). Separate databases per application (physical isolation), schema-per-tenant `t_{8hex}` within each app database (logical isolation). One `pgxpool.Pool` per app-database, NOT per tenant
- **Data Access Layer (DAL)**: Centralized `data-access-layer` service owns ALL database operations. Entity services NEVER touch PostgreSQL directly — they send QueryStruct MsgPack via NATS requests to DAL. DAL deserializes MsgPack into its own internal types (`internal/parser/`), compiles to parameterized SQL (`internal/compiler/`), routes to OLTP or DuckDB (`internal/executor/`), manages pgxpool per app-database (`internal/pool/`), resolves cross-joins via bounded worker pool (`internal/crossjoin/`), encodes MsgPack columnar results (`internal/encoding/`), checks/invalidates L2 Dragonfly cache (`internal/cache/`). **DAL NEVER imports `pkg/dal`** — `pkg/dal` is the client SDK for entity services; the MsgPack wire format is the contract between the two sides of the NATS boundary.
- **Caching**: Two-tier cache — L1: `freecache` (in-process per service replica, tenant-keyed) for GET-by-ID. L2: `Dragonfly` (shared, Redis-compatible, tenant-keyed) checked by DAL before DB. Cache invalidation via NATS events.
- **Auth**: AWS Cognito (OIDC, SSO, passwordless) + OPA for RBAC/ABAC policy enforcement
- **Observability**: OpenTelemetry → Prometheus + Jaeger + Loki + Grafana
- **CI/CD**: GitHub Actions + ArgoCD (GitOps)

**Frontend:**
- **Framework**: React 18+ with TypeScript (strict mode), Vite
- **Component Library**: `motadata-react-library` (custom, Radix UI, 40+ components, local at `lib/motadata-react-library/`, READ-ONLY)
- **Styling**: Tailwind CSS (`mdt-` prefix) + CVA + `cn()` utility
- **State**: Redux Toolkit (UI) + TanStack Query v5 (server) + DuckDB WASM (listings)
- **Real-time**: WebSocket → SyncManager → DuckDB
- **Forms**: React Hook Form + Zod
- **i18n**: react-i18next (English + Hindi)
- **Testing**: Vitest + RTL (unit), Playwright (E2E)

## Agent Fleet Rules (ALL agents MUST follow these)

### 1. Observability Logging — MANDATORY
Every agent MUST append to its phase's `decisions/decision-log.jsonl`. Six entry types: `decision`, `lifecycle`, `communication`, `event`, `failure`, `refactor`.

→ Full JSON schemas and entry limits: [LOGGING-SCHEMAS.md](LOGGING-SCHEMAS.md)

### 2. Context Sharing — Read before work, write when done
- BEFORE starting: Read ALL files in `docs/<phase>/context/`
- AFTER completing: Write a summary to `docs/<phase>/context/<your-name>-summary.md`
- Context summaries should be concise but complete enough for downstream agents to work without reading your full output

### 3. Output Ownership — Agents own their directories
- Each agent writes ONLY to its designated output directory
- Never modify another agent's output files
- The phase lead is the ONLY agent that writes the phase's final report

### 4. Communication Protocol
- Use Teammate inbox messages for status updates and findings
- Use file system (context directory) for sharing artifacts
- Escalate conflicts and blockers to the phase lead immediately
- Prefix urgent messages with "ESCALATION:" or "BLOCKER:"
- **Log every meaningful communication** as a `"type":"communication"` entry in the decision log. This includes: task assignments, escalations, conflict reports, assumption notifications, dependency requests, and review relays. Trivial status pings ("still working") do NOT need logging.

### 5. Review Agents are READ-ONLY
- Simulated human-role agents (CTO, Security, SRE, Tech Lead, Product Owner) produce reviews
- They NEVER modify design artifacts — only write to `docs/<phase>/reviews/`

### 6. Quality Standards
- All inter-service API specs must be valid AsyncAPI 2.6 (OpenAPI 3.1 for API Gateway external endpoints only)
- All SQL schemas must include indexes, constraints, and tenant isolation policies
- All infrastructure designs must include cost estimates
- All decisions must consider multi-tenancy implications

### 7. Ownership Matrix — Single Owner Per Domain
When multiple agents touch the same domain, ONE agent owns the final decision. The other is consulted.

| Domain | Owner | Consulted | Notes |
|---|---|---|---|
| Service boundaries & decomposition | system-decomposer | ALL | Foundational — set in Wave 1 |
| Tenant isolation strategy | system-decomposer | database-architect, infrastructure-architect | Cross-cutting, decided early |
| Entity/table schemas | database-architect | api-designer | DB owns the source of truth |
| NATS message schemas & DTOs | api-designer | database-architect | API owns the contract shape |
| NATS subject naming & hierarchy | api-designer | infrastructure-architect | Part of the API contract |
| NATS stream/consumer config | infrastructure-architect | api-designer | Part of infra topology |
| Auth token propagation via NATS headers | api-designer | simulated-security-architect | Auth is an API concern |
| Design pattern selection | pattern-advisor | ALL Wave 2 agents | Advisory role, not binding |
| Final architecture synthesis | architecture-lead | ALL | Only writer of ARCHITECTURE.md |
| Design planning & story decomposition | design-planner | detailed-design-lead | Story ordering for design phase |
| Full-stack story spec extraction | story-spec-extractor | design-planner, implementation-planner | Story → design + implementation spec (backend + frontend) |
| Feature-level design coherence | feature-design-guardian | detailed-design-lead | Cross-story design duplication/conflict detection |
| Story-level work breakdown & dependency graph | implementation-planner | implementation-lead | Story ordering, batching, cross-service contracts |
| Feature-level implementation validation | feature-guardian | implementation-lead | Cross-story behavior coherence (backend + frontend) |
| Query layer (QueryStruct DSL) | database-architect | component-designer, code-generator | Owns DSL schema, compiler, routing — implemented in DAL |
| Data Access Layer (DAL) | database-architect | code-generator, infrastructure-architect | DAL service design, pool management, caching, query execution |
| L1/L2 caching | database-architect | infrastructure-architect, code-generator | freecache L1 config in entity services, Dragonfly L2 in DAL |

If an agent needs to make a decision in a domain it does NOT own, it MUST:
1. Document its assumption explicitly in its output
2. Flag it in its context summary as "ASSUMPTION — pending [owner] confirmation"
3. Send a message to the owning agent via the phase lead

### 8. Conflict Resolution Protocol
When two agents produce incompatible outputs:
1. The agent that discovers the conflict sends an "ESCALATION: CONFLICT" message to the phase lead
2. The lead reads both positions and decides based on the ownership matrix
3. The lead logs the resolution as a decision entry with `"tags": ["conflict-resolution"]`
4. The non-owning agent updates its output to align
5. If the lead cannot resolve, it flags the conflict as an open question in the phase report

### 9. State Management & Checkpointing
- The phase lead MUST maintain `docs/<phase>/state/run-manifest.json` throughout the run
- The manifest tracks: run_id, wave status, agent status, timestamps, and outputs per agent
- After EACH wave completes, the lead writes a checkpoint to the manifest
- If a session restarts, the lead MUST read the manifest first:
  - If `status` is `"in-progress"` → resume from the last completed checkpoint
  - If `status` is `"completed"` → archive it, then start fresh
- Agents MUST NOT overwrite their context summaries without appending a `## Revision History` section

### 10. Error Recovery & Graceful Degradation
- **Agent failure**: The lead logs a lifecycle `"event":"failed"` entry and assesses whether to retry or proceed
- **Retry policy**: Maximum 1 retry per agent. On second failure, mark as degraded and proceed
- **Cleanup before retry**: Archive previous outputs with a `.prev` suffix
- **No silent failures**: Every failure MUST be logged as a lifecycle entry with an `"error"` description

### 11. Resource Limits
- **Context summary files**: MUST be under 200 lines
- **Schema/spec files**: MUST be under 500 lines per service
- **Decision log**: Max 15 decision entries per agent per run
- **Iteration cap**: Lead's review→rework loop tracks issues **per-finding** with max **5 retries per issue**. If the same issue persists after 5 fix attempts, it is marked `ignored` and the loop proceeds. Global safety cap: 10 loop iterations. Stuck detection: if total open findings don't decrease for 2 consecutive iterations, the loop terminates. See `/review-fix-protocol` skill for the full algorithm.

### 12. Observability & Run Isolation
- Every run MUST have a unique `run_id` (UUID v4), generated by the lead at session start
- ALL log entries MUST include the `run_id`
- The run manifest serves as the single source of truth for run status
- Agents MUST timestamp their context summary files with a `<!-- Generated: ISO-8601 | Run: run_id -->` comment

### 13. Post-Iteration Review Re-Run — MANDATORY (NON-NEGOTIABLE)
After ANY rework iteration (fixes applied to resolve review findings), the phase lead MUST re-run ALL review agents against the updated artifacts before proceeding to synthesis or the next phase. This is a hard gate — no exceptions.

**Why this rule exists**: In run `eb0457b6`, the architecture-lead skipped the post-iteration review, trusting agent self-reports instead of independent verification. Review agents exist to catch issues that authors miss — including rework authors. Self-reported "fix applied" is NOT equivalent to "fix verified."

**Protocol**:
1. Rework agents apply targeted fixes
2. Phase lead re-runs ALL review agents (not just the ones whose findings triggered rework) — rework may introduce new issues or affect areas other reviewers own
3. Review agents produce updated findings against the reworked artifacts
4. If new blockers are found AND iteration_count < max_iterations → another rework iteration
5. If no blockers → proceed to synthesis
6. If iteration_count >= max_iterations → log unresolved items and proceed

**Applies to all phases with review waves**: Architecture (Wave 3 reviewers), Detailed Design (Wave 5 reviewers), Implementation (Wave 5 reviewers), Testing (Wave 5 reviewers). All phases include both backend and frontend reviewers where applicable.

### 14. Implementation Completeness — MANDATORY (NON-NEGOTIABLE)

The Implementation phase MUST iterate until the code is **functionally complete**, not just compilable. "Compilable skeleton with mocks" is NOT a completed implementation. The phase lead MUST NOT write the final report until ALL of the following exit criteria are met:

**Exit Criteria (ALL must be TRUE):**
1. **No stub methods remain** — Every method that returns `ErrNotImplemented` must be replaced with real business logic. The lead must grep for `ErrNotImplemented` and `TODO` in `src/services/` — any match means the implementation is incomplete.
2. **Adapter layer is implemented** — Every PostgreSQL repository must execute real SQL queries (parameterized). Every NATS handler must register as a JetStream subscriber with a queue group. The lead must verify: (a) zero `ErrNotImplemented` in `adapters/`, (b) every `handler.go` calls `QueueSubscribe`.
3. **Tests validate real behavior** — At minimum, application-layer tests must verify the full call chain from handler → service → repository (with mocked I/O at the boundary). Domain model tests must cover all validation rules. Integration tests with testcontainers must exist for at least the critical path (auth, permission resolution).
4. **Coverage meets targets** — Per-package coverage must meet the test-planner's risk-based targets (90% for critical, 80% for standard). If coverage is below target, the lead must assign test-writing tasks.
5. **Services can start** — `cmd/<service>/main.go` must wire all dependencies, register all NATS subscriptions, and handle graceful shutdown. The lead must verify this by reading the main.go files.
6. **All review findings are addressed** — Wave 5 reviewer findings rated HIGH or above must be fixed, not "tracked for next iteration." MEDIUM findings may be deferred with explicit rationale logged.

**Iteration Model:**
- The implementation phase uses **unbounded iterations** until exit criteria are met, NOT a fixed `max_iterations` cap
- Each iteration: fix findings → re-run guardrails → re-run ALL reviewers (Rule #13) → check exit criteria
- **Safety valve**: If the same finding persists after 5 fix attempts, it is marked `stuck` and escalated. If total open HIGH+ findings don't decrease for 3 consecutive iterations, the lead logs a HALT with root cause analysis.
- The `max_iterations: 2` in the manifest is for the review-rework loop of *review findings*, not for the overall implementation completeness. The lead continues spawning implementation agents until the code is done.

**Why this rule exists**: In run `0b3029a5`, the implementation-lead stopped after one pass through Waves 0-6, leaving: adapter stubs returning `ErrNotImplemented`, NATS handlers not wired as subscribers, 35% test coverage (target 80%), zero integration tests, and services that cannot process requests. The code compiled and mock tests passed, but the system was non-functional. A compilable skeleton is Wave 2A output, not the phase deliverable.

**What "done" looks like for each story (FULL-STACK):**
- Backend application logic: implemented (not stubbed)
- Backend adapter logic: implemented with real SQL and NATS operations
- Backend tests: unit tests for domain + application, mock-boundary tests for adapters, story-level integration test
- Frontend components: real rendering, real event handlers (not placeholders)
- Frontend forms: real validation, real submission handling
- Frontend tests: Vitest + RTL tests covering component rendering, interaction, and validation
- Frontend i18n: translation keys for English + Hindi
- The story's acceptance criteria are executable — running both `go test` and `vitest` demonstrates the behavior described in the AC

**Note on Phase-Specific Paths**: Rules #1–#16 reference `docs/architecture/` paths as the canonical example. Each phase overrides these paths for its own context. See each phase document for specific paths.

### 15. Full-Stack Enforcement — MANDATORY (NON-NEGOTIABLE)

Phase leads (implementation-lead, testing-lead) MUST NOT skip frontend waves. Every phase that defines both backend and frontend waves MUST execute ALL waves for BOTH stacks before writing the final report.

**Why this rule exists**: In run `cce7be05`, the implementation-lead executed only backend Waves 0-2B and skipped frontend Waves 1F, 2AF, and the frontend portion of 2B entirely. Frontend was later bolted on ad-hoc outside the pipeline, bypassing all quality gates. This caused 8 runtime bugs in production: API envelope not unwrapped, undefined array access on `.length`/`.map()`, wrong API URLs baked into build, `<a href>` instead of React Router `<Link>`. None were caught because no frontend tests, reviews, or guardrails ran.

**Enforcement Protocol**:
1. **Implementation phase exit criteria** (extends Rule #14): The implementation-lead MUST verify BOTH:
   - Backend: `go build ./...` && `go test ./... -race` pass
   - Frontend: `npx tsc --noEmit` && `npx vitest run` pass && `npx vite build` succeeds
   - If frontend code exists in `src/frontend/` but has zero test files → phase is NOT complete
2. **Testing phase exit criteria**: The testing-lead MUST verify BOTH:
   - Backend test coverage meets targets
   - Frontend test coverage meets targets (Vitest + Playwright)
   - If `src/frontend/` exists but testing phase produced zero frontend tests → phase is NOT complete
3. **Hard gate guardrails** (run in Wave 4 of both phases):
   - `frontend-existence-check`: If `docs/detailed-design/frontend/` exists, then `src/frontend/` MUST exist with real components (not just scaffolding)
   - `frontend-test-existence-check`: If `src/frontend/` exists, then `*.test.tsx` or `*.test.ts` files MUST exist
   - `api-contract-alignment-check`: Frontend TypeScript types MUST align with actual backend API response shapes
   - `frontend-null-safety-check`: No `.length`, `.map()`, `.filter()`, `.forEach()` on potentially undefined arrays without `??` or `?.` guard
   - `api-envelope-check`: `handleResponse` in api-client MUST unwrap the `{success, data}` envelope (grep for `body.data`)

**Applies to**: Implementation phase, Testing phase. Both phases MUST execute their frontend waves — skipping is a BLOCKER.

### 16. Story-Level Completion Enforcement — MANDATORY (NON-NEGOTIABLE)

Every phase that processes user stories MUST validate completeness at the **individual story level**, not just at the service or feature level. A service that compiles and passes tests is NOT sufficient — every elaborated story's acceptance criteria must be verifiable in the output.

**Why this rule exists**: In run `cce7be05`, the Account & Branding feature (EP-FND-07) had 8 user stories with complete detailed design specs — including logo upload (file handling), color picker (specialized UI), and locale detection (browser API). The implementation-lead produced a basic settings page covering only 3 of 8 stories. The guardrail `ErrNotImplemented` check passed because missing handlers were never written (not stubbed). Review agents found no issues because they reviewed what existed, not what was missing. The feature shipped at 30% completeness with zero warnings from any pipeline stage.

**Story-Level Validation Protocol (applies to ALL phases with story-level work)**:

1. **Design Phase — Per-Story Design Completeness Gate (Wave 3 exit)**:
   For each story in `docs/detailed-design/plan/story-design-map.json`:
   - `docs/detailed-design/specs/<story-id>.json` MUST exist
   - If story has `design_needs` including `domain_model` → `docs/detailed-design/components/<story-id>/` MUST exist
   - If story has frontend components → `docs/detailed-design/frontend/per-story/<story-id>.md` MUST exist
   - `feature-design-guardian` MUST verify ALL stories in a feature have designs before feature is marked complete

2. **Implementation Phase — Per-Story Implementation Completeness Gate (Wave 2B exit)**:
   For each elaborated story in `docs/implementation/plan/story-batches.json`:
   - **Backend**: Every NATS subject in the story spec → a handler MUST be registered (grep for subject in `*_handler.go`)
   - **Backend**: Every domain operation in the story spec → a service method MUST exist (not `ErrNotImplemented`)
   - **Backend**: At least one test file references `// [traces-to: <story-id>]`
   - **Frontend**: Every component in the per-story frontend design → a `.tsx` file MUST exist
   - **Frontend**: Every form in the per-story design → form component with Zod schema MUST exist
   - **Frontend**: At least one test file references `// [traces-to: <story-id>]` (when frontend tests exist)
   - If ANY check fails for a story → story is marked INCOMPLETE in the manifest
   - Phase exit: ALL elaborated stories MUST be COMPLETE or explicitly BLOCKED with rationale

3. **Testing Phase — Per-Story Test Coverage Gate (Wave 4 exit)**:
   - Every story with `COMPLETE` status in implementation MUST have at least one passing test
   - Backend: test function names or comments reference the story ID
   - Frontend: test descriptions reference the story ID
   - Feature-level: `feature-guardian` validates cross-story behavior for each feature

4. **Review Agents — Story-Completeness Cross-Reference (Wave 5)**:
   Review agents MUST NOT only review what exists. They MUST also:
   - Read the story list from the design/implementation plan
   - Cross-reference against actual artifacts (files, handlers, components)
   - Report MISSING stories as HIGH findings (not just quality issues in existing code)
   - The review prompt MUST include: "For each story in the plan, verify its artifacts exist"

**Hard Gate Guardrails** (run in Wave 4 of Design, Implementation, and Testing phases):
   - `story-completion-check`: For each story in the plan, verify all required artifacts exist at every layer
   - `design-impl-traceability-check`: For each story spec, verify the implementation matches (handlers, components, forms)
   - `contract-handler-coverage-check`: For each NATS subject in cross-service-contracts.json, verify a handler is registered
   - `requirements-traceability-check`: For each story ID in `docs/requirements/`, verify a design spec AND code evidence exists. This guardrail catches features that were specified in requirements but dropped during design→implementation pipeline. It checks: (1) design spec exists, (2) story appears in impl plan, (3) code references the story, (4) acceptance criteria keywords appear in code. **Why this exists**: In the first implementation run, 23 stories were dropped silently — the pipeline checked "does code compile?" but never asked "did we implement everything in the requirements?"

**Applies to**: Detailed Design phase (Wave 3 exit gate), Implementation phase (Wave 2B exit gate + Wave 4 guardrails), Testing phase (Wave 4 guardrails). ALL phases MUST verify story-level completeness — aggregate metrics (compile pass, test count, coverage %) are necessary but NOT sufficient.

## Tech Stack Constraints (Non-Negotiable)
- **Go 1.26 PINNED** — ALL Go code, Dockerfiles, CI pipelines, and deployment artifacts MUST use Go 1.26. No older versions. `go.mod` must declare `go 1.26`. Dockerfile `GO_VERSION` arg must be `1.26`. CI `GO_VERSION` env must be `1.26.x`. Agents generating Go code or build files MUST enforce this.
- Go microservices only (no Node.js, no Python backend services)
- **EVENT-DRIVEN ARCHITECTURE** — ALL services are fully event-driven
- **NATS is the SOLE inter-service transport** — NO HTTP, NO gRPC between services
  - **Hybrid Model** — Two NATS communication patterns, each for its right purpose:
    - **Core NATS `nc.Request()`** — for synchronous request-reply (RPC). Simple, fast, built-in timeout. Used by api-gateway→service and service→service queries.
    - **JetStream WorkQueue streams** — for durable async events (pub/sub). At-least-once delivery, queue groups, message persistence.
  - **`nc.Publish()` is FORBIDDEN** — use `nc.Request()` for RPC or `js.PublishMsg()` for events. `nc.Publish()` has no acknowledgment and no response.
  - **Request handlers use `nc.QueueSubscribe()`** — core NATS queue subscriptions for load balancing RPC across replicas
  - **Event subscribers use `js.QueueSubscribe()`** — JetStream queue subscriptions for durable event processing
  - **Per-Service Event Streams** — Each service owns a JetStream stream for its domain events (e.g., `IDENTITY`). Stream captures ONLY event subjects: `["tenant.*.{service}.*.event.>"]`. Request subjects do NOT go through JetStream.
  - **WorkQueue Retention** — Event streams use `WorkQueuePolicy` (messages removed after ack)
  - **Auto-Stream Creation** — On startup, each service checks if its event stream exists and creates it if not (idempotent)
  - **KV Store / Object Store** — Available as optional utilities (caches, feature flags, binary payloads) but NOT used for inter-service communication
- **HTTP is ONLY for the API Gateway → external clients** (ingress boundary). Services do NOT expose HTTP endpoints to each other
- **No gRPC anywhere** — all inter-service RPC patterns use core NATS `nc.Request()`
- PostgreSQL for ALL relational data with pg_duckdb extension for analytics (NOT MySQL, NOT MongoDB for primary data)
- **Data Access Layer (DAL) is the SOLE database client** — Entity services NEVER import pgx/pgxpool or execute SQL. All DB operations go through DAL via NATS request-reply. DAL is a generic, entity-agnostic execution layer that operates on tables/columns/QueryStruct — it does NOT know about domain entities.
- **Two-Tier Caching (L1 + L2)**:
  - **L1: `freecache`** (Go library) — in-process cache per service replica. Used for GET-by-ID lookups only. Keys MUST be `{tenant_id}:{table}:{id}`. TTL: 60s default. Invalidated via NATS cache-invalidation events.
  - **L2: `Dragonfly`** (Redis-compatible, high-performance) — shared cache checked by DAL before hitting PostgreSQL. Keys MUST be `{tenant_id}:{table}:{id}`. TTL: 300s default. Invalidated by DAL on writes. DAL publishes NATS event after invalidation so entity services clear L1.
  - **NATS KV Store is NOT used for caching** — replaced by L1 freecache + L2 Dragonfly.
- AWS Cognito for authentication (already integrated)
- OPA for authorization policy enforcement (already integrated)
- Multi-tenant with hard data isolation (schema-per-tenant — each tenant gets a dedicated schema `t_{8hex}` inside a shared app-database, with `_mgmt` management schema)
- **No FK constraints** — DAL enforces referential integrity at runtime. No FOREIGN KEY in any migration or DDL
- **No SQL JOINs across entities** — cross-entity data resolved by DAL via bounded worker pool (cross-join worker pattern)
- **MsgPack is the SOLE wire format** for ALL inter-service communication, NATS payloads (request-reply and events), DAL requests/responses, cache invalidation events, and API Gateway→UI client responses. `encoding/json` is **FORBIDDEN** for any NATS or HTTP response serialization. JSON is permitted ONLY for: (1) external third-party HTTP APIs (OPA, Cognito JWKS), (2) config files, (3) decision-log.jsonl. All structs used in communication MUST have `msgpack:"..."` tags. `Content-Type: application/x-msgpack` for all NATS messages and HTTP responses.
- **Column-oriented MsgPack encoding** for all query results (OLTP and analytics). DAL returns MsgPack; entity services pass through to gateway; gateway returns MsgPack to UI client.
- **QueryStruct MsgPack DSL** — entity services build QueryStruct, serialize to MsgPack, send to DAL via NATS. DAL deserializes MsgPack into internal types, compiles to parameterized SQL. No raw SQL from any service.
- **pg_duckdb extension** — DAL routes all GROUP BY / aggregation queries to DuckDB engine via `SET force_duckdb_execution = true`
- **DAL batch operations** — DAL supports transactional batch: multiple operations in one NATS message, executed in a single PostgreSQL transaction. Used for atomic multi-entity writes within a service's domain (e.g., create incident + audit entry).
- SOC2 + GDPR compliance required
- ArgoCD for GitOps deployments (preference)

### Event-Driven Mandate (ALL agents MUST enforce)
Every design, implementation, and testing agent MUST ensure:
1. **No service imports another service's package** — services communicate ONLY via NATS JetStream messages
2. **Every service boundary is a NATS subject** — inbound requests arrive via JetStream subscription (with queue group), outbound requests go via JetStream publish
3. **Domain events are first-class** — every state change publishes a domain event to JetStream
4. **API Gateway is the only HTTP entry point** — it translates external HTTP requests to core NATS `nc.Request()` and waits for response
5. **AsyncAPI 2.6 is the primary contract format** — OpenAPI is used ONLY for the API Gateway's external-facing endpoints
6. **Every agent that designs, implements, or tests inter-service communication MUST use NATS patterns (core for RPC, JetStream for events)**
7. **Hybrid NATS Model** — Core NATS `nc.Request()` for synchronous RPC, JetStream `js.PublishMsg()` for domain events. `nc.Publish()` is FORBIDDEN (no ack, no response).
8. **Per-service event streams** — Each service owns exactly one JetStream stream for its events. Stream name = `{SERVICE_NAME}` (UPPER_SNAKE_CASE). Subjects: `["tenant.*.{service}.*.event.>"]`. Request subjects do NOT go through JetStream.
9. **Auto-stream creation on startup** — Every service MUST check/create its event stream during initialization (idempotent)
10. **Request-Reply via core NATS** — Subject convention: `tenant.{id}.{service}.{entity}.request.{operation}`. Services respond via `msg.Respond()`. API gateway uses `nc.RequestMsg()` with timeout.
11. **All subscribers MUST use queue groups** — Request handlers: `nc.QueueSubscribe()`. Event handlers: `js.QueueSubscribe()`. Queue group name = `{service}-{handler-name}`
12. **Entity services MUST NOT import pgx/pgxpool** — All database operations go through the DAL service via NATS request-reply. Entity services build QueryStruct MsgPack and use `pkg/dal.Client`. Only the `data-access-layer` service imports pgx. Guardrail: `grep -rn "pgx" src/services/ --include="*.go" | grep -v "data-access-layer" | grep -v "_test.go"` must return zero matches.
14. **DAL service MUST NOT import pkg/dal** — DAL has its own internal types in `internal/parser/`. `pkg/dal` is the client SDK for entity services. The MsgPack wire format is the contract. Guardrail: `grep -rn "pkg/dal" src/services/data-access-layer/ --include="*.go"` must return zero matches.
15. **MsgPack ONLY for all NATS payloads** — `encoding/json` MUST NOT be used for serializing/deserializing NATS message payloads (request-reply or events). All NATS payloads use `msgpack.Marshal`/`msgpack.Unmarshal` via `github.com/vmihailenco/msgpack/v5`. JSON is permitted ONLY for external HTTP APIs (OPA policy evaluation, Cognito JWKS fetch). Guardrail: `grep -rn "encoding/json" src/services/*/internal/adapters/nats/ --include="*.go"` must return zero matches.
13. **Entity services MUST implement L1 freecache for GET-by-ID** — Check L1 before calling DAL. Subscribe to `tenant.*.dal.cache.event.invalidated` to clear stale L1 entries. Cache keys: `{tenant_id}:{table}:{id}`.

### API Gateway Proxy — PROTECTED (ALL agents MUST follow)

The api-gateway contains a **generic HTTP→NATS proxy** that is configuration-driven. These files are PROTECTED and MUST NOT be modified or overwritten by any implementation agent:

**Protected files (NEVER modify):**
- `src/gateway/internal/adapters/http/proxy.go` — Generic HTTP→NATS proxy handler
- `src/gateway/internal/adapters/http/router.go` — Mux wiring (proxy + health endpoints)
- `src/gateway/internal/adapters/auth/jwt_validator.go` — JWT validation

**Route table (ADD-ONLY):**
- `src/gateway/internal/adapters/http/routes.go` — Route table mapping HTTP→NATS subjects. Implementation agents MAY add new Route entries when new API endpoints are defined, but MUST NOT remove or modify existing entries.

**How the proxy works:**
1. Route table maps `HTTP method + path` → `NATS subject template + target service`
2. Proxy handler authenticates (JWT), extracts tenant_id, builds NATS subject from template
3. Publishes to JetStream with reply subject, waits for reply, returns HTTP response
4. No per-endpoint handler code needed — all endpoints use the same generic proxy

**To add a new API endpoint:** Add a `Route` entry to `routes.go`. The proxy handles everything else.

**code-generator rules for api-gateway:**
- NEVER overwrite proxy.go, router.go, or routes.go from scratch
- MAY append new Route entries to the Routes slice in routes.go
- NEVER write per-endpoint HTTP handler functions — use the generic proxy
- NEVER import net/http in api-gateway except in the `adapters/http` package

### Resolved Architecture Decisions

| ID | Decision | Resolution |
|---|---|---|
| Q1 | Password hashing algorithm | argon2id with recommended cost parameters (time=1, memory=64MB, threads=4, keyLen=32) |
| Q2 | Cognito integration depth | Cognito is used for JWT issuance only. identity-service owns all user CRUD operations independently |
| Q3 | SMTP provider | MailHog for dev environment, AWS SES for staging/prod |
| Q5 | Deployment environments | 3 environments: dev, staging, prod |
| Q7 | GDPR Article 30 | Audit trail required — all state changes tracked in audit events via NATS |
| Q8 | Incident response | Documented incident response plan required, SOC2 compliance mandated |
| C8 | Support Portal | Descoped from Platform Foundation, deferred to module delivery phase |
| MT | Multi-tenancy strategy | Dual-layer isolation: (1) **Physical** — separate databases per application (e.g., `motadata_control`, `motadata_app_db`), one `pgxpool.Pool` per app-database; (2) **Logical** — schema-per-tenant (`t_{8hex}` schemas) within each app database, `_mgmt` management schema. Cross-database JOINs handled at app layer. NOT row-level security |
| SM | Service mesh | Kubernetes NetworkPolicy + cert-manager (NOT Istio). Simpler operational model |
| NS | NATS communication model | Hybrid — core NATS `nc.Request()` for synchronous RPC, JetStream WorkQueue streams for durable async events. `nc.Publish()` FORBIDDEN. Per-service event streams with auto-creation on startup |
| SN | Subject naming | `tenant.{tenant_id}.{service}.{entity}.{request\|event}.{action}` — tenant first, service-scoped. Request subjects use core NATS, event subjects go through JetStream |
| ST | Stream topology | One event stream per service (e.g., `IDENTITY` with subjects `["tenant.*.identity.*.event.>"]`). WorkQueue retention. Request-reply uses core NATS (no stream needed) |
| GV | Go version | Go 1.26 pinned — go.mod, Dockerfile GO_VERSION, CI GO_VERSION, all skills and agent references. No older versions permitted. |
| GP | API Gateway proxy | Generic HTTP→NATS proxy in api-gateway. Configuration-driven via route table (routes.go). No per-endpoint handlers. Protected files: proxy.go, router.go. Route table is add-only. |
| PG | PostgreSQL version | PostgreSQL 18 with pg_duckdb extension for analytics. Docker image: `duckdb/duckdb:latest` (includes PG18 + pg_duckdb pre-installed). NEVER use `postgres:18` — pg_duckdb extension is not available on the standard image |
| FK | Foreign key policy | No FOREIGN KEY constraints anywhere — app enforces referential integrity at runtime |
| QS | Query layer | QueryStruct MsgPack DSL compiles to parameterized SQL. No raw SQL from service callers. Entity services build QueryStruct, serialize to MsgPack, DAL deserializes and compiles |
| RE | Result encoding | Column-oriented MsgPack via EncodeColumnar(). Row-based encoding of any kind is forbidden. DAL encodes; entity services pass through |
| MP | Wire format | MsgPack is the SOLE serialization format for ALL inter-service communication (NATS payloads, HTTP responses). `encoding/json` forbidden for NATS/HTTP serialization. JSON only for external third-party APIs (OPA, Cognito) and config files |
| CJ | Cross-entity joins | SQL JOINs forbidden. DAL resolves cross-entity data via bounded worker pool within same database. Cross-database resolution via NATS RPC |
| DAL | Data Access Layer | Centralized DAL service is the SOLE PostgreSQL client. Entity services send QueryStruct MsgPack via NATS request-reply. DAL deserializes MsgPack into its own internal types (internal/parser/), compiles to SQL (internal/compiler/), routes OLTP vs DuckDB (internal/executor/), manages connection pools (internal/pool/), resolves cross-joins (internal/crossjoin/), encodes MsgPack columnar (internal/encoding/), manages L2 Dragonfly cache (internal/cache/). DAL NEVER imports pkg/dal — the MsgPack wire format is the contract. Generic and entity-agnostic |
| DALP | DAL Package Structure | DAL internal packages: parser/ (MsgPack→internal types), compiler/ (QueryStruct→SQL), executor/ (oltp.go, analytics.go, batch.go, router.go), pool/ (PoolManager, AcquireForTenant), cache/ (dragonfly.go, invalidator.go), encoding/ (columnar.go, single.go), crossjoin/ (resolver.go), handler/ (NATS handlers), tenant/ (provisioner.go, registry.go), migration/ (runner.go), config/ |
| L1L2 | Caching strategy | L1: freecache (in-process, per-replica, tenant-keyed, 60s TTL). L2: Dragonfly (shared, tenant-keyed, 300s TTL). DAL checks L2 before DB. Invalidation via NATS events. NATS KV NOT used for caching |
| BT | Batch transactions | DAL supports transactional batch operations — multiple queries in one NATS message, one PostgreSQL transaction. For atomic multi-entity writes within a service's domain |

## Adding New Agents
All new agents MUST follow the [Agent Creation Guide](AGENT-CREATION-GUIDE.md) and pass its Final Checklist before being added to the fleet.

## Adding New Skills
All new skills MUST follow the [Skill Creation Guide](SKILL-CREATION-GUIDE.md) and pass its Final Checklist.

## Pipeline Execution Order

```
Phase 1: Architecture Design
    ↓
Phase 2: Unified Detailed Design (backend + frontend, spec-driven per story)
    ↓
Phase 3: Unified Implementation (backend + frontend, full-stack story TDD)
    ↓
Phase 4: Unified Cross-Cutting Testing (backend + frontend)
    ↓
Phase 5: Feedback & Self-Learning
    ↓
Phase 6: Deployment (docker compose)
```

### Cross-Stack Contract Rule
- OpenAPI specs from Architecture phase (`docs/architecture/api/openapi-specs/`) are the **contract** between backend and frontend code
- Frontend `api-hook-generator` generates TypeScript types from these specs during the Detailed Design phase
- If Implementation phase changes any API contract, it MUST update the OpenAPI spec and re-run `api-hook-generator`
- Frontend guardrail `api-contract-check` validates generated TypeScript types against the OpenAPI specs

## Skill-Agent Mapping

→ Full mapping tables for all phases: [SKILL-AGENT-MAP.md](SKILL-AGENT-MAP.md)

## Directory Reference
```
docs/requirements/              — INPUT: Requirements specs (read by all agents)
docs/architecture/context/      — SHARED: Agent context summaries (read/write by all)
docs/architecture/decisions/    — SHARED: Decision log (append-only by all)
docs/architecture/state/        — SHARED: Run manifest & workflow state (managed by architecture-lead)
docs/architecture/state/runs/   — ARCHIVE: Previous run manifests
docs/architecture/decomposition/ — system-decomposer output
docs/architecture/api/           — api-designer output
docs/architecture/infrastructure/ — infrastructure-architect output
docs/architecture/data/          — database-architect output
docs/architecture/patterns/      — pattern-advisor output
docs/architecture/reviews/       — review agent output (Wave 3)
docs/adr/                        — Architecture Decision Records
```

---

## Phase-Specific References

Each phase has its own detailed document with phase input/output, rules, ownership matrix, wave model, skills, and directory reference.

| Phase | Document |
|---|---|
| Unified Detailed Design (backend + frontend) | [phases/DETAILED-DESIGN-PHASE.md](phases/DETAILED-DESIGN-PHASE.md) |
| Unified Implementation (full-stack story TDD) | [phases/IMPLEMENTATION-PHASE.md](phases/IMPLEMENTATION-PHASE.md) |
| Unified Cross-Cutting Testing (backend + frontend) | [phases/TESTING-PHASE.md](phases/TESTING-PHASE.md) |
| Frontend Development (ARCHIVED — merged into Design + Implementation + Testing) | [phases/FRONTEND-PHASE.md](phases/FRONTEND-PHASE.md) |
| Feedback & Self-Learning | [phases/FEEDBACK-PHASE.md](phases/FEEDBACK-PHASE.md) |
| Deployment | [phases/DEPLOYMENT-PHASE.md](phases/DEPLOYMENT-PHASE.md) |

## Frontend Rules (ALL frontend agents across ALL phases MUST follow)

These rules apply to frontend agents in the Detailed Design, Implementation, and Testing phases:

1. **Library First**: Always check `motadata-react-library` components before creating new ones. Use library components wherever possible. Never duplicate library functionality.

2. **Missing Component Logging**: When creating a project-level component that SHOULD exist in the library, append to `docs/implementation/missing-components-log.md` with: component name, location, reason, Radix primitive used, story reference, priority.

3. **Story Traceability**: Every page and component MUST trace back to a user story. Use `// [traces-to: US-XXX]` in source files.

4. **Accessibility Non-Negotiable**: WCAG 2.1 AA on every component. Keyboard navigation for all interactive elements. Focus management in modals/dialogs. Screen reader announcements for dynamic content. No color-only indicators.

5. **i18n All User-Facing Strings**: No hardcoded strings in components. All text through i18n. English + Hindi translations required.

6. **Dark/Light Mode**: Every component must work in both themes. Use semantic CSS variables, never hardcoded colors.

7. **File Size Limits**: Components max 400 lines, pages max 200 lines, Redux slices max 300 lines. Context summaries max 200 lines. Review reports max 500 lines. Test files max 400 lines.

8. **Review Agents Are Read-Only**: `simulated-ux-reviewer` and `simulated-frontend-lead` write ONLY to `docs/<phase>/reviews/`. They never modify source code.

9. **No Library Modification**: Frontend agents NEVER modify files in `lib/motadata-react-library/`. Library is a read-only local dependency.

10. **Data Layer Enforcement**: Listing pages use DuckDB. Simple CRUD uses TanStack Query. UI state uses Redux. Auth tokens in memory only. `tenant_id` in every DuckDB query and table.

11. **Performance Standards**:
    - Every route uses `React.lazy()` + `Suspense`
    - Every async component has `Skeleton` loading state
    - Named imports only — no `import *`
    - Lists with 50+ items use virtualization
    - Search/filter inputs debounced (300ms)
    - No inline object/array creation in JSX props
    - WebSocket subscriptions cleaned up on unmount
    - TanStack Query hooks set explicit `staleTime` and `gcTime`

12. **Dependency Addition**: Every new dependency logged in decision-log.jsonl with package name, version, license, gzipped size, rationale. Runtime dependencies must have MIT/Apache-2.0/BSD/ISC/0BSD license.

### Frontend Tech Stack Constraints (Non-Negotiable)
- `motadata-react-library` (`lib/motadata-react-library/`) is READ-ONLY — agents NEVER modify it
- All Tailwind classes use `mdt-` prefix
- All components use `forwardRef` + `displayName`
- All class merging via `cn()` — no string interpolation
- All styling variants via CVA — no inline conditional classes
- Semantic color tokens only — no hardcoded hex/hsl values

### Data Layer Discipline (Non-Negotiable)

| Data Type | Storage Layer | Rule |
|---|---|---|
| Listing pages (50+ records) | DuckDB WASM | Client-side sort/filter/search, no API calls |
| Simple CRUD | TanStack Query v5 | Cache + mutations, write-through to server |
| Real-time updates | WebSocket → SyncManager → DuckDB | Server pushes diffs, DuckDB applies delta |
| UI state (filters, selections, sidebar) | Redux Toolkit | No server data in Redux — ever |
| Auth tokens | Memory + HttpOnly cookie | Never in DuckDB, never in Redux, never in localStorage |

Violating this separation is a code review **BLOCKER**.

### Frontend Directory Reference
```
src/frontend/
  ├── app/                      — App root, providers, router config
  ├── components/
  │   ├── common/               — Project-level reusable components (NOT in library)
  │   └── layouts/              — Layout components (AuthLayout, DashboardLayout)
  ├── features/
  │   └── <feature-name>/
  │       ├── components/       — Feature-specific components
  │       ├── hooks/            — Feature-specific hooks
  │       ├── pages/            — Page components
  │       ├── services/         — API hooks (TanStack Query)
  │       ├── store/            — Redux slice
  │       ├── types/            — Feature types
  │       └── utils/            — Feature utilities
  ├── hooks/                    — Global custom hooks
  ├── i18n/
  │   ├── en/                   — English translations
  │   └── hi/                   — Hindi translations
  ├── services/
  │   ├── api-client.ts         — Fetch wrapper, interceptors, auth headers
  │   ├── duckdb-manager.ts     — DuckDB WASM init, table ops, query execution
  │   ├── websocket-manager.ts  — WebSocket connection, reconnect, heartbeat
  │   └── sync-manager.ts       — WebSocket → DuckDB bridge, version tracking
  ├── store/                    — Redux store config, root reducer
  ├── styles/                   — Global styles, theme overrides
  ├── types/                    — Global TypeScript types
  └── utils/                    — Global utilities

e2e/
  ├── pages/                    — Playwright Page Objects
  └── <feature>/                — E2E test specs per feature
```

> **Note**: Frontend ownership matrices, wave models, and skills are defined in each unified phase document. See [DETAILED-DESIGN-PHASE.md](phases/DETAILED-DESIGN-PHASE.md), [IMPLEMENTATION-PHASE.md](phases/IMPLEMENTATION-PHASE.md), and [TESTING-PHASE.md](phases/TESTING-PHASE.md).

---

## Feedback & Self-Learning Phase

> Full details: [phases/FEEDBACK-PHASE.md](phases/FEEDBACK-PHASE.md)

Closes the feedback loop across all 4 development phases. Collects agent telemetry, traces defects to root causes, detects recurring patterns, and applies safe improvements for the next run.

**Phase Input**: All phase reports, decision logs, defect logs, review findings, agent telemetry, baselines.

**Phase Output**: Agent quality scores, backpatch log, improvement plan, evolution report, prompt patches, new skills/guardrails.

All phase documents inherit rules #1–#16 from this file. Phase-specific additions override paths (e.g., `docs/detailed-design/decisions/` instead of `docs/architecture/decisions/`).
