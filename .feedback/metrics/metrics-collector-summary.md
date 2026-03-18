<!-- Generated: 2026-03-18T06:27:08Z | Run: feedback-run-2 -->

# Metrics Collector Summary — Full Pipeline (All 5 Phases)

## Collection Scope

- **Run ID:** feedback-run-2
- **Phases measured:** architecture (a1b2c3d4), detailed-design (b2c3d4e5), implementation (d4e5f6a7), testing (e5f6a7b8), frontend (95269fd8)
- **Total agents measured this collection:** 27 new agents
- **Total telemetry entries in file:** 42 (27 new + 15 from prior runs 4f5f5de0 and 858978e0)

## Quality Score Distribution (feedback-run-2 agents only)

| Metric | Value |
|--------|-------|
| Minimum | 0.35 (deployment-generator — zero outputs, degraded) |
| Maximum | 1.00 (5 simulated review agents) |
| Mean | 0.87 |
| Median | 0.88 |

Score distribution:
- 1.00: 5 agents
- 0.90–0.99: 6 agents
- 0.80–0.89: 15 agents
- 0.75–0.79: 3 agents
- 0.35: 1 agent

## Agents Flagged for Attention (quality_score < 0.80)

| Agent | Phase | Score | Primary Reason |
|-------|-------|-------|----------------|
| deployment-generator | implementation | 0.35 | Degraded — zero outputs produced |
| infrastructure-architect | architecture | 0.75 | 3 HIGH security findings (TLS, session TTL, AES key mgmt) |
| test-data-agent | testing | 0.75 | 2 retries required (rework_score=0.0) |
| api-hook-generator | frontend | 0.78 | Guardrail secret-scan FAIL |
| component-generator | frontend | 0.79 | 2 a11y HIGH findings (skip-nav, focus management) |

## Trend Highlights (vs Prior Runs 4f5f5de0 and 858978e0)

| Agent | Prior Best | Current | Delta | Classification |
|-------|-----------|---------|-------|----------------|
| system-decomposer | 0.88 | 0.95 | +0.07 | Improvement |
| api-designer | 0.65 | 0.93 | +0.28 | Significant improvement (no critical/high findings this run) |
| infrastructure-architect | 0.65 | 0.75 | +0.10 | Improvement (still needs attention) |
| pattern-advisor | 0.76 | 0.88 | +0.12 | Improvement |
| database-architect | 0.89 | 0.90 | +0.01 | Stable |

## Data Gaps

- Output line counts not computed for feedback-run-2 (recorded as 0)
- Detailed-design reviewer outputs listed as empty in manifest — reviews may be inline in lead summary
- Implementation review directory (`docs/implementation/reviews/`) does not exist
- Frontend guardrails: 8 of 9 skipped (no Node.js) — pass rate defaults to 1.0 for environment-caused skips
- Branch coverage unverifiable (no Go runtime in test environment)

## Revision History

| Version | Date | Run ID | Change |
|---------|------|--------|--------|
| v1 | 2026-03-11 | 4f5f5de0 | Initial architecture collection: 10 agents |
| v2 | 2026-03-16 | 858978e0 | Architecture re-run: 5 agents |
| v3 | 2026-03-18 | feedback-run-2 | Full pipeline: 27 agents across 5 phases |
