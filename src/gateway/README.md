# api-gateway

The sole HTTP entry point for external clients in the Motadata ITSM platform. Translates HTTP requests into NATS JetStream messages and returns responses.

## Purpose

The api-gateway is the ingress boundary between external clients (browser, mobile, API consumers) and the event-driven backend. It validates JWT tokens (AWS Cognito), extracts tenant context from the request, publishes request payloads to the appropriate NATS JetStream subject, waits for a reply via JetStream reply topics, and returns the response over HTTP. No backend service is reachable directly over HTTP — all inter-service communication flows through NATS.

## Architecture

```
cmd/api-gateway/
  main.go                        — DI wiring, HTTP server startup

internal/
  config/config.go               — Config struct and DefaultConfig()
  domain/types.go                — RouteMapping type
  adapters/
    http/router.go               — HTTP router and handler registration (net/http ServeMux)
    nats/publisher.go            — JetStream publisher for proxying HTTP → NATS
    auth/jwt_validator.go        — AWS Cognito JWT validation via pkg/auth
```

## Prerequisites

| Dependency | Version | Purpose |
|---|---|---|
| NATS JetStream | 2.10+ | Request forwarding and reply routing |
| AWS Cognito | N/A | JWT issuance and JWKS endpoint |
| OpenTelemetry Collector | any | Trace/metric export |

## Configuration

| Variable | Type | Default | Description |
|---|---|---|---|
| `SERVICE_NAME` | string | `api-gateway` | Service name for logs and traces |
| `HTTP_PORT` | int | `8080` | HTTP listen port |
| `NATS_URL` | string | `nats://localhost:4222` | NATS server URL |
| `STREAM_NAME` | string | `API_GATEWAY` | JetStream stream name (auto-created on startup) |
| `OTEL_ENDPOINT` | string | `localhost:4317` | OTLP gRPC endpoint for traces and metrics |

## Running Locally

```bash
make build           # Compile the service binary
make run             # Run with default local config (port 8080)
make test            # Run tests with race detector
make docker-build    # Build Docker image
```

## API Endpoints (External Client-Facing)

All endpoints require a valid `Authorization: Bearer <token>` header unless marked public.

### Authentication

| Method | Path | Description | NATS Target |
|---|---|---|---|
| `POST` | `/v1/auth/login` | Sign in with email and password | `tenant.{id}.identity.session.request.authenticate` |
| `POST` | `/v1/auth/logout` | Invalidate current session | `tenant.{id}.identity.session.request.force_logout` |
| `POST` | `/v1/auth/password-reset` | Request password reset email | `tenant.{id}.identity.password_reset.request.initiate` |

### Users

| Method | Path | Description | NATS Target |
|---|---|---|---|
| `POST` | `/v1/users` | Create a new user | `tenant.{id}.identity.user.request.create` |
| `GET` | `/v1/users` | List users (paginated) | `tenant.{id}.identity.user.request.list` |
| `GET` | `/v1/users/{id}` | Get user by ID | `tenant.{id}.identity.user.request.get` |
| `PUT` | `/v1/users/{id}` | Update user profile | `tenant.{id}.identity.user.request.update` |
| `DELETE` | `/v1/users/{id}` | Deactivate user | `tenant.{id}.identity.user.request.deactivate` |

### Roles

| Method | Path | Description | NATS Target |
|---|---|---|---|
| `POST` | `/v1/roles` | Create a custom role | `tenant.{id}.access_control.role.request.create` |
| `GET` | `/v1/roles` | List roles | `tenant.{id}.access_control.role.request.list` |
| `PUT` | `/v1/roles/{id}` | Update role | `tenant.{id}.access_control.role.request.update` |
| `DELETE` | `/v1/roles/{id}` | Deactivate role | `tenant.{id}.access_control.role.request.deactivate` |

### Organization Settings

| Method | Path | Description | NATS Target |
|---|---|---|---|
| `GET` | `/v1/settings/account` | Get account branding and locale | `tenant.{id}.organization.settings.request.get` |
| `PUT` | `/v1/settings/account` | Update account branding and locale | `tenant.{id}.organization.settings.request.update` |

### Utility

| Method | Path | Description | Auth Required |
|---|---|---|---|
| `GET` | `/health` | Health check | No |

## NATS Subjects

**Stream**: `API_GATEWAY`
**Stream subjects**: `api_gateway._reply.>`

The api-gateway does not subscribe to tenant-scoped subjects. It publishes to backend service subjects and waits for replies on `api_gateway._reply.{correlation_id}`.

### Request-Reply pattern

1. Client sends `POST /v1/users`
2. Gateway extracts `tenant_id` from JWT claims
3. Gateway publishes to `tenant.{tenant_id}.identity.user.request.create` with `Reply-Subject: api_gateway._reply.{uuid}`
4. identity-service processes and publishes response to `api_gateway._reply.{uuid}`
5. Gateway returns HTTP response to client

## Health Check

```
GET /health  →  200 OK  {"status":"ok"}
```

## Troubleshooting

**401 Unauthorized on all requests**
- Verify `Authorization: Bearer <token>` header is present
- Check the Cognito JWKS endpoint is reachable from the gateway
- Confirm the JWT `iss` claim matches the configured Cognito User Pool

**504 Gateway Timeout**
- A backend service is not responding on the NATS reply subject
- Check that the target service is running and subscribed to its subjects
- Default reply timeout is 30 seconds; increase if needed for slow operations

**Tenant context missing**
- The JWT must contain a `tenant_id` claim
- Cognito token enrichment with tenant claim must be configured in the User Pool

**NATS stream not found**
- The `API_GATEWAY` stream must be created by the gateway on startup
- Verify NATS JetStream is enabled (`-js` flag) on the NATS server
