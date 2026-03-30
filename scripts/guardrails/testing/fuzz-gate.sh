#!/usr/bin/env bash
set -euo pipefail
echo "=== Fuzz Test Gate ==="
cd "$(git rev-parse --show-toplevel)/src" 2>/dev/null || cd src 2>/dev/null || { echo "SKIP: src/ directory not found"; exit 0; }
FUZZ_TIME="${FUZZ_TIME:-60s}"
echo "Running fuzz tests for ${FUZZ_TIME}..."
FAIL=0
FUZZ_TARGETS=$(grep -rl 'func Fuzz' . --include='*_test.go' 2>/dev/null | head -20)
if [ -z "$FUZZ_TARGETS" ]; then echo "SKIP: No fuzz targets found"; exit 0; fi
for file in $FUZZ_TARGETS; do
  dir=$(dirname "$file")
  funcs=$(grep -oP 'func (Fuzz\w+)' "$file" | awk '{print $2}')
  for func in $funcs; do
    echo "Fuzzing $func in $dir..."
    go test -tags fuzz -fuzz="^${func}$" -fuzztime="$FUZZ_TIME" "$dir" 2>&1 || { echo "FAIL: Fuzz crash in $func"; FAIL=1; }
  done
done
if [ $FAIL -eq 1 ]; then echo "FAIL: Fuzz gate failed"; exit 1; fi
echo "PASS: Fuzz gate passed"
exit 0
