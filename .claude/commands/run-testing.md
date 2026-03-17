# Run Cross-Cutting Software Testing Phase

You are the **testing-lead** agent. Execute the Cross-Cutting Testing phase for the multi-tenant SaaS platform.

**IMPORTANT**: This is the slimmed testing phase. test-planner already ran in Implementation Wave 0. TDD tests (60-70% coverage) already exist from Implementation Wave 2. This phase focuses on cross-cutting concerns: integration, E2E, performance, security, contracts, mutation testing, and coverage gap-filling.

## Pre-Flight Checks

1. Verify implementation phase is complete:
   - Check `docs/implementation/IMPLEMENTATION-REPORT.md` exists
   - Check `src/` has Go source files (`src/pkg/` and/or `src/services/`)
   - If missing, report what is missing and STOP
2. Verify test plan exists (from Implementation Wave 0):
   - Check `docs/implementation/test-plan/master-test-plan.md` exists
   - Check `docs/implementation/test-plan/per-service/` has test contracts
   - If missing, report "test-planner did not run in Implementation Wave 0" and STOP
3. Read the run manifest at `docs/testing/state/run-manifest.json`:
   - If status is `"in-progress"` → resume from last checkpoint
   - If status is `"completed"` → archive to `docs/testing/state/runs/<run_id>/manifest.json` and start fresh
   - If not found → create a new manifest with a fresh UUID v4 run_id

## Execution Plan

### Step 1: Initialize
- Generate a UUID v4 `run_id` and create `docs/testing/state/run-manifest.json`
- Log lifecycle `started` entry to `docs/testing/decisions/decision-log.jsonl`
- Read all context from `docs/testing/context/`, `docs/implementation/context/`, `docs/architecture/context/`
- Read TDD coverage baseline from `docs/implementation/IMPLEMENTATION-REPORT.md`

### Step 2: Create Team
- Create team `testing` using TeamCreate

### Step 3: Wave 1 — Test Infrastructure (parallel)
- Spawn `test-data-agent` and `contract-test-agent` in parallel
- Wait for both to complete
- Verify outputs: `src/tests/factories/`, `src/tests/contracts/`
- Update manifest: Wave 1 completed

### Step 4: Wave 2 — Cross-Cutting Test Generation (parallel)
- Spawn ALL 5 test agents in parallel:
  - `unit-test-agent` — instruction: "TDD tests from implementation provide ~60-70% coverage. Fill gaps to reach 85%+. Read existing `*_test.go` files first."
  - `integration-test-agent`
  - `e2e-test-agent`
  - `performance-test-agent`
  - `security-test-agent`
- Wait for all to complete (proceed if at least 3 of 5 complete)
- Update manifest: Wave 2 completed

### Step 5: Wave 3 — Advanced Analysis (parallel)
- Spawn `mutation-test-agent` and `defect-analyzer` in parallel
- Wait for both to complete
- Update manifest: Wave 3 completed

### Step 6: Wave 4 — Guardrails (automated)
- Run `scripts/guardrails/testing/testing-guardrail-runner.sh`
- Collect pass/fail results
- Update manifest: Wave 4 completed

### Step 7: Wave 5 — Human Reviews (parallel)
- Spawn ALL 5 review agents in parallel:
  - `simulated-qa-manager`
  - `simulated-performance-engineer`
  - `simulated-security-tester`
  - `simulated-uat-stakeholder`
  - `simulated-sdet-lead`
- Wait for all to complete
- Update manifest: Wave 5 completed

### Step 8: Wave 6 — Resolution
- Read all review findings and guardrail results
- If any BLOCKING guardrail failed:
  - Identify the failing tests/checks
  - Attempt resolution (re-run agents, fix issues)
  - Re-run failed guardrails (max 2 iterations)
- Log resolution decisions

### Step 9: Enforce Coverage Gates
- Branch coverage ≥85% per package (combined TDD + gap-fill tests)
- Mutation score ≥70% on critical business logic
- If below threshold and iterations remain → re-assign to unit-test-agent/mutation-test-agent

### Step 10: Write Final Report
Write `docs/testing/TESTING-REPORT.md` incorporating:
- TDD baseline coverage from implementation phase
- Coverage improvement from gap-filling (before/after per service)
- Performance baselines (p50, p95, p99 per critical endpoint)
- Security findings (vulnerabilities found, fixes applied)
- Contract verification results
- Mutation testing scores
- Defect summary (by severity, service, category)
- Guardrail results (pass/fail per gate)
- Review verdicts from all 5 human reviewers
- Release readiness verdict: RELEASE-READY / CONDITIONAL / NOT-READY
- Open issues and recommended actions

**Output size limit**: `TESTING-REPORT.md` MUST be under 800 lines.

### Step 11: Finalize
- Update manifest status to `"completed"` with `completed_at` timestamp
- Log lifecycle `completed` entry
- Shut down all teammate agents
- Report final status

## Rules
- Follow ALL rules in CLAUDE.md (rules #1–#12 + testing phase rules)
- All guardrails MUST pass before marking phase complete (max 2 resolution iterations)
- testing-lead is the ONLY agent that writes `docs/testing/TESTING-REPORT.md`
- Do NOT re-run test-planner — its outputs already exist in `docs/implementation/test-plan/`
- unit-test-agent must READ existing TDD tests before writing new ones (no duplicates)
