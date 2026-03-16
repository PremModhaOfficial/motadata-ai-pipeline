#!/usr/bin/env bash
# Secret scanner gate — gitleaks must find zero secrets
set -euo pipefail
echo "=== Secret Scan ==="
SRC_DIR="$(dirname "$0")/../../../src"
if ! command -v gitleaks &>/dev/null; then
    echo "WARN: gitleaks not installed — skipping"
    exit 0
fi
if gitleaks detect --source="$SRC_DIR" --no-git 2>/dev/null; then
    echo "PASS: No secrets detected"
    exit 0
else
    echo "FAIL: Secrets detected in source code"
    exit 1
fi
