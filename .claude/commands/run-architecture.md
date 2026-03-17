---
name: run-architecture
description: Launch the full Architecture Design agent fleet. Reads requirements and produces the foundational architecture document with service decomposition, API contracts, infrastructure topology, data architecture, and design patterns.
---

Execute the Architecture Design phase for the platform.

## Prerequisites
Verify that `docs/requirements/` exists and contains at least one requirements specification file.

## Pre-Flight Checks
1. Read ALL files in `docs/requirements/` to confirm input is available
2. Check if `docs/architecture/state/run-manifest.json` exists:
   - If it exists and `status` is `"in-progress"` → **resume from the last completed checkpoint** (skip completed waves)
   - If it exists and `status` is `"completed"` → archive it to `docs/architecture/state/runs/<run_id>/manifest.json`, then start fresh
   - If it does not exist → start fresh
3. Check for previous feedback in `.feedback/learning/knowledge-base/` and `.feedback/learning/improvement-plan.md` — pass relevant learned patterns to agents when spawning them
4. Ensure all required directories exist:
   - `docs/architecture/context/`
   - `docs/architecture/decisions/`
   - `docs/architecture/state/`
   - `docs/architecture/decomposition/`
   - `docs/architecture/api/`
   - `docs/architecture/infrastructure/`
   - `docs/architecture/data/`
   - `docs/architecture/patterns/`
   - `docs/architecture/reviews/`

## Manifest Creation
Generate a new `run_id` (UUID v4) and create `docs/architecture/state/run-manifest.json`:
```json
{
  "run_id": "<uuid>",
  "status": "in-progress",
  "started_at": "<ISO-8601>",
  "waves": {
    "wave1": {
      "status": "pending",
      "agents": {
        "system-decomposer": { "status": "pending", "started_at": null, "completed_at": null, "outputs": [], "retries": 0 }
      }
    },
    "wave2": {
      "status": "pending",
      "agents": {
        "api-designer": { "status": "pending", "started_at": null, "completed_at": null, "outputs": [], "retries": 0 },
        "infrastructure-architect": { "status": "pending", "started_at": null, "completed_at": null, "outputs": [], "retries": 0 },
        "database-architect": { "status": "pending", "started_at": null, "completed_at": null, "outputs": [], "retries": 0 },
        "pattern-advisor": { "status": "pending", "started_at": null, "completed_at": null, "outputs": [], "retries": 0 }
      }
    },
    "wave3": {
      "status": "pending",
      "agents": {
        "simulated-cto": { "status": "pending", "started_at": null, "completed_at": null, "outputs": [], "retries": 0 },
        "simulated-security-architect": { "status": "pending", "started_at": null, "completed_at": null, "outputs": [], "retries": 0 },
        "simulated-sre": { "status": "pending", "started_at": null, "completed_at": null, "outputs": [], "retries": 0 },
        "simulated-tech-lead": { "status": "pending", "started_at": null, "completed_at": null, "outputs": [], "retries": 0 },
        "simulated-product-owner": { "status": "pending", "started_at": null, "completed_at": null, "outputs": [], "retries": 0 }
      }
    }
  },
  "iteration_count": 0,
  "max_iterations": 2,
  "gaps": [],
  "unresolved_blockers": [],
  "completed_at": null
}
```

Log a lifecycle entry to `docs/architecture/decisions/decision-log.jsonl`:
```json
{"run_id":"<uuid>","type":"lifecycle","timestamp":"<ISO>","agent":"architecture-lead","event":"started","wave":"0","outputs":["docs/architecture/state/run-manifest.json"],"duration_seconds":0,"error":null}
```

## Event-Driven Gate (NON-NEGOTIABLE)
Before spawning any agent, enforce the NATS-only mandate:
- ALL inter-service communication MUST use NATS JetStream (pub/sub, request-reply, KV store, object store)
- NO HTTP between services — HTTP is ONLY for API Gateway to external clients
- NO gRPC anywhere — all inter-service RPC patterns use NATS request-reply
- AsyncAPI 2.6 is the PRIMARY contract format (OpenAPI 3.1 for API Gateway external endpoints ONLY)
- Every state change MUST publish a domain event to NATS
- No service imports another service's package — services communicate ONLY via NATS messages

Pass this constraint explicitly to EVERY agent in its task description. In Wave 3, instruct all 5 reviewers to flag any HTTP or gRPC inter-service communication as a CRITICAL blocker.

## Execution Plan

### Wave 1 (Sequential — foundational, must complete before Wave 2)
1. Update manifest: set `wave1.status` to `"in-progress"`, set `system-decomposer.status` to `"in-progress"` with `started_at` timestamp
2. Spawn `system-decomposer` as a teammate:
   - Task: "System Decomposition" — decompose requirements into bounded contexts and event-driven services communicating exclusively via NATS JetStream
   - Pass the `run_id` in the task description
   - Pass the Event-Driven Gate constraints
3. Wait for completion
4. On completion: update manifest with `system-decomposer.status` = `"completed"`, `completed_at`, and `outputs` list. Set `wave1.status` = `"completed"`
5. On failure: log lifecycle `"event":"failed"`. If `retries` < 1, increment `retries`, set status to `"retrying"`, archive previous outputs with `.prev` suffix, and re-spawn. If `retries` >= 1, set status to `"failed"` — this is a **BLOCKER**, the run cannot continue without decomposition. Log and HALT.
6. Verify `docs/architecture/context/decomposition-summary.md` exists before proceeding

**Post-Wave 1 Telemetry**: Spawn `metrics-collector` to collect telemetry for architecture phase Wave 1.

### Wave 2 (Parallel — depends on Wave 1 context)
1. Update manifest: set `wave2.status` to `"in-progress"`, all Wave 2 agents to `"in-progress"` with `started_at`
2. Spawn order (contested domains): spawn `database-architect` first (owns entity schemas), then immediately spawn the other 3 in parallel. Instruct `api-designer` to check for `data-summary.md` before finalizing DTOs — if not yet available, write draft DTOs marked as `ASSUMPTION — pending database-architect confirmation`
3. Pass the `run_id` and Event-Driven Gate constraints to ALL agents:
   - `database-architect`: "Database Architecture" — design PostgreSQL schemas with database-per-tenant isolation, indexes, constraints. No cross-service direct DB calls — use NATS events for cross-service data needs
   - `api-designer`: "API & Contract Design" — design NATS subjects, AsyncAPI 2.6 contracts for ALL inter-service communication, OpenAPI 3.1 for API Gateway external endpoints ONLY. No REST/HTTP between services
   - `infrastructure-architect`: "Infrastructure Architecture" — design NATS stream/consumer topology, AWS EKS layout, Kubernetes networking. No gRPC infrastructure
   - `pattern-advisor`: "Pattern Recommendations" — recommend event-driven patterns only for inter-service flows

**Wave 2 Coordination:**
- Monitor inbox for completion messages, cross-agent coordination requests, ESCALATION or CONFLICT messages
- Resolve conflicts per the Conflict Resolution Protocol (CLAUDE.md rule #8) using the Ownership Matrix (rule #7)
- Timeout handling: if an agent has not completed after all others have finished, check for partial output. If partial output exists, mark as `"degraded"`. If no output, attempt 1 retry. On second failure, mark `"failed"` and proceed
- Relay protocol: summarize between agents — include file paths so agents can read details themselves
- Update manifest after each agent completes

**Wave 2 Completion Assessment:**
- REQUIRED: `system-decomposer` (Wave 1) completed (already verified)
- REQUIRED: At least 2 of 4 Wave 2 agents completed
- If fewer than 2 completed → HALT the run, update manifest `status` to `"failed"`, log the failure
- Set `wave2.status` to `"completed"` (or `"degraded"` if any agents failed). List missing outputs as `"gaps"` in manifest

**Post-Wave 2 Telemetry**: Spawn `metrics-collector` to collect telemetry for architecture phase Wave 2.

### Wave 3 (Parallel — READ-ONLY reviewers)
1. Update manifest: set `wave3.status` to `"in-progress"`, all Wave 3 agents to `"in-progress"` with `started_at`
2. Spawn all 5 review agents in parallel. Pass the `run_id` and instruct each to flag any HTTP or gRPC inter-service communication as a CRITICAL blocker:
   - `simulated-cto`: "CTO Review" — strategic alignment, cost, scalability
   - `simulated-security-architect`: "Security Review" — threat modeling, auth, data protection, NATS security
   - `simulated-sre`: "SRE Review" — operational readiness, observability, incident response
   - `simulated-tech-lead`: "Tech Lead Review" — implementation feasibility, code quality, Go best practices
   - `simulated-product-owner`: "Product Review" — requirements coverage, user impact, feature completeness
3. If any Wave 2 outputs are missing, include a note in each reviewer's task: "The following outputs are unavailable: [list]. Assess impact of these gaps."
4. Review agents write ONLY to `docs/architecture/reviews/` — they NEVER modify design artifacts

**Wave 3 Collection:**
- Read all review files from `docs/architecture/reviews/`
- Identify: blockers that must be resolved, major concerns needing design changes, minor suggestions to note
- Update manifest with Wave 3 completion status

**Post-Wave 3 Telemetry**: Spawn `metrics-collector` to collect telemetry for architecture phase Wave 3.

## Iteration / Rework Cycle (MAX 2 ITERATIONS)
Check `iteration_count` in the manifest:

**If `iteration_count >= max_iterations`:**
- Log all unresolved blockers as open questions in the manifest
- Proceed to Synthesis
- Do NOT re-assign any more tasks

**If `iteration_count < max_iterations` AND reviews identify blockers:**
1. Increment `iteration_count` in the manifest
2. Cleanup before retry: for each agent being re-run, rename its context summary with `.prev` suffix (e.g., `api-summary.md` → `api-summary.md.prev`)
3. Re-assign specific tasks to the relevant Wave 2 agent with review feedback as input
4. Collect updated outputs
5. Update manifest with new outputs
6. Return to Wave 3 Collection to re-evaluate

## Synthesis
Write the final architecture document to `docs/architecture/ARCHITECTURE.md` incorporating:
- System decomposition and service boundaries
- API contracts and communication patterns (NATS-only inter-service, HTTP only at API Gateway)
- Infrastructure topology (NATS JetStream streams/consumers, EKS, Kubernetes networking)
- Data architecture (PostgreSQL schemas, database-per-tenant isolation, indexes)
- Applied design patterns (event-driven patterns for all inter-service flows)
- Security posture
- Operational readiness
- **Gaps and degraded outputs** (if any agents failed)
- **Open questions and unresolved review blockers**
- **Known risks** from review feedback

Output size limit: `ARCHITECTURE.md` MUST be under 800 lines. If more detail is needed, split into appendix files and reference them from the main document.

## Shutdown Protocol
1. Update manifest: set `status` to `"completed"`, set `completed_at` timestamp
2. Log a lifecycle entry:
   ```json
   {"run_id":"<uuid>","type":"lifecycle","timestamp":"<ISO>","agent":"architecture-lead","event":"completed","wave":"final","outputs":["docs/architecture/ARCHITECTURE.md"],"duration_seconds":"<total>","error":null}
   ```
3. Spawn `phase-retrospector` with: `"Run retrospective for architecture phase. Run ID: <run_id>. Phase: architecture."`
4. Wait for completion — include retrospective findings in the lifecycle completion log
5. Request shutdown of all teammates
6. Write final decision summary

## Rules
- Follow ALL rules in CLAUDE.md (rules #1–#12 and Tech Stack Constraints)
- The lead agent is `architecture-lead` — it orchestrates all other agents
- Every agent logs decisions to `docs/architecture/decisions/decision-log.jsonl`
- Every agent writes context summary to `docs/architecture/context/`
- Every agent follows the startup/completion/failure protocols from the Agent Creation Guide
- Review agents (Wave 3) are READ-ONLY — they write ONLY to `docs/architecture/reviews/`
- Ownership Matrix (CLAUDE.md rule #7) governs domain ownership and conflict resolution
- Maximum 1 retry per agent, maximum 2 iteration rounds for the review-rework cycle
- Wave 2 requires at least 2 of 4 agents to complete for the phase to proceed
- The Event-Driven Gate is NON-NEGOTIABLE — any inter-service HTTP or gRPC is a CRITICAL blocker
