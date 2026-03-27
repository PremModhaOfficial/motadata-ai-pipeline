#!/bin/bash
# Verifies multi-tenant isolation in all designs (schema-per-tenant model)
echo "### Tenant Isolation Checks (Schema-Per-Tenant)"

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

# Check SQL files do NOT contain tenant_id columns (schema-per-tenant: schema IS the tenant)
while IFS= read -r -d '' f; do
    if grep -q "CREATE TABLE" "$f" && grep -qi "tenant_id" "$f"; then
        echo "FAIL: $f has CREATE TABLE with tenant_id column (unnecessary with schema-per-tenant — schema IS the tenant)"
        ISSUES=$((ISSUES + 1))
    fi
done < <(find docs/detailed-design/data-models -name "*.sql" -print0 2>/dev/null)

# Check SQL files do NOT contain FOREIGN KEY constraints (forbidden platform-wide)
while IFS= read -r -d '' f; do
    if grep -qi "FOREIGN KEY\|REFERENCES.*ON DELETE\|REFERENCES.*ON UPDATE" "$f" 2>/dev/null; then
        echo "FAIL: $f contains FOREIGN KEY constraints (forbidden — app enforces referential integrity)"
        ISSUES=$((ISSUES + 1))
    fi
done < <(find docs/detailed-design/data-models -name "*.sql" -print0 2>/dev/null)

# Check SQL files do NOT contain RLS statements (schema-per-tenant replaces RLS)
while IFS= read -r -d '' f; do
    if grep -qi "ENABLE ROW LEVEL SECURITY\|CREATE POLICY\|FORCE ROW LEVEL SECURITY" "$f" 2>/dev/null; then
        echo "FAIL: $f contains RLS statements (use schema-per-tenant isolation instead)"
        ISSUES=$((ISSUES + 1))
    fi
done < <(find docs/detailed-design/data-models -name "*.sql" -print0 2>/dev/null)

# Check SQL migration files use :schema placeholder
while IFS= read -r -d '' f; do
    if grep -q "CREATE TABLE" "$f" && ! grep -q ":schema\." "$f"; then
        echo "WARN: $f has CREATE TABLE without :schema prefix (must use :schema.table_name)"
        ISSUES=$((ISSUES + 1))
    fi
done < <(find docs/detailed-design/data-models -name "*.up.sql" -print0 2>/dev/null)
while IFS= read -r -d '' f; do
    if grep -q "CREATE TABLE" "$f" && ! grep -q ":schema\." "$f"; then
        echo "WARN: $f has CREATE TABLE without :schema prefix (must use :schema.table_name)"
        ISSUES=$((ISSUES + 1))
    fi
done < <(find src/services -path "*/migrations/*.up.sql" -print0 2>/dev/null)
while IFS= read -r -d '' f; do
    if grep -q "CREATE TABLE" "$f" && ! grep -q ":schema\." "$f"; then
        echo "WARN: $f has CREATE TABLE without :schema prefix (must use :schema.table_name)"
        ISSUES=$((ISSUES + 1))
    fi
done < <(find src/migrations -name "*.up.sql" -print0 2>/dev/null)

# Check for SERIAL/BIGSERIAL usage (forbidden — use UUID)
while IFS= read -r -d '' f; do
    if grep -qi "SERIAL\|BIGSERIAL" "$f" 2>/dev/null; then
        echo "FAIL: $f uses SERIAL/BIGSERIAL (use UUID gen_random_uuid() instead)"
        ISSUES=$((ISSUES + 1))
    fi
done < <(find docs/detailed-design/data-models -name "*.sql" -print0 2>/dev/null)
while IFS= read -r -d '' f; do
    if grep -qi "SERIAL\|BIGSERIAL" "$f" 2>/dev/null; then
        echo "FAIL: $f uses SERIAL/BIGSERIAL (use UUID gen_random_uuid() instead)"
        ISSUES=$((ISSUES + 1))
    fi
done < <(find src -name "*.sql" -print0 2>/dev/null)

# Check for TIMESTAMP without TZ (must be TIMESTAMPTZ)
while IFS= read -r -d '' f; do
    if grep -qP '\bTIMESTAMP\b' "$f" 2>/dev/null && ! grep -qP 'TIMESTAMPTZ' "$f" 2>/dev/null; then
        echo "WARN: $f may use TIMESTAMP without TZ (must use TIMESTAMPTZ)"
        ISSUES=$((ISSUES + 1))
    fi
done < <(find docs/detailed-design/data-models -name "*.sql" -print0 2>/dev/null)

# Check for AcquireForTenant or search_path routing in Go design files
echo ""
echo "--- Schema-per-tenant routing checks ---"
routing_found=0
while IFS= read -r -d '' f; do
    if grep -qi "AcquireForTenant\|search_path\|PoolManager\|tenantSchema" "$f" 2>/dev/null; then
        echo "OK: $f contains schema-per-tenant routing logic"
        routing_found=1
    fi
done < <(find docs/detailed-design/components -name "*.go" -print0 2>/dev/null)
if [ "$routing_found" -eq 0 ]; then
    go_files=$(find docs/detailed-design/components -name "*.go" 2>/dev/null | head -1)
    if [ -n "$go_files" ]; then
        echo "WARN: No schema-per-tenant routing (AcquireForTenant/search_path) found in design files"
    fi
fi

# ===== IMPLEMENTATION CODE CHECKS (src/ runtime patterns) =====
echo ""
echo "--- Implementation Code: Tenant Isolation Checks ---"

# Check repository files use AcquireForTenant or tenant.FromContext (not pool.Query directly)
while IFS= read -r -d '' f; do
    # Check for direct pool.Query or pool.Exec without AcquireForTenant
    if grep -qP 'pool\.Query\b|pool\.Exec\b|pool\.QueryRow\b' "$f" 2>/dev/null; then
        if ! grep -q "AcquireForTenant\|tenant\.FromContext\|tenant\.MustFromContext" "$f" 2>/dev/null; then
            echo "FAIL: $f uses pool.Query/Exec directly without AcquireForTenant (search_path not set — tenant isolation broken)"
            ISSUES=$((ISSUES + 1))
        fi
    fi
done < <(find src/services -path "*/adapters/postgres/*.go" -print0 2>/dev/null)

# Check that repo files acquiring connections use AcquireForTenant
while IFS= read -r -d '' f; do
    if grep -qP 'pool\.Acquire\b' "$f" 2>/dev/null; then
        if ! grep -q "AcquireForTenant\|SetSearchPath\|search_path" "$f" 2>/dev/null; then
            echo "WARN: $f acquires pool connection without setting search_path (use AcquireForTenant)"
            ISSUES=$((ISSUES + 1))
        fi
    fi
done < <(find src/services -path "*/adapters/postgres/*.go" -print0 2>/dev/null)

# Check List methods return []byte not struct slices
while IFS= read -r -d '' f; do
    if grep -qP 'func\s+\(.*\)\s+List\w*\(.*\)\s+\(\[\]\*' "$f" 2>/dev/null; then
        echo "FAIL: $f — List() returns typed struct slice (must return ([]byte, error) for MsgPack columnar)"
        ISSUES=$((ISSUES + 1))
    fi
done < <(find src/services -path "*/adapters/postgres/*.go" -print0 2>/dev/null)

# Check no hard DELETE in repos
while IFS= read -r -d '' f; do
    if grep -qP '\bDELETE\s+FROM\b' "$f" 2>/dev/null; then
        echo "FAIL: $f uses hard DELETE (must use soft delete: SET is_deleted=true)"
        ISSUES=$((ISSUES + 1))
    fi
done < <(find src/services -path "*/adapters/postgres/*.go" -print0 2>/dev/null)

# Check no SQL JOINs in repos
while IFS= read -r -d '' f; do
    join_count=$(grep -cP '(?i)\b(INNER|LEFT|RIGHT|CROSS|FULL)\s+JOIN\b' "$f" 2>/dev/null || echo 0)
    if [ "$join_count" -gt 0 ]; then
        echo "FAIL: $f contains SQL JOIN(s) (forbidden — use cross-join worker pattern)"
        ISSUES=$((ISSUES + 1))
    fi
done < <(find src/services -path "*/adapters/postgres/*.go" -print0 2>/dev/null)

# ===== SUMMARY =====
if [ "$ISSUES" -eq 0 ]; then
    go_files=$(find docs/detailed-design/components -name "*.go" 2>/dev/null | head -1)
    sql_files=$(find docs/detailed-design/data-models -name "*.sql" 2>/dev/null | head -1)
    src_files=$(find src/services -path "*/adapters/postgres/*.go" 2>/dev/null | head -1)
    if [ -z "$go_files" ] && [ -z "$sql_files" ] && [ -z "$src_files" ]; then
        echo "No Go or SQL files found to check."
        exit 0
    fi
fi

echo ""
echo "Found $ISSUES tenant isolation issues."
[ "$ISSUES" -eq 0 ] || exit 1
