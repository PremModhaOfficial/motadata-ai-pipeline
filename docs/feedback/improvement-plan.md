<!-- Generated: 2026-03-11T15:30:00Z | Run: 4f5f5de0-118c-4e72-8250-9f5498fd4b9a -->
# Improvement Plan — Architecture Phase Feedback

**Run ID:** `4f5f5de0-118c-4e72-8250-9f5498fd4b9a`
**Phase:** Architecture (first feedback run — establishes baseline)
**Data Sources:** phase-retro.md, agent-telemetry.jsonl, metrics-collector-summary.md, 5 review files, 5 context summaries

---

## Priority Summary

| # | Category | Target | Impact | Effort | Status |
|---|---|---|---|---|---|
| 1 | Prompt Patch | api-designer | HIGH | LOW | proposed |
| 2 | Prompt Patch | api-designer | HIGH | LOW | proposed |
| 3 | Prompt Patch | infrastructure-architect | HIGH | LOW | proposed |
| 4 | Prompt Patch | infrastructure-architect | MEDIUM | LOW | proposed |
| 5 | Prompt Patch | pattern-advisor | HIGH | LOW | proposed |
| 6 | Prompt Patch | architecture-lead | HIGH | LOW | proposed |
| 7 | Prompt Patch | system-decomposer | MEDIUM | LOW | proposed |
| 8 | Prompt Patch | simulated-sre | MEDIUM | LOW | proposed |
| 9 | Skill Candidate | /operational-readiness-checklist | HIGH | MEDIUM | proposed |
| 10 | Skill Candidate | /deployment-profiles | HIGH | LOW | proposed |
| 11 | Skill Candidate | /opa-policy-design | HIGH | MEDIUM | proposed |
| 12 | Guardrail Candidate | architecture-spec-validator.sh | HIGH | MEDIUM | proposed |
| 13 | Guardrail Candidate | assumption-tracker.sh | MEDIUM | LOW | proposed |
| 14 | Process Improvement | Synthesis parallelization | MEDIUM | HIGH | proposed |
| 15 | Process Improvement | ASSUMPTION resolution checkpoint | HIGH | LOW | proposed |

---

## Prompt Patches (8 of max 10)

### Patch 1: api-designer — OPA Enforcement Point Mapping

- **Target agent file:** `.claude/agents/api-designer.md`
- **Append to:** `## Learned Patterns` (new section, after `## Skills`)
- **Patch file:** `docs/feedback/evolution/prompt-patches/api-designer-patch-4f5f5de0.md`

**Text to append:**
> For every mutating REST endpoint (POST, PUT, DELETE), document the OPA authorization requirement: who can call it, what policy guards it, and the self-service vs admin boundary. Missing OPA enforcement point mapping was a CRITICAL security finding (F-02) flagged by 3 of 5 reviewers.

**Rationale:** OPA enforcement gap was the highest-severity security finding (CRITICAL F-02), referenced in 5 STRIDE threats with risk scores 15+. The api-designer owns auth token propagation per the ownership matrix, making this the correct agent to add this responsibility to. Flagged by security-architect (CRITICAL), tech-lead (noted), and CTO (Risk R4) — 3 of 5 reviewers.

---

### Patch 2: api-designer — JWT Token Lifecycle Documentation

- **Target agent file:** `.claude/agents/api-designer.md`
- **Append to:** `## Learned Patterns` (same section as Patch 1)
- **Patch file:** `docs/feedback/evolution/prompt-patches/api-designer-patch-4f5f5de0.md` (appended to same file)

**Text to append:**
> When designing authentication APIs, explicitly document: (a) token storage mechanism (httpOnly cookies vs localStorage), (b) refresh token flow with rotation, (c) token revocation strategy and its interaction with stateless JWT validation. Undocumented JWT lifecycle was a CRITICAL finding (F-01) flagged by 2 of 5 reviewers.

**Rationale:** JWT token lifecycle gap (CRITICAL F-01) was flagged by security-architect and tech-lead. The api-designer produces auth endpoints and owns token propagation. This is a documentation gap, not a design flaw, but it left a critical security question unanswered for downstream phases.

---

### Patch 3: infrastructure-architect — Operational Readiness Checklist

- **Target agent file:** `.claude/agents/infrastructure-architect.md`
- **Append to:** `## Learned Patterns` (new section, after `## Skills`)
- **Patch file:** `docs/feedback/evolution/prompt-patches/infrastructure-architect-patch-4f5f5de0.md`

**Text to append:**
> Before marking output complete, verify these operational readiness items are addressed: (1) deployment strategy specified (canary/blue-green/rolling with traffic splitting), (2) RTO/RPO targets documented for each stateful component, (3) runbook stubs created for each critical alert, (4) connection pooling configured (PgBouncer or equivalent), (5) DR failover procedures documented. Three SRE blockers (SRE-1, SRE-2, SRE-3) stemmed from missing operational documentation that should have been caught during infrastructure design.

**Rationale:** SRE review produced 3 BLOCKER items (canary deployment, DR documentation, runbooks) that fall squarely within infrastructure-architect's domain. These are operational readiness gaps, not design flaws — the agent produced strong core infrastructure but did not address day-2 operations. Flagged by SRE (3 blockers) and CTO (Risk R3) — 2 of 5 reviewers.

---

### Patch 4: infrastructure-architect — Deployment Profiles

- **Target agent file:** `.claude/agents/infrastructure-architect.md`
- **Append to:** `## Learned Patterns` (same section as Patch 3)
- **Patch file:** `docs/feedback/evolution/prompt-patches/infrastructure-architect-patch-4f5f5de0.md` (appended to same file)

**Text to append:**
> When the target deployment has both prototype and production phases, define separate deployment profiles: a cost-optimized prototype profile (minimal redundancy, lighter observability, fewer instances) and a full production profile. Over-provisioning for prototype was flagged by 4 of 5 reviewers as the dominant theme of the architecture review.

**Rationale:** Over-engineering was the single most frequent finding across all reviews (4 of 5 reviewers). The infrastructure-architect produced a $1,395/mo production-grade design where a ~$650/mo prototype profile would have been sufficient. Deployment profiles allow one architecture to serve both needs without separate designs.

---

### Patch 5: pattern-advisor — YAGNI Gate for Pattern Recommendations

- **Target agent file:** `.claude/agents/pattern-advisor.md`
- **Append to:** `## Learned Patterns` (new section, after `## Skills`)
- **Patch file:** `docs/feedback/evolution/prompt-patches/pattern-advisor-patch-4f5f5de0.md`

**Text to append:**
> Before recommending a design pattern, apply the YAGNI gate: (1) does this service have a subscriber that acts on the pattern's output (e.g., outbox pattern — does anyone consume the events)? (2) Is the pattern needed at current scale, or only at 10x scale? (3) Can a simpler alternative (switch statement, direct call, in-process cache) achieve the same outcome? Recommend the simpler alternative when the answer to question 3 is yes, and note the scale threshold where the more complex pattern becomes justified. Outbox pattern was applied to 4 of 5 services but only 2 had subscribers that acted on events. Strategy pattern was recommended for 4 fixed scope levels that are explicitly non-extensible.

**Rationale:** The pattern-advisor recommended patterns (outbox on all services, strategy for scopes, CQRS label, null object for sessions) that 4 of 5 reviewers flagged as over-engineering. The agent's advisory role means it directly influences implementation complexity across all services. A YAGNI gate on pattern recommendations prevents premature complexity.

---

### Patch 6: architecture-lead — ASSUMPTION Resolution Checkpoint

- **Target agent file:** `.claude/agents/architecture-lead.md`
- **Append to:** `## Learned Patterns` (new section, after last section)
- **Patch file:** `docs/feedback/evolution/prompt-patches/architecture-lead-patch-4f5f5de0.md`

**Text to append:**
> During the Wave 2 to Wave 3 checkpoint, read all context summaries and resolve any ASSUMPTION flags before launching review agents. For each ASSUMPTION: (a) read both the flagging agent's context summary and the owning agent's output, (b) make a resolution decision based on the ownership matrix, (c) log the resolution as a decision entry. Do not pass unresolved ASSUMPTION flags to downstream phases. Three ASSUMPTION flags between api-designer and infrastructure-architect remained unresolved through the entire run and were inherited by downstream phases.

**Rationale:** The 3 ASSUMPTION flags (NATS stream config, DTO-to-schema alignment, subject naming/envelope) were documented transparently but never formally resolved. The architecture-lead's inter-wave checkpoint is the natural point to close these. The retrospective identified this as a process gap.

---

### Patch 7: system-decomposer — Scope Alignment Verification

- **Target agent file:** `.claude/agents/system-decomposer.md`
- **Append to:** `## Learned Patterns` (new section, after last section)
- **Patch file:** `docs/feedback/evolution/prompt-patches/system-decomposer-patch-4f5f5de0.md`

**Text to append:**
> When input requirements and CLAUDE.md constraints conflict on scope (e.g., PRD says single-tenant prototype but CLAUDE.md mandates multi-tenancy), explicitly document the conflict resolution in the decomposition output and context summary. State which constraint was prioritized, why, and what the impact is on implementation timeline. Do not leave scope conflicts for reviewers to discover — the CTO review flagged the PRD-vs-CLAUDE.md scope conflict as a governance blocker (B1).

**Rationale:** The PRD/CLAUDE.md scope conflict (single-tenant prototype vs multi-tenant mandate) was resolved silently by system-decomposer but not communicated to stakeholders. CTO flagged it as a blocker. Making the conflict resolution explicit prevents downstream confusion.

---

### Patch 8: simulated-sre — Minimum Review Depth

- **Target agent file:** `.claude/agents/simulated-sre.md`
- **Append to:** `## Learned Patterns` (new section, after last section)
- **Patch file:** `docs/feedback/evolution/prompt-patches/simulated-sre-patch-4f5f5de0.md`

**Text to append:**
> Ensure each review section (Deployment Safety, Observability, DR, Capacity Planning, Incident Response, NATS Operations) receives at least 3 sentences of analysis, even if no issues are found. A "PASS" verdict should include specific evidence of what was reviewed and why it passed. The SRE review completed in 60 seconds and produced valuable findings, but the speed and lack of per-section evidence makes it difficult to confirm review thoroughness in retrospective analysis.

**Rationale:** simulated-sre completed in 60 seconds (vs 7 minutes for security-architect) and produced 15 findings across 568 lines — solid output. However, the timing raises a calibration concern. This patch ensures even fast reviews demonstrate thoroughness. This is a first-run observation; trend data from future runs will confirm or dismiss it.

---

## Skill Candidates (3 of max 3)

### Skill 1: `/operational-readiness-checklist`

- **Proposed skill name:** `/operational-readiness-checklist`
- **Purpose:** Provides a standard checklist of day-2 operational concerns that must be addressed in any infrastructure or architecture design, preventing operational readiness gaps from reaching review.
- **Primary users:** infrastructure-architect, simulated-sre, architecture-lead
- **Key content areas:**
  - Deployment strategy (canary/blue-green/rolling) with traffic splitting configuration
  - RTO/RPO targets per stateful component (database, message broker, cache)
  - Runbook template per critical alert (who to page, what to check, safe mitigations)
  - Connection pooling configuration and capacity planning for 10x growth
  - DR procedures (failover testing, cross-region replication, backup verification)
  - DLQ operational procedures (alerting, inspection, replay, discard)
  - Secret rotation flow documentation
  - Chaos engineering test scenarios

**Evidence:** SRE produced 3 BLOCKER + 4 HIGH findings, most of which are standard operational checklists. A skill would ensure infrastructure-architect addresses these proactively. Flagged by SRE (3 blockers) and CTO (Risk R3) — 2 of 5 reviewers.

---

### Skill 2: `/deployment-profiles`

- **Proposed skill name:** `/deployment-profiles`
- **Purpose:** Guides infrastructure and architecture agents to produce tiered deployment configurations (prototype/staging/production) with appropriate cost-performance trade-offs at each tier.
- **Primary users:** infrastructure-architect, architecture-lead, simulated-cto
- **Key content areas:**
  - Profile definition template (instance sizes, replica counts, redundancy level, observability depth)
  - Cost estimation per profile
  - Feature matrix (which architectural components are active at each tier)
  - Migration path from prototype to production profile
  - Decision criteria: when to use simplified alternative vs full pattern (e.g., in-process cache vs Redis, direct publish vs outbox, REST vs gRPC)

**Evidence:** Over-engineering was the dominant review theme (4 of 5 reviewers). The CTO produced a detailed prototype-vs-production cost analysis showing $1,395/mo reducible to ~$650/mo. A deployment profiles skill would systematize this analysis across future runs.

---

### Skill 3: `/opa-policy-design`

- **Proposed skill name:** `/opa-policy-design`
- **Purpose:** Provides guidance on OPA deployment topology, endpoint-to-policy mapping, Rego policy organization, and self-service vs admin permission boundaries for authorization enforcement.
- **Primary users:** api-designer, simulated-security-architect, infrastructure-architect
- **Key content areas:**
  - OPA deployment models (sidecar vs centralized vs embedded Go library) with trade-offs
  - Endpoint-to-policy mapping table template (every mutating endpoint maps to a policy)
  - Self-service boundary definitions (user can modify own profile, admin can modify roles)
  - Rego policy file organization and version management
  - Integration with ArgoCD for policy deployment
  - Testing patterns for OPA policies

**Evidence:** OPA enforcement gap was a CRITICAL finding (F-02) flagged by 3 of 5 reviewers. The architecture references OPA as the authorization mechanism but no agent produced deployment topology, policy mapping, or self-service boundaries. This gap is structural — no existing skill covers authorization enforcement design.

---

## Guardrail Candidates (2 of max 2)

### Guardrail 1: architecture-spec-validator.sh

- **Script name:** `scripts/guardrails/architecture/architecture-spec-validator.sh`
- **What it checks:**
  1. Every OpenAPI spec file passes spectral lint (or basic YAML structure validation)
  2. Every SQL schema file includes `tenant_id` column on every CREATE TABLE
  3. Every SQL schema file includes at least one RLS policy definition
  4. NATS subject hierarchy follows documented pattern (`tenant.{tenant_id}.<domain>.<event>`)
  5. All context summaries are under 200 lines and include timestamp/run_id header
  6. Decision log entries have all required fields (run_id, type, timestamp, agent, phase, decision, rationale)
  7. No agent exceeds the 15-entry decision log limit
- **PASS/FAIL criteria:**
  - PASS: All 7 checks pass
  - FAIL: Any check fails; output identifies which check failed and which file(s) are non-compliant
- **Rationale:** All agents scored `guardrail_pass_rate = 1.0` by default because no guardrail scripts exist for the architecture phase. This script catches structural issues before review agents run, reducing review noise and freeing reviewers to focus on design-level concerns. The retrospective identified this as a LOW severity gap, but it undermines confidence in quality scores.

---

### Guardrail 2: assumption-tracker.sh

- **Script name:** `scripts/guardrails/architecture/assumption-tracker.sh`
- **What it checks:**
  1. Scans all context summary files in `docs/architecture/context/` for `ASSUMPTION` markers
  2. Reports each assumption with its source agent and target owner
  3. Checks whether a corresponding resolution exists in the decision log (tagged with `assumption-resolution`)
  4. Warns if any assumptions remain unresolved after Wave 2 checkpoint
- **PASS/FAIL criteria:**
  - PASS: Zero unresolved ASSUMPTION flags after Wave 2 checkpoint
  - WARN (not FAIL): Unresolved assumptions exist but are documented — architecture-lead must acknowledge
  - FAIL: Assumptions reference agents or domains that do not exist (indicates a bug)
- **Rationale:** 3 ASSUMPTION flags remained unresolved through the entire run. This guardrail creates visibility and accountability without blocking progress. It complements the architecture-lead prompt patch (Patch 6) by providing automated detection.

---

## Process Improvements

### 1. ASSUMPTION Resolution Checkpoint (HIGH impact, LOW effort)

**Change:** Add a mandatory step to architecture-lead's Wave 2 to Wave 3 transition: before launching review agents, read all context summaries, identify ASSUMPTION flags, and resolve them by consulting both the flagging agent's output and the owning agent's output.

**Rationale:** 3 unresolved ASSUMPTION flags were inherited by downstream phases. Resolution at the checkpoint takes minutes (the data is available from both agents' outputs) and prevents open questions from propagating.

**Implementation:** Covered by Patch 6 (architecture-lead prompt patch) + Guardrail 2 (assumption-tracker.sh).

---

### 2. Synthesis Phase Parallelization (MEDIUM impact, HIGH effort)

**Change:** Reduce the architecture-lead synthesis bottleneck (65% of wall clock time) by:
- **Option A (recommended):** Pre-define ARCHITECTURE.md section templates. Each Wave 2 agent writes a draft of its section (decomposition section, API section, infrastructure section, patterns section). Architecture-lead assembles, writes intro/summary/open-questions, and reconciles cross-references.
- **Option B:** Architecture-lead begins drafting during Wave 2 based on system-decomposer output, then updates after Wave 2 and Wave 3 complete.
- **Option C:** Incremental writing — each agent appends to a shared draft. Architecture-lead edits for consistency.

**Rationale:** Agent work (design + review) completed in 26 minutes total, but architecture-lead synthesis took ~109 minutes. This is a 4:1 ratio of orchestration to work. Option A reduces synthesis to assembly (lower cognitive load, faster completion) while preserving the lead's editorial authority.

**Implementation:** Requires modifying architecture-lead.md's synthesis step and adding a "draft your ARCHITECTURE.md section" instruction to each Wave 2 agent. This is a structural change that should be validated in the next run before being made permanent.

---

### 3. Review Finding Categorization (LOW impact, LOW effort)

**Change:** Instruct review agents to categorize each finding as one of: `design-flaw`, `missing-documentation`, `operational-readiness-gap`, or `over-engineering`. This enables more nuanced quality scoring in the metrics pipeline.

**Rationale:** The retrospective noted that both low-scoring agents (api-designer at 0.65, infrastructure-architect at 0.65) had legitimate defenses: many findings were documentation gaps or operational readiness items, not design flaws. Categorized findings would produce more accurate quality scores and better-targeted improvement actions.

**Implementation:** Add the categorization requirement to all simulated reviewer agent prompts. Update the metrics-collector to weight categories differently (design-flaw: 1.0, missing-documentation: 0.5, operational-readiness-gap: 0.7, over-engineering: 0.8).

---

## Safety Assessment

### Safe to Auto-Apply (appeared in 2+ reviews)

These improvements address findings that appeared across multiple independent reviewers, giving high confidence they are genuine issues rather than noise:

1. **Patch 1 (api-designer — OPA enforcement):** Flagged by security-architect (CRITICAL), tech-lead (noted), CTO (Risk R4). 3 reviewers. **Safe to auto-apply.**
2. **Patch 2 (api-designer — JWT lifecycle):** Flagged by security-architect (CRITICAL) and tech-lead. 2 reviewers. **Safe to auto-apply.**
3. **Patch 3 (infrastructure-architect — operational readiness):** Flagged by SRE (3 blockers) and CTO (Risk R3). 2 reviewers. **Safe to auto-apply.**
4. **Patch 4 (infrastructure-architect — deployment profiles):** Flagged by CTO, tech-lead, SRE, security (indirect). 4 reviewers. **Safe to auto-apply.**
5. **Patch 5 (pattern-advisor — YAGNI gate):** Flagged by CTO, tech-lead, SRE, product-owner (indirect). 4 reviewers. **Safe to auto-apply.**
6. **Patch 6 (architecture-lead — ASSUMPTION resolution):** Identified in retrospective coordination analysis. Supported by 3 documented ASSUMPTION flags. **Safe to auto-apply.**

### Require Human Review (novel patterns from first run)

These improvements are based on single-source observations or first-run patterns that lack trend confirmation:

1. **Patch 7 (system-decomposer — scope alignment):** Based on a single CTO blocker (B1). The scope conflict is real, but the patch instructs the agent to document conflicts rather than resolve them differently. **Low risk, but review recommended** since it touches the foundational Wave 1 agent.
2. **Patch 8 (simulated-sre — minimum review depth):** Based on timing analysis from a single run. The SRE produced 15 high-quality findings in 60 seconds — the concern may be unfounded. **Review recommended** — wait for trend data from run 2 before applying.
3. **Skill `/opa-policy-design`:** No existing skill covers this domain. The gap is real (CRITICAL finding), but the skill content needs design review. **Review recommended.**
4. **Process Improvement 2 (synthesis parallelization):** Structural change to architecture-lead workflow. **Review and pilot recommended** — try Option A in the next run as an experiment.
5. **Process Improvement 3 (review finding categorization):** Changes reviewer output format and metrics pipeline. **Review recommended** — validate categorization taxonomy with 1-2 reviewers first.
