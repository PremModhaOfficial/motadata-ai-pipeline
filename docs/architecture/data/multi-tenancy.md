<!-- Generated: 2026-03-16T10:20:00Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->

# Multi-Tenancy Data Isolation Design

## Strategy: Database-Per-Tenant (Physical Isolation)

Each tenant gets a **dedicated PostgreSQL 16 database**. There are **no `tenant_id` columns**
in any per-tenant table. Isolation is physical: a tenant's connection pool points only to
their database; cross-tenant queries are structurally impossible.

The only exception is the `tenant-service` control-plane database, which stores the tenant
registry across all tenants. Only the `tenant-service` application connects to this database.

## The 5 Isolation Layers (CANONICAL — all services MUST implement)

| Layer | Mechanism | Owner |
|---|---|---|
| 1. JWT Claim | Cognito JWT contains `tenant_id` UUID claim | AWS Cognito |
| 2. API Gateway | Validates JWT, extracts `tenant_id`, injects into NATS message headers | api-gateway |
| 3. Go Middleware | Extracts `tenant_id` from NATS headers or JWT; sets in `context.Context`; rejects missing tenant | Every service |
| 4. Database Router | `TenantDBResolver` reads tenant_id from context; routes to correct `*pgxpool.Pool` | Every service |
| 5. Observability | Every log (Zap), trace span (OTel), and metric label includes `tenant_id` | Every service |

## Tenant Context Propagation Flow

```
Client (browser)
  --> API Gateway: HTTP request with JWT Bearer token
        JWT claim: {"tenant_id": "abc-123", "sub": "user-uuid", ...}
  --> Gateway middleware: ValidateJWT + ExtractTenantID
  --> NATS message published with header: Nats-Tenant-Id: abc-123
  --> Backend service: NATS consumer reads header, sets ctx = tenant.NewContext(ctx, "abc-123")
  --> Repository: calls TenantDBResolver.ResolvePool(ctx)
  --> Pool returned: *pgxpool.Pool pointing to tenant_abc-123 database
  --> All DB queries execute against isolated tenant database
```

## TenantDBResolver Pattern

```go
// TenantDBResolver maps tenant IDs to dedicated connection pools.
// Pools are lazily initialized on first request and cached.
type TenantDBResolver struct {
    pools       map[string]*pgxpool.Pool   // key: tenant UUID string
    mu          sync.RWMutex
    tenantSvc   TenantInfoProvider         // NATS client to resolve DB credentials
    poolConfig  pgxpool.Config             // Base pool configuration
}

// ResolvePool returns the connection pool for the tenant in ctx.
// Creates a new pool lazily if one does not exist yet.
func (r *TenantDBResolver) ResolvePool(ctx context.Context) (*pgxpool.Pool, error) {
    tenantID, err := tenant.FromContext(ctx)
    if err != nil {
        return nil, fmt.Errorf("resolve pool: %w", err)
    }

    r.mu.RLock()
    pool, ok := r.pools[tenantID]
    r.mu.RUnlock()
    if ok {
        return pool, nil
    }

    // Lazy init: fetch DB credentials from tenant-service via NATS
    info, err := r.tenantSvc.Resolve(ctx, tenantID)
    if err != nil {
        return nil, fmt.Errorf("resolve pool: tenant %s: %w", tenantID, err)
    }

    pool, err = r.buildPool(ctx, info)
    if err != nil {
        return nil, fmt.Errorf("resolve pool: build: %w", err)
    }

    r.mu.Lock()
    r.pools[tenantID] = pool
    r.mu.Unlock()
    return pool, nil
}
```

## Connection Pool Management

| Setting | Value | Rationale |
|---|---|---|
| Max connections per pool | 20 | PgBouncer fronts each tenant DB; 20 app conns sufficient |
| Min idle connections | 2 | Keep-alive for active tenants |
| Max connection lifetime | 30 min | Rotate connections to avoid stale state |
| Max idle timeout | 5 min | Release idle pools for low-activity tenants |
| Pool init | Lazy | Avoid startup surge when many tenants exist |
| Pool eviction | On tenant suspension | Release resources immediately |

PgBouncer runs as a sidecar or shared service. Each tenant database points to a PgBouncer
instance configured with `pool_mode = transaction` and `max_client_conn = 100`.

## Tenant Provisioning Flow (DLF-FND-04)

```
1. Admin calls: POST /api/v1/tenants (HTTP → NATS via API Gateway)
2. tenant-service:
   a. INSERT INTO tenants (name, status='provisioning', ...) in control-plane DB
   b. INSERT INTO outbox_events (event_type='tenant.registered', ...)
   c. Outbox poller publishes: tenant.{tid}.tenant.registered

3. tenant-service provisioning worker:
   a. CREATE DATABASE tenant_{tid_short} on target PostgreSQL host
   b. Run golang-migrate on new database (all services' migrations from their runners)
   c. UPDATE tenants SET status='active', provisioned_at=NOW(), migration_version=...
   d. INSERT INTO outbox_events (event_type='tenant.provisioned', ...)
   e. Outbox poller publishes: tenant.{tid}.tenant.provisioned

4. Per-service seeding (triggered by tenant.provisioned):
   - access-control-service: seeds entity_action_catalog + seed roles + default permissions
   - notification-service: seeds default email templates
   - account-service: seeds default account_settings
   - identity-service: no seed data required (waits for admin to create first user)
   - org-structure-service: no seed data required

5. TenantDBResolver cache: registered in each service's resolver on first use (lazy)
```

INV-11: Provisioning is atomic — if any step fails, the tenant database is dropped and
status is set to 'failed'. No partial provisioning state persists.

## Tenant Offboarding / GDPR Deletion

```
1. Verify deletion authorization (compliance review)
2. tenant-service: UPDATE tenants SET status='suspended' → rejects all new requests
3. Export: pg_dump tenant database to encrypted S3 bucket for compliance archive
4. Drop: DROP DATABASE tenant_{tid_short}
5. tenant-service: DELETE FROM tenants WHERE id = $tid (or keep for audit with status='deleted')
6. Invalidate NATS KV cache entries for the tenant (kv.permission-cache, kv.session-cache, kv.branding)
7. Close and remove pgxpool.Pool from TenantDBResolver cache
8. Log deletion event to control-plane compliance table
```

## Why Database-Per-Tenant (Not RLS)

| Concern | Database-Per-Tenant | RLS (Row-Level Security) |
|---|---|---|
| Isolation guarantee | Physical: connection scoped to single DB | Logical: policy enforced in PostgreSQL |
| Cross-tenant data leak | Structurally impossible | Possible if policy has bug |
| Performance | No per-query policy overhead | Policy evaluated on every row scan |
| Migration complexity | Must run across N databases | Single migration on shared DB |
| Backup/restore granularity | Per-tenant pg_dump | Complex filtering required |
| Connection count | O(tenants) pools, PgBouncer required | Single pool, simpler |
| GDPR deletion | Drop database (clean) | Requires anonymization + audit |

Decision: Database-per-tenant is chosen per INV-10 (absolute isolation) and PRD Section 4.

## Revision History

- 2026-03-16T10:20:00Z (Run 858978e0): Full rewrite. Database-per-tenant only (RLS removed).
  tenant-service control-plane pattern documented. TenantDBResolver with lazy init.
  5 isolation layers as canonical pattern. Provisioning flow updated for tenant-service.
- 2026-03-10T05:15:00Z (Run 4f5f5de0): Initial design. Database-per-tenant + TenantDBResolver.
