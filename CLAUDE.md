# Motadata Multi-Agent Fleet

## Project Context
Multi-tenant SaaS platform built on:

**Backend:**
- **Language**: Go 1.26 microservices (pinned — all phases, builds, and deployments MUST use Go 1.26)
- **Architecture**: Fully event-driven — ALL inter-service communication via NATS JetStream
- **Orchestration**: AWS EKS with Kubernetes NetworkPolicy + cert-manager
- **Messaging**: NATS JetStream (pub/sub with queue groups, request-reply via JetStream reply topics, per-service streams with auto-creation) — the SOLE inter-service transport. KV Store and Object Store available as optional utilities but NOT for inter-service communication
- **Database**: PostgreSQL 16 with database-per-tenant isolation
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
| Story-level work breakdown & dependency graph | implementation-planner | implementation-lead | Story ordering, batching, cross-service contracts |
| Story spec extraction | story-spec-extractor | implementation-planner | Story → implementation spec |
| Feature-level validation | feature-guardian | implementation-lead | Cross-story behavior coherence |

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

**Applies to all phases with review waves**: Architecture (Wave 3 reviewers), Detailed Design (if reviewers added), Implementation (Wave 5 reviewers), Testing (Wave 5 reviewers), Frontend (Wave 5 reviewers — already enforced in Wave 6 Resolution Loop).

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

**What "done" looks like for each story:**
- Application logic: implemented (not stubbed)
- Adapter logic: implemented with real SQL and NATS operations
- Tests: unit tests for domain + application, mock-boundary tests for adapters, story-level integration test
- The story's acceptance criteria are executable — running the tests demonstrates the behavior described in the AC

**Note on Phase-Specific Paths**: Rules #1–#14 reference `docs/architecture/` paths as the canonical example. Each phase overrides these paths for its own context. See each phase document for specific paths.

## Tech Stack Constraints (Non-Negotiable)
- **Go 1.26 PINNED** — ALL Go code, Dockerfiles, CI pipelines, and deployment artifacts MUST use Go 1.26. No older versions. `go.mod` must declare `go 1.26`. Dockerfile `GO_VERSION` arg must be `1.26`. CI `GO_VERSION` env must be `1.26.x`. Agents generating Go code or build files MUST enforce this.
- Go microservices only (no Node.js, no Python backend services)
- **EVENT-DRIVEN ARCHITECTURE** — ALL services are fully event-driven
- **NATS JetStream is the SOLE inter-service transport** — NO HTTP, NO gRPC between services, NO core NATS
  - **JetStream ONLY** — ALL NATS communication uses JetStream. No core NATS publish/subscribe/request-reply
  - **Pub/Sub with Queue Groups** — ALL subscribers use queue groups for load balancing across replicas
  - **Request-Reply via JetStream Reply Topics** — Requester publishes to target subject with `Reply-Subject` header set to `{requester_service}._reply.{correlation_id}`. Responder publishes response to that reply subject. Requester subscribes to `{service}._reply.>` on its own stream. NO `nc.Request()` or core NATS request-reply
  - **Per-Service Streams** — Each service owns a dedicated JetStream stream (e.g., `IDENTITY`, `NOTIFICATION`). Stream captures subjects: `["tenant.*.{service}.>", "{service}._reply.>"]`
  - **Auto-Stream Creation** — On startup, each service checks if its stream exists and creates it if not (idempotent `CreateStream` / `AddStream`)
  - **KV Store / Object Store** — Available as optional utilities (caches, feature flags, binary payloads) but NOT used for inter-service communication
- **HTTP is ONLY for the API Gateway → external clients** (ingress boundary). Services do NOT expose HTTP endpoints to each other
- **No gRPC anywhere** — all inter-service RPC patterns use NATS JetStream publish with reply topics
- **No core NATS** — `nc.Publish()`, `nc.Subscribe()`, `nc.Request()` are FORBIDDEN. All communication via JetStream APIs only (`js.Publish()`, `js.Subscribe()`, `js.PullSubscribe()`)
- PostgreSQL for ALL relational data (NOT MySQL, NOT MongoDB for primary data)
- AWS Cognito for authentication (already integrated)
- OPA for authorization policy enforcement (already integrated)
- Multi-tenant with hard data isolation (database-per-tenant — each tenant gets a separate PostgreSQL database)
- SOC2 + GDPR compliance required
- ArgoCD for GitOps deployments (preference)

### Event-Driven Mandate (ALL agents MUST enforce)
Every design, implementation, and testing agent MUST ensure:
1. **No service imports another service's package** — services communicate ONLY via NATS JetStream messages
2. **Every service boundary is a NATS subject** — inbound requests arrive via JetStream subscription (with queue group), outbound requests go via JetStream publish
3. **Domain events are first-class** — every state change publishes a domain event to JetStream
4. **API Gateway is the only HTTP entry point** — it translates external HTTP requests to NATS JetStream publish (with reply topic) and waits for response
5. **AsyncAPI 2.6 is the primary contract format** — OpenAPI is used ONLY for the API Gateway's external-facing endpoints
6. **Every agent that designs, implements, or tests inter-service communication MUST use NATS JetStream patterns exclusively**
7. **JetStream ONLY — No core NATS** — `nc.Publish()`, `nc.Subscribe()`, `nc.Request()` are FORBIDDEN. Only `js.Publish()`, `js.PublishMsg()`, `js.Subscribe()`, `js.QueueSubscribe()`, `js.PullSubscribe()` are allowed
8. **Per-service streams** — Each service owns exactly one JetStream stream. Stream name = `{SERVICE_NAME}` (UPPER_SNAKE_CASE). Subjects: `["tenant.*.{service}.>", "{service}._reply.>"]`
9. **Auto-stream creation on startup** — Every service MUST check/create its stream during initialization (idempotent). No reliance on external provisioning scripts for stream existence
10. **Request-Reply via JetStream reply topics** — Subject convention: `tenant.{id}.{service}.{entity}.request.{operation}`. Reply subject: `{requester_service}._reply.{correlation_id}`. Requester maintains a reply router subscribing to `{service}._reply.>` on its own stream
11. **All subscribers MUST use queue groups** — Ensures single-delivery across replicas. Queue group name = `{service}-{handler-name}`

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
| MT | Multi-tenancy strategy | Database-per-tenant (NOT row-level security). Each tenant gets a separate PostgreSQL database |
| SM | Service mesh | Kubernetes NetworkPolicy + cert-manager (NOT Istio). Simpler operational model |
| NS | NATS communication model | JetStream ONLY — no core NATS. Pub/Sub with queue groups, request-reply via JetStream reply topics (NOT `nc.Request()`). Per-service streams with auto-creation on startup |
| SN | Subject naming | `tenant.{tenant_id}.{service}.{entity}.{action}` — tenant first, service-scoped. Reply subjects: `{service}._reply.{correlation_id}` |
| ST | Stream topology | One stream per service (e.g., `IDENTITY` with subjects `["tenant.*.identity.>", "identity._reply.>"]`). Services consume from other service streams via filtered consumers |
| GV | Go version | Go 1.26 pinned — go.mod, Dockerfile GO_VERSION, CI GO_VERSION, all skills and agent references. No older versions permitted. |

## Adding New Agents
All new agents MUST follow the [Agent Creation Guide](AGENT-CREATION-GUIDE.md) and pass its Final Checklist before being added to the fleet.

## Adding New Skills
All new skills MUST follow the [Skill Creation Guide](SKILL-CREATION-GUIDE.md) and pass its Final Checklist.

## Pipeline Execution Order

```
Phase 1: Architecture Design
    ↓
    ├──────────────────────────────────────────────────┐
    ↓                                                  ↓
Phase 2: Detailed Design                    Phase 5: Frontend Development
    ↓                                                  ↓
Phase 3: Implementation (with TDD)          (produces src/frontend/, e2e/)
    ↓
Phase 4: Cross-Cutting Testing
    ↓                                                  ↓
    └──────────────────────────────────────────────────┘
                            ↓
                  Phase 6: Feedback & Self-Learning
                            ↓
                  Phase 7: Deployment (docker compose)
```

### Cross-Pipeline Contract Rule
- OpenAPI specs from Architecture phase (`docs/architecture/api/openapi-specs/`) are the **contract** between backend and frontend
- Frontend `api-hook-generator` generates TypeScript types from these specs
- If Implementation phase changes any API contract, it MUST update the OpenAPI spec and flag the change to `frontend-lead`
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
| Detailed Software Design | [phases/DETAILED-DESIGN-PHASE.md](phases/DETAILED-DESIGN-PHASE.md) |
| Software Implementation (with TDD) | [phases/IMPLEMENTATION-PHASE.md](phases/IMPLEMENTATION-PHASE.md) |
| Cross-Cutting Software Testing | [phases/TESTING-PHASE.md](phases/TESTING-PHASE.md) |
| Frontend Development | [phases/FRONTEND-PHASE.md](phases/FRONTEND-PHASE.md) |
| Feedback & Self-Learning | [phases/FEEDBACK-PHASE.md](phases/FEEDBACK-PHASE.md) |
| Deployment | [phases/DEPLOYMENT-PHASE.md](phases/DEPLOYMENT-PHASE.md) |

3. **Library First**: Always check `motadata-react-library` components before creating new ones. Use library components wherever possible. Never duplicate library functionality.

4. **Missing Component Logging**: When creating a project-level component that SHOULD exist in the library, append to `docs/frontend/missing-components-log.md` with: component name, location, reason, Radix primitive used, story reference, priority.

5. **Story Traceability**: Every page and component MUST trace back to a user story. Use `// [traces-to: US-XXX]` in source files.

6. **Accessibility Non-Negotiable**: WCAG 2.1 AA on every component. Keyboard navigation for all interactive elements. Focus management in modals/dialogs. Screen reader announcements for dynamic content. No color-only indicators.

7. **i18n All User-Facing Strings**: No hardcoded strings in components. All text through i18n. English + Hindi translations required.

8. **Dark/Light Mode**: Every component must work in both themes. Use semantic CSS variables, never hardcoded colors.

9. **File Size Limits**: Components max 400 lines, pages max 200 lines, Redux slices max 300 lines. Context summaries max 200 lines. Review reports max 500 lines. Test files max 400 lines.

10. **Review Agents Are Read-Only**: `simulated-ux-reviewer` and `simulated-frontend-lead` write ONLY to `docs/frontend/reviews/`. They never modify source code.

11. **No Library Modification**: Frontend agents NEVER modify files in `lib/motadata-react-library/`. Library is a read-only local dependency.

12. **Data Layer Enforcement**: Listing pages use DuckDB. Simple CRUD uses TanStack Query. UI state uses Redux. Auth tokens in memory only. `tenant_id` in every DuckDB query and table.

13. **Performance Standards**:
    - Every route uses `React.lazy()` + `Suspense`
    - Every async component has `Skeleton` loading state
    - Named imports only — no `import *`
    - Lists with 50+ items use virtualization
    - Search/filter inputs debounced (300ms)
    - No inline object/array creation in JSX props
    - WebSocket subscriptions cleaned up on unmount
    - TanStack Query hooks set explicit `staleTime` and `gcTime`

14. **Dependency Addition**: Follow the Dependency Decision Rule from `docs/FRONTEND-AGENT-FLEET-PLAN.md` §1. Every new dependency logged in decision-log.jsonl with package name, version, license, gzipped size, rationale.

### Frontend Ownership Matrix

| Domain | Owner | Consulted | Notes |
|---|---|---|---|
| Component hierarchy and page structure | ui-architect | page-generator | Foundation for all pages |
| Design token extraction (Figma) | figma-analyzer | theme-generator | Only when Figma link exists |
| Theme and CSS variable config | theme-generator | ui-architect | Dark/light mode |
| TypeScript API types and query hooks | api-hook-generator | state-architect | Consumes backend OpenAPI specs |
| Redux store structure and slices | state-architect | page-generator | Client-side UI state only |
| DuckDB schema and queries | state-architect | page-generator | Local data layer |
| SyncManager (WebSocket → DuckDB bridge) | state-architect | websocket-handler | Version tracking, conflict resolution |
| Translation keys and files | i18n-generator | page-generator | All user-facing strings |
| Frontend test strategy and per-story TDD contracts | frontend-test-planner | ui-architect, frontend-test-spec-generator | Wave 1.5 — per-story test contracts from AC |
| Frontend story spec extraction | frontend-story-spec-extractor | frontend-test-planner, component-generator | Wave 3B — story → frontend impl spec |
| TDD test specifications (RED phase, per story) | frontend-test-spec-generator | frontend-test-planner, component-generator, page-generator, form-generator | Wave 3B — failing tests per story AC |
| Feature-level frontend validation | frontend-feature-guardian | frontend-lead, component-generator | At feature boundaries — cross-story coherence |
| Page-level React components (SCAFFOLD + STORY GREEN) | page-generator | component-generator | Scaffold once, then per-story GREEN |
| Project-level components (SCAFFOLD + STORY GREEN) | component-generator | page-generator | Scaffold once, then per-story GREEN |
| Form schemas and validation (SCAFFOLD + STORY GREEN) | form-generator | page-generator | Zod in scaffold, per-story RHF wiring |
| WebSocket implementation | websocket-handler | state-architect | Real-time features |
| Test gap-filling + E2E tests | frontend-test-generator | frontend-test-spec-generator | Wave 4 — fills to 85%+ coverage |
| Code quality review | frontend-code-reviewer | ALL | Read-only review |
| Accessibility audit | a11y-auditor | frontend-code-reviewer | Read-only audit |
| ESLint, Prettier, TypeScript config | frontend-build-config | frontend-code-reviewer | Code quality tooling |
| CI pipeline and Dockerfile | frontend-build-config | frontend-lead | Deployment artifacts |
| Guardrail scripts (frontend) | frontend-build-config | frontend-code-reviewer | Automated quality gates |
| Frontend project initialization | frontend-scaffolder | frontend-build-config | One-time setup, skips if exists |
| Nginx & deployment configuration | frontend-build-config | frontend-scaffolder | Nginx, docker-compose, deployment-spec |
| E2E test infrastructure | frontend-test-generator | frontend-build-config | Playwright config, mocks, fixtures, smoke tests |
| Full E2E CI pipeline | frontend-build-config | frontend-test-generator | docker-compose.e2e.yml, e2e-full.yml |
| Final frontend report | frontend-lead | ALL | Only writer of FRONTEND-REPORT.md |

### Frontend Wave Model

```
Wave 0 (Project Setup — sequential, REQUIRED):
  └── frontend-scaffolder   [REQUIRED] Project init, folder structure, entry points, providers
                             Skips if project already initialized

Wave 1 (Design Analysis — sequential/parallel):
  ├── ui-architect          [REQUIRED] Component hierarchy, routing, state strategy
  └── figma-analyzer        [OPTIONAL] Only if Figma link provided

Wave 1.5 (Test Planning — after Wave 1, REQUIRED — SPEC-DRIVEN):
  └── frontend-test-planner [REQUIRED] Per-STORY TDD test contracts from user story AC
                             Produces: per-story test contracts, story-frontend-map.json,
                             story-batches.json, per-feature contracts, traceability matrix

Wave 2 (Foundation — parallel, after Wave 1.5 completes):
  ├── theme-generator       Theme tokens, dark/light mode setup
  ├── api-hook-generator    TypeScript types + TanStack Query hooks from OpenAPI
  ├── state-architect       Redux slices, DuckDB schemas, SyncManager config
  ├── i18n-generator        Translation infrastructure + string extraction
  └── frontend-build-config ESLint, Prettier, TS config, CI, Docker, nginx, deployment spec, guardrails

Wave 3A (Feature Scaffolds — parallel across features):
  ├── websocket-handler     WebSocket connection setup (conditional)
  └── For each feature (parallel):
      component-generator + page-generator + form-generator (SCAFFOLD mode)
        → Types/props/interfaces for ALL stories in the feature, placeholder rendering

Wave 3B (Story-by-Story TDD — ordered by dependency, parallel within batches):
  For each story batch (from docs/frontend/test-plan/story-batches.json):
    For each story in batch (parallel):
      1. frontend-story-spec-extractor → extract frontend implementation spec
      2. frontend-test-spec-generator (RED) → Vitest + RTL tests from story AC
         → Tests COMPILE but FAIL, every test: // [traces-to: story-id/TS-XX]
      3. component-generator + page-generator + form-generator (STORY GREEN)
         → Implement ONLY this story's behavior, // [traces-to: story-id] in every file
      4. frontend-lead (VERIFY) → npx vitest run (story + regression check)
      5. if FAIL → GREEN agents fix (max 2 retries), else flag BLOCKED & continue

    At feature boundaries (all stories in feature done):
      frontend-feature-guardian → validate cross-story behavior, verdict PASS/NEEDS-FIX/BLOCKED

Wave 4 (Quality + Gap-Filling + Build Verification + Guardrails — parallel then sequential):
  ├── frontend-test-generator   Gap-fill to 85%+ coverage + E2E (Playwright) + smoke tests + mocks
  ├── frontend-code-reviewer    Code review (7 categories, scored)
  ├── a11y-auditor              WCAG 2.1 AA accessibility audit
  └── frontend-guardrails       Automated: tsc, eslint, vitest, coverage, bundle, license, secrets,
                                 build verification (vite build → dist/), E2E smoke (Playwright mocked),
                                 import-check (library import validation), i18n-check (translation key cross-reference)

Wave 5 (Reviews — parallel, READ-ONLY):
  ├── simulated-ux-reviewer       Design fidelity, usability, responsive behavior
  └── simulated-frontend-lead     React idioms, performance, state management, architecture

Wave 6 (Resolution Loop — MANDATORY per CLAUDE.md Rule #13 — iterate until ALL findings zero):
  └── frontend-lead runs Review-Fix Resolution Loop:
      9.1: Parse all .findings.json from reviewers (structured JSON output)
      9.2: Check exit: total_findings == 0 → done; iteration >= 5 → stuck
      9.3: Route findings to fix agents by fix_agent field (parallel)
      9.4: Re-run guardrails (tsc, vitest, build, lint)
      9.5: Re-run ALL 4 review agents (produce new .findings.json)
      9.6: Track progress — if findings not decreasing for 2 iterations → stuck
      9.7: Loop back to 9.2
      → Writes FRONTEND-REPORT.md with resolution loop summary
```

### Frontend Skills
| Skill | Purpose | Primary Users |
|---|---|---|
| `/design-system` | Motadata React Library catalog, props API, variants, usage patterns | ALL frontend agents |
| `/frontend-tdd-patterns` | Frontend TDD cycle: skeleton→RED→GREEN→VERIFY, test contracts, assertion-first | frontend-test-planner, frontend-test-spec-generator, component-generator, page-generator, form-generator |
| `/react-component-patterns` | React 18+ patterns: forwardRef, composition, Suspense, lazy | component-generator, page-generator |
| `/tailwind-cva-patterns` | Tailwind `mdt-` prefix, CVA variants, `cn()`, dark mode | component-generator, theme-generator |
| `/tanstack-query-patterns` | Query/mutation hooks, cache invalidation, optimistic updates | api-hook-generator |
| `/react-hook-form-zod` | Form setup, Zod schemas, field arrays, validation timing | form-generator |
| `/redux-toolkit-patterns` | Slice design, selectors, listener middleware, persistence | state-architect |
| `/react-router-patterns` | Route config, nested layouts, lazy routes, guards | page-generator, ui-architect |
| `/duckdb-patterns` | DuckDB WASM init, table schemas, batch inserts, sync_metadata | state-architect, page-generator |
| `/websocket-patterns` | Connection lifecycle, reconnect, heartbeat, event routing | websocket-handler, state-architect |
| `/vitest-rtl-patterns` | Component testing, userEvent, async testing, mocks, coverage | frontend-test-spec-generator, frontend-test-generator |
| `/playwright-e2e-patterns` | POM pattern, fixtures, network mocking, visual regression | frontend-test-generator |
| `/frontend-a11y-patterns` | WCAG 2.1 AA checklist, ARIA patterns, focus management | frontend-test-planner, a11y-auditor, frontend-code-reviewer |
| `/frontend-security-patterns` | XSS prevention, CSP, token handling, input sanitization | frontend-code-reviewer |
| `/frontend-review-criteria` | Review checklist, scoring rubric, verdict rules | simulated-ux-reviewer, simulated-frontend-lead |
| `/figma-to-code` | Figma MCP extraction, design token mapping, component matching | figma-analyzer |
| `/i18n-patterns` | Translation keys, pluralization, date/number formatting, lazy loading | i18n-generator |
| `/library-sop` | Library SOP: export verification process (read dist/index.d.ts), import rules, Tailwind preset, hallucination prevention | ALL frontend agents that generate or review code |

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

docs/frontend/
  ├── context/                  — SHARED: Agent context summaries
  ├── decisions/                — SHARED: Decision log (append-only)
  ├── test-plan/                — Frontend test planning (frontend-test-planner output)
  │   ├── master-test-plan.md       — Test scope matrix, entry/exit criteria
  │   ├── traceability-matrix.md    — Acceptance criteria to test mapping
  │   ├── mock-data-shapes.md       — Mock data definitions for test setup
  │   └── per-feature/              — Per-feature TDD test contracts
  ├── reviews/                  — Review agent outputs (code review, a11y, UX, lead)
  │   ├── *-<story-id>.md            — Human-readable review reports
  │   └── *-<story-id>.findings.json — Machine-parseable findings for Resolution Loop
  ├── state/                    — Run manifest & workflow state (managed by frontend-lead)
  ├── state/runs/               — ARCHIVE: Previous run manifests
  ├── design-specs/             — Figma design specs (when available)
  ├── contracts/                — Shared contracts (exact export names from Wave 2 → Wave 3)
  │   ├── state-architect.json       — Redux selectors, actions, DuckDB queries
  │   ├── api-hook-generator.json    — Hook names, type names, query keys
  │   ├── i18n-generator.json        — Namespace names, top-level keys
  │   └── frontend-contracts.json    — Merged contract (frontend-lead generates after Wave 2)
  ├── missing-components-log.md — Components created that should be in library
  └── FRONTEND-REPORT.md        — Final synthesis (frontend-lead only)

scripts/guardrails/frontend/       — Frontend guardrail scripts (tsc, eslint, vitest, coverage, bundle, license, secrets, import-check, i18n-check)

nginx.conf                          — Nginx SPA configuration (security headers, caching, proxy)
docker-compose.frontend.yml         — Frontend-only Docker Compose
docker-compose.e2e.yml              — Full-stack E2E Docker Compose (frontend + backend + DB + NATS)
docs/frontend/deployment-spec.md    — Frontend deployment specification for backend/DevOps integration
```

---

## Feedback & Self-Learning Phase

### Purpose
Closes the feedback loop across all 5 development phases. Collects agent telemetry, traces defects to root causes, detects recurring patterns, and applies safe improvements to agent prompts, skills, and guardrails for the next run. This makes the system self-learning — each run improves the next.

### Phase Input
All outputs from Architecture, Detailed Design, Implementation, Testing, and Frontend phases:
- `docs/architecture/ARCHITECTURE.md`, `docs/detailed-design/DETAILED-DESIGN.md`, `docs/implementation/IMPLEMENTATION-REPORT.md`, `docs/testing/TESTING-REPORT.md`, `docs/frontend/FRONTEND-REPORT.md`
- `docs/*/decisions/decision-log.jsonl` — all decision logs (including `docs/frontend/decisions/`)
- `docs/testing/defects/defect-log.jsonl` — defect data
- `docs/*/reviews/` — all review findings
- `.feedback/metrics/agent-telemetry.jsonl` — agent performance data
- `.feedback/learning/baselines/` — previous run baselines (if any)

### Phase Output
- `.feedback/metrics/agent-telemetry.jsonl` — per-agent quality scores
- `.feedback/learning/backpatch-log.jsonl` — cross-phase defect traces
- `.feedback/learning/improvement-plan.md` — categorized improvements
- `.feedback/learning/knowledge-base/` — persistent learning data
- `.feedback/learning/baselines/` — updated quality/coverage/performance baselines
- `.feedback/learning/evolution-report-<run_id>.md` — what was learned, applied, proposed
- Prompt patches applied to `.claude/agents/` (append-only `## Learned Patterns`)
- New skills auto-created in `.claude/skills/` (when confidence=high, 2+ run occurrences)

### Phase Rules

1. **Telemetry Logging**: Append to `.feedback/metrics/agent-telemetry.jsonl` with schema:
   ```json
   {"run_id":"<uuid>","phase":"<phase>","agent":"<name>","wave":<N>,"timestamp":"<ISO>","metrics":{"duration_seconds":<N>,"output_files_count":<N>,"decisions_logged":<N>,"communications_logged":<N>,"events_logged":{"major":<N>,"minor":<N>,"info":<N>},"failures_logged":<N>,"refactors_logged":<N>,"retries":<N>,"status":"completed|failed|degraded","review_findings":{"critical":<N>,"high":<N>,"medium":<N>,"low":<N>},"guardrail_results":{"passed":<N>,"failed":<N>,"skipped":<N>},"communication_health":{"sent":<N>,"received":<N>,"unresolved_assumptions":<N>,"escalations":<N>,"avg_response_status":"resolved|pending|ignored"},"failure_recovery":{"total_failures":<N>,"recovered":<N>,"unrecovered":<N>},"refactor_ratio":<0.0-1.0>,"quality_score":<0.0-1.0>}}
   ```

2. **Quality Score Formula (Enhanced)**:
   ```
   quality_score = completeness(20%) + review_severity(25%) + guardrail_pass(15%)
                 + rework(15%) + communication_health(10%) + failure_recovery(10%)
                 + downstream_impact(5%)
   ```
   New components:
   - **Communication Health (10%)**: 1.0 = all assumptions resolved, zero ignored messages; 0.0 = 3+ unresolved assumptions or ignored escalations
   - **Failure Recovery (10%)**: 1.0 = all failures recovered; 0.5 = partial recovery; 0.0 = unrecovered failures that blocked downstream agents
   - **Refactor Ratio**: Tracked in telemetry but NOT part of the score formula — used for trend analysis only

3. **Backpatch Logging**: Cross-phase defect traces appended to `.feedback/learning/backpatch-log.jsonl`:
   ```json
   {"id":"BP-<NNN>","run_id":"<uuid>","source_phase":"testing","source_agent":"<finder>","target_phase":"<origin>","target_agent":"<should-have-prevented>","defect_id":"<DEF-NNN>","root_cause":"<why>","escape_reason":"<why-missed>","severity":"critical|high","status":"open|addressed"}
   ```

4. **Safe Improvement Application**:
   - Auto-apply: Append learned patterns to agents (high confidence only), create new skills (2+ run occurrences), create new guardrails (high confidence)
   - Propose only: Modify existing prompts, change thresholds, process changes
   - Never: Remove agents, skills, guardrails, or existing instructions

5. **Safety Limits (per run)**: Max 10 prompt patches, max 3 new skills, max 2 new guardrails. Require 2+ run pattern occurrence for auto-apply (except CRITICAL severity). Reset baselines every 5 runs.

6. **Read-Only for Phase Outputs**: Feedback agents read phase artifacts but never modify them. Only the learning-engine may append to agent files' `## Learned Patterns` section.

### Feedback Ownership Matrix

| Domain | Owner | Consulted | Notes |
|---|---|---|---|
| Agent telemetry & quality scores | metrics-collector | ALL lead agents | Per-wave scoring |
| Phase retrospectives | phase-retrospector | ALL lead agents | End-of-phase analysis |
| Defect root-cause tracing | root-cause-tracer | defect-analyzer | Backward tracing |
| Improvement planning | improvement-planner | root-cause-tracer, phase-retrospector | Categorized action items |
| Cross-run learning & evolution | learning-engine | improvement-planner, baseline-manager | Auto-applies safe improvements |
| Baseline management | baseline-manager | learning-engine | Quality/coverage/perf baselines |

### Feedback Wave Model

```
Wave 1 (Telemetry — after each phase):
  └── metrics-collector            → Quality scores per agent, wave summaries

Wave 2 (Phase Retrospective — after each phase):
  └── phase-retrospector           → Pattern analysis, improvement suggestions

Wave 3 (Cross-Phase Analysis — after testing phase):
  ├── root-cause-tracer            → Defect origin tracing, backpatch log
  └── improvement-planner          → Categorized improvements, prompt patches

Wave 4 (Learning & Evolution — end of pipeline):
  ├── learning-engine              → Apply safe improvements, detect cross-run patterns
  └── baseline-manager             → Update baselines, detect regressions
```

### Feedback Skills
| Skill | Purpose | Primary Users |
|---|---|---|
| `/feedback-analysis` | Quality scoring, pattern detection, root-cause tracing, baseline comparison | metrics-collector, root-cause-tracer, learning-engine |

### Feedback Directory Reference
```
.feedback/metrics/agent-telemetry.jsonl           — Agent quality scores (append-only)
.feedback/learning/backpatch-log.jsonl            — Cross-phase defect traces (append-only)
.feedback/learning/improvement-plan.md            — Current improvement items
.feedback/learning/root-cause-analysis.md         — Root-cause summary
.feedback/learning/knowledge-base/                — Persistent learning data
  agent-performance.jsonl                    — Agent scores across runs
  defect-patterns.jsonl                      — Recurring defect patterns
  communication-patterns.jsonl               — Communication health across runs
  failure-patterns.jsonl                     — Failure and recovery patterns across runs
  refactor-patterns.jsonl                    — Refactor ratios and triggers across runs
  skill-effectiveness.jsonl                  — Skill usage and impact
  prompt-evolution-log.jsonl                 — History of prompt changes
.feedback/learning/baselines/                     — Quality/coverage/perf baselines
  quality-baselines.json
  coverage-baselines.json
  performance-baselines.json
  regression-report.md
.feedback/learning/evolution/                     — Proposed and applied improvements
  prompt-patches/<agent>.md                  — Prompt patches per agent
  skill-candidates/<skill>.json              — Skills identified as needed
  guardrail-candidates/<guardrail>.json      — Guardrails identified as needed
scripts/feedback/                            — Feedback pipeline scripts
```
All phase documents inherit rules #1–#14 from this file. Phase-specific additions override paths (e.g., `docs/frontend/decisions/` instead of `docs/architecture/decisions/`).
All phase documents inherit rules #1–#14 from this file. Phase-specific additions override paths (e.g., `docs/frontend/decisions/` instead of `docs/architecture/decisions/`).
