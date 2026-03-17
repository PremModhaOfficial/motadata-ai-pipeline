#!/bin/bash
# seed-nats-kv.sh — Seeds the NATS KV store with a dev tenant registry entry.
# Services use NATS KV (KV_TENANT_REGISTRY) to look up tenant DB connection strings.
set -e

NATS_URL="${NATS_URL:-nats://nats:4222}"
TENANT_ID="00000000-0000-0000-0000-000000000099"
DB_CONN="postgres://postgres:postgres@postgres:5432/tenant_dev?sslmode=disable"

echo "==> Waiting for NATS to be ready..."
until nats server check connection --server="$NATS_URL" 2>/dev/null; do
    sleep 1
done
echo "==> NATS is ready."

# Create the KV bucket for tenant registry
echo "==> Creating KV_TENANT_REGISTRY bucket..."
nats kv add KV_TENANT_REGISTRY \
    --server="$NATS_URL" \
    --history=5 \
    --ttl=0 \
    --max-value-size=4096 \
    --description="Tenant DB connection string registry" \
    2>/dev/null || echo "  (bucket may already exist)"

# Seed the dev tenant connection string
echo "==> Seeding dev tenant: $TENANT_ID"
nats kv put KV_TENANT_REGISTRY "$TENANT_ID" "$DB_CONN" \
    --server="$NATS_URL" \
    2>/dev/null || echo "  (key may already exist, updating...)" && \
nats kv put KV_TENANT_REGISTRY "$TENANT_ID" "$DB_CONN" \
    --server="$NATS_URL" 2>/dev/null

# Create the KV bucket for permission cache (used by access-control-service)
echo "==> Creating KV_PERMISSIONS bucket..."
nats kv add KV_PERMISSIONS \
    --server="$NATS_URL" \
    --history=1 \
    --ttl=5m \
    --description="Permission resolution cache" \
    2>/dev/null || echo "  (bucket may already exist)"

echo "==> NATS KV seeded successfully."
echo "    Dev tenant: $TENANT_ID"
echo "    DB: $DB_CONN"
