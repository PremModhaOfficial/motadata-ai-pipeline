#!/bin/bash
# Validates QueryStruct DSL usage, MsgPack encoding, cross-join patterns, and no-FK/no-JOIN rules
echo "### QueryStruct & Data Layer Validation"

ISSUES=0

# ===== NO FK CONSTRAINTS =====
echo ""
echo "--- No FK Constraints Check ---"
while IFS= read -r -d '' f; do
    if grep -qi "FOREIGN KEY\|REFERENCES.*ON DELETE\|REFERENCES.*ON UPDATE" "$f" 2>/dev/null; then
        echo "BLOCKER: $f contains FOREIGN KEY constraints (forbidden platform-wide)"
        ISSUES=$((ISSUES + 1))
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
        fi
    fi
done < <(find src -name "*_repo.go" -o -name "*_repository.go" -o -name "*.go" -path "*/adapters/*" -print0 2>/dev/null)

# ===== MsgPack ENCODING CHECK =====
echo ""
echo "--- MsgPack Encoding Check ---"
# Check that List/Analytics methods return []byte (MsgPack), not structs or JSON
while IFS= read -r -d '' f; do
    # Flag any json.Marshal in repository list methods
    if grep -q "json.Marshal" "$f" 2>/dev/null; then
        # Check if it's in a List or Analytics context
        if grep -B5 "json.Marshal" "$f" 2>/dev/null | grep -qi "List\|Analytics\|query\|result" 2>/dev/null; then
            echo "WARN: $f uses json.Marshal near List/Analytics (should use EncodeColumnar for MsgPack)"
            ISSUES=$((ISSUES + 1))
        fi
    fi
done < <(find src -name "*_repo.go" -o -name "*_repository.go" -print0 2>/dev/null)

# Check for EncodeColumnar usage in repository files
encode_found=0
while IFS= read -r -d '' f; do
    if grep -q "EncodeColumnar\|encoding\.EncodeColumnar" "$f" 2>/dev/null; then
        encode_found=1
    fi
done < <(find src -name "*_repo.go" -o -name "*_repository.go" -print0 2>/dev/null)
if [ "$encode_found" -eq 0 ]; then
    repo_files=$(find src -name "*_repo.go" -o -name "*_repository.go" 2>/dev/null | head -1)
    if [ -n "$repo_files" ]; then
        echo "WARN: No EncodeColumnar usage found in repository files (List/Analytics must return MsgPack)"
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
            echo "WARN: QueryStruct DSL package (pkg/db/querybuilder/) not found — all dynamic queries must use DSL"
        fi
    fi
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
done < <(find src -name "*_repo.go" -o -name "*_repository.go" -print0 2>/dev/null)

# ===== OPTIMISTIC LOCKING CHECK =====
echo ""
echo "--- Optimistic Locking Check ---"
while IFS= read -r -d '' f; do
    if grep -q "UPDATE.*SET" "$f" 2>/dev/null; then
        # Check if version is used in WHERE clause
        update_count=$(grep -c "UPDATE.*SET" "$f" 2>/dev/null || echo 0)
        version_count=$(grep -c "AND version" "$f" 2>/dev/null || echo 0)
        if [ "$update_count" -gt "$version_count" ]; then
            echo "WARN: $f has UPDATE without version check (optimistic locking required)"
            ISSUES=$((ISSUES + 1))
        fi
    fi
done < <(find src -name "*_repo.go" -o -name "*_repository.go" -print0 2>/dev/null)

# ===== SOFT DELETE CHECK =====
echo ""
echo "--- Soft Delete Check ---"
while IFS= read -r -d '' f; do
    if grep -qP '\bDELETE FROM\b' "$f" 2>/dev/null; then
        echo "WARN: $f uses hard DELETE (use soft delete: SET is_deleted=true)"
        ISSUES=$((ISSUES + 1))
    fi
done < <(find src -name "*_repo.go" -o -name "*_repository.go" -print0 2>/dev/null)

echo ""
echo "Found $ISSUES data layer issues."
[ "$ISSUES" -eq 0 ] || exit 1
