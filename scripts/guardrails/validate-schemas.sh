#!/bin/bash
# Validates SQL schema completeness (database-per-tenant model)
echo "### Schema Completeness Checks"

ISSUES=0

while IFS= read -r -d '' f; do
    echo "Checking: $f"

    # Check that schemas do NOT contain tenant_id columns (database-per-tenant: each DB is single-tenant)
    if grep -q "CREATE TABLE" "$f" && grep -qi "tenant_id" "$f"; then
        echo "WARN: $f — Contains tenant_id column (unnecessary with database-per-tenant isolation)"
        ISSUES=$((ISSUES + 1))
    fi

    # Check that schemas do NOT contain RLS statements (database-per-tenant replaces RLS)
    if grep -qi "ENABLE ROW LEVEL SECURITY\|CREATE POLICY\|FORCE ROW LEVEL SECURITY" "$f" 2>/dev/null; then
        echo "FAIL: $f — Contains RLS statements (use database-per-tenant isolation instead)"
        ISSUES=$((ISSUES + 1))
    fi

    # Check for timestamp columns
    if grep -q "CREATE TABLE" "$f"; then
        if ! grep -qi "created_at" "$f"; then
            echo "FAIL: $f — Missing created_at column"
            ISSUES=$((ISSUES + 1))
        fi
        if ! grep -qi "updated_at" "$f"; then
            echo "FAIL: $f — Missing updated_at column"
            ISSUES=$((ISSUES + 1))
        fi
    fi

    # Check for PRIMARY KEY
    if grep -q "CREATE TABLE" "$f" && ! grep -qi "PRIMARY KEY" "$f"; then
        echo "FAIL: $f — Missing PRIMARY KEY"
        ISSUES=$((ISSUES + 1))
    fi

    # Check for table comments
    if grep -q "CREATE TABLE" "$f" && ! grep -qi "COMMENT ON TABLE" "$f"; then
        echo "WARN: $f — Missing COMMENT ON TABLE"
        ISSUES=$((ISSUES + 1))
    fi
done < <(find docs/detailed-design/data-models -name "*.sql" -print0 2>/dev/null)

if [ "$ISSUES" -eq 0 ] && [ -z "$(find docs/detailed-design/data-models -name '*.sql' 2>/dev/null)" ]; then
    echo "No SQL files found to validate."
    exit 0
fi

echo "Found $ISSUES schema issues."
[ "$ISSUES" -eq 0 ] || exit 1
