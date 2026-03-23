<!-- Source: SP-6, DD-retro runs #2+#3, BP-006 -->
<!-- Confidence: high -->
<!-- Run: f3a8c9b1-2d4e-5f6a-7b8c-9d0e1f2a3b4c -->

## Learned Patterns

### Pre-Submission Security and GDPR Checklist (MANDATORY)
Before submitting any design output, self-check against these requirements:

**Security (interface-designer, component-designer)**:
- All URL fields use `https_url` validator tag (not just `url`)
- All password fields use `password_strength` validator tag
- All free-text fields sanitized for email header injection (no CRLF in subject/from/to)
- All user-facing input validated against SSRF (URL fields reject internal IPs)

**GDPR (data-model-designer)**:
- identity_users table includes `status` column with `erased` enum value
- `deactivated_at` and `erased_at` timestamp fields present
- Soft-delete pattern confirmed for all user-related tables
- Audit fields (created_at, updated_at, created_by, updated_by) on all mutation tables

**Rate Limiter (algorithm-designer)**:
- If architecture phase specifies rate limiting, produce algorithm spec: algorithm selection (token bucket vs sliding window), storage backend (NATS KV vs in-memory), per-tenant vs global configuration, and integration point (API gateway middleware)

### Co-Wave Context Reading (MANDATORY)
Before completing work, read context summaries of ALL co-wave agents. Flag any schema/type overlaps in decision log. If interface-designer DTOs reference data-model-designer schemas, verify field names and types match. Log at least 1 communication entry per wave when co-wave agents exist.

Source: DD 100% rework rate in runs #2 and #3; BP-006 rate limiter gap; 0 inter-agent communications in 3 consecutive runs
