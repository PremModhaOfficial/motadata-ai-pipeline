# Unified Detailed Design Phase

> This document is the authoritative reference for all agents in the Detailed Design phase.
> Core rules (#1-#16) are in [CLAUDE.md](../CLAUDE.md). This file contains phase-specific additions.
>
> **Rule #13 (Post-Iteration Review)**: If this phase includes review agents and a rework iteration occurs, ALL review agents MUST be re-run against updated artifacts before synthesis. See CLAUDE.md Rule #13.

## Unified Detailed Design Phase

This phase produces **spec-driven, per-story detailed designs** for both backend (Go) and frontend (React/TypeScript). It replaces the former backend-only detailed design and the frontend design waves (ui-architect, theme-generator, state-architect, etc.) that previously ran in the separate Frontend phase.

### Design Philosophy: Story-Level Design with Feature Coherence

The unit of design is the **user story** — each story gets its own design artifacts. However, features are the coherence boundary:

1. **Story-level granularity**: Each story produces its own component specs, schema additions, UI specs, and interface definitions
2. **Feature-level coherence**: A `feature-design-guardian` runs at feature boundaries to detect duplication, conflicts, and integration gaps across stories in the same feature
3. **Incremental accumulation**: Earlier stories establish shared structures (e.g., User entity). Later stories in the same feature extend them — never redesign from scratch
4. **Prior-story awareness**: Design agents MUST read previous story designs within the same feature before designing the next story. This prevents conflicting entity definitions and duplicate schemas.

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
- `docs/architecture/api/openapi-specs/` — OpenAPI specs (consumed by frontend api-hook-generator)
- `docs/requirements/platform-foundation/` — User stories with acceptance criteria (CRITICAL for spec-driven design)
- Figma link (optional) — Design specs via Figma MCP tools

### Phase Output

**Backend design outputs:**
- `docs/detailed-design/components/` — Go package structure, structs, interfaces per story
- `docs/detailed-design/interfaces/` — DTOs, validation rules, error types per story
- `docs/detailed-design/data-models/` — Detailed PostgreSQL schemas, migrations per story
- `docs/detailed-design/algorithms/` — Workflow engines, scheduling, routing algorithms per story
- `docs/detailed-design/concurrency/` — Worker pools, NATS consumers, race analysis
- `docs/detailed-design/sdk/` — Internal SDK library designs
- `docs/detailed-design/coding-guidelines/` — Project coding standards

**Frontend design outputs:**
- `docs/detailed-design/frontend/ui-architecture/` — Component hierarchy, routing, state strategy
- `docs/detailed-design/frontend/theme/` — Theme tokens, dark/light mode config
- `docs/detailed-design/frontend/state/` — Redux slices, DuckDB schemas, SyncManager config
- `docs/detailed-design/frontend/api-hooks/` — TypeScript types + TanStack Query hooks from OpenAPI
- `docs/detailed-design/frontend/i18n/` — Translation infrastructure, namespace organization
- `docs/detailed-design/frontend/build-config/` — ESLint, Prettier, TS config, CI, Docker, nginx
- `docs/detailed-design/frontend/design-specs/` — Figma design specs (when available)
- `docs/detailed-design/frontend/per-story/` — Per-story frontend design specs

**Cross-cutting outputs:**
- `docs/detailed-design/specs/` — Full-stack story design specs (backend + frontend)
- `docs/detailed-design/reviews/` — Review agent output
- `docs/detailed-design/DETAILED-DESIGN.md` — Final synthesis document

### Parallelization Model

The detailed-design-lead uses `Agent`, `SendMessage`, `TaskCreate`, `TaskUpdate`, `TeamCreate` tools to achieve real parallelism:

- **Wave-level parallelism**: All agents within a wave are spawned concurrently using multiple Agent tool calls in a single message
- **Cross-stack parallelism**: Backend foundation (Wave 1) and frontend foundation (Wave 1F) run simultaneously
- **Story-level parallelism**: Within each story batch in Wave 3, ALL story design cycles run concurrently
- **Per-story validation gate**: After each story's design agents complete, a lightweight validation runs before the story is marked complete

### Output Isolation Rule (CRITICAL for parallel execution)
Stories within a batch produce ADDITIVE outputs to isolated directories:
- Each story writes to: `docs/detailed-design/components/<story-id>/`, `docs/detailed-design/data-models/<story-id>/`, etc.
- Stories NEVER modify another story's design files
- The feature-design-guardian MERGES and validates at feature boundaries
- Frontend per-story specs go to `docs/detailed-design/frontend/per-story/<story-id>.md`

### Per-Story Validation Gate (MANDATORY after each story's design completes)
After ALL design agents for a story complete, run these checks:
1. **Schema validation**: Go struct syntax valid, SQL syntax valid
2. **Interface compatibility**: DTOs reference entities defined in component design
3. **Story traceability**: `[traces-to: <story-id>]` present in all output files
4. **Naming conventions**: Go naming (no stutter, acronym casing, -er suffix for interfaces)
5. **TenantID presence**: TenantID field in all data-bearing structs
6. **context.Context**: First parameter in all method signatures
7. **Frontend spec completeness**: Components, routing, i18n keys defined
8. **No duplicate entities**: Story's entities don't conflict with prior story designs in same feature

If validation FAILS → route failures to owning agent (max 1 retry). If PASSES → story marked complete.

### Per-Story Design Completeness Gate (Rule #16 — MANDATORY at Wave 3 exit)
After ALL story batches complete, the detailed-design-lead MUST verify for EVERY story in `story-design-map.json`:
1. `docs/detailed-design/specs/<story-id>.json` EXISTS
2. If story has `domain_model` in `design_needs` → `docs/detailed-design/components/<story-id>/` EXISTS
3. If story has frontend needs → `docs/detailed-design/frontend/per-story/<story-id>.md` EXISTS
4. Feature-design-guardian ran for EVERY feature and produced a report

Stories with missing artifacts are flagged INCOMPLETE and routed back to the responsible design agent (max 1 retry). Phase CANNOT proceed to Wave 4 if ANY elaborated story lacks its required design artifacts.

### Phase Rules (ALL detailed design agents MUST follow)

All rules from CLAUDE.md (#1–#16) apply equally to detailed design agents, with these phase-specific additions:

1. **Decision Logging**: Same schema as architecture phase. Append to `docs/detailed-design/decisions/decision-log.jsonl`. Phase field should be one of: `design-planning`, `component-design`, `interface-design`, `data-model`, `algorithm`, `concurrency`, `sdk-design`, `coding-guidelines`, `ui-architecture`, `theme`, `state-design`, `api-integration`, `i18n`, `build-config`, `frontend-design`, `review`.

2. **Context Sharing**: Read `docs/detailed-design/context/` before starting. Write `docs/detailed-design/context/<agent-name>-summary.md` when done.

3. **Architecture Traceability**: Every component, interface, and data model MUST trace back to a specific service in the architecture's service map. Use the format `[traces-to: <service-name>]` in output files.

4. **Story Traceability (MANDATORY)**: Every design artifact MUST include `// [traces-to: US-FND-XX.X.XX]` linking to the user story it designs for. Feature-level outputs use `// [traces-to: FE-FND-XX.X]`.

5. **Go-Specific Requirements** (backend agents):
   - All struct/interface definitions must be valid Go syntax
   - All method signatures must include context.Context as first parameter
   - All public types must have godoc comments
   - All error returns must use the project error type hierarchy
   - No init() functions — use explicit initialization
   - No global mutable state — use dependency injection

6. **Frontend-Specific Requirements** (frontend agents):
   - All components use `forwardRef` + `displayName`
   - All styling via Tailwind CSS with `mdt-` prefix + CVA + `cn()`
   - Library First: Always check `motadata-react-library` before designing new components
   - WCAG 2.1 AA accessibility compliance required
   - No hardcoded user-facing strings — all text through i18n
   - Dark and light mode support on all components
   - Data Layer Discipline: DuckDB for listings, TanStack Query for CRUD, Redux for UI state only
   - SonarQube Compliance: Design components with cognitive complexity ≤15 per function, max 50 lines per function. Use `/sonarqube-compliance` skill for patterns.

7. **Multi-Tenancy in Every Design**:
   - Tenant isolation is enforced at the database level (separate database per tenant). Application middleware routes connections based on tenant context from JWT.
   - Every method that queries data must accept tenant context
   - Every NATS subject must include tenant segment
   - Every log line must include tenant_id field
   - Frontend: `tenant_id` in every DuckDB query and table

8. **API Gateway Proxy Awareness**: The api-gateway uses a generic HTTP→NATS proxy (see CLAUDE.md "API Gateway Proxy" section). Design agents MUST NOT design per-endpoint HTTP handlers for the api-gateway. Instead, when designing new API endpoints, define the HTTP method, path, NATS subject template, and target service — the generic proxy handles everything. The route table in `routes.go` is the only file that needs updating for new endpoints.

9. **Guardrail Compliance**: The guardrail-validator agent runs automated checks on all outputs. Agents must fix any FAIL results before marking tasks complete.

9. **Prior-Story Awareness (MANDATORY for story-level design)**: Before designing for a story, agents MUST read all previous story designs within the same feature from `docs/detailed-design/specs/` and `docs/detailed-design/frontend/per-story/`. If a domain model, schema, or component already exists from a prior story, the agent MUST extend it — never redesign from scratch.

### Detailed Design Ownership Matrix

#### Backend Design Ownership

| Domain | Owner | Consulted | Notes |
|---|---|---|---|
| Go package structure & components | component-designer | interface-designer, sdk-designer | Per-story component specs |
| Detailed SQL schemas & migrations | data-model-designer | component-designer | Per-story schema additions |
| Internal SDK libraries | sdk-designer | component-designer, concurrency-designer | Cross-cutting libraries |
| DTOs, validation, error types | interface-designer | component-designer, data-model-designer | Per-story API surface |
| Business logic algorithms | algorithm-designer | component-designer | Per-story workflow/routing |
| Concurrency patterns | concurrency-designer | component-designer, sdk-designer | Worker pools, NATS consumers |
| Coding guidelines | coding-guidelines-generator | ALL design agents | Reads all designs |

#### Frontend Design Ownership

| Domain | Owner | Consulted | Notes |
|---|---|---|---|
| Component hierarchy and page structure | ui-architect | page-generator | Foundation for all pages |
| Design token extraction (Figma) | figma-analyzer | theme-generator | Only when Figma link exists |
| Theme and CSS variable config | theme-generator | ui-architect | Dark/light mode |
| TypeScript API types and query hooks | api-hook-generator | state-architect | Consumes backend OpenAPI specs |
| Redux store structure and slices | state-architect | ui-architect | Client-side UI state only |
| DuckDB schema and queries | state-architect | ui-architect | Local data layer |
| SyncManager (WebSocket → DuckDB bridge) | state-architect | ui-architect | Version tracking, conflict resolution |
| Translation keys and files | i18n-generator | ui-architect | All user-facing strings |
| Frontend build config | frontend-build-config | ui-architect | ESLint, Prettier, TS, CI, Docker, nginx |
| Frontend project initialization | frontend-scaffolder | frontend-build-config | One-time setup, skips if exists |

#### Cross-Cutting Ownership

| Domain | Owner | Consulted | Notes |
|---|---|---|---|
| Design planning & story decomposition | design-planner | detailed-design-lead | Story ordering, feature grouping |
| Full-stack story spec extraction | story-spec-extractor | design-planner | Story → design spec (backend + frontend) |
| Feature-level design coherence | feature-design-guardian | detailed-design-lead | Cross-story duplication/conflict detection |
| Guardrail validation | guardrail-validator | ALL | Automated checks |
| Final detailed design synthesis | detailed-design-lead | ALL | Only writer of DETAILED-DESIGN.md |

### Detailed Design Wave Model

```
Wave 0 (Design Planning — sequential, REQUIRED):
  └── design-planner    Reads requirements + architecture outputs.
                        Decomposes into feature/story-level design tasks.
                        Produces: story-design-map.json (story → services + frontend features),
                        story-dependency-graph.md, story-design-batches.json (ordered by dependency),
                        feature-tracking.json (feature → stories mapping),
                        cross-service-contracts.json (NATS contracts for cross-service stories)

Wave 1 (Backend Foundation — parallel, cross-cutting):
  ├── sdk-designer              Internal SDK library design (NATS, Auth, OTel, Tenant, Error, Middleware)
  ├── coding-guidelines-generator  Go coding standards, testing standards, error conventions
  └── concurrency-designer      Go concurrency patterns: worker pools, NATS consumers, shutdown

Wave 1F (Frontend Foundation — parallel, cross-cutting):
  ├── frontend-scaffolder       [REQUIRED] Project init, folder structure, entry points, providers
  │                              Skips if project already initialized
  ├── ui-architect              [REQUIRED] Component hierarchy, routing map, state strategy
  ├── figma-analyzer            [OPTIONAL] Only if Figma link provided — design token extraction
  └── frontend-build-config     ESLint, Prettier, TS config, CI, Docker, nginx, deployment spec, guardrails

  NOTE: Wave 1 and Wave 1F run in PARALLEL.

Wave 2 (Frontend Cross-Cutting Foundation — parallel, after Wave 1F):
  ├── theme-generator           Theme tokens, dark/light mode setup, CSS variables
  ├── api-hook-generator        TypeScript types + TanStack Query hooks from OpenAPI specs
  ├── state-architect           Redux slices, DuckDB schemas, SyncManager config
  └── i18n-generator            Translation infrastructure, namespace organization, string extraction

Wave 3 (Story-by-Story Design — ordered by dependency, parallel within batches):
  For each story batch (from docs/detailed-design/plan/story-design-batches.json):
    For each story in batch (parallel):
      1. story-spec-extractor → extract FULL-STACK design spec from user story
         Produces: docs/detailed-design/specs/<story-id>.json
         Contains: backend (domain ops, schemas, interfaces, events) +
                   frontend (UI components, form fields, validation, routing, i18n keys)

      2. Backend design agents (parallel, as needed per story):
         - component-designer → Go structs, interfaces, method signatures for this story
         - data-model-designer → SQL schema additions, migration specs for this story
         - interface-designer → DTOs, validation rules, error types for this story
         - algorithm-designer → Business logic algorithms for this story (conditional)
         Agents MUST read prior story designs in same feature before designing.
         Output: docs/detailed-design/{components,data-models,interfaces,algorithms}/<story-id>/

      3. Frontend design output is captured in step 1 (story-spec-extractor)
         For stories with complex frontend needs, the spec includes:
         - Component tree with props/state
         - Form field definitions with Zod validation schemas
         - Page routing and layout composition
         - DuckDB table modifications
         - i18n translation keys
         - Accessibility requirements (ARIA, keyboard nav, focus management)

    At feature boundaries (all stories in feature designed):
      feature-design-guardian → validates cross-story design coherence:
        - No duplicate entity/model definitions across stories
        - No conflicting schema changes (e.g., same column defined differently)
        - No conflicting component definitions
        - Interface compatibility (DTOs consumed by one story match DTOs produced by another)
        - Frontend component hierarchy consistency across stories
        - i18n key namespace consistency
        - Cross-story event chains are complete (publisher has subscriber)
        Verdict: PASS / NEEDS-FIX / BLOCKED
        If NEEDS-FIX: detailed-design-lead routes fixes to owning agents

Wave 4 (Guardrails — automated):
  └── guardrail-validator — interface compatibility, schema validation, SOLID, naming,
                             Go struct conventions, context.Context first param, TenantID presence,
                             no init(), no global mutable state, frontend component conventions

Wave 5 (Reviews — parallel, READ-ONLY):
  Backend reviewers:
  ├── simulated-senior-developer    Go idioms, testability, complexity, interface minimality
  ├── simulated-dba                 Query performance, indexes, migration safety, tenant isolation
  ├── simulated-security-engineer   Secure coding, input validation, auth/authz, data protection
  ├── simulated-qa-lead             Testability, test strategy gaps, edge case coverage

  Frontend reviewers:
  ├── simulated-frontend-lead       React idioms, performance, state management, architecture
  └── simulated-ux-reviewer         Design fidelity, usability, responsive behavior

Wave 6 (Resolution — MANDATORY per CLAUDE.md Rule #13):
  6.1: detailed-design-lead routes review findings to fix agents
  6.2: Fix agents apply targeted design changes
  6.3: Re-run ALL guardrails
  6.4: Re-run ALL Wave 5 review agents against updated artifacts (NON-NEGOTIABLE)
  6.5: If new blockers found AND iteration < max → loop back to 6.1
  6.6: If no blockers → write DETAILED-DESIGN.md
  6.7: If iteration >= max → log unresolved items, write report
```

### Frontend Tech Stack Context

Frontend agents in this phase use the same tech stack constraints as defined in CLAUDE.md:
- React 18+ with TypeScript (strict mode), Vite
- `motadata-react-library` (custom, Radix UI, 40+ components, READ-ONLY)
- Tailwind CSS (`mdt-` prefix) + CVA + `cn()` utility
- Redux Toolkit (UI) + TanStack Query v5 (server) + DuckDB WASM (listings)
- WebSocket → SyncManager → DuckDB
- React Hook Form + Zod
- react-i18next (English + Hindi)

### Backend PostgreSQL Constraints (Non-Negotiable — ALL design agents MUST enforce)

These constraints from CLAUDE.md apply to every data model, migration, repository, and query design:

| Constraint | Rule | Skill Reference |
|---|---|---|
| **No FK constraints** | App enforces referential integrity at runtime. No FOREIGN KEY in any DDL or migration | `pg-schema-conventions`, `pg-table-template` |
| **No SQL JOINs across entities** | Cross-entity data resolved at app layer via bounded worker pool | `pg-crossjoin-worker` |
| **QueryStruct MsgPack DSL** | All dynamic list/aggregate queries go through the QueryStruct compiler — no raw SQL from callers. QueryStruct payloads are MsgPack-encoded for NATS transport | `pg-querybuilder-dsl` |
| **MsgPack-only NATS payloads** | `encoding/json` is FORBIDDEN for NATS payloads. All inter-service messages use `msgpack.Marshal`/`msgpack.Unmarshal`. JSON is permitted ONLY for external APIs (OPA, Cognito) and config files | `pg-result-encoding`, `dal-service-patterns` |
| **Column-oriented MsgPack encoding** | All query results (OLTP and analytics) use `EncodeColumnar()` — row-based JSON for result sets is forbidden | `pg-result-encoding` |
| **pg_duckdb analytics routing** | All GROUP BY / aggregation queries routed to DuckDB engine via `SET force_duckdb_execution = true` | `pg-analytics-duckdb` |
| **Optimistic locking** | Every UPDATE checks `version` column — `WHERE id = $1 AND version = $2` | `pg-table-template` |
| **Soft delete only** | Never hard DELETE — set `is_deleted = true, deleted_at = NOW()` | `pg-repository-crud` |
| **Dual-layer isolation** | **Physical**: separate databases per application (one `pgxpool.Pool` per app-database). **Logical**: schema-per-tenant `t_{8hex}` within each app DB, `SET search_path` per connection. No `tenant_id` columns. Cross-database data resolved at app layer | `pg-tenant-provisioning`, `pg-schema-conventions`, `pg-crossjoin-worker` |

### Data Layer Discipline (Non-Negotiable — frontend agents MUST enforce in designs)

| Data Type | Storage Layer | Rule |
|---|---|---|
| Listing pages (50+ records) | DuckDB WASM | Client-side sort/filter/search, no API calls |
| Simple CRUD | TanStack Query v5 | Cache + mutations, write-through to server |
| Real-time updates | WebSocket → SyncManager → DuckDB | Server pushes diffs, DuckDB applies delta |
| UI state (filters, selections, sidebar) | Redux Toolkit | No server data in Redux — ever |
| Auth tokens | Memory + HttpOnly cookie | Never in DuckDB, never in Redux, never in localStorage |

### Frontend Event-Driven Data Architecture (Design Reference)

Frontend design agents MUST design components that follow this data architecture. The full implementation details (listing page lifecycle, WebSocket event format, offline behavior, performance tiers) are in [IMPLEMENTATION-PHASE.md](IMPLEMENTATION-PHASE.md). This section covers what design agents need to know.

#### Core Services (Design agents MUST account for these)

| Service | Responsibility | Design Owner |
|---|---|---|
| `DuckDBManager` | DuckDB WASM initialization, table creation, query execution, batch inserts | state-architect |
| `WebSocketManager` | Connection lifecycle, reconnect with exponential backoff, auth token injection, heartbeat | state-architect |
| `SyncManager` | Bridges WebSocket events to DuckDB updates, version tracking, conflict resolution | state-architect |

#### Agent Decision Tree for Data Storage (Design agents use this when specifying per-story data patterns)

```text
Story has data display?
  │
  ├── Listing page? (table, grid, list — 50+ records possible)
  │     → Design for DuckDB pattern (initial fetch → DuckDB insert → client-side SQL)
  │     → Specify DuckDB table schema in state-architect output
  │
  ├── Detail page? (single record view/edit)
  │     → Design for TanStack Query (GET with cache, mutation for updates)
  │
  ├── Form submission? (create/update/delete)
  │     → Design for TanStack Query mutation
  │     → Specify Zod validation schema in story spec
  │
  └── Dashboard / analytics?
        → Design for DuckDB SQL aggregation queries
```

#### Missing Component Decision Rule (Design agents use this when specifying components)

```text
Component needed but NOT in motadata-react-library?
  │
  ├── Can compose from existing library components?
  │     YES → Specify composition in design. No new component.
  │
  └── New project-level component needed?
        YES → Specify in per-story design with:
              - Radix UI primitive to use
              - CVA variants needed
              - Props interface
              - Accessibility requirements
              - LOG to docs/detailed-design/frontend/missing-components.md
```

#### Library Component Patterns (Design agents MUST specify these in per-story frontend specs)

1. **CVA for all styling** — Specify variant names and values in design
2. **forwardRef + displayName** — All designed components must note this requirement
3. **`cn()` for class merging** — Never specify raw string concatenation
4. **Semantic color tokens** — Never specify hardcoded hex/hsl
5. **`mdt-` prefix** — All Tailwind utilities use the library's prefix
6. **Size variants** — `'xs' | 'sm' | 'md' | 'lg' | 'xl'`
7. **Intent variants** — `'primary' | 'secondary' | 'destructive' | 'success' | 'warning' | 'info'`

#### Frontend Dependency Decision Rule (LOCKED — design agents reference this)

When a design requires functionality not in built-in APIs or the library, check: (1) browser API → (2) library composition → (3) third-party (MIT/Apache/BSD/ISC, <50KB gzip, maintained, no vulns) → (4) if used 3+ features, create a skill. Full rule in [IMPLEMENTATION-PHASE.md](IMPLEMENTATION-PHASE.md).

### Detailed Design Skills

#### Backend Skills
| Skill | Purpose | Primary Users |
|---|---|---|
| `/go-hexagonal-architecture` | Package structure, ports/adapters, DI wiring | component-designer, simulated-senior-developer |
| `/go-struct-interface-design` | Struct tags, constructors, interface naming, godoc | component-designer, interface-designer |
| `/go-error-handling-patterns` | AppError hierarchy, wrapping, sentinel errors | sdk-designer, interface-designer, component-designer |
| `/go-concurrency-patterns` | Worker pools, channels, graceful shutdown | concurrency-designer, sdk-designer |
| `/postgresql-rls-migration` | Database-per-tenant provisioning, golang-migrate files, zero-downtime | data-model-designer, simulated-dba |
| `/sdk-library-design` | Functional options, SDK boundaries, init ordering | sdk-designer, component-designer |
| `/workflow-state-machine-design` | State machine lifecycle, guards, side effects | algorithm-designer, component-designer |
| `/dto-validation-design` | DTO structs, validation tags, response envelope | interface-designer |
| `/otel-instrumentation` | OTel SDK patterns: TracerProvider, MeterProvider, NATS propagation | sdk-designer, component-designer |
| `/spec-driven-development` | Story-level design, story spec extraction, feature validation | design-planner, story-spec-extractor, feature-design-guardian |

#### Frontend Skills
| Skill | Purpose | Primary Users |
|---|---|---|
| `/design-system` | Motadata React Library catalog, props API, variants, usage patterns | ALL frontend agents |
| `/library-sop` | Library SOP: export verification, import rules, hallucination prevention | ALL frontend agents |
| `/react-component-patterns` | React 18+ patterns: forwardRef, composition, Suspense, lazy | ui-architect |
| `/tailwind-cva-patterns` | Tailwind `mdt-` prefix, CVA variants, `cn()`, dark mode | ui-architect, theme-generator |
| `/tanstack-query-patterns` | Query/mutation hooks, cache invalidation, optimistic updates | api-hook-generator |
| `/redux-toolkit-patterns` | Slice design, selectors, listener middleware | state-architect |
| `/react-router-patterns` | Route config, nested layouts, lazy routes, guards | ui-architect |
| `/duckdb-patterns` | DuckDB WASM init, table schemas, batch inserts, sync_metadata | state-architect |
| `/websocket-patterns` | Connection lifecycle, reconnect, heartbeat, event routing | state-architect |
| `/i18n-patterns` | Translation keys, pluralization, date/number formatting, lazy loading | i18n-generator |
| `/figma-to-code` | Figma MCP extraction, design token mapping, component matching | figma-analyzer |
| `/frontend-a11y-patterns` | WCAG 2.1 AA checklist, ARIA patterns, focus management | ui-architect |
| `/frontend-security-patterns` | XSS prevention, CSP, token handling, input sanitization | ui-architect |
| `/sonarqube-compliance` | Cognitive complexity (max 15), function length (max 50), code smells | ui-architect, component-designer |
| `/react-hook-form-zod` | Form setup, Zod schemas, field arrays, validation timing | story-spec-extractor |

### Detailed Design Directory Reference
```
docs/detailed-design/
  ├── context/                     — SHARED: Agent context summaries
  ├── decisions/                   — SHARED: Decision log (append-only)
  ├── state/                       — Run manifest & workflow state (managed by detailed-design-lead)
  ├── state/runs/                  — ARCHIVE: Previous run manifests
  │
  ├── plan/                        — design-planner output
  │   ├── story-design-map.json       — Story → services + frontend features mapping
  │   ├── story-dependency-graph.md   — Visual story dependency graph
  │   ├── story-design-batches.json   — Story design execution order (batches)
  │   ├── feature-tracking.json       — Feature → stories mapping for guardian
  │   └── cross-service-contracts.json — NATS contracts for cross-service stories
  │
  ├── specs/                       — story-spec-extractor output (full-stack per story)
  │   └── <story-id>.json            — Full-stack design spec per story
  │
  ├── components/                  — component-designer output (per story)
  │   └── <story-id>/                — Go structs, interfaces, methods for this story
  ├── interfaces/                  — interface-designer output (per story)
  │   └── <story-id>/                — DTOs, validation, error types for this story
  ├── data-models/                 — data-model-designer output (per story)
  │   └── <story-id>/                — SQL schema additions, migration specs for this story
  ├── algorithms/                  — algorithm-designer output (per story, conditional)
  │   └── <story-id>/                — Business logic algorithms for this story
  ├── concurrency/                 — concurrency-designer output (cross-cutting)
  ├── sdk/                         — sdk-designer output (cross-cutting)
  ├── coding-guidelines/           — coding-guidelines-generator output
  │
  ├── frontend/                    — Frontend design outputs
  │   ├── ui-architecture/            — ui-architect output (component hierarchy, routing, state)
  │   ├── theme/                      — theme-generator output (tokens, dark/light mode)
  │   ├── state/                      — state-architect output (Redux, DuckDB, SyncManager)
  │   ├── api-hooks/                  — api-hook-generator output (TS types, TanStack Query hooks)
  │   ├── i18n/                       — i18n-generator output (translation infrastructure)
  │   ├── build-config/               — frontend-build-config output (ESLint, Prettier, CI, Docker)
  │   ├── design-specs/               — Figma design specs (when available)
  │   └── per-story/                  — Per-story frontend design specs
  │       └── <story-id>.md              — Frontend component/form/routing design for this story
  │
  ├── reviews/                     — Review agent output (Wave 5)
  │   ├── feature-<feature-id>.md     — Feature design guardian reports
  │   └── <reviewer>-findings.md      — Per-reviewer findings
  │
  └── DETAILED-DESIGN.md           — Final synthesis (detailed-design-lead only)

scripts/guardrails/                — Guardrail validation scripts
```
