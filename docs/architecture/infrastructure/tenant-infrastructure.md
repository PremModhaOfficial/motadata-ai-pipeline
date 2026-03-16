<!-- Generated: 2026-03-16T10:16:00Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->

# Tenant Infrastructure: Database-Per-Tenant Operations

## Overview

Each tenant gets a dedicated PostgreSQL database. This document covers the infrastructure
required to manage tenant databases at scale: PgBouncer connection pooling, automated
provisioning, backup strategy, and coordinated migration orchestration.

---

## PgBouncer Connection Pooling

### Why PgBouncer is Critical

Without PgBouncer, each Go service with 2 replicas opening 20 connections per tenant
database means 40 connections per tenant per service. With 6 services and 50 tenants,
that is 12,000 direct PostgreSQL connections -- far beyond RDS limits. PgBouncer
multiplexes application connections over a smaller pool of real database connections.

### Deployment

PgBouncer runs as a Kubernetes Deployment in the `platform-pgbouncer` namespace.
All backend services connect to PgBouncer on port 6432 instead of directly to RDS.

| Property | Prod | Staging | Dev |
|---|---|---|---|
| Replicas | 2 | 1 | 1 |
| Instance | Kubernetes pod | Kubernetes pod | Kubernetes pod |
| Pool Mode | transaction | transaction | transaction |
| Default Pool Size | 5 per tenant DB | 3 per tenant DB | 2 per tenant DB |
| Max Client Connections | 2000 | 500 | 100 |
| Max DB Connections (total) | 500 | 100 | 50 |
| Auth Type | `hba` (pg_hba) | `hba` | `hba` |
| TLS to RDS | Required | Required | Optional |

### Pod Resources

| Resource | Prod | Dev |
|---|---|---|
| CPU Request | 100m | 50m |
| CPU Limit | 250m | 100m |
| Memory Request | 128Mi | 64Mi |
| Memory Limit | 256Mi | 128Mi |

### Dynamic Database Configuration

PgBouncer uses `auth_query` mode with a centralized `userlist.txt` that is dynamically
updated when new tenants are provisioned. The tenant-service triggers a configuration
reload after provisioning a new tenant database.

Tenant database entries are managed via a ConfigMap that PgBouncer watches for changes:

```ini
; pgbouncer.ini (generated from ConfigMap)
[databases]
; Control-plane DB (always present)
control_plane = host=platform-rds.us-east-1.rds.amazonaws.com port=5432 dbname=control_plane

; Tenant databases (dynamically added by tenant-service)
tenant_abc123 = host=platform-rds.us-east-1.rds.amazonaws.com port=5432 dbname=tenant_abc123
tenant_def456 = host=platform-rds.us-east-1.rds.amazonaws.com port=5432 dbname=tenant_def456

[pgbouncer]
pool_mode = transaction
default_pool_size = 5
max_client_conn = 2000
max_db_connections = 500
server_tls_sslmode = require
```

### Connection Flow

```
Go Service -> PgBouncer (port 6432) -> RDS PostgreSQL (port 5432)
     |                |
     |    TenantDBResolver tells service
     |    which DB name to use in connection string
     |
     +-- Service connects to PgBouncer with dbname=tenant_{id}
         PgBouncer routes to correct database on RDS
```

---

## Tenant Database Provisioning

### Provisioning Sequence

1. Admin calls `POST /api/v1/tenants` via api-gateway
2. api-gateway sends NATS request to `tenant.resolve` (create)
3. tenant-service:
   a. Inserts tenant record in control-plane DB (status=provisioning)
   b. Executes `CREATE DATABASE tenant_{id}` on RDS
   c. Runs all migrations on the new database
   d. Publishes `tenant.{id}.tenant.provisioned` event
   e. Adds database entry to PgBouncer ConfigMap
   f. Triggers PgBouncer RELOAD
   g. Updates tenant status to `active`
4. Each service receives `tenant.provisioned` and seeds its initial data

### Database Naming Convention

| Database | Purpose |
|---|---|
| `control_plane` | Tenant registry (tenant-service only) |
| `tenant_{uuid_short}` | Per-tenant database (first 8 chars of UUID) |

### RDS Instance Sizing

| Property | Prod | Staging | Dev |
|---|---|---|---|
| Instance Class | `db.r6g.large` (2 vCPU, 16 GiB) | `db.t4g.medium` | `db.t4g.small` |
| Multi-AZ | Yes | No | No |
| Storage | 100 GiB gp3 (auto-scaling to 500 GiB) | 50 GiB gp3 | 20 GiB gp3 |
| Max Connections | 1300 (r6g.large formula) | 400 | 200 |
| Parameter Group | Custom (see below) | Custom | Default |

### Custom RDS Parameter Group

```
max_connections = 500             # PgBouncer handles multiplexing
shared_buffers = 4GB              # 25% of 16 GiB
effective_cache_size = 12GB       # 75% of 16 GiB
work_mem = 16MB
maintenance_work_mem = 512MB
wal_buffers = 64MB
checkpoint_completion_target = 0.9
log_min_duration_statement = 500  # Log slow queries > 500ms
```

---

## Backup Strategy

### Per-Tenant Backup

RDS automated backups cover all databases on the instance (including all tenant DBs).

| Property | Prod | Staging | Dev |
|---|---|---|---|
| Automated Backups | 7-day retention | 3-day | 1-day |
| Manual Snapshots | Weekly (retained 30 days) | None | None |
| Point-in-Time Recovery | Enabled (5-min granularity) | Enabled | Disabled |
| Cross-Region Copy | Monthly to us-west-2 | None | None |

### Per-Tenant Restore

To restore a single tenant:
1. Restore RDS snapshot to a temporary instance
2. Export the specific `tenant_{id}` database using `pg_dump`
3. Import into the target RDS instance
4. Verify data integrity
5. Update PgBouncer configuration if connection details changed

**RTO/RPO for tenant databases:**
- RPO: 5 minutes (Point-in-Time Recovery)
- RTO: 30 minutes (snapshot restore + pg_dump/restore)

---

## Migration Orchestration

### Coordinated Migration Process

When a schema migration is added, it must be applied to ALL tenant databases plus the
control-plane database (if applicable).

1. Migration file added to version control (golang-migrate format)
2. CI pipeline validates migration syntax and generates a migration plan
3. tenant-service retrieves list of all active tenant databases from control-plane DB
4. For each tenant database (in parallel batches of 5):
   a. Open connection via PgBouncer
   b. Run `golang-migrate` against tenant database
   c. Record migration version in tenant registry
   d. Publish `tenant.{id}.tenant.migration.completed` event
5. If any migration fails:
   a. Stop batch processing
   b. Roll back the failed tenant database
   c. Log failure with tenant ID and error details
   d. Alert ops team (PagerDuty)
   e. Remaining tenants are NOT migrated until issue is resolved

### Migration Safety Rules

- All migrations MUST be backwards-compatible (no breaking changes)
- Down migrations MUST be provided for every up migration
- Migrations MUST acquire locks with a timeout (5 second `lock_timeout`)
- Large data migrations MUST use batched updates (1000 rows per batch)
- Tenant-service sets `statement_timeout = 30s` during migrations

### Migration Monitoring

| Metric | Alert |
|---|---|
| `tenant_migration_duration_seconds` | > 60s per tenant |
| `tenant_migration_failures_total` | Any failure |
| `tenant_migration_pending_count` | > 0 for > 1 hour |

---

## Tenant Lifecycle States

```
+----------+     +-------------+     +--------+     +-----------+
| register | --> | provisioning| --> | active | --> | suspended |
+----------+     +-------------+     +--------+     +-----------+
                       |                                   |
                       v                                   v
                  +---------+                        +---------+
                  | failed  |                        | (future |
                  +---------+                        |  delete)|
                                                     +---------+
```

| State | PgBouncer Config | Database | Services |
|---|---|---|---|
| provisioning | Not yet added | Being created | Not serving |
| active | Entry present, pool active | Available | Serving requests |
| suspended | Entry present, connections drained | Available (read-only) | Rejecting writes |
| failed | Not present | May be partially created | Not serving |

---

## Scaling Considerations

| Tenants | RDS Instance | PgBouncer Pool/Tenant | Max DB Conns | Notes |
|---|---|---|---|---|
| 1-10 | db.r6g.large | 5 | 500 | Initial setup |
| 10-50 | db.r6g.xlarge | 3 | 1000 | Scale RDS |
| 50-100 | db.r6g.2xlarge | 2 | 2000 | Add PgBouncer replicas |
| 100+ | RDS cluster + read replicas | 2 | 3000+ | Shard by tenant ranges |

At 100+ tenants, consider moving to multiple RDS instances with tenant sharding.

---

## Revision History

| Date | Run | Change |
|---|---|---|
| 2026-03-16 | 858978e0 | New file. PgBouncer pooling, tenant provisioning automation, backup/restore, migration orchestration, lifecycle states, scaling guide. |
