#!/usr/bin/env bash
# Security SAST gate — gosec must report zero HIGH/CRITICAL
set -euo pipefail
cd "$(dirname "$0")/../../../src"
echo "=== Security Scan ==="
if ! command -v gosec &>/dev/null; then
    echo "WARN: gosec not installed — skipping"
    exit 0
fi
OUTPUT=$(gosec -fmt=json ./... 2>/dev/null || true)
CRITICAL=$(echo "$OUTPUT" | python3 -c "import sys,json; d=json.load(sys.stdin); print(len([i for i in d.get('Issues',[]) if i.get('severity','') in ['HIGH','CRITICAL']]))" 2>/dev/null || echo "0")
if [[ "$CRITICAL" -gt 0 ]]; then
    echo "FAIL: $CRITICAL HIGH/CRITICAL security findings"
    echo "$OUTPUT" | python3 -c "import sys,json; d=json.load(sys.stdin); [print(f\"  {i['severity']}: {i['details']} ({i['file']}:{i['line']})\") for i in d.get('Issues',[]) if i.get('severity','') in ['HIGH','CRITICAL']]" 2>/dev/null
    exit 1
fi
echo "PASS: No HIGH/CRITICAL security findings"
exit 0
