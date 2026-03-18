<!-- Generated: 2026-03-18T17:00:00Z | Run: feedback-run-2 -->
# Improvement Plan — feedback-run-2

## Summary
- Total improvements proposed: 18
- By category: prompt patches (8), skills (3), guardrails (2), process changes (4), threshold changes (1)
- By confidence: 7 high, 7 medium, 4 low
- Auto-applicable (HIGH confidence, LOW risk): 5
- Proposals requiring review: 13
- Recurring from previous run (4f5f5de0): 6
- Previous plan items resolved: 4 (api-designer OPA/JWT patches applied; infra-architect operational readiness/deployment profiles applied; pattern-advisor YAGNI gate applied)

## Previous Plan Status

### Resolved (patches applied in run a1b2c3d4)
| # | Original Item | Status | Evidence |
|---|--------------|--------|----------|
| 1 | api-designer OPA enforcement mapping | RESOLVED | api-designer quality score rose from 0.65 to 0.93; 0 critical findings in run 2 |
| 2 | api-designer JWT lifecycle documentation | RESOLVED | 0 high security findings on JWT in run 2 |
| 3 | infrastructure-architect operational readiness | PARTIALLY RESOLVED | Score rose from 0.65 to 0.75 but still 3 HIGH security findings (TLS, session TTL, AES key) |
| 4 | pattern-advisor YAGNI gate | RESOLVED | Outbox scoped to tenant-service only; CQRS label not reapplied |
| 5 | architecture-lead ASSUMPTION resolution | NOT ADDRESSED | 1 unresolved assumption still at phase close (infra-architect to api-designer) |
| 6 | system-decomposer scope alignment | NOT ADDRESSED | Not retested (scope conflict did not recur) |

## Auto-Applicable Improvements (HIGH confidence, LOW risk)

| # | Category | Target | Description | Source Evidence | Expected Impact |
|---|----------|--------|-------------|----------------|-----------------|
| IMP-001 | prompt-patch | all-agents | Mandatory inter-agent communication logging | 5 retros: zero comms in all phases | Breaks agent isolation pattern |
| IMP-002 | prompt-patch | all-design-agents | Mandatory decision logging minimum | DD-retro, FE-retro: 0 decisions logged | Ensures design rationale captured |
| IMP-003 | prompt-patch | infrastructure-architect | Security posture checklist | Arch-retro: 3 HIGH security findings, 3rd consecutive low score | Reduces HIGH findings |
| IMP-004 | prompt-patch | defect-analyzer | Go package scope awareness | Testing-retro: DEF-001 false-positive CRITICAL | Eliminates false-positive CRITICALs |
| IMP-005 | guardrail | sleep-pattern-check | Grep test files for time.Sleep in test functions | Testing-retro: time.Sleep flakiness; SDET review | Catches flaky patterns before CI |

---

## IMP-001: Mandatory Inter-Agent Communication Logging
- **Category**: prompt-patch
- **Target**: All agents across all phases
- **Impact**: HIGH | **Confidence**: HIGH | **Risk**: LOW
- **Recurrence**: YES (seen in runs 4f5f5de0 and a1b2c3d4/feedback-run-2 -- all 5 phases)
- **Description**: Agents across all 5 phases logged zero inter-agent communications. Architecture (outbox conflict not self-detected), Detailed Design (0 comms, 5 agents), Implementation (0 comms, shared go.mod), Testing (1 comm total from reviewer), Frontend (0 comms). This is the most systemic issue in the pipeline.
- **Rationale**: Without communication, agents cannot detect cross-agent conflicts (outbox schema inconsistency), coordinate shared resources (go.mod, pkg/), or resolve assumptions (infra-architect pending response). This pattern appeared in every phase across 2 runs.
- **Implementation**: Append to all agent prompts. Patch file: `.feedback/learning/evolution/prompt-patches/all-agents-comms-patch.md`

## IMP-002: Mandatory Decision Logging Minimum
- **Category**: prompt-patch
- **Target**: All Wave 2+ design/implementation agents
- **Impact**: HIGH | **Confidence**: HIGH | **Risk**: LOW
- **Recurrence**: YES (Detailed Design: 0 decisions from 5 agents; Frontend: 0 decisions from Wave 2-3 agents)
- **Description**: Design agents in Detailed Design and Frontend phases logged zero decisions despite making significant design choices. Decision logging mandate in CLAUDE.md is systematically ignored by non-lead agents.
- **Rationale**: Without decision logs, the feedback loop cannot trace design rationale. The GDPR erasure gap in Detailed Design was dropped silently because no decision captured its deferral.
- **Implementation**: Append to agent prompts. Patch file: `.feedback/learning/evolution/prompt-patches/all-agents-decisions-patch.md`

## IMP-003: Infrastructure-Architect Security Posture Checklist
- **Category**: prompt-patch
- **Target**: infrastructure-architect
- **Impact**: HIGH | **Confidence**: HIGH | **Risk**: LOW
- **Recurrence**: YES (3rd consecutive run with lowest design-agent score: 0.65, 0.85, 0.75)
- **Description**: Infrastructure-architect consistently scores below peers, driven by missing security documentation: TLS config per environment, session TTL, key management. Previous operational readiness patch addressed DR/deployment but not security posture.
- **Rationale**: The operational readiness patch from run 1 improved cost optimization (prototype profile worked) but did not address the security dimension. Three HIGH findings in run 2 (TLS gap, session TTL, AES key management) show this is a separate gap.
- **Implementation**: Patch file: `.feedback/learning/evolution/prompt-patches/infrastructure-architect-security-patch.md`

## IMP-004: Defect-Analyzer Go Package Scope Awareness
- **Category**: prompt-patch
- **Target**: defect-analyzer
- **Impact**: MEDIUM | **Confidence**: HIGH | **Risk**: LOW
- **Recurrence**: FIRST_SEEN (but severity was CRITICAL false-positive requiring lead intervention)
- **Description**: defect-analyzer classified cross-package function declarations as duplicates within the same package (DEF-001). The agent does not distinguish between same-directory different-package vs same-package declarations.
- **Rationale**: A CRITICAL false-positive wastes lead triage time and creates noise in defect metrics. The fix is precise: verify package path before classifying duplicates.
- **Implementation**: Patch file: `.feedback/learning/evolution/prompt-patches/defect-analyzer-patch.md`

## IMP-005: Sleep Pattern Check Guardrail
- **Category**: guardrail
- **Target**: Testing phase
- **Impact**: MEDIUM | **Confidence**: HIGH | **Risk**: LOW
- **Recurrence**: FIRST_SEEN (but flagged by 2 independent agents: SDET and testing-retro)
- **Description**: time.Sleep(2s) and time.Sleep(5s) in jetstream_integration_test.go are HIGH flakiness risk under CI load. Automated guardrail to grep test files for time.Sleep patterns.
- **Rationale**: SDET review independently flagged the same pattern. Automated check prevents recurrence.
- **Implementation**: Guardrail spec: `.feedback/learning/evolution/guardrail-candidates/sleep-pattern-check.json`

---

## Medium-Confidence Improvements (requires review)

| # | Category | Target | Description | Source Evidence | Expected Impact |
|---|----------|--------|-------------|----------------|-----------------|
| IMP-006 | prompt-patch | database-architect | Read pattern-advisor output before schema finalization | Arch-retro: outbox conflict 2nd run | Eliminates cross-agent schema inconsistency |
| IMP-007 | prompt-patch | deployment-generator | Mandatory failure escalation on zero outputs | Impl-retro: silent 0-output failure | Prevents degraded agents passing silently |
| IMP-008 | prompt-patch | integration-test-agent | TestMain shared testcontainer pattern | Testing-retro: per-function containers | 90% reduction in container starts |
| IMP-009 | skill | environment-prerequisites-check | Runtime availability verification | 4 phases with missing runtimes | Prevents cascading guardrail skips |
| IMP-010 | skill | observability-test-patterns | OTel trace/metric test patterns | Testing-retro: no observability tests | Closes SOC2 audit trail gap |
| IMP-011 | process | cmd/main.go as Wave 1 deliverable | Implementation: cmd/ entry points | Impl+Testing retros: missing cmd/ | Unblocks E2E testing |
| IMP-012 | process | Environment prerequisites gate | Phase lead verifies runtime at start | All phases: tool gaps | Prevents 100% guardrail skip rates |

## IMP-006: Database-Architect Cross-Wave Output Reading
- **Category**: prompt-patch
- **Target**: database-architect
- **Impact**: MEDIUM | **Confidence**: MEDIUM | **Risk**: LOW
- **Recurrence**: YES (outbox schema conflict in 2 consecutive runs)
- **Description**: database-architect included outbox_events in identity/notification schemas despite pattern-advisor scoping outbox to tenant-service only. Second occurrence.
- **Rationale**: The conflict was caught by tech-lead reviewer, not by the agents themselves. Adding a read-before-finalize step would catch this in-wave.
- **Implementation**: Patch file: `.feedback/learning/evolution/prompt-patches/database-architect-patch.md`

## IMP-007: Deployment-Generator Failure Escalation
- **Category**: prompt-patch
- **Target**: deployment-generator
- **Impact**: HIGH | **Confidence**: MEDIUM | **Risk**: LOW
- **Recurrence**: FIRST_SEEN (but impact was CRITICAL: 0 outputs, no K8s manifests, no retry)
- **Description**: deployment-generator completed with status "degraded", 0 output files, quality score 0.35, and no failure event logged. No escalation to lead. No retry triggered.
- **Rationale**: Silent failure of a critical infrastructure agent means no Kubernetes manifests exist. The agent must escalate when it cannot produce outputs.
- **Implementation**: Patch file: `.feedback/learning/evolution/prompt-patches/deployment-generator-patch.md`

## IMP-008: Integration-Test-Agent Shared Testcontainer
- **Category**: prompt-patch
- **Target**: integration-test-agent
- **Impact**: MEDIUM | **Confidence**: MEDIUM | **Risk**: MEDIUM
- **Recurrence**: FIRST_SEEN (flagged by SDET review as MEDIUM priority)
- **Description**: Each integration test function starts its own PostgreSQL testcontainer. 33+ container starts. TestMain-based shared container per package with per-test database isolation achieves equivalent isolation at 90% lower cost.
- **Rationale**: SDET flagged this independently. Pattern is well-established in Go testing.
- **Implementation**: Patch file: `.feedback/learning/evolution/prompt-patches/integration-test-agent-patch.md`

## IMP-009: Environment Prerequisites Check Skill
- **Category**: skill
- **Target**: All phase leads
- **Impact**: HIGH | **Confidence**: MEDIUM | **Risk**: LOW
- **Recurrence**: YES (Go missing in impl+testing, Node.js missing in frontend, gcc missing in impl -- 4 phases)
- **Description**: Missing runtimes (Go, Node.js, gcc) caused cascading guardrail failures across 4 phases. 11 frontend guardrails skipped (100%), fuzz/flaky guardrails failed in testing, race detector deferred in implementation.
- **Rationale**: The pattern of "missing tool causes guardrail skip which causes zero quality signal" appeared in every non-architecture phase.
- **Implementation**: Skill spec: `.feedback/learning/evolution/skill-candidates/environment-prerequisites-check.json`

## IMP-010: Observability Test Patterns Skill
- **Category**: skill
- **Target**: testing-lead, testing agents
- **Impact**: HIGH | **Confidence**: MEDIUM | **Risk**: LOW
- **Recurrence**: FIRST_SEEN (but SOC2 compliance requirement makes it high-impact)
- **Description**: No agent was assigned observability tests. OTel trace propagation with tenant_id is a SOC2 audit trail requirement. Guardrail flagged the gap but no skill exists to guide test writing.
- **Rationale**: Observability testing requires domain-specific knowledge (OTel SDK, trace context propagation, metric registries). A skill would enable testing agents to produce these tests.
- **Implementation**: Skill spec: `.feedback/learning/evolution/skill-candidates/observability-test-patterns.json`

## IMP-011: cmd/main.go as Wave 1 Deliverable
- **Category**: process
- **Target**: implementation-lead, sdk-implementor
- **Impact**: HIGH | **Confidence**: MEDIUM | **Risk**: LOW
- **Recurrence**: YES (flagged in implementation, confirmed blocking in testing E2E)
- **Description**: Missing cmd/{service}/main.go entry points block E2E test execution. E2E tests are written but cannot run without startable services.
- **Current state**: cmd/ wiring deferred or not assigned
- **Proposed state**: sdk-implementor or a dedicated agent produces cmd/main.go stubs per service in Wave 1 with basic NATS/DB wiring
- **Justification**: Both implementation and testing retrospectives identify this as a cross-phase blocker.

## IMP-012: Environment Prerequisites Gate
- **Category**: process
- **Target**: All phase leads
- **Impact**: HIGH | **Confidence**: MEDIUM | **Risk**: LOW
- **Recurrence**: YES (4 consecutive phases with missing runtimes)
- **Description**: Phase leads should verify runtime availability (Go, Node.js, gcc, golangci-lint) at phase start and log blockers with scope impact estimates.
- **Current state**: Tools assumed present; guardrails fail silently or get skipped
- **Proposed state**: Phase lead runs environment check script; if tools missing, logs blocker with estimated scope impact before proceeding
- **Justification**: 11 frontend guardrails skipped, fuzz/flaky tests failed, race detector deferred -- all due to missing tools.

---

## Low-Confidence Improvements (proposals only)

| # | Category | Target | Description | Source Evidence | Expected Impact |
|---|----------|--------|-------------|----------------|-----------------|
| IMP-013 | process | detailed-design-lead | Add Wave 3 review agents | DD-retro: no reviewers | Independent quality gate |
| IMP-014 | guardrail | adapter-completeness-check | Verify adapter files have function signatures | Impl-retro: skeleton adapters | Catches false completeness |
| IMP-015 | skill | cmd-entry-point-generator | Skill for generating cmd/main.go | Impl+Testing retros | Enables E2E execution |
| IMP-016 | process | Placeholder deliverable gate | Leads verify non-placeholder content | FE-retro: Hindi/DuckDB/WS skeletons | Prevents false completion signals |
| IMP-017 | threshold | Metrics downstream_impact default | Change from 0.5 to measured value | DD-retro: all agents scored 0.83 | More accurate quality differentiation |
| IMP-018 | prompt-patch | architecture-lead | Resolve reviewer questions before phase close | Arch-retro: 5 CTO questions deferred | Prevents cascading unknowns |

## IMP-013: Detailed Design Review Wave
- **Category**: process
- **Target**: detailed-design-lead
- **Impact**: MEDIUM | **Confidence**: LOW | **Risk**: MEDIUM
- **Recurrence**: FIRST_SEEN
- **Description**: Architecture had 5 simulated reviewers; Detailed Design had zero. GDPR erasure gap was only discovered in implementation.
- **Current state**: No reviewer agents in Detailed Design
- **Proposed state**: Add simulated-tech-lead and simulated-senior-engineer as Wave 3 reviewers
- **Justification**: Design gaps only surfaced during implementation reviews, which is more expensive to fix.

## IMP-014: Adapter Completeness Check
- **Category**: guardrail
- **Target**: Implementation phase
- **Impact**: MEDIUM | **Confidence**: LOW | **Risk**: LOW
- **Recurrence**: FIRST_SEEN
- **Description**: Adapter directories contain only migration files, no Go implementations. compile-check passes because empty adapters compile. Integration tests fell back to raw SQL.
- **Check logic**: Verify adapter directories contain .go files with function signatures (not just migration .sql files)
- **Implementation**: Guardrail spec: `.feedback/learning/evolution/guardrail-candidates/adapter-completeness-check.json`

## IMP-015: cmd Entry Point Generator Skill
- **Category**: skill
- **Target**: sdk-implementor or dedicated agent
- **Impact**: MEDIUM | **Confidence**: LOW | **Risk**: LOW
- **Recurrence**: YES (impl + testing)
- **Description**: Skill to generate standard cmd/main.go entry points with NATS connection, DB pool, OTel setup, and graceful shutdown.
- **Implementation**: Skill spec: `.feedback/learning/evolution/skill-candidates/cmd-entry-point-generator.json`

## IMP-016: Placeholder Deliverable Gate
- **Category**: process
- **Target**: All phase leads
- **Impact**: MEDIUM | **Confidence**: LOW | **Risk**: MEDIUM
- **Recurrence**: FIRST_SEEN (but pattern across multiple artifacts: Hindi i18n, DuckDB, WebSocket, adapter skeletons)
- **Description**: "Created but not implemented" outputs logged as complete.
- **Current state**: Phase leads accept skeleton/placeholder outputs as complete
- **Proposed state**: Phase leads verify key deliverables contain non-placeholder implementation before marking complete
- **Justification**: Frontend retro: DuckDB skeleton, WebSocket skeleton, Hindi placeholders all marked complete. Implementation retro: adapter skeletons marked complete.

## IMP-017: Metrics downstream_impact Default
- **Category**: threshold
- **Target**: metrics-collector
- **Impact**: LOW | **Confidence**: LOW | **Risk**: LOW
- **Recurrence**: FIRST_SEEN
- **Current value**: 0.5 (default for all agents)
- **Proposed value**: Measured based on downstream phase findings attributable to agent outputs
- **Data justification**: All 5 Detailed Design agents scored exactly 0.83 with identical downstream_impact=0.5. This prevents quality differentiation.

## IMP-018: Architecture-Lead Question Resolution Gate
- **Category**: prompt-patch
- **Target**: architecture-lead
- **Impact**: MEDIUM | **Confidence**: LOW | **Risk**: LOW
- **Recurrence**: YES (5 CTO questions deferred in run 1; 1 unresolved assumption in run 2)
- **Description**: After Wave 3 reviews, resolve or explicitly defer each reviewer open question with owner assigned before marking phase complete.
- **Note**: Previous plan proposed this (Patch 6) but it was marked "NOT ADDRESSED". Escalating priority for run 3.
- **Implementation**: Patch file: `.feedback/learning/evolution/prompt-patches/architecture-lead-patch.md`

---

## Communication & Failure Pattern Analysis

### Communication Gaps
| Agent Group | Phase | Unresolved Assumptions | Logged Comms | Suggested Fix |
|------------|-------|----------------------|--------------|---------------|
| All Wave 2 design agents | Detailed Design | 0 | 0 | IMP-001: mandatory comm logging |
| All code-generators | Implementation | 0 | 0 | IMP-001: mandatory comm logging |
| All testing agents | Testing | 1 (E2E-003 token_hash) | 1 (sdet-lead only) | IMP-001 |
| All frontend Wave 2-3 | Frontend | 0 | 0 | IMP-001 |
| infrastructure-architect | Architecture | 1 (NATS naming pending) | 2 sent, 0 responses | IMP-001 + IMP-018 |

### Failure Recovery Gaps
| Agent | Failure Type | Recovery Method | Occurrences | Suggested Fix |
|-------|-------------|-----------------|-------------|---------------|
| deployment-generator | silent-failure | none (0 outputs accepted) | 1 | IMP-007: mandatory escalation |
| performance-test-agent | go-version-incompat | cross-agent fix (SEC-T-004) | 1 | Worked correctly |
| guardrail-validator | env-limitation | false-positive classification | 2 | IMP-012: env prerequisites gate |

### Agents with Notable Quality Issues
| Agent | Phase | Score | Issue | Suggested Fix |
|-------|-------|-------|-------|---------------|
| deployment-generator | Implementation | 0.35 | 0 output files, silent failure | IMP-007 |
| infrastructure-architect | Architecture | 0.75 | 3 HIGH security findings (3rd run) | IMP-003 |
| test-data-agent | Testing | 0.75 | 2 retries required | Monitor in run 3 |
| api-hook-generator | Frontend | 0.78 | Secret-scan guardrail FAIL | IMP in FE-retro (low priority) |

---

## Recurring Improvements (not addressed from previous run)
| # | Original Run | Category | Description | Status |
|---|-------------|----------|-------------|--------|
| 1 | 4f5f5de0 | prompt-patch | architecture-lead ASSUMPTION resolution checkpoint | NOT ADDRESSED -- re-proposed as IMP-018, priority elevated |
| 2 | 4f5f5de0 | process | Synthesis parallelization | NOT RETESTED -- original concern may be resolved by faster run times |
| 3 | 4f5f5de0 | guardrail | assumption-tracker.sh | NOT IMPLEMENTED -- still relevant, deprioritized behind systemic issues |

---

## Evolution Artifacts Written
- `.feedback/learning/evolution/prompt-patches/all-agents-comms-patch.md` -- IMP-001: Mandatory inter-agent communication
- `.feedback/learning/evolution/prompt-patches/all-agents-decisions-patch.md` -- IMP-002: Mandatory decision logging
- `.feedback/learning/evolution/prompt-patches/infrastructure-architect-security-patch.md` -- IMP-003: Security posture checklist
- `.feedback/learning/evolution/prompt-patches/defect-analyzer-patch.md` -- IMP-004: Go package scope awareness
- `.feedback/learning/evolution/prompt-patches/database-architect-patch.md` -- IMP-006: Cross-wave output reading
- `.feedback/learning/evolution/prompt-patches/deployment-generator-patch.md` -- IMP-007: Failure escalation
- `.feedback/learning/evolution/prompt-patches/integration-test-agent-patch.md` -- IMP-008: Shared testcontainer
- `.feedback/learning/evolution/prompt-patches/architecture-lead-patch.md` -- IMP-018: Question resolution gate
- `.feedback/learning/evolution/skill-candidates/environment-prerequisites-check.json` -- IMP-009
- `.feedback/learning/evolution/skill-candidates/observability-test-patterns.json` -- IMP-010
- `.feedback/learning/evolution/skill-candidates/cmd-entry-point-generator.json` -- IMP-015
- `.feedback/learning/evolution/guardrail-candidates/sleep-pattern-check.json` -- IMP-005
- `.feedback/learning/evolution/guardrail-candidates/adapter-completeness-check.json` -- IMP-014
