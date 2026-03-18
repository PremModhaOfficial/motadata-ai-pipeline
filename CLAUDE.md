# Motadata Multi-Agent Fleet

## Project Context
Multi-tenant SaaS platform built on:

**Backend:**
- **Language**: Go 1.22+ microservices
- **Architecture**: Fully event-driven — ALL inter-service communication via NATS JetStream
- **Orchestration**: AWS EKS with Kubernetes NetworkPolicy + cert-manager
- **Messaging**: NATS JetStream (pub/sub, request-reply, KV store, object store) — the SOLE inter-service transport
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
Every agent MUST append to `docs/architecture/decisions/decision-log.jsonl`. Six entry types exist:

**Decision entries** (for every architectural decision):
```json
{"run_id":"<from-run-manifest>","type":"decision","timestamp":"<ISO-8601>","agent":"<agent-name>","phase":"<decomposition|api-design|infrastructure|database|patterns|review>","decision":"<what was decided>","rationale":"<why this over alternatives>","alternatives_considered":["<alt1>","<alt2>"],"trade_offs":"<what is sacrificed>","confidence":"<high|medium|low>","status":"<success|failed|retried|degraded>","context":"<input that led to this>","impacts":["<affected-agents-or-artifacts>"],"reversibility":"<easy|moderate|hard|irreversible>","tags":["<tag1>","<tag2>"]}
```

**Lifecycle entries** (at agent start AND completion/failure):
```json
{"run_id":"<from-run-manifest>","type":"lifecycle","timestamp":"<ISO-8601>","agent":"<agent-name>","event":"<started|completed|failed|retried>","wave":"<1|2|3>","outputs":["<list-of-files-written>"],"duration_seconds":"<elapsed>","error":"<error-description-if-failed>"}
```

**Communication entries** (for every meaningful agent-to-agent exchange):
```json
{"run_id":"<from-run-manifest>","type":"communication","timestamp":"<ISO-8601>","from_agent":"<sender>","to_agent":"<recipient|*>","wave":"<N>","channel":"<message|context-file|escalation>","severity":"<critical|high|normal|low>","topic":"<short subject>","content_summary":"<1-2 sentence summary>","references":["<file-paths-or-decision-ids>"],"requires_response":true,"response_status":"<pending|acknowledged|resolved|ignored>","tags":["<assumption|conflict|dependency|blocker>"]}
```
Log when: sending/receiving task assignments, escalations, conflict reports, assumption notifications, cross-agent dependency requests, and review relay messages. Do NOT log trivial status pings.

**Event entries** (for major/minor happenings during agent work):
```json
{"run_id":"<from-run-manifest>","type":"event","timestamp":"<ISO-8601>","agent":"<agent-name>","wave":"<N>","severity":"<major|minor|info>","category":"<input-read|output-write|validation|compilation|test-run|tool-call|dependency-resolution|assumption|skip|retry|workaround>","title":"<short description>","detail":"<what happened and why>","artifacts":["<files-read-or-written>"],"duration_ms":null,"outcome":"<success|warning|error|skipped>","parent_event_id":"<optional, for nested events>"}
```
Log when: reading critical inputs, writing outputs, running validations/compilations/tests, resolving dependencies, making assumptions, skipping optional work, retrying after errors, or applying workarounds. Use `severity: "major"` for events that change the agent's approach; `"minor"` for routine progress; `"info"` for context.

**Failure entries** (for rich failure context — replaces sparse lifecycle errors):
```json
{"run_id":"<from-run-manifest>","type":"failure","timestamp":"<ISO-8601>","agent":"<agent-name>","wave":"<N>","failure_type":"<timeout|missing-input|validation-error|compilation-error|test-failure|dependency-failure|tool-error|resource-limit>","severity":"<critical|high|medium|low>","title":"<short description>","detail":"<what failed and why>","error_output":"<first 500 chars of error output>","partial_outputs":["<files-written-before-failure>"],"attempted_recovery":"<none|retry|fallback|skip|manual>","recovery_successful":null,"blocked_agents":["<agents-waiting-on-this>"],"root_cause_hint":"<agent's best guess at why>","related_decision_id":"<if failure relates to a logged decision>"}
```
Log when: any operation fails (compilation, test run, file read, tool call, timeout). Always log BEFORE attempting recovery so the failure is captured even if recovery succeeds. The lifecycle `"event":"failed"` entry is still required for agent-level failures; failure entries provide granular detail for individual operations within an agent's run.

**Refactor entries** (for post-review/post-failure changes):
```json
{"run_id":"<from-run-manifest>","type":"refactor","timestamp":"<ISO-8601>","agent":"<agent-name>","wave":"<N>","trigger":"<review-finding|test-failure|guardrail-failure|escalation|self-improvement>","trigger_source":"<agent-or-script that triggered this>","trigger_reference":"<finding-id|defect-id|guardrail-name>","files_changed":["<modified-files>"],"change_summary":"<what was changed>","before_state":"<brief description of old approach>","after_state":"<brief description of new approach>","severity":"<major|minor>","confidence":"<high|medium|low>","regression_risk":"<none|low|medium|high>"}
```
Log when: modifying outputs after a review finding, fixing code after a test failure, updating artifacts after a guardrail failure, or changing approach after an escalation. This distinguishes initial work from rework and enables the feedback loop to measure rework ratios and trace review effectiveness.

### Entry Limits (per agent per run)

| Type | Limit | Rationale |
|---|---|---|
| `decision` | 15 | Architectural/design choices — consolidate minor ones |
| `lifecycle` | Unlimited | Agent start/end/retry — low volume |
| `communication` | 20 | Cap chattiness — log meaningful exchanges only |
| `event` | 30 (max 10 major, 20 minor/info) | Most granular type — cap to prevent noise |
| `failure` | 10 | Failures should be exceptional |
| `refactor` | 10 | Typically one per review finding |

The `run_id` is generated by `architecture-lead` and stored in `docs/architecture/state/run-manifest.json`. ALL agents MUST read the run_id from the manifest before logging.

### 2. Context Sharing — Read before work, write when done
- BEFORE starting: Read ALL files in `docs/architecture/context/`
- AFTER completing: Write a summary to `docs/architecture/context/<your-name>-summary.md`
- Context summaries should be concise but complete enough for downstream agents to work without reading your full output

### 3. Output Ownership — Agents own their directories
- Each agent writes ONLY to its designated output directory
- Never modify another agent's output files
- The architecture-lead is the ONLY agent that writes `docs/architecture/ARCHITECTURE.md`

### 4. Communication Protocol
- Use Teammate inbox messages for status updates and findings
- Use file system (context directory) for sharing artifacts
- Escalate conflicts and blockers to architecture-lead immediately
- Prefix urgent messages with "ESCALATION:" or "BLOCKER:"
- **Log every meaningful communication** as a `"type":"communication"` entry in the decision log. This includes: task assignments, escalations, conflict reports, assumption notifications, dependency requests, and review relays. Trivial status pings ("still working") do NOT need logging.

### 5. Review Agents are READ-ONLY
- Simulated human-role agents (CTO, Security, SRE, Tech Lead, Product Owner) produce reviews
- They NEVER modify design artifacts — only write to `docs/architecture/reviews/`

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

If an agent needs to make a decision in a domain it does NOT own, it MUST:
1. Document its assumption explicitly in its output
2. Flag it in its context summary as "ASSUMPTION — pending [owner] confirmation"
3. Send a message to the owning agent via architecture-lead

### 8. Conflict Resolution Protocol
When two agents produce incompatible outputs:
1. The agent that discovers the conflict sends an "ESCALATION: CONFLICT" message to `architecture-lead`
2. `architecture-lead` reads both positions and decides based on the ownership matrix
3. `architecture-lead` logs the resolution as a decision entry with `"tags": ["conflict-resolution"]`
4. The non-owning agent updates its output to align
5. If architecture-lead cannot resolve, it flags the conflict as an open question in `ARCHITECTURE.md`

### 9. State Management & Checkpointing
- `architecture-lead` MUST maintain `docs/architecture/state/run-manifest.json` throughout the run
- The manifest tracks: run_id, wave status, agent status, timestamps, and outputs per agent
- After EACH wave completes, architecture-lead writes a checkpoint to the manifest
- If a session restarts, architecture-lead MUST read the manifest first:
  - If `status` is `"in-progress"` → resume from the last completed checkpoint
  - If `status` is `"completed"` → archive it per rule #12, then start fresh
- Agents MUST NOT overwrite their context summaries without appending a `## Revision History` section noting what changed and why

### 10. Error Recovery & Graceful Degradation
- **Agent failure**: If an agent fails or times out, architecture-lead logs a lifecycle `"event":"failed"` entry and assesses whether to retry or proceed without that agent's output
- **Retry policy**: Maximum 1 retry per agent. On second failure, mark as degraded and proceed
- **Partial success**: Wave 2 proceeds to Wave 3 if system-decomposer (Wave 1) completed AND at least 2 of 4 Wave 2 agents completed. Missing outputs are noted as gaps in ARCHITECTURE.md
- **Cleanup before retry**: Before re-running an agent, archive its previous outputs by renaming files with a `.prev` suffix (e.g., `api-summary.md` → `api-summary.md.prev`)
- **No silent failures**: Every failure MUST be logged as a lifecycle entry with an `"error"` description

### 11. Resource Limits
- **Context summary files**: MUST be under 200 lines. If more detail is needed, reference the full output file
- **Schema/spec files**: MUST be under 500 lines per service. Split into multiple files if larger
- **Decision log**: Each agent should log no more than 15 decision entries per run. Consolidate minor decisions into grouped entries
- **Iteration cap**: architecture-lead's review→rework loop (Step 8) runs a MAXIMUM of 2 iterations. After that, log unresolved issues as open questions and proceed to synthesis
- **Wave 2 timeout**: If a Wave 2 agent has not written its context summary within a reasonable period, architecture-lead proceeds with available data and logs a degraded status

### 12. Observability & Run Isolation
- Every run MUST have a unique `run_id` (UUID v4), generated by architecture-lead at session start
- ALL log entries (decision + lifecycle) MUST include the `run_id`
- The run manifest (`docs/architecture/state/run-manifest.json`) serves as the single source of truth for run status
- Before starting a new run, architecture-lead MUST check for an existing manifest:
  - If status is "completed" → archive it to `docs/architecture/state/runs/<run_id>/manifest.json` and start fresh
  - If status is "in-progress" → resume from the last checkpoint
- Agents MUST timestamp their context summary files with a `<!-- Generated: ISO-8601 | Run: run_id -->` comment at the top

**Note on Phase-Specific Paths**: Rules #1–#12 above reference `docs/architecture/` paths as the canonical example. Each subsequent phase section overrides these paths for its own context. When a phase says "All rules from the Architecture phase (#1–#12) apply equally," substitute that phase's directory paths (e.g., `docs/frontend/decisions/` instead of `docs/architecture/decisions/`). See each phase's Rule #1 and #2 for the specific paths.

## Tech Stack Constraints (Non-Negotiable)
- Go microservices only (no Node.js, no Python backend services)
- **EVENT-DRIVEN ARCHITECTURE** — ALL services are fully event-driven
- **NATS JetStream is the SOLE inter-service transport** — NO HTTP, NO gRPC between services
  - Pub/Sub for event broadcasting (domain events, notifications, audit)
  - Request-Reply for synchronous queries between services (replaces gRPC/REST inter-service calls)
  - KV Store for lightweight shared state (caches, feature flags)
  - Object Store for binary/large payloads
- **HTTP is ONLY for the API Gateway → external clients** (ingress boundary). Services do NOT expose HTTP endpoints to each other
- **No gRPC anywhere** — all inter-service RPC patterns use NATS request-reply
- PostgreSQL for ALL relational data (NOT MySQL, NOT MongoDB for primary data)
- AWS Cognito for authentication (already integrated)
- OPA for authorization policy enforcement (already integrated)
- Multi-tenant with hard data isolation (database-per-tenant — each tenant gets a separate PostgreSQL database)
- SOC2 + GDPR compliance required
- ArgoCD for GitOps deployments (preference)

### Event-Driven Mandate (ALL agents MUST enforce)
Every design, implementation, and testing agent MUST ensure:
1. **No service imports another service's package** — services communicate ONLY via NATS messages
2. **Every service boundary is a NATS subject** — inbound requests arrive via NATS subscription, outbound requests go via NATS publish/request
3. **Domain events are first-class** — every state change publishes a domain event to NATS
4. **API Gateway is the only HTTP entry point** — it translates external HTTP requests to NATS request-reply and returns responses
5. **AsyncAPI 2.6 is the primary contract format** — OpenAPI is used ONLY for the API Gateway's external-facing endpoints
6. **Every agent that designs, implements, or tests inter-service communication MUST use NATS patterns exclusively**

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

## Adding New Agents
All new agents MUST follow the [Agent Creation Guide](docs/AGENT-CREATION-GUIDE.md) and pass its Final Checklist before being added to the fleet. The guide enforces all rules below (#1–#12) and prevents the 7 multi-agent anti-patterns.

## Adding New Skills
All new skills MUST follow the [Skill Creation Guide](docs/SKILL-CREATION-GUIDE.md) and pass its Final Checklist. Skills provide reusable domain knowledge that agents invoke during their work.

## Pipeline Execution Order

The system runs phases in this order. Frontend depends on Architecture outputs (OpenAPI specs, entity models) but NOT on Detailed Design, Implementation, or Testing. Backend and Frontend can run in parallel after Architecture completes.

```
Phase 1: Architecture Design
    ↓
    ├──────────────────────────────────────────────────┐
    ↓                                                  ↓
Phase 2: Detailed Design                    Phase 5: Frontend Development
    ↓                                                  ↓
Phase 3: Implementation (with TDD)          (produces src/frontend/, e2e/)
    │  ├── Wave 0: Planning (implementation-planner + test-planner)
    │  ├── Wave 1: Foundations (SDK, migrations, build config)
    │  ├── Wave 1.5: SDK Verification Gate
    │  ├── Wave 2: Per-Service TDD (skeleton → RED → GREEN → VERIFY)
    │  ├── Wave 3-6: Quality, guardrails, reviews, resolution
    ↓
Phase 4: Cross-Cutting Testing (slimmed — no test-planner, unit-test-agent fills gaps)
    │  ├── Wave 1: Test data + Contract tests
    │  ├── Wave 2: Integration, E2E, Performance, Security, Unit gap-fill
    │  ├── Wave 3-6: Mutation, guardrails, reviews, resolution
    ↓                                                  ↓
    └──────────────────────────────────────────────────┘
                            ↓
                  Phase 6: Feedback & Self-Learning
                  (reads ALL phase outputs)
```

**Key changes from original pipeline:**
1. **test-planner runs in Implementation Wave 0** (before code), not Testing Wave 1
2. **TDD cycle in Implementation Wave 2**: skeleton → failing tests → implementation → verify → fix loop
3. **New agents**: `implementation-planner` (work breakdown), `test-spec-generator` (TDD red phase)
4. **Testing phase is slimmed**: focuses on cross-cutting concerns (E2E, perf, security, contracts)
5. **Blocked services flag-and-continue**: failed TDD cycles don't halt the phase but block the final report

### Cross-Pipeline Contract Rule
- OpenAPI specs from Architecture phase (`docs/architecture/api/openapi-specs/`) are the **contract** between backend and frontend
- Frontend `api-hook-generator` generates TypeScript types from these specs
- If Implementation phase changes any API contract, it MUST update the OpenAPI spec in `docs/architecture/api/openapi-specs/` and flag the change to `frontend-lead`
- Frontend guardrail `api-contract-check` validates generated TypeScript types against the OpenAPI specs

## Skill-Agent Mapping

### How Agents Use Skills
1. Skills are automatically discovered when their description matches the agent's task context
2. Agents list their relevant skills in their `## Skills` section
3. Agents invoke `/skill-name` when they need specific domain guidance
4. Skills are passive knowledge — they inform decisions but don't produce output files

### Cross-Phase Skills (used by ALL agents)
| Skill | Purpose | Primary Users |
|---|---|---|
| `/decision-logging` | Decision & lifecycle log format, entry limits | All agents |
| `/context-summary-writing` | Context summary format, 200-line limit, revision history | All design agents |
| `/lifecycle-events` | Startup, completion, failure protocols | All agents |
| `/conflict-resolution` | Ownership matrix lookup, escalation format | Wave 2 agents, leads |
| `/multi-tenancy-patterns` | TenantID, database-per-tenant, NATS subjects, context propagation | All design agents |

### Architecture Phase Skills
| Skill | Purpose | Primary Users |
|---|---|---|
| `/ddd-decomposition` | Bounded contexts, service boundaries, aggregates | system-decomposer, architecture-lead |
| `/openapi-spec-design` | OpenAPI 3.1 for API Gateway external endpoints ONLY | api-designer |
| `/asyncapi-nats-design` | AsyncAPI 2.6, NATS subjects, streams, consumers — PRIMARY contract format | api-designer, infrastructure-architect, sdk-designer, interface-designer |
| `/aws-infrastructure-design` | EKS, VPC, RDS, ElastiCache, cost estimation | infrastructure-architect, simulated-cto, simulated-sre |
| `/postgresql-schema-design` | Table template, data types, indexing, naming | database-architect, data-model-designer, simulated-dba |
| `/security-threat-modeling` | STRIDE per service, risk scoring, mitigations | simulated-security-architect, simulated-security-engineer |

### Detailed Design Phase Skills
| Skill | Purpose | Primary Users |
|---|---|---|
| `/go-hexagonal-architecture` | Package structure, ports/adapters, DI wiring | component-designer, simulated-senior-developer |
| `/go-struct-interface-design` | Struct tags, constructors, interface naming, godoc | component-designer, interface-designer |
| `/go-error-handling-patterns` | AppError hierarchy, wrapping, sentinel errors | sdk-designer, interface-designer, component-designer |
| `/go-concurrency-patterns` | Worker pools, channels, graceful shutdown | concurrency-designer, sdk-designer |
| `/postgresql-rls-migration` | Database-per-tenant provisioning, golang-migrate files, zero-downtime | data-model-designer, simulated-dba |
| `/sdk-library-design` | Functional options, SDK boundaries, init ordering | sdk-designer, component-designer |
| `/workflow-state-machine-design` | State machine lifecycle, guards, side effects | algorithm-designer, component-designer |
| `/dto-validation-design` | DTO structs, validation tags, response envelope | interface-designer, api-designer |

### Review & Validation Skills
| Skill | Purpose | Primary Users |
|---|---|---|
| `/architecture-review-criteria` | Verdict format, blocker classification, risk register | All Wave 3 review agents |
| `/code-design-review-criteria` | Go idiom checks, testability, DBA criteria | All Wave 4 review agents |
| `/guardrail-validation` | 10 automated checks with PASS/FAIL criteria | guardrail-validator, leads |

### Frontend Phase Skills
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
| `/library-sop` | Library SOP: export verification, import rules, hallucination prevention | ALL frontend agents that generate or review code |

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

## Detailed Software Design Phase

### Phase Input
All files in `docs/architecture/` serve as input for this phase. Agents MUST read the architecture outputs before designing components.

Critical input files:
- `docs/architecture/ARCHITECTURE.md` — Final architecture document
- `docs/architecture/context/` — All architecture agent summaries
- `docs/architecture/decomposition/service-map.md` — Service boundaries and ownership
- `docs/architecture/api/` — API contracts (AsyncAPI for inter-service, OpenAPI for API Gateway only)
- `docs/architecture/data/schemas/` — Database schema designs
- `docs/architecture/patterns/pattern-catalog.md` — Applied design patterns
- `docs/architecture/infrastructure/nats-design.md` — NATS JetStream topology

### Phase Rules (ALL detailed design agents MUST follow)

All rules from the Architecture phase (#1–#12) apply equally to detailed design agents, with these phase-specific additions:

1. **Decision Logging**: Same schema as architecture phase. Append to `docs/detailed-design/decisions/decision-log.jsonl`. Phase field should be one of: `component-design`, `interface-design`, `data-model`, `algorithm`, `concurrency`, `sdk-design`, `coding-guidelines`, `review`.

2. **Context Sharing**: Read `docs/detailed-design/context/` before starting. Write `docs/detailed-design/context/<agent-name>-summary.md` when done.

3. **Architecture Traceability**: Every component, interface, and data model MUST trace back to a specific service in the architecture's service map. Use the format `[traces-to: <service-name>]` in output files.

4. **Go-Specific Requirements**:
   - All struct/interface definitions must be valid Go syntax
   - All method signatures must include context.Context as first parameter
   - All public types must have godoc comments
   - All error returns must use the project error type hierarchy
   - No init() functions — use explicit initialization
   - No global mutable state — use dependency injection

5. **Multi-Tenancy in Every Design**:
   - Tenant isolation is enforced at the database level (separate database per tenant). Application middleware routes connections based on tenant context from JWT.
   - Every method that queries data must accept tenant context
   - Every NATS subject must include tenant segment
   - Every log line must include tenant_id field

6. **Guardrail Compliance**: The guardrail-validator agent runs automated checks on all outputs. Agents must fix any FAIL results before marking tasks complete.

### Detailed Design Ownership Matrix

| Domain | Owner | Consulted | Notes |
|---|---|---|---|
| Go package structure & components | component-designer | interface-designer, sdk-designer | Foundation for all services |
| Detailed SQL schemas & migrations | data-model-designer | component-designer | Elaborates architecture schemas |
| Internal SDK libraries | sdk-designer | component-designer, concurrency-designer | Cross-cutting libraries |
| DTOs, validation, error types | interface-designer | component-designer, data-model-designer | API surface layer |
| Business logic algorithms | algorithm-designer | component-designer | Workflow, scheduling, routing |
| Concurrency patterns | concurrency-designer | component-designer, sdk-designer | Worker pools, NATS consumers |
| Coding guidelines | coding-guidelines-generator | ALL design agents | Reads all designs |
| Guardrail validation | guardrail-validator | ALL | Automated checks |
| Final detailed design synthesis | detailed-design-lead | ALL | Only writer of DETAILED-DESIGN.md |

### Detailed Design Directory Reference
```
docs/detailed-design/context/          — SHARED: Agent context summaries
docs/detailed-design/decisions/        — SHARED: Decision log (append-only)
docs/detailed-design/components/       — component-designer output
docs/detailed-design/interfaces/       — interface-designer output
docs/detailed-design/data-models/      — data-model-designer output
docs/detailed-design/algorithms/       — algorithm-designer output
docs/detailed-design/concurrency/      — concurrency-designer output
docs/detailed-design/sdk/              — sdk-designer output
docs/detailed-design/coding-guidelines/ — coding-guidelines-generator output
docs/detailed-design/reviews/          — review agent output (Wave 4)
scripts/guardrails/                    — Guardrail validation scripts
```

---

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
  migration-collision-check, docker-build-check, nats-streams-check, dev-mode-check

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
| `/nats-patterns` | NATS JetStream pub/sub, request-reply, KV, tenant subjects | sdk-implementor, code-generator |
| `/testing-patterns` | Table-driven tests, testcontainers, mocks, httptest | test-spec-generator, simulated-qa-engineer |
| `/error-handling` | Error wrapping, AppError, sentinel errors, error catalog | sdk-implementor, code-generator |
| `/postgres-patterns` | Repository pattern, tenant-aware connections, transactions, migrations | code-generator, migration-generator |
| `/auth-middleware` | Cognito JWT, JWKS caching, OPA integration, tenant extraction | sdk-implementor, code-generator |
| `/go-module-paths` | Go module import path derivation from go.mod | code-generator, sdk-implementor, build-config-generator |
| `/dev-mode-patterns` | Dev-mode fallbacks for Cognito, encryption, SMTP, OTel | code-generator, deployment-generator |
| `/cross-service-migration-coordination` | Table name collisions, per-service migration tracking | migration-generator, deployment-generator |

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

---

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

1. **Decision Logging**: Same JSON schema as other phases. Append to `docs/testing/decisions/decision-log.jsonl`. Phase field values: `test-planning`, `unit-test`, `integration-test`, `e2e-test`, `performance-test`, `security-test`, `contract-test`, `test-data`, `mutation-test`, `defect-analysis`, `review`.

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

11. **Build Tags**: Integration tests use `//go:build integration`, E2E tests use `//go:build e2e`, security tests use `//go:build security`, contract tests use `//go:build contract`.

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
  └── defect-analyzer          → Analyze failures from Wave 2, classify, suggest fixes

Wave 4 (Guardrails — automated, all parallel):
  unit-test-gate, coverage-gate, integration-test-gate, contract-test-gate,
  performance-gate, security-scan-gate, fuzz-gate, goroutine-leak-gate,
  flaky-detector, tenant-isolation-gate, migration-test-gate,
  mutation-score-gate, traceability-gate

Wave 5 (Human Reviews — parallel):
  simulated-qa-manager, simulated-performance-engineer,
  simulated-security-tester, simulated-uat-stakeholder, simulated-sdet-lead

Wave 6 (Resolution):
  testing-lead resolves failures, re-runs guardrails, writes TESTING-REPORT.md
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

---

## Frontend Development Phase

### Project Context — Frontend
Multi-tenant SaaS frontend built on:
- **Framework**: React 18+ with TypeScript (strict mode)
- **Build**: Vite
- **Styling**: Tailwind CSS with `mdt-` prefix + Class Variance Authority (CVA)
- **Component Library**: `motadata-react-library` (custom, Radix UI based, 40+ components) — **READ-ONLY**
  - Source: Local at `lib/motadata-react-library/` (not hosted remotely)
  - Install: `npm install` resolves via `"motadata-react-library": "file:lib/motadata-react-library"` in package.json
  - Component knowledge: Read Storybook stories (`.stories.tsx`) and source files from `lib/motadata-react-library/src/`
- **State (Client)**: Redux Toolkit (UI state only — no server data)
- **State (Server)**: TanStack Query v5 (simple CRUD)
- **Local Analytics DB**: DuckDB WASM (listing pages — client-side sort/filter/search)
- **Real-time**: Native WebSocket API → SyncManager → DuckDB
- **Forms**: React Hook Form + Zod
- **Routing**: React Router v7
- **i18n**: react-i18next (English + Hindi)
- **Testing**: Vitest + React Testing Library (unit), Playwright (E2E)
- **Class Merging**: clsx + tailwind-merge via library's `cn()`

### Frontend Tech Stack Constraints (Non-Negotiable)
- `motadata-react-library` (`lib/motadata-react-library/`) is READ-ONLY — agents NEVER modify it
- All Tailwind classes use `mdt-` prefix
- All components use `forwardRef` + `displayName`
- All class merging via `cn()` — no string interpolation
- All styling variants via CVA — no inline conditional classes
- Semantic color tokens only — no hardcoded hex/hsl values
- Dark and light mode support required on all components
- WCAG 2.1 AA accessibility compliance required
- No hardcoded user-facing strings — all text through i18n
- Runtime dependencies must have MIT/Apache-2.0/BSD/ISC/0BSD license

### Data Layer Discipline (Non-Negotiable)

| Data Type | Storage Layer | Rule |
|---|---|---|
| Listing pages (50+ records) | DuckDB WASM | Client-side sort/filter/search, no API calls |
| Simple CRUD | TanStack Query v5 | Cache + mutations, write-through to server |
| Real-time updates | WebSocket → SyncManager → DuckDB | Server pushes diffs, DuckDB applies delta |
| UI state (filters, selections, sidebar) | Redux Toolkit | No server data in Redux — ever |
| Auth tokens | Memory + HttpOnly cookie | Never in DuckDB, never in Redux, never in localStorage |

Violating this separation is a code review **BLOCKER**.

### Phase Input
Frontend agents READ from backend outputs but never write to backend directories:
- `docs/requirements/` — User stories with acceptance criteria and test scenarios
- `docs/architecture/api/openapi-specs/` — Backend OpenAPI specs for TypeScript type generation
- `docs/architecture/api/contracts.md` — Error contracts for error handling UI patterns
- `docs/architecture/context/api-summary.md` — Auth design for login flow, token management
- `docs/architecture/decomposition/entity-relationship.md` — Entity models for TypeScript types
- Figma link (optional) — Design specs via Figma MCP tools

### Phase Output
- `src/frontend/` — React source code (components, pages, hooks, services, store)
- `e2e/` — Playwright E2E tests
- `docs/frontend/` — Context summaries, decisions, reviews, reports
- `docs/frontend/FRONTEND-REPORT.md` — Final synthesis (frontend-lead only)

### Phase Rules (ALL frontend agents MUST follow)

All rules from the Architecture phase (#1–#12) apply equally to frontend agents, with these phase-specific additions:

1. **Decision Logging**: Same JSON schema as other phases. Append to `docs/frontend/decisions/decision-log.jsonl`. Phase field values: `ui-architecture`, `design-analysis`, `theme`, `api-integration`, `state-design`, `i18n`, `build-config`, `component-impl`, `page-impl`, `form-impl`, `websocket`, `testing`, `review`.

2. **Context Sharing**: Read `docs/frontend/context/` before starting. Write `docs/frontend/context/<agent-name>-summary.md` when done.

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
| Frontend test strategy and TDD contracts | frontend-test-planner | ui-architect, frontend-test-spec-generator | Wave 1.5 — test-first contracts |
| TDD test specifications (RED phase) | frontend-test-spec-generator | frontend-test-planner, component-generator, page-generator, form-generator | Wave 3B — failing tests that define behavior |
| Page-level React components (SKELETON + GREEN) | page-generator | component-generator | TDD cycle: skeleton then real impl |
| Project-level components (SKELETON + GREEN) | component-generator | page-generator | TDD cycle: skeleton then real impl |
| Form schemas and validation (SKELETON + GREEN) | form-generator | page-generator | Zod schemas in skeleton, RHF wiring in GREEN |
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

Wave 1.5 (Test Planning — after Wave 1, REQUIRED):
  └── frontend-test-planner [REQUIRED] Per-feature TDD test contracts from user stories
                             Produces: test scope, contracts, mock data shapes, AC mapping

Wave 2 (Foundation — parallel, after Wave 1.5 completes):
  ├── theme-generator       Theme tokens, dark/light mode setup
  ├── api-hook-generator    TypeScript types + TanStack Query hooks from OpenAPI
  ├── state-architect       Redux slices, DuckDB schemas, SyncManager config
  ├── i18n-generator        Translation infrastructure + string extraction
  └── frontend-build-config ESLint, Prettier, TS config, CI, Docker, nginx, deployment spec, guardrails

Wave 3 (TDD Implementation — per-feature TDD cycle):
  ├── websocket-handler     WebSocket connection setup (conditional — runs in parallel with TDD cycle below)
  └── For each feature (sequential TDD cycle):
      A. component-generator + page-generator + form-generator (SKELETON)
         → Correct types/props, placeholder rendering, compiles but no behavior
      B. frontend-test-spec-generator (RED)
         → Vitest + RTL tests that FAIL against skeletons (defines expected behavior)
      C. component-generator + page-generator + form-generator (GREEN)
         → Real implementations reading test files, minimum code to pass ALL tests
      D. frontend-lead (VERIFY)
         → npx vitest run --reporter=verbose
      E. if FAIL → GREEN agents fix (max 2 retries), else flag BLOCKED & continue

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

Wave 6 (Resolution Loop — iterate until ALL findings zero):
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
