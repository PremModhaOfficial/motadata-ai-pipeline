---
name: run-implementation
description: Launch the full Software Implementation agent fleet. Reads detailed designs and produces compilable, tested Go source code.
---

Execute the Software Implementation phase for the platform.

## Prerequisites
Verify that `docs/detailed-design/DETAILED-DESIGN.md` exists and the detailed design phase is complete.

## Execution Plan
1. Read ALL detailed design outputs from `docs/detailed-design/`
2. Read ALL architecture outputs from `docs/architecture/` for reference
3. Create agent team `implementation`
4. Execute in waves:

**Wave 1 (Parallel — foundations):**
- sdk-implementor: Implement internal SDK libraries in `src/pkg/` (errors → tenant → observability → auth → middleware → nats)
- migration-generator: Generate golang-migrate SQL files from detailed schemas
- build-config-generator: Generate Dockerfiles, Makefiles, CI config, lint config, go.mod

**Wave 2 (Per service — code then tests):**
- code-generator: Generate domain models, services, adapters, handlers per service
- test-generator: Generate unit + integration tests per service (follows code-generator)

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

5. Guardrails MUST pass before the phase is marked complete
6. Shutdown all teammates

## Rules
- Follow ALL rules in CLAUDE.md (Architecture, Detailed Design, AND Implementation sections)
- Every agent logs decisions to `docs/implementation/decisions/decision-log.jsonl`
- Every agent writes context summary to `docs/implementation/context/`
- Every agent follows the startup/completion/failure protocols
- SDK packages must compile before services are generated
- Code must pass `go build`, `go test -race`, and `golangci-lint run`
- Guardrails must PASS before the phase is considered complete
- Maximum 2 iteration rounds for fix cycles
