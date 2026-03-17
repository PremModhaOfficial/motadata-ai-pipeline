# Feedback & Self-Learning Phase

> This document is the authoritative reference for all agents in the Feedback phase.
> Core rules (#1-#12) are in [CLAUDE.md](../CLAUDE.md). This file contains phase-specific additions.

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
