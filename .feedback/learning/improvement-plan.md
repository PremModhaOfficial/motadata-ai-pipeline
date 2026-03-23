<!-- Generated: 2026-03-19T14:30:00Z | Run: f3a8c9b1-2d4e-5f6a-7b8c-9d0e1f2a3b4c -->
# Improvement Plan -- Run #3

## Summary
- Total improvements proposed: 18
- By category: 8 prompt patches, 3 skill candidates, 3 guardrail candidates, 3 process changes, 1 threshold change
- By confidence: 8 high, 7 medium, 3 low
- Recurring from previous runs: 10 (of 18)
- Previous plan items resolved: 3 fully, 3 partially, 4 not effective or not implemented

## Status of Previous Improvements (Run #2)

| ID | Description | Status | Evidence |
|----|------------|--------|----------|
| IMP-001 | Mandatory inter-agent communication logging | PARTIALLY RESOLVED | Architecture: 14 comms (was 0). Testing: 4 comms. DD: still 0. Impl: still 0. FE Wave 2-3: still 0. Patch reached arch/testing but not DD/Impl/FE agents. |
| IMP-002 | Mandatory decision logging minimum | NOT EFFECTIVE | DD agents still logged 0 decisions in run #3. Patch applied but agents not reading Learned Patterns section. |
| IMP-003 | Infrastructure-architect security posture checklist | PARTIALLY RESOLVED | Score stable at 0.75 (was 0.75 in run #2). TLS/session addressed but NKey ACL and caching conflict remain. Needs expansion. |
| IMP-004 | Defect-analyzer Go package scope awareness | NOT RETESTED | No false-positive CRITICAL in run #3. Assumed effective but cannot confirm without recurrence. |
| IMP-005 | Sleep pattern check guardrail | APPLIED | sleep-pattern-check.sh created in run #2. Not yet exercised in run #3 (Wave 4 skipped). |
| IMP-006 | Database-architect cross-wave output reading | RESOLVED | Outbox conflict did NOT recur in run #3. database-architect confirmed scope with decomposer. |
| IMP-007 | Deployment-generator failure escalation | RESOLVED | deployment-generator recovered from 0.35 to 0.78 (+0.43). Produced 5 output files. Silent failure pattern eliminated. |
| IMP-008 | Integration-test-agent shared testcontainer | RESOLVED | TestMain shared PostgreSQL container pattern applied. Per-function container proliferation eliminated. |
| IMP-009 | Environment prerequisites check skill | NOT IMPLEMENTED | No skill created. Wave 3+4 still skipped in testing. Frontend guardrails not exercised. |
| IMP-010 | Observability test patterns skill | NOT IMPLEMENTED | No skill created. No observability-test-agent added. SOC2 gap persists (2nd run). |
| IMP-011 | cmd/main.go as Wave 1 deliverable | PARTIALLY RESOLVED | cmd/main.go files exist for all 6 services. BUT NATS not wired: no EnsureStream, no QueueSubscribe. Services start but cannot process messages. |
| IMP-012 | Environment prerequisites gate | NOT IMPLEMENTED | Phase leads still do not verify runtime availability. |
| IMP-013 | Detailed design review wave | NOT IMPLEMENTED | DD still has 0 reviewer agents. 100% rework rate persists. |
| IMP-014 | Adapter completeness check guardrail | NOT IMPLEMENTED | Guardrail spec exists but not created as script. |
| IMP-015 | cmd entry point generator skill | NOT IMPLEMENTED | Skill spec exists but not created. |
| IMP-016 | Placeholder deliverable gate | NOT IMPLEMENTED | Frontend DuckDB/WebSocket still shallow. |
| IMP-017 | Metrics downstream_impact default | NOT IMPLEMENTED | All DD agents score identically. |
| IMP-018 | Architecture-lead question resolution gate | NOT IMPLEMENTED | DTO assumptions still carry forward at phase close. |

## New Improvements

### HIGH Confidence (Auto-Apply Eligible)

| # | Category | Target | Description | Occurrences | Risk |
|---|----------|--------|-------------|-------------|------|
| IMP-R3-001 | prompt-patch | sdk-implementor | NATS wiring checklist for cmd/main.go: EnsureStream + QueueSubscribe + drain | 2 runs (impl #2, #3) | LOW |
| IMP-R3-002 | guardrail | nats-wiring-check | Grep cmd/*/main.go for EnsureStream and QueueSubscribe; fail if absent | 2 runs | LOW |
| IMP-R3-003 | prompt-patch | DD agents (5) | Pre-submission security+GDPR checklist; co-wave context read step | 3 runs (0 comms), 2 runs (100% rework) | LOW |
| IMP-R3-004 | prompt-patch | infrastructure-architect | Expanded security: NKey ACL matrix + read pattern-advisor caching output before finalizing | 3 runs at 0.75 | LOW |
| IMP-R3-005 | prompt-patch | component-generator | Library-first table check: search dist/index.d.ts for DataTable before creating raw HTML tables | 2 runs (FCR-007) | LOW |
| IMP-R3-006 | prompt-patch | page-generator | Pagination: sliding window (current +/- 2), never hard-cap pages; post-fix type contract verification | 2 runs (FLR-005, FCR-V3-001) | LOW |
| IMP-R3-007 | prompt-patch | api-hook-generator | Env-var only for API base URLs: import.meta.env.VITE_API_URL, never hardcoded IPs | 2 runs (hardcoded IP) | LOW |
| IMP-R3-008 | guardrail | env-url-check | Grep frontend source for IP address patterns in non-test files; fail if found | 2 runs | LOW |

### MEDIUM Confidence (Propose Only)

| # | Category | Target | Description | Source Evidence | Risk |
|---|----------|--------|-------------|----------------|------|
| IMP-R3-009 | skill | /nats-service-wiring | Canonical cmd/main.go NATS wiring pattern with EnsureStream, QueueSubscribe, drain | SP-2, impl-retro #2+#3 | LOW |
| IMP-R3-010 | skill | /security-dto-patterns | Input validation patterns: https_url, password_strength, header injection for Go validator | DD-retro: 3 HIGH security findings per run | LOW |
| IMP-R3-011 | skill | /observability-test-patterns | OTel trace propagation testing, metric emission, tenant_id correlation | BP-010, 2 runs SOC2 gap | LOW |
| IMP-R3-012 | process | DD Wave 3 review agents | Add simulated-tech-lead + simulated-security-engineer as DD reviewers | 3 runs with 0 reviewers, 100% rework | MEDIUM |
| IMP-R3-013 | process | test-data-agent scheduling | Move test-data-agent to Wave 2 (after integration-test-agent schema available) | 2 runs with 2-retry plateau at 0.75 | LOW |
| IMP-R3-014 | guardrail | observability-coverage-check | Verify tests/ contains at least 1 OTel/trace/metric test file | 2 runs | LOW |
| IMP-R3-015 | prompt-patch | testing-lead | Log FAILURE for skipped waves with scope impact estimate | 2 runs (Wave 3+4 silently skipped) | LOW |

### LOW Confidence (Track Only)

| # | Category | Target | Description | Source Evidence |
|---|----------|--------|-------------|----------------|
| IMP-R3-016 | process | Frontend Wave 6 post-fix contract validation | After H-fixes touching data shapes, verify type contracts with state-architect.json | FCR-V3-001 type mismatch |
| IMP-R3-017 | process | Story elaboration gate before Wave 2B | Flag unelaborated epics in Wave 1; escalate before coding starts | 39 stories blocked 2 runs |
| IMP-R3-018 | threshold | metrics downstream_impact | Change from 0.5 default to measured phase-to-phase attribution | DD agents all score identically |

---

## Proposed Prompt Patches

### IMP-R3-001: sdk-implementor -- NATS Service Wiring Checklist
Patch file: `.feedback/learning/evolution/prompt-patches/sdk-implementor-patch-run3.md`

Append to `## Learned Patterns`:
- Every cmd/main.go MUST include: (1) NATS JetStream client creation, (2) EnsureStream call for the service's stream, (3) QueueSubscribe registration for all handler subjects, (4) NATS drain in graceful shutdown. Also: embed `pkg/config.BaseConfig`, call `observability.Init()`, and use returned providers for logging/tracing.

### IMP-R3-003: DD Agents -- Security/GDPR Pre-Submission Checklist
Patch file: `.feedback/learning/evolution/prompt-patches/dd-agents-patch-run3.md`

Append to `## Learned Patterns`:
- Before submitting, self-check: (a) all URL fields use `https_url` validator, (b) password fields use `password_strength`, (c) free-text fields sanitized for header injection, (d) identity schema includes `status` column with `erased` value and `erased_at` timestamp for GDPR, (e) read co-wave agent context summaries and flag any schema/type overlaps.

### IMP-R3-004: infrastructure-architect -- Expanded Security
Patch file: `.feedback/learning/evolution/prompt-patches/infrastructure-architect-patch-run3.md`

Append to `## Learned Patterns`:
- NKey ACL matrix: for every service, enumerate publish/subscribe subject patterns with explicit allow/deny. Include cross-service consumer permissions. Before finalizing caching/session design, read pattern-advisor output; if unavailable, mark caching decisions as ASSUMPTION with conflict-resolution flag (ElastiCache vs NATS KV conflict occurred in 2 consecutive runs).

### IMP-R3-005: component-generator -- Library-First Tables
Patch file: `.feedback/learning/evolution/prompt-patches/component-generator-patch-run3.md`

Append to `## Learned Patterns`:
- When creating any table component, ALWAYS check library for DataTable/Table sub-components first by reading `dist/index.d.ts`. If unavailable, use `<table>` with library-compatible styling and `mdt-` prefix classes. Never use raw `<thead>/<tbody>/<tr>/<th>/<td>` without library wrapper. Log the library check result in decision log.

### IMP-R3-006: page-generator -- Pagination and Post-Fix Contracts
Patch file: `.feedback/learning/evolution/prompt-patches/page-generator-patch-run3.md`

Append to `## Learned Patterns`:
- Pagination: use sliding window pattern (current page +/- 2, always show first/last, ellipsis for gaps). Never hard-cap page count with `Math.min(totalPages, N)`. After applying any fix from resolution-log, verify type contracts with state-architect.json and api-hook-generator.json; log a communication entry noting any data shape changes.

### IMP-R3-007: api-hook-generator -- Env-Var URLs
Patch file: `.feedback/learning/evolution/prompt-patches/api-hook-generator-patch-run3.md`

Append to `## Learned Patterns`:
- Never hardcode IP addresses or hostnames in generated hook base URLs. Always use `import.meta.env.VITE_API_URL` or equivalent environment variable. If a URL is not env-driven, log a warning in the decision log. This applies to all `fetch()`, `axios()`, and API client initialization calls.

### IMP-R3-015: testing-lead -- Wave Skip Protocol
Patch file: `.feedback/learning/evolution/prompt-patches/testing-lead-patch-run3.md`

Append to `## Learned Patterns`:
- If any wave (especially mutation testing Wave 3 or guardrails Wave 4) is skipped, log a FAILURE entry (not just wave status "skipped") with: scope impact estimate, list of quality signals lost, and proposed date/trigger for execution. Silent wave skips create technical debt that persists across runs.

---

## Proposed New Skills

### IMP-R3-009: /nats-service-wiring
Spec file: `.feedback/learning/evolution/skill-candidates/nats-service-wiring.json`
Purpose: Canonical `cmd/main.go` pattern for NATS JetStream wiring (client init, EnsureStream, QueueSubscribe, drain, observability init).
Primary users: sdk-implementor, code-generators.

### IMP-R3-010: /security-dto-patterns
Spec file: `.feedback/learning/evolution/skill-candidates/security-dto-patterns.json`
Purpose: Input validation patterns for Go struct tags (https_url, password_strength, header injection prevention).
Primary users: interface-designer, component-designer.

### IMP-R3-011: /observability-test-patterns (recurring from IMP-010)
Spec file: `.feedback/learning/evolution/skill-candidates/observability-test-patterns.json` (already exists from run #2)
Purpose: OTel trace propagation testing, metric emission verification, tenant_id correlation.
Primary users: testing-lead, observability-test-agent.
Status: RECURRING -- not implemented after run #2. Priority elevated.

---

## Proposed New Guardrails

### IMP-R3-002: nats-wiring-check
Spec file: `.feedback/learning/evolution/guardrail-candidates/nats-wiring-check.json`
Check: Grep `cmd/*/main.go` for `EnsureStream` and `QueueSubscribe`; fail if absent in any service.
Phase: Implementation post-Wave 2.

### IMP-R3-008: env-url-check
Spec file: `.feedback/learning/evolution/guardrail-candidates/env-url-check.json`
Check: Grep frontend source for IP address patterns (`\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}`) in non-test files; fail if found.
Phase: Frontend Wave 4.

### IMP-R3-014: observability-coverage-check
Spec file: `.feedback/learning/evolution/guardrail-candidates/observability-coverage-check.json`
Check: Verify `src/tests/` contains at least 1 file matching `*otel*` or `*trace*` or `*observability*`.
Phase: Testing post-Wave 2.

---

## Process Change Proposals

### IMP-R3-012: Add Wave 3 Review Agents to Detailed Design
- **Current state**: DD phase has 0 reviewer agents. All 5 design agents require rework in every run. GDPR and security gaps escape to implementation.
- **Proposed state**: Add simulated-tech-lead + simulated-security-engineer as Wave 3 reviewers in Detailed Design phase, mirroring Architecture phase model.
- **Justification**: Architecture has 5 reviewers and closes in 1 iteration. DD has 0 reviewers and requires 2 iterations with 100% agent rework rate in 2 consecutive runs. BP-006 (rate limiter spec gap) escaped DD in both runs. Cost of catching gaps in DD is lower than in implementation.
- **Confidence**: MEDIUM (3 runs of evidence but scope change is significant)

### IMP-R3-013: Reschedule test-data-agent After Schema Stabilization
- **Current state**: test-data-agent runs in Wave 1 before integration-test-agent schema is finalized. Fixtures built against stale schemas. 2 retries every run, score plateaus at 0.75.
- **Proposed state**: Move test-data-agent to Wave 2 or add Wave 1.5 schema confirmation step where test-data-agent reads integration-test-agent context summary before generating fixtures.
- **Justification**: Root cause of 2-retry pattern: fixture/schema misalignment. Consistent in 2 consecutive runs. Integration-test-agent inlines DDL independently, creating circular dependency.
- **Confidence**: MEDIUM (clear root cause, low risk)

### IMP-R3-017: Story Elaboration Gate Before Implementation Wave 2B
- **Current state**: Unelaborated epics (EP-FND-04/05/06) block 39 stories (~40% of planned work) mid-phase. Implementation proceeds without these stories, leaving Group Management, Org Structure, and Email Infrastructure unimplemented.
- **Proposed state**: implementation-planner flags unelaborated epics in Wave 1 output; implementation-lead escalates BLOCKER before Wave 2B starts; phase either pauses for elaboration or explicitly descopes with rationale logged.
- **Justification**: Same 39 stories blocked in 2 consecutive runs. No mitigation attempted.
- **Confidence**: LOW (requires upstream process change outside implementation phase)

---

## Threshold Change Proposals

### IMP-R3-018: Metrics downstream_impact Default
- **Current value**: 0.5 (default for all agents)
- **Proposed value**: Measured based on downstream phase findings attributable to agent outputs. If not measurable, use 0.7 for agents whose outputs are directly consumed downstream (e.g., data-model-designer, interface-designer) and 0.3 for agents with no direct downstream consumers.
- **Data justification**: All 5 DD agents scored identically (0.71-0.76 range with same downstream_impact=0.5). data-model-designer's GDPR gap directly caused implementation rework; interface-designer's DTO gaps caused 3 HIGH security findings downstream. These agents should score differently.
- **Confidence**: LOW (measurement methodology not yet defined)

---

## Communication & Failure Pattern Analysis

### Communication Gaps
| Agent Group | Phase | Unresolved Assumptions | Logged Comms (Run 3) | Status vs Run 2 |
|------------|-------|----------------------|---------------------|-----------------|
| All DD design agents (5) | Detailed Design | 0 raised, 0 logged | 0 | NO CHANGE (3rd run) |
| All impl code-generators | Implementation | 4 documented | 0 | NO CHANGE (2nd run) |
| FE Wave 2-3 agents | Frontend | 2 assumptions | 0 | NO CHANGE (3rd run) |
| Architecture Wave 2 | Architecture | 2 pending | 14 logged | IMPROVED (IMP-001 effective) |
| Testing Wave 2 | Testing | 4 assumptions, 3 pending | 4 logged | IMPROVED (IMP-001 effective) |

**Root cause of IMP-001 partial effectiveness**: The generic "all-agents" Learned Patterns patch was read by architecture and testing agents but not by DD, implementation, or frontend agents. These agents may not read the `## Learned Patterns` section, or the patch was applied to agent files they do not use. A per-phase targeted patch with specific co-wave read instructions is needed.

### Failure Recovery Gaps
| Agent | Failure Type | Recovery Method | Occurrences | Status |
|-------|-------------|-----------------|-------------|--------|
| deployment-generator | silent-failure | IMP-007 applied | Runs #1-2 | RESOLVED in run #3 (+0.43) |
| test-data-agent | retry-plateau | 2 retries per run | 2 runs | UNRESOLVED -- needs scheduling fix |
| page-generator | fix-induced-regression | max retry exhausted | 2 runs | UNRESOLVED -- needs contract validation |
| component-generator | repeated-fix-no-change | max retry exhausted | 2 runs | UNRESOLVED -- needs library-first skill |
| testing-lead | wave-skip | silent skip | 2 runs | UNRESOLVED -- needs failure logging |

### Agents with High Refactor Ratio (>30%)
| Agent | Output Files | Refactors | Ratio | Primary Trigger | Suggested Fix |
|-------|-------------|-----------|-------|----------------|---------------|
| All DD agents (5) | ~25 | 5 (100%) | 100% | review-finding (security/GDPR) | IMP-R3-003 pre-submission checklist |
| FE page/component gen | ~22 | ~66 file edits across 3 Wave 6 iterations | ~55% | review-finding | IMP-R3-005, IMP-R3-006 |

---

## Recurring Improvements (not addressed from previous runs)

| # | Original Run | Category | Description | Status |
|---|-------------|----------|-------------|--------|
| 1 | Run #1 (4f5f5de0) | prompt-patch | architecture-lead ASSUMPTION resolution checkpoint | NOT ADDRESSED -- 3rd run. Priority: HIGH. DTO assumptions still carry forward. |
| 2 | Run #2 | skill | observability-test-patterns (IMP-010) | NOT IMPLEMENTED -- SOC2 gap 2nd run. Re-proposed as IMP-R3-011. |
| 3 | Run #2 | process | DD Wave 3 review agents (IMP-013) | NOT IMPLEMENTED -- 100% rework rate persists. Re-proposed as IMP-R3-012. |
| 4 | Run #2 | skill | environment-prerequisites-check (IMP-009) | NOT IMPLEMENTED -- Wave 3+4 still skipped. |
| 5 | Run #2 | guardrail | adapter-completeness-check (IMP-014) | NOT IMPLEMENTED -- spec exists but not created. |
| 6 | Run #2 | threshold | downstream_impact default (IMP-017) | NOT IMPLEMENTED. Re-proposed as IMP-R3-018. |

---

## Evolution Artifacts Written
- `.feedback/learning/evolution/prompt-patches/sdk-implementor-patch-run3.md` -- IMP-R3-001: NATS wiring checklist
- `.feedback/learning/evolution/prompt-patches/dd-agents-patch-run3.md` -- IMP-R3-003: Security/GDPR pre-submission + co-wave read
- `.feedback/learning/evolution/prompt-patches/infrastructure-architect-patch-run3.md` -- IMP-R3-004: NKey ACL + caching coordination
- `.feedback/learning/evolution/prompt-patches/component-generator-patch-run3.md` -- IMP-R3-005: Library-first tables
- `.feedback/learning/evolution/prompt-patches/page-generator-patch-run3.md` -- IMP-R3-006: Pagination + post-fix contracts
- `.feedback/learning/evolution/prompt-patches/api-hook-generator-patch-run3.md` -- IMP-R3-007: Env-var URLs
- `.feedback/learning/evolution/prompt-patches/testing-lead-patch-run3.md` -- IMP-R3-015: Wave skip protocol
- `.feedback/learning/evolution/skill-candidates/nats-service-wiring.json` -- IMP-R3-009
- `.feedback/learning/evolution/skill-candidates/security-dto-patterns.json` -- IMP-R3-010
- `.feedback/learning/evolution/guardrail-candidates/nats-wiring-check.json` -- IMP-R3-002
- `.feedback/learning/evolution/guardrail-candidates/env-url-check.json` -- IMP-R3-008
- `.feedback/learning/evolution/guardrail-candidates/observability-coverage-check.json` -- IMP-R3-014
