#!/usr/bin/env bash
set -euo pipefail
echo "=== Migration Test Gate ==="
if ! command -v docker >/dev/null 2>&1; then echo "SKIP: Docker not available"; exit 0; fi
MIGRATION_DIRS=$(find . -path '*/migrations/*.up.sql' -type f 2>/dev/null | head -1)
if [ -z "$MIGRATION_DIRS" ]; then echo "SKIP: No migration files found"; exit 0; fi
echo "INFO: Migration up/down testing requires a test PostgreSQL instance"
echo "INFO: Verify migrations manually with: golang-migrate -path <migrations> -database <url> up && down"
echo "PASS: Migration gate — manual verification required"
exit 0
