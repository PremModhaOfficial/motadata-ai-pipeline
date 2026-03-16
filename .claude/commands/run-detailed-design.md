---
name: run-detailed-design
description: Launch the full Detailed Software Design agent fleet. Reads architecture outputs and produces implementation-ready designs.
---

Execute the Detailed Software Design phase for the platform.

## Prerequisites
Verify that `docs/architecture/ARCHITECTURE.md` exists and the architecture phase is complete.

## Execution Plan
1. Read ALL architecture outputs from `docs/architecture/`
2. Create agent team `detailed-design`
3. Execute in waves:

**Wave 1 (Parallel — foundations):**
- component-designer: Design Go structs, interfaces, and packages for every service
- data-model-designer: Design detailed PostgreSQL schemas, migrations, and queries
- sdk-designer: Design internal SDK libraries (NATS, auth, observability, tenant, errors)

**Wave 2 (Parallel — depends on Wave 1 context):**
- interface-designer: Design DTOs, validation, error types, and middleware chains
- algorithm-designer: Design workflow engines, scheduling, routing algorithms
- concurrency-designer: Design concurrency patterns, worker pools, NATS consumers

**Wave 3 (Sequential — reads all designs):**
- coding-guidelines-generator: Generate project coding guidelines from all designs

**Wave 4 (Parallel — validation and review):**
- guardrail-validator: Run automated quality checks on all outputs
- simulated-senior-developer: Review for implementation feasibility
- simulated-dba: Review data models for PostgreSQL best practices
- simulated-qa-lead: Review for testability and test strategy
- simulated-security-engineer: Review for secure coding practices

4. Resolve any guardrail failures or blocker reviews (max 2 iterations)
5. Synthesize final `docs/detailed-design/DETAILED-DESIGN.md`
6. Shutdown all teammates

## Rules
- Follow ALL rules in CLAUDE.md (both Architecture and Detailed Design sections)
- Every agent logs decisions to `docs/detailed-design/decisions/decision-log.jsonl`
- Every agent writes context summary to `docs/detailed-design/context/`
- Every agent follows the startup/completion/failure protocols from the Agent Creation Guide
- Guardrails must PASS before the phase is considered complete
- Maximum 2 iteration rounds for fix cycles
