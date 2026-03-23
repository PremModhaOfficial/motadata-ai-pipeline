# Changelog

All notable changes to the Motadata ITSM Platform will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.1] - 2026-03-18

### Added

#### Services (Run: 0b3029a5-ba92-47d5-925f-0b3006e5460e)

- **identity-service**: Story-level TDD implementation — user lifecycle (create/update/deactivate), argon2id credential storage, session management (15-min absolute / 30-min inactivity timeout), password reset token generation, transactional outbox. 14 tests GREEN. Stories: US-FND-01.1.01–03, 01.1.07, 01.2.01, 02.1.01–06, 02.3.01.
- **access-control-service**: Story-level TDD implementation — three built-in seed roles (Admin, Agent, End-User), 45 ABAC permissions, custom role CRUD (create/update/deactivate/list/get), NATS KV permission cache. 18 tests GREEN. Stories: US-FND-03.0.01–02, 03.1.01–05.
- **organization-service**: Story-level TDD implementation — account settings (branding: name, logo, primary color; locale: timezone, date format), NATS KV branding cache invalidation. 14 tests GREEN. Stories: US-FND-07.1.01–04, 07.2.01–04.
- **notification-service**: Scaffold with transactional email handler interfaces, AES-256-GCM SMTP credential storage, quarterly-partitioned delivery log, seed email templates. Full implementation pending EP-FND-06 elaboration.
- **tenant-service**: Scaffold with tenant registry and per-tenant DB connection info resolution via NATS request-reply against control database.
- **api-gateway**: Scaffold with HTTP ingress (port 8080), JWT validation, NATS JetStream proxy pattern, health check.

#### SDK Packages (`src/pkg/`)

- **pkg/errors**: `AppError`, error catalog with `sync.RWMutex`, stack traces, NATS reply serialization. 20 tests.
- **pkg/config**: Generic `Load[T]()` env-var loader. 12 tests.
- **pkg/observability**: Full OTel init, `NATSHeaderCarrier`, redacting handler. 15 tests.
- **pkg/tenant**: Lazy `PoolManager`, context propagation, NATS header helpers. 14 tests.
- **pkg/nats**: JetStream-only client, `SubjectBuilder`, `ReplyRouter`, `MockPublisher`. 19 tests.
- **pkg/auth**: Cognito JWT validation, OPA via NATS ReplyRouter, dev-mode bypass. 17 tests.
- **pkg/middleware**: `HTTPChain`/`NATSChain`, rate limiter, custom circuit breaker (replaced sony/gobreaker — unavailable). 16 tests.

#### Shared Libraries
- **lib/shared/pagination**: Generic `PageRequest` / `PageResponse[T]`.
- **lib/shared/messaging**: `CloudEvent`, `EventPublisher`, NATS header helpers.

#### Database Migrations (`src/migrations/`)
- identity: 2 migrations; GDPR `erased` status in identity_users.
- access-control: 2 migrations + seed roles/permissions with `ON CONFLICT DO NOTHING`.
- organization: 2 migrations + default account settings seed.
- notification: 3 migrations (tables, partitioned delivery logs, seed templates).
- tenant: 1 migration (tenants, tenant_databases, provisioning_log).

#### Build & CI
- Per-service and root `Makefile` with standard targets.
- Multi-stage `Dockerfile` per service (golang:1.26-alpine builder + distroless runtime).
- `.golangci.yml`: 13 linters including gofumpt, revive, nolintlint.
- `.github/workflows/ci.yml`: lint → NATS architecture check → test → build → gosec scan.
- `.pre-commit-config.yaml` with gofumpt hook added.
- `docker-compose.yml`: Full local stack.

#### Documentation
- Per-service `README.md` for all 6 services.
- Operational runbooks for all 6 services in `docs/implementation/runbooks/`.
- Godoc comments added to undocumented exported symbols in service and SDK packages.

### Fixed

- Go version corrected from 1.22 to **1.26** in `.golangci.yml` and all CI config.
- Per-service migration tracking tables added (schema_migrations_{service}) to prevent golang-migrate version conflicts in shared tenant databases.
- `resource.New` used instead of `resource.Default()` in OTel init to prevent schema URL conflict crash.
- identity_users.status CHECK constraint extended with 'erased' value for GDPR Article 17 right-to-erasure support.

### Known Limitations

- 39 stories in Batch 99 are BLOCKED_PENDING_ELABORATION (group management, org hierarchy, email infrastructure, permission definition UI).
- notification-service and tenant-service application logic are stubs pending story elaboration.
- Session sign-out (`US-FND-01.1.06`) and complete password reset (`US-FND-01.2.02–03`) are stub implementations.

## [0.1.0] - 2026-03-16

### Added

#### Backend Services

- **tenant-service**: Initial implementation — tenant registration, PostgreSQL database provisioning, lifecycle management (activate, suspend). Transactional outbox for reliable event publishing to NATS JetStream. Control-plane database with 6 migrations.

- **identity-service**: Initial implementation — user CRUD, authentication (login/logout), argon2id password hashing, session management, password reset flows, group management, role assignments, full-text user search. Per-tenant PostgreSQL databases with 11 migrations. Transactional outbox for domain events.

- **access-control-service**: Initial implementation — role management, permission CRUD, INV-3 broadest-scope-wins permission resolution, NATS KV cache for hot-path resolution, seed roles (Admin, Agent, End-User), event-driven cache invalidation. Per-tenant databases with 8 migrations including seed data.

- **org-structure-service**: Initial implementation — hierarchical location and department management using closure table pattern, subtree/ancestor queries, safe reparenting with cycle detection. Per-tenant databases with 6 migrations.

- **notification-service**: Initial implementation — per-tenant SMTP configuration (AES-256 encrypted at rest), email template management, Go template rendering with branding, worker pool delivery pipeline, automatic retry with exponential backoff, MailHog (dev) and AWS SES (prod) support. Per-tenant databases with 7 migrations including seed templates.

- **account-service**: Initial implementation — per-tenant platform settings (account name, branding colors, logo, timezone, date format, language), auto-seeded defaults on tenant provisioning, BrandingUpdatedEvent triggering notification refresh. Per-tenant databases with 4 migrations.

- **api-gateway**: Initial implementation — sole HTTP entry point, AWS Cognito JWT validation with JWKS caching, OPA policy evaluation for authorization, per-tenant rate limiting (1000/min default, 10/min login, 3/min password reset), NATS request-reply bridge for all operations, structured access logging.

#### SDK Packages (`src/pkg/`)

- **pkg/errors**: `AppError` type hierarchy with machine-readable error codes, HTTP status mapping, log-level classification, `PaginatedResult[T]` generic pagination, `OutboxEntry` for transactional outbox, `ToNATSReply` for NATS error serialization.

- **pkg/tenant**: Tenant ID context propagation (`WithID`, `IDFrom`, `MustIDFrom`), NATS header propagation, `DBResolver` with per-tenant lazy connection pool management, `PoolConfig` functional options.

- **pkg/auth**: AWS Cognito JWT validation (RS256/JWKS), `JWKSCache` with periodic background refresh, `CognitoValidator`, `HTTPAuthMiddleware`, embedded OPA policy evaluator, `PolicyInput`/`PolicyResult` types, claims context storage.

- **pkg/nats**: NATS JetStream client with functional options, CloudEvents 1.0 envelope (`CloudEvent`), `Publisher`, `Subscriber`, `Requester` (request-reply), `SubjectBuilder` for tenant-scoped subjects, `JetStreamKV` for per-tenant KV store, `DLQPublisher`, NATS middleware composition.

- **pkg/observability**: Structured JSON logger (zap) with mandatory service fields and tenant context enrichment, OpenTelemetry TracerProvider and MeterProvider with OTLP gRPC export, W3C trace context propagation through NATS headers, PII-safe log field sanitization (`RedactEmail`, `RedactUUID`, `SanitizeField`).

- **pkg/middleware**: HTTP and NATS middleware (dual transport): request ID injection, correlation ID propagation, structured access logging, panic recovery with structured error log, per-tenant token bucket rate limiter, circuit breaker wrapper (gobreaker), `ChainHTTP` and `ChainNATS` composition helpers.

#### Database Migrations

- All 7 services have complete `golang-migrate` SQL migration files
- UP and DOWN migrations for every schema change
- Seed data migrations for access-control (roles + permissions) and notification (email templates)
- `provision_tenant_db.sh` and `decommission_tenant_db.sh` scripts for tenant lifecycle

#### Build & CI/CD

- Root `go.mod` with all dependencies at pinned versions
- Per-service `Makefile` with `build`, `test`, `run`, `docker-build`, `lint` targets
- Multi-stage `Dockerfile` per service (Alpine-based, non-root user)
- `golangci-lint` configuration (`.golangci.yml`) with project-specific rules
- GitHub Actions CI pipeline: lint → test → build → security scan stages
- Pre-commit hooks (`.pre-commit-config.yaml`): gofmt, golangci-lint, go vet, secret detection

#### Documentation

- Service `README.md` for all 7 services with purpose, config, NATS subjects, API overview
- SDK package `README.md` for all 6 packages with usage examples
- Operational runbooks for all 7 services in `docs/implementation/runbooks/`
- Godoc comments on all exported symbols across `src/pkg/` and `src/services/`

[0.1.0]: https://github.com/motadata/platform/releases/tag/v0.1.0
