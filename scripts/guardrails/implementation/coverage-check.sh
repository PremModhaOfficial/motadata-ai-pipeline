#!/usr/bin/env bash
# Coverage gate — >=80% per package (warn), >=60% (block)
set -euo pipefail
cd "$(dirname "$0")/../../../src"
echo "=== Coverage Check ==="
if ! command -v bc &>/dev/null; then
    echo "WARN: bc not installed — skipping coverage threshold checks"
    go test -cover ./... 2>/dev/null || true
    exit 0
fi
COVERAGE_FILE=$(mktemp)
go test -coverprofile="$COVERAGE_FILE" ./... 2>/dev/null
RESULT=0
WARN=0
while IFS= read -r line; do
    pkg=$(echo "$line" | awk '{print $1}')
    pct=$(echo "$line" | awk '{print $NF}' | sed 's/%//')
    if [[ "$pkg" == "total:" ]]; then continue; fi
    if (( $(echo "$pct < 60" | bc -l) )); then
        echo "FAIL: $pkg coverage ${pct}% (below 60% threshold)"
        RESULT=1
    elif (( $(echo "$pct < 80" | bc -l) )); then
        echo "WARN: $pkg coverage ${pct}% (below 80% target)"
        WARN=1
    fi
done < <(go tool cover -func="$COVERAGE_FILE" | grep -E '^[a-z]')
rm -f "$COVERAGE_FILE"
if [[ $RESULT -ne 0 ]]; then
    echo "FAIL: Coverage below minimum threshold"
    exit 1
fi
if [[ $WARN -ne 0 ]]; then
    echo "WARN: Some packages below 80% target"
fi
echo "PASS: Coverage meets thresholds"
exit 0
