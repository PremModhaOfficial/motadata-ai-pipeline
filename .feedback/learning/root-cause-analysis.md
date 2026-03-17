<!-- Generated: 2026-03-11T14:00:00Z | Run: 4f5f5de0-118c-4e72-8250-9f5498fd4b9a -->
# Root Cause Analysis -- Architecture Phase

**Run ID:** `4f5f5de0-118c-4e72-8250-9f5498fd4b9a`
**Phase:** Architecture
**Analyzed:** 25 HIGH and CRITICAL findings from 5 reviewers
**Breakdown:** 10 CRITICAL, 15 HIGH

---

## Finding Summary

| ID | Severity | Title | Origin Agent | Root Cause | Fix Target |
|---|---|---|---|---|---|
| F-001 | CRITICAL | OPA policy enforcement points not specified | api-designer | prompt-gap | agent-prompt |
| F-002 | CRITICAL | JWT token lifecycle undocumented | api-designer | prompt-gap | agent-prompt |
| F-003 | CRITICAL | Permission resolution call chain too chatty (12 round trips) | api-designer | coordination-gap | process |
| F-004 | CRITICAL | PRD vs CLAUDE.md scope conflict (single-tenant vs multi-tenant) | architecture-lead | scope-gap | agent-prompt |
| F-005 | CRITICAL | No support portal architecture (C8) | architecture-lead | input-gap | agent-prompt |
| F-006 | CRITICAL | No frontend architecture defined | architecture-lead | scope-gap | process |
| F-007 | CRITICAL | Outbox pattern on account-service is YAGNI | pattern-advisor | prompt-gap | agent-prompt |
| F-008 | CRITICAL | No canary or progressive deployment | infrastructure-architect | prompt-gap | agent-prompt |
| F-009 | CRITICAL | No documented RTO/RPO or failover procedures | infrastructure-architect | prompt-gap | agent-prompt |
| F-010 | CRITICAL | No runbooks or on-call ownership | infrastructure-architect | prompt-gap | agent-prompt |
| F-011 | HIGH | Account lockout policy missing | api-designer | skill-gap | skill |
| F-012 | HIGH | Login endpoint may enable email enumeration | api-designer | prompt-gap | skill |
| F-013 | HIGH | Redis cache key schema lacks tenant isolation | infrastructure-architect | coordination-gap | skill |
| F-014 | HIGH | No SLO-based burn-rate alerting | infrastructure-architect | prompt-gap | agent-prompt |
| F-015 | HIGH | PgBouncer not configured for shared RDS | infrastructure-architect | coordination-gap | agent-prompt |
| F-016 | HIGH | DLQ has no operational procedures | infrastructure-architect | prompt-gap | skill |
| F-017 | HIGH | NATS JetStream data not backed up | infrastructure-architect | prompt-gap | agent-prompt |
| F-018 | HIGH | Outbox pattern on org-structure-service is YAGNI | pattern-advisor | prompt-gap | agent-prompt |
| F-019 | HIGH | CQRS label is premature abstraction | pattern-advisor | scope-gap | agent-prompt |
| F-020 | HIGH | No health check contract in API specs | api-designer | prompt-gap | agent-prompt |
| F-021 | HIGH | Five microservices premature for prototype team | system-decomposer | scope-gap | agent-prompt |
| F-022 | HIGH | gRPC for all internal calls over-engineered | api-designer | scope-gap | agent-prompt |
| F-023 | HIGH | Outbox on all services over-engineered (CTO view) | pattern-advisor | prompt-gap | agent-prompt |
| F-024 | HIGH | Full observability stack over-provisioned | infrastructure-architect | scope-gap | skill |
| F-025 | HIGH | Redis permission cache premature optimization | infrastructure-architect | coordination-gap | agent-prompt |

---

## Root Cause Distribution

```
prompt-gap         ████████████████  14 findings (56%)
scope-gap          ████████          7 findings (28%)
coordination-gap   █████             5 findings (20%)
input-gap          █                 1 finding  (4%)
skill-gap          █                 1 finding  (4%)
process-gap        (none)            0 findings (0%)
```

Note: Some findings have overlapping categories. Primary category used for counting.

### Interpretation

1. **prompt-gap is the dominant root cause (56%)**: Agent prompts lack specific output requirements for operational readiness (runbooks, DR, canary), security enforcement details (OPA mapping, JWT lifecycle), and proportionality assessments (outbox event-impact analysis). These are the easiest to fix -- each requires adding 3-5 lines of output requirements to the agent prompt.

2. **scope-gap is second (28%)**: Agents designed for production-grade maturity when the PRD specifies a prototype. No mechanism exists to calibrate design complexity to deployment scope. This is a systemic issue affecting 4/5 design agents and requires a process-level fix (deployment profiles).

3. **coordination-gap is third (20%)**: Locally reasonable decisions by independent agents produce globally suboptimal outcomes (chatty call chains, Redis without cache key schema, PgBouncer recommended but not provisioned). These require cross-agent analysis steps that no agent currently owns.

---

## Origin Agent Distribution

| Agent | Critical | High | Total | Quality Score |
|---|---|---|---|---|
| infrastructure-architect | 3 | 7 | 10 | 0.65 |
| api-designer | 3 | 4 | 7 | 0.65 |
| pattern-advisor | 1 | 3 | 4 | 0.76 |
| architecture-lead | 3 | 0 | 3 | N/A (orchestrator) |
| system-decomposer | 0 | 1 | 1 | 0.88 |
| database-architect | 0 | 0 | 0 | 0.89 |

### Observations

- **infrastructure-architect** has the most findings (10) driven by missing operational readiness outputs (runbooks, DR, canary, SLOs) and scope-gap items (observability over-provisioning, premature Redis). Its prompt needs an operational readiness checklist.
- **api-designer** has 7 findings driven by missing security enforcement details (OPA, JWT lifecycle, lockout, enumeration) and the chatty permission call chain. Its prompt needs security output requirements and hot-path analysis.
- **pattern-advisor** has 4 findings, all related to over-engineering (outbox everywhere, CQRS label). Its prompt needs proportionality assessment before recommending patterns.
- **architecture-lead** has 3 critical findings that are governance/scope issues (PRD conflict, missing portal architecture, no frontend), not design flaws.
- **database-architect** has zero HIGH/CRITICAL findings -- its outputs were well-received across all reviewers.

---

## Top Fix Targets (Ordered by Impact)

### 1. Agent Prompt Updates (17 findings addressable)

These agents need prompt updates with specific output requirements:

| Agent | Key Additions Needed |
|---|---|
| **infrastructure-architect** | Deployment safety checklist (canary), DR section (RTO/RPO, failover), runbook stubs for alerts, PgBouncer for shared DB, NATS backup strategy, SLO-based alerting |
| **api-designer** | OPA endpoint-to-policy mapping, JWT lifecycle documentation, health check contracts in OpenAPI, hot-path call chain analysis, login enumeration prevention |
| **pattern-advisor** | Event-impact analysis before recommending outbox, pattern definition validation before labeling, cache backing store specification |
| **architecture-lead** | Deployment profiles (prototype vs production) when scope conflicts exist, explicit out-of-scope documentation, frontend architecture gap flagging |
| **system-decomposer** | Service viability assessment (team size, operational overhead) |

### 2. Skill Updates (5 findings addressable)

| Skill | Key Additions Needed |
|---|---|
| **auth-middleware** | Account lockout policy, login enumeration prevention, JWT token lifecycle (client storage, refresh flow) |
| **multi-tenancy-patterns** | Cache key isolation (Redis, NATS KV, in-process) with mandatory tenant_id prefix |
| **asyncapi-nats-design** | DLQ operational procedures, monitoring, and replay mechanisms |
| **aws-infrastructure-design** | Observability right-sizing for deployment tiers, deployment strategies, DR procedures |
| **security-threat-modeling** | OPA enforcement mapping as mandatory output artifact |

### 3. Process Changes (3 findings addressable)

| Process Change | Findings Addressed |
|---|---|
| Add cross-agent call-chain analysis step to architecture-lead checkpoint | F-003 (chatty permission resolution) |
| Add out-of-scope section requirement to ARCHITECTURE.md template | F-006 (no frontend architecture) |
| Add cache key schema to ownership matrix (assign to pattern-advisor) | F-013 (cache tenant isolation) |

### 4. Guardrail Scripts (0 currently, preventive measure)

No architecture-phase guardrail scripts exist. Adding these would catch structural issues before reviewer agents run:
- OpenAPI spec validity (spectral lint)
- SQL schema: every table has tenant_id + RLS policy
- NATS subject naming consistency
- Decision log field completeness
- Context summary line count (200 max)

---

## Systemic Patterns

### Pattern 1: Over-Engineering for Prototype Scope (11 findings, 4/5 reviewers)

**Findings:** F-004, F-007, F-008, F-018, F-019, F-021, F-022, F-023, F-024, F-025, and partially F-009/F-010

**Root cause:** No mechanism exists to calibrate design complexity to deployment scope. CLAUDE.md mandates production-grade requirements (multi-tenancy, RLS, SOC2/GDPR) while the PRD specifies a single-tenant prototype. Agents optimize for the most demanding constraint set without distinguishing "structurally prepare" from "fully build."

**Fix:** Require architecture-lead to define deployment profiles (prototype vs production) at the start of the run. Each design agent receives the target profile and calibrates output complexity accordingly. The prototype profile strips non-essential machinery (outbox on low-stakes services, Redis caching, gRPC for all calls, Istio for prototype, full observability stack) while keeping structural preparations (tenant_id columns, RLS policy definitions, hexagonal architecture).

**Preventability:** Easily preventable with a scope-calibration step in the architecture-lead prompt.

### Pattern 2: Missing Operational Readiness Outputs (6 findings, 3/5 reviewers)

**Findings:** F-008, F-009, F-010, F-014, F-016, F-017

**Root cause:** The infrastructure-architect prompt emphasizes infrastructure topology, cost estimation, and observability pipeline design but does not include an operational readiness checklist. The result is well-designed infrastructure that lacks the operational documentation needed to run it: no canary deployment, no DR procedures, no runbooks, no SLO-based alerting, no DLQ operational procedures, no NATS backup strategy.

**Fix:** Add an "Operational Readiness Checklist" section to the infrastructure-architect prompt requiring: (1) progressive deployment strategy, (2) DR documentation per data store, (3) runbook stubs per alert, (4) SLO definitions per service, (5) DLQ operations, (6) backup strategy for stateful workloads.

**Preventability:** Easily preventable with prompt update.

### Pattern 3: Security Enforcement Gaps at Boundaries (4 findings, 3/5 reviewers)

**Findings:** F-001, F-002, F-011, F-012

**Root cause:** The api-designer and auth-middleware skill focus on authentication mechanics (JWT validation, tenant extraction, session management) but not on authorization enforcement (OPA policy mapping) or authentication hardening (account lockout, enumeration prevention, token lifecycle). The security-threat-modeling skill identifies threats (STRIDE) but does not mandate specific mitigations as output artifacts.

**Fix:** Extend the auth-middleware skill with authorization enforcement (OPA mapping) and authentication hardening (lockout, enumeration prevention, JWT lifecycle) sections. Update security-threat-modeling skill to require mitigation artifacts, not just threat identification.

**Preventability:** Easily preventable with skill updates.

### Pattern 4: Coordination Gaps Between Wave 2 Agents (5 findings, 3/5 reviewers)

**Findings:** F-003, F-013, F-015, F-025, and partially F-016

**Root cause:** Wave 2 agents run in parallel and produce locally consistent outputs that are globally inconsistent: the api-designer defines granular gRPC methods while the pattern-advisor assumes batch access patterns; the infrastructure-architect provisions Redis while no one defines the cache key schema; the database-architect recommends PgBouncer while the infrastructure-architect ignores this. The context summary protocol enables one-way information flow (Wave 1 to Wave 2) but not cross-agent coordination within Wave 2. The 3 ASSUMPTION flags documented by Wave 2 agents were never formally resolved.

**Fix:** Add a "cross-agent reconciliation" step between Wave 2 completion and Wave 3 start, owned by architecture-lead. This step: (1) resolves all ASSUMPTION flags, (2) analyzes end-to-end call chains for chatty patterns, (3) verifies that infrastructure provisions match data contract requirements (cache key schemas, connection pooling). This could be a lightweight automated check or a manual review step.

**Preventability:** Moderately preventable. Requires adding a reconciliation step to the wave model, which is a process change.

---

## Preventability Summary

| Preventability | Count | Percentage |
|---|---|---|
| Easily preventable | 17 | 68% |
| Moderately preventable | 8 | 32% |
| Difficult to prevent | 0 | 0% |

68% of findings could have been prevented with prompt and skill updates alone -- no process redesign needed. The remaining 32% require coordination improvements (cross-agent reconciliation, deployment profiles) that involve process changes.

---

## Recommendations Priority (Top 5)

1. **Update infrastructure-architect prompt with operational readiness checklist** -- prevents 6 findings (F-008, F-009, F-010, F-014, F-016, F-017). Lowest effort, highest finding reduction.

2. **Update pattern-advisor prompt with event-impact analysis requirement** -- prevents 4 findings (F-007, F-018, F-019, F-023). The most convergent finding across reviewers.

3. **Update api-designer prompt with security enforcement outputs and hot-path analysis** -- prevents 5 findings (F-001, F-002, F-012, F-020, F-003). Addresses both CRITICAL security findings.

4. **Add deployment profile requirement to architecture-lead prompt** -- prevents the systemic over-engineering pattern. Single change that reduces scope-gap findings across all agents.

5. **Update auth-middleware and multi-tenancy-patterns skills** -- prevents 3 findings (F-011, F-012, F-013). Improves domain knowledge available to all agents.
