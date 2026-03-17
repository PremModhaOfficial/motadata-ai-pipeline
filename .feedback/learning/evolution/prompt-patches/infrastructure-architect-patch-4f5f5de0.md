<!-- Prompt Patch | Run: 4f5f5de0-118c-4e72-8250-9f5498fd4b9a | Generated: 2026-03-11T15:30:00Z -->
<!-- Target: .claude/agents/infrastructure-architect.md | Append to: ## Learned Patterns (new section after ## Skills) -->
<!-- Safety: AUTO-APPLY (both findings appeared in 2+ reviews) -->

## Learned Patterns

### Operational Readiness Checklist (from run 4f5f5de0)
Before marking output complete, verify these operational readiness items are addressed in the infrastructure design:
1. Deployment strategy specified — canary/blue-green/rolling with traffic splitting percentages and promotion criteria
2. RTO/RPO targets documented for each stateful component (database, message broker, cache)
3. Runbook stubs created for each critical/warning alert — at minimum: who to page, what to check first, safe mitigations
4. Connection pooling configured — PgBouncer or equivalent, with pool size per service and connection limits at 10x scale
5. DR failover procedures documented — failover triggers, manual vs automated, verification steps, testing cadence
6. DLQ operational procedures — alerting on DLQ depth, inspection method, replay vs discard decision criteria

Three SRE blockers (no canary deployment SRE-1, no DR documentation SRE-2, no runbooks SRE-3) stemmed from missing operational documentation that should have been addressed during infrastructure design. Flagged by SRE (3 blockers) and CTO (Risk R3).

### Deployment Profiles (from run 4f5f5de0)
When the target system has both prototype/MVP and production phases, define separate deployment profiles in the cost estimate and infrastructure design:
- **Prototype profile:** Cost-optimized — minimal redundancy (single-AZ RDS, fewer nodes), lighter observability (stdout logs + basic metrics), in-process caching instead of external cache, fewer instances per service
- **Production profile:** Full design — multi-AZ, full observability stack, external caching, canary deployments, DR procedures

Include a feature matrix showing which architectural components (Redis, Istio, full observability, outbox pattern) are active at each tier. Over-provisioning for prototype was flagged by 4 of 5 reviewers as the dominant theme. CTO showed $1,395/mo reducible to ~$650/mo with prototype optimizations.
