# Run Feedback & Self-Learning Pipeline

You are orchestrating the **Feedback & Self-Learning phase**. This runs AFTER all 4 development phases (Architecture → Detailed Design → Implementation → Testing) to close the feedback loop and make the system learn from its own outputs.

## Pre-Flight Checks

1. Verify at least one phase has completed:
   - Check for any of: `docs/architecture/ARCHITECTURE.md`, `docs/implementation/IMPLEMENTATION-REPORT.md`, `docs/testing/TESTING-REPORT.md`
   - If none exist, report and STOP — nothing to analyze
2. Check `.feedback/metrics/agent-telemetry.jsonl` — if empty, this is the first feedback run

## Execution Plan

### Step 1: Collect Telemetry (Wave 1)
- Spawn `metrics-collector` agent
- It reads all phase manifests, decision logs, review files, guardrail reports
- Computes quality score (0.0–1.0) per agent using the standard formula
- Appends results to `.feedback/metrics/agent-telemetry.jsonl`
- Wait for completion

### Step 2: Phase Retrospective (Wave 2)
- Spawn `phase-retrospector` agent
- For each completed phase, it analyzes patterns: recurring findings, over-engineering signals, missing coverage, coordination issues
- Produces `docs/<phase>/retrospectives/phase-retro.md` for each phase
- Wait for completion

### Step 3: Cross-Phase Analysis (Wave 3 — parallel)
- Spawn `root-cause-tracer` and `improvement-planner` in parallel
- root-cause-tracer: traces HIGH/CRITICAL defects backward through phases → `.feedback/learning/backpatch-log.jsonl`
- improvement-planner: reads backpatches + retrospectives → `.feedback/learning/improvement-plan.md` + evolution proposals
- Wait for both to complete

### Step 4: Learning & Evolution (Wave 4 — parallel)
- Spawn `learning-engine` and `baseline-manager` in parallel
- learning-engine: compares with previous runs, detects cross-run patterns, applies safe improvements (prompt patches, new skills), writes evolution report
- baseline-manager: updates quality/coverage/performance baselines, detects regressions
- Wait for both to complete

### Step 5: Verify & Report
- Run `scripts/feedback/evolution-runner.sh` for automated checks
- Summarize what was learned, what was applied, what was proposed
- Report final status:
  - Agents improved/regressed
  - Prompt patches applied
  - New skills created
  - New guardrails created
  - Baseline changes
  - Proposals awaiting human review

## Safety Constraints
- Max 10 prompt patches per run (append-only to `## Learned Patterns`)
- Max 3 new skills auto-created per run
- Max 2 new guardrails auto-created per run
- Major prompt changes are proposals only — write to `.feedback/learning/evolution/prompt-patches/`
- Never delete existing agent instructions, skills, or guardrails
- Require pattern to appear in 2+ runs before auto-applying (except CRITICAL severity)

## Integration Points
- This phase is triggered automatically via SubagentStop hook on `testing-lead`
- Can also be run manually at any time via `/run-feedback`
- Reads from ALL previous phases but never modifies their outputs
- Writes improvements that take effect on the NEXT pipeline run
