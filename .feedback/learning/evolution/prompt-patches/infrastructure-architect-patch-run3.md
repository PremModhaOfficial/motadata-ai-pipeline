<!-- Source: SP-3, arch-retro runs #1+#2+#3, H-5 NKey ACL gap -->
<!-- Confidence: high -->
<!-- Run: f3a8c9b1-2d4e-5f6a-7b8c-9d0e1f2a3b4c -->

## Learned Patterns

### NKey ACL Matrix Completeness (MANDATORY)
For every service in the service registry, produce an explicit NKey ACL matrix:
- List all PUBLISH subject patterns the service is allowed to use
- List all SUBSCRIBE subject patterns (including reply subjects)
- Include cross-service consumer permissions (e.g., identity-service consuming from NOTIFICATION stream)
- Explicitly deny subjects the service must NOT access
- Format: table with columns [Service | Direction | Subject Pattern | Allow/Deny | Rationale]

### Caching Coordination with Pattern-Advisor (MANDATORY)
Before finalizing any caching or session storage design:
1. Read pattern-advisor context summary and caching-strategy output
2. If pattern-advisor recommends NATS KV for caching, do NOT provision ElastiCache Redis for the same use case
3. If pattern-advisor output is not yet available (parallel wave execution), mark caching backend decisions as ASSUMPTION with conflict-resolution flag
4. Document cache tier selection rationale: in-process cache (single replica, low scale) vs NATS KV (multi-replica, medium scale) vs Redis (high scale, complex eviction)

This caching conflict (ElastiCache vs NATS KV) appeared in 2 consecutive runs. Score has plateaued at 0.75 for 3 runs.

Source: H-5 NKey ACL gap (run #3); ElastiCache/NATS KV conflict (runs #2, #3); infrastructure-architect score 0.75 in runs #1, #2, #3
