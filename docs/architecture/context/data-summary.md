<!-- Generated: 2026-03-16T10:30:00Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->

# Database Architecture Summary

## Architecture Decision: Database-Per-Tenant (Physical Isolation)

Each tenant gets a **dedicated PostgreSQL 16 database**. There are **NO `tenant_id` columns**
in any per-tenant table. Isolation is physical. The ONLY exception: `tenant-service` uses a
shared control-plane database for the tenant registry.

## Entity Inventory by Service

### identity-service (8 tables — per-tenant DB)
| Table | Primary Key | Key Fields |
|---|---|---|
| users | id UUID | email (UNIQUE), first_name, last_name, phone, avatar_url, password_hash, status (active/deactivated), location_id (logical FK), department_id (logical FK), last_login_at, created_by; generated tsvector column for FTS |
| sessions | id UUID | user_id (FK), token_hash (UNIQUE), ip_address, user_agent, last_activity_at, expires_at, invalidated_at |
| password_reset_tokens | id UUID | user_id (FK), token_hash (UNIQUE), expires_at, used_at |
| groups | id UUID | name (UNIQUE), description |
| user_role_assignments | id UUID | user_id (FK), role_id (logical ref), assigned_by — UNIQUE(user_id, role_id) |
| user_group_memberships | id UUID | user_id (FK), group_id (FK), assigned_by — UNIQUE(user_id, group_id) |
| group_role_assignments | id UUID | group_id (FK), role_id (logical ref), assigned_by — UNIQUE(group_id, role_id) |
| credential_audit_log | id UUID | user_id, event_type, ip_address, user_agent, metadata JSONB; append-only, SOC2 |
| outbox_events | id UUID | aggregate_id, event_type, nats_subject, payload JSONB, published_at |

### access-control-service (4 tables — per-tenant DB)
| Table | Primary Key | Key Fields |
|---|---|---|
| roles | id UUID | name (UNIQUE), description, is_seed, status (active/deactivated) |
| permissions | id UUID | role_id (FK), entity, action, scope (me/my_group/my_department/all) — UNIQUE(role_id, entity, action) |
| entity_action_catalog | id UUID | module, entity, action — UNIQUE(entity, action) — static seed data |
| outbox_events | id UUID | aggregate_id, event_type, nats_subject, payload JSONB, published_at |

**Seed roles (fixed UUIDs):**
- Admin: `00000000-0000-0000-0001-000000000001`
- Agent: `00000000-0000-0000-0001-000000000002`
- End-User: `00000000-0000-0000-0001-000000000003`

### org-structure-service (4 tables — per-tenant DB)
| Table | Primary Key | Key Fields |
|---|---|---|
| locations | id UUID | name, parent_id (self-FK RESTRICT), path (materialized), depth |
| departments | id UUID | name, parent_id (self-FK RESTRICT), path (materialized), depth |
| department_closures | (ancestor_id, descendant_id) PK | depth — closure table for ABAC my_department subtree |
| outbox_events | id UUID | aggregate_id, event_type, nats_subject, payload JSONB, published_at |

### notification-service (4 tables — per-tenant DB)
| Table | Primary Key | Key Fields |
|---|---|---|
| smtp_configurations | id UUID | host, port, username, password_encrypted BYTEA, sender_address, sender_name, tls_enabled, verified_at |
| email_templates | id UUID | name, event_type (UNIQUE), category (account/incident/asset), subject, body, is_enabled |
| delivery_records | id UUID | template_id (FK RESTRICT), recipient_email, event_type, subject_rendered, status (queued/sent/failed), error_message, sent_at, retry_count |
| outbox_events | id UUID | aggregate_id, event_type, nats_subject, payload JSONB, published_at |

### account-service (2 tables — per-tenant DB)
| Table | Primary Key | Key Fields |
|---|---|---|
| account_settings | id UUID | account_name, logo_url, primary_color (#RRGGBB), timezone, date_format — singleton |
| outbox_events | id UUID | aggregate_id, event_type, nats_subject, payload JSONB, published_at |

### tenant-service (3 tables — SHARED control-plane DB)
| Table | Primary Key | Key Fields |
|---|---|---|
| tenants | id UUID | name (UNIQUE), status (provisioning/active/suspended), db_host, db_port, db_name (UNIQUE), db_credentials_encrypted BYTEA, migration_version, provisioned_at |
| tenant_migration_log | id UUID | tenant_id (FK), migration_version, migration_name, direction (up/down), applied_at, duration_ms, status |
| outbox_events | id UUID | aggregate_id, event_type, nats_subject, payload JSONB, published_at |

## Multi-Tenancy: TenantDBResolver Pattern

- `tenant_id` extracted from Cognito JWT (API Gateway) or NATS message header (inter-service)
- Set in `context.Context` by Go middleware in every service
- `TenantDBResolver.ResolvePool(ctx)` returns `*pgxpool.Pool` for the tenant's dedicated DB
- **Lazy pool initialization**: pool created on first request; cached in-memory thereafter
- **PgBouncer** fronts each tenant's PostgreSQL (transaction mode, max 20 app connections)
- `tenant-service` resolves DB credentials via NATS request-reply `tenant.resolve`

## Event Outbox Pattern (All Services)

Every service has an `outbox_events` table. Workflow:
1. Domain change + outbox INSERT in the same DB transaction
2. Outbox poller reads `WHERE published_at IS NULL` (partial index for performance)
3. Publishes to NATS JetStream using `nats_subject` from the row
4. Sets `published_at = NOW()` on success
5. Purge job: delete rows where `published_at < NOW() - INTERVAL '7 days'`

## NATS KV Store Usage
- `kv.permission-cache.{user_id}` — resolved effective permissions per user (TTL 5 min)
- `kv.session-cache.{token_hash}` — active session data for fast validation (TTL mirrors expires_at)
- `kv.branding.{tenant_id}` — account branding for notification rendering (TTL 10 min)

## NATS Object Store Usage
- `os.account-logos` — tenant logo binaries; key: `{tenant_id}/{filename}`

## Custom Enum Types

| Type | Values |
|---|---|
| user_status | active, deactivated |
| credential_event_type | login_success, login_failed, logout, force_logout, password_changed, password_reset_requested, password_reset_completed |
| role_status | active, deactivated |
| permission_scope | me, my_group, my_department, all |
| template_category | account, incident, asset |
| delivery_status | queued, sent, failed |
| tenant_status | provisioning, active, suspended |

## Key Constraints

- `users.email` UNIQUE per tenant database (database enforces single-tenant scope)
- Soft-delete for users (status=deactivated) and roles (status=deactivated)
- Seed roles protected (is_seed=TRUE; application blocks DELETE)
- SMTP and tenant credentials encrypted at rest (BYTEA); never in API responses or logs
- Password reset tokens: SHA-256 hash stored, single-use (used_at), 1-hour expiry
- `delivery_records.template_id`: ON DELETE RESTRICT (prevents template deletion with active records)
- Closure table maintenance (department_closures) done at application layer, not DB triggers

## Output Files

- `docs/architecture/data/schemas/identity-service.sql`
- `docs/architecture/data/schemas/access-control-service.sql`
- `docs/architecture/data/schemas/org-structure-service.sql`
- `docs/architecture/data/schemas/notification-service.sql`
- `docs/architecture/data/schemas/account-service.sql`
- `docs/architecture/data/schemas/tenant-service.sql`
- `docs/architecture/data/multi-tenancy.md`
- `docs/architecture/data/migration-strategy.md`
- `docs/architecture/data/indexing.md`
- `docs/architecture/data/data-lifecycle.md`

## Revision History

- 2026-03-16T10:30:00Z (Run 858978e0): Complete rewrite. Database-per-tenant (no tenant_id
  columns anywhere, no RLS). tenant-service added with control-plane DB. C8/portal_configurations
  removed. outbox_events added to all 6 services. fixed UUIDs for seed roles. gen_random_uuid()
  replacing uuid_generate_v4(). delivery_records uses ON DELETE RESTRICT.
- 2026-03-10T05:18:00Z (Run 4f5f5de0): Initial summary. RLS-based isolation, tenant_id columns,
  5 services, portal_configurations included.
