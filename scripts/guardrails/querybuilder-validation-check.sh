#!/bin/bash
# Validates QueryStruct DSL usage, MsgPack encoding, cross-join patterns, and no-FK/no-JOIN rules
# Severity: BLOCKER = pipeline-blocking violation, WARN = should fix but not blocking
echo "### QueryStruct & Data Layer Validation"

ISSUES=0
BLOCKERS=0

# ===== NO FK CONSTRAINTS =====
echo ""
echo "--- No FK Constraints Check ---"
while IFS= read -r -d '' f; do
    if grep -qi "FOREIGN KEY\|REFERENCES.*ON DELETE\|REFERENCES.*ON UPDATE" "$f" 2>/dev/null; then
        echo "BLOCKER: $f contains FOREIGN KEY constraints (forbidden platform-wide)"
        ISSUES=$((ISSUES + 1))
        BLOCKERS=$((BLOCKERS + 1))
    fi
done < <(find src -name "*.sql" -print0 2>/dev/null)

# ===== NO SQL JOINs ACROSS ENTITIES =====
echo ""
echo "--- No SQL JOINs Check ---"
while IFS= read -r -d '' f; do
    # Look for JOIN keywords in Go repository files (SQL strings)
    if grep -qP '\bJOIN\b' "$f" 2>/dev/null; then
        # Exclude legitimate self-joins and comments
        join_count=$(grep -cP '(?i)\b(INNER|LEFT|RIGHT|CROSS|FULL)\s+JOIN\b' "$f" 2>/dev/null || echo 0)
        if [ "$join_count" -gt 0 ]; then
            echo "BLOCKER: $f contains $join_count SQL JOIN(s) (forbidden — use cross-join worker pattern)"
            ISSUES=$((ISSUES + 1))
            BLOCKERS=$((BLOCKERS + 1))
        fi
    fi
done < <(find src \( -name "*_repo.go" -o -name "*_repository.go" -o \( -name "*.go" -path "*/adapters/*" \) \) -print0 2>/dev/null)

# ===== List() RETURN TYPE CHECK =====
echo ""
echo "--- List() Return Type Check ---"
# Flag List methods returning typed slices instead of []byte
while IFS= read -r -d '' f; do
    # Match patterns like: func (r *XRepo) List(...) ([]*domain.X, int, error)
    if grep -qP 'func\s+\(.*\)\s+List\w*\(.*\)\s+\(\[\]\*' "$f" 2>/dev/null; then
        echo "BLOCKER: $f — List() returns typed slice (must return ([]byte, error) for MsgPack columnar)"
        ISSUES=$((ISSUES + 1))
        BLOCKERS=$((BLOCKERS + 1))
    fi
done < <(find src \( -name "*_repo.go" -o -name "*_repository.go" \) -print0 2>/dev/null)

# ===== UNBOUNDED LIST CHECK (No Pagination) =====
echo ""
echo "--- Unbounded List Check (Mandatory Pagination) ---"
# Flag List methods that take only ctx (no pagination params) — returns entire table
while IFS= read -r -d '' f; do
    # Match: func (r *XRepo) List(ctx context.Context) — no offset/limit/QueryStruct param
    if grep -qP 'func\s+\(.*\)\s+List\w*\(ctx\s+context\.Context\)\s+' "$f" 2>/dev/null; then
        echo "BLOCKER: $f — List() has no pagination parameters (unbounded query returns entire table; must accept QueryStruct or limit)"
        ISSUES=$((ISSUES + 1))
        BLOCKERS=$((BLOCKERS + 1))
    fi
done < <(find src \( -name "*_repo.go" -o -name "*_repository.go" \) -print0 2>/dev/null)

# Also flag queries in repo files that SELECT without any LIMIT
while IFS= read -r -d '' f; do
    # Count SELECT queries (multi-row) and LIMIT clauses
    select_count=$(grep -cP '(?i)\bSELECT\b.*\bFROM\b' "$f" 2>/dev/null || true)
    select_count=${select_count:-0}
    limit_count=$(grep -ciP '\bLIMIT\b' "$f" 2>/dev/null || true)
    limit_count=${limit_count:-0}
    # Single-row lookups (QueryRow, LIMIT 1, EXISTS) are okay without pagination
    queryrow_count=$(grep -c 'QueryRow\|LIMIT 1\|EXISTS(' "$f" 2>/dev/null || true)
    queryrow_count=${queryrow_count:-0}
    # Multi-row queries = total selects - single-row lookups
    multirow=$((select_count - queryrow_count))
    if [ "$multirow" -gt 0 ] && [ "$limit_count" -lt "$multirow" ]; then
        missing=$((multirow - limit_count))
        echo "WARN: $f has ~$missing multi-row SELECT(s) without LIMIT (all list queries must be paginated)"
        ISSUES=$((ISSUES + 1))
    fi
done < <(find src \( -name "*_repo.go" -o -name "*_repository.go" \) -print0 2>/dev/null)

# ===== MsgPack ENCODING CHECK =====
echo ""
echo "--- MsgPack Encoding Check ---"
# Check that List/Analytics methods return []byte (MsgPack), not structs or JSON
while IFS= read -r -d '' f; do
    # Flag any json.Marshal in repository list methods
    if grep -q "json.Marshal" "$f" 2>/dev/null; then
        # Check if it's in a List or Analytics context
        if grep -B5 "json.Marshal" "$f" 2>/dev/null | grep -qi "List\|Analytics\|query\|result" 2>/dev/null; then
            echo "BLOCKER: $f uses json.Marshal near List/Analytics (must use EncodeColumnar for MsgPack)"
            ISSUES=$((ISSUES + 1))
            BLOCKERS=$((BLOCKERS + 1))
        fi
    fi
done < <(find src \( -name "*_repo.go" -o -name "*_repository.go" \) -print0 2>/dev/null)

# Check for EncodeColumnar usage in repository files
encode_found=0
while IFS= read -r -d '' f; do
    if grep -q "EncodeColumnar\|encoding\.EncodeColumnar\|msgpack\.EncodeColumnar" "$f" 2>/dev/null; then
        encode_found=1
    fi
done < <(find src \( -name "*_repo.go" -o -name "*_repository.go" \) -print0 2>/dev/null)
if [ "$encode_found" -eq 0 ]; then
    repo_files=$(find src \( -name "*_repo.go" -o -name "*_repository.go" \) 2>/dev/null | head -1)
    if [ -n "$repo_files" ]; then
        echo "BLOCKER: No EncodeColumnar usage found in any repository file (List/Analytics must return MsgPack columnar bytes)"
        ISSUES=$((ISSUES + 1))
        BLOCKERS=$((BLOCKERS + 1))
    fi
fi

# ===== QueryStruct DSL CHECK =====
echo ""
echo "--- QueryStruct DSL Check ---"
# Check that querybuilder package exists when services exist
if [ -d "src/services" ] || [ -d "src/pkg" ]; then
    if [ ! -d "src/pkg/db/querybuilder" ] && [ ! -f "src/pkg/querybuilder/compiler.go" ]; then
        qb_found=$(find src -name "querybuilder" -type d 2>/dev/null | head -1)
        if [ -z "$qb_found" ]; then
            echo "WARN: QueryStruct DSL package (pkg/querybuilder/) not found — all dynamic queries must use DSL"
            ISSUES=$((ISSUES + 1))
        fi
    fi
fi

# Check that repositories actually USE QueryStruct DSL
repo_with_list=0
repo_with_qs=0
while IFS= read -r -d '' f; do
    if grep -qP 'func\s+\(.*\)\s+List' "$f" 2>/dev/null; then
        repo_with_list=$((repo_with_list + 1))
        if grep -q "querybuilder\|QueryStruct" "$f" 2>/dev/null; then
            repo_with_qs=$((repo_with_qs + 1))
        fi
    fi
done < <(find src \( -name "*_repo.go" -o -name "*_repository.go" \) -print0 2>/dev/null)
if [ "$repo_with_list" -gt 0 ] && [ "$repo_with_qs" -eq 0 ]; then
    echo "BLOCKER: $repo_with_list repos have List() but none use QueryStruct DSL (all list queries must use DSL, not raw SQL)"
    ISSUES=$((ISSUES + 1))
    BLOCKERS=$((BLOCKERS + 1))
fi

# Check for EnforcePagination usage where QueryStruct is compiled
while IFS= read -r -d '' f; do
    if grep -q "querybuilder.Compile\|Compile(qs" "$f" 2>/dev/null; then
        if ! grep -q "EnforcePagination" "$f" 2>/dev/null; then
            echo "WARN: $f calls Compile() without EnforcePagination() — missing default pagination"
            ISSUES=$((ISSUES + 1))
        fi
    fi
done < <(find src -name "*.go" -print0 2>/dev/null)

# ===== scanToMaps HELPER CHECK =====
echo ""
echo "--- scanToMaps Helper Check ---"
if [ -d "src/services" ]; then
    if ! grep -rq "scanToMaps" src/ 2>/dev/null; then
        echo "WARN: scanToMaps helper not found anywhere in src/ (required for row-to-map conversion before MsgPack encoding)"
        ISSUES=$((ISSUES + 1))
    fi
fi

# ===== CROSS-JOIN WORKER CHECK =====
echo ""
echo "--- Cross-Join Worker Check ---"
# Check for unbounded goroutine patterns in cross-join related files
while IFS= read -r -d '' f; do
    if grep -q "crossjoin\|cross_join\|CrossJoin" "$f" 2>/dev/null; then
        # Check for unbounded goroutine spawning
        if grep -P 'for.*range.*{\s*go func' "$f" 2>/dev/null; then
            echo "WARN: $f may have unbounded goroutines in cross-join code (use bounded worker pool)"
            ISSUES=$((ISSUES + 1))
        fi
    fi
done < <(find src -name "*.go" -print0 2>/dev/null)

# ===== Analytics() EXISTENCE CHECK =====
echo ""
echo "--- Analytics Method Existence Check ---"
if [ -d "src/services" ]; then
    analytics_count=$(grep -rl "func.*Analytics" src/services/ --include="*_repo*.go" --include="*_repository*.go" 2>/dev/null | wc -l)
    if [ "$analytics_count" -eq 0 ]; then
        echo "WARN: No Analytics() methods found in any repository (required for DuckDB aggregation routing)"
        ISSUES=$((ISSUES + 1))
    fi
fi

# ===== pg_duckdb ANALYTICS CHECK =====
echo ""
echo "--- Analytics Routing Check ---"
# Check that force_duckdb_execution is set in Analytics methods
while IFS= read -r -d '' f; do
    if grep -q "func.*Analytics" "$f" 2>/dev/null; then
        if ! grep -q "force_duckdb_execution" "$f" 2>/dev/null; then
            echo "WARN: $f has Analytics() method but no force_duckdb_execution SET (required for DuckDB routing)"
            ISSUES=$((ISSUES + 1))
        fi
    fi
done < <(find src \( -name "*_repo.go" -o -name "*_repository.go" \) -print0 2>/dev/null)

# ===== OPTIMISTIC LOCKING CHECK =====
echo ""
echo "--- Optimistic Locking Check ---"
while IFS= read -r -d '' f; do
    if grep -q "UPDATE.*SET" "$f" 2>/dev/null; then
        # Check if version is used in WHERE clause
        update_count=$(grep -c "UPDATE.*SET" "$f" 2>/dev/null || true)
        version_count=$(grep -c "AND version" "$f" 2>/dev/null || true)
        update_count=${update_count:-0}
        version_count=${version_count:-0}
        if [ "$update_count" -gt "$version_count" ]; then
            echo "WARN: $f has UPDATE without version check (optimistic locking required)"
            ISSUES=$((ISSUES + 1))
        fi
    fi
done < <(find src \( -name "*_repo.go" -o -name "*_repository.go" \) -print0 2>/dev/null)

# ===== SOFT DELETE CHECK =====
echo ""
echo "--- Soft Delete Check ---"
while IFS= read -r -d '' f; do
    if grep -qP '\bDELETE FROM\b' "$f" 2>/dev/null; then
        echo "BLOCKER: $f uses hard DELETE (must use soft delete: SET is_deleted=true)"
        ISSUES=$((ISSUES + 1))
        BLOCKERS=$((BLOCKERS + 1))
    fi
done < <(find src \( -name "*_repo.go" -o -name "*_repository.go" \) -print0 2>/dev/null)

echo ""
echo "Found $ISSUES data layer issues ($BLOCKERS blockers)."
[ "$BLOCKERS" -eq 0 ] || exit 1
