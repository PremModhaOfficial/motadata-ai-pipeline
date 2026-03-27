<!-- Generated: 2026-03-27T00:00:00Z | Run: 92660620-7a32-435f-bdfa-f59a047fc9eb -->
# Cross-Phase Retrospective — Run 4 (Architecture + Detailed Design + Implementation)

## What Went Well

- **Detailed Design quality improved dramatically**: Only 1 HIGH finding (vs 100% agent rework rate in run #3). Post-fix re-review ran correctly (Rule #13 complied). First DD phase to close in a single iteration.
- **Backend business logic is functionally complete**: 0 ErrNotImplemented stubs in any service. NATS QueueSubscribeRequest wired, EnsureStream auto-creates on startup. Prior run (run #3) left services that could not receive any messages.
- **SDK package design is solid**: 10 clean packages, no circular deps, well-structured for service consumption.
- **Architecture blockers resolved cleanly**: 3 blockers cleared in 1 iteration, all 11 deferred items addressed in DD phase.
- **IMP-R3-001/IMP-R3-002 (NATS wiring) are now effective**: NATS subscriber wiring is in place for all 4 services — a direct fix from run #3's primary failure.

## Phase Escape Analysis

| Defect | Introduced In | Caught In | Escaped Through |
|--------|-------------|-----------|-----------------|
| OTel middleware not wired (IM-001) | Architecture (unverified mandate) | Implementation review | Architecture: no guardrail. DD: SDK spec described chain but no enforcement. |
| MsgPack encoding not used (IM-003) | Architecture (mandate in CLAUDE.md) | Implementation review | DD: specs referenced it; code-generator ignored it. No guardrail. |
| Auth middleware not applied (IM-007) | Detailed Design (SDK auth spec) | Implementation review | DD spec existed; code-generator skipped wiring. |
| Schema derivation inconsistent (IM-002) | Implementation (3 different approaches) | Implementation review | No cross-service schema naming contract or guardrail. |
| context.Background() in all handlers | Detailed Design (middleware chain spec) | Implementation review | DD designed context flow; implementation discarded it. |
| Frontend scaffold only (Rule #15 violation) | Implementation (backend-first decision) | Not caught | Rule #15 compliance not verified by wave gate. |

**Key insight**: Architecture and DD produced correct specs for OTel, MsgPack, and auth. The failure is spec-to-code translation — code-generator does not systematically enforce architecture mandates.

## Recurring Patterns

| Pattern | Runs | Affected Agents | Severity |
|---------|------|-----------------|----------|
| OTel middleware not wired in any handler | 3 (#2, #3, #4) | code-generator | CRITICAL — systemic |
| Infrastructure-architect Redis/caching conflict | 3 (#2, #3, #4) | infrastructure-architect | HIGH — systemic |
| MsgPack mandate violated (JSON used) | 2 (#3, #4) | code-generator | CRITICAL — systemic |
| Frontend deferred as "next iteration" | 2 (#3, #4) | implementation-lead | HIGH — systemic |
| Auth middleware not applied to handlers | 2 (#3, #4) | code-generator | HIGH — systemic |
| Post-iteration review skipped in Architecture | 2 (#3, #4) | architecture-lead | HIGH — systemic |
| DD agents log near-zero communications | 3 (#2, #3, #4) | all DD agents | MEDIUM — systemic |
| GDPR erasure deferred without implementation | 3 (#2, #3, #4) | all phases | MEDIUM — systemic |

## Surprises

- **MsgPack/QueryStruct completely bypassed despite being in CLAUDE.md**: Architecture mandated column-oriented MsgPack; DD referenced it in specs; implementation used `json.Marshal` in every repo. The architecture constraint is visible but code-generators are not enforcing it. The `pg-result-encoding` and `pg-querybuilder-dsl` skills exist but were not consulted.
- **Wave 5 ran 5 reviewers** (code-reviewer, security, senior engineer, QA, devops) — highest review density so far — yet 3 CRITICAL findings went unresolved into the deferred list. Volume of review is not a substitute for Wave 6 fixing capacity.
- **DevOps findings surfaced for the first time**: Dockerfile path mismatch, broken HEALTHCHECK, gRPC in go.mod (indirect via OTel) — categories never seen before. Suggests DevOps reviewer was new to this run.
- **SLA ticker is a no-op at multi-tenant scale**: IM-M04 — ticker iterates all tenants but never resolves tenant schemas from _mgmt. This is functional logic gap, not a style issue. Passed TDD story tests because unit tests mock the scheduler.

## Agent Coordination Issues

- **code-generator did not read `pg-result-encoding` or `pg-querybuilder-dsl` skills**: Both skills exist and are detailed. Zero evidence they were consulted. Findings IM-003/IM-B03 confirm this.
- **DD produced correct auth middleware spec; implementation ignored it**: No communication between sdk-designer and code-generators about SDK usage requirements. DD comms: 1 entry (lead only). Implementation comms: not logged.
- **Architecture-lead did not run Wave 3 re-review after rework** (Rule #13): Only 1 manifested iteration; no lifecycle entry for post-rework-review-started. Same violation as run `eb0457b6`.
- **Frontend deferral not escalated**: implementation-lead marked phase "CONDITIONALLY COMPLETE" without escalating Rule #15 violation (no frontend features implemented).

## Communication Health

| Metric | Architecture | Detailed Design | Implementation |
|--------|-------------|-----------------|----------------|
| Communications logged | 7 | 1 (lead only) | Unknown |
| Assumptions raised | 3 | 0 | — |
| Assumptions resolved | 3 (100%) | — | — |
| Escalations | 1 | 0 | 0 |

## Failure & Recovery Summary

| Metric | Value |
|--------|-------|
| Total critical findings (all phases) | 6 (3 architecture blockers + 3 impl critical) |
| Architecture blockers resolved | 3/3 |
| Implementation criticals resolved | 0/3 (deferred) |
| Frontend features implemented | 0% (scaffolded only) |
| Integration tests produced | 0 |
| Stories with dedicated test files | 9% (11/124) |

## Improvement Suggestions

### Agent Prompt Improvements (Priority-Ranked)

| Priority | Agent | Suggestion | Source Pattern |
|----------|-------|-----------|----------------|
| P1-CRITICAL | code-generator | Add mandatory pre-coding checklist: (a) read `pg-result-encoding` skill — all list repos use scanToMapSlice + MsgPack, NEVER json.Marshal; (b) read `pg-querybuilder-dsl` skill — list queries use QueryStruct compiler; (c) read `auth-middleware` skill — wrap ALL handler registrations in middleware.Chain(handler, OTel, Tenant, Auth). These are architecture mandates, not suggestions. | OTel/MsgPack/Auth absent run #3+#4 |
| P1-CRITICAL | code-generator | Add: every handler function MUST extract context from middleware chain or NATS message headers, never `context.Background()`. The OTel middleware injects span into context — using context.Background() breaks the entire trace chain. | IM-008, IM-M01 — 85 instances |
| P2-HIGH | implementation-lead | Add exit gate: before writing final report, grep `src/frontend/` for `.tsx` files with real JSX (not just scaffold). If count = 0, log Rule #15 violation as BLOCKER, do NOT mark phase complete. | Frontend deferred run #3+#4 |
| P2-HIGH | architecture-lead | Enforce Rule #13: before synthesis, verify decision-log contains `"event":"post-rework-review-started"` from this run_id. If absent, spawn Wave 3 reviewers immediately. This is non-negotiable regardless of rework outcome. | Rule #13 violated run #3+#4 |
| P3-MEDIUM | sdk-designer | Add to SDK spec: for each package, include a "how to use in main.go" section showing the exact call chain. code-generator reads this to learn correct wiring patterns. Without this, code-generators produce plausible but incorrect wiring. | IM-M04 SLA ticker, IM-001 OTel not wired |

### Guardrail Additions (Priority-Ranked)

| Priority | Guardrail | Check Logic | Phase |
|----------|-----------|------------|-------|
| P1-CRITICAL | `msgpack-compliance-check` | Grep `src/services/*/adapters/postgres/*.go` for `json.Marshal`; fail if found. Also check for `encoding/json` import in repo files. | Impl Wave 4 |
| P1-CRITICAL | `otel-middleware-wiring-check` | Grep all `handler.go` files for `middleware.Chain`; fail if any handler registration lacks it. | Impl Wave 4 |
| P1-CRITICAL | `auth-middleware-wiring-check` | Grep all `handler.go` files for `AuthMiddleware`; fail if absent from protected handlers. | Impl Wave 4 |
| P2-HIGH | `frontend-completeness-check` | Count `.tsx` files with non-trivial JSX in `src/frontend/features/`; fail if count < (story_count / 10). | Impl Wave 4 |
| P2-HIGH | `rework-review-gate` | Verify decision-log has `"event":"post-rework-review-started"` after any `"event":"rework-started"`; fail synthesis if absent. | Arch Wave 4, all phases |
| P3-MEDIUM | `context-background-check` | Grep handler files for `context.Background()`; warn if found in NATS handlers. | Impl Wave 4 |
| P3-MEDIUM | `querybuilder-dsl-check` | Grep postgres adapter files for direct SQL `WHERE` clauses in list functions; warn if QueryStruct DSL is bypassed. | Impl Wave 4 |

### Process Changes

| Priority | Change | Current State | Proposed State | Justification |
|----------|--------|--------------|----------------|---------------|
| P1-CRITICAL | Mandatory skill reads for code-generator | code-generator starts from design specs, may miss architecture skill library | Phase lead injects skill names into code-generator task prompt: "Before writing any repository: read /pg-result-encoding, /pg-querybuilder-dsl. Before any handler: read /auth-middleware, /otel-instrumentation" | MsgPack + OTel + Auth absent 2 consecutive runs despite skills existing |
| P2-HIGH | Frontend implementation in Wave 2B (not deferred) | Frontend consistently deferred as "next iteration" | Wave 2B explicitly includes frontend story implementation. Wave 2B exit gate: `vitest run` must pass. | Rule #15 violated run #3+#4 |
| P3-MEDIUM | DD deferred items get explicit implementation assignments | GDPR erasure deferred in architecture, again in DD, never implemented | When detailed-design-lead defers an item to implementation, create a named story-spec in `docs/implementation/plan/` with the implementation-lead assigned | GDPR erasure deferred 3 consecutive runs |

### Skill Gaps

| Proposed Skill | Domain | Rationale | Runs Missing |
|---------------|--------|-----------|--------------|
| `/code-generator-checklist` | Go, Architecture mandates | Consolidates all architecture mandates code-generator must apply: MsgPack, QueryStruct, middleware chain, context propagation. Single skill to read before any service coding. | Run #3, #4 |
| `/observability-test-patterns` | OTel, Testing | Recurring gap (runs #2, #3, #4). Needed for SOC2. Proposed IMP-010, IMP-R3-011 — never implemented. Priority must be elevated to P1. | Runs #2, #3, #4 |

## Systemic Patterns (2+ phases, 2+ runs)

1. **OTel middleware not wired** (Arch → Impl escape, runs #2 #3 #4): Architecture specifies OTel, DD designs middleware chain, Implementation wires nothing. No guardrail catches it until code review. Three consecutive occurrences. Proposed guardrail `otel-middleware-wiring-check` has been proposed in prior runs but not created.

2. **Architecture mandates bypassed at implementation** (MsgPack, QueryStruct, auth — runs #3 #4): CLAUDE.md contains hard mandates ("row-based JSON for result sets is forbidden", "QueryStruct DSL — all dynamic list queries go through the QueryStruct compiler"). These are visible to agents but code-generator bypasses them. Root cause: no guardrail catches violations before code review. Fix: Wave 4 guardrails + skill injection into prompts.

3. **Frontend perpetually deferred** (runs #3 #4): Implementation-lead prioritizes backend, marks phase "conditionally complete" without frontend. Rule #15 was added after run #3 but not enforced. Requires hard exit-gate guardrail.

4. **Post-iteration review skipped in Architecture** (runs #3 #4 — `eb0457b6`, `b1d7a884`): Rule #13 was added after run `eb0457b6`. Run `b1d7a884` violated it again. Requires automated gate, not just a rule.

5. **Communication isolation persists in DD/Impl** (runs #2 #3 #4): DD logs ≤1 communication per run. Impl logs unknown but SDK features go unused, suggesting zero coordination. IMP-001 patch improved Architecture only. Per-agent targeted patches with mandatory co-wave read steps are needed.
