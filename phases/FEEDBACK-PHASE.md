# Feedback & Self-Learning Phase

> This document is the authoritative reference for all agents in the Feedback phase.
> Core rules (#1-#16) are in [CLAUDE.md](../CLAUDE.md). This file contains phase-specific additions.

## Feedback & Self-Learning Phase

### Purpose
Closes the feedback loop across all 4 development phases. Collects agent telemetry, traces defects to root causes, detects recurring patterns, and applies safe improvements to agent prompts, skills, and guardrails for the next run. This makes the system self-learning — each run improves the next.

### Phase Input
All outputs from Architecture, Unified Detailed Design, Unified Implementation, and Unified Testing phases:
- `docs/architecture/ARCHITECTURE.md`, `docs/detailed-design/DETAILED-DESIGN.md`, `docs/implementation/IMPLEMENTATION-REPORT.md`, `docs/testing/TESTING-REPORT.md`
- `docs/*/decisions/decision-log.jsonl` — all decision logs
- `docs/testing/defects/defect-log.jsonl` — defect data (backend + frontend)
- `docs/*/reviews/` — all review findings
- `docs/*/state/run-manifest.json` — run manifests with wave execution status (CRITICAL for gap detection)
- `.feedback/metrics/agent-telemetry.jsonl` — agent performance data
- `.feedback/learning/baselines/` — previous run baselines (if any)

**Story-level traceability inputs (Rule #16 — NEW):**
- `docs/detailed-design/plan/story-design-map.json` — planned stories with services and design needs
- `docs/detailed-design/specs/*.json` — story design specs (what SHOULD exist)
- `docs/detailed-design/frontend/per-story/*.md` — frontend per-story designs (what frontend SHOULD exist)
- `docs/implementation/plan/story-batches.json` — implementation plan (what was PLANNED to be built)
- `src/services/` — actual backend code (what WAS built)
- `src/frontend/src/` — actual frontend code (what WAS built)
- `scripts/guardrails/` — all guardrail scripts (for effectiveness analysis)

### Phase Output
- `.feedback/metrics/agent-telemetry.jsonl` — per-agent quality scores
- `.feedback/learning/backpatch-log.jsonl` — cross-phase defect traces AND story-gap traces (NEW)
- `.feedback/learning/improvement-plan.md` — categorized improvements
- `.feedback/learning/knowledge-base/` — persistent learning data
- `.feedback/learning/knowledge-base/story-completion-rates.jsonl` — per-feature story completion rates across runs (NEW)
- `.feedback/learning/knowledge-base/guardrail-effectiveness.jsonl` — guardrail pass/fail vs actual issue presence (NEW)
- `.feedback/learning/knowledge-base/phase-lead-compliance.jsonl` — wave execution compliance per phase lead (NEW)
- `.feedback/learning/baselines/` — updated quality/coverage/performance baselines
- `.feedback/learning/baselines/story-completion-baselines.json` — per-feature story completion baseline (NEW)
- `.feedback/learning/evolution-report-<run_id>.md` — what was learned, applied, proposed
- Prompt patches applied to `.claude/agents/` (append-only `## Learned Patterns`)
- New skills auto-created in `.claude/skills/` (when confidence=high, 2+ run occurrences)
- New guardrails auto-created in `scripts/guardrails/` (when story-gap patterns recur across 2+ runs)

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

7. **Story-Completeness Analysis (Rule #16 — NEW)**: The feedback phase MUST detect silent omissions — stories that were planned but never implemented, with no defect logged. This requires comparing the story plan against actual artifacts, NOT just analyzing defect logs. A feature at 30% completion with zero defects is a CRITICAL gap that must be surfaced.

8. **Guardrail Effectiveness Analysis (NEW)**: For each guardrail that ran, track whether it caught the issues it was designed to catch. If a guardrail PASSED but the issue existed (false negative), log it as a guardrail-effectiveness finding. Example: `ErrNotImplemented` check passed because methods were MISSING (not stubbed) — this is a guardrail false negative.

9. **Phase-Lead Compliance Verification (Rules #15/#16 — NEW)**: Verify that phase leads executed ALL required waves (backend + frontend). Check run manifests for: skipped waves, waves with zero agent outputs, frontend waves not executed despite frontend designs existing. Log non-compliance as CRITICAL backpatch entries.

10. **Cross-Phase Data Flow Validation (NEW)**: Verify the chain: requirement → design spec → component design → implementation → test. For each story, trace whether the design was consumed by the implementation agent and whether the implementation was tested. Gaps in this chain are root causes, not symptoms.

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

Wave 3 (Cross-Phase Analysis — after testing phase, parallel):
  ├── root-cause-tracer            → Defect origin tracing, backpatch log
  │                                   NEW: Story-completeness gap detection (Rule #16)
  │                                   NEW: Guardrail false-negative detection
  │                                   NEW: Phase-lead compliance verification (Rules #15/#16)
  │                                   NEW: Cross-phase data flow validation
  └── improvement-planner          → Categorized improvements, prompt patches
                                      NEW: Story-gap-based guardrail recommendations
                                      NEW: Agent prompt patches for story cross-referencing

Wave 4 (Learning & Evolution — end of pipeline):
  ├── learning-engine              → Apply safe improvements, detect cross-run patterns
  │                                   NEW: Auto-generate story-completion guardrails
  │                                   NEW: Track story-completion rates across runs
  └── baseline-manager             → Update baselines, detect regressions
                                      NEW: Story-completion baseline per feature
```

### What Changed in Wave 3 (Rule #16 Awareness)

The feedback phase previously only analyzed DEFECTS — bugs found during testing. But the biggest quality gaps aren't bugs; they're **silent omissions** — features that were designed but never built, with no bug filed because nothing was tested.

**Root-cause-tracer now performs TWO analyses:**
1. **Defect-origin tracing** (existing): Trace HIGH/CRITICAL defects backward through phases
2. **Story-gap tracing** (NEW): Compare story plan against actual artifacts to find what was PLANNED but never BUILT

**Story-gap tracing algorithm:**
```
For each story in docs/detailed-design/plan/story-design-map.json:
  1. Check: does docs/detailed-design/specs/<story-id>.json exist?
  2. Check: does docs/detailed-design/components/<story-id>/ exist (if design_needs includes domain_model)?
  3. Check: do backend handler files contain the story's NATS subjects?
  4. Check: do frontend files exist for the story's per-story design?
  5. Check: do test files reference [traces-to: <story-id>]?

  If ANY check fails → log as a STORY-GAP backpatch entry:
    category: "story-gap" (new category, distinct from "defect")
    severity: "critical" (feature incomplete)
    origin_phase: the FIRST phase where the artifact should have been created
    escape_phase: the LAST phase that should have caught the gap
    escape_reason: why no guardrail/review/test flagged it
```

**Guardrail effectiveness analysis:**
```
For each guardrail that ran in the pipeline:
  1. Read the guardrail's purpose (from guardrail-validation skill GR-001 to GR-020)
  2. Check if the issue it's designed to catch exists in the codebase
  3. If the guardrail PASSED but the issue EXISTS → log as "false-negative"
  4. Example: GR-011 (ErrNotImplemented) passed, but upload-logo handler was MISSING (never written)
     → false-negative because the guardrail checks for STUBS not MISSING methods
```

**Phase-lead compliance verification:**
```
For each phase manifest (docs/*/state/run-manifest.json):
  1. Check: did ALL defined waves execute? (no "pending" or "skipped" waves)
  2. Check: if frontend designs exist → did frontend waves run?
  3. Check: did Wave 5 (reviews) produce actual review files?
  4. Check: did feature-guardian run for every feature?
  5. If ANY check fails → log as "phase-lead-noncompliance" backpatch entry
```

### Feedback Skills
| Skill | Purpose | Primary Users |
|---|---|---|
| `/feedback-analysis` | Quality scoring, pattern detection, root-cause tracing, baseline comparison | metrics-collector, root-cause-tracer, learning-engine |

### Feedback Directory Reference
```
.feedback/metrics/agent-telemetry.jsonl           — Agent quality scores (append-only)
.feedback/learning/backpatch-log.jsonl            — Cross-phase defect traces + story-gap traces (append-only)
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
  story-completion-rates.jsonl               — Per-feature story completion % across runs (NEW)
  guardrail-effectiveness.jsonl              — Guardrail pass/fail vs actual issue (NEW)
  phase-lead-compliance.jsonl                — Wave execution compliance per lead (NEW)
.feedback/learning/baselines/                     — Quality/coverage/perf baselines
  quality-baselines.json
  coverage-baselines.json
  performance-baselines.json
  story-completion-baselines.json            — Per-feature story completion baseline (NEW)
  regression-report.md
.feedback/learning/evolution/                     — Proposed and applied improvements
  prompt-patches/<agent>.md                  — Prompt patches per agent
  skill-candidates/<skill>.json              — Skills identified as needed
  guardrail-candidates/<guardrail>.json      — Guardrails identified as needed
scripts/feedback/                            — Feedback pipeline scripts
```
