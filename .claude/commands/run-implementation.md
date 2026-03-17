---
name: run-implementation
description: Launch the full Software Implementation agent fleet with TDD. Reads detailed designs, plans work, and produces compilable, test-verified Go source code using test-driven development.
---

Execute the Software Implementation phase for the platform.

## Prerequisites
Verify that `docs/detailed-design/DETAILED-DESIGN.md` exists and the detailed design phase is complete.

## Execution Plan
1. Read ALL detailed design outputs from `docs/detailed-design/`
2. Read ALL architecture outputs from `docs/architecture/` for reference
3. Create agent team `implementation`
4. Execute in waves:

**Wave 0 (Planning — parallel):**
- implementation-planner: Build dependency graph, parallel groups, per-service task decomposition
- test-planner: Create master test plan, per-service TDD test contracts in `docs/implementation/test-plan/per-service/`

**Wave 1 (Parallel — foundations):**
- sdk-implementor: Implement internal SDK libraries in `src/pkg/` (errors → tenant → observability → auth → middleware → nats)
- migration-generator: Generate golang-migrate SQL files from detailed schemas
- build-config-generator: Generate Dockerfiles, Makefiles, CI config, lint config, go.mod
- deployment-generator: Generate docker-compose.yml, NATS seed scripts, migration runner

**Wave 1.5 (SDK Verification Gate):**
- implementation-lead runs: `cd src && go test ./pkg/... -v -count=1 -race`
- Verify `src/go.sum` exists

**Wave 2 (Per-Service TDD — parallel across dependency groups):**
For each service (grouped by dependency from implementation-planner):
  A. code-generator (SKELETON): Interfaces, types, stubs — compiles but does nothing
  B. test-spec-generator (RED): Failing tests against skeleton — defines expected behavior
  C. code-generator (GREEN): Real implementations — makes tests pass
  D. implementation-lead (VERIFY): `go test ./services/<svc>/... -v -count=1 -race`
  E. If FAIL → code-generator fixes (max 2 retries). If still fails → flag service BLOCKED, continue.

**Wave 3 (Parallel — quality):**
- code-reviewer: Review ALL generated code for conformance and quality
- refactoring-agent: Identify and execute refactorings based on review findings
- documentation-agent: Generate godoc, READMEs, runbooks, CHANGELOG

**Wave 4 (Automated — all guardrails in parallel):**
- Run `scripts/guardrails/implementation/impl-guardrail-runner.sh`
- Gates: compilation, lint, tests, coverage, security, secrets, licenses, migrations

**Wave 5 (Parallel — human reviews):**
- simulated-senior-engineer: Go idioms, buildability, complexity review
- simulated-security-reviewer: OWASP Top 10, tenant isolation, secrets review
- simulated-qa-engineer: Test quality, coverage, edge cases review
- simulated-devops-reviewer: Dockerfile, CI, deployment readiness review

**Wave 6 (Resolution):**
- implementation-lead: Resolve guardrail failures and review blockers (max 2 iterations)
- Re-run guardrails after fixes
- Synthesize final `docs/implementation/IMPLEMENTATION-REPORT.md`
- If blocked_services is non-empty → report marked NOT READY FOR SIGN-OFF

5. Guardrails MUST pass before the phase is marked complete
6. Shutdown all teammates

## TDD Rules
- test-planner MUST complete before Wave 2 starts (test contracts are required)
- code-generator operates in TWO modes: SKELETON (Wave 2A) and IMPLEMENTATION (Wave 2C)
- test-spec-generator writes tests that COMPILE but FAIL (RED state)
- code-generator must NOT modify test-spec-generator's test files
- Blocked services are flagged but do NOT halt the phase — other services continue
- Blocked services block the final report sign-off

## Rules
- Follow ALL rules in CLAUDE.md (Architecture, Detailed Design, AND Implementation sections)
- Every agent logs decisions to `docs/implementation/decisions/decision-log.jsonl`
- Every agent writes context summary to `docs/implementation/context/`
- Every agent follows the startup/completion/failure protocols
- SDK packages must compile AND pass tests before services are generated
- Code must pass `go build`, `go test -race`, and `golangci-lint run`
- Guardrails must PASS before the phase is considered complete
- Maximum 2 iteration rounds for fix cycles
