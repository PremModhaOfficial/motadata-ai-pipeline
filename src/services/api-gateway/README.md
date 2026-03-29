# api-gateway

The sole HTTP entry point for the Motadata platform — translates external HTTP requests to NATS request-reply.

## Purpose

The api-gateway is the only service that exposes HTTP endpoints to external clients. It implements a generic, configuration-driven HTTP-to-NATS proxy: a route table maps `(HTTP method, path)` to a NATS subject template. The proxy authenticates requests via JWT, extracts the `tenant_id` from claims, builds the NATS subject, publishes via `nc.RequestMsg()` with timeout, and returns the MsgPack reply as the HTTP response body. No per-endpoint handler code exists — all endpoints use the same generic proxy.

## Architecture

```
src/gateway/
  cmd/api-gateway/main.go
  internal/
    adapters/
      auth/jwt_validator.go     — PROTECTED: JWT validation via Cognito JWKS
      http/
        proxy.go                — PROTECTED: generic HTTP→NATS proxy handler
        router.go               — PROTECTED: mux wiring (proxy + /healthz)
        routes.go               — ADD-ONLY: route table (HTTP method+path → NATS subject)
      nats/publisher.go         — NATS nc.RequestMsg wrapper
    config/config.go            — HTTP port, NATS URL, timeout config
    domain/types.go             — Route and NATSRequest types
```

**Protected files** — NEVER modify `proxy.go`, `router.go`, or `jwt_validator.go`. To add a new API endpoint, add a `Route` entry to `routes.go` only.

## Prerequisites

| Dependency | Version | Notes |
|---|---|---|
| NATS | 2.10+ | Core NATS only (`nc.RequestMsg()`) |
| All domain services | — | Must be started; gateway routes requests to them |

## Configuration

| Variable | Type | Default | Description |
|---|---|---|---|
| `SERVICE_NAME` | string | `api-gateway` | Service identifier |
| `SERVICE_VERSION` | string | `0.0.0` | Reported in telemetry |
| `ENVIRONMENT` | string | `dev` | Runtime environment |
| `NATS_URL` | string | `nats://nats:4222` | NATS server URL |
| `HTTP_PORT` | int | `8080` | External HTTP listen port |
| `HTTP_READ_TIMEOUT` | duration | `30s` | HTTP read timeout |
| `HTTP_WRITE_TIMEOUT` | duration | `30s` | HTTP write timeout |
| `HTTP_IDLE_TIMEOUT` | duration | `60s` | HTTP keep-alive idle timeout |
| `NATS_REQUEST_TIMEOUT` | duration | `5s` | NATS request-reply timeout per call |
| `AUTH_MODE` | string | `""` | `dev` bypasses JWT validation |
| `COGNITO_JWKS_URL` | string | `""` | AWS Cognito JWKS endpoint |
| `COGNITO_ISSUER` | string | `""` | JWT issuer claim |
| `OPA_ENABLED` | bool | `false` | Enable OPA authorization |
| `OPA_URL` | string | `""` | OPA policy endpoint |
| `RATE_LIMIT_ENABLED` | bool | `false` | Enable per-tenant rate limiting |
| `LOG_LEVEL` | string | `info` | Log verbosity |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | string | `otel-collector:4317` | OTLP collector |
| `SHUTDOWN_TIMEOUT` | duration | `15s` | Graceful shutdown timeout |

## Running Locally

```bash
# Build
make build SERVICE=api-gateway

# Run (infrastructure must be running)
make run SERVICE=api-gateway

# Run tests
make test SERVICE=api-gateway

# Build Docker image
make docker-build SERVICE=api-gateway
```

Or via docker compose:
```bash
docker compose up -d api-gateway
# Gateway is available at:
curl http://localhost:8080/healthz
```

## API Endpoints

All responses use `Content-Type: application/x-msgpack`. Clients must send `Content-Type: application/x-msgpack` for POST/PATCH/PUT requests. The `Authorization: Bearer <jwt>` header is required for all non-public endpoints.

### Auth (identity-service)
| Method | Path | Description |
|---|---|---|
| `POST` | `/v1/auth/sign-in` | Authenticate (public) |
| `POST` | `/v1/auth/sign-out` | Invalidate session |
| `POST` | `/v1/auth/password/reset-request` | Request password reset (public) |
| `POST` | `/v1/auth/password/reset-complete` | Complete password reset (public) |

### Users (identity-service)
| Method | Path | Description |
|---|---|---|
| `GET` | `/v1/users` | List users |
| `POST` | `/v1/users/search` | Search users |
| `POST` | `/v1/users` | Create user |
| `GET` | `/v1/users/me` | Get own profile |
| `GET` | `/v1/users/{userId}` | Get user by ID |
| `PATCH` | `/v1/users/{userId}` | Update user |
| `POST` | `/v1/users/{userId}/deactivate` | Deactivate user |
| `POST` | `/v1/users/{userId}/force-logout` | Force logout user |

### Incidents (incident-service)
| Method | Path | Description |
|---|---|---|
| `GET` | `/v1/incidents` | List incidents |
| `POST` | `/v1/incidents` | Create incident |
| `GET` | `/v1/incidents/{incidentId}` | Get incident |
| `PATCH` | `/v1/incidents/{incidentId}` | Update incident |
| `DELETE` | `/v1/incidents/{incidentId}` | Delete incident |
| `POST` | `/v1/incidents/{incidentId}/status` | Change status |
| `POST` | `/v1/incidents/{incidentId}/assign` | Assign incident |
| `GET` | `/v1/incidents/{incidentId}/conversations` | List conversations |
| `POST` | `/v1/incidents/{incidentId}/conversations` | Add comment |
| `GET` | `/v1/incidents/{incidentId}/worklogs` | List work logs |
| `POST` | `/v1/incidents/{incidentId}/worklogs` | Add work log |
| `GET` | `/v1/incidents/{incidentId}/tasks` | List tasks |
| `POST` | `/v1/incidents/{incidentId}/tasks` | Create task |
| `GET` | `/v1/incidents/{incidentId}/watchers` | List watchers |
| `POST` | `/v1/incidents/{incidentId}/watchers` | Add watcher |
| `DELETE` | `/v1/incidents/{incidentId}/watchers/{userId}` | Remove watcher |
| `GET` | `/v1/incidents/{incidentId}/audit` | Audit trail |

### Categories, Custom Fields, SLA, Notifications
See `src/gateway/internal/adapters/http/routes.go` for the full route table.

### Platform Admin (tenant-service — control plane)
| Method | Path | Description |
|---|---|---|
| `POST` | `/v1/platform/tenants` | Provision new tenant |
| `GET` | `/v1/platform/tenants` | List tenants |
| `GET` | `/v1/platform/tenants/{tenantId}` | Get tenant |
| `POST` | `/v1/platform/tenants/{tenantId}/suspend` | Suspend tenant |

## Health Check

`GET http://localhost:8080/healthz` — Returns `{"status":"ok"}` (HTTP 200).

NATS connection health is checked; a dead NATS connection causes 503.

## Adding New Endpoints

1. Open `src/gateway/internal/adapters/http/routes.go`
2. Add a `Route{}` entry to the `Routes` slice
3. The generic proxy handles auth, NATS publish, reply, and HTTP response automatically
4. Do NOT write new handler functions

## Troubleshooting

**`503 Service Unavailable` for a specific endpoint**
The NATS request timed out. Verify the target service is running and its NATS subscription is registered. Check `NATS_REQUEST_TIMEOUT` — the default is 5s.

**`401 Unauthorized` in production**
Verify `COGNITO_JWKS_URL` and `COGNITO_ISSUER` match the Cognito User Pool. In dev, set `AUTH_MODE=dev` to bypass JWT validation.

**All endpoints returning MsgPack binary**
Clients must decode the MsgPack response body. The gateway sets `Content-Type: application/x-msgpack` on all responses. Use `msgpack.Unmarshal()` to decode.

**Request body not reaching the service**
Ensure the client sends `Content-Type: application/x-msgpack` and the body is valid MsgPack. JSON bodies are rejected.
