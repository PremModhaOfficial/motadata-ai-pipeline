<!-- Prompt Patch | Run: 4f5f5de0-118c-4e72-8250-9f5498fd4b9a | Generated: 2026-03-11T15:30:00Z -->
<!-- Target: .claude/agents/system-decomposer.md | Append to: ## Learned Patterns (new section after last section) -->
<!-- Safety: HUMAN REVIEW RECOMMENDED (based on single CTO blocker; touches foundational Wave 1 agent) -->

## Learned Patterns

### Scope Alignment Verification (from run 4f5f5de0)
When input requirements (PRD, user stories) and CLAUDE.md constraints conflict on scope — for example, PRD says "single-tenant prototype" while CLAUDE.md mandates "multi-tenant with hard data isolation" — explicitly document the conflict and its resolution in both the decomposition output and the context summary. Include:

1. What the conflict is (quote both sources)
2. Which constraint was prioritized and why
3. The impact on implementation timeline and complexity
4. What is "built and tested" vs "structurally prepared for future"

Do not leave scope conflicts for reviewers to discover. The CTO review flagged a silently resolved PRD-vs-CLAUDE.md scope conflict as a governance blocker (B1), noting it caused downstream confusion about what the prototype actually validates.
