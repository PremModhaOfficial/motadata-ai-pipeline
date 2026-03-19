#!/usr/bin/env bash
# lint-check.sh — alias for eslint-check.sh
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
exec "$SCRIPT_DIR/eslint-check.sh" "$@"
