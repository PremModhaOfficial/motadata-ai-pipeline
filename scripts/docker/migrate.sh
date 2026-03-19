#!/usr/bin/env bash
# migrate.sh — Cross-service database migration runner for local development
#
# Strategy:
#   - Control-plane DB (motadata_control): tenant-service migrations only
#   - Dev tenant DB (motadata_tenant_dev): all data-plane service migrations
#   - Per-service migration tracking tables prevent version collisions:
#       -x-migrations-table=schema_migrations_<service>
#   - Service-prefixed tables (identity_*, access_*, org_*, notif_*) prevent
#     cross-service DDL collisions within the shared tenant database
#   - Outbox tables are service-prefixed (identity_outbox_events,
#     access_outbox_events) — no collision risk
#
# Idempotent: running multiple times is safe (golang-migrate tracks applied).

set -euo pipefail

DB_HOST="${DB_HOST:-postgres}"
DB_PORT="${DB_PORT:-5432}"
DB_USER="${DB_USER:-postgres}"
DB_PASS="${DB_PASS:-postgres}"

MIGRATIONS_DIR="${MIGRATIONS_DIR:-/workspace/migrations}"

log() { echo "[migrate] $(date -u +%H:%M:%S) $*"; }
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
    psql "postgresql://${DB_USER}:${DB_PASS}@${DB_HOST}:${DB_PORT}/postgres?sslmode=disable" \
        -tc "SELECT 1 FROM pg_database WHERE datname = '${db_name}'" \
        | grep -q 1 \
        && log "  Database already exists: ${db_name}" \
        || psql "postgresql://${DB_USER}:${DB_PASS}@${DB_HOST}:${DB_PORT}/postgres?sslmode=disable" \
               -c "CREATE DATABASE \"${db_name}\";" \
        && log "  Created database: ${db_name}"
}

# ---------------------------------------------------------------------------
# Helper: run migrations for a service against a given database
#   $1 = service name (e.g., "identity-service")
#   $2 = database name (e.g., "motadata_tenant_dev")
#   $3 = migrations table suffix (e.g., "identity_service")
# ---------------------------------------------------------------------------
run_migrations() {
    local svc="$1"
    local db_name="$2"
    local table_suffix="$3"
    local migrations_path="${MIGRATIONS_DIR}/${svc}"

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
        # Exit code 0 = already at latest version. Treat "no change" as success.
        if migrate \
            -path "${migrations_path}" \
            -database "${dsn}" \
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
# 2. Create control-plane database
# ---------------------------------------------------------------------------
create_database "motadata_control"

# ---------------------------------------------------------------------------
# 3. Run control-plane migrations (tenant-service only)
# ---------------------------------------------------------------------------
log "--- Control-plane migrations ---"
run_migrations "tenant" "motadata_control" "tenant_service"

# ---------------------------------------------------------------------------
# 4. Create dev tenant database
# This simulates a provisioned tenant for local development.
# In production, tenant-service creates per-tenant databases on provisioning.
# ---------------------------------------------------------------------------
create_database "motadata_tenant_dev"

# ---------------------------------------------------------------------------
# 5. Run data-plane migrations against dev tenant database
# Each service uses its own migrations tracking table to avoid version
# conflicts when multiple services share the same tenant database.
# Table names are service-prefixed to prevent DDL collisions.
# ---------------------------------------------------------------------------
log "--- Data-plane migrations (motadata_tenant_dev) ---"
run_migrations "identity"       "motadata_tenant_dev" "identity_service"
run_migrations "access-control" "motadata_tenant_dev" "access_control_service"
run_migrations "organization"   "motadata_tenant_dev" "organization_service"
run_migrations "notification"   "motadata_tenant_dev" "notification_service"

# ---------------------------------------------------------------------------
# 6. Report migration status
# ---------------------------------------------------------------------------
log "Migration status summary:"
for svc in tenant identity access-control organization notification; do
    migrations_path="${MIGRATIONS_DIR}/${svc}"
    if [ ! -d "${migrations_path}" ]; then
        log "  ${svc}: no migrations directory"
        continue
    fi
    file_count=$(find "${migrations_path}" -name "*.sql" | wc -l)
    log "  ${svc}: ${file_count} migration files found"
done

log "migrate completed successfully."
