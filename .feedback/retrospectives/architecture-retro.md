<!-- Generated: 2026-03-18T16:00:00Z | Run: a1b2c3d4-5e6f-7a8b-9c0d-e1f2a3b4c5d6 -->
# Phase Retrospective: Architecture

## Run Context
- Run ID: a1b2c3d4-5e6f-7a8b-9c0d-e1f2a3b4c5d6
- Date: 2026-03-17 to 2026-03-18
- Agents: system-decomposer, database-architect, api-designer, infrastructure-architect, pattern-advisor (Wave 2); simulated-cto, simulated-security-architect, simulated-sre, simulated-tech-lead, simulated-product-owner (Wave 3)
- Avg quality score: 0.94 (design agents: 0.75–0.95; review agents: 1.0)

## What Went Well
- **EVENT-DRIVEN GATE passed unanimously** — All 5 reviewers confirmed zero HTTP/gRPC inter-service usage. All request-reply uses JetStream reply topics (`gateway._reply.{corr_id}`), not `nc.Request()`.
- **api-designer improved dramatically** — Review findings dropped from 2 critical + 5 high (prior run) to 0 critical + 0 high. Quality score rose +0.28 vs run 4f5f5de0.
- **YAGNI gate held firm** — CQRS, Event Sourcing, and Gateway Aggregation correctly rejected by pattern-advisor. No over-engineering bloat.
- **Cost target met** — Prototype profile at $345/mo vs prior run's $1,395/mo, under $650 budget.
- **Zero retries across all Wave 2 agents** — All 5 design agents completed on first attempt.
- **database-architect-to-api-designer communication** — Early entity definition sharing via context file enabled api-designer to derive DTO shapes without blocking.
- **Review agents produced high-signal findings** — CTO identified 5 distinct risk categories; product-owner caught 4 partial-coverage capabilities that other reviewers missed.

## What Recurred
- **Outbox schema inconsistency** — database-architect included `outbox_events` in identity/notification schemas despite pattern-advisor explicitly scoping outbox to tenant-service only. Required lead intervention. This is the second run with this conflict.
- **infrastructure-architect quality below peers** — Score 0.75 vs team avg 0.90+, driven by 3 HIGH security findings (TLS gap, session TTL, AES key management). Third consecutive run where infra-architect trails design peers.
- **Open questions carried forward** — 5 CTO questions (Cognito pool strategy, super-admin role, NATS auth for cross-stream reads) deferred to detailed design rather than resolved in Wave 3.
- **Unresolved communication assumption** — infrastructure-architect logged 1 unresolved assumption (NATS subject naming pending api-designer confirmation); response_status="pending" at phase close.

## What Surprised
- **Pattern inconsistency not self-detected** — Neither database-architect nor pattern-advisor flagged the outbox conflict in their own context summaries. Wave 2 agents are not reading each other's outputs.
- **Product-owner review scope coverage** — Business-role review was more thorough than expected, catching 4 partial-coverage capabilities (C2, C4, C5, C7) missed by technical reviewers.
- **All review agents scored 1.0** — Perfect scores may reflect that review agents are evaluated on process compliance rather than finding depth; this does not differentiate review quality.

## Agent Coordination Issues
- infrastructure-architect sent a communication to api-designer with `requires_response=true` but it remained `pending` at phase close — no feedback loop closed this assumption.
- Cross-wave conflict (outbox) was only surfaced in Wave 3 review (tech-lead), not during Wave 2 execution when it could have been fixed cheaply.

## Improvement Suggestions

### Agent Prompts
| Agent | Suggestion | Expected Impact | Source Pattern |
|-------|-----------|----------------|----------------|
| infrastructure-architect | Add mandatory "Security Posture Checklist" section: TLS config per environment, key rotation policy, session TTL | Reduce HIGH findings from 3 to 0 | Recurring 3rd-run low score |
| database-architect | Before writing schemas: read pattern-advisor context summary and verify outbox inclusion/exclusion aligns per-service | Eliminate cross-agent schema inconsistency | Outbox conflict recurring 2+ runs |
| Wave 2 agents (all) | Add step: "Read context summaries of co-wave agents before finalizing. Flag any conflicts with ASSUMPTION or ESCALATION in decision log." | Surface cross-agent conflicts in-phase | Conflict not self-detected |
| architecture-lead | After Wave 3: resolve or explicitly defer each reviewer open question with owner assigned before marking phase complete | Prevent question accumulation | 5 unresolved CTO questions |

### Skills
| Proposed Skill | Domain | Rationale |
|---------------|--------|-----------|
| cross-agent-conflict-check | Architecture | Teaches agents to diff outputs against co-wave artifacts before marking complete |
| security-posture-checklist | Infrastructure | Reusable TLS/key management/session security checklist per deployment profile |

### Processes
| Change | Current State | Proposed State | Justification |
|--------|--------------|----------------|---------------|
| Wave 2 cross-review step | Agents only read Wave 1 outputs | Add step: each Wave 2 agent reads peer summaries before finalizing | Catches schema-vs-pattern conflicts before reviewers see them |
| Question resolution gate | Open questions accumulate | Reviewer questions must be resolved or deferred with owner before phase closes | Prevents cascading unknowns into detailed design |

### Guardrails
| Guardrail | Check Logic | Phase | Rationale |
|-----------|------------|-------|-----------|
| outbox-consistency-check | Grep SQL schemas for `outbox_events`; verify each match has corresponding pattern-catalog entry approving it | Architecture | Exact pattern missed — automated check would have caught it |
| infra-security-baseline | Check infra design for TLS config per environment, key rotation policy, session TTL documentation | Architecture | Catches recurring infra-architect low-score pattern |

## Cross-Phase Dependencies
- Outbox conflict resolution here shaped detailed-design-lead Wave 0 (drop outbox from identity/notification schemas).
- CTO conditions B1/B2/B3 became detailed-design prerequisites, adding Wave 0 planning overhead.
- api-designer's AsyncAPI specs cascaded positively into testing contract-test-agent and frontend api-hook-generator.
- infrastructure-architect's pending assumption may have caused uncertainty in detailed-design infrastructure decisions.
