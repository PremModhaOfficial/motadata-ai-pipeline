#!/usr/bin/env bash
# Migration table collision check — detects duplicate CREATE TABLE across services
set -euo pipefail

SRC_DIR="$(dirname "$0")/../../../src"
echo "=== Migration Table Collision Check ==="

# Find all UP migration files
MIGRATION_FILES=$(find "$SRC_DIR/services" -path "*/migrations/*.up.sql" -type f 2>/dev/null || true)

if [[ -z "$MIGRATION_FILES" ]]; then
    echo "WARN: No migration files found"
    exit 0
fi

# Extract CREATE TABLE statements with service name context
TABLES_FILE=$(mktemp)
trap 'rm -f "$TABLES_FILE"' EXIT

while IFS= read -r file; do
    # Extract service name from path: src/services/<service-name>/migrations/...
    SERVICE=$(echo "$file" | sed -n 's|.*/services/\([^/]*\)/migrations/.*|\1|p')
    # Extract table names from CREATE TABLE statements
    grep -iP 'CREATE\s+TABLE\s+(IF\s+NOT\s+EXISTS\s+)?(\w+)' "$file" 2>/dev/null | \
        grep -ioP 'CREATE\s+TABLE\s+(IF\s+NOT\s+EXISTS\s+)?\K\w+' | \
        while read -r TABLE; do
            echo "$TABLE|$SERVICE|$file"
        done
done <<< "$MIGRATION_FILES" > "$TABLES_FILE"

# Check for duplicate table names across different services
RESULT=0
SEEN_FILE=$(mktemp)
trap 'rm -f "$TABLES_FILE" "$SEEN_FILE"' EXIT

# Sort by table name and find duplicates across services
sort -t'|' -k1,1 "$TABLES_FILE" | while IFS='|' read -r TABLE SERVICE FILE; do
    # Skip schema_migrations tables (expected to be per-service)
    [[ "$TABLE" == schema_migrations* ]] && continue

    # Check if this table was already seen in a DIFFERENT service
    EXISTING=$(grep "^$TABLE|" "$SEEN_FILE" 2>/dev/null | head -1 || true)
    if [[ -n "$EXISTING" ]]; then
        EXISTING_SERVICE=$(echo "$EXISTING" | cut -d'|' -f2)
        if [[ "$EXISTING_SERVICE" != "$SERVICE" ]]; then
            echo "FAIL: Table '$TABLE' created by both '$EXISTING_SERVICE' and '$SERVICE'"
            echo "  First: $(echo "$EXISTING" | cut -d'|' -f3)"
            echo "  Second: $FILE"
            echo "  Fix: Prefix with service name (e.g., ${SERVICE%%_*}_${TABLE})"
            RESULT=1
        fi
    fi
    echo "$TABLE|$SERVICE|$FILE" >> "$SEEN_FILE"
done

if [[ $RESULT -ne 0 ]]; then
    echo ""
    echo "FAIL: Table name collisions found across services"
    echo "In schema-per-tenant, all services share an app database."
    echo "Use service-prefixed table names to avoid collisions."
    exit 1
fi

TABLE_COUNT=$(wc -l < "$TABLES_FILE")
SERVICE_COUNT=$(cut -d'|' -f2 "$TABLES_FILE" | sort -u | wc -l)
echo "PASS: No table collisions found ($TABLE_COUNT tables across $SERVICE_COUNT services)"
exit 0
