<!-- Generated: 2026-03-16T10:20:00Z | Run: 858978e0-72d7-4160-8f9a-9494cf138bb9 -->

# Authentication & JWT Lifecycle

## 1. Authentication Architecture

The platform uses AWS Cognito as the identity provider for JWT issuance. The API Gateway
validates JWTs and bridges authentication into the NATS message bus. Backend services never
directly validate JWTs — they trust the `X-User-ID` and `X-Tenant-ID` NATS headers set by
the API Gateway.

```
Browser / Frontend SPA
    |
    | POST /v1/auth/login {email, password}
    v
API Gateway
    |
    | NATS req-reply: tenant.{tid}.identity.user.authenticate
    v
identity-service
    |-- verifies argon2id password hash
    |-- creates Session record (session table, 30-min inactivity)
    |-- returns session_id + user metadata
    |
API Gateway
    |-- calls Cognito InitiateAuth to get JWT pair
    |-- returns access_token in response body
    |-- sets refresh_token in httpOnly cookie
    v
Frontend SPA
    |-- stores access_token in memory (Redux store)
    |-- refresh_token cookie managed by browser (httpOnly, not accessible via JS)
```

---

## 2. Token Types and Storage

| Token | Storage | Lifetime | Accessible from JS |
|---|---|---|---|
| Access Token (JWT) | Memory only (Redux store) | 1 hour (Cognito default) | Yes (must never be persisted) |
| Refresh Token | httpOnly cookie | 30 days (Cognito default) | No (deliberately inaccessible) |
| Session Record | PostgreSQL sessions table | 30-min inactivity | Not applicable (server-side) |

**Security rationale for httpOnly cookie:**

- Prevents XSS attacks from stealing the refresh token
- `SameSite=Strict` prevents CSRF from triggering token refresh
- `Secure` flag ensures HTTPS-only transmission
- Access token in memory is lost on tab/browser close (forces re-authentication)

---

## 3. JWT Claims Structure (Cognito Custom Attributes)

```json
{
  "sub": "3fa85f64-5717-4562-b3fc-2c963f66afa6",
  "email": "user@example.com",
  "custom:tenant_id": "7c9e6679-7425-40de-944b-e07fc1f90ae7",
  "custom:user_id": "3fa85f64-5717-4562-b3fc-2c963f66afa6",
  "iss": "https://cognito-idp.us-east-1.amazonaws.com/us-east-1_XXXXX",
  "aud": "<client-id>",
  "token_use": "access",
  "exp": 1710590400,
  "iat": 1710586800
}
```

**NATS Header Extraction by API Gateway:**

```
JWT.sub                  → X-User-ID header
JWT.custom:tenant_id     → X-Tenant-ID header
Generated per request    → X-Correlation-ID header
"api-gateway"            → X-Source-Service header
```

---

## 4. JWKS Caching and Rotation

The API Gateway fetches Cognito JWKS from:
`https://cognito-idp.<region>.amazonaws.com/<pool-id>/.well-known/jwks.json`

- Cache duration: 1 hour (configurable). Refreshed immediately on `kid` not found (key rotation).
- Algorithm: RS256 (Cognito default). ES256 not currently used.
- Validation checks: signature, `exp`, `iss` (pool URL), `aud` (client ID), `token_use=access`.

---

## 5. Session Management

identity-service maintains a `sessions` table:

```
sessions
  id            UUID (session identifier, used as Cognito session correlation)
  user_id       UUID
  token_hash    VARCHAR (HMAC of Cognito access token, for revocation lookup)
  expires_at    TIMESTAMPTZ (extended on each validated request, 30-min inactivity)
  invalidated_at TIMESTAMPTZ (set on logout or force-logout)
```

**Session validation flow (per request):**

```
API Gateway validates JWT (signature + expiry)
    |
    | NATS req-reply: tenant.{tid}.identity.user.validate-session
    |  payload: { session_id, token_hash }
    v
identity-service
    |-- checks sessions table: not invalidated, not expired
    |-- updates expires_at (extends inactivity window)
    |-- returns: { valid: true, user_id, status: "active" }
    v
API Gateway: proceed with request if valid
             reject with 401 if invalid/expired
```

**Performance note:** Session validation result is cached in NATS KV store
(`SESSION_CACHE` bucket, TTL 5 minutes) to avoid a NATS round-trip on every request.
Cache is invalidated immediately on logout/force-logout events.

---

## 6. Token Refresh Flow

```
1. Frontend detects expiry (proactive: 5-min before exp via timer, or reactive: 401)
2. Frontend: POST /v1/auth/refresh
   - No body
   - Refresh token sent automatically via httpOnly cookie
3. API Gateway reads refresh_token cookie
4. API Gateway calls: Cognito TOKEN endpoint (grant_type=refresh_token)
5. Cognito validates refresh token, returns new access_token + new refresh_token
6. API Gateway:
   - Returns new access_token in response body
   - Sets new refresh_token in rotated httpOnly cookie
   - Old refresh_token is now invalid (Cognito rotation)
7. Frontend stores new access_token in memory

On refresh failure (e.g., refresh token expired or revoked):
   - API Gateway returns 401
   - Frontend clears in-memory access_token
   - Frontend redirects to /login
```

---

## 7. Logout and Revocation

### User-Initiated Logout

```
1. Frontend: POST /v1/auth/logout
2. API Gateway:
   - NATS req: tenant.{tid}.identity.user.authenticate (invalidate session)
   - Calls Cognito RevokeToken to invalidate refresh token
   - Clears httpOnly refresh_token cookie (Max-Age=0)
3. identity-service:
   - Sets sessions.invalidated_at = now()
   - Publishes: tenant.{tid}.identity.session.force-logout (event)
4. access-control-service consumes event: invalidates permission cache for user
5. Frontend: clears in-memory access_token, redirects to /login
```

### Admin Force Logout

```
1. Admin: POST /v1/users/{userId}/force-logout
2. API Gateway: NATS req: tenant.{tid}.identity.user.authenticate
3. identity-service:
   - Invalidates ALL active sessions for user
   - Publishes: tenant.{tid}.identity.session.force-logout (event, includes all session IDs)
4. API Gateway receives confirmation
5. On next request from target user:
   - JWT may still be valid (max 1h gap) but session record is invalidated
   - validate-session returns invalid, request rejected with 401
```

### Tenant Suspension

```
1. tenant-service publishes: tenant.{tid}.tenant.suspended
2. API Gateway consumes event, adds tenant_id to an in-memory deny set
3. All subsequent requests from that tenant rejected with 403 (tenant suspended)
4. Access-control-service invalidates all permission caches for the tenant
```

---

## 8. Password Reset Flow

```
1. User: POST /v1/auth/password-reset/request { email }
2. API Gateway: NATS req: tenant.{tid}.identity.user.authenticate
3. identity-service:
   - Locates user by email
   - Creates PasswordResetToken (hashed, 1-hour expiry, single-use)
   - Publishes: tenant.{tid}.identity.user.password-reset.requested
     payload: { user_id, reset_token, expires_at }
4. notification-service consumes event:
   - Fetches account branding (NATS req to account-service)
   - Renders password reset email template with reset link
   - Delivers via SMTP
5. API Gateway returns 200 (regardless of whether email exists, to prevent enumeration)

Reset confirmation:
1. User clicks link: POST /v1/auth/password-reset/confirm { token, new_password }
2. identity-service:
   - Validates token (not used, not expired)
   - Updates password_hash (argon2id)
   - Sets token.used_at = now() (single-use enforcement)
   - Invalidates all existing sessions for the user
```

---

## 9. Cognito Integration Details

| Parameter | Value | Notes |
|---|---|---|
| User Pool type | Standard user pool | Not federated identity pool |
| Sign-in method | Email + password | No SSO, no MFA (prototype scope) |
| Custom attributes | `custom:tenant_id` | Non-mutable after creation |
| Access token expiry | 1 hour | Configurable 5 min – 24 hours |
| Refresh token expiry | 30 days | Configurable 1 day – 10 years |
| Token rotation | Enabled | Each refresh invalidates old token |
| Advanced security | Optional (prototype) | Enable for production |
| JWKS endpoint | Auto-provided by Cognito | Cached by API Gateway |

**Cognito User Pool creation:** Triggered by tenant-service during tenant provisioning.
Each tenant MAY share the platform's Cognito User Pool but uses separate User Pool Groups
partitioned by `custom:tenant_id`. For full isolation, a dedicated User Pool per tenant
is an option post-prototype.
