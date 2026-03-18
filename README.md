# Motadata AI Pipeline — Multi-Agent Software Factory

A fully automated, multi-agent software development pipeline that takes **requirements** (PRD, epics, features, user stories) and produces **compilable, tested, deployed code** across 7 phases. Built with **83 specialized AI agents**, **65 reusable skills**, and **6 orchestration commands**.

```
 Requirements ──> Architecture ──> Design ──> Implementation ──> Testing ──> Deployment
    (PRD)          (6 agents)    (12 agents)   (14 agents)     (16 agents)    (docker)
                                                    |
                                              Frontend Dev ──────────────────────┘
                                               (18 agents)         (parallel)
                                                    |
                                              Feedback & Self-Learning ──────────┘
                                                  (6 agents)
```

## What It Builds

A **multi-tenant SaaS platform** with:

| Layer | Technology |
|-------|-----------|
| Backend | Go 1.26 microservices (hexagonal architecture) |
| Messaging | NATS JetStream (sole inter-service transport — no HTTP/gRPC between services) |
| Database | PostgreSQL 16 (database-per-tenant isolation) |
| Auth | AWS Cognito (JWT) + OPA (RBAC/ABAC) |
| Frontend | React 18 + TypeScript + Vite + DuckDB WASM |
| Observability | OpenTelemetry -> Prometheus + Jaeger + Loki + Grafana |
| Infrastructure | AWS EKS + ArgoCD |

## Quick Start

```bash
# Prerequisites: Claude Code CLI (Opus model), Go 1.26, Node.js 18+, Docker

# Run the full pipeline phase by phase:
/run-architecture         # Phase 1: System architecture
/run-detailed-design      # Phase 2: Implementation-ready designs
/run-implementation       # Phase 3: Spec-driven TDD (story-by-story)
/run-testing              # Phase 4: Cross-cutting test suites
/run-frontend             # Phase 5: React frontend (can run parallel with 2-4)
/run-feedback             # Phase 6: Self-learning improvements
/run-deployment           # Phase 7: Build and deploy with docker-compose
```

---

## Pipeline Architecture

### Full Pipeline Flow

```
docs/requirements/
  PRD.md
  breakdown.md ───────────────────────────────────────────┐
  epics/                                                   |
    EP-FND-01/                                             |
      features/                                            |
        FE-FND-01.1/                                       |
          stories/                                         |
            US-FND-01.1.01.md  <── 60+ user stories        |
            US-FND-01.1.02.md                              |
            ...                                            |
                                                           v
+================================================================+
|                   PHASE 1: ARCHITECTURE                         |
|                   /run-architecture                              |
|                                                                  |
|  Wave 1: system-decomposer (bounded contexts, service map)      |
|  Wave 2: api-designer, database-architect,                       |
|           infrastructure-architect, pattern-advisor   (parallel)  |
|  Wave 3: simulated-cto, simulated-security-architect,            |
|           simulated-sre, simulated-tech-lead,                    |
|           simulated-product-owner                     (reviews)   |
|  Wave 4: architecture-lead synthesizes ARCHITECTURE.md           |
|                                                                  |
|  Output: docs/architecture/ARCHITECTURE.md                       |
|          AsyncAPI specs, OpenAPI specs, service map               |
+================================================================+
                            |
                +-----------+-----------+
                |                       |
                v                       v
+============================+  +============================+
| PHASE 2: DETAILED DESIGN   |  | PHASE 5: FRONTEND DEV      |
| /run-detailed-design        |  | /run-frontend               |
|                              |  |                              |
| component-designer           |  | ui-architect                 |
| interface-designer           |  | api-hook-generator           |
| data-model-designer          |  | state-architect              |
| algorithm-designer           |  | component-generator          |
| concurrency-designer         |  | page-generator               |
| sdk-designer                 |  | form-generator               |
| coding-guidelines-generator  |  | frontend-test-generator      |
| + guardrails + reviews       |  | + a11y-auditor + reviews     |
|                              |  |                              |
| Output: DETAILED-DESIGN.md  |  | Output: src/frontend/        |
+============================+  +============================+
                |                       |
                v                       |
+============================+         |
| PHASE 3: IMPLEMENTATION     |         |
| /run-implementation          |         |
|                              |         |
| ** SPEC-DRIVEN DEVELOPMENT **|         |
| (see detailed flow below)    |         |
|                              |         |
| story-spec-extractor         |         |
| test-spec-generator          |         |
| code-generator               |         |
| feature-guardian              |         |
|                              |         |
| Output: src/pkg/             |         |
|         src/services/        |         |
+============================+         |
                |                       |
                v                       |
+============================+         |
| PHASE 4: TESTING             |         |
| /run-testing                  |         |
|                              |         |
| unit-test-agent              |         |
| integration-test-agent       |         |
| contract-test-agent          |         |
| e2e-test-agent               |         |
| performance-test-agent       |         |
| security-test-agent          |         |
| mutation-test-agent          |         |
| observability-test-agent     |         |
|                              |         |
| Output: TESTING-REPORT.md   |         |
+============================+         |
                |                       |
                +-----------+-----------+
                            |
                            v
+================================================================+
|                PHASE 6: FEEDBACK & SELF-LEARNING                |
|                /run-feedback                                      |
|                                                                  |
|  metrics-collector -> quality scores per agent                   |
|  phase-retrospector -> pattern analysis                          |
|  root-cause-tracer -> defect origin tracing                      |
|  improvement-planner -> categorized improvements                 |
|  learning-engine -> applies safe improvements to agents          |
|  baseline-manager -> updates quality baselines                   |
|                                                                  |
|  Output: .feedback/ (telemetry, baselines, evolution reports)    |
+================================================================+
                            |
                            v
+================================================================+
|                   PHASE 7: DEPLOYMENT                           |
|                   /run-deployment                                |
|                                                                  |
|  Docker multi-stage builds for all services                      |
|  docker-compose up (backend + frontend + observability)          |
|  Health check verification                                       |
|                                                                  |
|  Output: Running system on localhost                              |
+================================================================+
```

---

## Spec-Driven Development (Phase 3 Detail)

The implementation phase uses **spec-driven development** — each **user story** is the unit of implementation, not a service. This produces small, traceable, incrementally verified code.

### Why Story-Level (Not Service-Level)

| Aspect | Old: Service-Level | New: Story-Level |
|--------|-------------------|-----------------|
| Task size | "Implement identity-service" (30+ files) | "Implement US-FND-01.1.01" (2-5 files) |
| Traceability | None to requirements | `// [traces-to: US-FND-01.1.01]` in every file |
| Test source | Detailed design docs | User story acceptance criteria + test scenarios |
| Verification | "Does the service work?" | "Does this story's AC pass?" |
| Risk | All-or-nothing per service | Incremental, story-by-story |

### Implementation Phase Wave Model

```
+================================================================+
|                     WAVE 0: PLANNING                            |
|                                                                  |
|  implementation-planner             test-planner                 |
|  - reads ALL 60+ user stories       - reads ALL story AC          |
|  - maps stories -> services          - maps AC -> test scenarios  |
|  - computes dependency graph         - creates per-story contracts|
|  - identifies cross-service stories  - creates per-feature checks |
|  - defines service scaffold scope                                 |
|                                                                  |
|  Outputs:                            Outputs:                     |
|   story-service-map.json             per-story/<id>.md            |
|   story-batches.json                 per-feature/<id>.md          |
|   cross-service-contracts.json       traceability-matrix.md       |
|   service-scaffolds.json                                          |
|   feature-tracking.json                                           |
+================================================================+
                            |
                            v
+================================================================+
|                   WAVE 1: FOUNDATIONS                            |
|                   (parallel)                                     |
|                                                                  |
|  sdk-implementor         migration-generator                     |
|  src/pkg/errors          SQL migration files                     |
|  src/pkg/nats                                                    |
|  src/pkg/auth            build-config-generator                  |
|  src/pkg/tenant          go.mod, Dockerfile, Makefile            |
|  src/pkg/observability                                           |
|                          deployment-generator                    |
|                          docker-compose.yml, NATS seeds          |
+================================================================+
                            |
                            v
+================================================================+
|              WAVE 1.5: SDK VERIFICATION GATE                    |
|                                                                  |
|  go test ./pkg/... -v -count=1 -race   (MUST PASS)             |
|  verify go.sum exists                                            |
+================================================================+
                            |
                            v
+================================================================+
|            WAVE 2A: SERVICE SCAFFOLDS                           |
|            (parallel across services)                            |
|                                                                  |
|  For each service:                                               |
|    code-generator (SCAFFOLD mode)                                |
|    - All types/interfaces from ALL stories for this service      |
|    - Method stubs returning errNotImplemented                    |
|    - cmd/main.go with DI wiring                                  |
|    - MUST compile: go build ./services/<svc>/...                 |
|    - NO business logic                                           |
+================================================================+
                            |
                            v
+================================================================+
|         WAVE 2B: STORY-BY-STORY TDD                             |
|         (batches ordered by dependency, parallel within batch)   |
|                                                                  |
|  Batch 1: [US-FND-03.0.01, US-FND-07.1.01, ...]  (bootstrap)  |
|  Batch 2: [US-FND-03.0.02, US-FND-03.1.01, ...]  (depends 1)  |
|  Batch 3: [US-FND-02.1.01, US-FND-04.1.01, ...]  (depends 2)  |
|  ...                                                             |
|                                                                  |
|  For each story in a batch:                                      |
|                                                                  |
|    +------------------------------------------+                  |
|    | 1. SPEC: story-spec-extractor             |                  |
|    |    reads US-FND-XX.X.XX.md                |                  |
|    |    outputs specs/<story-id>.json           |                  |
|    +------------------------------------------+                  |
|                       |                                          |
|                       v                                          |
|    +------------------------------------------+                  |
|    | 2. RED: test-spec-generator               |                  |
|    |    reads story spec + test contract        |                  |
|    |    writes *_test.go                        |                  |
|    |    [traces-to: US-FND-XX.X.XX/TS-01]      |                  |
|    |    tests COMPILE but FAIL                  |                  |
|    +------------------------------------------+                  |
|                       |                                          |
|                       v                                          |
|    +------------------------------------------+                  |
|    | 3. GREEN: code-generator                  |                  |
|    |    reads story spec + failing tests        |                  |
|    |    implements MINIMUM code for THIS story   |                  |
|    |    [traces-to: US-FND-XX.X.XX]             |                  |
|    +------------------------------------------+                  |
|                       |                                          |
|                       v                                          |
|    +------------------------------------------+                  |
|    | 4. VERIFY: go test -race                  |                  |
|    |    story tests pass?                       |                  |
|    |    previous stories still pass? (no regr.) |                  |
|    |    PASS -> next story                      |                  |
|    |    FAIL -> code-generator fix (max 2)      |                  |
|    +------------------------------------------+                  |
|                                                                  |
|  At feature boundaries (all stories in feature done):            |
|                                                                  |
|    +------------------------------------------+                  |
|    | FEATURE GUARDIAN                          |                  |
|    |  - entity lifecycle complete?             |                  |
|    |  - event chains consistent?               |                  |
|    |  - state machine complete?                |                  |
|    |  - validation rules consistent?           |                  |
|    |  - feature integration test passes?       |                  |
|    |  verdict: PASS / NEEDS-FIX / BLOCKED      |                  |
|    +------------------------------------------+                  |
+================================================================+
                            |
                            v
+================================================================+
|         WAVE 3: QUALITY                                         |
|  code-reviewer -> refactoring-agent -> documentation-agent      |
+================================================================+
                            |
                            v
+================================================================+
|         WAVE 4: GUARDRAILS (17 automated checks)               |
|                                                                  |
|  compile-check    lint-check       test-check                    |
|  coverage-check   security-scan    secret-scan                   |
|  license-check    migration-check  docker-build-check            |
|  nats-streams-check  otel-check   story-coverage-check           |
|  import-path-check   gosum-check  migration-collision-check      |
|  no-core-nats-check  stream-per-service-check                    |
+================================================================+
                            |
                            v
+================================================================+
|         WAVE 5: REVIEWS (read-only)                             |
|                                                                  |
|  simulated-senior-engineer      simulated-security-reviewer     |
|  simulated-qa-engineer          simulated-devops-reviewer       |
+================================================================+
                            |
                            v
+================================================================+
|         WAVE 6: RESOLUTION                                      |
|                                                                  |
|  Fix guardrail failures + review blockers (max 2 iterations)    |
|  Write IMPLEMENTATION-REPORT.md                                  |
|  Blocked stories -> report NOT READY FOR SIGN-OFF               |
+================================================================+
```

### Cross-Service Story Handling

Stories touching multiple services (e.g., password reset triggers email) require **contracts defined BEFORE implementation**:

```
US-FND-01.2.04: "Send password reset email"
Touches: identity-service + notification-service

1. cross-service-contracts.json defines:
   subject: tenant.{id}.identity.password.reset_requested
   payload: { user_id, email, reset_token, tenant_id }

2. Single task implements BOTH sides:
   identity-service:      publishes event
   notification-service:  subscribes, sends email

3. Tests verify both publisher and subscriber schemas match
```

### Story Traceability

Every file traces back to requirements:

```go
// Package auth implements authentication handlers.
// [traces-to: US-FND-01.1.01, US-FND-01.1.02]

// TestSignIn_ValidCredentials tests TS-01 from US-FND-01.1.01.
// [traces-to: US-FND-01.1.01/TS-01]
func TestSignIn_ValidCredentials(t *testing.T) { ... }
```

The `story-coverage-check` guardrail verifies every story has specs, implementation, and tests.

---

## Agent Inventory (83 agents)

| Phase | Lead | Specialist Agents | Review Agents | Total |
|-------|------|-------------------|---------------|-------|
| Architecture | architecture-lead | system-decomposer, api-designer, database-architect, infrastructure-architect, pattern-advisor | simulated-cto, simulated-security-architect, simulated-sre, simulated-tech-lead, simulated-product-owner | 11 |
| Detailed Design | detailed-design-lead | component-designer, interface-designer, data-model-designer, algorithm-designer, concurrency-designer, sdk-designer, coding-guidelines-generator, guardrail-validator | simulated-senior-developer, simulated-security-engineer, simulated-dba, simulated-qa-lead | 13 |
| Implementation | implementation-lead | implementation-planner, test-planner, **story-spec-extractor**, sdk-implementor, code-generator, test-spec-generator, **feature-guardian**, migration-generator, build-config-generator, deployment-generator, code-reviewer, refactoring-agent, documentation-agent | simulated-senior-engineer, simulated-security-reviewer, simulated-qa-engineer, simulated-devops-reviewer | 18 |
| Testing | testing-lead | unit-test-agent, integration-test-agent, contract-test-agent, e2e-test-agent, performance-test-agent, security-test-agent, mutation-test-agent, observability-test-agent, test-data-agent, test-generator, defect-analyzer | simulated-qa-manager, simulated-sdet-lead, simulated-performance-engineer, simulated-security-tester, simulated-uat-stakeholder | 17 |
| Frontend | frontend-lead | ui-architect, frontend-scaffolder, theme-generator, api-hook-generator, state-architect, i18n-generator, component-generator, page-generator, form-generator, websocket-handler, frontend-test-generator, frontend-code-reviewer, a11y-auditor, frontend-build-config | simulated-ux-reviewer, simulated-frontend-lead | 17 |
| Feedback | -- | metrics-collector, phase-retrospector, root-cause-tracer, improvement-planner, learning-engine, baseline-manager | -- | 6 |
| **Total** | **5** | **62** | **16** | **83** |

**Bold** = new agents added for spec-driven development.

## Skill Inventory (65 skills)

| Category | Count | Examples |
|----------|-------|---------|
| Architecture | 7 | ddd-decomposition, asyncapi-nats-design, aws-infrastructure-design |
| Detailed Design | 9 | go-hexagonal-architecture, workflow-state-machine-design, otel-instrumentation |
| Implementation | 13 | **spec-driven-development**, tdd-patterns, nats-jetstream-impl, postgres-patterns |
| Testing | 8 | table-driven-tests, testcontainers-setup, k6-load-tests, pact-contracts |
| Frontend | 17 | design-system, react-component-patterns, duckdb-patterns, vitest-rtl-patterns |
| Cross-Cutting | 10 | decision-logging, multi-tenancy-patterns, guardrail-validation |
| Commands | 1 | run-deployment |

**Bold** = new skill added for spec-driven development.

---

## Self-Learning System

Each pipeline run improves the next:

```
Run N completes
  -> metrics-collector scores each agent (0.0 - 1.0)
  -> root-cause-tracer traces defects to origin phase
  -> improvement-planner categorizes fixes
  -> learning-engine applies safe improvements:
       - Appends "Learned Patterns" to agent prompts
       - Creates new skills (high confidence, 2+ run pattern)
       - Creates new guardrails
  -> baseline-manager updates quality baselines
Run N+1 starts with improved agents
```

Safety limits per run: max 10 prompt patches, max 3 new skills, max 2 new guardrails.

---

## Directory Structure

```
motadata-ai-pipeline/
+-- .claude/
|   +-- agents/             83 agent definitions (.md)
|   +-- skills/             65 skill definitions (SKILL.md)
|   +-- commands/           6 pipeline commands (.md)
|
+-- docs/
|   +-- requirements/       User stories (PRD, epics, features, 60+ stories)
|   +-- architecture/       Phase 1 outputs (ARCHITECTURE.md, specs, service map)
|   +-- detailed-design/    Phase 2 outputs (DETAILED-DESIGN.md, per-service designs)
|   +-- implementation/     Phase 3 outputs
|   |   +-- plan/           Story batches, dependency graph, contracts
|   |   +-- specs/          Per-story implementation specs (JSON)
|   |   +-- test-plan/      Per-story + per-feature test contracts
|   |   +-- reviews/        Feature guardian + code review reports
|   +-- testing/            Phase 4 outputs (TESTING-REPORT.md)
|   +-- frontend/           Phase 5 outputs (FRONTEND-REPORT.md)
|
+-- src/
|   +-- pkg/                Shared SDK libraries (Go)
|   +-- services/           Microservice source code (Go)
|   +-- frontend/           React frontend (TypeScript)
|
+-- e2e/                    Playwright E2E tests
+-- lib/                    motadata-react-library (read-only)
+-- scripts/guardrails/     Automated quality gate scripts
+-- phases/                 Phase reference documents
+-- .feedback/              Self-learning data (telemetry, baselines)
+-- docker-compose.yml      Local development stack
+-- Makefile                Build targets
```

---

## Key Design Decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| Implementation unit | **User story** (not service) | Small tasks, full traceability, incremental verification |
| Inter-service transport | NATS JetStream only | Event-driven, decoupled, replay, no HTTP/gRPC between services |
| Multi-tenancy | Database-per-tenant | Hard isolation, SOC2/GDPR compliance |
| TDD approach | Spec-driven (story AC -> tests -> code) | Every line of code traces to a requirement |
| Go version | 1.26 pinned | Consistency across all agents, builds, deployments |
| Frontend state | Redux (UI) + TanStack Query (server) + DuckDB (listings) | Clear separation of concerns |
| Auth | Cognito (JWT) + OPA (ABAC) | Standards-based, fine-grained authorization |

---

## Monitoring a Run

```bash
# Watch decisions in real-time
tail -f docs/implementation/decisions/decision-log.jsonl | jq '.'

# Watch story completion progress
cat docs/implementation/state/run-manifest.json | jq '.waves.wave2b.stories | to_entries | map({story: .key, status: .value.status})'

# Find blocked stories
cat docs/implementation/state/run-manifest.json | jq '.waves.wave2b.tdd_config.blocked_stories'

# Check feature guardian verdicts
ls docs/implementation/reviews/feature-*.md

# Agent quality scores (after feedback phase)
cat .feedback/metrics/agent-telemetry.jsonl | jq -s 'sort_by(.metrics.quality_score) | reverse | .[:10] | .[] | {agent, score: .metrics.quality_score}'
```

---

## Customization

**Change agent models**: Edit `model:` in `.claude/agents/*.md` (opus/sonnet/haiku).

**Add agents**: Follow `AGENT-CREATION-GUIDE.md`.

**Add skills**: Follow `SKILL-CREATION-GUIDE.md`.

**Add requirements**: Place user stories in `docs/requirements/platform-foundation/epics/`.

---

## References

| Document | Purpose |
|----------|---------|
| `CLAUDE.md` | Master rules for all 83 agents |
| `phases/IMPLEMENTATION-PHASE.md` | Spec-driven implementation phase detail |
| `phases/FRONTEND-PHASE.md` | Frontend TDD phase detail |
| `AGENT-CREATION-GUIDE.md` | How to create new agents |
| `SKILL-CREATION-GUIDE.md` | How to create new skills |
| `SKILL-AGENT-MAP.md` | Which skills map to which agents |
| `LOGGING-SCHEMAS.md` | Decision log JSON schemas |
