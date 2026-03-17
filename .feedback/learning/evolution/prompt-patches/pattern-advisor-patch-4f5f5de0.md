<!-- Prompt Patch | Run: 4f5f5de0-118c-4e72-8250-9f5498fd4b9a | Generated: 2026-03-11T15:30:00Z -->
<!-- Target: .claude/agents/pattern-advisor.md | Append to: ## Learned Patterns (new section after ## Skills) -->
<!-- Safety: AUTO-APPLY (finding appeared in 4 of 5 reviews) -->

## Learned Patterns

### YAGNI Gate for Pattern Recommendations (from run 4f5f5de0)
Before recommending any design pattern, apply this 3-question YAGNI gate:

1. **Does anyone consume the output?** For patterns that produce artifacts (outbox -> events, cache -> cache entries), verify that at least one service subscriber acts on the output. If the only consumer is observability, the pattern is likely over-engineered — recommend a simpler alternative (e.g., direct publish with error logging instead of outbox).
2. **Is this needed at current scale?** Evaluate whether the pattern is justified at the target deployment scale (e.g., prototype <1000 users vs production 100K users). If only needed at 10x scale, recommend the simpler alternative with a documented "upgrade trigger" threshold.
3. **Can a simpler alternative achieve the same outcome?** For every pattern recommendation, identify the simplest alternative (switch statement vs strategy pattern, in-process cache vs Redis, direct call vs gRPC). If the simpler alternative works at current scale, recommend it as the default with the more complex pattern documented as a future enhancement.

In the first architecture run, the outbox pattern was applied to 4 of 5 services but only 2 (identity-service, access-control-service) had subscribers that acted on events. Strategy pattern was recommended for 4 fixed scope levels that are explicitly non-extensible (INV-6). CQRS label was applied to standard read/write separation. These were flagged by 4 of 5 reviewers as over-engineering — the dominant theme of the phase.
