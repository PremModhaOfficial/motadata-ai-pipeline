#!/usr/bin/env bash
set -euo pipefail
echo "=== Baseline Comparator ==="
BASELINES=".feedback/learning/baselines/quality-baselines.json"
TELEMETRY=".feedback/metrics/agent-telemetry.jsonl"

if [ ! -f "$BASELINES" ]; then
  echo "INFO: No baselines found — first run, nothing to compare"
  exit 0
fi
if [ ! -f "$TELEMETRY" ]; then
  echo "INFO: No telemetry data found"
  exit 0
fi

echo "Comparing current run against baselines..."
python3 -c "
import json

baselines = {}
with open('$BASELINES') as f:
    for item in json.load(f):
        baselines[item['agent']] = item

regressions = []
improvements = []

# Get latest telemetry per agent
latest = {}
with open('$TELEMETRY') as f:
    for line in f:
        line = line.strip()
        if not line: continue
        entry = json.loads(line)
        latest[entry['agent']] = entry

for agent, data in latest.items():
    score = data.get('metrics', {}).get('quality_score', 0)
    if agent in baselines:
        baseline = baselines[agent]['baseline_quality_score']
        delta = score - baseline
        if delta < -0.1:
            regressions.append((agent, baseline, score, delta))
            print(f'  REGRESSION: {agent} — {baseline:.2f} → {score:.2f} ({delta:+.2f})')
        elif delta > 0.05:
            improvements.append((agent, baseline, score, delta))
            print(f'  IMPROVED: {agent} — {baseline:.2f} → {score:.2f} ({delta:+.2f})')
        else:
            print(f'  STABLE: {agent} — {baseline:.2f} → {score:.2f} ({delta:+.2f})')

if regressions:
    print(f'\nWARN: {len(regressions)} agent(s) regressed >10%')
else:
    print('\nPASS: No significant regressions detected')
" 2>/dev/null || echo "WARN: Python analysis failed"
