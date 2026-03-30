#!/usr/bin/env bash
# nats-seed.sh — NATS JetStream initialization for local development
#
# Purpose:
#   1. Wait for NATS to be healthy and JetStream-enabled
#   2. Pre-create per-service event streams (avoids startup ordering issues)
#   3. Create KV buckets needed before services start
#   4. Seed the dev tenant registry entry into KV_TENANT_CONNECTIONS
#
# Idempotent: safe to run multiple times — existing streams/buckets/keys are skipped.

set -euo pipefail

NATS_URL="${NATS_URL:-nats://nats:4222}"
DEV_TENANT_ID="${DEV_TENANT_ID:-00000000-0000-0000-0000-000000000099}"
DEV_TENANT_DB_URL="${DEV_TENANT_DB_URL:-postgres://postgres:postgres@postgres:5432/motadata_app_db?sslmode=disable}"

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

log "Verifying JetStream is enabled..."
MAX_WAIT=30
ELAPSED=0
until nats account info --server="${NATS_URL}" 2>/dev/null | grep -q "JetStream"; do
    if [ "${ELAPSED}" -ge "${MAX_WAIT}" ]; then
        log "ERROR: JetStream did not become available within ${MAX_WAIT}s"
        exit 1
    fi
    sleep 2
    ELAPSED=$((ELAPSED + 2))
done
log "JetStream is enabled."

# ---------------------------------------------------------------------------
# 2. Pre-create per-service event streams (WorkQueue retention)
# Each service auto-creates its own stream on startup, but services that
# subscribe to OTHER services' event streams will fail if the stream doesn't
# exist yet. Pre-creating all streams here avoids startup ordering issues.
#
# Stream naming: DefaultStreamConfig("identity-service") → name="IDENTITY",
#   subjects=["tenant.*.identity.*.event.>"]
# ---------------------------------------------------------------------------
log "Pre-creating per-service event streams..."

create_stream() {
    local name="$1"
    local subjects="$2"
    nats stream add "${name}" \
        --server="${NATS_URL}" \
        --subjects="${subjects}" \
        --retention=work \
        --storage=file \
        --replicas=1 \
        --discard=old \
        --max-msgs=-1 \
        --max-bytes=-1 \
        --max-age=168h \
        --max-msg-size=1048576 \
        --dupe-window=2m \
        --defaults \
        2>/dev/null && log "  Created stream: ${name} [${subjects}]" \
        || log "  Already exists: ${name} (skipped)"
}

create_stream "IDENTITY"         "tenant.*.identity.*.event.>"
create_stream "AUTHORIZATION"    "tenant.*.authorization.*.event.>"
create_stream "NOTIFICATION"     "tenant.*.notification.*.event.>"
create_stream "INCIDENT"         "tenant.*.incident.*.event.>"
create_stream "TENANT"           "tenant.*.tenant.*.event.>"
create_stream "API_GATEWAY"      "tenant.*.api-gateway.*.event.>"

# Incident module streams (BC-1 through BC-4)
# Per-service streams follow: name=INCIDENT_{SERVICE}, subjects=["tenant.*.incident-{service}.*.event.>"]
# WorkQueue retention: messages removed after ack (at-least-once delivery)
# Max-age=168h (7 days) for event replay during service restarts
create_stream "INCIDENT_CORE"    "tenant.*.incident-core.*.event.>"
create_stream "INCIDENT_COLLAB"  "tenant.*.incident-collab.*.event.>"
create_stream "INCIDENT_CONFIG"  "tenant.*.incident-config.*.event.>"
create_stream "INCIDENT_SLA"     "tenant.*.incident-sla.*.event.>"

# ---------------------------------------------------------------------------
# 3. Create KV bucket: tenant-connections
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
# 4. Create KV bucket: permission-cache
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
# 5. Create KV bucket: branding-cache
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
# 6. Summary
# ---------------------------------------------------------------------------
log "Existing JetStream streams:"
nats stream ls --server="${NATS_URL}" 2>/dev/null | sed 's/^/  /' || true

log "NATS KV buckets:"
nats kv ls --server="${NATS_URL}" 2>/dev/null | sed 's/^/  /' || true

log "nats-seed completed successfully."
