#!/usr/bin/env bash
# NATS streams provisioning check — ensures all referenced streams are provisioned
set -euo pipefail

ROOT_DIR="$(dirname "$0")/../../.."
SRC_DIR="$ROOT_DIR/src"
echo "=== NATS Streams Provisioning Check ==="

RESULT=0

# Step 1: Extract stream names referenced in Go source code
# Look for JetStream stream references in subscriber/consumer setup
REFERENCED_STREAMS=$(mktemp)
trap 'rm -f "$REFERENCED_STREAMS"' EXIT

# Pattern 1: Stream name in JetStream subscribe calls (nats.BindStream("STREAM_NAME"))
grep -rP 'BindStream\(\s*"([^"]+)"' "$SRC_DIR" --include="*.go" -oh 2>/dev/null | \
    grep -oP '"[^"]+"' | tr -d '"' | sort -u >> "$REFERENCED_STREAMS" || true

# Pattern 2: Stream name in consumer config (StreamName: "STREAM_NAME")
grep -rP 'StreamName:\s*"([^"]+)"' "$SRC_DIR" --include="*.go" -oh 2>/dev/null | \
    grep -oP '"[^"]+"' | tr -d '"' | sort -u >> "$REFERENCED_STREAMS" || true

# Pattern 3: nats.Stream("STREAM_NAME") or similar
grep -rP '\.Stream\(\s*"([^"]+)"' "$SRC_DIR" --include="*.go" -oh 2>/dev/null | \
    grep -oP '"[^"]+"' | tr -d '"' | sort -u >> "$REFERENCED_STREAMS" || true

# Pattern 4: AddStream with Name field
grep -rP 'Name:\s*"([A-Z_]+)"' "$SRC_DIR" --include="*.go" -oh 2>/dev/null | \
    grep -oP '"[A-Z_]+"' | tr -d '"' | sort -u >> "$REFERENCED_STREAMS" || true

# Deduplicate
sort -u -o "$REFERENCED_STREAMS" "$REFERENCED_STREAMS"

REFERENCED_COUNT=$(wc -l < "$REFERENCED_STREAMS")
if [[ $REFERENCED_COUNT -eq 0 ]]; then
    echo "WARN: No JetStream stream references found in source code"
    exit 0
fi

echo "Found $REFERENCED_COUNT unique stream references in source code:"
cat "$REFERENCED_STREAMS" | sed 's/^/  /'

# Step 2: Check provisioning sources
PROVISIONED_STREAMS=$(mktemp)
trap 'rm -f "$REFERENCED_STREAMS" "$PROVISIONED_STREAMS"' EXIT

# Source 1: NATS seed script
SEED_SCRIPTS=$(find "$ROOT_DIR/scripts" -name "*nats*seed*" -o -name "*nats*init*" -o -name "*stream*" 2>/dev/null | head -5)
if [[ -n "$SEED_SCRIPTS" ]]; then
    echo "Found seed scripts:"
    while IFS= read -r script; do
        echo "  $script"
        # Extract stream names from nats CLI commands or AddStream calls
        grep -oP '(stream\s+add|AddStream|--name)\s+"?([A-Z_]+)"?' "$script" 2>/dev/null | \
            grep -oP '[A-Z_]{2,}' >> "$PROVISIONED_STREAMS" || true
    done <<< "$SEED_SCRIPTS"
fi

# Source 2: docker-compose.yml (inline NATS config or init commands)
if [[ -f "$ROOT_DIR/docker-compose.yml" ]]; then
    grep -oP '(stream\s+add|--name)\s+"?([A-Z_]+)"?' "$ROOT_DIR/docker-compose.yml" 2>/dev/null | \
        grep -oP '[A-Z_]{2,}' >> "$PROVISIONED_STREAMS" || true
fi

# Source 3: Go code that creates streams (AddStream in main.go or init code)
grep -rP 'AddStream.*Name:\s*"([A-Z_]+)"' "$SRC_DIR" --include="*.go" -oh 2>/dev/null | \
    grep -oP '"[A-Z_]+"' | tr -d '"' >> "$PROVISIONED_STREAMS" || true

sort -u -o "$PROVISIONED_STREAMS" "$PROVISIONED_STREAMS"

PROVISIONED_COUNT=$(wc -l < "$PROVISIONED_STREAMS")
echo ""
echo "Found $PROVISIONED_COUNT provisioned streams:"
cat "$PROVISIONED_STREAMS" | sed 's/^/  /'

# Step 3: Compare — find referenced but not provisioned
echo ""
MISSING=$(comm -23 "$REFERENCED_STREAMS" "$PROVISIONED_STREAMS" 2>/dev/null || true)
if [[ -n "$MISSING" ]]; then
    echo "FAIL: The following streams are referenced in code but have no provisioning:"
    echo "$MISSING" | sed 's/^/  /'
    echo ""
    echo "Fix: Add stream creation to scripts/docker/nats-seed.sh or"
    echo "     add AddStream() calls in service initialization code"
    RESULT=1
fi

if [[ $RESULT -ne 0 ]]; then
    exit 1
fi

echo "PASS: All referenced JetStream streams have provisioning"
exit 0
