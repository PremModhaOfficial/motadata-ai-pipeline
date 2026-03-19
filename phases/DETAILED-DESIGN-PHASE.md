# Detailed Software Design Phase

> This document is the authoritative reference for all agents in the Detailed Design phase.
> Core rules (#1-#13) are in [CLAUDE.md](../CLAUDE.md). This file contains phase-specific additions.
>
> **Rule #13 (Post-Iteration Review)**: If this phase includes review agents and a rework iteration occurs, ALL review agents MUST be re-run against updated artifacts before synthesis. See CLAUDE.md Rule #13.

## Detailed Software Design Phase

### Phase Input
All files in `docs/architecture/` serve as input for this phase. Agents MUST read the architecture outputs before designing components.

Critical input files:
- `docs/architecture/ARCHITECTURE.md` — Final architecture document
- `docs/architecture/context/` — All architecture agent summaries
- `docs/architecture/decomposition/service-map.md` — Service boundaries and ownership
- `docs/architecture/api/` — API contracts (AsyncAPI for inter-service, OpenAPI for API Gateway only)
- `docs/architecture/data/schemas/` — Database schema designs
- `docs/architecture/patterns/pattern-catalog.md` — Applied design patterns
- `docs/architecture/infrastructure/nats-design.md` — NATS JetStream topology

### Phase Rules (ALL detailed design agents MUST follow)

All rules from the Architecture phase (#1–#12) apply equally to detailed design agents, with these phase-specific additions:

1. **Decision Logging**: Same schema as architecture phase. Append to `docs/detailed-design/decisions/decision-log.jsonl`. Phase field should be one of: `component-design`, `interface-design`, `data-model`, `algorithm`, `concurrency`, `sdk-design`, `coding-guidelines`, `review`.

2. **Context Sharing**: Read `docs/detailed-design/context/` before starting. Write `docs/detailed-design/context/<agent-name>-summary.md` when done.

3. **Architecture Traceability**: Every component, interface, and data model MUST trace back to a specific service in the architecture's service map. Use the format `[traces-to: <service-name>]` in output files.

4. **Go-Specific Requirements**:
   - All struct/interface definitions must be valid Go syntax
   - All method signatures must include context.Context as first parameter
   - All public types must have godoc comments
   - All error returns must use the project error type hierarchy
   - No init() functions — use explicit initialization
   - No global mutable state — use dependency injection

5. **Multi-Tenancy in Every Design**:
   - Tenant isolation is enforced at the database level (separate database per tenant). Application middleware routes connections based on tenant context from JWT.
   - Every method that queries data must accept tenant context
   - Every NATS subject must include tenant segment
   - Every log line must include tenant_id field

6. **Guardrail Compliance**: The guardrail-validator agent runs automated checks on all outputs. Agents must fix any FAIL results before marking tasks complete.

### Detailed Design Ownership Matrix

| Domain | Owner | Consulted | Notes |
|---|---|---|---|
| Go package structure & components | component-designer | interface-designer, sdk-designer | Foundation for all services |
| Detailed SQL schemas & migrations | data-model-designer | component-designer | Elaborates architecture schemas |
| Internal SDK libraries | sdk-designer | component-designer, concurrency-designer | Cross-cutting libraries |
| DTOs, validation, error types | interface-designer | component-designer, data-model-designer | API surface layer |
| Business logic algorithms | algorithm-designer | component-designer | Workflow, scheduling, routing |
| Concurrency patterns | concurrency-designer | component-designer, sdk-designer | Worker pools, NATS consumers |
| Coding guidelines | coding-guidelines-generator | ALL design agents | Reads all designs |
| Guardrail validation | guardrail-validator | ALL | Automated checks |
| Final detailed design synthesis | detailed-design-lead | ALL | Only writer of DETAILED-DESIGN.md |

### Detailed Design Directory Reference
```
docs/detailed-design/context/          — SHARED: Agent context summaries
docs/detailed-design/decisions/        — SHARED: Decision log (append-only)
docs/detailed-design/components/       — component-designer output
docs/detailed-design/interfaces/       — interface-designer output
docs/detailed-design/data-models/      — data-model-designer output
docs/detailed-design/algorithms/       — algorithm-designer output
docs/detailed-design/concurrency/      — concurrency-designer output
docs/detailed-design/sdk/              — sdk-designer output
docs/detailed-design/coding-guidelines/ — coding-guidelines-generator output
docs/detailed-design/reviews/          — review agent output (Wave 4)
scripts/guardrails/                    — Guardrail validation scripts
```
