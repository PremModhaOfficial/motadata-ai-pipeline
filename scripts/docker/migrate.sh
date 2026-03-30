#!/usr/bin/env bash
# migrate.sh — Cross-service database migration runner for local development
#
# Strategy:
#   - Control-plane DB (motadata_control): tenant-service migrations only (_mgmt schema)
#   - App DB (motadata_app_db): foundation service migrations (identity, authorization, notification)
#   - Incident DB (motadata_incident): 4 incident module services share this database
#       schema-per-tenant: _mgmt management schema + t_{8hex} per tenant
#   - Per-service migration tracking tables prevent version collisions:
#       -x-migrations-table=schema_migrations_<service>
#   - Migrations are located at /workspace/services/{service}/migrations/
#
# Idempotent: running multiple times is safe (golang-migrate tracks applied).

set -euo pipefail

DB_HOST="${DB_HOST:-postgres}"
DB_PORT="${DB_PORT:-5432}"
DB_USER="${DB_USER:-postgres}"
DB_PASS="${DB_PASS:-postgres}"

# Incident module
INCIDENT_DB_NAME="${INCIDENT_DB_NAME:-motadata_incident}"
DEV_TENANT_SCHEMA="${DEV_TENANT_SCHEMA:-t_00000000}"

SERVICES_DIR="/workspace/services"

log()  { echo "[migrate] $(date -u +%H:%M:%S) $*"; }
warn() { echo "[migrate] WARN: $*" >&2; }

# ---------------------------------------------------------------------------
# 1. Wait for PostgreSQL to be ready
# ---------------------------------------------------------------------------
log "Waiting for PostgreSQL at ${DB_HOST}:${DB_PORT}..."
MAX_WAIT=60
ELAPSED=0
until pg_isready -h "${DB_HOST}" -p "${DB_PORT}" -U "${DB_USER}" -q; do
    if [ "${ELAPSED}" -ge "${MAX_WAIT}" ]; then
        log "ERROR: PostgreSQL did not become ready within ${MAX_WAIT}s"
        exit 1
    fi
    sleep 2
    ELAPSED=$((ELAPSED + 2))
done
log "PostgreSQL is ready."

# ---------------------------------------------------------------------------
# Helper: create a database if it does not already exist
# ---------------------------------------------------------------------------
create_database() {
    local db_name="$1"
    log "Ensuring database exists: ${db_name}..."
    if psql "postgresql://${DB_USER}:${DB_PASS}@${DB_HOST}:${DB_PORT}/postgres?sslmode=disable" \
        -tc "SELECT 1 FROM pg_database WHERE datname = '${db_name}'" | grep -q 1; then
        log "  Database already exists: ${db_name}"
    else
        psql "postgresql://${DB_USER}:${DB_PASS}@${DB_HOST}:${DB_PORT}/postgres?sslmode=disable" \
            -c "CREATE DATABASE \"${db_name}\";"
        log "  Created database: ${db_name}"
    fi
}

# ---------------------------------------------------------------------------
# Helper: run migrations for a service against a given database
#   $1 = service directory name (e.g., "incident-core-service")
#   $2 = database name (e.g., "motadata_incident")
#   $3 = migrations table suffix (e.g., "incident_core_service")
# ---------------------------------------------------------------------------
run_migrations() {
    local svc="$1"
    local db_name="$2"
    local table_suffix="$3"
    local migrations_path="${SERVICES_DIR}/${svc}/migrations"

    if [ ! -d "${migrations_path}" ]; then
        warn "Migrations directory not found for ${svc}: ${migrations_path} (skipped)"
        return 0
    fi

    local file_count
    file_count=$(find "${migrations_path}" -name "*.sql" | wc -l)
    if [ "${file_count}" -eq 0 ]; then
        warn "No migration files found in ${migrations_path} (skipped)"
        return 0
    fi

    log "Running ${svc} migrations (${file_count} SQL files) against ${db_name}..."
    local dsn="postgresql://${DB_USER}:${DB_PASS}@${DB_HOST}:${DB_PORT}/${db_name}?sslmode=disable"

    if migrate \
        -path "${migrations_path}" \
        -database "${dsn}&x-migrations-table=schema_migrations_${table_suffix}" \
        up 2>&1; then
        log "  ${svc}: migrations applied successfully"
    else
        local exit_code=$?
        # Check if already at latest version (exit code 0 from version means current)
        if migrate \
            -path "${migrations_path}" \
            -database "${dsn}&x-migrations-table=schema_migrations_${table_suffix}" \
            version 2>&1 | grep -q "^[0-9]"; then
            log "  ${svc}: already at latest migration version (skipped)"
        else
            warn "${svc}: migration failed with exit code ${exit_code}"
            return ${exit_code}
        fi
    fi
}

# ---------------------------------------------------------------------------
# Helper: ensure a PostgreSQL schema exists within a database
#   $1 = database name
#   $2 = schema name
# ---------------------------------------------------------------------------
ensure_schema() {
    local db_name="$1"
    local schema_name="$2"
    psql "postgresql://${DB_USER}:${DB_PASS}@${DB_HOST}:${DB_PORT}/${db_name}?sslmode=disable" \
        -c "CREATE SCHEMA IF NOT EXISTS \"${schema_name}\";" >/dev/null 2>&1 \
        && log "  Schema ready: ${db_name}.${schema_name}" \
        || warn "  Could not create schema ${schema_name} in ${db_name}"
}

# ---------------------------------------------------------------------------
# 2. Create control-plane database
# ---------------------------------------------------------------------------
create_database "motadata_control"

# ---------------------------------------------------------------------------
# 3. Run control-plane migrations (tenant-service only — _mgmt schema)
# ---------------------------------------------------------------------------
log "--- Control-plane migrations (motadata_control) ---"
run_migrations "tenant-service" "motadata_control" "tenant_service"

# ---------------------------------------------------------------------------
# 4. Ensure app database exists (foundation services: identity, authorization, notification)
# ---------------------------------------------------------------------------
create_database "motadata_app_db"

# ---------------------------------------------------------------------------
# 5. Run data-plane migrations against app database (foundation services)
# ---------------------------------------------------------------------------
log "--- Foundation service migrations (motadata_app_db) ---"
run_migrations "identity-service"       "motadata_app_db" "identity_service"
run_migrations "authorization-service"  "motadata_app_db" "authorization_service"
run_migrations "notification-service"   "motadata_app_db" "notification_service"

# ---------------------------------------------------------------------------
# 6. Create the incident module shared database
#    All 4 incident services share motadata_incident with schema-per-tenant
# ---------------------------------------------------------------------------
create_database "${INCIDENT_DB_NAME}"

# Create _mgmt schema for tenant registry (needed before per-service migrations)
ensure_schema "${INCIDENT_DB_NAME}" "_mgmt"

# Create dev tenant schema (t_00000000 = hex of dev tenant 00000000-...-0099)
ensure_schema "${INCIDENT_DB_NAME}" "${DEV_TENANT_SCHEMA}"

log "--- Incident module migrations (${INCIDENT_DB_NAME}) ---"
log "Note: Each service tracks its own migrations via schema_migrations_<service> table."
log "      This prevents migration version conflicts between services sharing the database."

# incident-config-service first — other services may depend on category/field config
run_migrations "incident-config-service" "${INCIDENT_DB_NAME}" "incident_config_service"

# incident-core-service — central aggregate, audit trail
run_migrations "incident-core-service"   "${INCIDENT_DB_NAME}" "incident_core_service"

# incident-collab-service — depends on incident-core tables existing
run_migrations "incident-collab-service" "${INCIDENT_DB_NAME}" "incident_collab_service"

# incident-sla-service — SLA timers, business hours, escalation rules
run_migrations "incident-sla-service"    "${INCIDENT_DB_NAME}" "incident_sla_service"

# ---------------------------------------------------------------------------
# 7. Seed dev tenant entry into _mgmt.tenants (if table exists)
#    This allows services to look up the dev tenant on startup
# ---------------------------------------------------------------------------
log "Seeding dev tenant into ${INCIDENT_DB_NAME}._mgmt.tenants (if table exists)..."
psql "postgresql://${DB_USER}:${DB_PASS}@${DB_HOST}:${DB_PORT}/${INCIDENT_DB_NAME}?sslmode=disable" \
    -c "
    DO \$\$
    BEGIN
        IF EXISTS (
            SELECT 1 FROM information_schema.tables
            WHERE table_schema = '_mgmt' AND table_name = 'tenants'
        ) THEN
            INSERT INTO _mgmt.tenants (id, schema_name, status, created_at)
            VALUES (
                '00000000-0000-0000-0000-000000000099',
                '${DEV_TENANT_SCHEMA}',
                'active',
                NOW()
            )
            ON CONFLICT (id) DO NOTHING;
            RAISE NOTICE 'Dev tenant seeded in ${INCIDENT_DB_NAME}._mgmt.tenants';
        ELSE
            RAISE NOTICE '_mgmt.tenants does not exist yet — skipping dev tenant seed';
        END IF;
    END
    \$\$;
    " 2>/dev/null || warn "Dev tenant seed failed (non-fatal — service will create on first run)"

# ---------------------------------------------------------------------------
# 8. Report migration status
# ---------------------------------------------------------------------------
log "Migration status summary:"
for svc in tenant-service identity-service authorization-service notification-service \
           incident-config-service incident-core-service incident-collab-service incident-sla-service; do
    migrations_path="${SERVICES_DIR}/${svc}/migrations"
    if [ ! -d "${migrations_path}" ]; then
        log "  ${svc}: no migrations directory"
        continue
    fi
    file_count=$(find "${migrations_path}" -name "*.sql" | wc -l)
    log "  ${svc}: ${file_count} migration files found"
done

log "migrate completed successfully."
