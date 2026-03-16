<!-- Generated: 2026-03-16T10:01:30Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->

# System Decomposition Summary

## Services (6 backend + 1 frontend from 8 bounded contexts)

| # | Service | Contexts | One-Line Description |
|---|---|---|---|
| 1 | **identity-service** | Identity/Auth, User Mgmt, Group Mgmt | User lifecycle, authentication (argon2id), sessions, password reset, groups, user directory |
| 2 | **access-control-service** | Access Control | ABAC permission model: roles, permissions (entity-action-scope), seed roles, runtime resolution |
| 3 | **org-structure-service** | Org Structure | Hierarchical locations and departments, user org assignment, subtree queries for ABAC scope |
| 4 | **notification-service** | Notification | SMTP config, email templates with merge fields, notification pipeline (render + send), delivery tracking |
| 5 | **account-service** | Account/Branding | Account identity/branding/locale settings |
| 6 | **tenant-service** | Tenant Management | Tenant provisioning, database creation, coordinated migrations, connection pool registry |
| 7 | **api-gateway** | API Gateway | HTTP-to-NATS bridge, JWT validation, WebSocket for real-time frontend updates |
| -- | **Frontend SPA** | Frontend | React 18+ TypeScript app, communicates only via API Gateway HTTP/WebSocket |

C8 (Support Portal) is descoped from Platform Foundation.

## Service Dependency Graph

```
tenant-service ---evt(tenant.provisioned)---> all services

Frontend SPA --HTTP/WS--> api-gateway --NATS req/reply--> all backend services

identity-service ---evt(user.created, password-reset)--> notification-service
identity-service ---evt(user.deactivated, role.*)--> access-control-service
account-service ---evt(branding.updated)--> notification-service
notification-service --NATS req(branding.get)--> account-service
access-control-service --NATS req(user.roles, groups)--> identity-service
access-control-service --NATS req(dept.subtree)--> org-structure-service
org-structure-service --NATS req(user.get)--> identity-service
```

**Independent services (no upstream deps):** identity-service, account-service, tenant-service

## Data Ownership

| Service | Owned Entities | Database |
|---|---|---|
| identity-service | User, Session, PasswordResetToken, Group, UserRoleAssignment, UserGroupMembership, GroupRoleAssignment | Per-tenant PostgreSQL |
| access-control-service | Role, Permission, EntityActionCatalog | Per-tenant PostgreSQL |
| org-structure-service | Location, Department, DepartmentClosure | Per-tenant PostgreSQL |
| notification-service | SmtpConfiguration, EmailTemplate, DeliveryRecord | Per-tenant PostgreSQL |
| account-service | AccountSettings | Per-tenant PostgreSQL |
| tenant-service | Tenant (with DB connection info) | SHARED control-plane PostgreSQL |

## Event Flows (NATS JetStream)

All subjects follow: `tenant.{tenant_id}.<domain>.<entity>.<event>`

| Publisher | Event Subject | Subscribers | Purpose |
|---|---|---|---|
| identity-service | `tenant.{tid}.identity.user.created` | notification-svc | Welcome email |
| identity-service | `tenant.{tid}.identity.user.deactivated` | access-ctrl-svc | Permission cache invalidation |
| identity-service | `tenant.{tid}.identity.user.password-reset.requested` | notification-svc | Password reset email |
| identity-service | `tenant.{tid}.identity.group.role.assigned` | access-ctrl-svc | Permission cache invalidation |
| identity-service | `tenant.{tid}.identity.group.role.removed` | access-ctrl-svc | Permission cache invalidation |
| identity-service | `tenant.{tid}.identity.user.role.assigned` | access-ctrl-svc | Permission cache invalidation |
| identity-service | `tenant.{tid}.identity.user.role.removed` | access-ctrl-svc | Permission cache invalidation |
| account-service | `tenant.{tid}.account.branding.updated` | notification-svc | Refresh branding in templates |
| notification-service | `tenant.{tid}.notification.email.sent` | (audit) | Delivery tracking |
| notification-service | `tenant.{tid}.notification.email.failed` | (audit) | Delivery tracking |
| tenant-service | `tenant.{tid}.tenant.provisioned` | all services | Seed initial data |

## NATS Request-Reply Subjects

| Subject | Served By | Called By | Purpose |
|---|---|---|---|
| `tenant.{tid}.identity.user.get` | identity-svc | access-ctrl-svc, org-svc | Get user by ID |
| `tenant.{tid}.identity.user.roles` | identity-svc | access-ctrl-svc | User's direct role IDs |
| `tenant.{tid}.identity.user.groups` | identity-svc | access-ctrl-svc | User's group memberships |
| `tenant.{tid}.identity.group.roles` | identity-svc | access-ctrl-svc | Group's role assignments |
| `tenant.{tid}.access.resolve` | access-ctrl-svc | api-gateway | Resolve permissions |
| `tenant.{tid}.access.check` | access-ctrl-svc | api-gateway | Check single permission |
| `tenant.{tid}.org.department.subtree` | org-svc | access-ctrl-svc | Dept subtree for ABAC |
| `tenant.{tid}.org.user.context` | org-svc | api-gateway | User's location/dept |
| `tenant.{tid}.account.branding.get` | account-svc | notification-svc, api-gw | Branding + locale |
| `tenant.resolve` | tenant-svc | api-gateway | Tenant ID to DB connection |

## Tenant Isolation Strategy (CANONICAL -- all agents MUST implement)

**Database-per-tenant** (NOT row-level security). Five mandatory layers:

1. **JWT Claims:** Cognito JWTs contain `tenant_id`. API Gateway validates and extracts.
2. **Go Middleware:** Extracts `tenant_id` from NATS headers (inter-service) or JWT (gateway). Sets in `context.Context`. Rejects requests without valid tenant.
3. **Database-per-Tenant:** Dedicated PostgreSQL DB per tenant. `TenantDBResolver` routes to correct connection pool. No `tenant_id` columns in tables. Lazy pool init.
4. **NATS Subject Hierarchy:** All subjects prefixed `tenant.{tenant_id}.*`. NATS permissions prevent cross-tenant access.
5. **Observability:** Every log, trace, and metric includes `tenant_id`.

**Exception:** tenant-service uses a shared control-plane database for tenant registry.

## ABAC Permission Model

- Permissions = entity + action + scope (e.g., `incident.view.my_group`)
- Scope levels: `me`, `my_group`, `my_department`, `all` (fixed, INV-6)
- Resolution: union of direct roles + group-inherited roles; broadest scope wins
- Additive only, no deny (INV-3). Roles flat (INV-4). Seed roles protected (INV-8).
- "My Department" uses subtree interpretation (department + all children)

## Key Changes from Previous Run (4f5f5de0)

1. **NATS-only:** All gRPC references removed. Inter-service sync calls use NATS request-reply.
2. **Database-per-tenant:** No tenant_id columns. TenantDBResolver routes connections.
3. **C8 descoped:** Support Portal removed. Account-service no longer includes portal config.
4. **Tenant-service added:** New service for tenant provisioning and database lifecycle.
5. **Frontend SPA:** Included as bounded context. Communicates only via API Gateway.
6. **No Istio:** Kubernetes NetworkPolicy + cert-manager for network security.
7. **6 backend services** (was 5): identity, access-control, org-structure, notification, account, tenant.

## Revision History

- 2026-03-16T10:01:30Z (Run 858978e0): Full rewrite. NATS-only, database-per-tenant, C8 descoped, tenant-service added, frontend context added, no Istio.
- 2026-03-10T05:04:00Z (Run 4f5f5de0): Initial decomposition. 5 services from 8 contexts. gRPC for sync, RLS assumed but overridden by PRD.
