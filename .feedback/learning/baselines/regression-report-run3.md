<!-- Generated: 2026-03-19T15:00:00Z | Run: f3a8c9b1-2d4e-5f6a-7b8c-9d0e1f2a3b4c -->
# Baseline Regression Report — Run 3

## Summary
- **Run ID**: f3a8c9b1-2d4e-5f6a-7b8c-9d0e1f2a3b4c
- **Total agents measured**: 54 (across 5 phases)
- **Baselines compared**: 37 quality (agents with prior data), 5 coverage, 6 performance SLOs
- **Regressions detected**: 5 quality regressions (4 confirmed >0.10, 1 borderline at threshold)
- **Improvements detected**: 13 baselines raised
- **New baselines established**: 17 (new agents first observed in run 3)
- **Baseline reset performed**: No (run 3 of 5; next reset at run 5)
- **Event-driven compliance**: 100% — COMPLIANT

---

## Quality Regressions

| Agent | Phase | Baseline | Current | Delta | Status |
|-------|-------|----------|---------|-------|--------|
| page-generator | frontend | 0.81 | 0.63 | -0.18 | REGRESSION (exceeds -0.10 threshold) |
| component-generator | frontend | 0.79 | 0.64 | -0.15 | REGRESSION (exceeds -0.10 threshold) |
| data-model-designer | detailed-design | 0.83 | 0.71 | -0.12 | REGRESSION (exceeds -0.10 threshold) |
| interface-designer | detailed-design | 0.83 | 0.72 | -0.11 | REGRESSION (exceeds -0.10 threshold) |
| build-config-generator | implementation | 0.88 | 0.78 | -0.10 | BORDERLINE — at threshold, flagged for monitoring |

### Regression Analysis

**page-generator (-0.18)** — Highest regression this run. FLR-005 HIGH finding persists after 2 fix iterations: `Math.min(totalPages, 5)` hard-caps pagination at 5 pages. This was a regression introduced during Wave 6 resolution loop when fixing H8. Root cause: rework introduced a new defect. 2 consecutive runs declining (0.81 → 0.63). Trend: declining.

**component-generator (-0.15)** — FCR-007 HIGH persists: raw `<thead>/<tbody>/<tr>` elements instead of library DataTable component. 2 retries in resolution loop made no change. At max retry threshold. 2 consecutive runs declining (0.79 → 0.64). Trend: declining.

**data-model-designer (-0.12)** — CRITICAL finding: missing GDPR `erased` status in `identity_users` CHECK constraint. Rework iteration applied (1 retry). Fixed downstream by migration-generator in implementation phase but design artifact still contains the gap. First appearance with prior baseline — run 2 was initial baseline from a different source run.

**interface-designer (-0.11)** — 3 HIGH security findings: NATS subject injection (H01), reset token exposure (H02), password redaction missing (H03). All fixed in rework iteration but rework score still penalizes. 1 rework iteration needed.

**build-config-generator (-0.10)** — Exactly at threshold. go.mod concurrent write conflict with sdk-implementor (co-wave, same file), CI tests not gating build (HIGH), .gitignore incorrect template (HIGH). 1 unresolved assumption. Trend: declining.

---

## Quality Improvements (Baselines Raised)

| Agent | Phase | Old Baseline | New Baseline | Delta | Trend |
|-------|-------|-------------|-------------|-------|-------|
| api-designer | architecture | 0.93 | 0.95 | +0.02 | improving |
| migration-generator | implementation | 0.88 | 0.95 | +0.07 | improving |
| deployment-generator | implementation | 0.35 | 0.78 | +0.43 | improving |
| state-architect | frontend | 0.87 | 0.95 | +0.08 | improving |
| theme-generator | frontend | 0.85 | 0.93 | +0.08 | improving |
| implementation-planner | implementation | 0.88 | 0.93 | +0.05 | improving |
| test-planner | implementation | 0.88 | 0.92 | +0.04 | improving |
| guardrail-validator | detailed-design | 0.87 | 0.95 | +0.08 | improving |
| ui-architect | frontend | 0.88 | 0.90 | +0.02 | improving |
| frontend-test-planner | frontend | 0.88 | 0.90 | +0.02 | improving |
| api-hook-generator | frontend | 0.78 | 0.80 | +0.02 | improving |
| i18n-generator | frontend | 0.81 | 0.83 | +0.02 | improving |
| unit-test-agent | testing | 0.82 | 0.84 | +0.02 | improving |
| e2e-test-agent | testing | 0.87 | 0.88 | +0.01 | improving |

### Notable Improvement: deployment-generator (+0.43)
Previously degraded in run 2 (0.35, 0 output files). This run produced 7 output files with HIGH finding addressed. Major recovery. Baseline raised from 0.35 to 0.78 — the largest single-run improvement in pipeline history.

### Notable Improvement: state-architect (+0.08)
Exemplary inter-agent coordination this run — logged 2 communications, proactively aligned with api-hook-generator on TanStack query model, updated SyncManager design based on co-wave agent output. Score 0.87 → 0.95.

---

## Stable Agents (No Baseline Change)

| Agent | Phase | Baseline | Current | Delta | Trend |
|-------|-------|----------|---------|-------|-------|
| system-decomposer | architecture | 0.95 | 0.95 | 0.00 | stable |
| database-architect | architecture | 0.90 | 0.90 | 0.00 | stable |
| infrastructure-architect | architecture | 0.75 | 0.75 | 0.00 | stable |
| pattern-advisor | architecture | 0.88 | 0.88 | 0.00 | stable |
| simulated-cto/sre/tech-lead/sec-arch/po | architecture | 1.00 | 1.00 | 0.00 | stable |
| sdk-implementor | implementation | 0.84 | 0.83 | -0.01 | stable (within tolerance) |
| test-data-agent | testing | 0.75 | 0.75 | 0.00 | stable (2nd consecutive 2-retry plateau) |
| contract-test-agent | testing | 0.83 | 0.83 | 0.00 | stable |
| integration-test-agent | testing | 0.90 | 0.88 | -0.02 | stable (within tolerance) |
| performance-test-agent | testing | 0.88 | 0.88 | 0.00 | stable |
| security-test-agent | testing | 0.90 | 0.88 | -0.02 | stable (within tolerance) |
| frontend-build-config | frontend | 0.85 | 0.83 | -0.02 | stable (within tolerance) |

---

## Coverage Analysis

| Metric | Baseline | Current | Delta | Status |
|--------|----------|---------|-------|--------|
| Statement coverage (overall) | 81.8% | 82.5% | +0.7% | Stable (below +5% improvement threshold) |
| Packages above 80% threshold | N/A | 18/18 | N/A | PASS — all packages compliant |
| OWASP coverage | N/A | 9/10 (90%) | N/A | Initial baseline established this run |
| Mutation score | 100% | Not measured | N/A | Wave 3 skipped — not re-measured |
| E2E scenarios | N/A | 8 | N/A | Initial baseline established this run |

**Coverage regressions**: None detected. All 18 packages remain above 80% threshold per run-manifest.

---

## Performance Baselines

All SLO baselines established from performance-test-agent run 3 (first full performance measurement):

| Endpoint | Baseline P99 (ms) | Notes |
|----------|-------------------|-------|
| permission-resolution (cached) | 5 | Initial |
| permission-resolution (uncached) | 50 | Initial |
| POST /api/v1/auth/login | 300 | Initial |
| CRUD operations | 200 | Initial |
| LIST operations (paginated) | 500 | Initial |
| API Gateway overall | 500 | Initial |

No performance regressions detectable — initial baselines established this run. Comparison possible from run 4 onward.

---

## Event-Driven Compliance

| Metric | Baseline | Current | Status |
|--------|----------|---------|--------|
| Inter-service NATS JetStream compliance | 100% | 100% | COMPLIANT |

All inter-service communication patterns verified as NATS JetStream only. No HTTP or gRPC inter-service calls detected in implementation artifacts. The grpc import BLOCKER (H-01 from code-reviewer) was resolved in Wave 6 by sdk-implementor refactoring to remove the grpc transport. Compliance maintained.

---

## Phase-Level Summary

| Phase | Run 2 Avg | Run 3 Avg | Delta | Status |
|-------|-----------|-----------|-------|--------|
| Architecture | 0.921 | 0.943 | +0.022 | Improving |
| Detailed Design | 0.830 | 0.870 | +0.040 | Improving |
| Implementation | 0.785 | 0.874 | +0.089 | Significantly improving |
| Testing | 0.853 | 0.851 | -0.002 | Stable |
| Frontend | 0.839 | 0.868 | +0.029 | Improving (with outliers) |
| **Overall** | **0.847** | **0.882** | **+0.035** | **Improving** |

Architecture phase is the strongest (+0.022, avg 0.943). Implementation phase showed the biggest jump (+0.089), driven by deployment-generator recovery (+0.43). Frontend phase improved overall (+0.029) but contains the two worst-performing agents in the pipeline.

---

## Baseline Changes Applied

| Type | Target | Previous | New | Reason |
|------|--------|----------|-----|--------|
| quality | api-designer | 0.93 | 0.95 | improvement |
| quality | migration-generator | 0.88 | 0.95 | improvement |
| quality | deployment-generator | 0.35 | 0.78 | improvement |
| quality | state-architect | 0.87 | 0.95 | improvement |
| quality | theme-generator | 0.85 | 0.93 | improvement |
| quality | implementation-planner | 0.88 | 0.93 | improvement |
| quality | test-planner | 0.88 | 0.92 | improvement |
| quality | guardrail-validator | 0.87 | 0.95 | improvement |
| quality | ui-architect | 0.88 | 0.90 | improvement |
| quality | frontend-test-planner | 0.88 | 0.90 | improvement |
| quality | api-hook-generator | 0.78 | 0.80 | improvement |
| quality | i18n-generator | 0.81 | 0.83 | improvement |
| quality | unit-test-agent | 0.82 | 0.84 | improvement |
| quality | e2e-test-agent | 0.87 | 0.88 | improvement |
| quality | page-generator | 0.81 | 0.81 | regression-held (current: 0.63) |
| quality | component-generator | 0.79 | 0.79 | regression-held (current: 0.64) |
| quality | data-model-designer | 0.83 | 0.83 | regression-held (current: 0.71) |
| quality | interface-designer | 0.83 | 0.83 | regression-held (current: 0.72) |
| quality | build-config-generator | 0.88 | 0.88 | regression-held (current: 0.78) |
| quality (initial) | 17 new agents | null | various | initial — first measured this run |

---

## Trend Analysis

### Agents with Declining Trend (2+ consecutive runs)

**page-generator** — Declining 2 runs: 0.81 → 0.63 (-0.18). Root cause: rework introduced pagination cap in Wave 6 fix. High priority for run 4.

**component-generator** — Declining 2 runs: 0.79 → 0.64 (-0.15). Root cause: library DataTable not used. At max retry threshold. High priority for run 4.

**data-model-designer** — Declining 2 runs: 0.83 → 0.71. Root cause: GDPR erased status constraint missing in design. Security pre-submission checklist proposed by improvement-planner would prevent this.

**interface-designer** — Declining 2 runs: 0.83 → 0.72. Root cause: security findings (NATS injection, token exposure, password exposure) not caught pre-submission. Same root cause as data-model-designer — pre-submission security checklist is the fix.

### Agents with Stable Plateau Concern

**test-data-agent** — 0.75 in both run 2 and run 3 (2-retry pattern in both runs). Score is stable but structurally plateaued. Task definition or input data availability should be reviewed for run 4.

**infrastructure-architect** — 0.75 in both run 2 and run 3. Unresolved NATS naming assumption persists across runs. Structural issue requiring explicit ownership resolution.

---

## Overall System Health Assessment

**System health: IMPROVING with persistent outliers.**

The pipeline made measurable progress in run 3: overall average quality score increased from 0.847 to 0.882 (+0.035), all 5 phases improved or held, and the worst performer from run 2 (deployment-generator, 0.35) achieved a major recovery (0.78). Event-driven compliance remains at 100%.

Two agents — page-generator (0.63) and component-generator (0.64) — are below the 0.70 attention threshold and show a declining trend across 2 runs. Both have outstanding HIGH findings that survived multiple resolution loop iterations. These agents require targeted intervention in run 4 (per improvement-planner IMP-R3-006).

The Detailed Design phase showed rework compression: all 5 non-review agents required 1 rework iteration in run 3. While the phase average improved, this pattern is concerning — 100% rework rate indicates pre-submission quality is insufficient. The proposed DD pre-submission security checklist (IMP-R3-003) targets this directly.

Next baseline reset: run 5.
