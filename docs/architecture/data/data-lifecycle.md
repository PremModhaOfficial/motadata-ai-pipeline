<!-- Generated: 2026-03-16T10:23:00Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->

# Data Lifecycle: Retention, Archival, Soft-Delete, and GDPR

## Retention Policies

| Data Type | Owner Service | Retention | Purge Strategy | Rationale |
|---|---|---|---|---|
| users | identity-svc | Indefinite (soft-delete) | GDPR anonymization only | INV-2: never hard-delete; referential integrity for incidents/assets |
| sessions | identity-svc | 90 days after invalidation | Hard-delete via purge job | No audit value in old sessions |
| password_reset_tokens | identity-svc | 30 days after use/expiry | Hard-delete via purge job | Single-use; no long-term value |
| groups | identity-svc | Indefinite | Hard-delete via API | No soft-delete requirement |
| user_role_assignments | identity-svc | Follows user (CASCADE) | Cascade on user deletion | Derived assignment data |
| user_group_memberships | identity-svc | Follows user (CASCADE) | Cascade on user deletion | Derived membership data |
| group_role_assignments | identity-svc | Indefinite | Hard-delete with group | Derived from group lifecycle |
| credential_audit_log | identity-svc | 1 year hot / 3 years total | Archive to S3 after 1 year; purge after 3 years | SOC2: minimum 1 year |
| roles | access-ctrl-svc | Indefinite | Seed roles: never; Custom: deactivate only | INV-8 seed role protection |
| permissions | access-ctrl-svc | Follows role (CASCADE) | Cascade on role deletion | Owned by role |
| entity_action_catalog | access-ctrl-svc | Indefinite | Never deleted | System-wide static reference data |
| locations | org-svc | Indefinite | Hard-delete if no users assigned | Application-enforced constraint |
| departments | org-svc | Indefinite | Hard-delete if no users assigned | Application-enforced constraint |
| department_closures | org-svc | Follows dept (CASCADE) | Cascade on department deletion | Derived closure data |
| smtp_configurations | notification-svc | Indefinite | Overwritten on update | Singleton per tenant |
| email_templates | notification-svc | Indefinite | Hard-delete via admin API | Admin manages lifecycle |
| delivery_records | notification-svc | 1 year hot / 2 years total | Archive to S3 after 1 year; purge after 2 years | Compliance and troubleshooting |
| outbox_events (all svcs) | each service | 7 days post-publish | Hard-delete via purge job | Published events have no value after delivery |
| account_settings | account-svc | Indefinite | Overwritten on update | Singleton per tenant |
| tenants | tenant-svc | Indefinite | Hard-delete on GDPR erasure (whole tenant) | Control-plane registry |
| tenant_migration_log | tenant-svc | Indefinite | Retained for audit | Migration audit trail |

## Purge Jobs

Background jobs run as Go cron tasks within each service. All jobs run per-tenant
(each job connects to the specific tenant's database via TenantDBResolver).

### identity-service

```
Job: purge_expired_sessions
Schedule: Daily 02:00 UTC
SQL: DELETE FROM sessions
     WHERE invalidated_at IS NOT NULL
       AND invalidated_at < NOW() - INTERVAL '90 days'
     LIMIT 1000  -- batched to avoid long locks
Batch sleep: 10ms between batches

Job: purge_expired_reset_tokens
Schedule: Daily 02:30 UTC
SQL: DELETE FROM password_reset_tokens
     WHERE (used_at IS NOT NULL OR expires_at < NOW())
       AND created_at < NOW() - INTERVAL '30 days'
     LIMIT 1000

Job: archive_credential_audit_log
Schedule: Monthly, 1st day 03:00 UTC
Action: COPY rows older than 1 year to S3 (gzip JSON), then DELETE from primary
        S3 key: s3://audit-archive/{tenant_id}/credential_audit_log/{YYYY}/{MM}.json.gz
Purge from S3: after 3 years (via S3 lifecycle rule)
```

### notification-service

```
Job: archive_delivery_records
Schedule: Monthly, 1st day 04:00 UTC
Action: COPY rows older than 1 year to S3 (gzip JSON), then DELETE from primary
        S3 key: s3://delivery-archive/{tenant_id}/delivery_records/{YYYY}/{MM}.json.gz
Purge from S3: after 2 years (via S3 lifecycle rule)
```

### All services: outbox_events

```
Job: purge_published_outbox_events
Schedule: Daily 01:00 UTC (per service)
SQL: DELETE FROM outbox_events
     WHERE published_at IS NOT NULL
       AND published_at < NOW() - INTERVAL '7 days'
     LIMIT 5000
```

## GDPR Right to Erasure (Article 17) — User-Level

Users are never hard-deleted (INV-2). PII is anonymized while preserving the record
structure for referential integrity (incident assignments, asset ownership in downstream modules).

### Anonymization Procedure

```sql
-- Step 1: Anonymize user PII in identity-service tenant DB
UPDATE users SET
    email         = 'deleted-' || id::text || '@anonymized.local',
    first_name    = 'Deleted',
    last_name     = 'User',
    phone         = NULL,
    avatar_url    = NULL,
    password_hash = 'ANONYMIZED',   -- cannot be used to authenticate
    location_id   = NULL,
    department_id = NULL,
    status        = 'deactivated',
    updated_at    = NOW()
WHERE id = $user_id;

-- Step 2: Invalidate all active sessions
UPDATE sessions SET invalidated_at = NOW()
WHERE user_id = $user_id AND invalidated_at IS NULL;

-- Step 3: Invalidate all unused reset tokens
UPDATE password_reset_tokens SET used_at = NOW()
WHERE user_id = $user_id AND used_at IS NULL;

-- Step 4: Clear PII from credential audit log (keep event metadata)
UPDATE credential_audit_log SET
    ip_address = NULL,
    user_agent = NULL,
    metadata   = metadata - 'email' - 'name' - 'ip'
WHERE user_id = $user_id;
```

### Anonymization Guarantees

- Anonymized email is unique (uses user UUID) and cannot be re-registered
- Password hash `ANONYMIZED` is intentionally invalid (cannot authenticate)
- All sessions invalidated immediately
- Audit trail retains event types and timestamps but no PII
- Cross-service references (incident.assignee_id, asset.owner_id) resolve to anonymized record; display as "Deleted User"

## GDPR Right to Erasure (Article 17) — Tenant-Level

When an entire tenant is removed:

```
1. Verify deletion authorization (admin + compliance review)
2. tenant-service: UPDATE tenants SET status='suspended'  -- reject new requests
3. Drain in-flight requests (wait 30s)
4. Export: pg_dump tenant databases (one per service) to encrypted S3 bucket
5. Invalidate NATS KV caches: kv.permission-cache.*, kv.session-cache.*, kv.branding.*
6. Close and evict pgxpool.Pool from TenantDBResolver for all services
7. DROP DATABASE tenant_{tid_short} on each service's PostgreSQL host
8. DELETE FROM tenants WHERE id = $tid (or set status='deleted' if audit trail required)
9. Log deletion event to control-plane compliance table (separate from tenant data)
10. S3 archives: apply retention policy (GDPR max retention communicated to tenant)
```

## GDPR Right to Access (Article 15)

| Service | Data Exported | Fields |
|---|---|---|
| identity-svc | users | email, first_name, last_name, phone, status, created_at, last_login_at |
| identity-svc | user_role_assignments | role_id, assigned_at |
| identity-svc | user_group_memberships | group_id, assigned_at |
| identity-svc | credential_audit_log | event_type, created_at (no IP/user_agent) |
| notification-svc | delivery_records | event_type, recipient_email, status, sent_at |

Export format: JSON document. Delivery via secure time-limited download link.

## Soft-Delete vs Hard-Delete Summary

| Entity | Delete Mechanism | Rationale |
|---|---|---|
| users | Soft-delete (status=deactivated) | INV-2, referential integrity |
| roles | Soft-delete (status=deactivated) | INV-8 seed role protection |
| groups | Hard-delete | No long-term audit requirement |
| locations | Hard-delete (if no users) | App-enforced check |
| departments | Hard-delete (if no users) | App-enforced check |
| email_templates | Hard-delete | Admin lifecycle; delivery_records preserved |
| sessions | Hard-delete via purge job | Ephemeral, short retention |
| password_reset_tokens | Hard-delete via purge job | Single-use, short retention |
| outbox_events | Hard-delete via purge job | Published = no longer needed |
| delivery_records | Archive then hard-delete | Compliance retention |
| credential_audit_log | Archive then hard-delete | SOC2 retention |

## Revision History

- 2026-03-16T10:23:00Z (Run 858978e0): Full rewrite. Added tenant-service tables. Added
  outbox_events retention. Removed portal_configurations. Updated GDPR tenant-level erasure
  to reflect database-per-tenant drop approach. Fixed anonymization SQL (removed
  tenant_id column reference from old RLS design).
- 2026-03-10T05:18:00Z (Run 4f5f5de0): Initial data lifecycle. Had tenant_id in anonymization
  SQL (now removed). Had portal_configurations (now descoped).
