<!-- Generated: 2026-03-27T23:55:00Z | Run: feedback-run5 -->
# Improvement Plan -- Run 5

## Run4 Improvement Status

Tracking which improvements from improvement-plan-run4 (evolution-report-feedback-run-4.md) were addressed vs still open:

| Run4 ID | Description | Status in Run5 | Notes |
|---------|-------------|----------------|-------|
| IMP-R4-001 | Tenant schema derivation prompt patch | APPLIED | All services use SDK SchemaFromTenantID |
| IMP-R4-002 | Middleware chain mandatory prompt patch | PARTIALLY APPLIED | 5/11 handlers use middleware.Chain (was 0) |
| IMP-R4-003 | middleware-wiring-check guardrail | NOT APPLIED | Guardrail not created; would have caught ISS-R5-004 |
| IMP-R4-004 | MsgPack columnar encoding prompt patch | PARTIALLY APPLIED | DAL uses MsgPack; publishers still use JSON |
| IMP-R4-005 | Dragonfly caching constraint for infra-architect | APPLIED | No Redis shipped. Dragonfly correctly referenced. |
| IMP-R4-006 | redis-absence-check guardrail | APPLIED | No Redis in run5 |
| IMP-R4-007 | Post-rework review lifecycle gate | APPLIED | Architecture phase re-ran all reviews post-rework |
| PROP-R4-001 | Error message sanitization | NOT APPLIED | Still a gap |
| PROP-R4-002 | SLA/escalation cross-reference | NOT ASSESSED | |
| PROP-R4-003 | /otel-middleware-wiring skill | NOT CREATED | Would help with ISS-R5-004 |
| PROP-R4-004 | /schema-derivation-patterns skill | NOT NEEDED | Resolved via prompt patch |
| PROP-R4-005 | /partition-maintenance-ops skill | NOT CREATED | |
| PROP-R4-006 | DD deferral tracking gate | NOT APPLIED | |
| PROP-R4-007 | Body size limit | NOT APPLIED | |
| PROP-R4-008 | Dev mode production guard | NOT APPLIED | |
| PROP-R4-009 | Timer tick leader election | NOT APPLIED | Documented in architecture but not implemented |
| PROP-R4-010 | Frontend wave execution | NOT APPLIED | ISS-R5-003 -- frontend still skipped |
| CRIT-R4-001 | Reduce Wave 2B batch sizes | APPLIED | No timeout cascade in run5 |
| CRIT-R4-002 | Verify prompt patches are read | NOT VERIFIED | No assertion mechanism exists |
| CRIT-R4-003 | Execute frontend waves | NOT APPLIED | Still deferred |
| HIGH-R4-004 | Adapter test guardrails | NOT APPLIED | Still zero integration tests |
| HIGH-R4-005 | Story-completion-check WARN to FAIL | NOT APPLIED | |
| HIGH-R4-006 | Wire pg-* skills into code-generator | PARTIALLY APPLIED | DAL uses QueryStruct; entity services use dal.Client |

**Summary**: 6 of 22 improvements fully applied, 3 partially applied, 13 not applied.

## Run5 Improvements -- Proposed

### CRITICAL Priority

#### IMP-R5-001: Frontend Implementation Hard Gate
- **Type**: guardrail-upgrade + prompt-patch
- **Target Agent**: implementation-lead
- **Description**: Upgrade frontend-existence-check from WARN to FAIL. If `docs/detailed-design/frontend/` contains design files, then `src/frontend/features/` MUST contain `.tsx` files with real components (>10 lines each). Additionally, add to implementation-lead prompt: "Frontend waves are MANDATORY per Rule #15. Frontend deferral is a BLOCKER. The implementation phase MUST NOT write its final report until frontend waves execute."
- **Confidence**: HIGH
- **Expected Impact**: Eliminates the longest-running systemic gap (3 consecutive runs)
- **Source**: ISS-R5-003, CRIT-R4-003, BP-039

#### IMP-R5-002: Integration Test Existence Guardrail
- **Type**: new-guardrail + prompt-patch
- **Target Agent**: test-planner, implementation-lead
- **Description**: (1) Add integration-test-existence guardrail: FAIL if zero `*_integration_test.go` files exist when adapter code is present. (2) Update test-planner prompt: "Test plan MUST include at minimum 1 integration test per service using testcontainers-go for PostgreSQL and embedded NATS. Adapter-layer tests are REQUIRED deliverables."
- **Confidence**: HIGH
- **Expected Impact**: Breaks the 4-run streak of zero integration tests
- **Source**: ISS-R5-002, BP-034, BP-035

### HIGH Priority

#### IMP-R5-003: Event Encoding Consistency
- **Type**: skill-extension + new-guardrail
- **Target Agent**: code-generator, sdk-implementor
- **Description**: (1) Extend pg-result-encoding skill to cover event payload encoding (or create a new event-encoding skill). (2) Add guardrail: grep publishers for `json.Marshal`; WARN if found without justification. Event payloads should use a consistent encoding (MsgPack or at minimum documented JSON with justification).
- **Confidence**: MEDIUM
- **Expected Impact**: Eliminates partial MsgPack compliance pattern
- **Source**: ISS-R5-001

#### IMP-R5-004: Middleware Chain Completeness Guardrail
- **Type**: guardrail-upgrade
- **Target Agent**: implementation-lead
- **Description**: middleware-wiring-check guardrail must count QueueSubscribe handler registrations and middleware.Chain usages. If `middleware.Chain` count < `QueueSubscribe` count, FAIL with list of unwrapped handlers.
- **Confidence**: HIGH
- **Expected Impact**: Ensures all handlers have OTel, Tenant, Auth middleware
- **Source**: ISS-R5-004, IMP-R4-003

#### IMP-R5-005: Improvement Application Verification
- **Type**: process-change
- **Target Agent**: phase leads (all)
- **Description**: At phase start, the lead MUST read the previous run's improvement plan and verify which improvements were applied. Log a decision entry confirming: "Read improvement-plan-run{N-1}.md. Applied improvements: [list]. Not applied: [list with rationale]." This prevents the feedback loop failure where improvements are proposed but never applied.
- **Confidence**: HIGH
- **Expected Impact**: Increases improvement application rate from current 27% (6/22) to target 70%+
- **Source**: Systemic observation across runs 2-5

### MEDIUM Priority

#### IMP-R5-006: L2 Dragonfly Client Implementation
- **Type**: prompt-patch
- **Target Agent**: sdk-implementor or code-generator (DAL)
- **Description**: DAL main.go must initialize a Dragonfly client (Redis-compatible). Add to SDK: `pkg/cache/l2.go` with Dragonfly client wrapper. DAL handler must check L2 before PostgreSQL for GET-by-ID queries. Dev-mode fallback: skip L2 if Dragonfly is unavailable.
- **Confidence**: MEDIUM
- **Expected Impact**: Completes the two-tier cache architecture
- **Source**: ISS-R5-005

#### IMP-R5-007: Decision Log Compliance for Wave 2 Agents
- **Type**: prompt-patch
- **Target Agent**: database-architect, api-designer, infrastructure-architect, pattern-advisor
- **Description**: Add to Wave 2 agent prompts: "You MUST log at least 2 decision entries to decision-log.jsonl per Rule #1. Decisions include service boundary choices, technology selections, pattern selections, and constraint interpretations."
- **Confidence**: MEDIUM
- **Expected Impact**: Improves decision traceability. Currently only 2 of 11 architecture agents logged decisions.
- **Source**: Telemetry analysis (agent-telemetry-run5.jsonl)

#### IMP-R5-008: Composite Index Pattern in Data Model Design
- **Type**: skill-extension
- **Target Agent**: database-architect, data-model-designer
- **Description**: Extend pg-table-template skill to include a "common filter patterns" section. For each entity, identify the top 3 filter combinations from the API spec (e.g., status+priority, assignee+status) and pre-define composite indexes. The DBA reviewer has flagged missing composite indexes in runs 3, 4, and 5.
- **Confidence**: MEDIUM
- **Expected Impact**: Eliminates recurring DBA finding for missing composite indexes
- **Source**: DD-004, recurring across runs

### LOW Priority

#### IMP-R5-009: Migration Generator Execution
- **Type**: process-change
- **Target Agent**: migration-generator
- **Description**: Migration generator has been deferred in runs 4 and 5. Either execute it in the implementation phase or explicitly document that DAL handles schema creation at runtime and migrations are a deployment-phase concern. Currently it is listed as a Wave 1 agent that never runs.
- **Confidence**: LOW
- **Expected Impact**: Clarifies whether DDL scripts are an implementation or deployment deliverable
- **Source**: Implementation manifest (agent status: deferred)

#### IMP-R5-010: Audit Error Logging
- **Type**: prompt-patch
- **Target Agent**: code-generator
- **Description**: Senior engineer review flagged silent audit errors (`_ =`). Add to coding guidelines: "Audit entry creation errors MUST be logged at WARN level, not silently ignored."
- **Confidence**: LOW
- **Expected Impact**: Minor improvement to observability
- **Source**: Senior engineer review finding

## DAL Architecture Assessment

The DAL architecture was the MAJOR new constraint in run5 (introduced after run4 feedback). Assessment:

| DAL Mandate | Status | Evidence |
|-------------|--------|----------|
| Entity services NEVER import pgxpool | HELD | grep confirms 0 pgx imports in entity services |
| All DB ops through DAL via NATS | HELD | All services use pkg/dal.Client |
| QueryStruct DSL for all queries | HELD | DAL querybuilder compiles QueryStruct to SQL |
| MsgPack columnar encoding for query results | HELD | DAL handler uses msgpack.Marshal |
| Schema-per-tenant (t_{8hex}) | HELD | tenant.SchemaFromTenantID in SDK |
| No FK constraints | HELD | No FOREIGN KEY in any code |
| L1 freecache in entity services | HELD | All 4 services create 64MB freecache |
| L2 Dragonfly in DAL | NOT IMPLEMENTED | Comment-only in DAL main.go |
| Batch transactions | DESIGNED | DAL handler has batch endpoint |

**Verdict**: The DAL architecture held strongly for its core mandates (7/9 implemented). The two gaps (L2 Dragonfly, batch transactions) are infrastructure implementations that require external service connectivity, not architectural violations. The skills `dal-service-patterns` and `l1l2-cache-patterns` were effectively used -- their patterns are visible in the SDK (dal.Client, cache.L1Cache) and service wiring.

## Skills Utilization Assessment

| Skill | Referenced By | Effective? | Notes |
|-------|---------------|------------|-------|
| dal-service-patterns | sdk-implementor | YES | dal.Client pattern matches skill output |
| l1l2-cache-patterns | sdk-implementor | YES | L1 freecache matches skill; L2 not implemented |
| pg-querybuilder-dsl | sdk-implementor (DAL) | YES | QueryStruct compiler in DAL matches skill |
| pg-result-encoding | sdk-implementor (DAL) | PARTIAL | MsgPack in DAL queries; JSON in publishers |
| nats-jetstream-impl | sdk-implementor | YES | Hybrid NATS pattern (core RPC + JS events) |
| go-hexagonal-architecture | code-generator | YES | All services follow hexagonal layout |
| tdd-patterns | test-planner | YES | Table-driven tests extensively used |
| testcontainers-setup | test-planner | NO | Zero integration tests |
| middleware chain skills | code-generator | PARTIAL | 5/11 handlers wired |
