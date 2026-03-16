<!-- Generated: 2026-03-16T10:20:00Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->

# API Contracts — Platform Foundation

## Architecture Principle

**ALL inter-service communication is NATS JetStream only.** HTTP is exclusively for the API
Gateway boundary with external clients (Frontend SPA). No gRPC anywhere.

```
Frontend SPA
    |
    | HTTP REST + WebSocket (TLS)
    v
API Gateway (HTTP-to-NATS bridge)
    |
    | NATS JetStream (request-reply or pub/sub)
    v
Backend Services: identity | access-control | org-structure | notification | account | tenant
```

---

## 1. Subject Naming Convention

```
tenant.{tenant_id}.<domain>.<entity>.<verb>
```

- `tenant_id` — UUID extracted from Cognito JWT, injected by API Gateway
- `domain`    — service domain: `identity`, `access`, `org`, `notification`, `account`, `tenant`
- `entity`    — aggregate root noun: `user`, `group`, `role`, `department`, `location`, etc.
- `verb`      — action (events: past tense; request-reply: imperative noun or short phrase)

**Special case:** `tenant.resolve` — no `tenant_id` prefix (called pre-tenant-context to
look up the DB connection for a tenant by slug/subdomain).

---

## 2. NATS Message Envelope

All NATS messages (events and request-reply) use a CloudEvents-compatible envelope:

```json
{
  "specversion": "1.0",
  "id": "<uuid-v4>",
  "source": "<service-name>",
  "type": "<full-subject>",
  "time": "<RFC3339>",
  "datacontenttype": "application/json",
  "data": { }
}
```

**NATS Message Headers (mandatory on every message):**

| Header | Value | Source |
|---|---|---|
| `X-Tenant-ID` | UUID | API Gateway (from JWT) / propagated between services |
| `X-Correlation-ID` | UUID | API Gateway (generated per request) |
| `X-User-ID` | UUID | API Gateway (from JWT sub claim) |
| `X-Source-Service` | string | Publishing service name |
| `Content-Type` | `application/json` | Fixed |

**Error reply envelope** (for request-reply failures):

```json
{
  "specversion": "1.0",
  "id": "<uuid>",
  "source": "<service>",
  "type": "error",
  "time": "<RFC3339>",
  "datacontenttype": "application/json",
  "data": {
    "code": "<ERROR_CODE>",
    "message": "<human-readable>",
    "details": {}
  }
}
```

---

## 3. Authentication Token Propagation (Learned Pattern F-01)

### External Flow (JWT → NATS Headers)

```
1. Client sends: Authorization: Bearer <Cognito Access Token>
2. API Gateway validates JWT signature via Cognito JWKS (cached, refreshed on rotation)
3. API Gateway extracts: sub → X-User-ID, custom:tenant_id → X-Tenant-ID
4. API Gateway creates NATS message with mandatory headers (see above)
5. Backend service extracts headers into context.Context via NATS middleware
6. TenantDBResolver uses X-Tenant-ID to route to the correct PostgreSQL database
```

### Cognito JWT Claims (Required Custom Attributes)

```json
{
  "sub": "<user-uuid>",
  "email": "user@example.com",
  "custom:tenant_id": "<tenant-uuid>",
  "iss": "https://cognito-idp.<region>.amazonaws.com/<pool-id>",
  "exp": 1234567890
}
```

### Token Storage Strategy

- **Access Token:** Memory-only (Redux store / in-memory variable). Never persisted to
  localStorage or sessionStorage. Short-lived (1 hour, Cognito default).
- **Refresh Token:** httpOnly, Secure, SameSite=Strict cookie. Never accessible via JavaScript.
  Rotated on every use (Cognito rotation enabled).
- **Session Record:** identity-service maintains a `sessions` table. On logout,
  `invalidated_at` is set, preventing further use.

### Token Refresh Flow

```
1. Client detects access token expired (401 response or proactive timer)
2. Client calls: POST /v1/auth/refresh (cookie is sent automatically)
3. API Gateway reads refresh token from httpOnly cookie
4. API Gateway calls Cognito token endpoint to refresh
5. API Gateway returns new access token in response body
6. API Gateway sets rotated refresh token in new httpOnly cookie
7. Old refresh token is invalidated (Cognito rotation)
```

### Token Revocation Strategy

- **Logout:** `POST /v1/auth/logout` — API Gateway publishes NATS request to identity-service
  to set `sessions.invalidated_at`. Cognito refresh token is also revoked via Cognito API.
  Access token is short-lived (1h); revocation gap is bounded.
- **Force Logout:** Admin calls `POST /v1/users/{userId}/force-logout`. identity-service
  invalidates all active sessions and publishes `identity.session.force-logout` event.
  Access-control-service invalidates permission cache for that user.
- **Account Suspension:** tenant-service publishes `tenant.suspended`. All services reject
  requests with that `X-Tenant-ID`.

---

## 4. OPA Authorization Pattern (Learned Pattern F-02)

Every mutating API Gateway endpoint (POST, PUT, PATCH, DELETE) enforces OPA before forwarding
to NATS. Read endpoints enforce OPA for sensitive data access.

### OPA Query Context

```json
{
  "input": {
    "user_id": "<from JWT sub>",
    "tenant_id": "<from JWT custom:tenant_id>",
    "action": "<create|update|delete|manage>",
    "entity": "<resource-type>",
    "resource_id": "<path-param if applicable>"
  }
}
```

OPA resolves effective permissions from access-control-service results (cached in NATS KV store
with event-driven invalidation). Self-service operations bypass OPA and use identity-only check.

### OPA Policy Mapping

| OPA Policy | HTTP Endpoints | Required Permission | Self-Service Boundary |
|---|---|---|---|
| `platform.users.manage` | POST/PUT/DELETE `/v1/users` | `user.manage.all` | Admin only |
| `platform.users.self` | PUT `/v1/users/{self}` | Identity check only | Authenticated user |
| `platform.roles.manage` | POST/PUT/DELETE `/v1/roles` | `role.manage.all` | Admin only |
| `platform.groups.manage` | POST/PUT/DELETE `/v1/groups` | `group.manage.all` | Admin only |
| `platform.org.manage` | POST/PUT/DELETE `/v1/locations`, `/v1/departments` | `org.manage.all` | Admin only |
| `platform.account.manage` | PUT `/v1/account` | `account.manage.all` | Admin only |
| `platform.notification.manage` | POST/PUT/DELETE `/v1/smtp`, `/v1/templates` | `notification.manage.all` | Admin only |
| `platform.tenant.provision` | POST `/v1/tenants` | System-level (no tenant context) | Platform operator |

---

## 5. API Versioning Strategy

- **NATS Subjects:** Version segment `vN` embedded when breaking change required:
  `tenant.{tid}.identity.v2.user.get`. Initial version has no `vN` (implicitly v1).
  Old and new versions coexist until all consumers migrate.
- **API Gateway HTTP:** URL path versioning: `/v1/...`. All current endpoints are `/v1/`.
  New breaking versions deploy as `/v2/` alongside `/v1/`.
  Deprecation response header `Sunset: <date>` added 6 months before removal.
- **AsyncAPI specs:** `info.version` field incremented on any contract change.

---

## 6. Rate Limiting

| Endpoint Group | Limit | Burst | Enforcement |
|---|---|---|---|
| `POST /v1/auth/login` | 10 req/min/IP | 5 | Brute-force protection |
| `POST /v1/auth/password-reset/request` | 3 req/min/IP | 2 | Abuse prevention |
| Tenant provisioning endpoints | 5 req/min/operator | 2 | Admin gate |
| Standard tenant API | 500 req/min/tenant | 50 | Per-tenant quota |
| WebSocket connections | 10 concurrent/user | — | Per-user |

Headers returned: `X-RateLimit-Limit`, `X-RateLimit-Remaining`, `X-RateLimit-Reset`.

---

## 7. Standard Response Envelope (HTTP / API Gateway)

```json
{
  "data": { },
  "error": null,
  "meta": {
    "total": 150,
    "page": 1,
    "limit": 20,
    "next_cursor": "<opaque>",
    "prev_cursor": "<opaque>"
  }
}
```

Error response:

```json
{
  "data": null,
  "error": {
    "code": "VALIDATION_FAILED",
    "message": "Human-readable description",
    "details": [{ "field": "email", "reason": "must be a valid email" }],
    "request_id": "<correlation-uuid>"
  },
  "meta": null
}
```

| Code | HTTP Status | Meaning |
|---|---|---|
| `VALIDATION_FAILED` | 400 | Request body or params invalid |
| `UNAUTHORIZED` | 401 | JWT missing, invalid, or expired |
| `FORBIDDEN` | 403 | OPA policy denied |
| `NOT_FOUND` | 404 | Resource does not exist |
| `CONFLICT` | 409 | Unique constraint violated |
| `UNPROCESSABLE` | 422 | Semantic validation failed |
| `RATE_LIMITED` | 429 | Rate limit exceeded |
| `INTERNAL_ERROR` | 500 | Unexpected server error |
| `SERVICE_UNAVAILABLE` | 503 | NATS request-reply timeout |

---

## 8. WebSocket Real-Time Bridge

Endpoint: `GET /v1/ws` (upgrade with `Authorization: Bearer <token>`)

API Gateway subscribes to `tenant.{tenant_id}.>` on NATS and forwards selected events
to connected WebSocket clients for that tenant.

| NATS Subject | WS Event Type | Purpose |
|---|---|---|
| `tenant.{tid}.identity.user.created` | `user.created` | Directory refresh |
| `tenant.{tid}.identity.user.deactivated` | `user.deactivated` | Force client logout |
| `tenant.{tid}.access.role.created` | `role.created` | Permissions refresh |
| `tenant.{tid}.access.permission.changed` | `permission.changed` | Permissions refresh |
| `tenant.{tid}.org.department.created` | `org.department.created` | Tree refresh |
| `tenant.{tid}.account.branding.updated` | `account.branding.updated` | Branding refresh |
| `tenant.{tid}.tenant.provisioned` | `tenant.ready` | Provisioning status |

---

## 9. NATS Subject Hierarchy Tree

```
tenant.{tenant_id}
  identity
    user
      .created         (event — published by identity-svc)
      .updated         (event — published by identity-svc)
      .deactivated     (event — published by identity-svc)
      .get             (request-reply — served by identity-svc)
      .roles           (request-reply — served by identity-svc)
      .groups          (request-reply — served by identity-svc)
      .validate-session(request-reply — served by identity-svc)
      .authenticate    (request-reply — served by identity-svc)
      .role.assigned   (event)
      .role.removed    (event)
      .password-reset.requested (event)
      .session.force-logout     (event)
    group
      .created         (event)
      .updated         (event)
      .deleted         (event)
      .roles           (request-reply)
      .role.assigned   (event)
      .role.removed    (event)
  access
    .resolve           (request-reply — served by access-ctrl-svc)
    .check             (request-reply — served by access-ctrl-svc)
    .roles.list        (request-reply — served by access-ctrl-svc)
    role
      .created         (event)
      .updated         (event)
      .deactivated     (event)
    permission
      .changed         (event)
  org
    .department.subtree(request-reply — served by org-svc)
    .user.context      (request-reply — served by org-svc)
    .location.tree     (request-reply — served by org-svc)
    .department.tree   (request-reply — served by org-svc)
    location
      .created / .updated / .deleted (events)
    department
      .created / .updated / .deleted (events)
    user
      .assignment.changed (event)
  notification
    .send              (request-reply — served by notification-svc)
    .templates.list    (request-reply — served by notification-svc)
    email
      .sent / .failed  (events)
  account
    .branding.get      (request-reply — served by account-svc)
    .settings.get      (request-reply — served by account-svc)
    branding
      .updated         (event)
    locale
      .updated         (event)
  tenant
    .status            (request-reply — served by tenant-svc)
    .registered / .provisioned / .suspended / .migration.completed (events)

tenant.resolve           (request-reply — served by tenant-svc, NO tenant prefix)
```

---

## 10. Output Files

| File | Format | Purpose |
|---|---|---|
| `api/contracts.md` | Markdown | This document — overall design decisions |
| `api/auth-flow.md` | Markdown | JWT lifecycle, refresh, revocation |
| `api/openapi-specs/api-gateway.yaml` | OpenAPI 3.1 | HTTP endpoints for Frontend SPA (API Gateway only) |
| `api/asyncapi-specs/identity-service.yaml` | AsyncAPI 2.6 | identity-service NATS contracts |
| `api/asyncapi-specs/access-control-service.yaml` | AsyncAPI 2.6 | access-control-service NATS contracts |
| `api/asyncapi-specs/org-structure-service.yaml` | AsyncAPI 2.6 | org-structure-service NATS contracts |
| `api/asyncapi-specs/notification-service.yaml` | AsyncAPI 2.6 | notification-service NATS contracts |
| `api/asyncapi-specs/account-service.yaml` | AsyncAPI 2.6 | account-service NATS contracts |
| `api/asyncapi-specs/tenant-service.yaml` | AsyncAPI 2.6 | tenant-service NATS contracts |

---

## Previous Version (Run 4f5f5de0)

Previous run used gRPC for inter-service calls and per-service OpenAPI specs for internal
communication. Both are prohibited by the event-driven mandate. The previous contracts.md
has been fully replaced. Key differences:

- gRPC service definitions removed; all replaced with NATS request-reply subjects
- Per-service OpenAPI specs (`/openapi-specs/identity-service.yaml`, etc.) replaced by
  per-service AsyncAPI specs (`/asyncapi-specs/*.yaml`)
- Single API Gateway OpenAPI spec replaces distributed HTTP specs
- NATS subject hierarchy is now the primary API contract (not HTTP endpoints)
- OPA authorization policy documented for every mutating endpoint (F-02)
- JWT token storage, refresh, and revocation documented explicitly (F-01)

## Revision History

- 2026-03-16T10:20:00Z (Run 858978e0): Full rewrite. NATS-only. Removed all gRPC refs.
  Added OPA policy mapping (F-02), JWT lifecycle (F-01), tenant-service subjects,
  WebSocket bridge table, updated subject hierarchy. Single API Gateway OpenAPI spec.
- 2026-03-10T05:13:00Z (Run 4f5f5de0): Initial contracts. Had gRPC inter-service, portal
  endpoints (C8), multiple per-service OpenAPI specs. Now superseded.
