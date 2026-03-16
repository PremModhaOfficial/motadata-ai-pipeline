<!-- Generated: 2026-03-16T10:01:30Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->
<!-- Previous Run: 4f5f5de0-118c-4e72-8250-9f5498fd4b9a | Changes: No tenant_id in DB, no gRPC refs, C8/portal entities removed, tenant entities added -->

# Entity Relationship Model

## Database-per-Tenant: No tenant_id Columns

All entity tables below exist within tenant-scoped databases. There are NO `tenant_id`
columns in any table. The `tenant_id` exists only in Go structs (for NATS headers, logging,
and tracing) and is used at the application layer for connection routing via TenantDBResolver.

The ONLY exception is the tenant-service control-plane database, which stores the tenant
registry across all tenants.

---

## identity-service Entities

### User (Aggregate Root)

| Attribute | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| email | VARCHAR(255) | UNIQUE, NOT NULL (INV-1) |
| first_name | VARCHAR(100) | NOT NULL |
| last_name | VARCHAR(100) | NOT NULL |
| phone | VARCHAR(50) | nullable |
| avatar_url | VARCHAR(500) | nullable |
| password_hash | VARCHAR(255) | NOT NULL, argon2id |
| status | VARCHAR(20) | NOT NULL, CHECK(active, deactivated) |
| location_id | UUID | nullable, logical FK to Location (org-svc, cross-service ref by ID) |
| department_id | UUID | nullable, logical FK to Department (org-svc, cross-service ref by ID) |
| last_login_at | TIMESTAMPTZ | nullable |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT now() |
| updated_at | TIMESTAMPTZ | NOT NULL, DEFAULT now() |
| created_by | UUID | nullable, FK to User |

### Session

| Attribute | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| user_id | UUID | NOT NULL, FK to User |
| token_hash | VARCHAR(255) | NOT NULL, UNIQUE |
| expires_at | TIMESTAMPTZ | NOT NULL (30-min inactivity) |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT now() |
| invalidated_at | TIMESTAMPTZ | nullable (set on logout/force-logout/expiry) |

### PasswordResetToken

| Attribute | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| user_id | UUID | NOT NULL, FK to User |
| token_hash | VARCHAR(255) | NOT NULL, UNIQUE |
| expires_at | TIMESTAMPTZ | NOT NULL (1 hour after creation) |
| used_at | TIMESTAMPTZ | nullable (single-use enforcement) |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT now() |

### Group (Aggregate Root)

| Attribute | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| name | VARCHAR(200) | NOT NULL, UNIQUE |
| description | TEXT | nullable |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT now() |
| updated_at | TIMESTAMPTZ | NOT NULL, DEFAULT now() |

### UserRoleAssignment

| Attribute | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| user_id | UUID | NOT NULL, FK to User ON DELETE CASCADE |
| role_id | UUID | NOT NULL (logical ref to Role in access-ctrl-svc) |
| assigned_at | TIMESTAMPTZ | NOT NULL, DEFAULT now() |
| assigned_by | UUID | nullable, FK to User |
| | | UNIQUE(user_id, role_id) |

### UserGroupMembership

| Attribute | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| user_id | UUID | NOT NULL, FK to User ON DELETE CASCADE |
| group_id | UUID | NOT NULL, FK to Group ON DELETE CASCADE |
| assigned_at | TIMESTAMPTZ | NOT NULL, DEFAULT now() |
| assigned_by | UUID | nullable, FK to User |
| | | UNIQUE(user_id, group_id) |

### GroupRoleAssignment

| Attribute | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| group_id | UUID | NOT NULL, FK to Group ON DELETE CASCADE |
| role_id | UUID | NOT NULL (logical ref to Role in access-ctrl-svc) |
| assigned_at | TIMESTAMPTZ | NOT NULL, DEFAULT now() |
| assigned_by | UUID | nullable, FK to User |
| | | UNIQUE(group_id, role_id) |

---

## access-control-service Entities

### Role (Aggregate Root)

| Attribute | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| name | VARCHAR(200) | NOT NULL, UNIQUE |
| description | TEXT | nullable |
| is_seed | BOOLEAN | NOT NULL, DEFAULT false |
| status | VARCHAR(20) | NOT NULL, CHECK(active, deactivated) |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT now() |
| updated_at | TIMESTAMPTZ | NOT NULL, DEFAULT now() |

### Permission

| Attribute | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| role_id | UUID | NOT NULL, FK to Role ON DELETE CASCADE |
| entity | VARCHAR(100) | NOT NULL (from hardcoded catalog) |
| action | VARCHAR(100) | NOT NULL (from hardcoded catalog) |
| scope | VARCHAR(20) | NOT NULL, CHECK(me, my_group, my_department, all) |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT now() |
| | | UNIQUE(role_id, entity, action) |

---

## org-structure-service Entities

### Location (Aggregate Root)

| Attribute | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| name | VARCHAR(200) | NOT NULL |
| parent_id | UUID | nullable, FK to Location |
| path | TEXT | NOT NULL (materialized path, e.g., "/root/region/site") |
| depth | INT | NOT NULL, DEFAULT 0 |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT now() |
| updated_at | TIMESTAMPTZ | NOT NULL, DEFAULT now() |

### Department (Aggregate Root)

| Attribute | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| name | VARCHAR(200) | NOT NULL |
| parent_id | UUID | nullable, FK to Department |
| path | TEXT | NOT NULL (materialized path) |
| depth | INT | NOT NULL, DEFAULT 0 |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT now() |
| updated_at | TIMESTAMPTZ | NOT NULL, DEFAULT now() |

### DepartmentClosure (Auxiliary, for subtree queries)

| Attribute | Type | Constraints |
|---|---|---|
| ancestor_id | UUID | NOT NULL, FK to Department ON DELETE CASCADE |
| descendant_id | UUID | NOT NULL, FK to Department ON DELETE CASCADE |
| depth | INT | NOT NULL |
| | | PK(ancestor_id, descendant_id) |

---

## notification-service Entities

### SmtpConfiguration (Singleton per tenant database)

| Attribute | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| host | VARCHAR(255) | NOT NULL |
| port | INT | NOT NULL |
| username | VARCHAR(255) | NOT NULL |
| password_encrypted | BYTEA | NOT NULL (encrypted at rest) |
| sender_address | VARCHAR(255) | NOT NULL |
| sender_name | VARCHAR(200) | nullable |
| tls_enabled | BOOLEAN | NOT NULL, DEFAULT true |
| verified_at | TIMESTAMPTZ | nullable (last successful test) |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT now() |
| updated_at | TIMESTAMPTZ | NOT NULL, DEFAULT now() |

### EmailTemplate (Aggregate Root)

| Attribute | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| name | VARCHAR(200) | NOT NULL |
| event_type | VARCHAR(200) | NOT NULL, UNIQUE |
| category | VARCHAR(20) | NOT NULL, CHECK(account, incident, asset) |
| subject | VARCHAR(500) | NOT NULL (with merge fields) |
| body | TEXT | NOT NULL (with merge fields, INV-7) |
| is_enabled | BOOLEAN | NOT NULL, DEFAULT true |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT now() |
| updated_at | TIMESTAMPTZ | NOT NULL, DEFAULT now() |

### DeliveryRecord

| Attribute | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| template_id | UUID | NOT NULL, FK to EmailTemplate |
| recipient_email | VARCHAR(255) | NOT NULL |
| status | VARCHAR(20) | NOT NULL, CHECK(queued, sent, failed) |
| error_message | TEXT | nullable |
| sent_at | TIMESTAMPTZ | nullable |
| retry_count | INT | NOT NULL, DEFAULT 0 |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT now() |

---

## account-service Entities

### AccountSettings (Singleton per tenant database)

| Attribute | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| account_name | VARCHAR(200) | NOT NULL, DEFAULT 'Platform' |
| logo_url | VARCHAR(500) | nullable |
| primary_color | VARCHAR(7) | NOT NULL, DEFAULT '#6B7280' |
| timezone | VARCHAR(50) | NOT NULL, DEFAULT 'UTC' |
| date_format | VARCHAR(20) | NOT NULL, DEFAULT 'YYYY-MM-DD' |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT now() |
| updated_at | TIMESTAMPTZ | NOT NULL, DEFAULT now() |

---

## tenant-service Entities (SHARED Control-Plane Database)

### Tenant (Aggregate Root)

| Attribute | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| name | VARCHAR(200) | NOT NULL, UNIQUE |
| status | VARCHAR(20) | NOT NULL, CHECK(provisioning, active, suspended) |
| db_host | VARCHAR(255) | NOT NULL |
| db_port | INT | NOT NULL, DEFAULT 5432 |
| db_name | VARCHAR(100) | NOT NULL, UNIQUE |
| db_credentials_encrypted | BYTEA | NOT NULL |
| migration_version | VARCHAR(50) | NOT NULL |
| provisioned_at | TIMESTAMPTZ | nullable |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT now() |
| updated_at | TIMESTAMPTZ | NOT NULL, DEFAULT now() |

---

## Relationships and Cardinality

```
User (identity-svc)
  |-- 1:N --> Session (user has many sessions)
  |-- 1:N --> PasswordResetToken (user has many reset tokens over time)
  |-- M:N --> Role (via UserRoleAssignment, cross-service ref by UUID)
  |-- M:N --> Group (via UserGroupMembership)
  |-- N:1 --> Location (logical FK, cross-service ref by UUID)
  |-- N:1 --> Department (logical FK, cross-service ref by UUID)

Group (identity-svc)
  |-- M:N --> Role (via GroupRoleAssignment, cross-service ref by UUID)
  |-- M:N --> User (via UserGroupMembership)

Role (access-ctrl-svc)
  |-- 1:N --> Permission (role has many permissions)

Location (org-svc)
  |-- N:1 --> Location (self-referential parent-child)

Department (org-svc)
  |-- N:1 --> Department (self-referential parent-child)
  |-- 1:N --> DepartmentClosure (closure table for subtree)

SmtpConfiguration (notification-svc)
  |-- Singleton per tenant database

EmailTemplate (notification-svc)
  |-- 1:N --> DeliveryRecord

AccountSettings (account-svc)
  |-- Singleton per tenant database

Tenant (tenant-svc, shared DB)
  |-- 1:1 --> TenantDatabase (connection config embedded)
```

## Cross-Service Entity References

Cross-service references are by **UUID only**. Services query each other via NATS
request-reply when they need the full entity. No foreign key enforcement across services.

| Referencing Entity | Referenced Entity | Reference Type | Resolution |
|---|---|---|---|
| User.location_id | Location.id | UUID (logical) | NATS req: `tenant.{tid}.org.user.context` |
| User.department_id | Department.id | UUID (logical) | NATS req: `tenant.{tid}.org.user.context` |
| UserRoleAssignment.role_id | Role.id | UUID (logical) | NATS req: `tenant.{tid}.access.roles.list` |
| GroupRoleAssignment.role_id | Role.id | UUID (logical) | NATS req: `tenant.{tid}.access.roles.list` |
| User.created_by | User.id | UUID FK (same svc) | Local join |
| DeliveryRecord.template_id | EmailTemplate.id | UUID FK (same svc) | Local join |

## Aggregate Boundaries (Transaction Consistency)

1. **User aggregate** (identity-svc): User + Credential + UserRoleAssignment + UserGroupMembership
2. **Session aggregate** (identity-svc): Session (independent lifecycle)
3. **Group aggregate** (identity-svc): Group + GroupRoleAssignment
4. **Role aggregate** (access-ctrl-svc): Role + Permission
5. **Location aggregate** (org-svc): Location (self-referential)
6. **Department aggregate** (org-svc): Department + DepartmentClosure
7. **SmtpConfiguration aggregate** (notification-svc): Singleton, atomic update
8. **EmailTemplate aggregate** (notification-svc): Independent, DeliveryRecord is separate
9. **AccountSettings aggregate** (account-svc): Singleton, atomic update
10. **Tenant aggregate** (tenant-svc): Tenant + database config
