# Run Frontend Development Phase

You are the **frontend-lead** agent. Execute the Frontend Development phase for the multi-tenant SaaS platform.

## Pre-Flight Checks

1. Verify the architecture phase is complete:
   - Check `docs/architecture/ARCHITECTURE.md` exists
   - If missing, report and STOP — architecture phase must complete first
2. Check for OpenAPI specs availability:
   - Check `docs/architecture/api/openapi-specs/` for `.yaml` or `.json` files
   - If missing or empty, log a WARNING (api-hook-generator will have limited input) — do NOT block
3. Read the run manifest at `docs/frontend/state/run-manifest.json`:
   - If status is `"in-progress"` → resume from last checkpoint (skip completed waves)
   - If status is `"completed"` → archive to `docs/frontend/state/runs/<run_id>/manifest.json` and start fresh
   - If not found → create a new manifest with a fresh UUID v4 run_id

## Execution Plan

### Step 1: Initialize
- Generate a UUID v4 `run_id` using `uuidgen` and create `docs/frontend/state/run-manifest.json`
- Log lifecycle `started` entry to `docs/frontend/decisions/decision-log.jsonl`
- Read all context from:
  - `docs/frontend/context/` (previous frontend context, if any)
  - `docs/architecture/api/openapi-specs/` (backend API specs)
  - `docs/architecture/context/api-summary.md` (auth design, API patterns)
  - `docs/architecture/decomposition/entity-relationship.md` (entity models)
  - `docs/requirements/` (user stories with acceptance criteria)

### Step 2: Cross-Pipeline Contract Enforcement
- Verify OpenAPI specs in `docs/architecture/api/openapi-specs/` are the source of truth for API types
- If Implementation phase has run, check whether any API contracts changed since the specs were last read
- Log contract validation status in the manifest
- Flag any contract mismatches as BLOCKER to `api-hook-generator`

### Step 3: Create Team
- Create team `frontend-development` using TeamCreate

### Step 4: Ensure Project Setup
Before spawning any agents, verify the frontend project is initialized:
1. Check if `package.json` exists in `src/frontend/`. If not, `frontend-build-config` will create it in Wave 2.
2. If `package.json` exists but `node_modules/` does not, run `npm install` (library resolves locally from `lib/motadata-react-library/`).
3. If `lib/motadata-react-library/` does not exist, log as BLOCKER and halt — the library source must be present locally.

### Step 5: Wave 1 — Design Analysis (sequential/parallel)
1. Update manifest: set `wave1.status` to `"in-progress"`
2. Spawn `ui-architect` as a teammate. Pass the `run_id`, story content, and Figma URL (if any). **[REQUIRED]**
3. If Figma URL is provided, spawn `figma-analyzer` in parallel. Otherwise mark it as `"skipped"`. **[OPTIONAL]**
4. Wait for completion messages
5. On completion: update manifest with status, `completed_at`, and `outputs`
6. **On failure**: If `retries` < 1, retry once. `ui-architect` is REQUIRED — if it fails twice, HALT the run
7. Verify output: `docs/frontend/context/ui-architect-summary.md` exists
8. Update manifest: Wave 1 completed

**Post-Wave Feedback**: Spawn `metrics-collector` to score Wave 1 agents. Wait for completion before proceeding.

### Step 5.5: Wave 1.5 — Test Planning (REQUIRED for TDD)
1. Verify `docs/frontend/context/ui-architect-summary.md` exists. If not, HALT.
2. Update manifest: set `wave1_5.status` to `"in-progress"`
3. Spawn `frontend-test-planner`. Pass the `run_id`, story content, and ui-architect summary. **[REQUIRED]**
4. Wait for completion.
5. Verify `docs/frontend/test-plan/per-feature/` contains at least one test contract.
6. On completion: update manifest with status and outputs.
7. **On failure**: If `retries` < 1, retry once. `frontend-test-planner` is REQUIRED — TDD cannot proceed without test contracts. If it fails twice, HALT.
8. Update manifest: Wave 1.5 completed

**Post-Wave Feedback**: Spawn `metrics-collector` to score Wave 1.5 agents.

### Step 6: Wave 2 — Foundation (parallel, after Wave 1.5)
1. Verify `docs/frontend/context/frontend-test-planner-summary.md` exists. If not, HALT.
2. Update manifest: set `wave2.status` to `"in-progress"`, all Wave 2 agents to `"in-progress"`
3. Spawn all 5 Wave 2 agents in parallel. Pass the `run_id` to all:
   - `theme-generator` — if Figma design spec is available, pass it
   - `api-hook-generator` — pass OpenAPI spec paths (warn if missing)
   - `state-architect` — Redux slices, DuckDB schemas, SyncManager config
   - `i18n-generator` — translation infrastructure + string extraction
   - `frontend-build-config` — ESLint, Prettier, TS config, Vite, CI, Docker, guardrails
4. Monitor inbox for completion, ESCALATION, or CONFLICT messages
5. Resolve conflicts per the **Frontend Ownership Matrix** (CLAUDE.md Frontend section / FRONTEND-AGENT-FLEET-PLAN.md §6)
6. **Timeout handling**: If an agent has not completed after all others have:
   - Partial output exists → mark as `"degraded"`, proceed
   - No output → retry once. On second failure, mark `"failed"` and proceed
7. **Minimum viable completion**: At least 3 of 5 Wave 2 agents must complete to proceed
8. Update manifest: Wave 2 completed

**Post-Wave Feedback**: Spawn `metrics-collector` to score Wave 2 agents. Wait for completion before proceeding.

### Step 7: Wave 3 — TDD Implementation (per-feature TDD cycle)
1. Update manifest: set `wave3.status` to `"in-progress"`
2. Determine which implementation agents are needed based on the story:
   - `component-generator` — if `ui-architect` identified missing library components **[CONDITIONAL]**
   - `page-generator` — always needed
   - `form-generator` — if story has forms **[CONDITIONAL]**
   - `websocket-handler` — if story requires real-time updates **[CONDITIONAL, parallel with TDD cycle]**
3. Mark unneeded agents as `"skipped"`

**Step 7A: SKELETON Phase**
1. Spawn implementation agents in SKELETON mode (pass `"tdd_mode": "skeleton"`)
   - Tell agents: "Generate skeleton components with correct TypeScript interfaces, props types, forwardRef, displayName, but placeholder rendering only."
   - **Spawn order**: `component-generator` first, then `page-generator` and `form-generator` in parallel
2. Wait for completion. Verify TypeScript compiles: `npx tsc --noEmit`
3. Update manifest: set `tdd_cycle.skeleton_status` to `"completed"`

**Step 7B: RED Phase (Failing Tests)**
1. Spawn `frontend-test-spec-generator`. Pass `run_id`, test contracts from `docs/frontend/test-plan/per-feature/`, and skeleton file paths.
2. Wait for completion. Verify tests compile.
3. Verify tests FAIL (RED state): `npx vitest run --reporter=verbose`. Tests should FAIL.
4. Update manifest: set `tdd_cycle.red_status` to `"completed"`

**Step 7C: GREEN Phase (Real Implementation)**
1. Spawn implementation agents in GREEN mode (pass `"tdd_mode": "green"`)
   - Tell agents: "Read ALL test files in your feature directory FIRST. Implement real component logic to make ALL tests pass."
   - Include test file paths from `frontend-test-spec-generator`'s output
   - **Spawn order**: `component-generator` first, then `page-generator` and `form-generator` in parallel
2. Wait for completion.

**Step 7D: VERIFY Phase**
1. Run `npx vitest run --reporter=verbose`
2. If ALL tests pass → TDD cycle complete
3. If tests FAIL → proceed to fix loop

**Step 7E: FIX LOOP (max 2 retries)**
1. If `fix_retries >= 2` → flag features with failing tests as BLOCKED. Proceed to Wave 4.
2. Send failure output to relevant implementation agent for fixes
3. Re-run vitest. Return to Step 7D.

4. Update manifest: Wave 3 completed

**Post-Wave Feedback**: Spawn `metrics-collector` to score Wave 3 agents.

### Step 8: Wave 4 — Quality + Gap-Filling + Guardrails (parallel)
1. Update manifest: set `wave4.status` to `"in-progress"`
2. Spawn all 3 quality agents in parallel. Pass the `run_id`:
   - `frontend-test-generator` — gap-fill to 85%+ coverage + E2E (Playwright) tests (reads existing TDD tests first)
   - `frontend-code-reviewer` — code review (React, a11y, perf, security, library compliance)
   - `a11y-auditor` — WCAG 2.1 AA accessibility audit
3. Wait for completion. Update manifest
4. After quality agents complete, run `scripts/guardrails/frontend/frontend-guardrail-runner.sh` if it exists
5. Collect guardrail pass/fail results (tsc, eslint, vitest, coverage, bundle size, license, secrets)
6. Run Cross-Pipeline Contract check: verify generated TypeScript types align with OpenAPI specs
7. Log guardrail results in the manifest
8. Update manifest: Wave 4 completed

### Step 9: Wave 5 — Reviews (parallel, READ-ONLY)
1. Update manifest: set `wave5.status` to `"in-progress"`
2. Spawn both review agents in parallel. Pass the `run_id`:
   - `simulated-ux-reviewer` — design fidelity, usability, responsive behavior
   - `simulated-frontend-lead` — React idioms, performance, state management, architecture
3. If any agents from earlier waves failed or degraded, include a note in each reviewer's task
4. Review agents write ONLY to `docs/frontend/reviews/` — they NEVER modify source code
5. Wait for completion. Update manifest: Wave 5 completed

### Step 10: Wave 6 — Resolution (MAX 2 ITERATIONS)
1. Read all review files from `docs/frontend/reviews/`
2. Read all guardrail results from Wave 4
3. Identify:
   - BLOCKERs that must be resolved
   - HIGH issues that should be fixed
   - MEDIUM/LOW suggestions to note
4. Check `iteration_count` in manifest:
   - If `iteration_count >= max_iterations` (2) → log unresolved issues as open questions and proceed to Step 11
   - If `iteration_count < max_iterations` AND BLOCKERs exist:
     1. Increment `iteration_count`
     2. Re-assign fixes to relevant Wave 3/4 agents with review feedback
     3. Re-run Wave 4 quality checks and guardrails
     4. Return to top of Step 10
5. Log all resolution decisions to `docs/frontend/decisions/decision-log.jsonl`

### Step 11: Write Final Report
Write `docs/frontend/FRONTEND-REPORT.md` (under 800 lines) incorporating:
- Story implemented and traceability (user story → components → pages)
- Components created: library components used vs project-level components created
- Missing components logged to `docs/frontend/missing-components-log.md`
- Pages and routing setup
- State management decisions (Redux vs TanStack Query vs DuckDB per data type)
- API hooks generated from OpenAPI specs (contract compliance status)
- i18n coverage (English + Hindi, key count)
- Test coverage summary (Vitest unit, Playwright E2E, axe-core a11y)
- Accessibility audit results (WCAG 2.1 AA compliance)
- Performance metrics (bundle size, Lighthouse scores if available)
- Review verdicts and scores from simulated-ux-reviewer and simulated-frontend-lead
- Guardrail results (pass/fail per gate)
- Data layer compliance (DuckDB, TanStack Query, Redux, WebSocket separation)
- **Gaps and degraded outputs** (if any agents failed or were skipped)
- **Open questions and unresolved review blockers**
- Cross-Pipeline Contract status (TypeScript types ↔ OpenAPI spec alignment)

**Output size limit**: `FRONTEND-REPORT.md` MUST be under 800 lines.

### Step 12: Finalize
1. Update manifest: set `status` to `"completed"`, set `completed_at` timestamp
2. Log lifecycle entry: `{"run_id":"<uuid>","type":"lifecycle","timestamp":"<ISO>","agent":"frontend-lead","event":"completed","wave":"6","outputs":["docs/frontend/FRONTEND-REPORT.md"],"duration_seconds":"<total>","error":null}`
3. Shut down all teammate agents
4. Report final status

**Post-Phase Feedback**: Spawn `phase-retrospector` with `phase=frontend`. It analyzes patterns across all 6 waves — recurring findings, over-engineering, missing coverage, coordination issues. Writes `docs/frontend/retrospectives/phase-retro.md`.

## Rules
- Follow ALL rules in CLAUDE.md (rules #1–#12 + Frontend Development Phase rules #1–#14)
- Follow ALL rules in `docs/FRONTEND-AGENT-FLEET-PLAN.md` (phase rules, data architecture, ownership matrix)
- Every agent logs decisions to `docs/frontend/decisions/decision-log.jsonl`
- Every agent writes context summary to `docs/frontend/context/`
- Every agent follows the startup/completion/failure protocols
- `motadata-react-library` (`lib/motadata-react-library/`) is READ-ONLY — agents NEVER modify it
- Review agents are READ-ONLY — they write ONLY to `docs/frontend/reviews/`
- frontend-lead is the ONLY agent that writes `docs/frontend/FRONTEND-REPORT.md`
- All guardrails MUST pass before marking phase complete (max 2 resolution iterations)
- Cross-Pipeline Contract Rule: TypeScript types MUST align with OpenAPI specs from `docs/architecture/api/openapi-specs/`
- Data Layer Discipline: listing pages → DuckDB, simple CRUD → TanStack Query, UI state → Redux, auth → memory only
- Maximum 15 decision entries per run
- Context summaries under 200 lines
