---
name: feedback_pg_skills_ignored
description: >
  9 pg-* skills defining the entire data access pipeline were written but never referenced
  by any agent prompt. All generated code used ORM-style patterns instead. Root cause and
  remediation documented.
type: feedback
---

pg-* skills (pg-repository-crud, pg-querybuilder-dsl, pg-result-encoding, pg-crossjoin-worker,
pg-analytics-duckdb, pg-schema-conventions, pg-table-template, pg-migrations, pg-tenant-provisioning)
were ignored during code generation. The entire data layer was built as traditional ORM-style
repositories instead of the prescribed QueryStruct→Compile→scanToMaps→CrossJoin→EncodeColumnar pipeline.

**Why:** Skills are passive reference material — agents only read them if their prompt explicitly
references them. None of the 4 code-generating agents (code-generator, sdk-implementor,
migration-generator, component-designer) listed the pg-* skills. They referenced 3 deprecated
skills (postgres-patterns, postgresql-schema-design, postgresql-rls-migration) that described
outdated patterns (database-per-tenant, FK constraints allowed, TenantRouter per-tenant pools).

**Specific violations (run-3, 2026-03-27):**
1. All 28 repository files returned typed struct slices, not MsgPack bytes — zero used EncodeColumnar
2. 8 List() methods had NO pagination — returned entire tables unbounded
3. Zero repositories used QueryStruct DSL — all used raw hardcoded SQL
4. Zero Analytics() methods — DuckDB routing was dead code
5. Zero cross-join workers — no EntityResolver, no ResolveCrossJoins
6. Zero scanToMaps() helpers — all repos scanned into domain structs
7. 3 repositories used SQL JOINs (forbidden)
8. All 16 migrations: no :schema placeholder, no CONCURRENTLY, no COMMENT ON, no named constraints
9. QueryStruct implementation diverged from skill spec (different field names, inline DuckDB SET)
10. migration-generator prompt said "FOREIGN KEY constraints with ON DELETE" — directly contradicted CLAUDE.md

**Remediation applied (2026-03-27):**
- Deprecated 3 old skills with notices pointing to pg-* replacements
- Added pg-* skill references to 10 agent prompts (code-generator, sdk-implementor, migration-generator, data-model-designer, component-designer, simulated-senior-engineer, simulated-dba, code-reviewer, simulated-qa-engineer, database-architect, feature-design-guardian)
- Rewrote code-generator Section 5 (PostgreSQL Adapter) with full data pipeline spec
- Rewrote migration-generator Sections 3, 5, 6, 7 to remove FK/VARCHAR and add :schema/CONCURRENTLY/COMMENT ON
- Fixed data-model-designer "database-per-tenant" → "schema-per-tenant"
- Added LP-5 (Learned Pattern) to code-generator, sdk-implementor, migration-generator, component-designer
- Strengthened querybuilder-validation-check.sh: WARN→BLOCKER for MsgPack/QueryStruct violations, added List() return type check, unbounded query check, scanToMaps existence check, Analytics existence check
- Rewrote migration-check.sh: added :schema, CONCURRENTLY, COMMENT ON, named constraints, forbidden types checks
- Extended tenant-isolation-check.sh to scan src/ for AcquireForTenant usage, List return types, DELETE FROM, SQL JOINs

**How to apply:** When adding new skills in the future, ALWAYS wire them into the agent prompts
that generate code in that domain. Skills without agent references are invisible. Also add
corresponding guardrail checks so violations are caught even if agents drift.
