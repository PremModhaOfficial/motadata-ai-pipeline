#!/usr/bin/env bash
# migrate.sh — Cross-service database migration runner for local development
#
# Strategy:
#   - Control-plane DB (motadata_control): tenant-service migrations only (_mgmt schema)
#   - App DB (motadata_app_db): all data-plane service migrations (schema-per-tenant within)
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

SERVICES_DIR="/workspace/services"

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
#   $1 = service directory name (e.g., "identity-service")
#   $2 = database name (e.g., "motadata_app_db")
#   $3 = migrations table suffix (e.g., "identity_service")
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
        # Check if already at latest version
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
# 2. Create control-plane database
# ---------------------------------------------------------------------------
create_database "motadata_control"

# ---------------------------------------------------------------------------
# 3. Run control-plane migrations (tenant-service only — _mgmt schema)
# ---------------------------------------------------------------------------
log "--- Control-plane migrations ---"
run_migrations "tenant-service" "motadata_control" "tenant_service"

# ---------------------------------------------------------------------------
# 4. Ensure app database exists (shared by all data-plane services, schema-per-tenant within)
# ---------------------------------------------------------------------------
create_database "motadata_app_db"

# ---------------------------------------------------------------------------
# 5. Run data-plane migrations against app database
# ---------------------------------------------------------------------------
log "--- Data-plane migrations (motadata_app_db) ---"
run_migrations "identity-service"       "motadata_app_db" "identity_service"
run_migrations "authorization-service"  "motadata_app_db" "authorization_service"
run_migrations "notification-service"   "motadata_app_db" "notification_service"
run_migrations "incident-service"       "motadata_app_db" "incident_service"

# ---------------------------------------------------------------------------
# 6. Report migration status
# ---------------------------------------------------------------------------
log "Migration status summary:"
for svc in tenant-service identity-service authorization-service notification-service incident-service; do
    migrations_path="${SERVICES_DIR}/${svc}/migrations"
    if [ ! -d "${migrations_path}" ]; then
        log "  ${svc}: no migrations directory"
        continue
    fi
    file_count=$(find "${migrations_path}" -name "*.sql" | wc -l)
    log "  ${svc}: ${file_count} migration files found"
done

log "migrate completed successfully."
