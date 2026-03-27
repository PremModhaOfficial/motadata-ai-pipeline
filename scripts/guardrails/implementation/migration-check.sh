#!/usr/bin/env bash
# Migration quality gate — reversibility, schema conventions, forbidden types, indexing rules
set -euo pipefail
SRC_DIR="$(dirname "$0")/../../../src"
echo "=== Migration Quality Check ==="
RESULT=0
CHECKED=0
WARNINGS=0

# ===== UP/DOWN PAIRING =====
echo ""
echo "--- Migration Reversibility Check ---"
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
echo "Checked $CHECKED migration files for up/down pairing."

# ===== :schema PLACEHOLDER CHECK =====
echo ""
echo "--- :schema Placeholder Check ---"
while IFS= read -r f; do
    # Skip _mgmt migrations (they use _mgmt. prefix directly)
    if grep -q "_mgmt\." "$f" 2>/dev/null; then
        continue
    fi
    if grep -q "CREATE TABLE" "$f" && ! grep -q ":schema\." "$f"; then
        echo "WARN: $(basename "$f") — CREATE TABLE without :schema placeholder (required for schema-per-tenant)"
        WARNINGS=$((WARNINGS + 1))
    fi
done < <(find "$SRC_DIR" -path "*/migrations/*.up.sql" -type f 2>/dev/null)

# ===== CONCURRENTLY CHECK =====
echo ""
echo "--- CREATE INDEX CONCURRENTLY Check ---"
while IFS= read -r f; do
    if grep -q "CREATE INDEX" "$f" 2>/dev/null && ! grep -q "CONCURRENTLY" "$f" 2>/dev/null; then
        echo "WARN: $(basename "$f") — CREATE INDEX without CONCURRENTLY (locks table during migration)"
        WARNINGS=$((WARNINGS + 1))
    fi
done < <(find "$SRC_DIR" -path "*/migrations/*.up.sql" -type f 2>/dev/null)

# ===== COMMENT ON CHECK =====
echo ""
echo "--- COMMENT ON Check ---"
while IFS= read -r f; do
    if grep -q "CREATE TABLE" "$f" 2>/dev/null && ! grep -q "COMMENT ON" "$f" 2>/dev/null; then
        echo "WARN: $(basename "$f") — CREATE TABLE without COMMENT ON (required by pg-schema-conventions)"
        WARNINGS=$((WARNINGS + 1))
    fi
done < <(find "$SRC_DIR" -path "*/migrations/*.up.sql" -type f 2>/dev/null)

# ===== NAMED CONSTRAINT CHECK =====
echo ""
echo "--- Named Constraint Check ---"
while IFS= read -r f; do
    # Check for unnamed PRIMARY KEY (inline without CONSTRAINT pk_ prefix)
    if grep -qP 'UUID\s+PRIMARY\s+KEY' "$f" 2>/dev/null && ! grep -q "CONSTRAINT pk_" "$f" 2>/dev/null; then
        echo "WARN: $(basename "$f") — unnamed PRIMARY KEY (should use CONSTRAINT pk_{table})"
        WARNINGS=$((WARNINGS + 1))
    fi
done < <(find "$SRC_DIR" -path "*/migrations/*.up.sql" -type f 2>/dev/null)

# ===== FORBIDDEN TYPES CHECK =====
echo ""
echo "--- Forbidden Types Check ---"
while IFS= read -r f; do
    # VARCHAR
    if grep -qiP '\bVARCHAR\b' "$f" 2>/dev/null; then
        echo "BLOCKER: $(basename "$f") — uses VARCHAR (forbidden; use TEXT + CHECK)"
        RESULT=1
    fi
    # SERIAL / BIGSERIAL
    if grep -qiP '\bSERIAL\b|\bBIGSERIAL\b' "$f" 2>/dev/null; then
        echo "BLOCKER: $(basename "$f") — uses SERIAL/BIGSERIAL (forbidden; use UUID gen_random_uuid())"
        RESULT=1
    fi
    # TIMESTAMP without TZ (but not TIMESTAMPTZ)
    if grep -qP '\bTIMESTAMP\b' "$f" 2>/dev/null; then
        # Check if there's TIMESTAMP that isn't TIMESTAMPTZ
        if grep -P '\bTIMESTAMP\b' "$f" 2>/dev/null | grep -vq 'TIMESTAMPTZ' 2>/dev/null; then
            echo "BLOCKER: $(basename "$f") — uses TIMESTAMP (forbidden; use TIMESTAMPTZ)"
            RESULT=1
        fi
    fi
    # ENUM type
    if grep -qiP "CREATE\s+TYPE.*AS\s+ENUM" "$f" 2>/dev/null; then
        echo "BLOCKER: $(basename "$f") — uses ENUM type (forbidden; use TEXT + CHECK)"
        RESULT=1
    fi
    # FOREIGN KEY
    if grep -qiP 'FOREIGN\s+KEY|REFERENCES\s+\w+\s*\(' "$f" 2>/dev/null; then
        echo "BLOCKER: $(basename "$f") — uses FOREIGN KEY (forbidden; app enforces referential integrity)"
        RESULT=1
    fi
done < <(find "$SRC_DIR" -path "*/migrations/*.up.sql" -type f 2>/dev/null)

# ===== MANDATORY COLUMNS CHECK =====
echo ""
echo "--- Mandatory Columns Check ---"
while IFS= read -r f; do
    if grep -q "CREATE TABLE" "$f" 2>/dev/null; then
        # Check for is_deleted column (skip audit/immutable tables)
        if ! grep -q "is_deleted" "$f" 2>/dev/null && ! grep -qi "audit\|immutable" "$f" 2>/dev/null; then
            echo "WARN: $(basename "$f") — CREATE TABLE without is_deleted column (soft delete required)"
            WARNINGS=$((WARNINGS + 1))
        fi
        # Check for version column
        if ! grep -q "version" "$f" 2>/dev/null && ! grep -qi "audit\|immutable" "$f" 2>/dev/null; then
            echo "WARN: $(basename "$f") — CREATE TABLE without version column (optimistic locking required)"
            WARNINGS=$((WARNINGS + 1))
        fi
    fi
done < <(find "$SRC_DIR" -path "*/migrations/*.up.sql" -type f 2>/dev/null)

# ===== SUMMARY =====
echo ""
if [[ $RESULT -ne 0 ]]; then
    echo "FAIL: Migration quality check found blockers"
    exit 1
fi
if [[ $WARNINGS -gt 0 ]]; then
    echo "PASS with $WARNINGS warnings"
    exit 0
fi
echo "PASS: All $CHECKED migrations pass quality checks"
exit 0
