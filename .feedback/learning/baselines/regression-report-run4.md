<!-- Generated: 2026-03-28T02:00:00Z | Run: 92660620-7a32-435f-bdfa-f59a047fc9eb -->
# Baseline Regression Report — Run 4

## Summary
- Run ID: `92660620-7a32-435f-bdfa-f59a047fc9eb`
- Baselines compared: **55** quality, **7** coverage, **12** performance
- **CRITICAL regressions detected: 5** (all timeout cascade — Wave 3/5 implementation phase)
- **Improvements detected: 29** (architecture improved, detailed design strong recovery, impl planners at peak)
- Baseline reset performed: **no** (run 4 of 4; reset occurs at multiples of 5)
- Testing phase not executed: coverage and performance endpoint baselines unchanged

---

## CRITICAL: Wave 3/5 Timeout Cascade — Implementation Phase

9 agents timed out before executing. This is a **systemic session-level failure**, not individual agent quality regression. Baselines HELD for all existing agents. No baselines established for new agents that timed out.

| Agent | Baseline | Run 4 | Root Cause |
|-------|----------|-------|------------|
| documentation-agent | 0.87 | TIMEOUT | Wave 3 cascade |
| frontend-code-reviewer | 0.95 | TIMEOUT | Wave 3 cascade |
| a11y-auditor | 0.95 | TIMEOUT | Wave 3 cascade |
| simulated-frontend-lead (impl) | 0.93 | TIMEOUT | Wave 5 cascade |
| simulated-ux-reviewer (impl) | 0.95 | TIMEOUT | Wave 5 cascade |
| refactoring-agent | (no baseline) | TIMEOUT | Wave 3 cascade |
| simulated-senior-engineer | (no baseline) | TIMEOUT | Wave 5 cascade |
| simulated-qa-engineer | (no baseline) | TIMEOUT | Wave 5 cascade |
| simulated-devops-reviewer | (no baseline) | TIMEOUT | Wave 5 cascade |

**Impact**: Zero frontend code review, zero accessibility audit, zero refactoring pass, zero documentation generated, zero senior engineer / QA / DevOps review for implementation phase.

**Required Fix**: Reduce Wave 2B story batch sizes OR split Wave 3/5 into separate sessions. This must be resolved before run 5.

---

## Quality Regressions

### STABLE (below baseline but within 10% threshold)

| Agent | Phase | Baseline | Run 4 | Delta | Trend |
|-------|-------|----------|-------|-------|-------|
| database-architect | architecture | 0.90 | 0.87 | -0.03 | declining |

**Note**: database-architect delta (-3.3%) is within the STABLE threshold. However, the declining trend over 3 runs [0.90, 0.90, 0.87] warrants attention. If it drops below 0.81 in run 5 (>10% regression from baseline), it will be flagged as HIGH.

---

## Quality Improvements

### Architecture Phase

| Agent | Baseline | Run 4 | Delta | Trend |
|-------|----------|-------|-------|-------|
| system-decomposer | 0.95 | 0.96 | +0.01 | improving |
| api-designer | 0.95 | 0.99 | +0.04 | improving |
| infrastructure-architect | 0.75 | 0.87 | **+0.12** | improving |
| pattern-advisor | 0.88 | 0.90 | +0.02 | improving |

infrastructure-architect improvement (+0.12) exceeds the IMPROVEMENT flag threshold. This is a **notable positive outcome** from run 3 remediation work.

### Detailed Design Phase — Full Recovery

| Agent | Baseline | Run 4 | Delta | Trend |
|-------|----------|-------|-------|-------|
| sdk-designer | 0.83 | 0.95 | **+0.12** | improving |
| coding-guidelines-generator | 0.90 | 1.00 | **+0.10** | improving |
| concurrency-designer | 0.83 | 0.91 | +0.08 | improving |
| frontend-scaffolder | 0.85 | 1.00 | **+0.15** | improving |
| ui-architect | 0.90 | 0.91 | +0.01 | improving |
| frontend-build-config | 0.85 | 1.00 | **+0.15** | improving |
| theme-generator | 0.93 | 1.00 | +0.07 | improving |
| api-hook-generator | 0.80 | 1.00 | **+0.20** | improving |
| i18n-generator | 0.83 | 1.00 | **+0.17** | improving |
| algorithm-designer | 0.83 | 0.89 | +0.06 | improving (recovery) |
| data-model-designer | 0.83 | 0.87 | +0.04 | improving (recovery) |
| interface-designer | 0.83 | 0.85 | +0.02 | improving (recovery) |
| component-designer | 0.83 | 0.88 | +0.05 | improving (recovery) |
| guardrail-validator | 0.95 | 0.97 | +0.02 | improving |
| simulated-frontend-lead (DD) | 0.93 | 1.00 | +0.07 | improving |
| simulated-ux-reviewer (DD) | 0.95 | 1.00 | +0.05 | improving |

**Key highlight**: All 4 agents that regressed in run 3 (algorithm-designer 0.76, data-model-designer 0.71, interface-designer 0.72, component-designer 0.78) have fully recovered and exceeded their original baselines.

### Implementation Phase (Completed Agents)

| Agent | Baseline | Run 4 | Delta | Trend |
|-------|----------|-------|-------|-------|
| implementation-planner | 0.93 | 1.00 | +0.07 | improving |
| test-planner | 0.92 | 1.00 | +0.08 | improving |
| migration-generator | 0.95 | 0.96 | +0.01 | improving |
| build-config-generator | 0.88 | 1.00 | **+0.12** | improving |
| deployment-generator | 0.78 | 1.00 | **+0.22** | improving |
| code-reviewer | 0.93 | 1.00 | +0.07 | improving |

---

## New Agents (Initial Baselines)

| Agent | Phase | Initial Baseline | Notes |
|-------|-------|-----------------|-------|
| design-planner | detailed-design | 1.00 | New planning wave |
| feature-design-guardian | detailed-design | 1.00 | New cross-story coherence agent |
| code-generator | implementation | **0.57** | HIGH priority — 3 CRITICAL findings |
| simulated-security-reviewer | implementation | 1.00 | |

**code-generator baseline at 0.57 is below acceptable quality.** This is the primary implementation quality risk for run 5. Key failures: OTel not wired, schema derivation inconsistent, MsgPack encoding skipped.

---

## Coverage Regressions

No coverage regression — testing phase was not executed in run 4. All coverage baselines held unchanged. Coverage data from implementation phase (11 test files, 2,512 LOC) is not directly comparable to the testing-phase coverage metrics.

| Package | Baseline | Run 4 | Status |
|---------|----------|-------|--------|
| overall-statement-coverage | 81.8% | not measured | HELD |
| mutation-score | 100.0% | not measured | HELD |
| e2e-scenario-coverage | 8 scenarios | not measured | HELD |
| owasp-coverage | 90.0% | not measured | HELD |
| packages-above-80pct-threshold | 18 | not measured | HELD |

---

## Performance Regressions

No performance regression — testing phase was not executed. All SLO baselines held.

| Endpoint | Baseline P99 (ms) | Run 4 | Status |
|----------|-------------------|-------|--------|
| permission-resolution (cached) | 5 ms | not measured | HELD |
| permission-resolution (uncached) | 50 ms | not measured | HELD |
| POST /api/v1/auth/login | 300 ms | not measured | HELD |
| CRUD operations | 200 ms | not measured | HELD |
| LIST operations | 500 ms | not measured | HELD |
| API Gateway overall | 500 ms | not measured | HELD |

---

## Phase Average Quality Trend

| Phase | Run 1 | Run 2 | Run 3 | Run 4 | Trend |
|-------|-------|-------|-------|-------|-------|
| Architecture | 0.883 | 0.921 | 0.943 | **0.959** | Consistently improving |
| Detailed Design | — | 0.830 | 0.870 | **0.962** | Strong improvement |
| Implementation (completed) | — | 0.785 | 0.874 | **0.94** | Improving |
| Implementation (all agents) | — | — | — | **0.49** | NEW FAILURE MODE |
| Testing | — | 0.853 | 0.851 | not run | Stable |

---

## Event-Driven Compliance

**Status: COMPLIANT — 100%**

All inter-service communication uses the NATS hybrid model (core `nc.Request()` for RPC, JetStream for domain events) across all 4 implemented services (identity, user, permission, account). No HTTP or gRPC inter-service calls detected.

---

## Baseline Changes Applied

| Type | Target | Previous | New | Reason |
|------|--------|----------|-----|--------|
| quality | system-decomposer | 0.95 | 0.96 | improvement |
| quality | api-designer | 0.95 | 0.99 | improvement |
| quality | infrastructure-architect | 0.75 | 0.87 | improvement (+12%) |
| quality | pattern-advisor | 0.88 | 0.90 | improvement |
| quality | sdk-designer | 0.83 | 0.95 | improvement (+12%) |
| quality | coding-guidelines-generator | 0.90 | 1.00 | improvement (+10%) |
| quality | concurrency-designer | 0.83 | 0.91 | improvement |
| quality | frontend-scaffolder | 0.85 | 1.00 | improvement (+15%) |
| quality | ui-architect | 0.90 | 0.91 | improvement |
| quality | frontend-build-config | 0.85 | 1.00 | improvement (+15%) |
| quality | theme-generator | 0.93 | 1.00 | improvement |
| quality | api-hook-generator | 0.80 | 1.00 | improvement (+20%) |
| quality | i18n-generator | 0.83 | 1.00 | improvement (+17%) |
| quality | algorithm-designer | 0.83 | 0.89 | improvement (recovery) |
| quality | data-model-designer | 0.83 | 0.87 | improvement (recovery) |
| quality | interface-designer | 0.83 | 0.85 | improvement (recovery) |
| quality | component-designer | 0.83 | 0.88 | improvement (recovery) |
| quality | guardrail-validator | 0.95 | 0.97 | improvement |
| quality | simulated-frontend-lead (DD) | 0.93 | 1.00 | improvement |
| quality | simulated-ux-reviewer (DD) | 0.95 | 1.00 | improvement |
| quality | implementation-planner | 0.93 | 1.00 | improvement |
| quality | test-planner | 0.92 | 1.00 | improvement |
| quality | migration-generator | 0.95 | 0.96 | improvement |
| quality | build-config-generator | 0.88 | 1.00 | improvement (+12%) |
| quality | deployment-generator | 0.78 | 1.00 | improvement (+22%) |
| quality | code-reviewer | 0.93 | 1.00 | improvement |
| quality | code-generator | null | 0.57 | initial (HIGH risk) |
| quality | design-planner | null | 1.00 | initial |
| quality | feature-design-guardian | null | 1.00 | initial |
| quality | simulated-security-reviewer | null | 1.00 | initial |
| quality | database-architect | 0.90 | 0.90 | regression-held |
| quality | documentation-agent | 0.87 | 0.87 | regression-held (timeout) |
| quality | frontend-code-reviewer | 0.95 | 0.95 | regression-held (timeout) |
| quality | a11y-auditor | 0.95 | 0.95 | regression-held (timeout) |
| quality | simulated-frontend-lead (impl) | 0.93 | 0.93 | regression-held (timeout) |
| quality | simulated-ux-reviewer (impl) | 0.95 | 0.95 | regression-held (timeout) |
| phase-quality | architecture | 0.943 | 0.959 | improvement |
| phase-quality | detailed-design | 0.870 | 0.962 | improvement |
| phase-quality | implementation (completed) | 0.874 | 0.94 | improvement |

---

## Trend Analysis — Agents of Concern

### database-architect (declining)
Scores: [0.89, 0.90, 0.90, 0.87] — 3-run trend: [0.90, 0.90, 0.87] → declining
Findings in run 4: outbox inconsistency, SLA timer coordination gap. If score drops below 0.81 in run 5, HIGH regression flag triggers. Monitor.

### code-generator (new, high risk)
First run baseline: 0.57. This agent is the successor to auth-implementor/directory-implementor/etc. and produced the bulk of service code. Three CRITICAL findings: OTel not wired, schema derivation with panic risk, MsgPack encoding skipped. Seven additional HIGH findings. Prompt patches applied in run 4 feedback phase should improve run 5. Target: > 0.80.

### impl-Wave 3/5 timeout agents (structural)
5 agents with existing baselines timed out in run 4 Wave 3/5. These are NOT quality regressions — they are session management failures. The fix is architectural (session splitting), not prompt-level. Baselines held. **Until the timeout issue is resolved, run 5 will show the same pattern.**
