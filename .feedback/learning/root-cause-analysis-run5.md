<!-- Generated: 2026-03-27T23:55:00Z | Run: feedback-run5 -->
# Root Cause Analysis Report -- Run 5 (Incident Management Module)

## Summary
- Total review findings across all phases: 32 (architecture: 21, detailed design: 11, implementation: 0 blocking)
- All architecture and DD findings resolved in single iterations
- Implementation passed all reviews with zero blockers
- Remaining issues are structural gaps, not quality failures

## Defect Origin Distribution

| Origin Phase | Count | Percentage |
|-------------|-------|------------|
| Architecture | 0 | 0% |
| Detailed Design | 0 | 0% |
| Implementation | 5 | 100% |
| Testing | N/A | Not run |

The 5 implementation issues are structural gaps (not code bugs):

## Issue Catalog

### ISS-R5-001: json.Marshal in Event Publishers (MEDIUM)
- **Description**: All 4 entity service publishers use `json.Marshal` for event payloads. DAL correctly uses MsgPack for query results, but events are JSON-encoded.
- **Phase Introduced**: Implementation (Wave 2a scaffold)
- **Phase Should Have Caught**: Implementation (Wave 4 guardrails)
- **Pattern**: Partial mandate compliance -- agents apply a rule to the most obvious context (query results) but miss secondary contexts (event payloads).
- **Recurrence**: Related to run4 BP-027 (json.Marshal violation). Partially fixed -- DAL now uses MsgPack, but publishers regressed.
- **Category**: skill-gap -- pg-result-encoding skill covers query results, not event encoding
- **Fix Proposal**: (1) Extend MsgPack mandate to event payloads in coding guidelines. (2) Add guardrail: grep publishers for json.Marshal; WARN if found.

### ISS-R5-002: Integration Tests Still Missing (MEDIUM)
- **Description**: Zero integration tests with embedded NATS or testcontainers. 4th consecutive run.
- **Phase Introduced**: Implementation planning (Wave 0)
- **Phase Should Have Caught**: Implementation (test-planner scope)
- **Pattern**: Chronic scope gap. test-planner consistently excludes adapter/integration tests from the test plan.
- **Recurrence**: Runs 2, 3, 4, 5. Same root cause: test-planner prompt does not mandate integration tests.
- **Category**: process-gap -- test-planner prompt unchanged despite 4 runs of feedback
- **Fix Proposal**: (1) Add to test-planner prompt: "At minimum 1 integration test per service using testcontainers." (2) Add integration-test-existence guardrail.

### ISS-R5-003: Frontend Implementation Absent (HIGH)
- **Description**: Detailed design produced comprehensive frontend specs (UI architecture, state design, i18n, per-story frontend specs). Implementation phase produced zero frontend code.
- **Phase Introduced**: Implementation (execution decision)
- **Phase Should Have Caught**: Implementation (Wave 4 guardrails, Rule #15)
- **Pattern**: Backend-first execution -- implementation-lead completes all backend waves, defers frontend to "separate phase" that never runs.
- **Recurrence**: Runs 3, 4, 5. Run 3 added Rule #15. Run 4 added frontend-existence-check guardrail. Run 5 still has no frontend code.
- **Category**: execution-gap -- guardrail is too weak or not enforced as a hard gate
- **Fix Proposal**: (1) frontend-existence-check must FAIL (not WARN) if detailed-design/frontend/ has designs but src/frontend/features/ has zero .tsx files. (2) Implementation-lead prompt must include: "Execute frontend waves. Frontend deferral is a BLOCKER per Rule #15."

### ISS-R5-004: Middleware Chain Partially Wired (LOW)
- **Description**: 5 middleware.Chain references vs 11 QueueSubscribe registrations. Some handlers may lack full middleware wrapping (OTel, Tenant, Auth).
- **Phase Introduced**: Implementation (Wave 2a)
- **Phase Should Have Caught**: Implementation (Wave 4 guardrails)
- **Pattern**: Improvement from run4 (0 middleware.Chain refs) but not complete
- **Recurrence**: Run4 (BP-025: 0 wired), Run5 (5/11 wired). Improving but not fully resolved.
- **Category**: prompt-gap -- code-generator applies middleware to some but not all handlers
- **Fix Proposal**: (1) middleware-wiring-check guardrail: count QueueSubscribe vs middleware.Chain; FAIL if ratio < 1.0.

### ISS-R5-005: L2 Cache (Dragonfly) Not Implemented (LOW)
- **Description**: Dragonfly referenced only in DAL main.go comment. No actual Dragonfly client code. L1 (freecache) is wired in all services.
- **Phase Introduced**: Implementation (Wave 2a)
- **Phase Should Have Caught**: Implementation (review or guardrail)
- **Pattern**: Design-to-code gap for infrastructure components. L1 was easy (in-process library), L2 requires external connection.
- **Recurrence**: New in run5 (DAL architecture is new). Not a regression -- it is a first-time implementation gap for new architecture.
- **Category**: scope-gap -- DAL implementation is a scaffold with comments rather than full Dragonfly client
- **Fix Proposal**: (1) DAL implementation must include Dragonfly client initialization with dev-mode fallback. (2) Add to code-generator prompt: "DAL must initialize Dragonfly connection."

## Top 3 Systemic Root Causes

### 1. Frontend Execution Gap (3 consecutive runs)
The most persistent systemic issue. Rule #15 and the frontend-existence-check guardrail were added after run3 but have not prevented the gap in runs 4 or 5. The root cause is NOT that the implementation-lead is unaware of the rule -- it is that the implementation phase exhausts its context/time budget on backend waves and defers frontend as a pragmatic decision. The guardrail exists but either does not run or runs as WARN instead of FAIL.

**Systemic fix needed**: Frontend waves must be executed as a hard gate before the implementation phase can write its final report. The implementation-lead prompt must be modified to treat frontend deferral as a BLOCKER equivalent to ErrNotImplemented stubs.

### 2. Integration Test Absence (4 consecutive runs)
The test-planner prompt has not been updated despite being identified as the root cause in runs 2, 3, and 4. The proposed fix (add adapter/integration test mandate to test-planner prompt) has been recommended 3 times but never applied. This is a feedback loop failure: the improvement plan proposes a fix, but the fix is not applied to the agent prompt between runs.

**Systemic fix needed**: Create a mechanism to verify that proposed improvements are actually applied. Run-start checklist: "Read improvement-plan from previous run. Verify all HIGH/CRITICAL fixes were applied."

### 3. Partial Mandate Compliance (recurring pattern)
Agents apply architectural mandates to the most obvious context but miss secondary contexts. Examples: MsgPack for query results but not events (run5), middleware chain for some handlers but not all (run5), schema derivation for most but not all services (run4). The pattern is "90% compliance, 10% gap in edge cases."

**Systemic fix needed**: Guardrails must be exhaustive, not spot-checks. The guardrail should verify ALL instances, not just check for the presence of at least one correct usage.

## Comparison with Run4 Root Causes

| Run4 Root Cause | Run5 Status | Delta |
|-----------------|-------------|-------|
| SDK middleware chain not wired (BP-025) | Partially wired (5/11) | IMPROVED (from 0 to 5) |
| json.Marshal instead of MsgPack (BP-027) | DAL uses MsgPack; publishers still use JSON | PARTIALLY FIXED |
| QueryStruct compiler not implemented (BP-028) | Implemented in DAL querybuilder | RESOLVED |
| Schema derivation inconsistency (BP-026) | All services use tenant.SchemaFromTenantID | RESOLVED |
| Zero adapter/integration tests (BP-034/035) | Still zero | UNRESOLVED (4th run) |
| Frontend skipped (BP-039) | Still skipped | UNRESOLVED (3rd run) |
| Wave 3/5 timeout cascade | No timeouts | RESOLVED |
| gRPC in go.mod (BP-038) | No gRPC dependencies | RESOLVED |
| code-generator quality 0.57 | No code-generator agent (lead built directly) | RESOLVED (different approach) |

**Summary**: 4 of 8 run4 root causes fully resolved, 2 partially improved, 2 unresolved (integration tests, frontend).

## Recommendations Priority

| Priority | Issue ID | Description | Action Type |
|----------|----------|-------------|-------------|
| CRITICAL | ISS-R5-003 | Frontend implementation absent | guardrail-upgrade + prompt-patch |
| HIGH | ISS-R5-002 | Integration tests missing (4th run) | prompt-patch + new-guardrail |
| MEDIUM | ISS-R5-001 | json.Marshal in event publishers | skill-extension + new-guardrail |
| LOW | ISS-R5-004 | Middleware chain partially wired | guardrail-upgrade |
| LOW | ISS-R5-005 | L2 Dragonfly not implemented | prompt-patch |
