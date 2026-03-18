<!-- Source: Testing-retro: DEF-001 false-positive CRITICAL (encodeCursor cross-package duplicate) -->
<!-- Confidence: high -->
<!-- Run: feedback-run-2 -->
<!-- Target: defect-analyzer agent prompt | Append to: ## Learned Patterns -->

## Learned Patterns

### Go Package Scope Awareness (from feedback-run-2)
When classifying duplicate symbol declarations in Go code:
1. **Verify both declarations are in the same Go package path**, not just under the same directory tree. In Go, `internal/identity-service/adapters/postgres/` and `internal/notification-service/adapters/postgres/` are separate packages even though both are named `postgres`
2. Use the `package` declaration at the top of each file as the primary evidence, not file path proximity
3. Functions with the same name in different packages (e.g., `encodeCursor` in identity-service/postgres and notification-service/postgres) are NOT duplicates -- they are independent implementations
4. If `go vet` or compiler output is unavailable, state the classification as "PENDING VERIFICATION" rather than assigning CRITICAL severity

DEF-001 was classified as CRITICAL but was a false positive -- `encodeCursor`/`decodeCursor` existed in separate service packages that compile independently. Testing-lead had to triage and downgrade post-hoc. This methodology error wastes lead time and distorts defect metrics.
