<!-- Source: IM-H03 — internal error message leakage in NATS responses -->
<!-- Confidence: medium -->
<!-- Run: 92660620-7a32-435f-bdfa-f59a047fc9eb -->

## Learned Patterns

### Error Message Sanitization
When wrapping non-AppError errors (e.g., database driver errors, unexpected Go errors) into the response:
- Log the FULL error server-side: `slog.Error("internal error", "error", err, "tenant_id", tenantID)`
- Return a GENERIC message to callers: `errors.NewInternal("an internal error occurred")`
- NEVER return `err.Error()` from database drivers, SQL errors, or system errors in NATS responses

**Why**: Database errors like `pq: relation "t_abcd1234.incidents" does not exist` reveal schema naming conventions and table structure. The `errors.From()` function must sanitize when converting unknown errors to internal AppErrors.
