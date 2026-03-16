#!/bin/bash
# Verifies multi-tenant isolation in all designs (database-per-tenant model)
echo "### Tenant Isolation Checks (Database-Per-Tenant)"

ISSUES=0

# Check every Go struct file for TenantID field (still needed for NATS subjects, logging, context propagation)
while IFS= read -r -d '' f; do
    structs=$(grep -c "type.*struct" "$f" 2>/dev/null || echo 0)
    if [ "$structs" -gt 0 ]; then
        tenant_fields=$(grep -c "TenantID" "$f" 2>/dev/null || echo 0)
        if [ "$tenant_fields" -eq 0 ]; then
            echo "WARN: $f has $structs struct(s) but no TenantID field"
            ISSUES=$((ISSUES + 1))
        fi
    fi
done < <(find docs/detailed-design/components -name "*.go" -print0 2>/dev/null)

# Check every repository/interface file for context.Context parameter
while IFS= read -r -d '' f; do
    # Find method signatures without context.Context
    methods_total=$(grep -cP '^\s*\w+\(' "$f" 2>/dev/null || echo 0)
    if [ "$methods_total" -gt 0 ]; then
        methods_with_ctx=$(grep -cP '\(ctx context\.Context' "$f" 2>/dev/null || echo 0)
        missing=$((methods_total - methods_with_ctx))
        if [ "$missing" -gt 0 ]; then
            echo "WARN: $f has $missing method(s) potentially missing context.Context"
            ISSUES=$((ISSUES + 1))
        fi
    fi
done < <(find docs/detailed-design/components -name "interfaces.go" -o -name "repository.go" -print0 2>/dev/null)

# Check SQL files do NOT contain tenant_id columns (database-per-tenant: each DB is single-tenant)
while IFS= read -r -d '' f; do
    if grep -q "CREATE TABLE" "$f" && grep -qi "tenant_id" "$f"; then
        echo "WARN: $f has CREATE TABLE with tenant_id column (unnecessary with database-per-tenant)"
        ISSUES=$((ISSUES + 1))
    fi
done < <(find docs/detailed-design/data-models -name "*.sql" -print0 2>/dev/null)

# Check SQL files do NOT contain RLS statements (database-per-tenant replaces RLS)
while IFS= read -r -d '' f; do
    if grep -qi "ENABLE ROW LEVEL SECURITY\|CREATE POLICY\|FORCE ROW LEVEL SECURITY" "$f" 2>/dev/null; then
        echo "FAIL: $f contains RLS statements (use database-per-tenant isolation instead)"
        ISSUES=$((ISSUES + 1))
    fi
done < <(find docs/detailed-design/data-models -name "*.sql" -print0 2>/dev/null)

# Check for tenant database connection routing middleware
while IFS= read -r -d '' f; do
    if grep -qi "TenantDBResolver\|TenantConnPool\|ResolveTenantDB\|tenant.*pool\|tenant.*conn" "$f" 2>/dev/null; then
        echo "OK: $f contains tenant database routing logic"
    fi
done < <(find docs/detailed-design/components -name "*.go" -print0 2>/dev/null)

if [ "$ISSUES" -eq 0 ]; then
    go_files=$(find docs/detailed-design/components -name "*.go" 2>/dev/null | head -1)
    sql_files=$(find docs/detailed-design/data-models -name "*.sql" 2>/dev/null | head -1)
    if [ -z "$go_files" ] && [ -z "$sql_files" ]; then
        echo "No Go or SQL files found to check."
        exit 0
    fi
fi

echo "Found $ISSUES tenant isolation issues."
[ "$ISSUES" -eq 0 ] || exit 1
