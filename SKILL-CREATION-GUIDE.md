# Skill Creation Guide

How to create, validate, and maintain reusable skills for the Architecture Design Agent Fleet. Every skill MUST satisfy ALL conditions in this guide and pass the Final Checklist before deployment.

---

## Table of Contents

1. [Skills vs Agents](#1-skills-vs-agents)
2. [Directory Structure](#2-directory-structure)
3. [SKILL.md Format](#3-skillmd-format)
4. [Frontmatter Schema](#4-frontmatter-schema)
5. [Required Sections](#5-required-sections)
6. [Writing Effective Descriptions](#6-writing-effective-descriptions)
7. [Content Guidelines](#7-content-guidelines)
8. [Skill Sizing](#8-skill-sizing)
9. [Arguments & Substitution](#9-arguments--substitution)
10. [Skill-Agent Integration](#10-skill-agent-integration)
11. [Skill Composition](#11-skill-composition)
12. [Naming Conventions](#12-naming-conventions)
13. [Best Practices — DO](#13-best-practices--do)
14. [Anti-Patterns — DON'T](#14-anti-patterns--dont)
15. [Validation Rules](#15-validation-rules)
16. [Final Checklist](#16-final-checklist)
17. [Template](#17-template)

---

## 1. Skills vs Agents

Skills and agents serve fundamentally different purposes. Using the wrong one creates confusion.

| Aspect | Skills | Agents |
|--------|--------|--------|
| **Purpose** | Passive domain knowledge | Active task execution |
| **Nature** | Reference material + patterns | Decision-maker + worker |
| **Activation** | Automatic (context match) or manual (`/skill-name`) | Explicit delegation by lead |
| **Content** | Best practices, patterns, examples, rules | Workflow steps, inputs, outputs, protocols |
| **State** | Stateless — same content every time | Stateful — tracks progress via manifest |
| **Output** | None — informs Claude's decisions | Files, logs, messages |
| **Tools** | Optional (can restrict via `allowed-tools`) | Required (Read, Write, Bash, etc.) |
| **Reuse** | Shared across many agents | One agent per role |

### When to Create a Skill vs an Agent

**Create a SKILL when:**
- Multiple agents need the same domain knowledge (e.g., "how to write database-per-tenant migrations")
- You're codifying a pattern or convention (e.g., "Go naming rules")
- The knowledge is stable and reusable across runs
- You want to teach Claude HOW to approach a problem category

**Create an AGENT when:**
- You need active work with specific inputs → outputs
- The role has a unique position in the wave execution order
- The role needs its own lifecycle (startup, completion, failure)
- The role requires decision-making authority over a domain

### How They Interact

```
Agent (active worker)
  ├── reads skill knowledge → uses patterns in its output
  ├── invokes /skill-name → gets domain-specific guidance
  └── follows skill rules → maintains consistency across fleet
```

Agents reference skills in their `## Skills` section. Skills are injected automatically when their description matches the agent's task context.

---

## 2. Directory Structure

Skills live in `.claude/skills/` with one directory per skill:

```
.claude/skills/
├── decision-logging/
│   └── SKILL.md                 # REQUIRED: Main skill file
├── go-hexagonal-architecture/
│   ├── SKILL.md                 # REQUIRED: Main skill file
│   └── examples/                # Optional: Code examples
│       ├── package-structure.go
│       └── wire-example.go
├── postgresql-schema-design/
│   ├── SKILL.md                 # REQUIRED
│   └── reference/               # Optional: Detailed reference
│       ├── index-strategies.md
│       └── rls-patterns.md
└── ...
```

### File Rules
- `SKILL.md` is REQUIRED (exact name, uppercase, case-sensitive)
- Supporting files are optional — loaded on-demand, not into context
- Use forward slashes in all paths
- Keep `SKILL.md` as the single entry point — reference supporting files from it

---

## 3. SKILL.md Format

Every SKILL.md has two parts: YAML frontmatter + Markdown body.

```markdown
---
name: skill-name
description: What this skill does. When to use it. Specific keywords for discovery.
---

# Skill Title

[1-2 line overview]

## When to Activate
- Scenario 1
- Scenario 2

## Main Content
[Organized by topic]

## Examples
[GOOD and BAD patterns with code]
```

---

## 4. Frontmatter Schema

| Field | Required | Type | Max Length | Description |
|-------|----------|------|-----------|-------------|
| `name` | Yes | string | 64 chars | Lowercase, hyphens only. Must match directory name. |
| `description` | Yes | string | 1024 chars | Third-person. Keywords for discovery. When to use. |
| `argument-hint` | No | string | — | Autocomplete hint, e.g., `[service-name]` |
| `disable-model-invocation` | No | boolean | — | `true` = only manual `/skill-name`. Prevents auto-use. |
| `user-invocable` | No | boolean | — | `false` = only Claude can invoke (hidden from menu). |
| `allowed-tools` | No | string[] | — | Tools allowed without permission prompts. |
| `context` | No | string | — | Set to `fork` for isolated subagent execution. |
| `agent` | No | string | — | Subagent type when `context: fork` (e.g., `Explore`). |

### Reserved Words
- Never use `anthropic` or `claude` in the name
- Never use XML tags in name or description

---

## 5. Required Sections

Every SKILL.md MUST contain these sections:

### Section 1: Title & Overview (2-3 lines)
```markdown
# [Skill Name]

[1-2 sentence overview of what this skill provides and why it matters]
```

### Section 2: When to Activate (bullet list)
```markdown
## When to Activate
- When designing [specific task]
- When an agent needs to [specific pattern]
- When writing [specific artifact type]
- Used by: [agent-1], [agent-2], [agent-3]
```

The "Used by" line maps this skill to specific agents. This helps agents discover relevant skills.

### Section 3: Main Content (organized by topic)
The core knowledge, organized with H2/H3 headers. Include:
- Patterns with rationale
- Rules with enforcement criteria
- Decision trees (as tables, not code)

### Section 4: Examples (GOOD and BAD)
```markdown
## Examples

### GOOD
```go
// Correct pattern with explanation
```

### BAD
```go
// Anti-pattern with explanation of why it's wrong
```
```

Every rule should have at least one GOOD and one BAD example.

### Section 5: Common Mistakes (3-5 items)
```markdown
## Common Mistakes
1. **[Mistake]** — [Why it's wrong and how to fix]
2. **[Mistake]** — [Why it's wrong and how to fix]
```

---

## 6. Writing Effective Descriptions

The `description` field is critical — it's how Claude discovers skills. It's always loaded into context (~100 tokens per skill).

### Rules
- **Write in third person**: "Designs PostgreSQL database-per-tenant isolation..." not "I help you design..."
- **Include keywords** that match agent task descriptions
- **Include activation triggers**: "Use when writing SQL schemas" or "Use when designing NATS subjects"
- **Be specific**: "PostgreSQL database-per-tenant isolation for multi-tenant SaaS" not "database security"
- **Max 1024 characters** but aim for 1-2 concise sentences

### Good Descriptions
```yaml
description: Designs PostgreSQL database-per-tenant provisioning and migration patterns for multi-tenant data isolation. Use when writing SQL schemas, CREATE TABLE statements, or tenant isolation logic.

description: Provides Go hexagonal architecture package structure patterns including ports, adapters, and dependency injection wiring. Use when designing microservice package layouts.

description: Standardizes decision logging format with run_id, lifecycle events, and entry limits. Use when any agent needs to log architectural or design decisions.
```

### Bad Descriptions
```yaml
description: Helps with databases                    # Too vague
description: I can help you write tenant isolation    # First person
description: Database security and performance stuff  # No keywords, no triggers
```

---

## 7. Content Guidelines

### Progressive Disclosure
Skills share the context window. Keep SKILL.md concise and reference supporting files:

```markdown
## Quick Reference
[Essential patterns — always loaded]

## Advanced Topics
For detailed index strategies, see [index-strategies.md](reference/index-strategies.md).
For tenant database provisioning edge cases, see [tenant-provisioning.md](reference/tenant-provisioning.md).
```

Supporting files are loaded only when Claude reads them — they don't consume context window until accessed.

### Project-Specific, Not Generic
Skills should encode THIS project's conventions, not generic Go/PostgreSQL knowledge:

```markdown
# GOOD — Project-specific
Every table MUST include:
- `created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`
- No `tenant_id` column needed (database-per-tenant provides isolation)

# BAD — Generic knowledge Claude already has
PostgreSQL supports database schemas which allows...
```

### Code Examples Must Be Compilable
Go code in skills should be valid Go syntax, not pseudocode:

```go
// GOOD — Valid Go
type EntityRepository interface {
    FindByID(ctx context.Context, tenantID, entityID uuid.UUID) (*Entity, error)
}

// BAD — Pseudocode
function findEntity(tenantId, entityId) => Entity
```

### Multi-Tenancy in Every Skill
Since this is a multi-tenant platform, every skill that touches data, APIs, or events MUST include tenant-awareness patterns. This is not optional.

---

## 8. Skill Sizing

| Size | Lines | Use Case |
|------|-------|----------|
| **Minimal** | 50-100 | Single focused pattern (e.g., decision logging format) |
| **Standard** | 100-300 | Domain pattern with examples (e.g., tenant isolation) |
| **Comprehensive** | 300-500 | Full domain guide (e.g., Go hexagonal architecture) |
| **Maximum** | 500 | Hard limit for SKILL.md body |

**If a skill exceeds 500 lines**: Split into SKILL.md (overview + key patterns) and supporting files in `reference/` or `examples/` subdirectories.

---

## 9. Arguments & Substitution

Skills can accept arguments for dynamic behavior:

```yaml
---
name: generate-service-skeleton
description: Generates Go package structure for a named microservice
argument-hint: "[service-name]"
---

Generate the package structure for the **$ARGUMENTS** microservice:
1. Create `services/$0/cmd/main.go`
2. Create `services/$0/internal/domain/models.go`
...
```

| Syntax | Meaning |
|--------|---------|
| `$ARGUMENTS` | All arguments as a string |
| `$0`, `$1`, `$2` | Positional arguments (0-indexed) |
| `$ARGUMENTS[N]` | Same as `$N` |

---

## 10. Skill-Agent Integration

### How Agents Discover Skills
1. **Automatic**: Claude reads all skill descriptions at startup. When an agent's task matches a skill's description keywords, Claude loads the full skill.
2. **Explicit reference**: Agent definitions include a `## Skills` section listing relevant skills.
3. **Manual invocation**: Agents can invoke `/skill-name` when they need specific guidance.

### Agent Definition Pattern
Add this section to every agent `.md` file:

```markdown
## Skills (invoke when relevant)
- `/decision-logging` — Before logging any decisions
- `/multi-tenancy-patterns` — When designing data structures or queries
- `/go-hexagonal-architecture` — When designing package structure
```

### Skill-Agent Mapping Principles
1. **Cross-phase skills** → referenced by ALL agents (decision-logging, lifecycle-events)
2. **Domain skills** → referenced by domain-owning agents (postgresql-schema-design → data-model-designer)
3. **Review skills** → referenced by review agents (architecture-review-criteria → simulated-cto)
4. **Guardrail skills** → referenced by guardrail-validator and leads

---

## 11. Skill Composition

Skills can reference other skills for multi-step workflows:

### Sequential Composition
```markdown
## Workflow
1. First apply `/multi-tenancy-patterns` to ensure tenant isolation
2. Then apply `/postgresql-schema-design` for table structure
3. Finally apply `/postgresql-rls-migration` for tenant database provisioning
```

### Conditional Composition
```markdown
## Decision Framework
- If designing service boundaries → use `/ddd-decomposition`
- If designing APIs → use `/openapi-spec-design` or `/asyncapi-nats-design`
- If designing data layer → use `/postgresql-schema-design`
```

### Forked Subagent Execution
```yaml
---
name: deep-analysis
context: fork
agent: Explore
---
[Skill runs in isolated context with read-only tools]
```

---

## 12. Naming Conventions

| Rule | Example | Counter-Example |
|------|---------|-----------------|
| Lowercase only | `go-error-handling` | `Go-Error-Handling` |
| Hyphens for separators | `postgresql-schema-design` | `postgresql_schema_design` |
| Gerund or noun form | `decision-logging` | `log-decisions` |
| Domain-specific prefix | `go-concurrency-patterns` | `concurrency` |
| Max 64 characters | `go-hexagonal-architecture` | `go-hexagonal-architecture-with-ports-and-adapters-pattern` |
| Match directory name | `name: go-error-handling` in `go-error-handling/SKILL.md` | Mismatch between name and directory |

---

## 13. Best Practices — DO

1. **DO write in third person** — "Provides patterns for..." not "I help you..."
2. **DO include "When to Activate"** — Explicit triggers reduce false activations
3. **DO include "Used by" agents** — Maps skills to specific agents
4. **DO show GOOD and BAD examples** — Contrast makes patterns clear
5. **DO use real Go code from the project** — Not pseudocode or generic examples
6. **DO keep SKILL.md under 500 lines** — Use reference files for overflow
7. **DO include multi-tenancy in every data skill** — Non-negotiable for this project
8. **DO use project-specific conventions** — Not generic language knowledge
9. **DO include decision rationale** — Why this pattern, not just what
10. **DO test your examples** — Ensure Go code compiles, SQL is valid
11. **DO include the tech stack context** — Go 1.22+, PostgreSQL 16, NATS JetStream
12. **DO reference CLAUDE.md rules** — Skills reinforce project rules
13. **DO keep frontmatter concise** — Name + description is usually sufficient
14. **DO use progressive disclosure** — Overview in SKILL.md, details in reference files

---

## 14. Anti-Patterns — DON'T

1. **DON'T explain concepts Claude already knows** — Claude knows Go, SQL, and design patterns. Teach project-specific conventions.
2. **DON'T mix domains** — One skill per domain. Don't combine "API design + database design" in one skill.
3. **DON'T write executable logic** — Skills are knowledge, not scripts. Use hooks or scripts for execution.
4. **DON'T use first person** — "I help you..." triggers odd Claude behavior. Use third person.
5. **DON'T exceed 500 lines in SKILL.md** — Context window cost is real. Split to reference files.
6. **DON'T duplicate CLAUDE.md rules** — Reference them: "Per CLAUDE.md rule #7..." Don't copy.
7. **DON'T make skills agent-specific** — Skills should be usable by any relevant agent. Agent-specific logic stays in agent definitions.
8. **DON'T use vague descriptions** — "Helps with databases" is useless for discovery.
9. **DON'T skip examples** — Rules without examples are unenforceable.
10. **DON'T include time-sensitive information** — No dates, versions that change, or temporary workarounds.
11. **DON'T use XML tags in frontmatter** — Breaks YAML parsing.
12. **DON'T name skills with `anthropic` or `claude`** — Reserved words.
13. **DON'T create "utility" or "helper" skills** — Too vague. Be domain-specific.
14. **DON'T add skills without updating the skill map** — Agent definitions must reference new skills.

---

## 15. Validation Rules

Every skill must pass these checks:

### Structure Validation
- [ ] Directory exists at `.claude/skills/<skill-name>/`
- [ ] `SKILL.md` file exists (exact name, case-sensitive)
- [ ] `SKILL.md` is non-empty
- [ ] YAML frontmatter present between `---` markers
- [ ] `name` field in frontmatter matches directory name
- [ ] `description` field is present and non-empty
- [ ] `description` is under 1024 characters
- [ ] `name` is under 64 characters
- [ ] `name` uses only lowercase letters, numbers, and hyphens

### Content Validation
- [ ] Has `## When to Activate` section with bullet list
- [ ] Has `Used by:` line listing relevant agents
- [ ] Has at least one GOOD example
- [ ] Has at least one BAD example (anti-pattern)
- [ ] Has `## Common Mistakes` section
- [ ] Go code examples use valid Go syntax
- [ ] SQL examples use valid PostgreSQL syntax
- [ ] SKILL.md body is under 500 lines
- [ ] No first-person language ("I", "my", "me")
- [ ] No generic knowledge Claude already has
- [ ] Multi-tenancy is addressed (for data/API/event skills)
- [ ] References CLAUDE.md rules where applicable

### Integration Validation
- [ ] At least one agent definition references this skill in its `## Skills` section
- [ ] Skill appears in the skill-agent mapping in CLAUDE.md
- [ ] No naming conflict with existing skills
- [ ] Description keywords match agent task descriptions

---

## 16. Final Checklist

**Before deploying a new skill, verify ALL items:**

### A. File Structure
- [ ] Directory at `.claude/skills/<skill-name>/`
- [ ] `SKILL.md` exists with correct name
- [ ] Frontmatter has `name` and `description`
- [ ] `name` matches directory name
- [ ] `name` is lowercase-hyphenated, under 64 chars
- [ ] `description` is third-person, under 1024 chars, has keywords

### B. Required Sections
- [ ] Title & overview (1-2 lines)
- [ ] `## When to Activate` with bullet triggers and `Used by:` agents
- [ ] Main content organized by H2/H3 headers
- [ ] `## Examples` with GOOD and BAD patterns
- [ ] `## Common Mistakes` with 3+ items

### C. Content Quality
- [ ] Under 500 lines (split to reference files if larger)
- [ ] Project-specific, not generic knowledge
- [ ] Code examples are valid (Go compiles, SQL is valid)
- [ ] Multi-tenancy addressed (if touching data/API/events)
- [ ] Third-person voice throughout
- [ ] No XML tags in frontmatter
- [ ] No time-sensitive information

### D. Integration
- [ ] Referenced in at least one agent's `## Skills` section
- [ ] Added to CLAUDE.md skill-agent mapping
- [ ] No naming conflicts with existing skills
- [ ] Description keywords match target agent tasks

---

## 17. Template

Copy this template for new skills:

```markdown
---
name: <skill-name>
description: <Third-person description with activation keywords. Max 1024 chars.>
---

# <Skill Title>

<1-2 sentence overview of what this skill provides for the platform architecture.>

## When to Activate
- When [specific scenario 1]
- When [specific scenario 2]
- When [specific scenario 3]
- Used by: [agent-1], [agent-2], [agent-3]

## [Topic 1]

### [Subtopic]
[Pattern description with rationale]

```go
// Example code
```

### [Subtopic]
[Pattern description]

## [Topic 2]
[Content]

## Examples

### GOOD
```go
// Correct pattern
// Explanation of why this is right
```

### BAD
```go
// Anti-pattern
// Explanation of why this is wrong
```

## Common Mistakes
1. **[Mistake 1]** — [Why it's wrong, how to fix]
2. **[Mistake 2]** — [Why it's wrong, how to fix]
3. **[Mistake 3]** — [Why it's wrong, how to fix]
```
