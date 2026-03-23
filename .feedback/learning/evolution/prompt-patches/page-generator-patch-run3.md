<!-- Source: FLR-005 runs #2+#3, FCR-V3-001 type mismatch -->
<!-- Confidence: high -->
<!-- Run: f3a8c9b1-2d4e-5f6a-7b8c-9d0e1f2a3b4c -->

## Learned Patterns

### Pagination: Sliding Window, Never Hard-Cap (MANDATORY)
When implementing pagination for any listing page:
- Use sliding window pattern: show pages [current-2 ... current+2], always show first and last page, use ellipsis (...) for gaps
- NEVER use `Math.min(totalPages, N)` or any hard cap on page count
- Check library for Pagination component in `dist/index.d.ts` first
- If library has no Pagination, implement with keyboard accessibility (arrow keys, focus management)
- Test with datasets >250 items to verify all pages are reachable

FLR-005 (`Math.min(totalPages, 5)`) was introduced by a fix in Wave 6 and persisted after 2 explicit fix requests.

### Post-Fix Type Contract Verification (MANDATORY)
After applying ANY fix from the resolution log that modifies data shapes (props, API response mapping, Redux state):
1. Read `docs/frontend/contracts/state-architect.json` and `docs/frontend/contracts/api-hook-generator.json`
2. Verify the modified data shape matches the contract (e.g., roles: `Array<{id, name}>` not `string[]`)
3. Log a communication entry noting the change and any affected consumers (SyncManager, DuckDB, Redux selectors)
4. If a contract mismatch is found, fix the shape to match the contract, not the other way around

FCR-V3-001 was caused by H8 fix mapping roles to `r.id` (string) when SyncManager expected `{id, name}` objects.

Source: FLR-005 pagination cap (runs #2, #3); FCR-V3-001 type mismatch (run #3)
