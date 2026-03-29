# identity-service

User identity, authentication, authorization, and organizational structure for the Motadata ITSM platform.

## Purpose

The identity-service manages all user-facing identity concerns: account creation, session-based authentication, password lifecycle, role-based access control (RBAC), user groups, organizational locations, and departments. It is the sole authority for credentials and permission resolution within a tenant. All database operations are delegated to the data-access-layer via NATS request-reply; the service never touches PostgreSQL directly.

## Architecture

```
cmd/identity-service/main.go        — wires dependencies, registers handlers, starts health server
internal/
  adapters/
    dal/                            — DAL-backed repository implementations (UserDALRepo, RoleDALRepo, …)
    nats/
      handler.go                    — QueueSubscribe registrations for all RPC subjects
      handler_batch2.go             — Extended role, user-role, and directory handlers
      publisher.go                  — JetStream event publisher
  application/                      — Business logic services (UserService, AuthService, RoleService, …)
  config/config.go                  — Environment variable loading
  domain/                           — Domain types, value objects, validation rules
  ports/
    publisher.go                    — Publisher interface
    repository.go                   — Repository interfaces
```

## Prerequisites

| Dependency | Version | Notes |
|---|---|---|
| NATS | 2.10+ | JetStream enabled; stream `IDENTITY` auto-created on startup |
| data-access-layer | — | Must be started before identity-service |
| MailHog (dev) / AWS SES (prod) | — | Used for password reset emails |

## Configuration

| Variable | Type | Default | Description |
|---|---|---|---|
| `SERVICE_NAME` | string | `identity-service` | Service identifier in traces/logs |
| `SERVICE_VERSION` | string | `0.0.0` | Reported in telemetry |
| `ENVIRONMENT` | string | `dev` | `dev`, `staging`, or `prod` |
| `NATS_URL` | string | `nats://nats:4222` | NATS server URL |
| `LOG_LEVEL` | string | `info` | `debug`, `info`, `warn`, `error` |
| `HEALTH_PORT` | string | `8081` | Port for `/healthz` endpoint |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | string | `otel-collector:4317` | OTLP collector |
| `AUTH_MODE` | string | `""` | Set to `dev` to bypass JWT validation |
| `COGNITO_JWKS_URL` | string | `""` | AWS Cognito JWKS endpoint |
| `COGNITO_ISSUER` | string | `""` | JWT issuer claim |
| `SMTP_HOST` | string | `mailhog` | SMTP server host |
| `SMTP_PORT` | string | `1025` | SMTP server port |
| `SMTP_FROM` | string | `noreply@motadata.dev` | Sender address |
| `SMTP_TLS_ENABLED` | bool | `false` | Enable STARTTLS |
| `SESSION_INACTIVITY` | duration | `30m` | Session inactivity timeout |
| `SESSION_ABSOLUTE` | duration | `24h` | Absolute session lifetime |
| `RESET_TOKEN_TTL` | duration | `1h` | Password reset token TTL |
| `PASSWORD_HASH_TIME` | int | `1` | argon2id time parameter |
| `PASSWORD_HASH_MEMORY` | int | `65536` | argon2id memory in KiB |
| `PASSWORD_HASH_THREADS` | int | `4` | argon2id parallelism |
| `L1_CACHE_SIZE_MB` | int | `32` | freecache in-process cache size (MB) |
| `L1_CACHE_TTL` | duration | `60s` | L1 cache entry TTL |
| `SHUTDOWN_TIMEOUT` | duration | `15s` | Graceful shutdown timeout |

## Running Locally

```bash
# Build
make build SERVICE=identity-service

# Run with local config (requires docker compose infra running)
make run SERVICE=identity-service

# Run tests
make test SERVICE=identity-service

# Build Docker image
make docker-build SERVICE=identity-service
```

Or via docker compose (recommended):
```bash
docker compose up -d identity-service
docker compose logs -f identity-service
```

## NATS Subjects

Wire format for all payloads: **MsgPack** (`github.com/vmihailenco/msgpack/v5`).

### Subscribed (RPC — Core NATS QueueSubscribe)

| Subject | Queue Group | Operation |
|---|---|---|
| `tenant.*.identity.auth.request.login` | `identity-auth-login` | Authenticate user credentials, create session |
| `tenant.*.identity.auth.request.logout` | `identity-auth-logout` | Invalidate session token |
| `tenant.*.identity.auth.request.validate_session` | `identity-auth-validate` | Validate session token, return claims |
| `tenant.*.identity.auth.request.password_reset` | `identity-auth-pwreset` | Request password reset email |
| `tenant.*.identity.auth.request.password_reset_confirm` | `identity-auth-pwconfirm` | Confirm reset with token and new password |
| `tenant.*.identity.auth.request.force_logout` | `identity-auth-force-logout` | Revoke all sessions for a user |
| `tenant.*.identity.auth.request.view_profile` | `identity-auth-profile` | Get own user profile |
| `tenant.*.identity.user.request.create` | `identity-user-create` | Create a new user |
| `tenant.*.identity.user.request.get` | `identity-user-get` | Get user by ID |
| `tenant.*.identity.user.request.update` | `identity-user-update` | Update user fields |
| `tenant.*.identity.user.request.deactivate` | `identity-user-deactivate` | Soft-deactivate a user |
| `tenant.*.identity.user.request.reactivate` | `identity-user-reactivate` | Reactivate a deactivated user |
| `tenant.*.identity.user.request.list` | `identity-user-list` | Paginated user list |
| `tenant.*.identity.user.request.search` | `identity-user-search` | Full-text user search |
| `tenant.*.identity.role.request.create` | `identity-role-create` | Create custom role |
| `tenant.*.identity.role.request.get` | `identity-role-get` | Get role by ID |
| `tenant.*.identity.role.request.update` | `identity-role-update` | Update role |
| `tenant.*.identity.role.request.list` | `identity-role-list` | List roles |
| `tenant.*.identity.permission.request.resolve` | `identity-perm-resolve` | Resolve effective permissions for a user |
| `tenant.*.identity.group.request.create` | `identity-group-create` | Create user group |
| `tenant.*.identity.group.request.get` | `identity-group-get` | Get group by ID |
| `tenant.*.identity.group.request.update` | `identity-group-update` | Update group |
| `tenant.*.identity.group.request.delete` | `identity-group-delete` | Delete group |
| `tenant.*.identity.group.request.list` | `identity-group-list` | List groups |
| `tenant.*.identity.location.request.create` | `identity-loc-create` | Create org location |
| `tenant.*.identity.location.request.get` | `identity-loc-get` | Get location |
| `tenant.*.identity.location.request.update` | `identity-loc-update` | Update location |
| `tenant.*.identity.location.request.delete` | `identity-loc-delete` | Delete location |
| `tenant.*.identity.location.request.tree` | `identity-loc-tree` | Get location hierarchy tree |
| `tenant.*.identity.department.request.create` | `identity-dept-create` | Create department |
| `tenant.*.identity.department.request.get` | `identity-dept-get` | Get department |
| `tenant.*.identity.department.request.update` | `identity-dept-update` | Update department |
| `tenant.*.identity.department.request.delete` | `identity-dept-delete` | Delete department |
| `tenant.*.identity.department.request.tree` | `identity-dept-tree` | Get department hierarchy tree |
| `tenant.*.identity.account.request.get` | `identity-acct-get` | Get account/tenant settings |
| `tenant.*.identity.account.request.update` | `identity-acct-update` | Update account settings |

### Subscribed (Events — JetStream QueueSubscribe)

| Subject | Queue Group | Purpose |
|---|---|---|
| `tenant.*.dal.cache.event.invalidated` | `identity-cache-invalidation` | Clear L1 freecache on DAL write |

### Published (Events — JetStream, stream `IDENTITY`)

| Subject | Trigger |
|---|---|
| `tenant.{id}.identity.user.event.created` | User created |
| `tenant.{id}.identity.user.event.deactivated` | User deactivated |
| `tenant.{id}.identity.auth.event.login_succeeded` | Successful login |
| `tenant.{id}.identity.auth.event.login_failed` | Failed login attempt |
| `tenant.{id}.identity.user.event.password_reset_requested` | Password reset email triggered |

## Database

Owns tables in `motadata_identity` database, schema `t_{tenant_hex}`:

- `users` — user accounts
- `sessions` — active session tokens
- `password_resets` — one-time reset tokens
- `roles` — custom and system roles
- `permissions` — permission definitions
- `role_permissions` — role-to-permission assignments
- `user_roles` — user-to-role assignments
- `groups` — user groups
- `group_members` — group membership
- `group_roles` — group-to-role assignments
- `locations` — organizational locations (tree)
- `departments` — organizational departments (tree)
- `account_settings` — tenant-level account configuration

Migrations run via `golang-migrate` at startup. Migration files: `src/services/identity-service/migrations/`.

## Health Check

`GET http://localhost:8081/healthz`

Expected response: `{"status":"ok"}` (HTTP 200).

The NATS connection status is also checked; unhealthy NATS causes a 503 response.

## Troubleshooting

**NATS connection refused on startup**
Ensure NATS is running and `NATS_URL` is correct. Check `docker compose ps nats`.

**`ensure stream failed` on startup**
The JetStream `IDENTITY` stream could not be created. Check NATS JetStream is enabled (`nats-server.conf` must include `jetstream: {}`).

**Authentication returns `UNAUTHORIZED`**
In `dev` mode set `AUTH_MODE=dev` to bypass Cognito JWT validation. In production, verify `COGNITO_JWKS_URL` and `COGNITO_ISSUER` match your Cognito User Pool configuration.

**Password reset emails not arriving**
In dev, check MailHog at `http://localhost:8025`. Verify `SMTP_HOST` and `SMTP_PORT` are correct.

**High L1 cache memory usage**
Reduce `L1_CACHE_SIZE_MB`. Monitor with OTEL metrics (`identity_cache_size_bytes`).
