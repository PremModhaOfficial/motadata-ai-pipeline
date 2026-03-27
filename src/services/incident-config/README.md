# incident-config-service

Incident configuration: category hierarchy, custom field definitions, dropdown options, and category settings.

## Purpose

The incident-config-service is the configuration authority for the incident management module. It manages the category tree (materialized path), custom field definitions with type-specific validation rules, dropdown option lists for dropdown-type fields, and the per-tenant category requirement setting. All incident creation and update flows query this service to retrieve field schemas and validate field values.

## Architecture

Hexagonal (ports & adapters) layered as:

```
cmd/main.go
internal/
  domain/          — Category, CategoryTreeNode, CustomField, DropdownOption, CategorySetting,
  |                  FieldFormConfig, FieldValueValidation, ValidationRulesData, domain Service,
  |                  domain errors
  ports/           — Repository and EventPublisher interfaces
  application/     — CategoryAppService, CustomFieldAppService, CategorySettingAppService
  adapters/
    nats/          — NATS RPC handler (handler.go), JetStream publisher (publisher.go)
    postgres/      — CategoryRepo, CustomFieldRepo, DropdownRepo, SettingRepo
```

## Prerequisites

| Dependency | Purpose |
|---|---|
| PostgreSQL 18 (`duckdb/duckdb:latest`) | Primary data store; `motadata_incident` database |
| NATS JetStream | RPC subscriptions + configuration event publishing |

No upstream service dependencies at runtime. This service is queried by incident-core during incident create/update.

## Configuration

| Variable | Type | Default | Description |
|---|---|---|---|
| `NATS_URL` | string | `nats://localhost:4222` | NATS server connection URL |
| `DATABASE_URL` | string | `postgres://localhost:5432/motadata_incident?sslmode=disable` | PostgreSQL DSN |
| `OTEL_ENDPOINT` | string | `localhost:4318` | OpenTelemetry OTLP HTTP endpoint |
| `ENVIRONMENT` | string | _(unset)_ | `production` or `staging` sets stream replicas to 3 |

## Running Locally

```bash
make build
make run
make test
make docker-build
```

Or with Docker Compose:

```bash
docker compose up incident-config
```

## Database

**App database**: `motadata_incident`
**Migration tracking table**: `schema_migrations_incident_config`

| Table | Description |
|---|---|
| `{schema}.categories` | Hierarchical categories using materialized path (`path`, `depth`) |
| `{schema}.custom_field_definitions` | Field schema: type, label, visibility, validation rules |
| `{schema}.dropdown_options` | Options for `dropdown`-type custom fields |
| `{schema}.category_settings` | Singleton per tenant: `category_required`, `require_leaf_only` |

Seed migration (`000004_seed_data.up.sql`) creates default category settings.

Run migrations:

```bash
migrate -path ./migrations -database "$DATABASE_URL" -table schema_migrations_incident_config up
```

## NATS Subjects

**JetStream stream owned**: `INCIDENT_CONFIG`
Subjects captured: `tenant.*.incident-config.*.event.>`

### RPC Subscriptions (core NATS `QueueSubscribe`)

**Categories**

| Subject | Queue Group | Description |
|---|---|---|
| `tenant.*.incident-config.category.request.create` | `config-cat-create` | Create a root or child category |
| `tenant.*.incident-config.category.request.get` | `config-cat-get` | Fetch category by ID |
| `tenant.*.incident-config.category.request.update` | `config-cat-update` | Rename or edit description |
| `tenant.*.incident-config.category.request.delete` | `config-cat-delete` | Soft-delete a category |
| `tenant.*.incident-config.category.request.list` | `config-cat-list` | Paginated flat category list |
| `tenant.*.incident-config.category.request.list-tree` | `config-cat-tree` | Full category tree (nested) |
| `tenant.*.incident-config.category.request.move` | `config-cat-move` | Move category to new parent |
| `tenant.*.incident-config.category.request.deactivate` | `config-cat-deactivate` | Archive a category |
| `tenant.*.incident-config.category.request.reactivate` | `config-cat-reactivate` | Un-archive a category |

**Custom Fields**

| Subject | Queue Group | Description |
|---|---|---|
| `tenant.*.incident-config.custom-field.request.create` | `config-cf-create` | Create a custom field definition |
| `tenant.*.incident-config.custom-field.request.get` | `config-cf-get` | Fetch field by ID |
| `tenant.*.incident-config.custom-field.request.update` | `config-cf-update` | Update field properties |
| `tenant.*.incident-config.custom-field.request.delete` | `config-cf-delete` | Soft-delete a field |
| `tenant.*.incident-config.custom-field.request.list` | `config-cf-list` | List fields (paginated) |
| `tenant.*.incident-config.custom-field.request.reorder` | `config-cf-reorder` | Set sort_order for fields |
| `tenant.*.incident-config.custom-field.request.reactivate` | `config-cf-reactivate` | Restore a deleted field |
| `tenant.*.incident-config.custom-field.request.clear-settings` | `config-cf-clear` | Reset behavior settings |
| `tenant.*.incident-config.custom-field.request.form-fields` | `config-cf-form` | Fields for a form context (`create`/`detail`) |
| `tenant.*.incident-config.custom-field.request.validate` | `config-cf-validate` | Validate field key-value pairs |

**Dropdown Options**

| Subject | Queue Group | Description |
|---|---|---|
| `tenant.*.incident-config.dropdown-option.request.create` | `config-do-create` | Add an option to a dropdown field |
| `tenant.*.incident-config.dropdown-option.request.list` | `config-do-list` | List options for a field |
| `tenant.*.incident-config.dropdown-option.request.update` | `config-do-update` | Update option label/value |
| `tenant.*.incident-config.dropdown-option.request.delete` | `config-do-delete` | Delete a dropdown option |

**Category Settings**

| Subject | Queue Group | Description |
|---|---|---|
| `tenant.*.incident-config.category-setting.request.get` | `config-cs-get` | Get tenant category requirement config |
| `tenant.*.incident-config.category-setting.request.update` | `config-cs-update` | Update category requirement config |

### Events Published (JetStream)

| Subject | Trigger |
|---|---|
| `tenant.{tid}.incident-config.category.event.updated` | Category created, modified, or archived |
| `tenant.{tid}.incident-config.custom-field.event.updated` | Field definition changed |

Tenant ID is extracted from NATS message headers or from subject position 2.

## Health Check

```
GET http://localhost:8080/health
```

Expected response: `200 OK` with `{"status":"ok"}`

## Field Types Reference

| `field_type` | Description |
|---|---|
| `text` | Single-line text with optional `max_length` |
| `number` | Numeric with optional `min_value` / `max_value` |
| `dropdown` | Enumerated from `dropdown_options` |
| `date` | ISO-8601 date string |
| `checkbox` | Boolean true/false |
| `textarea` | Multi-line text |

## Troubleshooting

| Symptom | Cause | Resolution |
|---|---|---|
| `MISSING_TENANT` errors | Tenant header missing and subject malformed | Verify gateway sends `X-Tenant-Id` or uses `tenant.{id}.…` subject format |
| Category tree returns empty | No categories created for tenant | Seed categories via the `category.request.create` RPC |
| `form-fields` returns no results | Fields not marked `visible_on_create` | Update field with `visible_on_create: true` |
| Dropdown `validate` fails | Option value not in `dropdown_options` | Add the missing option via `dropdown-option.request.create` |
| Migration `000004_seed_data` fails | Already seeded | Uses `INSERT … ON CONFLICT DO NOTHING`; safe to re-run |
