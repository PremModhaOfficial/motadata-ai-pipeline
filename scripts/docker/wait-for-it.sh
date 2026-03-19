#!/usr/bin/env bash
# wait-for-it.sh — Service readiness checker
#
# Usage:
#   wait-for-it.sh <host:port> [--timeout=<seconds>] [-- command args...]
#
# Examples:
#   wait-for-it.sh postgres:5432 --timeout=30
#   wait-for-it.sh nats:4222 --timeout=60 -- my-service --flag
#
# Exits 0 when the port is open, 1 on timeout.

set -euo pipefail

TIMEOUT=30
HOST=""
PORT=""
CMD=()

log() { echo "[wait-for-it] $*"; }

usage() {
    cat <<EOF
Usage: $0 host:port [--timeout=SECONDS] [-- command [args]]
  host:port    - TCP host and port to probe
  --timeout=N  - Seconds to wait (default: 30)
  -- cmd       - Command to run after the port is open
EOF
    exit 1
}

# Parse arguments
while [[ $# -gt 0 ]]; do
    case "$1" in
        *:*)
            IFS=: read -r HOST PORT <<< "$1"
            shift
            ;;
        --timeout=*)
            TIMEOUT="${1#*=}"
            shift
            ;;
        -t)
            TIMEOUT="$2"
            shift 2
            ;;
        --)
            shift
            CMD=("$@")
            break
            ;;
        -h|--help)
            usage
            ;;
        *)
            log "Unknown argument: $1"
            usage
            ;;
    esac
done

if [[ -z "${HOST}" || -z "${PORT}" ]]; then
    log "ERROR: host:port argument is required"
    usage
fi

# ---------------------------------------------------------------------------
# Poll TCP port until open or timeout
# ---------------------------------------------------------------------------
log "Waiting for ${HOST}:${PORT} (timeout=${TIMEOUT}s)..."

ELAPSED=0
while ! (echo > /dev/tcp/"${HOST}"/"${PORT}") 2>/dev/null; do
    if [[ "${ELAPSED}" -ge "${TIMEOUT}" ]]; then
        log "ERROR: ${HOST}:${PORT} did not become available within ${TIMEOUT}s"
        exit 1
    fi
    sleep 1
    ELAPSED=$((ELAPSED + 1))
done

log "${HOST}:${PORT} is available after ${ELAPSED}s"

# ---------------------------------------------------------------------------
# Run optional command
# ---------------------------------------------------------------------------
if [[ ${#CMD[@]} -gt 0 ]]; then
    exec "${CMD[@]}"
fi
