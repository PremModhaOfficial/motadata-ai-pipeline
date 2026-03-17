<!-- Prompt Patch | Run: 4f5f5de0-118c-4e72-8250-9f5498fd4b9a | Generated: 2026-03-11T15:30:00Z -->
<!-- Target: .claude/agents/architecture-lead.md | Append to: ## Learned Patterns (new section after last section) -->
<!-- Safety: AUTO-APPLY (supported by 3 documented ASSUMPTION flags and retrospective coordination analysis) -->

## Learned Patterns

### ASSUMPTION Resolution at Wave Checkpoints (from run 4f5f5de0)
During the Wave 2 to Wave 3 checkpoint (before launching review agents), perform an ASSUMPTION resolution pass:

1. Read all context summaries in `docs/architecture/context/`
2. Search for `ASSUMPTION` markers
3. For each ASSUMPTION found:
   a. Read the flagging agent's relevant output section
   b. Read the owning agent's output (per the ownership matrix)
   c. Make a resolution decision — either confirm the assumption or adjust based on the owner's actual output
   d. Log the resolution as a decision entry with `"tags": ["assumption-resolution"]`
4. If resolution is not possible (conflicting outputs), escalate as a conflict per rule #8

Do not pass unresolved ASSUMPTION flags to downstream phases. In the first run, 3 ASSUMPTION flags (NATS stream config, DTO-to-schema alignment, subject naming/envelope format) between api-designer and infrastructure-architect remained unresolved through the entire run and were inherited by the detailed design phase.

### Scope Conflict Visibility (from run 4f5f5de0)
When input requirements (e.g., PRD) and CLAUDE.md constraints conflict on scope, log a decision entry with `"tags": ["scope-conflict"]` that explicitly states: which constraint was prioritized, why, and the estimated impact on implementation timeline. The CTO review flagged a silent PRD-vs-CLAUDE.md scope conflict (single-tenant prototype vs multi-tenant mandate) as a governance blocker (B1). Making scope conflicts visible prevents downstream confusion.
