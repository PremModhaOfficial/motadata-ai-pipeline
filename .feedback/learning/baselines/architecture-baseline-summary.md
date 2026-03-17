<!-- Generated: 2026-03-11T16:00:00Z | Run: 4f5f5de0-118c-4e72-8250-9f5498fd4b9a -->
# Architecture Phase Baseline -- Run 1

**Run ID:** `4f5f5de0-118c-4e72-8250-9f5498fd4b9a`
**Established:** 2026-03-11T16:00:00Z
**Status:** First run -- these values establish the comparison targets for all subsequent runs.

---

## Quality Baselines (Per Agent)

| Agent | Wave | Quality Score | Duration (s) | Output Files | Output Lines | Review Findings | Retries |
|---|---|---|---|---|---|---|---|
| system-decomposer | 1 | 0.88 | 540 | 4 | 1,033 | 3 | 0 |
| database-architect | 2 | 0.89 | 600 | 10 | 1,634 | 4 | 0 |
| api-designer | 2 | **0.65** | 600 | 13 | 4,007 | 12 | 0 |
| infrastructure-architect | 2 | **0.65** | 600 | 7 | 1,579 | 14 | 0 |
| pattern-advisor | 2 | 0.76 | 540 | 7 | 1,397 | 8 | 0 |
| simulated-cto | 3 | 1.00 | 300 | 1 | 217 | 0 | 0 |
| simulated-security-architect | 3 | 1.00 | 420 | 2 | 499 | 0 | 0 |
| simulated-sre | 3 | 1.00 | 60 | 2 | 568 | 0 | 0 |
| simulated-tech-lead | 3 | 1.00 | 300 | 1 | 369 | 0 | 0 |
| simulated-product-owner | 3 | 1.00 | 60 | 1 | 315 | 0 | 0 |

### Agents Below 0.70 Threshold (Monitor in Future Runs)

- **api-designer (0.65):** 2 CRITICAL + 5 HIGH findings driven by OPA enforcement gap (F-001), JWT lifecycle gap (F-002), and chatty permission call chain (F-003). Mitigated by highest output volume (4,007 lines) and structurally valid specs.
- **infrastructure-architect (0.65):** 5 HIGH + 8 MEDIUM findings driven by missing operational readiness outputs (canary, DR, runbooks). Core infrastructure design was positively reviewed.

---

## Phase-Level Baselines

| Metric | Value |
|---|---|
| Total agents | 10 |
| Mean quality score | 0.883 |
| Median quality score | 0.945 |
| Min quality score | 0.65 |
| Max quality score | 1.00 |
| Std dev | ~0.14 |
| Total review findings | 41 |
| Critical findings | 3 |
| High findings | 15 |
| Medium findings | 20 |
| Low findings | 3 |
| Total decision entries | 93 |
| Total lifecycle entries | 20 |
| Total output files | 48 |
| Total output lines | 11,618 |
| Wall clock duration | 9,960s (2h 46m) |
| Agent work time | 4,020s (67m) |
| Orchestration overhead | 5,940s (~99m, 60% of wall clock) |
| Conflicts | 0 |
| Retries | 0 |
| Failures | 0 |
| Unresolved ASSUMPTION flags | 3 |

### Review Verdicts

| Reviewer | Verdict |
|---|---|
| simulated-cto | APPROVED WITH CONDITIONS |
| simulated-security-architect | CONDITIONAL PASS |
| simulated-sre | CONDITIONAL PASS |
| simulated-tech-lead | CONDITIONAL APPROVE |
| simulated-product-owner | CONDITIONAL APPROVAL |

All 5 reviewers approved with conditions. Zero outright rejections.

---

## Root Cause Baselines

| Root Cause Category | Count | Percentage |
|---|---|---|
| prompt-gap | 14 | 56% |
| scope-gap | 7 | 28% |
| coordination-gap | 5 | 20% |
| input-gap | 1 | 4% |
| skill-gap | 1 | 4% |
| process-gap | 0 | 0% |

Note: Percentages sum to >100% because some findings have overlapping categories. Primary category used for counting.

| Preventability | Count | Percentage |
|---|---|---|
| Easily preventable | 17 | 68% |
| Moderately preventable | 8 | 32% |
| Difficult to prevent | 0 | 0% |

### Systemic Patterns (Baseline)

| Pattern | Findings | Reviewers | Severity |
|---|---|---|---|
| Over-Engineering for Prototype Scale | 11 | 4/5 | HIGH |
| Missing Operational Readiness Outputs | 6 | 3/5 | HIGH |
| Security Enforcement Gaps at Boundaries | 4 | 3/5 | HIGH |
| Coordination Gaps Between Wave 2 Agents | 5 | 3/5 | MEDIUM |

---

## Regression Thresholds

These thresholds define what constitutes a regression in subsequent runs. Crossing a threshold triggers a flag in the baseline-manager comparison report.

### Agent-Level Regression

- **Quality score drop >10% from baseline:** Flag as regression.
  - Example: api-designer dropping below 0.585 (0.65 - 10%) would trigger a flag.
  - Example: system-decomposer dropping below 0.792 (0.88 - 10%) would trigger a flag.
- **Review findings increase >50% from baseline:** Flag for investigation.
  - Example: api-designer exceeding 18 findings (12 * 1.5) would trigger a flag.
- **Any agent requiring >1 retry:** Flag as stability concern.

### Phase-Level Regression

- **Mean quality score drop >5% from baseline:** Flag if mean drops below 0.839.
- **Median quality score drop >5% from baseline:** Flag if median drops below 0.898.
- **Total critical+high findings increase >20%:** Flag if critical+high exceeds 21.6 (baseline: 18).
- **Any agent failure (status != completed):** Flag immediately.
- **Wall clock duration increase >25%:** Flag if total exceeds 12,450s (~3h 28m).
- **Orchestration overhead exceeds 70% of wall clock:** Flag as synthesis bottleneck.

### Root Cause Regression

- **prompt-gap percentage increase >10 points:** Flag if prompt-gap exceeds 66% (currently 56%).
- **easily-preventable percentage increase >10 points:** Flag if exceeds 78% (currently 68%), meaning the same types of preventable issues keep recurring despite patches.
- **New systemic pattern with 3+ reviewer convergence:** Flag for investigation.

---

## Improvement Targets for Run 2

Based on the improvement plan and root cause analysis, the following targets represent expected improvements if proposed patches are applied:

| Metric | Run 1 Baseline | Run 2 Target | Rationale |
|---|---|---|---|
| api-designer quality | 0.65 | >= 0.78 | Patches 1-2 address 2 CRITICAL findings |
| infrastructure-architect quality | 0.65 | >= 0.78 | Patches 3-4 address operational readiness gaps |
| pattern-advisor quality | 0.76 | >= 0.85 | Patch 5 adds YAGNI gate for pattern recommendations |
| Mean quality score | 0.883 | >= 0.90 | Driven by improvement in bottom 3 agents |
| Total critical+high findings | 18 | <= 10 | 17 easily-preventable findings should be reduced |
| prompt-gap percentage | 56% | <= 35% | 8 prompt patches target this root cause |
| Unresolved ASSUMPTION flags | 3 | 0 | Patch 6 adds resolution checkpoint |

---

## Notes

- First run -- no comparison data available. All values in this document are initial baselines, not trends.
- Review agents (Wave 3) all score 1.00 because findings are attributed to the agent that produced the output, not the reviewer that found them. This is by design and does not indicate the reviewers are not evaluated.
- No guardrail scripts exist for the architecture phase, so `guardrail_pass_rate = 1.0` (default) for all agents. This means quality scores are driven entirely by review findings and completeness. Two guardrail scripts are proposed in the improvement plan.
- The telemetry reports 41 total review findings while the retrospective appendix counts 45 from review files directly. The 4-finding discrepancy is due to counting methodology (grouped vs individual findings in review files). The telemetry count (41) is used as the official baseline.
- Root cause analysis traced 25 HIGH+CRITICAL findings in detail. The remaining 16 MEDIUM+LOW findings were not individually traced.
- These baselines will be used by the baseline-manager in subsequent runs to detect regressions, validate improvements, and update trend data.
