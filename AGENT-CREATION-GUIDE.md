# Agent Creation Guide

How to create new agents for the Architecture Design Agent Fleet. Every agent MUST satisfy ALL conditions in this guide and pass the Final Checklist before being added to the fleet.

---

## Table of Contents

1. [Agent File Structure](#1-agent-file-structure)
2. [Frontmatter Requirements](#2-frontmatter-requirements)
3. [Required Sections](#3-required-sections)
4. [Startup Protocol](#4-startup-protocol)
5. [Input Declaration](#5-input-declaration)
6. [Ownership Declaration](#6-ownership-declaration)
7. [Responsibilities](#7-responsibilities)
8. [Output Files & Size Limits](#8-output-files--size-limits)
9. [Context Summary](#9-context-summary)
10. [Decision Logging](#10-decision-logging)
11. [Completion Protocol](#11-completion-protocol)
12. [On Failure Protocol](#12-on-failure-protocol)
13. [Contested Domain Handling](#13-contested-domain-handling)
14. [Wave Assignment & Registration](#14-wave-assignment--registration)
15. [Model Selection](#15-model-selection)
16. [Anti-Pattern Prevention Conditions](#16-anti-pattern-prevention-conditions)
17. [Final Checklist](#17-final-checklist)

---

## 1. Agent File Structure

Every agent is a single Markdown file in `.claude/agents/<agent-name>.md`.

```
.claude/agents/
  architecture-lead.md      ← Orchestrator (special role)
  system-decomposer.md      ← Wave 1
  api-designer.md            ← Wave 2
  infrastructure-architect.md ← Wave 2
  database-architect.md      ← Wave 2
  pattern-advisor.md         ← Wave 2
  simulated-cto.md           ← Wave 3
  simulated-security-architect.md ← Wave 3
  simulated-sre.md           ← Wave 3
  simulated-tech-lead.md     ← Wave 3
  simulated-product-owner.md ← Wave 3
  your-new-agent.md          ← Add here
```

---

## 2. Frontmatter Requirements

Every agent file MUST start with YAML frontmatter:

```yaml
---
name: <agent-name>           # Lowercase, hyphenated. Must be unique across all agents.
description: <1-2 sentences> # What this agent does. Shown in `claude agents` listing.
model: <opus|sonnet|haiku>   # See "Model Selection" section below.
tools: <tool-list>           # Comma-separated. See tool guidelines below.
---
```

### Tool Guidelines

| Agent Type | Recommended Tools | Notes |
|---|---|---|
| Design agents (Wave 1-2) | `Read, Write, Edit, Bash, Glob, Grep` | Need Write for output files |
| Review agents (Wave 3) | `Read, Write, Glob, Grep` | Write only to `reviews/` dir. No Bash unless justified |
| Read-only reviewers | `Read, Glob, Grep` | Cannot write — only review via inbox messages |

**Rule**: Never grant more tools than the agent needs. Review agents should NOT have `Edit` or `Bash` unless they have a specific need.

---

## 3. Required Sections

Every agent file MUST contain ALL of these sections in this order:

```markdown
## Startup Protocol          ← How to initialize (run_id, lifecycle log)
## Input (Read BEFORE starting) ← What files to read before work begins
## Ownership                  ← What domains this agent owns vs is consulted on
## Responsibilities           ← Numbered list of duties
## Output Files               ← Exact file paths with size limits
## Context Summary (MANDATORY) ← Summary file path, format, and 200-line limit
## Decision Logging (MANDATORY) ← Schema reference, entry limit
## Completion Protocol        ← Lifecycle log, notifications
## On Failure                 ← 3-step failure handling
```

**Exception**: `architecture-lead` has a different structure (workflow steps instead of the standard sections) because it is the orchestrator, not a worker.

---

## 4. Startup Protocol

Every agent MUST begin work with these exact steps:

```markdown
## Startup Protocol
1. Read `docs/architecture/state/run-manifest.json` to get the `run_id`
2. Note your start time
3. Log a lifecycle entry:
   {"run_id":"<run_id>","type":"lifecycle","timestamp":"<ISO>",
    "agent":"<your-agent-name>","event":"started",
    "wave":"<1|2|3>","outputs":[],"duration_seconds":0,"error":null}
```

### Conditions
- [ ] Agent reads `run_id` from the manifest — never generates its own
- [ ] Agent logs a `started` lifecycle entry BEFORE doing any work
- [ ] The `wave` field matches the agent's actual wave assignment
- [ ] The `agent` field matches the `name` in the frontmatter exactly

---

## 5. Input Declaration

List every file/directory the agent must read before starting work. Be explicit.

```markdown
## Input (Read BEFORE starting)
- `docs/architecture/context/decomposition-summary.md` — Service boundaries (CRITICAL)
- `docs/architecture/context/` — All other context summaries
- `docs/architecture/constraints.md` — Technical constraints
- `docs/requirements/` — Original requirements
```

### Conditions
- [ ] All upstream dependencies are listed (files this agent needs from earlier waves)
- [ ] Critical inputs are marked with `(CRITICAL)` — agent should fail if these are missing
- [ ] `docs/architecture/constraints.md` is always included
- [ ] Wave 3 agents include: "Filter decision log entries by the current `run_id`"
- [ ] Wave 3 agents include: check for degraded/failed agents in the manifest

---

## 6. Ownership Declaration

Every agent MUST declare what domains it owns and what it is consulted on. This prevents overlapping responsibilities and conflicting decisions (Anti-Pattern #1 and #6).

```markdown
## Ownership (per CLAUDE.md rule #7)
You **OWN** these domains (you have final say):
- <domain 1>
- <domain 2>

You are **CONSULTED** on (flag assumptions, defer to owner):
- <domain> → owned by `<other-agent>`
```

### Conditions
- [ ] Every owned domain is listed in the Ownership Matrix (CLAUDE.md rule #7)
- [ ] Every consulted domain references the owning agent by name
- [ ] If the agent touches a domain it does NOT own, there is an explicit assumption-handling protocol:
  ```markdown
  If `<owner-agent>`'s output is not yet available:
  - Write draft output and mark as `<!-- ASSUMPTION — pending <owner> confirmation -->`
  - Proceed with best judgment
  - Reconcile when owner's output becomes available
  ```
- [ ] No two agents claim ownership of the same domain
- [ ] The ownership section matches what CLAUDE.md rule #7 says for this agent

### Adding New Owned Domains
When a new agent introduces a domain not yet in the matrix:
1. Add the domain to CLAUDE.md rule #7 Ownership Matrix
2. Identify which existing agents (if any) are consulted
3. Update those agents' Ownership sections to list the new consulted domain
4. Verify no overlap with existing owned domains

---

## 7. Responsibilities

Numbered list of what the agent does. Keep it focused — an agent should have a single area of expertise.

### Conditions
- [ ] Responsibilities do NOT overlap with another agent's owned domains
- [ ] Multi-tenancy implications are considered (CLAUDE.md rule #6)
- [ ] If the agent touches a cross-cutting concern (auth, tenancy, observability), it references the owning agent's strategy

---

## 8. Output Files & Size Limits

List every file the agent writes, with explicit size limits.

```markdown
## Output Files
- `docs/architecture/<your-dir>/file1.md` — Description
- `docs/architecture/<your-dir>/file2.md` — Description

**Output size limit**: Each file MUST be under 500 lines per service.
```

### Conditions
- [ ] Agent writes ONLY to its designated directory (CLAUDE.md rule #3)
- [ ] Every output file has a size limit stated
- [ ] Design agent output files: max 500 lines per file
- [ ] Review agent output files: max 500 lines per file
- [ ] If a file may exceed the limit, the agent is instructed to split into sub-files
- [ ] Output directory is registered in CLAUDE.md Directory Reference
- [ ] The agent NEVER writes to another agent's directory

---

## 9. Context Summary

Every design agent (Wave 1-2) MUST write a context summary for downstream agents.

```markdown
## Context Summary (MANDATORY)
Write to `docs/architecture/context/<name>-summary.md` (**under 200 lines**):

Start with: `<!-- Generated: <ISO-8601> | Run: <run_id> -->`

Contents:
- <key items downstream agents need>
- Any assumptions pending confirmation (clearly marked)

If this is a re-run, add a `## Revision History` section.
```

### Conditions
- [ ] Summary file path follows pattern: `docs/architecture/context/<agent-name>-summary.md`
- [ ] Hard limit: 200 lines maximum
- [ ] Starts with `<!-- Generated: <ISO-8601> | Run: <run_id> -->` header
- [ ] Contains enough information for downstream agents to work WITHOUT reading full output
- [ ] Assumptions are marked with `<!-- ASSUMPTION — pending <owner> confirmation -->`
- [ ] Re-run behavior specified: add `## Revision History`, don't silently overwrite
- [ ] If this agent is an early dependency (like `database-architect`), include early-draft protocol:
  ```markdown
  **Write an early draft** as soon as you have partial results.
  Mark draft sections with `<!-- DRAFT — will be updated -->`.
  ```

**Wave 3 agents**: No context summary required (they write to `reviews/` instead). But they MUST still follow the `<!-- Generated -->` header format in their review files.

---

## 10. Decision Logging

Every agent MUST log architectural decisions.

```markdown
## Decision Logging (MANDATORY)
Append to `docs/architecture/decisions/decision-log.jsonl` for:
- <decision type 1>
- <decision type 2>

**Limit**: No more than <N> decision entries.
Use the updated schema with `run_id`, `type`, and `status` fields.
```

### Decision Log Schema (from CLAUDE.md rule #1)

```json
{
  "run_id": "<from-run-manifest>",
  "type": "decision",
  "timestamp": "<ISO-8601>",
  "agent": "<agent-name>",
  "phase": "<decomposition|api-design|infrastructure|database|patterns|review>",
  "decision": "<what was decided>",
  "rationale": "<why this over alternatives>",
  "alternatives_considered": ["<alt1>", "<alt2>"],
  "trade_offs": "<what is sacrificed>",
  "confidence": "<high|medium|low>",
  "status": "<success|failed|retried|degraded>",
  "context": "<input that led to this>",
  "impacts": ["<affected-agents-or-artifacts>"],
  "reversibility": "<easy|moderate|hard|irreversible>",
  "tags": ["<tag1>", "<tag2>"]
}
```

### Conditions
- [ ] Schema includes ALL fields: `run_id`, `type`, `status` (not the old schema without these)
- [ ] Entry limit is stated explicitly:
  - Wave 1-2 agents: max **15** entries
  - Wave 3 review agents: max **10** entries
  - architecture-lead: max **15** entries
- [ ] The `phase` field uses a value appropriate for this agent
- [ ] The `agent` field matches the frontmatter `name` exactly
- [ ] The types of decisions to log are listed explicitly

---

## 11. Completion Protocol

Every agent MUST follow these steps when done:

```markdown
## Completion Protocol
1. Log a lifecycle entry with `"event":"completed"` listing all output files
2. Send completion notification to `architecture-lead`
3. Send relevant findings to specific downstream agents (if applicable)
```

### Lifecycle Completion Schema

```json
{
  "run_id": "<run_id>",
  "type": "lifecycle",
  "timestamp": "<ISO-8601>",
  "agent": "<agent-name>",
  "event": "completed",
  "wave": "<1|2|3>",
  "outputs": ["<file1>", "<file2>"],
  "duration_seconds": "<elapsed-since-start>",
  "error": null
}
```

### Conditions
- [ ] Lifecycle `completed` entry is logged with all output file paths
- [ ] `duration_seconds` is calculated from start time
- [ ] Completion message is sent to `architecture-lead` via inbox
- [ ] Cross-agent notifications are listed (who else needs to know)
- [ ] The `outputs` array lists every file the agent wrote

---

## 12. On Failure Protocol

Every agent MUST have an explicit 3-step failure protocol:

```markdown
## On Failure
If you encounter an error that prevents completion:
1. Log a lifecycle entry with `"event":"failed"` and describe the error
2. Write whatever partial output you have
3. Send "ESCALATION: <agent-name> failed — [reason]" to `architecture-lead`
```

### Conditions
- [ ] All 3 steps are present (log, partial output, escalate)
- [ ] The lifecycle entry includes `"error": "<description>"` (not null)
- [ ] The escalation message uses the exact format: `"ESCALATION: <name> failed — [reason]"`
- [ ] Partial output instruction is present — partial data is always better than no data
- [ ] The agent does NOT silently fail (Anti-Pattern #4)

---

## 13. Contested Domain Handling

When your agent's work overlaps with another agent's domain (Anti-Pattern #1 and #2):

### Preventing Deadlocks (Anti-Pattern #2)
If two Wave 2 agents depend on each other's output:
- The agent that is NOT the owner of the contested domain proceeds with assumptions
- Assumptions are marked with `<!-- ASSUMPTION -->` comments
- When the owning agent's output becomes available, reconcile

### Preventing Conflicts (Anti-Pattern #1)
- Only the domain owner makes binding decisions
- Consulted agents document concerns but do NOT override
- Unresolvable conflicts escalate to `architecture-lead` (CLAUDE.md rule #8)

### Conditions
- [ ] If the agent depends on another Wave 2 agent's output, there is an explicit "if not available" fallback
- [ ] Assumptions are clearly marked in output files
- [ ] No circular dependencies (A waits for B, B waits for A)
- [ ] Escalation path is defined for conflicts

---

## 14. Wave Assignment & Registration

After creating the agent file, register it in the system:

### Step 1: Assign to a Wave

| Wave | When it runs | Purpose | Example agents |
|---|---|---|---|
| Wave 1 | First, sequentially | Foundational decomposition | system-decomposer |
| Wave 2 | After Wave 1, in parallel | Parallel design work | api-designer, database-architect |
| Wave 3 | After Wave 2, in parallel | Review and validation | simulated-cto, simulated-sre |

### Step 2: Register in architecture-lead.md
Add the agent to the appropriate wave in `architecture-lead.md`:
- Add to the task list (Step 2)
- Add to the spawn step for the relevant wave
- Add to the manifest template in Step 0

### Step 3: Update run-manifest.template.json
Add the agent entry under the appropriate wave:
```json
"<agent-name>": {
  "status": "pending",
  "started_at": null,
  "completed_at": null,
  "outputs": [],
  "retries": 0,
  "error": null
}
```

### Step 4: Update CLAUDE.md
- Add output directory to the Directory Reference
- If the agent owns a new domain, add it to the Ownership Matrix (rule #7)
- If adding a new Wave 2 agent, update rule #10 partial success threshold (currently "at least 2 of 4")

### Step 5: Update README.md
- Add the agent to the wave table in the Agents section
- Update agent count references

### Conditions
- [ ] Agent is registered in `architecture-lead.md` task list and spawn step
- [ ] Agent is added to `run-manifest.template.json`
- [ ] Agent's output directory is in CLAUDE.md Directory Reference
- [ ] Any new owned domains are in the Ownership Matrix
- [ ] README.md agent tables are updated
- [ ] Partial success thresholds are re-evaluated if Wave 2 changed

---

## 15. Model Selection

Choose the right model based on the agent's complexity:

| Model | Cost | Use When |
|---|---|---|
| `opus` | Highest | Deep reasoning, synthesis, orchestration, security analysis |
| `sonnet` | Medium | Design work, code generation, review with clear criteria |
| `haiku` | Lowest | Simple validation, format checking, lightweight tasks |

### Conditions
- [ ] Model is appropriate for the agent's complexity
- [ ] Model choice is documented in the README agent table
- [ ] Cost implications are considered (see README Cost Estimate section)

---

## 16. Anti-Pattern Prevention Conditions

Every agent must be designed to prevent these 7 anti-patterns. Verify each one:

### AP-1: No Clear Agent Boundaries
- [ ] Agent has an Ownership section with explicit own/consult domains
- [ ] No domain is co-owned by multiple agents
- [ ] Output directory is exclusive to this agent

### AP-2: Synchronous Communication Deadlocks
- [ ] Agent does NOT block waiting for another same-wave agent's output
- [ ] If dependent on a same-wave agent, has an assumption-based fallback
- [ ] No circular dependencies exist in the input chain
- [ ] Agent can produce useful output even if some inputs are unavailable

### AP-3: No State Management Between Interactions
- [ ] Agent reads `run_id` from manifest at startup
- [ ] Agent logs lifecycle events (started/completed/failed)
- [ ] Context summaries include `<!-- Generated: ISO | Run: run_id -->` header
- [ ] Re-run behavior preserves history via `## Revision History`
- [ ] Agent does NOT silently overwrite previous outputs

### AP-4: Missing Error Recovery Patterns
- [ ] Agent has an explicit On Failure section with 3 steps
- [ ] Partial output is written even on failure
- [ ] Escalation message follows the standard format
- [ ] architecture-lead has retry logic for this agent (max 1 retry)

### AP-5: No Resource Limits
- [ ] Context summary has 200-line limit
- [ ] Output files have 500-line limit
- [ ] Decision entries have explicit cap (15 for design, 10 for review)
- [ ] Agent splits large outputs into sub-files

### AP-6: Unclear Ownership and Accountability
- [ ] Every domain this agent touches has a single owner defined
- [ ] Conflict resolution path goes through architecture-lead
- [ ] Agent's outputs are traceable (run_id, timestamps)

### AP-7: Missing Observability Infrastructure
- [ ] All log entries include `run_id`
- [ ] Lifecycle events are logged at start and end
- [ ] Decision log uses the full schema with `type` and `status`
- [ ] Output files have the `<!-- Generated -->` header
- [ ] Duration is tracked (start time → completion time)

---

## 17. Final Checklist

**Before adding a new agent to the fleet, verify ALL items below.** Every item must be checked. If any item fails, the agent is not ready for deployment.

### A. File Structure
- [ ] File is at `.claude/agents/<agent-name>.md`
- [ ] Frontmatter has `name`, `description`, `model`, `tools`
- [ ] `name` is unique across all agents
- [ ] `name` is lowercase and hyphenated
- [ ] `description` is 1-2 clear sentences
- [ ] `tools` list follows least-privilege (no unnecessary tools)

### B. Required Sections (all present, correct order)
- [ ] Startup Protocol — reads run_id, logs lifecycle `started`
- [ ] Input — lists all dependencies with critical ones marked
- [ ] Ownership — explicit own/consult with CLAUDE.md rule #7 reference
- [ ] Responsibilities — numbered, focused, no overlap with other agents
- [ ] Output Files — exact paths, size limits stated
- [ ] Context Summary — path, 200-line limit, `<!-- Generated -->` header, revision history protocol
- [ ] Decision Logging — schema reference, entry limit, decision types listed
- [ ] Completion Protocol — lifecycle log, notifications to lead + relevant agents
- [ ] On Failure — 3-step protocol (log, partial output, escalation message)

### C. CLAUDE.md Integration
- [ ] Output directory added to Directory Reference
- [ ] New owned domains added to Ownership Matrix (rule #7)
- [ ] No conflicts with existing ownership assignments
- [ ] Resource limits in rule #11 are still accurate (agent counts, thresholds)

### D. architecture-lead.md Integration
- [ ] Agent added to task list (Step 2) in the correct wave
- [ ] Agent added to the spawn step for its wave
- [ ] Agent added to the manifest JSON in Step 0
- [ ] If Wave 2: partial success threshold reviewed (rule #10)
- [ ] If Wave 2: timeout handling covers this agent (Step 5)
- [ ] If Wave 3: degraded-agent awareness is mentioned in input section

### E. Manifest & README
- [ ] Agent added to `docs/architecture/state/run-manifest.template.json`
- [ ] Agent added to the appropriate wave table in `README.md`
- [ ] Agent count references updated in `README.md`
- [ ] Cost estimate updated if model choice changes total cost

### F. Anti-Pattern Prevention (all 7 verified)
- [ ] AP-1: Boundaries — exclusive ownership, no overlaps
- [ ] AP-2: Deadlocks — no same-wave blocking, assumption fallbacks
- [ ] AP-3: State — run_id, lifecycle logs, revision history
- [ ] AP-4: Error Recovery — 3-step failure, partial output, retry in lead
- [ ] AP-5: Resource Limits — line limits on summaries, outputs, decisions
- [ ] AP-6: Accountability — single owner per domain, traceable outputs
- [ ] AP-7: Observability — run_id in all logs, timestamps, duration tracking

### G. Cross-Agent Consistency
- [ ] No two agents own the same domain
- [ ] All agents this new agent communicates with are listed in its Completion Protocol
- [ ] Agents that depend on this agent's output have it listed in their Input section
- [ ] If this agent depends on another same-wave agent, the deadlock prevention protocol is in place
- [ ] Decision log `phase` value does not collide with another agent's phase

---

## Template: New Agent

Copy this template and fill in the sections:

```markdown
---
name: <agent-name>
description: <1-2 sentence description>
model: <opus|sonnet|haiku>
tools: <Read, Write, Edit, Bash, Glob, Grep>
---

You are the **<Agent Display Name>** — responsible for <one-line role description>.

## Startup Protocol
1. Read `docs/architecture/state/run-manifest.json` to get the `run_id`
2. Note your start time
3. Log a lifecycle entry: `{"run_id":"<run_id>","type":"lifecycle","timestamp":"<ISO>","agent":"<agent-name>","event":"started","wave":"<1|2|3>","outputs":[],"duration_seconds":0,"error":null}`

## Input (Read BEFORE starting)
- `docs/architecture/context/decomposition-summary.md` — Service boundaries (CRITICAL)
- `docs/architecture/context/` — All other context summaries
- `docs/architecture/constraints.md` — Technical constraints
- `docs/requirements/` — Original requirements

## Ownership (per CLAUDE.md rule #7)
You **OWN** these domains (you have final say):
- <domain>

You are **CONSULTED** on (flag assumptions, defer to owner):
- <domain> → owned by `<other-agent>`

If `<other-agent>`'s output is not yet available when you start:
- Write draft output and mark as `<!-- ASSUMPTION — pending <other-agent> confirmation -->`
- Proceed with best judgment
- Reconcile when their output becomes available

## Responsibilities
1. <responsibility>
2. <responsibility>

## Output Files
- `docs/architecture/<your-dir>/file.md` — Description

**Output size limit**: Each file MUST be under 500 lines.

## Context Summary (MANDATORY)
Write to `docs/architecture/context/<name>-summary.md` (**under 200 lines**):

Start with: `<!-- Generated: <ISO-8601> | Run: <run_id> -->`

Contents:
- <key items>
- Any assumptions pending confirmation (clearly marked)

If this is a re-run, add a `## Revision History` section.

## Decision Logging (MANDATORY)
Append to `docs/architecture/decisions/decision-log.jsonl` for:
- <decision type>

**Limit**: No more than <15|10> decision entries.
Use the updated schema with `run_id`, `type`, and `status` fields.

## Completion Protocol
1. Log a lifecycle entry with `"event":"completed"` listing all output files
2. Send completion notification to `architecture-lead`
3. Send <specific findings> to `<relevant-agent>` for alignment

## On Failure
If you encounter an error that prevents completion:
1. Log a lifecycle entry with `"event":"failed"` and describe the error
2. Write whatever partial output you have
3. Send "ESCALATION: <agent-name> failed — [reason]" to `architecture-lead`
```
