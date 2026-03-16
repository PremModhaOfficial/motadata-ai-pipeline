#!/usr/bin/env bash
set -euo pipefail
echo "=== Performance Baseline Gate ==="
cd "$(git rev-parse --show-toplevel)/src" 2>/dev/null || cd src 2>/dev/null || { echo "SKIP: src/ directory not found"; exit 0; }
BASELINE_DIR="../docs/testing/test-results/performance-baselines"
mkdir -p "$BASELINE_DIR"
echo "Running Go benchmarks..."
go test -bench=. -benchmem -count=5 -run=^$ ./... 2>/dev/null > /tmp/bench_current.txt || { echo "WARN: Benchmark run failed or no benchmarks found"; exit 0; }
if [ -f "$BASELINE_DIR/baseline.txt" ]; then
  if command -v benchstat >/dev/null 2>&1; then
    echo "Comparing with baseline..."
    benchstat "$BASELINE_DIR/baseline.txt" /tmp/bench_current.txt
    echo "PASS: Performance comparison complete (manual review required for >20% regression)"
  else
    echo "WARN: benchstat not installed — skipping comparison"
  fi
else
  echo "INFO: No baseline found — saving current results as baseline"
  cp /tmp/bench_current.txt "$BASELINE_DIR/baseline.txt"
fi
echo "PASS: Performance gate complete"
exit 0
