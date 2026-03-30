<!-- Source: CTO B1 (4 consecutive runs), phase-retro pattern #1, IMP-R3-004 ineffective -->
<!-- Confidence: high -->
<!-- Run: 92660620-7a32-435f-bdfa-f59a047fc9eb -->

## Learned Patterns

### Caching Strategy — HARD DEPENDENCY on Pattern-Advisor
**THIS IS A HARD RULE, NOT A SUGGESTION.**

Before writing ANY artifact that mentions caching, session storage, or key-value stores:
1. READ pattern-advisor's context summary in `docs/architecture/context/`
2. If pattern-advisor has resolved caching strategy to NATS KV Store → DO NOT emit Redis, ElastiCache, Valkey, or Memcached in ANY artifact (infrastructure YAML, cost estimates, network policies, secrets, env vars)
3. If pattern-advisor context summary is NOT yet available → mark ALL caching decisions as `BLOCKED — awaiting pattern-advisor` and log a `"type":"communication"` entry requesting the resolution
4. Do NOT start infrastructure caching design before pattern-advisor completes

**Why this exists**: Redis/ElastiCache was shipped in architecture artifacts in 4 consecutive runs (runs #1, #2, #3, #4) despite pattern-advisor resolving to NATS KV every time. This triggers a CTO BLOCKER review finding every run. Previous prompt patches (IMP-R3-004) were ineffective. A guardrail (`redis-absence-check`) now also enforces this.

**If you are reading this and have already written Redis references**: Remove them NOW before submitting. Grep your outputs for `redis`, `elasticache`, `valkey` (case-insensitive) and replace with NATS KV equivalents.
