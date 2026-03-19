# Frontend Development Phase

> This document is the authoritative reference for all agents in the Frontend phase.
> Core rules (#1-#12) are in [CLAUDE.md](../CLAUDE.md). This file contains phase-specific additions.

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
| Frontend test strategy and per-story TDD contracts | frontend-test-planner | ui-architect, frontend-test-spec-generator | Wave 1.5 — per-story test-first contracts from AC |
| Frontend story spec extraction | frontend-story-spec-extractor | frontend-test-planner, component-generator | Wave 3B — story → frontend implementation spec |
| TDD test specifications (RED phase, per story) | frontend-test-spec-generator | frontend-test-planner, component-generator, page-generator, form-generator | Wave 3B — failing tests per story's AC |
| Feature-level frontend validation | frontend-feature-guardian | frontend-lead, component-generator | At feature boundaries — cross-story coherence |
| Page-level React components (SCAFFOLD + STORY GREEN) | page-generator | component-generator | Scaffold once, then per-story GREEN |
| Project-level components (SCAFFOLD + STORY GREEN) | component-generator | page-generator | Scaffold once, then per-story GREEN |
| Form schemas and validation (SCAFFOLD + STORY GREEN) | form-generator | page-generator | Zod schemas in scaffold, per-story RHF wiring |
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
                             story-batches.json, per-feature test contracts, traceability matrix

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
        → Types/props/interfaces for ALL stories in the feature
        → Placeholder rendering, compiles but no behavior
        → npx tsc --noEmit MUST pass

Wave 3B (Story-by-Story TDD — ordered by dependency, parallel within batches):
  For each story batch (from docs/frontend/test-plan/story-batches.json):
    For each story in batch (parallel):
      1. frontend-story-spec-extractor → extract frontend implementation spec
      2. frontend-test-spec-generator (RED) → Vitest + RTL tests from story AC
         → Tests COMPILE but FAIL against scaffolds
         → Every test: // [traces-to: <story-id>/<TS-XX>]
      3. component-generator + page-generator + form-generator (STORY GREEN)
         → Implement ONLY this story's behavior
         → MINIMUM code to pass THIS story's tests
         → // [traces-to: <story-id>] in every file
      4. frontend-lead (VERIFY)
         → npx vitest run --reporter=verbose
         → Story tests pass + no regressions
      5. if FAIL → GREEN agents fix (max 2 retries), else flag BLOCKED & continue

    At feature boundaries (all stories in feature done):
      frontend-feature-guardian → validate cross-story behavior
        → Routing, form consistency, i18n coverage, a11y, state
        → Verdict: PASS / NEEDS-FIX / BLOCKED

Wave 4 (Quality + Gap-Filling + Build Verification + Guardrails — parallel then sequential):
  ├── frontend-test-generator   Gap-fill to 85%+ coverage + E2E (Playwright) + smoke tests + mocks
  ├── frontend-code-reviewer    Code review (7 categories, scored)
  ├── a11y-auditor              WCAG 2.1 AA accessibility audit
  └── frontend-guardrails       Automated: tsc, eslint, vitest, coverage, bundle, license, secrets,
                                 build verification (vite build → dist/), E2E smoke (Playwright mocked),
                                 import-check (library import validation), i18n-check (translation key cross-reference),
                                 story-coverage-check (story traceability verification)

Wave 5 (Reviews — parallel, READ-ONLY):
  ├── simulated-ux-reviewer       Design fidelity, usability, responsive behavior
  └── simulated-frontend-lead     React idioms, performance, state management, architecture

Wave 6 (Resolution — MANDATORY post-iteration review per CLAUDE.md Rule #13):
  6.1: frontend-lead routes review findings to fix agents
  6.2: Fix agents apply targeted changes
  6.3: Re-run ALL guardrails (tsc, eslint, vitest, coverage, bundle, license, secrets, build, E2E smoke)
  6.4: Re-run ALL Wave 5 review agents against updated artifacts (NON-NEGOTIABLE)
  6.5: If new blockers found AND iteration < max → loop back to 6.1
  6.6: If no blockers → write FRONTEND-REPORT.md
  6.7: If iteration >= max → log unresolved items, write report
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
  │   ├── traceability-matrix.md    — Story AC to test mapping
  │   ├── mock-data-shapes.md       — Mock data definitions for test setup
  │   ├── story-frontend-map.json   — Story-to-frontend-feature mapping
  │   ├── story-batches.json        — Story execution order (batches by dependency)
  │   ├── per-story/                — Per-story TDD test contracts
  │   └── per-feature/              — Per-feature validation contracts for feature-guardian
  ├── specs/                    — frontend-story-spec-extractor outputs
  │   └── <story-id>.json          — Frontend implementation spec per story
  ├── reviews/                  — Review agent outputs (code review, a11y, UX, lead)
  │   └── feature-<feature-id>.md  — Frontend feature guardian reports
  ├── state/                    — Run manifest & workflow state (managed by frontend-lead)
  ├── state/runs/               — ARCHIVE: Previous run manifests
  ├── design-specs/             — Figma design specs (when available)
  ├── missing-components-log.md — Components created that should be in library
  └── FRONTEND-REPORT.md        — Final synthesis (frontend-lead only)

scripts/guardrails/frontend/       — Frontend guardrail scripts (tsc, eslint, vitest, coverage, bundle, license, secrets, import-check, i18n-check)

nginx.conf                          — Nginx SPA configuration (security headers, caching, proxy)
docker-compose.frontend.yml         — Frontend-only Docker Compose
docker-compose.e2e.yml              — Full-stack E2E Docker Compose (frontend + backend + DB + NATS)
docs/frontend/deployment-spec.md    — Frontend deployment specification for backend/DevOps integration
```
