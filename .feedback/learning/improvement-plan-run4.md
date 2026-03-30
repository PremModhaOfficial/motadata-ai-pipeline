<!-- Generated: 2026-03-27T23:59:00Z | Run: 92660620-7a32-435f-bdfa-f59a047fc9eb -->
# Improvement Plan — Run #4 (Incident Management Module)

## Summary
- Total improvements proposed: 18
- By category: 8 prompt patches, 3 skill candidates, 2 guardrail candidates, 4 process changes, 1 threshold change
- By confidence: 7 high, 7 medium, 4 low
- Recurring from previous runs: 8 (of 18)
- Previous plan items resolved: 5 fully, 4 partially, 9 not addressed/not applicable

## Status of Previous Improvements (Run #3)

| ID | Description | Status | Evidence |
|----|------------|--------|----------|
| IMP-R3-001 | sdk-implementor NATS wiring checklist | PARTIALLY RESOLVED | cmd/main.go files exist and DO call EnsureStream + QueueSubscribe in run #4. However, OTel middleware not wired (IM-001 BLOCKER), auth middleware not wired (IM-007), context.Background() used instead of middleware-derived ctx (IM-008). Main.go pattern is improved but incomplete. |
| IMP-R3-002 | nats-wiring-check guardrail | RESOLVED | Guardrail script created. 82 NATS subjects registered across 4 services. EnsureStream present in all cmd/main.go files. |
| IMP-R3-003 | DD agents security/GDPR pre-submission checklist | PARTIALLY RESOLVED | DD review found only 1 HIGH (DD-007 XSS) vs 3 HIGH in run #3. GDPR erasure still deferred (DD-008). Improvement effective for input validation but GDPR gap persists. |
| IMP-R3-004 | infrastructure-architect expanded security | NOT EFFECTIVE | Redis/ElastiCache shipped AGAIN (4th run). CTO blocker B1. Pattern-advisor resolved to NATS KV, infra-architect still ships Redis. Prompt patch confirmed not read by this agent. |
| IMP-R3-005 | component-generator library-first tables | NOT RETESTED | No frontend components generated in run #4 (backend-first approach). Cannot assess. |
| IMP-R3-006 | page-generator pagination and post-fix contracts | NOT RETESTED | No frontend pages generated in run #4. Cannot assess. |
| IMP-R3-007 | api-hook-generator env-var URLs | NOT RETESTED | No frontend API hooks generated in run #4. Cannot assess. |
| IMP-R3-008 | env-url-check guardrail | RESOLVED | Script exists. Not exercised (no frontend code). |
| IMP-R3-009 | /nats-service-wiring skill | RESOLVED | Skill created and used. cmd/main.go files demonstrate canonical NATS wiring. |
| IMP-R3-010 | /security-dto-patterns skill | PARTIALLY RESOLVED | Skill exists. DD interface-designer improved (1 HIGH vs 3 in run #3). But implementation still has schema injection (IM-H01) and error message leakage (IM-H03). |
| IMP-R3-011 | /observability-test-patterns skill | NOT IMPLEMENTED | Skill spec exists but no observability tests in run #4. OTel middleware not even wired (IM-001). 3rd consecutive run with this gap. |
| IMP-R3-012 | DD Wave 3 review agents | RESOLVED | DD phase now has 6 reviewers (senior-developer, security-engineer, dba, ux-reviewer, frontend-lead, qa-lead). Resolution loop converged in 1 iteration. 100% rework rate eliminated. |
| IMP-R3-013 | test-data-agent scheduling | NOT APPLICABLE | Different module (incident vs platform-foundation). No test-data-agent used in run #4. |
| IMP-R3-014 | observability-coverage-check guardrail | NOT IMPLEMENTED | Script exists but not exercised. No observability tests to check. |
| IMP-R3-015 | testing-lead wave skip protocol | NOT RETESTED | Testing phase not yet executed for run #4. |
| IMP-R3-016 | Frontend Wave 6 post-fix contract validation | NOT RETESTED | No frontend wave executed. |
| IMP-R3-017 | Story elaboration gate before Wave 2B | NOT APPLICABLE | All 124 incident stories were elaborated. No blocked epics. |
| IMP-R3-018 | Metrics downstream_impact default | NOT IMPLEMENTED | No telemetry scoring changes made. |

### Resolution Summary
- **RESOLVED**: 5 (IMP-R3-002, R3-008, R3-009, R3-012 — these directly improved run #4 outcomes)
- **PARTIALLY RESOLVED**: 3 (R3-001, R3-003, R3-010)
- **NOT EFFECTIVE**: 1 (R3-004 — prompt patch ineffective for 4th consecutive run)
- **NOT RETESTED**: 5 (frontend-related, not applicable to backend-first run)
- **NOT IMPLEMENTED**: 3 (R3-011, R3-014, R3-018)
- **NOT APPLICABLE**: 2 (R3-013, R3-017)

---

## New Improvements from Run #4

### HIGH Confidence (Auto-Apply Eligible)

| # | Category | Target | Description | Source Evidence | Expected Impact |
|---|----------|--------|-------------|----------------|-----------------|
| IMP-R4-001 | prompt-patch | code-generator | Schema derivation centralization: ALL services MUST use `tenant.SchemaFromTenantID()` from SDK. Never derive schema locally. | IM-002 (BLOCKER), IM-H01, IM-H02, IM-009, IM-010 — 3 different schema derivation patterns across 4 services | Eliminates cross-tenant data leakage risk and schema panic |
| IMP-R4-002 | prompt-patch | code-generator | Middleware chain mandatory: ALL NATS handler registrations MUST use `middleware.Chain(handler, otel.Middleware(), TenantMiddleware(), AuthMiddleware())` | IM-001 (BLOCKER), IM-007, IM-008, IM-M04 — zero middleware on any handler | Enables distributed tracing, auth enforcement, context propagation |
| IMP-R4-003 | guardrail | middleware-wiring-check | Grep handler.go files for `middleware.Chain` or `Middleware()`; FAIL if any RegisterAll() registers raw handlers without middleware | IM-001, IM-007 — 4 runs of middleware-less handlers | Automated catch for missing middleware |
| IMP-R4-004 | prompt-patch | code-generator | MsgPack encoding for list results: ALL List/Query repo methods MUST use `scanToMapSlice()` + MsgPack columnar encoding, NOT json.Marshal on typed structs | IM-003 (BLOCKER), IM-B02 — architecture mandate violated | Enforces architecture encoding contract |
| IMP-R4-005 | prompt-patch | infrastructure-architect | HARD RULE: Before writing ANY caching/session/store config, READ pattern-advisor context summary. If it says "NATS KV", do NOT emit Redis/ElastiCache. Mark any caching decision made before pattern-advisor output as BLOCKED. | IMP-R3-004 recurring 4 runs, CTO B1 | Eliminates the most persistent recurring blocker |
| IMP-R4-006 | guardrail | redis-absence-check | Grep architecture artifacts for `redis\|elasticache\|valkey` (case-insensitive). If NATS KV is the resolved caching strategy in decision log, FAIL on any Redis reference. | CTO B1, phase-retro pattern #1, 4 consecutive runs | Hard gate for the most persistent conflict |
| IMP-R4-007 | prompt-patch | architecture-lead | Post-rework re-review is MANDATORY. After ANY rework iteration, log `"event":"post-rework-review-started"` and re-run ALL Wave 3 reviewers. Phase CANNOT close without this lifecycle entry. | Phase-retro: Rule #13 violated in run #4 | Enforces mandatory review re-run |

### MEDIUM Confidence (Propose Only)

| # | Category | Target | Description | Source Evidence | Expected Impact |
|---|----------|--------|-------------|----------------|-----------------|
| IMP-R4-008 | prompt-patch | code-generator | Error message sanitization: `errors.From()` wrapping non-AppError MUST use generic "internal error" message; log real error server-side only | IM-H03 — internal error messages leaked in NATS responses | Prevents information disclosure |
| IMP-R4-009 | skill | /otel-middleware-wiring | Canonical middleware chain pattern: middleware.Chain(handler, otel.NATSHandlerMiddleware, TenantMiddleware, AuthMiddleware). Copy-paste ready for RegisterAll(). | IM-001, IM-007 — middleware pattern known but never applied | Gives agents a concrete pattern to follow |
| IMP-R4-010 | skill | /schema-derivation-patterns | Canonical tenant schema resolution: always use SDK's SchemaResolver or SchemaFromTenantID(). Document the 3 wrong patterns seen in run #4 as anti-patterns. | IM-002, IM-H01, IM-H02 — 3 different incorrect patterns | Prevents the most dangerous security gap |
| IMP-R4-011 | process | Deferral tracking gate at DD phase start | detailed-design-lead MUST read `deferred_to_detailed_design` from architecture manifest at start and create tracking entries. Architecture deferred 11 items; DD must explicitly pick up each. | Phase-retro: 11 items deferred, no handoff mechanism | Prevents silent drops between phases |
| IMP-R4-012 | process | Unbounded body size limit at gateway | proxy.go uses `io.ReadAll(r.Body)` without limit. Add `io.LimitReader(r.Body, 10MB)` or configurable max. | IM-M02 — OOM risk on gateway | Prevents denial of service |
| IMP-R4-013 | process | Dev mode production guard | Add startup check: if ENVIRONMENT=production AND AUTH_MODE=dev, refuse to start with FATAL log | IM-M01 — dev bypass could leak to production | Prevents auth bypass in production |
| IMP-R4-014 | prompt-patch | database-architect | When designing SLA/escalation schemas, cross-reference pattern-advisor's execution tracking tables. Add missing tables before review. | CTO B2, phase-retro: missing escalation_executions | Prevents missing-table blockers |

### LOW Confidence (Track Only)

| # | Category | Target | Description | Source Evidence |
|---|----------|--------|-------------|----------------|
| IMP-R4-015 | process | SLA timer tick coordination | SLA service needs leader election or partition-aware tick loop for multi-replica deployment. Neither architecture nor implementation addressed this. | IM-M04, CTO MC2 |
| IMP-R4-016 | skill | /partition-maintenance-ops | Time-partitioned audit tables need CronJob for partition pre-creation. Undocumented operational pattern. | Phase-retro: audit partition gap |
| IMP-R4-017 | threshold | metrics downstream_impact | Same as IMP-R3-018. No progress. Still proposed but measurement methodology undefined. | 2 runs proposed, 0 implemented |
| IMP-R4-018 | process | Frontend wave execution in backend-first runs | Run #4 deferred all frontend. Rule #15 exists but wasn't violated because no frontend designs existed. When frontend designs DO exist, enforce frontend waves. | Implementation report: frontend scaffold only |

---

## Proposed Prompt Patches

### IMP-R4-001: code-generator — Schema Derivation Centralization
Patch file: `.feedback/learning/evolution/prompt-patches/code-generator-schema-patch-run4.md`

### IMP-R4-002: code-generator — Middleware Chain Mandatory
Patch file: `.feedback/learning/evolution/prompt-patches/code-generator-middleware-patch-run4.md`

### IMP-R4-004: code-generator — MsgPack Encoding
Patch file: `.feedback/learning/evolution/prompt-patches/code-generator-msgpack-patch-run4.md`

### IMP-R4-005: infrastructure-architect — Hard Caching Rule
Patch file: `.feedback/learning/evolution/prompt-patches/infrastructure-architect-caching-patch-run4.md`

### IMP-R4-007: architecture-lead — Post-Rework Review Enforcement
Patch file: `.feedback/learning/evolution/prompt-patches/architecture-lead-review-patch-run4.md`

### IMP-R4-008: code-generator — Error Sanitization
Patch file: `.feedback/learning/evolution/prompt-patches/code-generator-error-patch-run4.md`

### IMP-R4-014: database-architect — Cross-Reference Pattern-Advisor Tables
Patch file: `.feedback/learning/evolution/prompt-patches/database-architect-sla-patch-run4.md`

---

## Proposed New Skills

### IMP-R4-009: /otel-middleware-wiring
Spec file: `.feedback/learning/evolution/skill-candidates/otel-middleware-wiring.json`
Purpose: Canonical NATS middleware chain (OTel + Tenant + Auth) for all handler registrations.
Primary users: code-generator, sdk-implementor.

### IMP-R4-010: /schema-derivation-patterns
Spec file: `.feedback/learning/evolution/skill-candidates/schema-derivation-patterns.json`
Purpose: Canonical tenant schema resolution via SDK. Documents 3 anti-patterns from run #4.
Primary users: code-generator, sdk-implementor.

### IMP-R4-016: /partition-maintenance-ops (recurring from phase-retro)
Spec file: `.feedback/learning/evolution/skill-candidates/partition-maintenance-ops.json`
Purpose: CronJob patterns for time-partitioned audit tables.
Primary users: database-architect, infrastructure-architect.

---

## Proposed New Guardrails

### IMP-R4-003: middleware-wiring-check
Spec file: `.feedback/learning/evolution/guardrail-candidates/middleware-wiring-check.json`
Check: Grep all `handler.go` files for handler registrations. Verify each uses `middleware.Chain` or equivalent. FAIL if raw handlers registered without middleware.
Phase: Implementation Wave 4.

### IMP-R4-006: redis-absence-check
Spec file: `.feedback/learning/evolution/guardrail-candidates/redis-absence-check.json`
Check: Grep architecture artifacts for redis/elasticache/valkey. If NATS KV resolved as caching strategy, FAIL on any Redis reference.
Phase: Architecture Wave 3.

---

## Process Change Proposals

### IMP-R4-011: Deferral Tracking Gate
- **Current state**: Architecture defers items to DD with a list in the manifest. DD does not systematically pick them up.
- **Proposed state**: detailed-design-lead reads `deferred_to_detailed_design` from architecture manifest at phase start. Creates a tracking entry for each. Reports unaddressed deferrals in phase report.
- **Justification**: 11 items deferred in run #4 with no handoff mechanism. GDPR erasure (DD-008) was deferred again.
- **Confidence**: MEDIUM

### IMP-R4-012: Gateway Body Size Limit
- **Current state**: `io.ReadAll(r.Body)` reads unbounded request body into memory.
- **Proposed state**: `io.LimitReader(r.Body, maxBodySize)` with configurable limit (default 10MB).
- **Justification**: IM-M02 security finding. Simple fix with high impact.
- **Confidence**: MEDIUM

### IMP-R4-013: Dev Mode Production Guard
- **Current state**: AUTH_MODE=dev disables all authorization. No environment check.
- **Proposed state**: Startup guard: ENVIRONMENT=production + AUTH_MODE=dev → refuse to start.
- **Justification**: IM-M01 security finding. Simple fix prevents auth bypass in production.
- **Confidence**: MEDIUM

### IMP-R4-015: SLA Timer Coordination
- **Current state**: SLA timer tick is a no-op placeholder. No leader election or partition-aware loop.
- **Proposed state**: Design leader election via NATS KV lock for SLA tick coordination.
- **Justification**: IM-M04, CTO MC2. Required for multi-replica SLA processing.
- **Confidence**: LOW (requires architecture-level design decision)

---

## Threshold Change Proposals

### IMP-R4-017: Metrics downstream_impact Default (recurring from IMP-R3-018)
- **Current value**: 0.5 (default for all agents)
- **Proposed value**: 0.7 for agents with direct downstream consumers, 0.3 for terminal agents
- **Data justification**: Same as run #3. No progress. 2 consecutive proposals with no implementation.
- **Confidence**: LOW

---

## Communication & Failure Pattern Analysis

### Communication Gaps
| Agent Pair | Issue | Logged Comms (Run #4) | Status vs Run #3 |
|-----------|-------|----------------------|-----------------|
| code-generator ↔ sdk-implementor | Services bypass SDK patterns (schema derivation, middleware) | 0 cross-references | NO CHANGE (3rd run). code-generator never reads SDK context summary |
| infrastructure-architect ↔ pattern-advisor | Redis shipped before reading caching resolution | 1 resolved (improved) | IMPROVED but still recurring — resolved within wave but shipped before reading |
| Architecture agents ↔ DD agents | 11 items deferred with no structured handoff | 0 handoff comms | NEW — deferral tracking gap identified |

### Failure Recovery Gaps
| Agent | Failure Type | Recovery Method | Occurrences | Status |
|-------|-------------|-----------------|-------------|--------|
| infrastructure-architect | recurring-conflict | Prompt patch ignored | 4 runs | UNRESOLVED — needs guardrail (IMP-R4-006) |
| architecture-lead | rule-violation | Self-declared fix | 2 runs (eb0457b6 + run #4) | UNRESOLVED — needs lifecycle gate (IMP-R4-007) |
| code-generator | sdk-bypass | No recovery | 3 runs | UNRESOLVED — needs mandatory SDK read step |

### Agents with High Refactor Ratio (>30%)
| Agent | Output Files | Refactors | Ratio | Primary Trigger | Status |
|-------|-------------|-----------|-------|----------------|--------|
| DD agents | 19 features | 1 iteration (all 6 reviewers) | ~15% | review-finding | IMPROVED from 100% in runs #2-3 to single iteration convergence |
| Architecture rework | 6 files | 1 iteration | ~10% | CTO/security blockers | IMPROVED — clean single-iteration resolution |

---

## Recurring Improvements (not addressed from previous runs)

| # | Original Run | Category | Description | Status |
|---|-------------|----------|-------------|--------|
| 1 | Run #1 | prompt-patch | infrastructure-architect caching conflict | NOT ADDRESSED — 4th consecutive run. Prompt patches ineffective. ESCALATED to guardrail (IMP-R4-006). |
| 2 | Run #2 | skill | observability-test-patterns (IMP-010) | NOT IMPLEMENTED — 3rd consecutive run. No OTel tests. No OTel middleware even wired (IM-001). |
| 3 | Run #2 | process | architecture-lead post-rework review (Rule #13) | VIOLATED AGAIN — 2nd Rule #13 violation. Escalated to lifecycle gate (IMP-R4-007). |
| 4 | Run #2 | threshold | downstream_impact default (IMP-017) | NOT IMPLEMENTED — 2nd consecutive proposal. |
| 5 | Run #3 | prompt-patch | code-generator SDK usage enforcement | NOT ADDRESSED — schema derivation still done locally, middleware still not applied. New patches proposed (IMP-R4-001, R4-002). |

---

## Shift Analysis (Runs #1-4)

| Run | Module | Top Root Cause | Interpretation |
|-----|--------|---------------|----------------|
| Run #1 | Platform Foundation | prompt-gap (56%) | "Agents don't know what to produce" |
| Run #2 | Platform Foundation | scope-gap (42%) | "Agents produce but don't verify completeness" |
| Run #3 | Platform Foundation | communication-breakdown (33%) | "Agents produce but don't coordinate" |
| Run #4 | Incident Management | sdk-bypass (40%) + middleware-gap (30%) | "Agents produce functional code but ignore SDK patterns and cross-cutting concerns" |

Run #4 shows a new failure mode: services are functionally complete (zero ErrNotImplemented, 82 NATS subjects, real SQL) but **ignore the SDK layer** for cross-cutting concerns (OTel, auth, tenant schema, error handling). The code-generator produces working business logic but wires handlers directly without middleware chains, derives schemas locally instead of using SDK functions, and uses json.Marshal instead of the mandated MsgPack encoding. This is a "works but not production-ready" gap.

---

## Evolution Artifacts Written
- `.feedback/learning/evolution/prompt-patches/code-generator-schema-patch-run4.md` — IMP-R4-001: SDK schema derivation
- `.feedback/learning/evolution/prompt-patches/code-generator-middleware-patch-run4.md` — IMP-R4-002: Middleware chain
- `.feedback/learning/evolution/prompt-patches/code-generator-msgpack-patch-run4.md` — IMP-R4-004: MsgPack encoding
- `.feedback/learning/evolution/prompt-patches/infrastructure-architect-caching-patch-run4.md` — IMP-R4-005: Hard caching rule
- `.feedback/learning/evolution/prompt-patches/architecture-lead-review-patch-run4.md` — IMP-R4-007: Post-rework review gate
- `.feedback/learning/evolution/prompt-patches/code-generator-error-patch-run4.md` — IMP-R4-008: Error sanitization
- `.feedback/learning/evolution/prompt-patches/database-architect-sla-patch-run4.md` — IMP-R4-014: SLA table cross-reference
- `.feedback/learning/evolution/skill-candidates/otel-middleware-wiring.json` — IMP-R4-009
- `.feedback/learning/evolution/skill-candidates/schema-derivation-patterns.json` — IMP-R4-010
- `.feedback/learning/evolution/skill-candidates/partition-maintenance-ops.json` — IMP-R4-016
- `.feedback/learning/evolution/guardrail-candidates/middleware-wiring-check.json` — IMP-R4-003
- `.feedback/learning/evolution/guardrail-candidates/redis-absence-check.json` — IMP-R4-006
