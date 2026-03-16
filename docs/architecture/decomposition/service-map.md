<!-- Generated: 2026-03-16T10:01:30Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->
<!-- Previous Run: 4f5f5de0-118c-4e72-8250-9f5498fd4b9a | Changes: NATS-only (no gRPC), tenant-service added, C8 descoped, api-gateway defined, frontend included -->

# Service Map

## Bounded Context to Service Mapping

The 8 bounded contexts map to **6 deployable backend services** plus 1 frontend application.
C8 (Support Portal) is descoped from Platform Foundation. All inter-service communication
uses NATS JetStream exclusively. HTTP is only at the API Gateway for external clients.

| Service | Bounded Contexts | Rationale |
|---|---|---|
| **identity-service** | BC-1 (Identity & Auth), User Mgmt, Group Mgmt | Users, auth, and groups share the same database. Auth reads user data synchronously for every login. Group membership is tightly coupled to user identity. Splitting would create chatty NATS request-reply calls on every auth request. |
| **access-control-service** | BC-2 (Access Control) | Permission resolution is a hot path called on every access-controlled operation. Dedicated service enables independent scaling and caching. Permission model evolves independently from identity. |
| **org-structure-service** | BC-3 (Org Structure) | Hierarchical trees have distinct data patterns (closure tables). Separate service keeps tree operations isolated. Consumed by any module for scoping. |
| **notification-service** | BC-4 (Notification) | Async/bursty scaling, external SMTP dependency. Isolation prevents SMTP failures from affecting core platform. |
| **account-service** | BC-5 (Account & Branding) | Singleton-per-tenant config with low write frequency. Minimal domain logic. |
| **tenant-service** | BC-6 (Tenant Management) | Orchestrates database provisioning, migrations, and seed data. Uses the only shared (control-plane) database. |
| **api-gateway** | BC-7 (API Gateway) | HTTP-to-NATS bridge. The ONLY HTTP endpoint. WebSocket bridge for real-time events. |
| **Frontend SPA** | BC-8 (Frontend) | React 18+ TypeScript app. Not a Go service. Communicates only via API Gateway HTTP/WebSocket. |

---

## Service Definitions

### 1. identity-service

**Responsibilities:**
- User CRUD with profile management and soft-delete (EP-FND-02)
- Email + password authentication with argon2id hashing (EP-FND-01)
- Session lifecycle: create, validate, expire (30m), invalidate, force-logout
- Password reset flow: token generation, validation, password update
- Group CRUD, group role assignment, group membership (EP-FND-04)
- User role assignment and group membership management
- User directory with search, filter, paginate

**Owned Entities:** User, Session, PasswordResetToken, Credential, Group, UserRoleAssignment, UserGroupMembership, GroupRoleAssignment

**Database:** PostgreSQL (database-per-tenant, no tenant_id columns)

**NATS Subjects (Request-Reply - Served):**
- `tenant.{tid}.identity.user.get` -- Get user by ID
- `tenant.{tid}.identity.user.roles` -- Get user's direct role IDs
- `tenant.{tid}.identity.user.groups` -- Get user's group memberships
- `tenant.{tid}.identity.group.roles` -- Get roles assigned to a group
- `tenant.{tid}.identity.user.validate-session` -- Validate session token
- `tenant.{tid}.identity.user.authenticate` -- Authenticate user credentials

**NATS Events Published:**
- `tenant.{tid}.identity.user.created`
- `tenant.{tid}.identity.user.updated`
- `tenant.{tid}.identity.user.deactivated`
- `tenant.{tid}.identity.user.password-reset.requested`
- `tenant.{tid}.identity.session.force-logout`
- `tenant.{tid}.identity.group.*` (created, updated, deleted, role.assigned, role.removed)
- `tenant.{tid}.identity.user.role.assigned` / `.removed`

**NATS Events Consumed:**
- `tenant.{tid}.tenant.provisioned` -- seed initial data

---

### 2. access-control-service

**Responsibilities:**
- Seed role bootstrapping (Admin, Agent, End-User with comprehensive defaults)
- Role CRUD with seed role protection (EP-FND-03)
- Hardcoded entity-action catalog
- Permission definition as entity-action-scope triplets
- Runtime permission resolution (union of direct + group-inherited, broadest scope wins)
- Permission check API
- Permission result caching with event-driven invalidation

**Owned Entities:** Role, Permission, EntityActionCatalog

**Database:** PostgreSQL (database-per-tenant, no tenant_id columns)

**NATS Subjects (Request-Reply - Served):**
- `tenant.{tid}.access.resolve` -- Resolve user's effective permission set
- `tenant.{tid}.access.check` -- Check single permission (user, entity, action, context)
- `tenant.{tid}.access.roles.list` -- List all roles

**NATS Subjects (Request-Reply - Called):**
- `tenant.{tid}.identity.user.roles` -- identity-svc
- `tenant.{tid}.identity.user.groups` -- identity-svc
- `tenant.{tid}.identity.group.roles` -- identity-svc
- `tenant.{tid}.org.department.subtree` -- org-svc

**NATS Events Published:**
- `tenant.{tid}.access.role.created` / `.updated` / `.deactivated`
- `tenant.{tid}.access.permission.changed`

**NATS Events Consumed:**
- `tenant.{tid}.identity.user.deactivated` -- invalidate permission cache
- `tenant.{tid}.identity.group.role.*` -- invalidate permission cache
- `tenant.{tid}.identity.user.role.*` -- invalidate permission cache
- `tenant.{tid}.tenant.provisioned` -- seed roles and default permissions

---

### 3. org-structure-service

**Responsibilities:**
- Location hierarchy CRUD with tree navigation (EP-FND-05)
- Department hierarchy CRUD with tree navigation
- Closure table maintenance for department subtree queries
- User org assignment (primary location, primary department)
- Prevent deletion of nodes with assigned users

**Owned Entities:** Location, Department, DepartmentClosure

**Database:** PostgreSQL (database-per-tenant, no tenant_id columns). Uses closure table for department subtree.

**NATS Subjects (Request-Reply - Served):**
- `tenant.{tid}.org.department.subtree` -- Department subtree IDs for ABAC
- `tenant.{tid}.org.user.context` -- User's location and department assignment
- `tenant.{tid}.org.location.tree` -- Location hierarchy
- `tenant.{tid}.org.department.tree` -- Department hierarchy

**NATS Subjects (Request-Reply - Called):**
- `tenant.{tid}.identity.user.get` -- Validate user exists for org assignment

**NATS Events Published:**
- `tenant.{tid}.org.location.*` (created, updated, deleted)
- `tenant.{tid}.org.department.*` (created, updated, deleted)
- `tenant.{tid}.org.user.assignment.changed`

**NATS Events Consumed:**
- `tenant.{tid}.identity.user.deactivated` -- freeze org assignment
- `tenant.{tid}.tenant.provisioned` -- initialize schema

---

### 4. notification-service

**Responsibilities:**
- SMTP configuration CRUD with test email (EP-FND-06)
- Email template CRUD with categories, merge fields, enable/disable
- Notification pipeline: accept event -> resolve template -> bind data -> render -> send
- Delivery tracking, retry on transient failures
- Suppress delivery for disabled templates
- Branding injection via account-service data

**Owned Entities:** SmtpConfiguration, EmailTemplate, DeliveryRecord

**Database:** PostgreSQL (database-per-tenant, no tenant_id columns)

**NATS Subjects (Request-Reply - Served):**
- `tenant.{tid}.notification.send` -- Explicit notification request (if needed)
- `tenant.{tid}.notification.templates.list` -- List templates

**NATS Subjects (Request-Reply - Called):**
- `tenant.{tid}.account.branding.get` -- Branding data for template rendering

**NATS Events Published:**
- `tenant.{tid}.notification.email.sent`
- `tenant.{tid}.notification.email.failed`

**NATS Events Consumed:**
- `tenant.{tid}.identity.user.created` -- welcome email
- `tenant.{tid}.identity.user.password-reset.requested` -- password reset email
- `tenant.{tid}.account.branding.updated` -- refresh cached branding
- `tenant.{tid}.tenant.provisioned` -- seed default templates

---

### 5. account-service

**Responsibilities:**
- Account identity configuration: name, logo, primary color (EP-FND-07)
- Locale preferences: timezone, date format with browser-based detection
- Branding data exposure for all consumers
- Logo storage (NATS Object Store)

**Owned Entities:** AccountSettings

**Database:** PostgreSQL (database-per-tenant, no tenant_id columns)

**NATS Subjects (Request-Reply - Served):**
- `tenant.{tid}.account.branding.get` -- Full branding + locale data
- `tenant.{tid}.account.settings.get` -- Account settings

**NATS Events Published:**
- `tenant.{tid}.account.branding.updated`
- `tenant.{tid}.account.locale.updated`

**NATS Events Consumed:**
- `tenant.{tid}.tenant.provisioned` -- seed default settings

---

### 6. tenant-service

**Responsibilities:**
- Tenant registration and provisioning orchestration (DLF-FND-04)
- Dedicated PostgreSQL database creation per tenant
- Coordinated schema migration across all tenant databases
- Seed data injection (triggers seed events for other services)
- Connection pool management and TenantDBResolver registry
- Tenant metadata in shared control-plane database
- Tenant suspension and lifecycle management

**Owned Entities:** Tenant, TenantDatabase

**Database:** PostgreSQL -- SHARED control-plane database (the ONLY non-tenant-scoped DB)

**NATS Subjects (Request-Reply - Served):**
- `tenant.resolve` -- Resolve tenant ID to database connection info (no tid prefix; pre-tenant-context)
- `tenant.{tid}.tenant.status` -- Get tenant status

**NATS Events Published:**
- `tenant.{tid}.tenant.registered`
- `tenant.{tid}.tenant.provisioned`
- `tenant.{tid}.tenant.suspended`
- `tenant.{tid}.tenant.migration.completed`

**NATS Events Consumed:**
- None (orchestrator, event producer)

---

### 7. api-gateway

**Responsibilities:**
- HTTP REST API for frontend SPA (the ONLY HTTP surface in the system)
- HTTP-to-NATS request-reply translation
- JWT validation (Cognito-issued tokens) and tenant context extraction
- WebSocket endpoint for real-time frontend updates
- NATS event subscription for WebSocket bridge
- Rate limiting, CORS, request logging, input validation
- OpenAPI 3.1 specification (external-facing only)

**Database:** None (stateless)

**Inbound:** HTTP REST + WebSocket from frontend SPA
**Outbound:** NATS request-reply to all backend services
**Subscribes:** NATS domain events for WebSocket forwarding to frontend

---

## Service Dependency Matrix

| Service | NATS Request-Reply Deps | NATS Event Deps |
|---|---|---|
| identity-service | none | tenant.provisioned |
| access-control-service | identity-svc, org-svc | identity.user.deactivated, identity.*.role.* |
| org-structure-service | identity-svc | identity.user.deactivated, tenant.provisioned |
| notification-service | account-svc | identity.user.created, identity.password-reset, account.branding.updated, tenant.provisioned |
| account-service | none | tenant.provisioned |
| tenant-service | none | none |
| api-gateway | all backend services | domain events (for WebSocket) |

```
                  +-------------------+
                  |  tenant-service   | (shared control-plane DB)
                  |  no dependencies  |
                  +--------+----------+
                           | tenant.provisioned (event)
                           v
              (all services consume this event)

  +-------------------+                 +-------------------+
  | account-service   |                 | identity-service  |
  | no dependencies   |                 | no dependencies   |
  +--------+----------+                 +--------+----------+
           | branding (NATS req)                 | events (async)
           v                                     v
  +-------------------+                 +-------------------+
  | notification-svc  |                 | access-ctrl-svc   |
  | (+ external SMTP) |                 | + NATS req to     |
  +-------------------+                 | identity + org    |
                                        +--------+----------+
                                                 | NATS req (dept subtree)
                                                 v
                                        +-------------------+
                                        | org-structure-svc |
                                        | + NATS req to     |
                                        | identity          |
                                        +-------------------+
```

---

## Communication Patterns (NON-NEGOTIABLE: NATS Only)

| From | To | Pattern | Protocol | Use Case |
|---|---|---|---|---|
| api-gateway | all backend services | Sync request | NATS request-reply | All external API calls translated to NATS |
| access-ctrl-svc | identity-svc | Sync request | NATS request-reply | User roles, group memberships |
| access-ctrl-svc | org-svc | Sync request | NATS request-reply | Department subtree for ABAC |
| org-svc | identity-svc | Sync request | NATS request-reply | Validate user for org assignment |
| notification-svc | account-svc | Sync request | NATS request-reply | Branding for template rendering |
| identity-svc | notification-svc | Async event | NATS JetStream pub/sub | user.created, password.reset |
| identity-svc | access-ctrl-svc | Async event | NATS JetStream pub/sub | user.deactivated, role changes |
| account-svc | notification-svc | Async event | NATS JetStream pub/sub | branding.updated |
| tenant-svc | all services | Async event | NATS JetStream pub/sub | tenant.provisioned |
| frontend SPA | api-gateway | HTTP REST + WebSocket | HTTP (ONLY external) | All user-facing operations |

**Prohibited:** No HTTP between services. No gRPC anywhere. No service package imports.

---

## Deployment Units

Each service is a Kubernetes Deployment in the `platform` namespace, managed by Helm
and deployed via ArgoCD. Network isolation via Kubernetes NetworkPolicy (no Istio).
TLS via cert-manager for internal communications.

| Service | Min Replicas | Scaling Trigger | Notes |
|---|---|---|---|
| identity-service | 2 | CPU > 70%, RPS | Auth on every request path |
| access-control-service | 2 | CPU > 70%, RPS | Permission checks on every operation |
| org-structure-service | 1 | CPU > 70% | Low traffic, org changes infrequent |
| notification-service | 1 | NATS consumer lag | Scales on notification queue depth |
| account-service | 1 | -- | Very low traffic, singleton settings |
| tenant-service | 1 | -- | Low traffic, provisioning is infrequent |
| api-gateway | 2 | CPU > 70%, RPS | All external traffic flows through here |

---

## Tenant Isolation at Service Level (CANONICAL STRATEGY)

**Owner: system-decomposer (per Ownership Matrix)**

Every service MUST implement these 5 layers:

1. **JWT Claims:** Cognito-issued JWTs contain `tenant_id` claim. API Gateway validates JWT and extracts tenant context. Tenant context propagated to NATS message headers.

2. **Go Middleware:** Extracts `tenant_id` from NATS message headers (for inter-service) or JWT (for API Gateway). Sets in `context.Context`. Rejects requests without valid tenant.

3. **Database-per-Tenant:** Each tenant has a dedicated PostgreSQL database. `TenantDBResolver` middleware routes queries to the correct database connection pool based on tenant context. No `tenant_id` columns in tables. Lazy pool initialization for efficient resource usage.

4. **NATS Subject Hierarchy:** All event subjects include tenant segment: `tenant.{tenant_id}.*`. Consumers filter by tenant. NATS account-level permissions restrict cross-tenant access.

5. **Observability:** Every log line (Zap), trace span (OpenTelemetry), and metric label includes `tenant_id`.

**Exception:** tenant-service uses a shared control-plane database for tenant registry. This is the ONLY exception to the database-per-tenant rule.
