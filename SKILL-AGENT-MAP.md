# Skill-Agent Mapping

## How Agents Use Skills
1. Skills are automatically discovered when their description matches the agent's task context
2. Agents list their relevant skills in their `## Skills` section
3. Agents invoke `/skill-name` when they need specific domain guidance
4. Skills are passive knowledge — they inform decisions but don't produce output files

## Cross-Phase Skills (used by ALL agents)
| Skill | Purpose | Primary Users |
|---|---|---|
| `/decision-logging` | Decision & lifecycle log format, entry limits | All agents |
| `/context-summary-writing` | Context summary format, 200-line limit, revision history | All design agents |
| `/lifecycle-events` | Startup, completion, failure protocols | All agents |
| `/conflict-resolution` | Ownership matrix lookup, escalation format | Wave 2 agents, leads |
| `/multi-tenancy-patterns` | TenantID, database-per-tenant, NATS subjects, context propagation | All design agents |
| `/environment-prerequisites-check` | Runtime tool verification at phase start (Go, Node.js, gcc, lint) | All phase leads |
| `/review-fix-protocol` | Per-issue resolution loop (max 5 retries/issue), findings JSON schema, dedup, fix-agent routing, stuck detection | architecture-lead, detailed-design-lead, implementation-lead, testing-lead |

## Architecture Phase Skills
| Skill | Purpose | Primary Users |
|---|---|---|
| `/ddd-decomposition` | Bounded contexts, service boundaries, aggregates | system-decomposer, architecture-lead |
| `/openapi-spec-design` | OpenAPI 3.1 for API Gateway external endpoints ONLY | api-designer |
| `/asyncapi-nats-design` | AsyncAPI 2.6, per-service JetStream streams, queue group consumers, reply topic patterns — PRIMARY contract format | api-designer, infrastructure-architect, sdk-designer, interface-designer |
| `/aws-infrastructure-design` | EKS, VPC, RDS, ElastiCache, cost estimation | infrastructure-architect, simulated-cto, simulated-sre |
| `/postgresql-schema-design` | Table template, data types, indexing, naming | database-architect, data-model-designer, simulated-dba |
| `/security-threat-modeling` | STRIDE per service, risk scoring, mitigations | simulated-security-architect, simulated-security-engineer |
| `/grafana-observability-stack` | OTel Collector config, Prometheus/Jaeger/Loki/Grafana deployment, dashboards, alerting | infrastructure-architect, deployment-generator, simulated-sre |

## Unified Detailed Design Phase Skills

### Backend Design Skills
| Skill | Purpose | Primary Users |
|---|---|---|
| `/spec-driven-development` | Story-level design, story spec extraction, feature validation | design-planner, story-spec-extractor, feature-design-guardian, detailed-design-lead |
| `/go-hexagonal-architecture` | Package structure, ports/adapters, DI wiring | component-designer, simulated-senior-developer |
| `/go-struct-interface-design` | Struct tags, constructors, interface naming, godoc | component-designer, interface-designer |
| `/go-error-handling-patterns` | AppError hierarchy, wrapping, sentinel errors | sdk-designer, interface-designer, component-designer |
| `/go-concurrency-patterns` | Worker pools, channels, graceful shutdown | concurrency-designer, sdk-designer |
| `/postgresql-rls-migration` | Database-per-tenant provisioning, golang-migrate files, zero-downtime | data-model-designer, simulated-dba |
| `/sdk-library-design` | Functional options, SDK boundaries, init ordering | sdk-designer, component-designer |
| `/workflow-state-machine-design` | State machine lifecycle, guards, side effects | algorithm-designer, component-designer |
| `/dto-validation-design` | DTO structs, validation tags, response envelope | interface-designer, api-designer |
| `/otel-instrumentation` | OTel SDK patterns: TracerProvider, MeterProvider, slog with trace correlation, NATS propagation, tenant-scoped metrics | sdk-designer, component-designer |

### Frontend Design Skills
| Skill | Purpose | Primary Users |
|---|---|---|
| `/design-system` | Motadata React Library catalog, props API, variants, usage patterns | ALL frontend agents |
| `/library-sop` | Library SOP: export verification, import rules, hallucination prevention | ALL frontend agents |
| `/react-component-patterns` | React 18+ patterns: forwardRef, composition, Suspense, lazy | ui-architect |
| `/tailwind-cva-patterns` | Tailwind `mdt-` prefix, CVA variants, `cn()`, dark mode | ui-architect, theme-generator |
| `/tanstack-query-patterns` | Query/mutation hooks, cache invalidation, optimistic updates | api-hook-generator |
| `/redux-toolkit-patterns` | Slice design, selectors, listener middleware | state-architect |
| `/react-router-patterns` | Route config, nested layouts, lazy routes, guards | ui-architect |
| `/duckdb-patterns` | DuckDB WASM init, table schemas, batch inserts, sync_metadata | state-architect |
| `/websocket-patterns` | Connection lifecycle, reconnect, heartbeat, event routing | state-architect |
| `/i18n-patterns` | Translation keys, pluralization, date/number formatting, lazy loading | i18n-generator |
| `/figma-to-code` | Figma MCP extraction, design token mapping, component matching | figma-analyzer |
| `/frontend-a11y-patterns` | WCAG 2.1 AA checklist, ARIA patterns, focus management | ui-architect |
| `/frontend-security-patterns` | XSS prevention, CSP, token handling, input sanitization | ui-architect |
| `/react-hook-form-zod` | Form setup, Zod schemas, field arrays, validation timing | story-spec-extractor |

## Review & Validation Skills
| Skill | Purpose | Primary Users |
|---|---|---|
| `/architecture-review-criteria` | Verdict format, blocker classification, risk register | All Wave 3 review agents |
| `/code-design-review-criteria` | Go idiom checks, testability, DBA criteria | All Wave 4/5 review agents |
| `/guardrail-validation` | 13 automated checks with PASS/FAIL criteria | guardrail-validator, leads |
| `/frontend-review-criteria` | Review checklist, scoring rubric, verdict rules | simulated-ux-reviewer, simulated-frontend-lead |
| `/sonarqube-compliance` | Cognitive complexity (max 15), code smells, duplication, naming, dead code, security hotspots | frontend-code-reviewer, frontend-build-config, component-generator, page-generator |

## Unified Implementation Phase Skills

### Backend Implementation Skills
| Skill | Purpose | Primary Users |
|---|---|---|
| `/spec-driven-development` | Story-level TDD, story spec extraction, feature validation, cross-service contracts, incremental service building | implementation-planner, implementation-lead, story-spec-extractor, test-spec-generator, code-generator, feature-guardian |
| `/tdd-patterns` | TDD cycle, skeleton→RED→GREEN→VERIFY, fix loop, assertion-first | test-spec-generator, code-generator, implementation-lead |
| `/go-service-scaffold` | Go microservice boilerplate, DI wiring, graceful shutdown | code-generator, sdk-implementor |
| `/nats-patterns` | NATS JetStream pub/sub with queue groups, request-reply via reply topics, per-service streams, auto-stream creation, tenant subjects | sdk-implementor, code-generator |
| `/nats-jetstream-impl` | Concrete Go implementation patterns for JetStream-only communication: reply router, stream bootstrapping, queue group subscribers, no core NATS | sdk-implementor, code-generator, test-spec-generator |
| `/testing-patterns` | Table-driven tests, testcontainers, mocks, httptest | test-spec-generator, simulated-qa-engineer |
| `/error-handling` | Error wrapping, AppError, sentinel errors, error catalog | sdk-implementor, code-generator |
| `/postgres-patterns` | Repository pattern, tenant-aware connections, transactions, migrations | code-generator, migration-generator |
| `/auth-middleware` | Cognito JWT, JWKS caching, OPA integration, tenant extraction | sdk-implementor, code-generator |
| `/cmd-entry-point-generator` | Standard cmd/main.go templates with NATS, DB, OTel, graceful shutdown | sdk-implementor, code-generator |
| `/go-module-paths` | Go module import path derivation from go.mod | code-generator, sdk-implementor, build-config-generator |
| `/dev-mode-patterns` | Dev-mode fallbacks for Cognito, encryption, SMTP, OTel | code-generator, deployment-generator |
| `/cross-service-migration-coordination` | Table name collisions, per-service migration tracking | migration-generator, deployment-generator |
| `/otel-instrumentation` | OTel SDK: TracerProvider, MeterProvider, span conventions, metric instruments, NATS trace propagation | sdk-implementor, code-generator |
| `/grafana-observability-stack` | OTel Collector config, Grafana stack docker-compose, dashboard templates | deployment-generator |

### Frontend Implementation Skills
| Skill | Purpose | Primary Users |
|---|---|---|
| `/design-system` | Motadata React Library catalog, props API, variants | ALL frontend agents |
| `/library-sop` | Library SOP: export verification, import rules | ALL frontend agents |
| `/react-component-patterns` | React 18+ patterns: forwardRef, composition, Suspense, lazy | component-generator, page-generator |
| `/tailwind-cva-patterns` | Tailwind `mdt-` prefix, CVA variants, `cn()`, dark mode | component-generator |
| `/tanstack-query-patterns` | Query/mutation hooks, cache invalidation, optimistic updates | api-hook-generator |
| `/react-hook-form-zod` | Form setup, Zod schemas, field arrays, validation timing | form-generator |
| `/redux-toolkit-patterns` | Slice design, selectors, listener middleware | state-architect |
| `/react-router-patterns` | Route config, nested layouts, lazy routes, guards | page-generator |
| `/duckdb-patterns` | DuckDB WASM init, table schemas, batch inserts, sync_metadata | state-architect, page-generator |
| `/websocket-patterns` | Connection lifecycle, reconnect, heartbeat, event routing | websocket-handler |
| `/vitest-rtl-patterns` | Component testing, userEvent, async testing, mocks | frontend-test-spec-generator |
| `/frontend-a11y-patterns` | WCAG 2.1 AA checklist, ARIA patterns, focus management | a11y-auditor, frontend-code-reviewer |
| `/frontend-security-patterns` | XSS prevention, CSP, token handling | frontend-code-reviewer |
| `/i18n-patterns` | Translation keys, pluralization, formatting, lazy loading | i18n-generator |
| `/playwright-e2e-patterns` | POM pattern, fixtures, network mocking | frontend-test-generator |
| `/frontend-review-criteria` | Review checklist, scoring rubric, verdict rules | simulated-ux-reviewer, simulated-frontend-lead |
| `/frontend-page-assembly` | 6-step incremental page building (API hooks → library → forms → i18n → states → verify) | page-generator, component-generator, form-generator, frontend-code-reviewer |

## Unified Testing Phase Skills

### Backend Testing Skills
| Skill | Purpose | Primary Users |
|---|---|---|
| `/table-driven-tests` | Go table-driven test patterns, subtests, naming | unit-test-agent, integration-test-agent |
| `/testcontainers-setup` | PostgreSQL, NATS, Redis testcontainers lifecycle | integration-test-agent, e2e-test-agent |
| `/mock-patterns` | gomock usage, custom matchers, mock vs fake vs stub | unit-test-agent, contract-test-agent |
| `/k6-load-tests` | k6 script patterns, ramping VUs, thresholds, tenant-scoped load | performance-test-agent |
| `/pact-contracts` | Pact consumer/provider tests, broker integration, versioning | contract-test-agent |
| `/e2e-patterns` | Multi-service E2E orchestration, API chaining, cleanup | e2e-test-agent |
| `/fuzz-patterns` | Go native fuzzing, corpus management, crash triage | security-test-agent, unit-test-agent |
| `/otel-instrumentation` | OTel SDK patterns for verifying trace/metric/log correctness | observability-test-agent |
| `/observability-test-patterns` | In-memory OTel exporters, span matchers, tenant_id propagation tests, log correlation | unit-test-agent, integration-test-agent, observability-test-agent |
| `/grafana-observability-stack` | Grafana stack patterns for test environment setup | observability-test-agent |

### Frontend Testing Skills
| Skill | Purpose | Primary Users |
|---|---|---|
| `/vitest-rtl-patterns` | Component testing, userEvent, async testing, mocks, coverage | frontend-test-generator |
| `/playwright-e2e-patterns` | POM pattern, fixtures, network mocking, visual regression | frontend-test-generator |
| `/frontend-a11y-patterns` | WCAG 2.1 AA checklist, ARIA patterns, focus management | a11y-auditor, frontend-test-generator |
| `/frontend-security-patterns` | XSS prevention, CSP, token handling, input sanitization | frontend-code-reviewer |
| `/frontend-review-criteria` | Review checklist, scoring rubric, verdict rules | simulated-ux-reviewer, simulated-frontend-lead |

## Feedback Phase Skills
| Skill | Purpose | Primary Users |
|---|---|---|
| `/feedback-analysis` | Quality scoring, pattern detection, root-cause tracing, baseline comparison | metrics-collector, root-cause-tracer, learning-engine |
