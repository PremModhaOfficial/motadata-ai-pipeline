<!-- Generated: 2026-03-16T10:21:00Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->

# Migration Strategy

## Tooling: golang-migrate

All services use [golang-migrate](https://github.com/golang-migrate/migrate) with the
`pgx/v5` driver. Each service manages its own migration files. With database-per-tenant
isolation, migrations must run across every tenant database as part of the provisioning
and upgrade flows.

## File Structure

```
src/services/
  identity-service/migrations/
    000001_create_types.up.sql
    000001_create_types.down.sql
    000002_create_users.up.sql
    000002_create_users.down.sql
    000003_create_sessions.up.sql
    ...
  access-control-service/migrations/
    000001_create_types.up.sql
    000001_create_types.down.sql
    000002_create_roles.up.sql
    ...
  org-structure-service/migrations/
  notification-service/migrations/
  account-service/migrations/
  tenant-service/migrations/     ← control-plane DB only
```

## Naming Convention

```
{version}_{description}.{direction}.sql
```

- `version`: 6-digit zero-padded sequential integer (e.g., `000001`, `000012`)
- `description`: snake_case description (e.g., `create_users`, `add_search_vector_to_users`)
- `direction`: `up` (apply) or `down` (rollback)

## Migration Rules

1. **Every up has a down**: Each `.up.sql` MUST have a `.down.sql` that fully reverses it.
2. **Immutable once applied**: Never modify a migration that has been applied to any environment. Create a new migration instead.
3. **One concern per file**: Each migration addresses a single logical change (one table, one index, one constraint). Keeps rollbacks granular.
4. **Idempotent seed data**: Seed data uses `INSERT ... ON CONFLICT DO NOTHING`. Safe to re-run.
5. **Transaction wrapping**: golang-migrate wraps each file in a transaction by default. For DDL that cannot run in a transaction (e.g., `CREATE INDEX CONCURRENTLY`), prefix the file with `-- migrate:no-transaction`.

## Zero-Downtime Pattern (Additive First)

Schema changes follow two phases to avoid breaking running application instances:

**Phase 1 — backward-compatible (deploy migration before code):**
- Add new columns as nullable or with a default value
- Create new tables
- Add new indexes with `CONCURRENTLY` (use `-- migrate:no-transaction`)
- Add new constraints with `NOT VALID` (deferred validation)

**Phase 2 — cleanup (deploy after all replicas updated):**
- Drop old columns
- Remove deprecated indexes
- Validate deferred constraints: `ALTER TABLE ... VALIDATE CONSTRAINT ...`

Example — adding a column safely:
```sql
-- 000010_add_timezone_to_users.up.sql
ALTER TABLE users ADD COLUMN timezone VARCHAR(50) NOT NULL DEFAULT 'UTC';

-- 000010_add_timezone_to_users.down.sql
ALTER TABLE users DROP COLUMN timezone;
```

## Per-Service Migration Sequence

### identity-service
1. `000001_create_types` — user_status, credential_event_type ENUMs
2. `000002_create_function_set_updated_at` — trigger function
3. `000003_create_users` — users table + triggers + indexes
4. `000004_create_sessions` — sessions table + indexes
5. `000005_create_password_reset_tokens` — table + indexes
6. `000006_create_groups` — groups table + trigger + indexes
7. `000007_create_user_role_assignments` — table + indexes
8. `000008_create_user_group_memberships` — table + indexes
9. `000009_create_group_role_assignments` — table + indexes
10. `000010_create_credential_audit_log` — table + indexes
11. `000011_create_outbox_events` — outbox table + indexes

### access-control-service
1. `000001_create_types` — role_status, permission_scope ENUMs
2. `000002_create_function_set_updated_at` — trigger function
3. `000003_create_roles` — roles table + trigger + indexes
4. `000004_create_entity_action_catalog` — table + indexes
5. `000005_create_permissions` — permissions table + indexes
6. `000006_create_outbox_events` — outbox table + indexes
7. `000007_seed_entity_action_catalog` — INSERT ON CONFLICT DO NOTHING
8. `000008_seed_roles_and_permissions` — seed roles + default permissions

### org-structure-service
1. `000001_create_function_set_updated_at` — trigger function
2. `000002_create_locations` — locations table + trigger + indexes
3. `000003_create_departments` — departments table + trigger + indexes
4. `000004_create_department_closures` — closure table + indexes
5. `000005_create_outbox_events` — outbox table + indexes

### notification-service
1. `000001_create_types` — template_category, delivery_status ENUMs
2. `000002_create_function_set_updated_at` — trigger function
3. `000003_create_smtp_configurations` — table + trigger
4. `000004_create_email_templates` — table + trigger + indexes
5. `000005_create_delivery_records` — table + indexes
6. `000006_create_outbox_events` — outbox table + indexes
7. `000007_seed_email_templates` — INSERT ON CONFLICT DO NOTHING

### account-service
1. `000001_create_function_set_updated_at` — trigger function
2. `000002_create_account_settings` — table + trigger
3. `000003_create_outbox_events` — outbox table + indexes
4. `000004_seed_account_settings` — INSERT default row ON CONFLICT DO NOTHING

### tenant-service (control-plane database)
1. `000001_create_types` — tenant_status ENUM
2. `000002_create_function_set_updated_at` — trigger function
3. `000003_create_tenants` — tenants table + trigger + indexes
4. `000004_create_tenant_migration_log` — migration audit table + indexes
5. `000005_create_outbox_events` — outbox table + indexes

## Multi-Tenant Migration Execution (Coordinated)

### Scenario 1: New Tenant Provisioning

When `tenant-service` provisions a new tenant database, it must apply ALL migrations for
ALL 5 per-tenant services in one coordinated run before marking the tenant `active`.

```
tenant-service provisioning worker:
  for each service in [identity, access-control, org-structure, notification, account]:
    resolve migration path = src/services/{service}/migrations/
    run golang-migrate up to latest on new tenant DB
    on failure:
      rollback: DROP DATABASE tenant_{tid}
      publish: tenant.{tid}.tenant.provisioning.failed
      STOP
  update tenants.migration_version = latest_version
  update tenants.status = 'active'
  insert outbox_event: tenant.provisioned
```

### Scenario 2: Rolling Schema Upgrade (Existing Tenants)

When a new migration is released, `tenant-service` coordinates applying it across all active
tenant databases using bounded concurrency to avoid overloading PostgreSQL.

```go
func applyMigrationToAllTenants(
    ctx context.Context,
    tenants []Tenant,
    svcName string,
    migrationsPath string,
) error {
    sem := make(chan struct{}, 10) // max 10 concurrent migrations
    var wg sync.WaitGroup
    var mu sync.Mutex
    var errs []error

    for _, t := range tenants {
        wg.Add(1)
        go func(tenant Tenant) {
            defer wg.Done()
            sem <- struct{}{}
            defer func() { <-sem }()

            if err := runMigrationsUp(ctx, tenant.DSN(), migrationsPath); err != nil {
                mu.Lock()
                errs = append(errs, fmt.Errorf("tenant %s: %w", tenant.ID, err))
                mu.Unlock()
                return
            }
            logMigrationSuccess(ctx, tenant.ID, svcName)
        }(t)
    }
    wg.Wait()
    return errors.Join(errs...)
}
```

Failed tenant migrations are logged in `tenant_migration_log` with status='failed' and
can be retried without affecting other tenants.

### Migration Runner (Startup Mode)

For prototype/development: each service can apply its own migrations on startup, but ONLY
if it can resolve its tenant database from the TenantDBResolver. In production, the
`tenant-service` provisioning worker is the authoritative migration runner.

## Rollback Procedure

1. Identify the failing migration version (check `schema_migrations` table in failing DB)
2. Run: `migrate -path ./migrations -database $DSN down 1` on affected tenant database(s)
3. Log the rollback in `tenant_migration_log`
4. Fix the migration (create new migration — do NOT modify the rolled-back one)
5. Apply corrected migration

Rollback limitations:
- `DROP TABLE` — down migration should warn and require manual data recovery
- Data transformations — down migration must be manually verified for data loss
- Seed data — down migration should use `DELETE WHERE` with exact seed data predicates

## Revision History

- 2026-03-16T10:21:00Z (Run 858978e0): Full rewrite. Added tenant-service control-plane
  migrations. Removed portal_configurations. Added outbox_events to all services. Updated
  migration sequences to remove uuid-ossp (gen_random_uuid built-in in PG16). Added
  multi-tenant coordinated migration patterns with bounded concurrency.
- 2026-03-10T05:16:00Z (Run 4f5f5de0): Initial migration strategy. uuid-ossp extension,
  5 services.
