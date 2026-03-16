#!/usr/bin/env bash
# Secret detection gate — scan frontend code for hardcoded secrets
set -euo pipefail

PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)"
FRONTEND_DIR="$PROJECT_ROOT/src/frontend"
E2E_DIR="$PROJECT_ROOT/e2e"

echo "=== Secret Scan (Frontend) ==="

SCAN_DIRS=()
if [ -d "$FRONTEND_DIR" ]; then
    SCAN_DIRS+=("$FRONTEND_DIR")
fi
if [ -d "$E2E_DIR" ]; then
    SCAN_DIRS+=("$E2E_DIR")
fi

if [ ${#SCAN_DIRS[@]} -eq 0 ]; then
    echo "SKIP: Neither $FRONTEND_DIR nor $E2E_DIR found"
    exit 0
fi

FAIL=0

# Patterns that indicate hardcoded secrets
# Each pattern: "description|regex"
PATTERNS=(
    "AWS Access Key|AKIA[0-9A-Z]{16}"
    "AWS Secret Key|['\"][0-9a-zA-Z/+]{40}['\"]"
    "Generic API Key assignment|['\"]?api[_-]?key['\"]?\s*[:=]\s*['\"][a-zA-Z0-9_\-]{20,}['\"]"
    "Generic Secret assignment|['\"]?secret['\"]?\s*[:=]\s*['\"][a-zA-Z0-9_\-]{10,}['\"]"
    "Generic Password assignment|['\"]?password['\"]?\s*[:=]\s*['\"][^'\"]{8,}['\"]"
    "Generic Token assignment|['\"]?token['\"]?\s*[:=]\s*['\"][a-zA-Z0-9_\-.]{20,}['\"]"
    "Private Key header|-----BEGIN (RSA |EC |DSA |OPENSSH )?PRIVATE KEY-----"
    "JWT hardcoded|eyJ[a-zA-Z0-9_-]{10,}\.[a-zA-Z0-9_-]{10,}\.[a-zA-Z0-9_-]{10,}"
    "Bearer token hardcoded|['\"]Bearer\s+[a-zA-Z0-9_\-.]{20,}['\"]"
    "Slack webhook|hooks\.slack\.com/services/T[A-Z0-9]{8}/B[A-Z0-9]{8}/[a-zA-Z0-9]{24}"
    "GitHub token|gh[ps]_[a-zA-Z0-9]{36}"
    "Google API Key|AIza[0-9A-Za-z_-]{35}"
)

for dir in "${SCAN_DIRS[@]}"; do
    echo "Scanning: $dir"

    for pattern_entry in "${PATTERNS[@]}"; do
        DESCRIPTION="${pattern_entry%%|*}"
        REGEX="${pattern_entry#*|}"

        # Search in .ts, .tsx, .js, .jsx, .json, .env files
        # Exclude node_modules, dist, coverage, .git
        MATCHES=$(grep -rn \
            --include="*.ts" \
            --include="*.tsx" \
            --include="*.js" \
            --include="*.jsx" \
            --include="*.json" \
            --include="*.env" \
            --include="*.env.*" \
            --exclude-dir="node_modules" \
            --exclude-dir="dist" \
            --exclude-dir="coverage" \
            --exclude-dir=".git" \
            -E "$REGEX" "$dir" 2>/dev/null || true)

        if [ -n "$MATCHES" ]; then
            # Filter out common false positives
            FILTERED=$(echo "$MATCHES" | \
                grep -v "\.test\." | \
                grep -v "\.spec\." | \
                grep -v "__mocks__" | \
                grep -v "\.example" | \
                grep -v "placeholder" | \
                grep -v "PLACEHOLDER" | \
                grep -v "your-.*-here" | \
                grep -v "process\.env\." | \
                grep -v "import\.meta\.env\." || true)

            if [ -n "$FILTERED" ]; then
                echo "  FOUND ($DESCRIPTION):"
                echo "$FILTERED" | while IFS= read -r line; do
                    echo "    $line"
                done
                FAIL=1
            fi
        fi
    done
done

echo ""

if [ "$FAIL" -ne 0 ]; then
    echo "[FAIL] Secret Scan — potential hardcoded secrets found (see above)"
    echo "  Fix: Use environment variables (import.meta.env.VITE_*) instead of hardcoded values"
    exit 1
fi

echo "[PASS] Secret Scan — no hardcoded secrets detected"
exit 0
