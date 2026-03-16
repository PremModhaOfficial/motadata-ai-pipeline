<!-- Generated: 2026-03-16T10:20:00Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->

# API Design Summary

## Architecture Principle
ALL inter-service communication is NATS JetStream only (request-reply or pub/sub).
HTTP is ONLY for API Gateway to external clients. No gRPC anywhere.

## API Gateway External Endpoints (the only HTTP surface)

All endpoints under `/v1/`. Single OpenAPI 3.1 spec at `api/openapi-specs/api-gateway.yaml`.

| Group | Endpoints | Key Operations |
|---|---|---|
| auth | 4 | login, logout, refresh, password-reset |
| users | 9 | CRUD, deactivate, force-logout, role/group assignment |
| groups | 7 | CRUD, role/member management |
| roles | 7 | CRUD, deactivate, permission management |
| org | 8 | Location/department trees, user org assignment |
| notification | 8 | SMTP config, templates, delivery records |
| account | 3 | Settings update, logo upload, public branding |
| tenant | 2 | Provision, status (operator use) |
| realtime | 1 | WebSocket upgrade `/v1/ws` |

**Total: ~49 endpoints** (HTTP only at API Gateway)

## NATS Subject Hierarchy Tree (Primary Contract)

```
tenant.{tenant_id}
  identity
    user: .created .updated .deactivated .get .roles .groups
           .validate-session .authenticate .role.assigned .role.removed
           .password-reset.requested .session.force-logout
    group: .created .updated .deleted .roles .role.assigned .role.removed
  access
    .resolve .check .roles.list
    role: .created .updated .deactivated
    permission: .changed
  org
    .department.subtree .user.context .location.tree .department.tree
    location: .created .updated .deleted
    department: .created .updated .deleted
    user: .assignment.changed
  notification
    .send .templates.list
    email: .sent .failed
  account
    .branding.get .settings.get
    branding: .updated
    locale: .updated
  tenant
    .status .registered .provisioned .suspended .migration.completed

tenant.resolve   (no tenant prefix — pre-context lookup)
```

## NATS Request-Reply Catalog

| Subject | Served By | Called By | Purpose |
|---|---|---|---|
| `tenant.resolve` | tenant-svc | api-gateway | Resolve slug → DB connection |
| `tenant.{tid}.tenant.status` | tenant-svc | api-gateway | Check tenant status |
| `tenant.{tid}.identity.user.authenticate` | identity-svc | api-gateway | Login / force-logout |
| `tenant.{tid}.identity.user.validate-session` | identity-svc | api-gateway | Per-request auth |
| `tenant.{tid}.identity.user.get` | identity-svc | api-gw, access-ctrl, org-svc | User by ID |
| `tenant.{tid}.identity.user.roles` | identity-svc | access-ctrl-svc | Direct role IDs |
| `tenant.{tid}.identity.user.groups` | identity-svc | access-ctrl-svc | Group IDs |
| `tenant.{tid}.identity.group.roles` | identity-svc | access-ctrl-svc | Group's role IDs |
| `tenant.{tid}.access.resolve` | access-ctrl-svc | api-gateway | Full permission set |
| `tenant.{tid}.access.check` | access-ctrl-svc | api-gateway | Single permission check |
| `tenant.{tid}.access.roles.list` | access-ctrl-svc | api-gateway | Role catalog |
| `tenant.{tid}.org.department.subtree` | org-svc | access-ctrl-svc | Dept IDs for ABAC |
| `tenant.{tid}.org.user.context` | org-svc | api-gateway | User location/dept |
| `tenant.{tid}.org.location.tree` | org-svc | api-gateway | Location hierarchy |
| `tenant.{tid}.org.department.tree` | org-svc | api-gateway | Department hierarchy |
| `tenant.{tid}.notification.send` | notification-svc | api-gateway, downstream | Send email |
| `tenant.{tid}.notification.templates.list` | notification-svc | api-gateway | Template list |
| `tenant.{tid}.account.branding.get` | account-svc | api-gw, notification-svc | Branding data |
| `tenant.{tid}.account.settings.get` | account-svc | api-gateway | Full settings |

## Event Catalog

| Event Subject | Publisher | Subscribers | Trigger |
|---|---|---|---|
| `identity.user.created` | identity-svc | notification-svc | Welcome email |
| `identity.user.deactivated` | identity-svc | access-ctrl-svc, org-svc | Cache invalidation, freeze org |
| `identity.user.password-reset.requested` | identity-svc | notification-svc | Reset email |
| `identity.session.force-logout` | identity-svc | access-ctrl-svc | Cache eviction |
| `identity.user.role.assigned/removed` | identity-svc | access-ctrl-svc | Cache invalidation |
| `identity.group.role.assigned/removed` | identity-svc | access-ctrl-svc | Cache invalidation |
| `access.role.created/updated/deactivated` | access-ctrl-svc | (audit) | Role lifecycle |
| `access.permission.changed` | access-ctrl-svc | (audit) | Permission update |
| `org.location/department.*` | org-svc | (audit) | Org change |
| `org.user.assignment.changed` | org-svc | (audit) | Org assignment |
| `account.branding.updated` | account-svc | notification-svc | Refresh branding cache |
| `account.locale.updated` | account-svc | (audit) | Locale change |
| `notification.email.sent/failed` | notification-svc | (audit) | Delivery tracking |
| `tenant.registered` | tenant-svc | (observability) | Registration |
| `tenant.provisioned` | tenant-svc | ALL services | Seed initial data |
| `tenant.suspended` | tenant-svc | api-gateway, all services | Deny all requests |
| `tenant.migration.completed` | tenant-svc | (monitoring) | Migration tracking |

## Auth Propagation Flow (JWT → NATS Headers)

```
1. Client: Authorization: Bearer <Cognito JWT>
2. API Gateway: validates JWT (JWKS cache), extracts sub + custom:tenant_id
3. API Gateway → NATS message headers:
     X-Tenant-ID:       <tenant_id from JWT>
     X-User-ID:         <sub from JWT>
     X-Correlation-ID:  <generated UUID>
     X-Source-Service:  "api-gateway"
4. Backend service: extracts headers into context.Context
5. TenantDBResolver: routes X-Tenant-ID to correct PostgreSQL database
```

Token storage: access_token in memory (Redux), refresh_token in httpOnly cookie.
Refresh endpoint: `POST /v1/auth/refresh` (reads cookie, rotates refresh token).
Revocation: session record in identity-service + Cognito token revocation on logout.

## OPA Policy Mapping (F-02 — per mutating endpoint)

Every mutating endpoint has `x-opa-policy` and `x-opa-required-permission` annotations.
Self-service operations (own profile update, own logout) use identity check only.
See `api/openapi-specs/api-gateway.yaml` for per-endpoint OPA annotations.

## Output Files

| File | Format | Purpose |
|---|---|---|
| `api/contracts.md` | Markdown | Design decisions, patterns |
| `api/auth-flow.md` | Markdown | JWT lifecycle, refresh, revocation |
| `api/openapi-specs/api-gateway.yaml` | OpenAPI 3.1 | HTTP surface (API Gateway only) |
| `api/asyncapi-specs/identity-service.yaml` | AsyncAPI 2.6 | identity-svc NATS contracts |
| `api/asyncapi-specs/access-control-service.yaml` | AsyncAPI 2.6 | access-ctrl NATS contracts |
| `api/asyncapi-specs/org-structure-service.yaml` | AsyncAPI 2.6 | org-svc NATS contracts |
| `api/asyncapi-specs/notification-service.yaml` | AsyncAPI 2.6 | notification-svc NATS contracts |
| `api/asyncapi-specs/account-service.yaml` | AsyncAPI 2.6 | account-svc NATS contracts |
| `api/asyncapi-specs/tenant-service.yaml` | AsyncAPI 2.6 | tenant-svc NATS contracts |

## Key Design Decisions

1. NATS request-reply replaces all gRPC. No proto files. One AsyncAPI spec per service.
2. Single API Gateway OpenAPI spec (not per-service). All HTTP routes in one file.
3. JWT access_token in memory; refresh_token in httpOnly cookie (F-01).
4. `x-opa-policy` extension on every mutating endpoint (F-02).
5. `tenant.resolve` subject has no tenant prefix (pre-context lookup for API Gateway).
6. CloudEvents 1.0 envelope for all NATS messages.
7. Cursor-based pagination for all list endpoints.
8. No PATCH endpoints — PUT replaces full resource (idempotent, simpler).

## Previous Version Archive

Previous run (4f5f5de0) used: gRPC proto files, per-service OpenAPI specs, portal
endpoints (C8), RLS-based tenant propagation, and a single bundled events.yaml.
All superseded. No proto files. No per-service OpenAPI specs. AsyncAPI is primary.

## Revision History

- 2026-03-16T10:20:00Z (Run 858978e0): Full rewrite. NATS-only. Single API Gateway OpenAPI.
  Per-service AsyncAPI specs. OPA annotations (F-02). JWT lifecycle (F-01). tenant-service
  subjects added. C8/portal endpoints removed. database-per-tenant (no tenant_id in DTOs).
- 2026-03-10T05:18:00Z (Run 4f5f5de0): Initial design. Had gRPC, per-service OpenAPI, portal.
