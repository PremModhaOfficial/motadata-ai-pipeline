<!-- Generated: 2026-03-16T10:01:30Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->
<!-- Previous Run: 4f5f5de0-118c-4e72-8250-9f5498fd4b9a | Changes: NATS-only, database-per-tenant, C8 descoped, frontend context added, tenant-service added -->

# Bounded Contexts

## Scope Conflict Resolution

PRD v2.0 specifies database-per-tenant multi-tenancy, aligning with CLAUDE.md constraints.
PRD mentions AWS Cognito but the prototype uses password-only auth; Cognito serves as JWT
infrastructure while identity-service owns user CRUD and credential validation independently.
C8 (Support Portal) is descoped per PRD v2.0 and excluded from all contexts below.
All inter-service communication uses NATS exclusively (no HTTP/gRPC between services).

---

## Context Map Overview

```
                        +-------------------+
                        | BC-6: Tenant Mgmt |---evt--> (all services)
                        | (tenant-service)  |
                        +-------------------+

+---------------------+       +----------------------+       +-------------------+
| BC-1: Identity &    |--evt->| BC-2: Access Control |<-req--| BC-3: Org         |
| Authentication      |       | (access-ctrl-svc)    |       | Structure         |
| (identity-service)  |       +----------------------+       | (org-svc)         |
+---------------------+                                      +-------------------+
        |
        | evt
        v
+---------------------+       +----------------------+
| BC-4: Notification  |<-evt--| BC-5: Account &      |
| (notification-svc)  |       | Branding             |
+---------------------+       | (account-service)    |
                               +----------------------+

+---------------------+       +----------------------+
| BC-7: API Gateway   |--req->| (all backend svcs)   |
| (api-gateway)       |       +----------------------+
+---------------------+
        ^
        | HTTP only
+---------------------+
| BC-8: Frontend SPA  |
| (React app)         |
+---------------------+
```

Legend: `evt` = NATS async pub/sub, `req` = NATS request-reply, `HTTP` = only external boundary

---

## BC-1: Identity and Authentication Context

**Owning Service:** identity-service
**PRD Capabilities:** C1 (Authentication), C2 (User Management), C4 (Group Management)

### Aggregate Roots

1. **User** (primary aggregate root)
   - Entities: Credential, UserProfile
   - Value Objects: Email, HashedPassword(argon2id), UserStatus(Active|Deactivated)
   - Lifecycle: Created -> Active -> Deactivated (one-way, INV-2)
   - Invariants: INV-1 (unique email), INV-2 (soft-delete), INV-5 (single location/dept)

2. **Session** (aggregate root)
   - Value Objects: SessionToken, ExpiresAt
   - Lifecycle: Created -> Active -> Expired|Invalidated
   - Invariant: 30-min inactivity timeout, force-logout invalidates all user sessions

3. **PasswordResetToken** (aggregate root)
   - Value Objects: TokenHash, ExpiresAt, UsedAt
   - Invariant: Single-use, 1-hour expiry

4. **Group** (aggregate root)
   - Entities: GroupRoleAssignment, UserGroupMembership
   - Lifecycle: Created -> Active -> Deleted
   - Invariant: Flat groups (INV-4)

### Domain Events Published (NATS)

| Event | Subscribers |
|---|---|
| `tenant.{tid}.identity.user.created` | notification-svc (welcome email) |
| `tenant.{tid}.identity.user.updated` | (audit/observability) |
| `tenant.{tid}.identity.user.deactivated` | access-ctrl-svc (cache invalidation) |
| `tenant.{tid}.identity.user.password-reset.requested` | notification-svc (reset email) |
| `tenant.{tid}.identity.group.role.assigned` | access-ctrl-svc (cache invalidation) |
| `tenant.{tid}.identity.group.role.removed` | access-ctrl-svc (cache invalidation) |
| `tenant.{tid}.identity.user.role.assigned` | access-ctrl-svc (cache invalidation) |
| `tenant.{tid}.identity.user.role.removed` | access-ctrl-svc (cache invalidation) |

### Domain Events Consumed (NATS)

| Event | Source |
|---|---|
| `tenant.{tid}.tenant.provisioned` | tenant-service (initialize seed data) |

### NATS Request-Reply (Served)

| Subject | Caller | Purpose |
|---|---|---|
| `tenant.{tid}.identity.user.get` | access-ctrl-svc, org-svc | Get user by ID |
| `tenant.{tid}.identity.user.roles` | access-ctrl-svc | Get user's direct role IDs |
| `tenant.{tid}.identity.user.groups` | access-ctrl-svc | Get user's group memberships |
| `tenant.{tid}.identity.group.roles` | access-ctrl-svc | Get roles assigned to a group |

---

## BC-2: Access Control Context

**Owning Service:** access-control-service
**PRD Capability:** C3 (Role & Permission Management)

### Aggregate Roots

1. **Role** (primary aggregate root)
   - Entities: PermissionAssignment
   - Value Objects: RoleName, RoleStatus, IsSeedRole
   - Lifecycle: Created -> Active -> Deactivated (seed roles cannot be deleted, INV-8)
   - Invariants: INV-3 (additive only), INV-4 (flat), INV-6 (four fixed scope levels)

2. **EntityActionCatalog** (read-only aggregate)
   - Hardcoded for prototype (Foundation, Incident, Asset entities)

### ABAC Scope Levels (INV-6)

| Level | Resolution Strategy |
|---|---|
| Assigned to Me | Records where assignee = requesting user |
| Assigned to My Group | Records assigned to any group the user belongs to |
| Assigned to My Department | Records in user's department subtree (closure table query) |
| All | No scope restriction |

### Domain Events Published (NATS)

- `tenant.{tid}.access.role.created`
- `tenant.{tid}.access.role.updated`
- `tenant.{tid}.access.role.deactivated`
- `tenant.{tid}.access.permission.changed`

### Domain Events Consumed (NATS)

- `tenant.{tid}.identity.user.deactivated` (cache invalidation)
- `tenant.{tid}.identity.group.role.assigned` (cache invalidation)
- `tenant.{tid}.identity.group.role.removed` (cache invalidation)
- `tenant.{tid}.identity.user.role.assigned` (cache invalidation)
- `tenant.{tid}.identity.user.role.removed` (cache invalidation)
- `tenant.{tid}.tenant.provisioned` (seed roles + default permissions)

### NATS Request-Reply (Served)

| Subject | Caller | Purpose |
|---|---|---|
| `tenant.{tid}.access.resolve` | api-gateway, any service | Resolve user's effective permissions |
| `tenant.{tid}.access.check` | api-gateway, any service | Check specific permission |

### NATS Request-Reply (Called)

| Subject | Target | Purpose |
|---|---|---|
| `tenant.{tid}.identity.user.roles` | identity-svc | User's direct role IDs |
| `tenant.{tid}.identity.user.groups` | identity-svc | User's group memberships |
| `tenant.{tid}.identity.group.roles` | identity-svc | Group's role assignments |
| `tenant.{tid}.org.department.subtree` | org-svc | Department subtree for scope |

### Anti-Corruption Layer

Queries identity-service and org-structure-service via NATS request-reply only.
Never stores user or org data locally. Caches permission resolution results with
event-driven invalidation.

---

## BC-3: Organizational Structure Context

**Owning Service:** org-structure-service
**PRD Capability:** C5 (Organizational Structure)

### Aggregate Roots

1. **Location** (aggregate root)
   - Value Objects: LocationName, ParentLocationId
   - Lifecycle: Created -> Active -> Deleted (prevented if users assigned)

2. **Department** (aggregate root)
   - Entities: DepartmentClosure (closure table)
   - Value Objects: DepartmentName, ParentDepartmentId
   - Lifecycle: Created -> Active -> Deleted (prevented if users assigned)

### Domain Events Published (NATS)

- `tenant.{tid}.org.location.created` / `.updated` / `.deleted`
- `tenant.{tid}.org.department.created` / `.updated` / `.deleted`
- `tenant.{tid}.org.user.assignment.changed`

### Domain Events Consumed (NATS)

- `tenant.{tid}.tenant.provisioned` (initialize schema)

### NATS Request-Reply (Served)

| Subject | Caller | Purpose |
|---|---|---|
| `tenant.{tid}.org.department.subtree` | access-ctrl-svc | Subtree IDs for ABAC scope |
| `tenant.{tid}.org.user.context` | api-gateway | User's location/dept assignment |

---

## BC-4: Notification Context

**Owning Service:** notification-service
**PRD Capability:** C6 (Email Infrastructure)

### Aggregate Roots

1. **SmtpConfiguration** (singleton per tenant)
   - Invariant: Credentials encrypted at rest, never in API responses or logs

2. **EmailTemplate** (aggregate root)
   - Invariants: INV-7 (merge-field syntax), INV-9 (Foundation owns rendering)

3. **DeliveryRecord** (aggregate root)
   - Lifecycle: Queued -> Sent|Failed

### Domain Events Published (NATS)

- `tenant.{tid}.notification.email.sent`
- `tenant.{tid}.notification.email.failed`

### Domain Events Consumed (NATS)

- `tenant.{tid}.identity.user.created` (welcome email)
- `tenant.{tid}.identity.user.password-reset.requested` (reset email)
- `tenant.{tid}.account.branding.updated` (refresh cached branding)
- `tenant.{tid}.tenant.provisioned` (seed default templates)
- Future: `tenant.{tid}.incident.*`, `tenant.{tid}.asset.*`

### NATS Request-Reply (Called)

| Subject | Target | Purpose |
|---|---|---|
| `tenant.{tid}.account.branding.get` | account-svc | Branding data for template rendering |

---

## BC-5: Account and Branding Context

**Owning Service:** account-service
**PRD Capability:** C7 (Account & Branding)

### Aggregate Roots

1. **AccountSettings** (singleton per tenant)
   - Value Objects: AccountName, LogoUrl, PrimaryColor, Timezone, DateFormat
   - Invariant: Functional with defaults before admin configures

### Domain Events Published (NATS)

- `tenant.{tid}.account.branding.updated`
- `tenant.{tid}.account.locale.updated`

### Domain Events Consumed (NATS)

- `tenant.{tid}.tenant.provisioned` (seed default settings)

### NATS Request-Reply (Served)

| Subject | Caller | Purpose |
|---|---|---|
| `tenant.{tid}.account.branding.get` | notification-svc, api-gateway | Branding + locale data |

---

## BC-6: Tenant Management Context

**Owning Service:** tenant-service
**PRD Capability:** Tenant Provisioning (DLF-FND-04), INV-10, INV-11

### Aggregate Roots

1. **Tenant** (aggregate root)
   - Value Objects: TenantId(UUID), TenantName, TenantStatus(Provisioning|Active|Suspended)
   - Entities: TenantDatabase (connection string, pool config)
   - Lifecycle: Registered -> Provisioning -> Active -> Suspended
   - Invariants: INV-10 (absolute DB isolation), INV-11 (atomic provisioning)

### Responsibilities

- Tenant registration and provisioning orchestration
- Database creation per tenant (dedicated PostgreSQL database)
- Coordinated schema migration across all tenant databases
- Seed data injection post-migration (roles, permissions, account defaults)
- Connection pool management and TenantDBResolver registry
- Tenant metadata in shared control-plane database (the ONLY shared database)

### Domain Events Published (NATS)

- `tenant.{tid}.tenant.registered`
- `tenant.{tid}.tenant.provisioned`
- `tenant.{tid}.tenant.suspended`
- `tenant.{tid}.tenant.migration.completed`

### Domain Events Consumed (NATS)

- None (event producer and provisioning orchestrator)

### Control-Plane Database Note

Tenant-service uses a single shared (non-tenant-scoped) PostgreSQL database for the
tenant registry: tenant IDs, names, statuses, database connection strings, and migration
state. All other services use tenant-scoped databases exclusively.

---

## BC-7: API Gateway Context

**Owning Service:** api-gateway (infrastructure concern, no domain)

### Responsibilities

- HTTP REST endpoint for frontend SPA (the ONLY HTTP surface)
- Translates HTTP requests to NATS request-reply for backend services
- JWT validation and tenant context extraction
- WebSocket endpoint for real-time frontend updates (bridges NATS events)
- Rate limiting, CORS, request logging
- OpenAPI 3.1 contract (external-facing only)

### Communication

- Inbound: HTTP from frontend SPA
- Outbound: NATS request-reply to all backend services
- Subscribes: NATS domain events for WebSocket forwarding
- No domain events published

---

## BC-8: Frontend SPA Context

**Owning Application:** React 18+ TypeScript SPA (not a Go microservice)

### Responsibilities

- All user-facing UI (Platform Admin, Agent, End-User personas)
- Communicates exclusively via HTTP REST through API Gateway
- WebSocket connection for real-time updates via API Gateway
- Client-side state: Redux Toolkit (UI state), TanStack Query (CRUD), DuckDB WASM (listings)

### Relationship to Backend

The frontend is a **Conformist** to backend bounded contexts. It consumes the API
Gateway's OpenAPI contracts and adapts to backend-defined DTOs. It does not define
its own domain model.

---

## Context Relationships

| Upstream | Downstream | Relationship | Mechanism |
|---|---|---|---|
| Identity | Access Control | Published Language | NATS events (cache invalidation) |
| Identity | Notification | Published Language | NATS events (user.created, password.reset) |
| Access Control -> Identity | Customer-Supplier | NATS request-reply (user roles, groups) |
| Access Control -> Org Structure | Customer-Supplier | NATS request-reply (dept subtree) |
| Notification -> Account | Customer-Supplier | NATS request-reply (branding data) |
| Tenant Mgmt -> All Services | Published Language | NATS events (tenant.provisioned) |
| API Gateway -> All Services | Open Host Service | NATS request-reply |
| Frontend -> API Gateway | Conformist | HTTP REST + WebSocket |

### Shared Kernel (Go SDK: `src/pkg/`)

All backend services share cross-cutting infrastructure (not domain logic):
- Tenant context propagation (TenantDBResolver, JWT middleware)
- NATS client library (connection, subscription, request-reply)
- Error types (AppError hierarchy)
- Structured logging (Zap with tenant_id)
- OpenTelemetry instrumentation
