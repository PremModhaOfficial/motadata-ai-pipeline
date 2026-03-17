#!/usr/bin/env bash
set -euo pipefail
echo "=== Pattern Detector ==="
BACKPATCH=".feedback/learning/backpatch-log.jsonl"
DEFECTS="docs/testing/defects/defect-log.jsonl"

if [ ! -f "$BACKPATCH" ] && [ ! -f "$DEFECTS" ]; then
  echo "SKIP: No backpatch or defect data found"
  exit 0
fi

echo "Detecting recurring patterns..."
python3 -c "
import json
from collections import Counter

# Analyze defect categories
categories = Counter()
services = Counter()
root_causes = Counter()
origin_phases = Counter()

if __import__('os').path.exists('$BACKPATCH'):
    with open('$BACKPATCH') as f:
        for line in f:
            line = line.strip()
            if not line: continue
            entry = json.loads(line)
            origin_phases[entry.get('root_cause_phase', 'unknown')] += 1
            root_causes[entry.get('root_cause', 'unknown')[:80]] += 1

if __import__('os').path.exists('$DEFECTS'):
    with open('$DEFECTS') as f:
        for line in f:
            line = line.strip()
            if not line: continue
            entry = json.loads(line)
            categories[entry.get('category', 'unknown')] += 1
            services[entry.get('service', 'unknown')] += 1

if categories:
    print('Defect Categories:')
    for cat, count in categories.most_common(5):
        print(f'  {cat}: {count}')
if services:
    print('Most-Affected Services:')
    for svc, count in services.most_common(5):
        print(f'  {svc}: {count}')
if origin_phases:
    print('Defect Origin Phases:')
    for phase, count in origin_phases.most_common():
        print(f'  {phase}: {count}')
if root_causes:
    print('Top Root Causes:')
    for cause, count in root_causes.most_common(5):
        print(f'  [{count}x] {cause}')

if not any([categories, services, origin_phases, root_causes]):
    print('No patterns detected (empty data)')
" 2>/dev/null || echo "WARN: Pattern analysis failed"
echo "PASS: Pattern detection complete"
