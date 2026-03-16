# Architecture Design Agent Fleet for Claude Code

A multi-agent system that performs end-to-end software architecture design using Claude Code's Agent Teams and Subagents.

## What's Inside

```
.claude/
  agents/                    ← 76 agent definitions across 6 phases
  settings.json              ← Agent Teams enabled
CLAUDE.md                    ← Project rules all agents follow
docs/
  requirements/SRS.md         ← YOUR requirements go here (replace placeholder)
  architecture/
    constraints.md            ← Non-negotiable tech constraints
    context/                  ← Shared context between agents (auto-populated)
    decisions/decision-log.jsonl ← Every decision logged here (append-only)
    state/                    ← Run state management
      run-manifest.json       ← Current run status (auto-generated)
      run-manifest.template.json ← Template for reference
      runs/                   ← Archived manifests from previous runs
    decomposition/            ← System Decomposer output
    api/                      ← API Designer output
    infrastructure/           ← Infrastructure Architect output
    data/                     ← Database Architect output
    patterns/                 ← Pattern Advisor output
    reviews/                  ← All review agent outputs
  adr/                        ← Architecture Decision Records
```

## Agents

### Wave 1 — Decomposition (Sequential)
| Agent | Model | Role |
|-------|-------|------|
| `architecture-lead` | Opus | Orchestrator — delegates, synthesizes, decides |
| `system-decomposer` | Opus | DDD bounded contexts, service boundaries |

### Wave 2 — Parallel Design
| Agent | Model | Role |
|-------|-------|------|
| `api-designer` | Sonnet | OpenAPI specs, AsyncAPI events, NATS subjects |
| `infrastructure-architect` | Opus | EKS, NetworkPolicy, NATS, networking, Terraform |
| `database-architect` | Sonnet | PostgreSQL schemas, database-per-tenant, migrations |
| `pattern-advisor` | Sonnet | Design patterns, Go implementation guidance |

### Wave 3 — Parallel Review (Simulated Human Roles)
| Agent | Model | Role |
|-------|-------|------|
| `simulated-cto` | Opus | Business alignment, cost, risk |
| `simulated-security-architect` | Opus | STRIDE threat model, auth review |
| `simulated-sre` | Sonnet | SLOs, observability, disaster recovery |
| `simulated-tech-lead` | Sonnet | Buildability, DX, complexity |
| `simulated-product-owner` | Sonnet | Requirements coverage, feature gaps |

## Prerequisites

1. **Claude Code** installed and authenticated
2. **Claude Max plan** recommended (Agent Teams use ~5-8x tokens of a single session)
3. **tmux** installed (optional but recommended — gives each agent its own terminal pane)

## Quick Start

### Step 1: Replace the placeholder SRS
```bash
# Replace with your actual requirements
vim docs/requirements/SRS.md
```

### Step 2: Verify agents are loaded
```bash
claude agents
# Should list all 76 agents
```

### Step 3: Launch the fleet
```bash
# Option A: Run with architecture-lead as the main agent
claude --agent architecture-lead

# Option B: Start interactively and instruct
claude
```

If using Option B, paste this prompt:
```
Design the system architecture for our platform.

Read the requirements from docs/requirements/SRS.md.
Follow the CLAUDE.md rules strictly.
Create an agent team and coordinate all architecture agents in waves:
- Wave 1: system-decomposer (must complete first)
- Wave 2 (parallel): api-designer, infrastructure-architect, database-architect, pattern-advisor
- Wave 3 (parallel): simulated-cto, simulated-security-architect, simulated-sre, simulated-tech-lead, simulated-product-owner
Synthesize everything into docs/architecture/ARCHITECTURE.md.
```

### Step 4: Monitor in real-time
```bash
# Watch decisions being made (separate terminal)
tail -f docs/architecture/decisions/decision-log.jsonl | jq '.'

# Watch context summaries appearing
watch -n 5 'ls -la docs/architecture/context/'

# Query decisions by agent
cat docs/architecture/decisions/decision-log.jsonl | jq -s 'group_by(.agent) | map({agent: .[0].agent, count: length})'

# Find low-confidence decisions
cat docs/architecture/decisions/decision-log.jsonl | jq -s '[.[] | select(.confidence=="low")]'

# Find irreversible decisions
cat docs/architecture/decisions/decision-log.jsonl | jq -s '[.[] | select(.reversibility=="irreversible")]'
```

## How Context Sharing Works

Agents don't share context windows. They share knowledge through files:

1. **Before working**: Every agent reads `docs/architecture/context/` for upstream summaries
2. **After completing**: Every agent writes `docs/architecture/context/{name}-summary.md`
3. **Decision trail**: Every agent appends to `docs/architecture/decisions/decision-log.jsonl`
4. **Inbox messages**: Agents send completion notifications and findings via TeammateTool

```
system-decomposer → writes decomposition-summary.md
                       ↓ (all Wave 2 agents read this)
api-designer → writes api-summary.md
infrastructure-architect → writes infra-summary.md
database-architect → writes data-summary.md  ← spawned FIRST (owns entity schemas)
pattern-advisor → writes pattern-summary.md
                       ↓ (all Wave 3 reviewers read ALL summaries)
simulated-cto → writes cto-review.md
simulated-security-architect → writes security-review.md
... etc
                       ↓
architecture-lead → reads everything → writes ARCHITECTURE.md
```

## Resilience & Observability

### Run Isolation
Every run gets a unique `run_id` (UUID v4). All log entries include it, preventing cross-run contamination. Previous runs are archived to `docs/architecture/state/runs/<run_id>/`.

### State Management & Checkpoint/Resume
The `architecture-lead` maintains `docs/architecture/state/run-manifest.json` tracking:
- Status of every wave and agent (pending → in-progress → completed/failed/degraded)
- Timestamps, outputs, and retry counts
- If a session restarts, the lead resumes from the last checkpoint automatically

### Error Recovery
- **Agent failure**: Max 1 retry per agent. On second failure, marked as degraded
- **Partial success**: Wave 2 → Wave 3 proceeds if at least 2 of 4 Wave 2 agents completed
- **Wave 1 failure**: Blocks the entire run (decomposition is foundational)
- **Iteration cap**: Review → rework loop runs max 2 times, then proceeds with open questions

### Ownership Matrix
Clear single-owner per contested domain prevents conflicts:
- NATS subject naming → `api-designer` owns, `infrastructure-architect` consulted
- Entity schemas → `database-architect` owns, `api-designer` consulted
- Tenant isolation → `system-decomposer` owns, all others implement

### Resource Limits
- Context summaries: max 200 lines
- Output files: max 500 lines per service
- Decision entries: max 15 per agent (10 for reviewers)
- Iteration rounds: max 2

---

## Phase 2: Detailed Software Design

Takes architecture outputs and elaborates them into implementation-ready detailed designs.

### Detailed Design Agents

#### Wave 1 — Parallel Foundations
| Agent | Model | Role |
|-------|-------|------|
| `detailed-design-lead` | Opus | Orchestrator — delegates, validates, synthesizes |
| `component-designer` | Opus | Go structs, interfaces, packages per service |
| `data-model-designer` | Opus | Detailed PostgreSQL schemas, migrations, queries |
| `sdk-designer` | Opus | Internal SDK libraries (NATS, auth, observability) |

#### Wave 2 — Parallel Design (depends on Wave 1)
| Agent | Model | Role |
|-------|-------|------|
| `interface-designer` | Sonnet | DTOs, validation, error types, middleware |
| `algorithm-designer` | Opus | Workflow engines, scheduling, routing, search |
| `concurrency-designer` | Sonnet | Worker pools, NATS consumers, race analysis |

#### Wave 3 — Sequential (depends on all above)
| Agent | Model | Role |
|-------|-------|------|
| `coding-guidelines-generator` | Sonnet | Project coding guidelines from all designs |

#### Wave 4 — Parallel Review + Guardrails
| Agent | Model | Role |
|-------|-------|------|
| `guardrail-validator` | Sonnet | Automated quality gate (10 checks) |
| `simulated-senior-developer` | Sonnet | Go idioms, buildability, complexity |
| `simulated-dba` | Sonnet | PostgreSQL performance, tenant isolation, migrations |
| `simulated-qa-lead` | Sonnet | Testability, test strategy, edge cases |
| `simulated-security-engineer` | Opus | Secure coding, OWASP Top 10, injection prevention |

### Launch Detailed Design
```bash
# Prerequisite: Architecture phase must be complete
# Option A: Use the launch command
claude
> /run-detailed-design

# Option B: Run with the lead agent
claude --agent detailed-design-lead
```

### Guardrail Scripts
Automated validation scripts in `scripts/guardrails/`:
- `naming-conventions.sh` — Go naming convention validation
- `validate-schemas.sh` — SQL schema completeness
- `dependency-cycles.sh` — Circular dependency detection
- `tenant-isolation-check.sh` — Multi-tenancy verification
- `guardrail-runner.sh` — Runs all guardrails, produces report

Run manually: `bash scripts/guardrails/guardrail-runner.sh`

### Hooks Integration
- **SubagentStop**: When `guardrail-validator` finishes, guardrail scripts run automatically
- **PostToolUse**: When `.go` files are written to `detailed-design/`, naming conventions are checked

---

## Phase 3: Software Implementation

Takes detailed design outputs and produces compilable, tested Go source code.

### Implementation Agents

#### Wave 1 — Parallel Foundations
| Agent | Model | Role |
|-------|-------|------|
| `implementation-lead` | Opus | Orchestrator — decomposes, assigns, gates, reports |
| `sdk-implementor` | Opus | Internal SDK libraries in `src/pkg/` |
| `migration-generator` | Sonnet | golang-migrate SQL migration files |
| `build-config-generator` | Sonnet | Dockerfiles, Makefiles, CI, lint config |

#### Wave 2 — Service Implementation (per service)
| Agent | Model | Role |
|-------|-------|------|
| `code-generator` | Opus | Domain models, services, adapters, handlers |
| `test-generator` | Sonnet | Unit tests, integration tests, mocks, benchmarks |

#### Wave 3 — Quality (parallel)
| Agent | Model | Role |
|-------|-------|------|
| `code-reviewer` | Opus | Architecture conformance, Go idioms, concurrency |
| `refactoring-agent` | Sonnet | Code smells, duplication, complexity fixes |
| `documentation-agent` | Sonnet | Godoc, READMEs, runbooks, CHANGELOG |

#### Wave 4 — Automated Guardrails
| Check | Tool | Gate |
|-------|------|------|
| Compilation | `go build` | BLOCKS on failure |
| Lint | `golangci-lint` | BLOCKS on errors |
| Tests | `go test -race` | BLOCKS on failure |
| Coverage | `go test -cover` | BLOCKS <60%, WARNS <80% |
| Security | `gosec` | BLOCKS on HIGH/CRITICAL |
| Secrets | `gitleaks` | BLOCKS on any finding |
| Licenses | `go-licenses` | BLOCKS on copyleft |
| Migrations | reversibility check | BLOCKS if missing .down.sql |

#### Wave 5 — Human Reviews (parallel)
| Agent | Model | Role |
|-------|-------|------|
| `simulated-senior-engineer` | Opus | Go idioms, complexity, buildability |
| `simulated-security-reviewer` | Opus | OWASP Top 10, tenant isolation, secrets |
| `simulated-qa-engineer` | Sonnet | Test coverage, edge cases, flaky tests |
| `simulated-devops-reviewer` | Sonnet | Dockerfiles, CI, deployment readiness |

### Launch Implementation
```bash
# Prerequisite: Detailed design phase must be complete
# Option A: Use the launch command
claude
> /run-implementation

# Option B: Run with the lead agent
claude --agent implementation-lead
```

### Implementation Guardrail Scripts
Automated validation scripts in `scripts/guardrails/implementation/`:
- `compile-check.sh` — Go compilation gate
- `lint-check.sh` — golangci-lint validation
- `test-check.sh` — Test execution with race detector
- `coverage-check.sh` — Coverage threshold enforcement
- `security-scan.sh` — gosec SAST scanning
- `secret-scan.sh` — gitleaks secret detection
- `license-check.sh` — Dependency license compliance
- `migration-check.sh` — Migration reversibility verification
- `impl-guardrail-runner.sh` — Master runner for all checks

Run manually: `bash scripts/guardrails/implementation/impl-guardrail-runner.sh`

### Implementation Hooks
- **SubagentStop**: When `code-generator` finishes, compilation check runs automatically
- **SubagentStop**: When `test-generator` finishes, test check runs automatically
- **PostToolUse**: When `.go` files are written to `src/`, auto-format with goimports + gofumpt

---

## Cost Estimate

Each agent is a separate Claude instance. Approximate costs per full run:
- **Wave 1** (2 Opus agents): ~$3-5
- **Wave 2** (1 Opus + 3 Sonnet): ~$5-10
- **Wave 3** (2 Opus + 3 Sonnet): ~$5-10
- **Total**: ~$15-30 per architecture run

To reduce costs: change all `model: opus` to `model: sonnet` in agent files (quality trade-off).

## Skills

Skills provide reusable domain knowledge that agents invoke during their work. Unlike agents (active workers that produce outputs), skills are passive knowledge resources.

### How Skills Work
1. Skills are `.claude/skills/<name>/SKILL.md` files with YAML frontmatter
2. Claude auto-discovers skills when their description matches the task context
3. Agents list their relevant skills in their `## Skills` section
4. Skills inform decisions but don't produce output files

### Skill Catalog

#### Cross-Phase Skills (used by ALL agents)
| Skill | Purpose |
|-------|---------|
| `decision-logging` | Decision & lifecycle log JSON schema, entry limits |
| `context-summary-writing` | Context summary format, 200-line limit, revision history |
| `lifecycle-events` | Startup, completion, failure protocols |
| `conflict-resolution` | Ownership matrix lookup, escalation format |
| `multi-tenancy-patterns` | TenantID, database-per-tenant, NATS tenant scoping, context propagation |

#### Architecture Phase Skills
| Skill | Purpose |
|-------|---------|
| `ddd-decomposition` | Bounded contexts, service boundaries, aggregates |
| `openapi-spec-design` | OpenAPI 3.1 patterns, response envelope, pagination |
| `asyncapi-nats-design` | AsyncAPI 2.6, NATS subjects, CloudEvents, streams |
| `aws-infrastructure-design` | EKS, VPC, RDS, ElastiCache, cost estimation |
| `postgresql-schema-design` | Table template, data types, indexing, naming |
| `security-threat-modeling` | STRIDE per service, risk scoring, mitigations |

#### Detailed Design Phase Skills
| Skill | Purpose |
|-------|---------|
| `go-hexagonal-architecture` | Ports/adapters package structure, domain isolation |
| `go-struct-interface-design` | Struct tags, constructors, interface naming, godoc |
| `go-error-handling-patterns` | AppError hierarchy, wrapping, sentinel errors |
| `go-concurrency-patterns` | Worker pools, channels, graceful shutdown |
| `postgresql-rls-migration` | Database-per-tenant provisioning, golang-migrate files, zero-downtime |
| `sdk-library-design` | Functional options, SDK boundaries, init ordering |
| `workflow-state-machine-design` | State machine lifecycle, guards, side effects |
| `dto-validation-design` | DTO structs, validation tags, response format |

#### Implementation Phase Skills
| Skill | Purpose |
|-------|---------|
| `go-service-scaffold` | Go microservice boilerplate, DI wiring, graceful shutdown |
| `nats-patterns` | NATS JetStream pub/sub, request-reply, KV, tenant subjects |
| `testing-patterns` | Table-driven tests, testcontainers, mocks, httptest |
| `error-handling` | Error wrapping, AppError, sentinel errors, error catalog |
| `postgres-patterns` | Repository pattern, tenant-aware connections, transactions, migrations |
| `auth-middleware` | Cognito JWT, JWKS caching, OPA integration, tenant extraction |

#### Review & Validation Skills
| Skill | Purpose |
|-------|---------|
| `architecture-review-criteria` | Verdict format, blocker classification, risk register |
| `code-design-review-criteria` | Go idiom checks, testability, DBA criteria |
| `guardrail-validation` | 10 automated quality checks, PASS/FAIL criteria |

### Add more skills
Follow the **[Skill Creation Guide](docs/SKILL-CREATION-GUIDE.md)** which covers format, best practices, DO/DON'T rules, validation, and a final checklist.

---

## Customization

### Add your own constraints
Edit `docs/architecture/constraints.md` to add project-specific constraints.

### Change agent models
Edit the `model:` field in any `.claude/agents/*.md` file. Options: `opus`, `sonnet`, `haiku`.

### Add more agents
Follow the comprehensive **[Agent Creation Guide](docs/AGENT-CREATION-GUIDE.md)** which covers all required sections, anti-pattern prevention conditions, and a final checklist that every new agent must pass before deployment.

### Skip review agents
If you only want the design phase, edit `architecture-lead.md` to skip Wave 3.
