# Frontend Agent Fleet Plan — ARCHIVED

**Status:** ARCHIVED (was LOCKED v1.2)
**Created:** 2026-03-11
**Archived:** 2026-03-27
**Owner:** Kevin Gardhariya

> **This document is now a historical reference only.** Its authoritative content has been moved to the unified phase documents:
>
> - **Event-driven data architecture** (core services, listing page lifecycle, WebSocket event format, offline behavior, agent decision tree for data storage) → [IMPLEMENTATION-PHASE.md](phases/IMPLEMENTATION-PHASE.md)
> - **3-tier performance model** (code-time, build-time, runtime metrics) → [IMPLEMENTATION-PHASE.md](phases/IMPLEMENTATION-PHASE.md)
> - **Dependency decision rule** → [IMPLEMENTATION-PHASE.md](phases/IMPLEMENTATION-PHASE.md)
> - **Missing component rule** → [IMPLEMENTATION-PHASE.md](phases/IMPLEMENTATION-PHASE.md)
> - **Library component patterns** (10 rules) → [IMPLEMENTATION-PHASE.md](phases/IMPLEMENTATION-PHASE.md)
> - **Frontend design architecture reference** (data storage decision tree, missing component rule, library patterns) → [DETAILED-DESIGN-PHASE.md](phases/DETAILED-DESIGN-PHASE.md)
> - **Frontend performance test thresholds** → [TESTING-PHASE.md](phases/TESTING-PHASE.md)
> - **Frontend tech stack, data layer discipline, directory structure** → [CLAUDE.md](CLAUDE.md) (unchanged)
> - **Frontend agents** → `.claude/agents/` (unchanged)
> - **Frontend skills** → `.claude/skills/` (unchanged)
>
> **Why archived**: Agents read `CLAUDE.md` and phase documents automatically. This file was only read when explicitly opened, meaning agents never saw its rules. Moving content to phase docs ensures agents follow it.

---

## 1. Tech Stack (Locked)

| Category | Choice | License |
| --- | --- | --- |
| Framework | React 18+ with TypeScript (strict) | MIT |
| Build | Vite | MIT |
| Styling | Tailwind CSS (with `mdt-` prefix from library) | MIT |
| Variant Management | Class Variance Authority (CVA) | Apache-2.0 |
| Component Library | `motadata-react-library` (custom, Radix UI based, local at `lib/`) | Proprietary |
| State (Client) | Redux Toolkit | MIT |
| State (Server) | TanStack Query v5 | MIT |
| Forms | React Hook Form + Zod | MIT |
| Routing | React Router v7 | MIT |
| i18n | TBD (react-i18next or similar, valid license) | MIT |
| Local Analytics DB | DuckDB (WASM) | MIT |
| Real-time | Native WebSocket API | Built-in |
| E2E Testing | Playwright | Apache-2.0 |
| Unit/Integration | Vitest + React Testing Library | MIT |
| Class Merging | clsx + tailwind-merge (via library's `cn()`) | MIT |

### Licensing Rule

All runtime dependencies MUST have one of: MIT, Apache-2.0, BSD-2-Clause, BSD-3-Clause, ISC, or 0BSD license. Any other license requires explicit approval before adding.

### Dependency Decision Rule (LOCKED)

When a feature requires functionality not available via built-in APIs or existing library components, agents follow this decision tree:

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

  ALL PASS → Add dependency. No approval needed. Log in decision-log.jsonl.
  ANY FAIL → HALT. Request Kevin's approval before adding.

Step 4: Will this dependency be used across 3+ features?
  YES → Create a skill (e.g., /date-patterns) to standardize usage.
  NO  → No skill needed.
```

Agents MUST log every new dependency addition to `docs/frontend/decisions/decision-log.jsonl` with rationale, bundle size, and license.

---

## 2. Custom Component Library Reference

**Path:** `lib/motadata-react-library/` (local directory in project root)
**Package:** `motadata-react-library` (resolved via `"file:lib/motadata-react-library"` in package.json)

### Available Components (40+)

| Category | Components |
| --- | --- |
| **Actions** | Button, ButtonGroup, Toggle, ToggleGroup |
| **Forms** | Input, InputGroup, Textarea, Checkbox, Radio, Switch, Select, Combobox, OTPInput, Form (RHF integration), FormField, FormLabel, FormControl, FormMessage |
| **Overlays** | Dialog, Sheet, Popover, HoverCard, Tooltip, DropdownMenu, Command, Toast |
| **Layout** | Flex, Grid, Stack, Container, Separator, Resizable, ScrollArea |
| **Navigation** | Tabs, Sidebar, Toolbar, Pagination |
| **Data Display** | Table, TagPill, Item, Icon, Skeleton, Spinner |

### Library Patterns (Agents MUST follow)

1. **CVA for all styling** - Use `cva()` with variants, not inline conditional classes
2. **forwardRef + displayName** - All components must forward refs
3. **Sub-component pattern** - Complex components export composable parts (Dialog, Sheet, etc.)
4. **Controlled + Uncontrolled** - Support both via `value`/`defaultValue`
5. **Polymorphic `as` prop** - Layout components (Flex, Grid, Stack) render as custom elements
6. **`cn()` for class merging** - Never raw string concatenation for classes
7. **Semantic color tokens** - Never hardcoded hex/hsl, always CSS variables
8. **`mdt-` prefix** - All Tailwind utilities use the library's prefix
9. **Size variants** - `'xs' | 'sm' | 'md' | 'lg' | 'xl'` standard across components
10. **Intent variants** - `'primary' | 'secondary' | 'destructive' | 'success' | 'warning' | 'info'`

### Missing Component Rule (LOCKED)

```
Component needed but NOT in library?
  |
  +-- Can compose from existing library components?
  |     YES --> Compose. No new component.
  |
  +-- Project-specific component needed?
  |     YES --> Create in src/components/common/
  |             Use Radix UI primitives + Tailwind + CVA
  |             Follow library patterns (forwardRef, displayName, cn())
  |             LOG to docs/frontend/missing-components-log.md
  |
  +-- Core design system primitive needed?
        YES --> Create in src/components/common/ (same as above)
               LOG to docs/frontend/missing-components-log.md
               Kevin reviews and migrates to library later
```

**Library is READ-ONLY. Frontend agents NEVER modify the library.**

---

## 3. Frontend Agents

### 3.1 Orchestrator

| # | Agent | Model | Role |
| --- | --- | --- | --- |
| 1 | `frontend-lead` | opus | Phase orchestrator. Reads requirements (PRD/Epic/Feature/Story), delegates to specialist agents wave-by-wave, resolves conflicts, writes FRONTEND-REPORT.md |

### 3.2 Design Analysis Agents (Wave 1)

| # | Agent | Model | Role |
| --- | --- | --- | --- |
| 2 | `ui-architect` | opus | Defines page structure, component hierarchy, routing map, state management strategy per feature. Reads user stories and outputs component tree + data flow diagrams |
| 3 | `figma-analyzer` | sonnet | Reads Figma designs via MCP when link provided. Extracts component specs, spacing, colors, typography, responsive breakpoints. Maps to library components. Outputs design spec document. **Optional** - only runs when Figma link is provided |

### 3.3 Foundation Agents (Wave 2)

| # | Agent | Model | Role |
| --- | --- | --- | --- |
| 4 | `theme-generator` | sonnet | Generates CSS variable overrides, Tailwind config extensions, dark/light mode setup from design specs or Figma tokens. Ensures `mdt-` prefix compatibility |
| 5 | `api-hook-generator` | sonnet | Reads backend OpenAPI specs from `docs/architecture/api/`. Generates TypeScript types, TanStack Query hooks (queries + mutations), and API client functions. One file per service endpoint group |
| 6 | `state-architect` | sonnet | Designs Redux Toolkit slices, selectors, async thunks per feature. Defines store structure, middleware, and persistence strategy. Integrates with TanStack Query for server state separation |
| 7 | `i18n-generator` | sonnet | Sets up i18n infrastructure. Extracts translatable strings from stories. Generates English + Hindi translation files. Creates translation key conventions |
| 8 | `frontend-build-config` | sonnet | Generates ESLint, Prettier, TypeScript, Vite, Husky, Dockerfile, CI pipeline, SonarQube config, and guardrail scripts. Frontend equivalent of backend's `build-config-generator` |

### 3.4 Implementation Agents (Wave 3)

| # | Agent | Model | Role |
| --- | --- | --- | --- |
| 9 | `page-generator` | opus | Generates page-level React components. Composes library components + project components into full pages. Handles routing setup, layout composition, and page-level state wiring |
| 10 | `component-generator` | opus | Generates project-level components that are NOT in the library. Uses Radix UI + Tailwind + CVA. Follows library patterns (forwardRef, displayName, cn()). Logs missing library components |
| 11 | `form-generator` | sonnet | Generates React Hook Form + Zod schemas from story field definitions and validation rules. Integrates with library's Form components. Handles on-blur and on-submit validation timing |
| 12 | `websocket-handler` | sonnet | Implements WebSocket connection management, reconnection logic, message handlers, and real-time state updates via Redux or context |

### 3.5 Quality Agents (Wave 4)

| # | Agent | Model | Role |
| --- | --- | --- | --- |
| 13 | `frontend-test-generator` | opus | Generates Vitest + RTL unit tests and Playwright E2E tests from story test scenarios. Targets 85%+ coverage. Tests accessibility, keyboard nav, form validation, error states |
| 14 | `frontend-code-reviewer` | sonnet | Reviews all generated code for: React patterns, accessibility (WCAG 2.1 AA), performance (memo, lazy, Suspense), security (XSS, CSP), library pattern compliance, i18n completeness |
| 15 | `a11y-auditor` | sonnet | Runs accessibility audit on generated components. Checks ARIA attributes, keyboard navigation, focus management, screen reader announcements, color contrast, semantic HTML |

### 3.6 Review Agents (Wave 5 - READ-ONLY)

| # | Agent | Model | Role |
| --- | --- | --- | --- |
| 16 | `simulated-ux-reviewer` | sonnet | Reviews for usability, design fidelity, consistency with design system, responsive behavior, loading/empty/error states |
| 17 | `simulated-frontend-lead` | sonnet | Reviews for React idioms, bundle size impact, performance patterns, state management correctness, code organization |

**Total: 17 agents** (1 orchestrator + 2 design + 5 foundation + 4 implementation + 3 quality + 2 review)

---

## 4. Frontend Skills

### 4.1 Cross-Phase Skills (Shared with Backend)

| Skill | Purpose |
| --- | --- |
| `/decision-logging` | Same JSONL format as backend |
| `/context-summary-writing` | Same 200-line summary format |
| `/lifecycle-events` | Same start/complete/fail protocol |
| `/conflict-resolution` | Same escalation protocol |
| `/multi-tenancy-patterns` | Tenant context in frontend (headers, token, routing) |

### 4.2 Frontend-Specific Skills

| # | Skill | Purpose | Used By |
| --- | --- | --- | --- |
| 1 | `/design-system` | Motadata React Library component catalog, props API, variants, usage patterns, import paths. Generated from library analysis | ALL frontend agents |
| 2 | `/react-component-patterns` | React 18+ patterns: forwardRef, composition, render props, controlled/uncontrolled, error boundaries, Suspense, lazy loading | component-generator, page-generator |
| 3 | `/tailwind-cva-patterns` | Tailwind CSS with `mdt-` prefix, CVA variant definitions, `cn()` usage, responsive utilities, dark mode classes | component-generator, theme-generator |
| 4 | `/tanstack-query-patterns` | Query/mutation hooks, cache invalidation, optimistic updates, infinite queries, prefetching, error/loading states | api-hook-generator |
| 5 | `/react-hook-form-zod` | Form setup with Zod schemas, field arrays, on-blur/on-submit validation, integration with library Form components | form-generator |
| 6 | `/redux-toolkit-patterns` | Slice design, createAsyncThunk, selectors with createSelector, RTK listener middleware, persistence | state-architect |
| 7 | `/react-router-patterns` | Route config, nested layouts, route guards, lazy routes, loader/action patterns, navigation guards | page-generator, ui-architect |
| 8 | `/vitest-rtl-patterns` | Component testing with RTL, user-event, async testing, mock patterns, coverage config | frontend-test-generator |
| 9 | `/playwright-e2e-patterns` | Page Object Model, test fixtures, network mocking, visual regression, CI config | frontend-test-generator |
| 10 | `/frontend-a11y-patterns` | WCAG 2.1 AA checklist, ARIA patterns, focus management, keyboard nav, screen reader testing | a11y-auditor, frontend-code-reviewer |
| 11 | `/frontend-security-patterns` | XSS prevention, CSP headers, auth token handling, sensitive data in state, input sanitization | frontend-code-reviewer |
| 12 | `/i18n-patterns` | Translation key naming, pluralization, date/number formatting, RTL support, lazy loading translations | i18n-generator |
| 13 | `/websocket-patterns` | Connection lifecycle, reconnect with exponential backoff, auth token injection, heartbeat ping/pong, event routing, message format (event/tenant_id/version/payload/diff), offline queue, visibility API handling | websocket-handler, state-architect |
| 14 | `/frontend-review-criteria` | Review checklist for Wave 5 review agents: design fidelity, performance, accessibility, code quality | simulated-ux-reviewer, simulated-frontend-lead |
| 15 | `/figma-to-code` | Figma MCP extraction workflow, design token mapping, component matching to library | figma-analyzer |
| 16 | `/duckdb-patterns` | DuckDB WASM initialization, table schema design, batch inserts, sync_metadata table, client-side SQL queries for sort/filter/search, aggregation for dashboards, version tracking | state-architect, page-generator, component-generator |

**Total: 16 frontend-specific skills + 5 shared cross-phase skills = 21 skills**

---

## 5. Wave Model

```
Wave 1: Design Analysis (sequential/parallel)
  ├── ui-architect          [REQUIRED] Component hierarchy, routing, state strategy
  └── figma-analyzer        [OPTIONAL] Only if Figma link provided

Wave 2: Foundation (parallel)
  ├── theme-generator       Theme tokens, dark/light mode setup
  ├── api-hook-generator    TypeScript types + TanStack Query hooks from OpenAPI
  ├── state-architect       Redux slices, store structure
  ├── i18n-generator        Translation infrastructure + string extraction
  └── frontend-build-config ESLint, Prettier, TS, Vite, CI, Docker, guardrails

Wave 3: Implementation (per feature/story - sequential within, parallel across)
  ├── component-generator   Project-level components (missing from library)
  ├── page-generator        Full page compositions
  ├── form-generator        RHF + Zod form implementations
  └── websocket-handler     Real-time connection setup (when story requires it)

Wave 4: Quality (parallel)
  ├── frontend-test-generator   Unit + E2E tests from story test scenarios
  ├── frontend-code-reviewer    Code review (React, a11y, perf, security)
  └── a11y-auditor              Accessibility audit

Wave 5: Reviews (parallel - READ-ONLY)
  ├── simulated-ux-reviewer       Design fidelity, usability
  └── simulated-frontend-lead     React idioms, performance, architecture

Wave 6: Resolution
  └── frontend-lead resolves issues, re-runs checks, writes FRONTEND-REPORT.md
```

---

## 6. Ownership Matrix

| Domain | Owner | Consulted | Notes |
| --- | --- | --- | --- |
| Component hierarchy and page structure | ui-architect | page-generator | Foundation for all pages |
| Design token extraction (Figma) | figma-analyzer | theme-generator | Only when Figma link exists |
| Theme and CSS variable config | theme-generator | ui-architect | Dark/light mode |
| TypeScript API types and query hooks | api-hook-generator | state-architect | Consumes backend OpenAPI specs |
| Redux store structure and slices | state-architect | page-generator | Client-side state only |
| Translation keys and files | i18n-generator | page-generator | All user-facing strings |
| Page-level React components | page-generator | component-generator | Composes pages from components |
| Project-level components (non-library) | component-generator | page-generator | Logs missing library components |
| Form schemas and validation | form-generator | page-generator | From story field definitions |
| DuckDB schema and queries | state-architect | page-generator | Local data layer |
| SyncManager (WebSocket → DuckDB bridge) | state-architect | websocket-handler | Version tracking, conflict resolution |
| WebSocket implementation | websocket-handler | state-architect | Real-time features |
| Test code (unit + E2E) | frontend-test-generator | page-generator | From story test scenarios |
| ESLint, Prettier, TypeScript config | frontend-build-config | frontend-code-reviewer | Code quality tooling |
| CI pipeline and Dockerfile | frontend-build-config | frontend-lead | Deployment artifacts |
| Guardrail scripts (frontend) | frontend-build-config | frontend-code-reviewer | Automated quality gates |
| Code quality review | frontend-code-reviewer | ALL | Read-only review |
| Accessibility audit | a11y-auditor | frontend-code-reviewer | Read-only audit |
| Final frontend report | frontend-lead | ALL | Only writer of FRONTEND-REPORT.md |

---

## 7. Backend Coordination Points

Frontend agents READ from backend, never write to backend directories.

| What Frontend Reads | Backend Source | Purpose |
| --- | --- | --- |
| OpenAPI specs | `docs/architecture/api/openapi-specs/` | Generate TypeScript types + API hooks |
| Error contracts | `docs/architecture/api/contracts.md` | Error handling UI patterns |
| Auth design | `docs/architecture/context/api-summary.md` | Login flow, token management |
| Entity models | `docs/architecture/decomposition/entity-relationship.md` | TypeScript type generation |

---

## 8. Data Architecture — Event-Driven Frontend (LOCKED)

The frontend follows an event-driven architecture aligned with the backend's NATS JetStream messaging. Data flows through four distinct layers, each with a clear responsibility.

### 8.1 Data Layer Separation

| Data Type | Storage Layer | When to Use |
| --- | --- | --- |
| Listing pages (users, roles, incidents, assets — 50+ records) | **DuckDB (WASM)** | Large datasets needing client-side sort, filter, search without API calls |
| Simple CRUD (create user, update role, fetch settings) | **TanStack Query** | Small payloads, write-through to server, automatic cache invalidation |
| Real-time updates (new incident, user status change) | **WebSocket → DuckDB** | Server pushes diff events, DuckDB applies delta, components re-render |
| UI state (selected row, open modal, active filters, sidebar) | **Redux Toolkit** | Pure client state, no server data |
| Auth tokens and session | **Memory + HttpOnly cookie** | Security-sensitive, never stored in DuckDB or Redux |

### 8.2 Data Flow Diagram

```text
┌─────────────────────────────────────────────────────────┐
│                      BACKEND                            │
│  NATS JetStream (events) ──► WebSocket Gateway          │
│  REST API (initial data)                                │
└───────────┬─────────────────────────┬───────────────────┘
            │ First Load              │ Real-time Diffs
            │ (Full Dataset)          │ (Delta Events)
            ▼                         ▼
┌─────────────────────────────────────────────────────────┐
│                      FRONTEND                           │
│                                                         │
│  ┌──────────────┐      ┌───────────────────────┐        │
│  │ TanStack      │      │ WebSocket Manager     │        │
│  │ Query         │      │ (connect, reconnect,  │        │
│  │ (simple CRUD) │      │  heartbeat, auth)     │        │
│  └──────┬────────┘      └───────────┬───────────┘        │
│         │                           │                    │
│         │    ┌──────────────────────▼───────────────┐    │
│         │    │          DuckDB (WASM)               │    │
│         │    │  ┌────────────────────────────────┐  │    │
│         │    │  │ users_list     (full dataset)  │  │    │
│         │    │  │ roles_list     (full dataset)  │  │    │
│         │    │  │ incidents      (full dataset)  │  │    │
│         │    │  │ sync_metadata  (version, ts)   │  │    │
│         │    │  └────────────────────────────────┘  │    │
│         │    └──────────────────────┬───────────────┘    │
│         │                           │                    │
│         ▼                           ▼                    │
│  ┌───────────────────────────────────────────────┐       │
│  │                Redux Store                     │       │
│  │  UI state only: filters, selections,           │       │
│  │  sidebar, pagination cursor, theme preference  │       │
│  └───────────────────────────────────────────────┘       │
│                          │                               │
│                          ▼                               │
│                 React Components                         │
└─────────────────────────────────────────────────────────┘
```

### 8.3 Listing Page Lifecycle (Core Pattern)

Every listing page follows this exact lifecycle:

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

### 8.4 WebSocket Event Format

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

### 8.5 Core Services (MUST be built in Wave 2)

These three services form the data layer foundation. They live in `src/frontend/services/`:

| Service | Responsibility | Built By |
| --- | --- | --- |
| `DuckDBManager` | DuckDB WASM initialization, table creation/migration, query execution, batch inserts, schema versioning | state-architect |
| `WebSocketManager` | Connection lifecycle, reconnect with exponential backoff, auth token injection, heartbeat ping/pong, event routing to handlers | websocket-handler |
| `SyncManager` | Bridges WebSocket events to DuckDB updates. Version tracking per table, conflict resolution (server wins), offline event queue, full re-sync trigger when version gap detected | state-architect + websocket-handler |

### 8.6 Agent Decision Tree for Data Storage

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

### 8.7 Offline and Reconnection Behavior

| Scenario | Behavior |
| --- | --- |
| WebSocket disconnects | SyncManager queues UI writes. WebSocketManager reconnects with exponential backoff (1s, 2s, 4s, 8s, max 30s). On reconnect, SyncManager checks version gap |
| Version gap detected (missed events) | SyncManager triggers full re-fetch for affected tables. Replaces DuckDB data. Resets version |
| Browser tab hidden (visibility API) | WebSocket stays connected but skips UI re-renders. On tab visible, batch-apply pending DuckDB changes |
| Browser offline (navigator.onLine) | WebSocketManager pauses reconnect attempts. On online event, reconnect immediately |

---

## 9. Frontend Directory Structure

```text
src/frontend/
  ├── app/                      # App root, providers, router config
  ├── components/
  │   ├── common/               # Project-level reusable components (NOT in library)
  │   └── layouts/              # Layout components (AuthLayout, DashboardLayout)
  ├── features/
  │   └── <feature-name>/
  │       ├── components/       # Feature-specific components
  │       ├── hooks/            # Feature-specific hooks
  │       ├── pages/            # Page components
  │       ├── services/         # API hooks (TanStack Query)
  │       ├── store/            # Redux slice
  │       ├── types/            # Feature types
  │       └── utils/            # Feature utilities
  ├── hooks/                    # Global custom hooks
  ├── i18n/
  │   ├── en/                   # English translations
  │   └── hi/                   # Hindi translations
  ├── services/
  │   ├── api-client.ts         # Axios/fetch wrapper, interceptors, auth headers
  │   ├── duckdb-manager.ts     # DuckDB WASM init, table ops, query execution
  │   ├── websocket-manager.ts  # WebSocket connection, reconnect, heartbeat
  │   └── sync-manager.ts       # WebSocket → DuckDB bridge, version tracking
  ├── store/                    # Redux store config, root reducer
  ├── styles/                   # Global styles, theme overrides
  ├── types/                    # Global TypeScript types
  └── utils/                    # Global utilities

docs/frontend/
  ├── context/                  # Agent context summaries
  ├── decisions/                # Decision log (JSONL)
  ├── reviews/                  # Review agent outputs
  ├── missing-components-log.md # Components created that should be in library
  └── FRONTEND-REPORT.md        # Final synthesis (frontend-lead only)

scripts/guardrails/frontend/         # Frontend guardrail scripts
```

---

## 10. Phase Rules (ALL Frontend Agents MUST Follow)

### Rule 1: Decision Logging
Same JSONL schema as backend. Append to `docs/frontend/decisions/decision-log.jsonl`.
Phase field values: `ui-architecture`, `design-analysis`, `theme`, `api-integration`, `state-design`, `i18n`, `component-impl`, `page-impl`, `form-impl`, `websocket`, `testing`, `review`.

### Rule 2: Context Sharing
Read `docs/frontend/context/` before starting. Write `docs/frontend/context/<agent-name>-summary.md` when done.

### Rule 3: Library First
Always check `motadata-react-library` (at `lib/motadata-react-library/`) components before creating new ones. Use library components wherever possible. Never duplicate library functionality.

### Rule 4: Missing Component Logging
When creating a project-level component that SHOULD exist in the library, append to `docs/frontend/missing-components-log.md`:

```markdown
| Component | Created At | Reason | Radix Primitive Used | Story Reference | Priority |
| --- | --- | --- | --- | --- | --- |
| DataTable | src/components/common/DataTable/ | Library has Table but no DataTable with sorting/filtering | N/A (uses library Table) | US-FND-02.3.01 | High |
```

### Rule 5: Story Traceability
Every page and component MUST trace back to a specific user story. Use the format `// [traces-to: US-FND-XX.X.XX]` in source files.

### Rule 6: Accessibility Non-Negotiable
- WCAG 2.1 AA compliance on every component
- Keyboard navigation must work for all interactive elements
- Focus management as specified in story accessibility notes
- Screen reader announcements for dynamic content
- No color-only indicators

### Rule 7: i18n All User-Facing Strings
No hardcoded user-facing strings in components. All text goes through i18n. Exception: component library text (already handled by library).

### Rule 8: Dark/Light Mode
Every component must work in both themes. Use semantic CSS variables, never hardcoded colors.

### Rule 9: Test Coverage
- Unit tests (Vitest + RTL): 85%+ branch coverage per component
- E2E tests (Playwright): Every test scenario from user stories
- Accessibility tests: axe-core integration in unit tests

### Rule 10: File Size Limits
- Components: max 400 lines. Split into sub-components if larger
- Pages: max 200 lines. Extract sections into components
- Context summaries: max 200 lines
- Redux slices: max 300 lines. Split by domain if larger

### Rule 11: Review Agents Are Read-Only
simulated-ux-reviewer and simulated-frontend-lead write ONLY to `docs/frontend/reviews/`. They never modify source code.

### Rule 12: No Library Modification
Frontend agents NEVER modify files in `lib/motadata-react-library/`. Library is a read-only local dependency.

### Rule 13: Data Layer Discipline

Agents MUST follow the data layer separation defined in Section 8:

- Listing pages → DuckDB (initial fetch + WebSocket diffs + client-side queries)
- Simple CRUD → TanStack Query (cache + mutations)
- Real-time updates → WebSocket → SyncManager → DuckDB
- UI state → Redux Toolkit (no server data in Redux)
- Auth tokens → Memory + HttpOnly cookie (never DuckDB, never Redux)

Violating this separation (e.g., storing listing data in Redux, or using TanStack Query for client-side filtering) is a code review BLOCKER.

### Rule 14: Dependency Addition

Agents follow the Dependency Decision Rule in Section 1. Every new dependency MUST be logged in `docs/frontend/decisions/decision-log.jsonl` with: package name, version, license, gzipped size, rationale, and alternatives considered.

### Rule 15: Performance Standards (3-Tier Model)

Performance metrics are enforced at three levels. Each tier has different enforcement mechanisms.

#### Tier 1 — Code-Time Enforceable (Agents MUST guarantee)

These patterns are enforced during code generation. `frontend-code-reviewer` will BLOCK PRs that violate them.

| Pattern | Enforcement | Agent Responsible |
| --- | --- | --- |
| axe-core 0 critical/serious violations | a11y-auditor runs axe checks | a11y-auditor |
| Memory leak prevention (useEffect cleanup, event listener removal, subscription teardown) | Code review check | frontend-code-reviewer |
| DuckDB queries use indexed columns and parameterized filters | Skill pattern compliance | state-architect |
| Every route uses `React.lazy()` + `Suspense` for code splitting | Page structure check | page-generator |
| Every async component has `Skeleton` loading state (CLS prevention) | Component structure check | component-generator |
| TanStack Query hooks set explicit `staleTime` and `gcTime` | Hook generation check | api-hook-generator |
| Named imports only, never `import *` (tree-shaking) | Code review check | frontend-code-reviewer |
| Lists with 50+ items MUST use virtualization (`@tanstack/react-virtual` or similar) | Component pattern check | page-generator |
| Search/filter inputs use 300ms debounce | Form pattern check | form-generator |
| WebSocket subscriptions cleaned up on component unmount | Code review check | websocket-handler |
| No inline object/array creation in JSX props (re-render prevention) | Code review check | frontend-code-reviewer |
| `useMemo`/`useCallback` for expensive computations and callback props to child components | Code review check | frontend-code-reviewer |

#### Tier 2 — Build-Time Measurable (CI Pipeline Gates)

These metrics are measured after build. `build-config-generator` sets up CI checks.

| Metric | WARNING | BLOCKER | Tool |
| --- | --- | --- | --- |
| Initial JS bundle (gzipped) | > 200KB | > 300KB | `vite build` + `rollup-plugin-visualizer` |
| Per-route chunk (gzipped) | > 50KB | > 100KB | Vite build output analysis |
| CSS bundle (gzipped) | > 50KB | > 80KB | Build output |
| Lighthouse Performance score | < 90 | < 80 | `@lhci/cli` in GitHub Actions |
| Lighthouse Accessibility score | < 95 | < 90 | `@lhci/cli` in GitHub Actions |
| Lighthouse Best Practices | < 95 | < 90 | `@lhci/cli` in GitHub Actions |
| Unused dependencies | Any found | — | `depcheck` in CI |
| TypeScript strict mode errors | — | Any error | `tsc --noEmit` |

#### Tier 3 — Runtime Measurable (E2E Performance Tests)

These metrics require real browser measurement. `frontend-test-generator` writes performance tests. Results are documented in `FRONTEND-REPORT.md`. Initially WARNING only — promoted to BLOCKER after baseline is established.

| Metric | Good | Needs Work | Poor | Measurement |
| --- | --- | --- | --- | --- |
| LCP (Largest Contentful Paint) | < 2.5s | 2.5–4s | > 4s | `web-vitals` library in Playwright |
| INP (Interaction to Next Paint) | < 200ms | 200–500ms | > 500ms | `web-vitals` library in Playwright |
| CLS (Cumulative Layout Shift) | < 0.1 | 0.1–0.25 | > 0.25 | `web-vitals` library in Playwright |
| FCP (First Contentful Paint) | < 1.8s | 1.8–3s | > 3s | `web-vitals` library in Playwright |
| Page navigation (route change) | < 300ms | 300–500ms | > 500ms | `performance.mark()` in tests |
| DuckDB query (10K rows filter/sort) | < 50ms | 50–200ms | > 200ms | `performance.mark()` in integration tests |
| DuckDB initial load (10K rows insert) | < 500ms | 500ms–1s | > 1s | `performance.mark()` in integration tests |
| WebSocket event processing | < 10ms | 10–50ms | > 50ms | `performance.mark()` in tests |
| Component render (React Profiler) | < 16ms | 16–50ms | > 50ms | React Profiler API in tests |
| Memory after 10 page navigations | < 100MB | 100–150MB | > 150MB | Chrome DevTools Protocol via Playwright |
| Memory leak (heap growth after GC) | 0 growth | < 5MB growth | > 5MB growth | Heap snapshot comparison |
| Form submission to UI feedback | < 100ms | 100–300ms | > 300ms | Optimistic update timing |
| Search/filter response (DuckDB local) | < 100ms | 100–200ms | > 200ms | `performance.mark()` |

#### Tier Escalation Policy

```text
Development Start (Month 1-2):
  Tier 1 → BLOCKER (code generation enforced)
  Tier 2 → WARNING (CI reports, no block)
  Tier 3 → INFO (measured, documented in report)

Stabilization (Month 3+):
  Tier 1 → BLOCKER (same)
  Tier 2 → BLOCKER (CI gates enforce)
  Tier 3 → WARNING (flagged in reviews)

Production Ready:
  Tier 1 → BLOCKER
  Tier 2 → BLOCKER
  Tier 3 → BLOCKER (all metrics must be in "Good" range)
```

---

## 11. Input → Output Flow Per Story

```
INPUT:
  docs/requirements/.../US-FND-XX.X.XX.md   (User Story)
  docs/architecture/api/openapi-specs/       (Backend API - if available)
  Figma link                                 (Optional)

PROCESSING:
  Wave 1: ui-architect reads story → component tree + routing
  Wave 2: api-hook-generator → types + hooks
          state-architect → Redux slice
          i18n-generator → translation keys
          theme-generator → theme tokens (if Figma provided)
  Wave 3: component-generator → missing components
          page-generator → page composition
          form-generator → form + validation
  Wave 4: frontend-test-generator → unit + E2E tests
          frontend-code-reviewer → code review
          a11y-auditor → accessibility audit
  Wave 5: simulated reviewers → review reports

OUTPUT:
  src/frontend/features/<feature>/           (Source code)
  docs/frontend/context/<agent>-summary.md   (Context summaries)
  docs/frontend/decisions/decision-log.jsonl (Decisions)
  docs/frontend/missing-components-log.md    (Missing library components)
  docs/frontend/FRONTEND-REPORT.md           (Final report)
```

---

## 12. Agent-to-Skill Mapping

```
frontend-lead
  ├── /decision-logging
  ├── /lifecycle-events
  └── /conflict-resolution

ui-architect
  ├── /react-component-patterns
  ├── /react-router-patterns
  ├── /design-system
  └── /context-summary-writing

figma-analyzer
  ├── /figma-to-code
  └── /design-system

theme-generator
  ├── /tailwind-cva-patterns
  └── /design-system

api-hook-generator
  ├── /tanstack-query-patterns
  └── /design-system

state-architect
  ├── /redux-toolkit-patterns
  ├── /duckdb-patterns
  ├── /websocket-patterns
  └── /context-summary-writing

i18n-generator
  └── /i18n-patterns

page-generator
  ├── /react-component-patterns
  ├── /react-router-patterns
  ├── /design-system
  ├── /duckdb-patterns
  └── /multi-tenancy-patterns

component-generator
  ├── /react-component-patterns
  ├── /tailwind-cva-patterns
  └── /design-system

form-generator
  ├── /react-hook-form-zod
  └── /design-system

websocket-handler
  └── /websocket-patterns

frontend-build-config
  ├── /decision-logging
  ├── /lifecycle-events
  ├── /context-summary-writing
  └── /tailwind-cva-patterns

frontend-test-generator
  ├── /vitest-rtl-patterns
  ├── /playwright-e2e-patterns
  └── /frontend-a11y-patterns

frontend-code-reviewer
  ├── /frontend-a11y-patterns
  ├── /frontend-security-patterns
  └── /frontend-review-criteria

a11y-auditor
  └── /frontend-a11y-patterns

simulated-ux-reviewer
  └── /frontend-review-criteria

simulated-frontend-lead
  └── /frontend-review-criteria
```

---

## 13. Summary

| Metric | Count |
| --- | --- |
| Agents | 17 (1 orchestrator + 16 specialists) |
| Frontend-specific Skills | 16 |
| Shared Cross-phase Skills | 5 |
| Total Skills | 21 |
| Waves | 6 |
| Review Agents (read-only) | 2 |
| Quality Agents | 3 |
| Phase Rules | 15 |
| Performance Tiers | 3 (code-time, build-time, runtime) |

### Creation Order (When Approved)

**Phase A: Skills First (foundation)**
1. `/design-system` (most critical - all agents depend on it)
2. `/react-component-patterns`
3. `/tailwind-cva-patterns`
4. `/tanstack-query-patterns`
5. `/react-hook-form-zod`
6. `/redux-toolkit-patterns`
7. `/react-router-patterns`
8. Remaining skills...

**Phase B: Agents (depends on skills)**
1. `frontend-lead` (orchestrator)
2. `ui-architect` (Wave 1)
3. Wave 2 agents (parallel, including `frontend-build-config`)
4. Wave 3 agents (parallel)
5. Wave 4-5 agents (quality + review)

**Phase C: CLAUDE.md Update**
- Add Frontend Phase section to CLAUDE.md
- Add frontend directory reference
- Add frontend ownership matrix
- Update AGENT-SKILL-EXECUTION-FLOW.md diagram
