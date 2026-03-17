#!/bin/bash
# run-migrations.sh — Runs all SQL migrations against PostgreSQL.
# Executed after PostgreSQL is ready, before services start.
set -e

DB_HOST="${DB_HOST:-postgres}"
DB_PORT="${DB_PORT:-5432}"
DB_USER="${DB_USER:-postgres}"
DB_PASS="${DB_PASS:-postgres}"

SERVICES_DIR="/workspace/src/services"

echo "==> Waiting for PostgreSQL to be ready..."
until pg_isready -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -q; do
    sleep 1
done
echo "==> PostgreSQL is ready."

# Run tenant-service migrations against control-plane DB
echo "==> Running tenant-service migrations (control-plane DB)..."
migrate -path "$SERVICES_DIR/tenant-service/migrations" \
    -database "postgres://${DB_USER}:${DB_PASS}@${DB_HOST}:${DB_PORT}/tenant_service?sslmode=disable" \
    up 2>&1 || echo "  (tenant-service migrations: some may have already been applied)"

# Run per-tenant service migrations against the dev tenant DB
for svc in identity-service access-control-service org-structure-service account-service notification-service; do
    if [ -d "$SERVICES_DIR/$svc/migrations" ]; then
        echo "==> Running $svc migrations (tenant_dev DB)..."
        migrate -path "$SERVICES_DIR/$svc/migrations" \
            -database "postgres://${DB_USER}:${DB_PASS}@${DB_HOST}:${DB_PORT}/tenant_dev?sslmode=disable" \
            up 2>&1 || echo "  ($svc migrations: some may have already been applied)"
    fi
done

echo "==> All migrations complete."
