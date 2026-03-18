---
name: run-implementation
description: Launch the full Software Implementation agent fleet with spec-driven TDD. Reads detailed designs and user stories, plans work at the story level, and produces compilable, test-verified Go source code using story-level test-driven development.
---

Execute the Software Implementation phase for the platform using **spec-driven development**.

## Prerequisites
Verify that `docs/detailed-design/DETAILED-DESIGN.md` exists and the detailed design phase is complete.
Verify that `docs/requirements/platform-foundation/breakdown.md` exists with user stories.

## Execution Plan
1. Read ALL detailed design outputs from `docs/detailed-design/`
2. Read ALL architecture outputs from `docs/architecture/` for reference
3. Read ALL user stories from `docs/requirements/platform-foundation/`
4. Create agent team `implementation`
5. Execute in waves:

**Wave 0 (Planning — parallel):**
- implementation-planner: Build **story** dependency graph, story-to-service map, story batches, cross-service contracts, service scaffold scope, feature tracking
- test-planner: Create per-**story** TDD test contracts from acceptance criteria, per-feature test contracts for feature-guardian

**Wave 1 (Parallel — foundations):**
- sdk-implementor: Implement internal SDK libraries in `src/pkg/`
- migration-generator: Generate golang-migrate SQL files from detailed schemas
- build-config-generator: Generate Dockerfiles, Makefiles, CI config, lint config, go.mod
- deployment-generator: Generate docker-compose.yml, NATS seed scripts, migration runner

**Wave 1.5 (SDK Verification Gate):**
- implementation-lead runs: `cd src && go test ./pkg/... -v -count=1 -race`
- Verify `src/go.sum` exists

**Wave 2A (Service Scaffolds — parallel across services):**
For each service:
  code-generator (SCAFFOLD): Types, interfaces, constructors for ALL stories → compiles, no business logic

**Wave 2B (Story-by-Story TDD — ordered by dependency, parallel within batches):**
For each story batch (from story-batches.json):
  For each story in batch (parallel):
    1. story-spec-extractor: Extract implementation spec from user story
    2. test-spec-generator (RED): Failing tests from story AC + test scenarios
    3. code-generator (GREEN): Implement ONLY this story's behavior — minimum code to pass
    4. implementation-lead (VERIFY): `go test` — story tests + regression check
    5. If FAIL → code-generator fixes (max 2 retries). If still fails → flag story BLOCKED, continue.

  At feature boundaries (all stories in a feature complete):
    feature-guardian: Validate cross-story behavior, entity lifecycle, event chains

  After all batches:
    Service completeness check: verify no stubs remain, all stories implemented

**Wave 3 (Parallel — quality):**
- code-reviewer: Review ALL generated code for conformance and quality
- refactoring-agent: Identify and execute refactorings based on review findings
- documentation-agent: Generate godoc, READMEs, runbooks, CHANGELOG

**Wave 4 (Automated — all guardrails in parallel):**
- Run `scripts/guardrails/implementation/` including `story-coverage-check.sh`
- Gates: compilation, lint, tests, coverage, security, secrets, licenses, migrations, story traceability

**Wave 5 (Parallel — human reviews):**
- simulated-senior-engineer: Go idioms, buildability, complexity review
- simulated-security-reviewer: OWASP Top 10, tenant isolation, secrets review
- simulated-qa-engineer: Test quality, coverage, edge cases review
- simulated-devops-reviewer: Dockerfile, CI, deployment readiness review

**Wave 6 (Resolution):**
- implementation-lead: Resolve guardrail failures and review blockers (max 2 iterations)
- Re-run guardrails after fixes
- Synthesize final `docs/implementation/IMPLEMENTATION-REPORT.md`
- If blocked_stories is non-empty → report marked NOT READY FOR SIGN-OFF

6. Guardrails MUST pass before the phase is marked complete
7. Shutdown all teammates

## Spec-Driven TDD Rules
- The unit of implementation is a **user story**, NOT a service
- implementation-planner produces story-level dependency graph (from breakdown.md)
- test-planner produces per-story test contracts (from acceptance criteria)
- story-spec-extractor reads each story file and extracts implementation spec
- test-spec-generator writes tests for ONE story at a time with `// [traces-to: <story-id>]`
- code-generator implements ONE story at a time — minimum code to pass that story's tests
- feature-guardian validates feature coherence when all stories in a feature pass
- Cross-service stories require contracts defined BEFORE implementation
- Every file must trace to a story ID — enforced by story-coverage-check guardrail
- Blocked stories are flagged but do NOT halt the phase
- Blocked stories block the final report sign-off

## Rules
- Follow ALL rules in CLAUDE.md (Architecture, Detailed Design, AND Implementation sections)
- Follow IMPLEMENTATION-PHASE.md for phase-specific rules
- Every agent logs decisions to `docs/implementation/decisions/decision-log.jsonl`
- Every agent writes context summary to `docs/implementation/context/`
- Every agent follows the startup/completion/failure protocols
- SDK packages must compile AND pass tests before services are scaffolded
- Code must pass `go build`, `go test -race`, and `golangci-lint run`
- Guardrails must PASS before the phase is considered complete
- Maximum 2 iteration rounds for fix cycles
