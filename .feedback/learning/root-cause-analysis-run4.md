<!-- Generated: 2026-03-28T01:15:00Z | Run: 92660620-7a32-435f-bdfa-f59a047fc9eb -->
# Root Cause Analysis Report — Run 4 (Incident Management Module)

## Summary
- Total HIGH/CRITICAL defects analyzed: 15 (deduplicated across 4 reviewers)
- Backpatch entries created: 15 (BP-025 through BP-039)
- Reviewers: code-reviewer (18 findings), security-reviewer (10), senior-engineer (19), QA-engineer (29), DevOps (14)
- Fixes applied in Wave 6: 3 (IM-004 fmt.Printf, IM-H01 regex validation, IM-010/011 panic guards)
- Deferred to next iteration: 8 critical items

## Defect Origin Distribution

| Origin Phase | Count | Percentage |
|-------------|-------|------------|
| Architecture | 0 | 0% |
| Detailed Design | 1 | 7% |
| Implementation | 14 | 93% |
| Testing | 0 | 0% |

**Key shift from previous runs**: Implementation is now the dominant origin (93%), up from 42% in run 3. Architecture and DD defects are nearly eliminated — the design phase correctly specified middleware chains, MsgPack encoding, QueryStruct, and SDK patterns. The defects are now almost exclusively **design-to-code gaps** where correct specifications were ignored during implementation.

## Phase Escape Analysis

| Escape Phase | Defects Escaped | Top Escape Reasons |
|-------------|----------------|-------------------|
| Implementation (guardrails) | 11 | No middleware-wiring-check (3), no encoding-check (1), no querybuilder-check (1), WARN-not-FAIL on story-completion (2), no integration-test-existence check (1), no dockerfile-build-check (1), frontend-existence too weak (1), no schema-derivation-check (1) |
| Implementation (code-generator) | 10 | code-generator did not read SDK design spec (7), did not use SDK functions (3) |
| Detailed Design (SDK spec) | 1 | Error sanitization not specified in SDK design |
| Implementation (planning) | 3 | adapter tests excluded from test plan (1), integration tests excluded from work breakdown (1), test budget insufficient for 124 stories (1) |

## Most-Affected Services

| Service | HIGH Defects | CRITICAL Defects | Primary Root Cause |
|---------|-------------|-----------------|---------------------|
| incident-core | 4 | 3 | Middleware not wired + JSON encoding |
| incident-sla | 2 | 1 | Custom schema derivation + %q bypass |
| incident-collab | 2 | 1 | Raw subject segment for schema |
| incident-config | 3 | 1 | Schema panic + uninitialized tc |
| SDK (pkg/sdk) | 1 | 0 | gRPC OTLP dependency |
| Frontend | 1 | 0 | Backend-first, never reached frontend waves |
| All (cross-cutting) | 2 | 2 | Zero adapter/integration tests, 115/124 missing story tests |

## Top 5 Systemic Root Causes

### 1. SDK Middleware Chain Designed But Never Wired (BP-025, BP-026, BP-029, BP-030, BP-031) — 5 defects

The DD SDK design explicitly specifies `middleware.Chain(handler, OTel, TenantExtract, Auth)` with exact code patterns in both sdk-design.md and coding-guidelines.md. The sdk-implementor correctly built all middleware packages. But every code-generator for all 4 services registered handlers as raw `nats.MsgHandler` without middleware.Chain(). This single root cause cascades into: zero tracing (IM-001), inconsistent schema derivation (IM-002/009/010), no auth checks (IM-007), orphan context.Background() (IM-008), and missing tenant_id in logs (IM-006).

**Root cause**: code-generator agents do not read the SDK design or coding guidelines before generating service code. No mandatory "read SDK context summary" step exists in the code-generator prompt. No guardrail verifies middleware.Chain() usage.

**Fix**: (1) Add `middleware-wiring-check` guardrail: grep handler.go RegisterAll for middleware.Chain usage; FAIL if absent. (2) Add mandatory pre-step to code-generator prompt: "Read docs/detailed-design/sdk/sdk-design.md Section 10 (Middleware Chain) and coding-guidelines.md Section on Handler Registration before generating handler code."

### 2. Architecture Mandate Skills Exist But Are Not Referenced (BP-027, BP-028) — 2 defects

CLAUDE.md mandates MsgPack columnar encoding (pg-result-encoding skill) and QueryStruct DSL (pg-querybuilder-dsl skill). The DD data models specify "EncodeColumnar for result encoding" in every design file. The coding guidelines say "EncodeColumnar for all result sets (MsgPack, not JSON)". Despite this, code-generators used `json.Marshal()` and raw SQL. The sdk-implementor built 10 SDK packages but did not implement QueryStruct compiler.

**Root cause**: The pg-* skills (pg-result-encoding, pg-querybuilder-dsl, pg-repository-crud) are available but not wired into agent prompts. RECURRING from feedback_pg_skills_ignored.md (run 3) — "9 pg-* skills ignored: entire data layer built as ORM instead of QueryStruct->MsgPack pipeline."

**Fix**: (1) Add encoding-check guardrail: grep adapter repos for json.Marshal on result sets; FAIL if found without EncodeColumnar. (2) Wire pg-result-encoding and pg-querybuilder-dsl skills into sdk-implementor and code-generator agent prompts explicitly. (3) Add QueryStruct compiler to SDK package list as mandatory.

### 3. Test Scope Gap: Adapter and Integration Tests Systematically Excluded (BP-034, BP-035) — 2 defects

Zero adapter unit tests and zero integration tests for the 3rd consecutive run. The test-planner scopes TDD to domain/application layers only. The implementation-planner excludes integration tests from the work breakdown. The testcontainers-setup skill exists but is never referenced.

**Root cause**: The test-planner and implementation-planner prompts do not mandate adapter-layer testing or integration testing as deliverables. Previous run fixes (BP-002/003 status updates) said "partially addressed" but the underlying prompt gap was not fixed.

**Fix**: (1) Update test-planner prompt: "Test contracts MUST include adapter-layer tests for every repository that executes SQL. At minimum: one test per repository method verifying SQL correctness via testcontainers." (2) Add integration-test-existence guardrail: fail if zero *_integration_test.go files exist. (3) Update implementation-planner: integration tests are required deliverables, not optional.

### 4. Story-Level Test Coverage Far Below Target (BP-036) — 1 defect, systemic impact

11 test files for 124 stories (7.3% coverage). The story-completion-check guardrail flagged this as WARN but not FAIL. The implementation-lead accepted WARN and completed the phase. With 10 batches and ~3 hours for Wave 2B, per-story TDD was infeasible — approximately 1.5 minutes per story including test generation + implementation.

**Root cause**: The implementation budget for Wave 2B is structurally insufficient for 124-story per-story TDD. The TDD cycle generates tests per-story but the agent can only produce ~12 stories before context limits. The guardrail's WARN threshold is too permissive.

**Fix**: (1) story-completion-check should FAIL when less than 50% of stories have test files (graduated threshold). (2) Implementation-lead should batch stories more aggressively — test one representative story per feature, not per story. (3) Testing phase (Phase 4) should backfill missing story tests.

### 5. Frontend Skipped Again Despite Rule #15 (BP-039) — 1 defect, systemic

Frontend implementation is scaffold-only for the 2nd consecutive run. Rule #15 was added after run 3 but frontend-existence-check guardrail passes on scaffold files (index.html, package.json) without checking for real feature components.

**Root cause**: frontend-existence-check guardrail is too weak — it checks for file existence, not meaningful content. The guardrail should check for `.tsx` files in `src/frontend/features/` with actual React components, not just top-level scaffold.

**Fix**: (1) Update frontend-existence-check: if `docs/detailed-design/frontend/` has designs, then `src/frontend/features/*/components/*.tsx` must exist with >10 lines each. (2) Implementation-lead should execute frontend waves in parallel with backend via separate agents, not sequentially.

## Communication & Failure Analysis

| Category | Count | Examples |
|----------|-------|---------|
| Communication Breakdowns | 3 | BP-026: 3 service code-generators independently derived schema names instead of using SDK; BP-032: SLA service built custom setSearchPath bypassing SDK; BP-038: sdk-implementor chose gRPC OTLP without checking no-gRPC mandate |
| Masked Failures | 1 | BP-039: frontend-existence-check reports WARN on scaffold, masking total frontend absence |
| Regressions from Rework | 0 | Wave 6 fixes were targeted and did not introduce regressions (improvement from run 3) |

## Comparison with Previous Runs

| Metric | Run 1 (Arch) | Run 2 (Impl) | Run 3 (All) | Run 4 (Incident) |
|--------|-------------|-------------|-------------|-------------------|
| Total findings traced | 25 | 12 | 12 | 15 |
| CRITICAL | 10 | 0 | 3 | 6 |
| HIGH | 15 | 12 | 9 | 9 |
| Top root cause category | prompt-gap (56%) | scope-gap (42%) | communication-breakdown (33%) | design-to-code-gap (47%) |
| Top origin phase | architecture | implementation | implementation + frontend | implementation (93%) |
| Architecture origin | 40% | 0% | 8% | 0% |
| DD origin | 0% | 0% | 17% | 7% |
| Implementation origin | 0% | 67% | 42% | 93% |

**Shift analysis**: The pipeline has progressed through four stages:
- **Run 1**: "Agents do not know what to produce" (prompt-gap dominant)
- **Run 2**: "Agents produce outputs but miss deliverables" (scope-gap dominant)
- **Run 3**: "Agents produce but do not coordinate" (communication-breakdown dominant)
- **Run 4**: "Agents design correctly but implementation diverges from design" (design-to-code-gap dominant)

Architecture and DD quality have dramatically improved — the designs are now specific, correct, and actionable. The bottleneck has shifted entirely to implementation fidelity: the code-generator does not read or follow the detailed designs it receives. This is the single most impactful issue to solve.

## Recurring Issues (3+ Consecutive Runs)

| Issue | Run 2 | Run 3 | Run 4 | Status |
|-------|-------|-------|-------|--------|
| Zero adapter tests | BP-002/003 | Partially addressed | BP-034 | OPEN — test-planner prompt not updated |
| Zero integration tests | BP-002/003 | Same | BP-035 | OPEN — no guardrail added |
| Services bypass SDK | N/A | BP-016/024 | BP-025/026/027 | OPEN — deeper layer: middleware chain not used |
| Frontend skipped | N/A | F-010 | BP-039 | OPEN — guardrail too weak |
| OTel not wired | N/A | BP-016 | BP-025 | OPEN — now traced to middleware chain gap |

## Recommendations

### CRITICAL Priority (blocks production readiness)

1. **Add middleware-wiring-check guardrail** — Grep all handler.go RegisterAll functions for `middleware.Chain`. FAIL if any handler is registered without middleware wrapping. This single guardrail would prevent BP-025, BP-026, BP-029, BP-030, BP-031 (5 of 15 defects).

2. **Add mandatory SDK design read step to code-generator prompt** — Before generating any service handler code, code-generator MUST read `docs/detailed-design/sdk/sdk-design.md` Section 10 (Middleware Chain) and Section 3 (Tenant). Not a generic "read context" — a specific file and section reference.

3. **Wire pg-* skills into code-generator and sdk-implementor prompts** — pg-result-encoding, pg-querybuilder-dsl, pg-repository-crud must be explicitly listed as MANDATORY skills in agent prompts. These skills exist but are invisible to agents.

4. **Add encoding-check guardrail** — Grep adapter repos for `json.Marshal` on slice/list variables. FAIL if found without corresponding `EncodeColumnar`. Prevents BP-027.

### HIGH Priority (prevents recurring issues)

5. **Update test-planner: adapter tests mandatory** — "For every repository interface, produce at least one test contract verifying SQL correctness with testcontainers." Prevents BP-034 recurring for 4th time.

6. **Add integration-test-existence guardrail** — FAIL if `*_integration_test.go` count is zero when adapter code exists. Prevents BP-035 recurring for 4th time.

7. **Upgrade story-completion-check from WARN to graduated FAIL** — <30% story test coverage = FAIL. 30-60% = WARN. >60% = PASS. Current 7.3% would FAIL.

8. **Strengthen frontend-existence-check** — Check for `.tsx` files in `src/frontend/features/*/` with real React components (>10 lines), not just scaffold existence.

9. **Add error-sanitization requirement to SDK design spec** — errors.From() MUST use generic message for non-AppError wrapping. Add to go-error-handling-patterns skill.

### MEDIUM Priority (systemic improvements)

10. **sdk-implementor must implement QueryStruct compiler** — Add to SDK package list as P0 alongside nats, tenant, auth. Currently 10 packages listed; QueryStruct should be #11.

11. **Replace OTLP gRPC exporter with HTTP exporter** — Change `otlptracegrpc` to `otlptracehttp` in SDK otel package. Eliminates gRPC from dependency tree.

12. **Dockerfile validation guardrail** — Dry-run `docker build --check` or at minimum verify COPY paths exist.

## Trace Details

| BP ID | Defect | Severity | Origin | Escape | Root Cause Category | One-liner |
|-------|--------|----------|--------|--------|---------------------|-----------|
| BP-025 | IM-001 | CRITICAL | Implementation | Implementation (guardrail) | design-to-code-gap | OTel middleware designed in SDK but never wired into service handlers |
| BP-026 | IM-002/009/010 | CRITICAL | Implementation | Implementation (guardrail) | communication-breakdown | 3 services derive schema 3 ways instead of using SDK TenantMiddleware |
| BP-027 | IM-003 | CRITICAL | Implementation | Implementation (guardrail) | design-to-code-gap | json.Marshal used despite DD mandate for EncodeColumnar MsgPack |
| BP-028 | IM-B03 | CRITICAL | Implementation | Implementation (SDK) | execution-gap | QueryStruct compiler never implemented; raw SQL used instead |
| BP-029 | IM-006 | HIGH | Implementation | Implementation (prompt) | prompt-gap | 1/100+ log lines include tenant_id; no logging checklist in prompt |
| BP-030 | IM-007 | HIGH | Implementation | Implementation (guardrail) | design-to-code-gap | AuthMiddleware designed but never applied to handlers |
| BP-031 | IM-008 | HIGH | Implementation | Implementation (guardrail) | design-to-code-gap | context.Background() used because middleware chain not wired |
| BP-032 | IM-H01 | HIGH | Implementation | Implementation (guardrail) | communication-breakdown | SLA service custom setSearchPath bypasses SDK validation |
| BP-033 | IM-H03 | HIGH | Detailed Design | DD review | spec-gap | SDK errors.From() sanitization not specified in design |
| BP-034 | QA-IM-001 | CRITICAL | Implementation | Implementation (plan) | scope-gap | Zero adapter tests — 3rd consecutive run; test-planner scope unchanged |
| BP-035 | QA-IM-006 | CRITICAL | Implementation | Implementation (plan) | scope-gap | Zero integration tests — 3rd consecutive run |
| BP-036 | QA-IM-007 | CRITICAL | Implementation | Implementation (guardrail) | execution-gap | 11/124 stories have tests; WARN threshold too permissive |
| BP-037 | DEVOPS-001 | HIGH | Implementation | Implementation (guardrail) | coding-error | Dockerfile build paths don't match actual directory structure |
| BP-038 | DEVOPS-002 | HIGH | Implementation | Implementation (prompt) | prompt-gap | gRPC in go.mod via OTLP exporter; otel skill doesn't specify transport |
| BP-039 | FRONTEND | HIGH | Implementation | Implementation (guardrail) | execution-gap | Frontend scaffold-only for 2nd run; guardrail too weak |
