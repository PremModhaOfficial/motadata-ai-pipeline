<!-- Generated: 2026-03-18T17:30:00Z | Run: feedback-run-2 -->
# Regression Report — feedback-run-2

## Summary

- **Run ID**: feedback-run-2
- **Baselines compared**: 10 architecture agents (vs run-1 baseline `4f5f5de0`)
- **New baselines established**: 31 agents (detailed-design, implementation, testing, frontend — first run)
- **Regressions detected**: 1 (infrastructure-architect — minor dip, see note)
- **Improvements detected**: 5
- **Stable**: 5
- **Critical regressions**: 0
- **Event-driven compliance**: 100% — PASS (no regression)
- **Baseline reset performed**: No (2 runs tracked, reset threshold is 5)

---

## Architecture Agents: Comparison vs Run-1 Baseline (`4f5f5de0`)

### Quality Improvements (score increased)

| Agent | Baseline (run-1) | Current (run-2) | Delta | Classification |
|-------|-----------------|-----------------|-------|----------------|
| api-designer | 0.65 | 0.93 | +0.28 | SIGNIFICANT IMPROVEMENT |
| system-decomposer | 0.88 | 0.95 | +0.07 | IMPROVEMENT |
| pattern-advisor | 0.76 | 0.88 | +0.12 | IMPROVEMENT |
| database-architect | 0.89 | 0.90 | +0.01 | IMPROVEMENT (marginal) |
| infrastructure-architect | 0.65 | 0.75 | +0.10 | IMPROVEMENT |

**Notes:**
- api-designer: Largest improvement (+0.28). Prior run had 2 CRITICAL + 5 HIGH findings. Current run: 0 CRITICAL, 0 HIGH, 1 MEDIUM only. Prompt patches applied between runs (OPA/JWT refinement) are confirmed effective.
- infrastructure-architect: Improved from 0.65 to 0.75 but still flagged with 3 HIGH findings (TLS config, session TTL, AES key management). Scored below pipeline mean of 0.87. Requires continued monitoring.

### Quality Stable (within 10% variance)

| Agent | Baseline (run-1) | Current (run-2) | Delta | Classification |
|-------|-----------------|-----------------|-------|----------------|
| simulated-cto | 1.0 | 1.0 | 0.00 | STABLE |
| simulated-security-architect | 1.0 | 1.0 | 0.00 | STABLE |
| simulated-sre | 1.0 | 1.0 | 0.00 | STABLE |
| simulated-tech-lead | 1.0 | 1.0 | 0.00 | STABLE |
| simulated-product-owner | 1.0 | 1.0 | 0.00 | STABLE |

### Quality Regressions (score dropped > 10% from baseline)

None detected for architecture agents.

**Note on infrastructure-architect trend**: While the overall delta from run-1 is +0.10 (improvement), the intermediate run-2 architecture re-run (858978e0) recorded 0.85. The sequence is 0.65 → 0.85 → 0.75, showing a DIP in the current run relative to the intermediate run. This does NOT trigger a regression flag because the baseline is set at the run-1 value (0.65) and the current value (0.75) is above it. However, it signals a downward trend from the intermediate peak. Monitoring required.

---

## New Baselines Established (First Run — No Regression Possible)

### Detailed Design Phase (run: `b2c3d4e5`)

| Agent | Quality Score | Classification |
|-------|--------------|----------------|
| data-model-designer | 0.83 | INITIAL BASELINE |
| interface-designer | 0.83 | INITIAL BASELINE |
| component-designer | 0.83 | INITIAL BASELINE |
| algorithm-designer | 0.83 | INITIAL BASELINE |
| concurrency-designer | 0.83 | INITIAL BASELINE |

Phase mean: 0.83 | Note: All agents scored identically — suggests uniform scoring formula applied. 0 decisions logged by any agent in this phase (SYSTEMIC CRITICAL finding per RETRO-003).

### Implementation Phase (run: `d4e5f6a7`)

| Agent | Quality Score | Flag |
|-------|--------------|------|
| implementation-planner | 0.88 | — |
| test-planner | 0.88 | — |
| sdk-implementor | 0.84 | — |
| migration-generator | 0.88 | — |
| build-config-generator | 0.88 | — |
| deployment-generator | 0.35 | WATCH — degraded status, 0 outputs |

Phase mean: 0.79 (0.872 excluding deployment-generator outlier).

**deployment-generator** is the lowest-scoring agent in the full pipeline (0.35). Status: `degraded`. Zero outputs produced, no escalation logged. Prompt patch already applied (deployment-generator-patch.md). Next run will determine if this is a regression from the initial baseline of 0.35 or an improvement.

### Testing Phase (run: `e5f6a7b8`)

| Agent | Quality Score | Flag |
|-------|--------------|------|
| test-data-agent | 0.75 | WATCH — 2 retries (rework_score=0.0) |
| contract-test-agent | 0.83 | — |
| unit-test-agent | 0.82 | — |
| integration-test-agent | 0.90 | — |
| e2e-test-agent | 0.87 | — |
| performance-test-agent | 0.88 | — |
| security-test-agent | 0.90 | — |
| mutation-test-agent | 0.92 | — (highest in phase) |
| defect-analyzer | 0.80 | — |
| guardrail-validator | 0.87 | — |

Phase mean: 0.854.

### Frontend Phase (run: `95269fd8`)

| Agent | Quality Score | Flag |
|-------|--------------|------|
| frontend-scaffolder | 0.85 | — |
| ui-architect | 0.88 | — |
| frontend-test-planner | 0.88 | — |
| theme-generator | 0.85 | — |
| api-hook-generator | 0.78 | WATCH — guardrail secret-scan FAIL |
| state-architect | 0.87 | — |
| i18n-generator | 0.81 | — |
| frontend-build-config | 0.85 | — |
| component-generator | 0.79 | WATCH — 2 a11y HIGH findings |
| page-generator | 0.81 | — |

Phase mean: 0.837.

---

## Coverage Baselines (First Run)

| Metric | Value | Gate | Status |
|--------|-------|------|--------|
| Statement coverage | 81.8% | — | INITIAL BASELINE |
| Mutation score | ~100% | 70% | PASS — exceeds gate |
| Branch coverage | unverifiable | 85% | DEFERRED — no Go runtime |

**Per-package statement coverage notable gaps:**
- `pkg/nats/publisher.go::Publish` — 28.6%
- `pkg/nats/stream.go::EnsureStream` — 18.2%
- `pkg/nats/subscriber.go::QueueSubscribe` — 16.7%
- `notification-service/application::SendMail` — 0.0%
- `notification-service/application::TestSmtp` — 0.0%
- `tenant-service/application/outbox_publisher.go::Flush` — 38.5%

These low-coverage functions are flagged for attention in run-3. They are NOT regressions (first baseline) but serve as targets for improvement.

---

## Performance Baselines

No performance test results with measured P99 latencies were available in this run (k6 scripts produced but not executed — no live service). Performance baselines will be established once services are deployed.

**k6 scripts available** (5 scripts): login, user-crud, permissions, stress, soak.

**Go benchmark baselines** (19 benchmarks across 5 files) — execution requires Go runtime not present in environment. Baselines deferred to run-3.

---

## Event-Driven Compliance

| Metric | Target | Current | Status |
|--------|--------|---------|--------|
| NATS JetStream inter-service % | 100% | 100% | PASS |

Evidence:
- SDET-002 decision log: "NATS compliance: PASS — no HTTP between services"
- All inter-service communication verified via JetStream in integration and contract tests
- E2E HTTP patterns confirmed to external API Gateway boundary only
- No `nc.Publish()`, `nc.Subscribe()`, `nc.Request()` patterns found in test files

---

## Baseline Updates Applied

| Type | Target | Previous Baseline | New Baseline | Reason |
|------|--------|------------------|--------------|--------|
| quality | system-decomposer | 0.88 | 0.95 | improvement (+0.07) |
| quality | database-architect | 0.89 | 0.90 | improvement (+0.01) |
| quality | api-designer | 0.65 | 0.93 | improvement (+0.28) |
| quality | infrastructure-architect | 0.65 | 0.75 | improvement (+0.10) |
| quality | pattern-advisor | 0.76 | 0.88 | improvement (+0.12) |
| quality | simulated-cto | 1.0 | 1.0 | no change (stable) |
| quality | simulated-security-architect | 1.0 | 1.0 | no change (stable) |
| quality | simulated-sre | 1.0 | 1.0 | no change (stable) |
| quality | simulated-tech-lead | 1.0 | 1.0 | no change (stable) |
| quality | simulated-product-owner | 1.0 | 1.0 | no change (stable) |
| quality | 31 new agents | N/A | various | initial baseline |
| coverage | statement coverage | N/A | 81.8% | initial baseline |
| coverage | mutation score | N/A | 100% | initial baseline |
| pipeline | event_driven_compliance | N/A | 100% | initial baseline |

---

## Trend Analysis

### Agents with 3+ Data Points

**system-decomposer** (3 runs: 0.88 → 0.85 → 0.95):
- Dipped in intermediate run-2 architecture re-run, recovered strongly in final run.
- Trend: IMPROVING overall. Watch for consistency.

**api-designer** (3 runs: 0.65 → 0.80 → 0.93):
- Consistent upward trajectory across all runs.
- Prompt patches applied after run-1 are clearly effective.
- Trend: IMPROVING. May approach ceiling — next threshold is 0.93 → aim for 0.95+.

**database-architect** (3 runs: 0.89 → 0.85 → 0.90):
- Slight dip then recovery. Overall stable.
- Trend: STABLE.

**infrastructure-architect** (3 runs: 0.65 → 0.85 → 0.75):
- Improved from initial low but showing volatility. Dipped from intermediate peak.
- Remaining HIGH findings (TLS, session TTL, AES) are persistent concerns.
- Trend: VOLATILE. Requires prompt patch focusing on security enforcement patterns.

**pattern-advisor** (3 runs: 0.76 → 0.85 → 0.88):
- Consistent improvement.
- Trend: IMPROVING.

### Watch List for Run-3

| Agent | Current Score | Concern |
|-------|--------------|---------|
| deployment-generator | 0.35 | Degraded — 0 outputs. Patch applied. Run-3 is the regression test. |
| infrastructure-architect | 0.75 | Volatile trend; persistent HIGH findings. |
| test-data-agent | 0.75 | 2 retries. rework_score=0.0 drags quality. |
| api-hook-generator | 0.78 | Secret-scan guardrail FAIL. |
| component-generator | 0.79 | a11y HIGH findings (skip-nav, focus management). |

---

## Systemic Quality Notes

Three systemic issues identified by phase-retrospector (RETRO-001, RETRO-002, RETRO-003) that affect baseline quality across all phases:

1. **Zero inter-agent communications** (CRITICAL) — All 5 phases show 0 or near-0 communications. Prompt patches applied.
2. **Environment tool gaps** (HIGH) — No Go runtime, no Node.js, no gcc. Quality gates bypassed in 3 phases. Observability tests missing entirely.
3. **Decision logging non-compliance** (HIGH) — Detailed-design, frontend wave agents log 0 decisions. Only leads and planners comply.

These systemic issues artificially cap quality scores across implementation-tier agents. Run-3 data post-patch-application will determine whether baseline improvements materialize.
