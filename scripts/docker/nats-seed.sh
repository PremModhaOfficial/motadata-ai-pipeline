#!/usr/bin/env bash
# nats-seed.sh — NATS JetStream initialization for local development
#
# Purpose:
#   1. Wait for NATS to be healthy and JetStream-enabled
#   2. Create KV buckets needed before services start
#   3. Seed the dev tenant registry entry into KV_TENANT_CONNECTIONS
#
# NOTE: Per-service JetStream streams (IDENTITY, ACCESS_CONTROL, etc.) are
# NOT created here. Each service auto-creates its own stream on startup via
# EnsureStream (idempotent). This script only creates shared KV buckets.
#
# Idempotent: safe to run multiple times — existing buckets/keys are skipped.

set -euo pipefail

NATS_URL="${NATS_URL:-nats://nats:4222}"
# Dev tenant seeded into KV for local development
DEV_TENANT_ID="${DEV_TENANT_ID:-00000000-0000-0000-0000-000000000099}"
DEV_TENANT_DB_URL="${DEV_TENANT_DB_URL:-postgres://postgres:postgres@postgres:5432/motadata_tenant_dev?sslmode=disable}"

log() { echo "[nats-seed] $(date -u +%H:%M:%S) $*"; }

# ---------------------------------------------------------------------------
# 1. Wait for NATS to be reachable and JetStream-enabled
# ---------------------------------------------------------------------------
log "Waiting for NATS at ${NATS_URL}..."

MAX_WAIT=60
ELAPSED=0
until nats server check connection --server="${NATS_URL}" >/dev/null 2>&1; do
    if [ "${ELAPSED}" -ge "${MAX_WAIT}" ]; then
        log "ERROR: NATS did not become ready within ${MAX_WAIT}s"
        exit 1
    fi
    sleep 2
    ELAPSED=$((ELAPSED + 2))
done
log "NATS is reachable."

# Verify JetStream is enabled by checking the account info endpoint
log "Verifying JetStream is enabled..."
MAX_WAIT=30
ELAPSED=0
until nats account info --server="${NATS_URL}" 2>/dev/null | grep -q "JetStream"; do
    if [ "${ELAPSED}" -ge "${MAX_WAIT}" ]; then
        log "ERROR: JetStream did not become available within ${MAX_WAIT}s"
        log "Ensure NATS is started with the -js flag"
        exit 1
    fi
    sleep 2
    ELAPSED=$((ELAPSED + 2))
done
log "JetStream is enabled."

# ---------------------------------------------------------------------------
# 2. Create KV bucket: tenant-connections
# Stores per-tenant DB connection strings. Used by all data-plane services
# via TenantRouter to resolve the correct PostgreSQL database per request.
# TTL=0 (no expiry) — entries are permanent until tenant is deprovisioned.
# ---------------------------------------------------------------------------
log "Creating KV bucket: tenant-connections..."
nats kv add tenant-connections \
    --server="${NATS_URL}" \
    --history=5 \
    --ttl=0 \
    --max-value-size=4096 \
    --description="Per-tenant PostgreSQL connection strings" \
    2>/dev/null && log "  Created: tenant-connections" \
    || log "  Already exists: tenant-connections (skipped)"

# Seed the dev tenant connection string
log "Seeding dev tenant connection: ${DEV_TENANT_ID}..."
nats kv put tenant-connections "${DEV_TENANT_ID}" "${DEV_TENANT_DB_URL}" \
    --server="${NATS_URL}" >/dev/null 2>&1 \
    && log "  Seeded: ${DEV_TENANT_ID}" \
    || log "  Update failed for ${DEV_TENANT_ID} (may already be set)"

# ---------------------------------------------------------------------------
# 3. Create KV bucket: permission-cache
# Used by access-control-service for ABAC permission resolution caching.
# TTL=2m matches the architecture decision (2-min cache TTL).
# ---------------------------------------------------------------------------
log "Creating KV bucket: permission-cache..."
nats kv add permission-cache \
    --server="${NATS_URL}" \
    --history=1 \
    --ttl=2m \
    --max-value-size=8192 \
    --description="ABAC permission resolution cache (TTL=2m)" \
    2>/dev/null && log "  Created: permission-cache" \
    || log "  Already exists: permission-cache (skipped)"

# ---------------------------------------------------------------------------
# 4. Create KV bucket: branding-cache
# Used by notification-service for tenant branding data (email templates).
# TTL=10m matches architecture decision.
# ---------------------------------------------------------------------------
log "Creating KV bucket: branding-cache..."
nats kv add branding-cache \
    --server="${NATS_URL}" \
    --history=1 \
    --ttl=10m \
    --max-value-size=32768 \
    --description="Tenant branding cache for email rendering (TTL=10m)" \
    2>/dev/null && log "  Created: branding-cache" \
    || log "  Already exists: branding-cache (skipped)"

# ---------------------------------------------------------------------------
# 5. Log existing streams for debugging (informational only)
# ---------------------------------------------------------------------------
log "Existing JetStream streams (auto-created by services on startup):"
nats stream ls --server="${NATS_URL}" 2>/dev/null | sed 's/^/  /' || true

log "NATS KV buckets created:"
nats kv ls --server="${NATS_URL}" 2>/dev/null | sed 's/^/  /' || true

log "nats-seed completed successfully."
