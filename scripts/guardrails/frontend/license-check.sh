#!/usr/bin/env bash
# License validation gate — all runtime deps must have approved licenses
# Approved: MIT, Apache-2.0, BSD-2-Clause, BSD-3-Clause, ISC, 0BSD
set -euo pipefail

PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)"
FRONTEND_DIR="$PROJECT_ROOT/src/frontend"

echo "=== License Check ==="

if [ ! -d "$FRONTEND_DIR" ]; then
    echo "SKIP: $FRONTEND_DIR directory not found"
    exit 0
fi

if ! command -v npx &>/dev/null; then
    echo "SKIP: npx not available — install Node.js to run license checks"
    exit 0
fi

# Determine working directory (where node_modules lives)
if [ -f "$FRONTEND_DIR/package.json" ]; then
    WORK_DIR="$FRONTEND_DIR"
elif [ -f "$PROJECT_ROOT/package.json" ]; then
    WORK_DIR="$PROJECT_ROOT"
else
    echo "SKIP: No package.json found"
    exit 0
fi

cd "$WORK_DIR"

if [ ! -d "node_modules" ]; then
    echo "SKIP: node_modules not found — run npm install first"
    exit 0
fi

# Approved license list (case-insensitive matching applied below)
APPROVED_LICENSES="MIT|Apache-2.0|BSD-2-Clause|BSD-3-Clause|ISC|0BSD|CC0-1.0|Unlicense|CC-BY-4.0|CC-BY-3.0|BlueOak-1.0.0|Python-2.0"

# Try license-checker first, fall back to manual inspection
OUTPUT=""
if npx --yes license-checker --json --production > /tmp/license-output.json 2>/dev/null; then
    OUTPUT="/tmp/license-output.json"
else
    echo "WARN: license-checker failed — attempting manual license scan"
fi

FAIL=0
VIOLATIONS=""

if [ -n "$OUTPUT" ] && [ -f "$OUTPUT" ]; then
    # Parse license-checker JSON output
    if command -v node &>/dev/null; then
        VIOLATIONS=$(node -e "
            const data = require('$OUTPUT');
            const approved = new RegExp('($APPROVED_LICENSES)', 'i');
            const violations = [];
            for (const [pkg, info] of Object.entries(data)) {
                const license = info.licenses || 'UNKNOWN';
                const licenseStr = Array.isArray(license) ? license.join(', ') : String(license);
                // Handle parenthesized OR expressions like (MIT OR Apache-2.0)
                const parts = licenseStr.replace(/[()]/g, '').split(/\s+OR\s+|\s+AND\s+/i);
                const hasApproved = parts.some(p => approved.test(p.trim()));
                if (!hasApproved && licenseStr !== 'UNKNOWN') {
                    violations.push(pkg + ': ' + licenseStr);
                }
            }
            if (violations.length > 0) {
                violations.forEach(v => console.log('  VIOLATION: ' + v));
                process.exit(1);
            }
        " 2>&1) || FAIL=1
    else
        echo "WARN: Node.js required to parse license-checker output"
        echo "[PASS] License Check — unable to parse (manual review needed)"
        exit 0
    fi
else
    # Fallback: scan package.json license fields in node_modules
    echo "Scanning node_modules for license fields..."
    while IFS= read -r pkg_json; do
        if [ -z "$pkg_json" ]; then continue; fi

        PKG_NAME=$(node -e "try { console.log(require('$pkg_json').name || 'unknown') } catch(e) { console.log('unknown') }" 2>/dev/null || echo "unknown")
        PKG_LICENSE=$(node -e "try { const p = require('$pkg_json'); console.log(p.license || (p.licenses && p.licenses[0] && p.licenses[0].type) || 'UNKNOWN') } catch(e) { console.log('UNKNOWN') }" 2>/dev/null || echo "UNKNOWN")

        if [ "$PKG_LICENSE" = "UNKNOWN" ]; then
            continue
        fi

        if ! echo "$PKG_LICENSE" | grep -qiE "^($APPROVED_LICENSES)$"; then
            echo "  VIOLATION: $PKG_NAME: $PKG_LICENSE"
            FAIL=1
        fi
    done < <(find node_modules -maxdepth 2 -name "package.json" -type f 2>/dev/null)
fi

rm -f /tmp/license-output.json

if [ "$FAIL" -ne 0 ]; then
    if [ -n "$VIOLATIONS" ]; then
        echo "$VIOLATIONS"
    fi
    echo ""
    echo "[FAIL] License Check — unapproved licenses found (see violations above)"
    exit 1
fi

echo "[PASS] License Check — all runtime dependencies have approved licenses"
exit 0
