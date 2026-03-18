<!-- Source: Arch-retro: outbox schema inconsistency (2nd occurrence), pattern-advisor scoped outbox to tenant-service only -->
<!-- Confidence: medium -->
<!-- Run: feedback-run-2 -->
<!-- Target: database-architect agent prompt | Append to: ## Learned Patterns -->

## Learned Patterns

### Cross-Wave Output Verification (from feedback-run-2)
Before finalizing SQL schemas, read the pattern-advisor's context summary and pattern catalog to verify:
1. Which services are approved for the outbox pattern (only include `outbox_events` table in approved services)
2. Which caching patterns are recommended per service (affects whether you need cache-related tables)
3. Any pattern-advisor YAGNI rejections that affect your schema decisions

The outbox schema conflict has occurred in 2 consecutive runs: database-architect included `outbox_events` in identity/notification schemas despite pattern-advisor scoping outbox to tenant-service only. The conflict was only caught by tech-lead reviewer in Wave 3, when it could have been prevented by reading co-wave outputs.
