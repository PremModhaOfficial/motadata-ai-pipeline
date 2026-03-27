<!-- Source: IM-002 (BLOCKER), IM-H01, IM-H02, IM-009, IM-010 -->
<!-- Confidence: high -->
<!-- Run: 92660620-7a32-435f-bdfa-f59a047fc9eb -->

## Learned Patterns

### Tenant Schema Derivation — Use SDK Only
NEVER derive tenant schema names locally in service code. Three incorrect patterns were observed in run #4:
- **Anti-pattern 1**: `"t_" + tenantID[:8]` — panics on short input, no hex validation (incident-config)
- **Anti-pattern 2**: `"t_" + parts[1]` — raw NATS subject segment, produces invalid schema names (incident-collab)
- **Anti-pattern 3**: Strip dashes + take first 8 chars — no hex validation, allows uppercase (incident-core)

**Correct pattern**: Always use `tenant.SchemaFromTenantID()` or `tenant.SchemaResolver.Resolve()` from `pkg/sdk/tenant`. The SDK validates the strict `t_[0-9a-f]{8}` pattern. If the SDK function does not exist, create it — do NOT implement schema derivation inline in each service.

For `SET LOCAL search_path`, always use `tenant.SetSearchPath()` from the SDK which calls `isValidSchemaName()`. Never use `fmt.Sprintf("SET LOCAL search_path TO %q", schemaName)` — `%q` does NOT validate the schema pattern.
