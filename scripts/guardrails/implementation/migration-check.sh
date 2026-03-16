#!/usr/bin/env bash
# Migration reversibility gate — every .up.sql must have matching .down.sql
set -euo pipefail
SRC_DIR="$(dirname "$0")/../../../src"
echo "=== Migration Reversibility Check ==="
RESULT=0
CHECKED=0
while IFS= read -r up_file; do
    CHECKED=$((CHECKED + 1))
    down_file="${up_file/.up.sql/.down.sql}"
    if [[ ! -f "$down_file" ]]; then
        echo "FAIL: Missing down migration for $(basename "$up_file")"
        RESULT=1
    fi
done < <(find "$SRC_DIR" -name "*.up.sql" -type f 2>/dev/null)
if [[ $CHECKED -eq 0 ]]; then
    echo "WARN: No migration files found"
    exit 0
fi
if [[ $RESULT -ne 0 ]]; then
    echo "FAIL: Missing down migrations"
    exit 1
fi
echo "PASS: All $CHECKED migrations have matching down files"
exit 0
