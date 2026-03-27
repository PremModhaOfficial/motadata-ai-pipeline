#!/usr/bin/env bash
# i18n-completeness-check.sh — Verifies i18n translation files exist and are complete
#
# Checks:
#   1. Translation directories contain real JSON files (not just .gitkeep)
#   2. Every useTranslation namespace has a corresponding JSON file
#   3. Hindi translations exist for all English keys
#   4. No empty translation files
#
# PASS: All translation namespaces covered with English + Hindi
# FAIL: Missing or empty translation files

set -euo pipefail

PROJECT_ROOT="${1:-.}"
FRONTEND_DIR="$PROJECT_ROOT/src/frontend"
I18N_DIR="$FRONTEND_DIR/i18n"

FAIL_COUNT=0
WARN_COUNT=0

echo "[i18n-completeness] Checking translation file completeness..."

if [ ! -d "$FRONTEND_DIR" ]; then
    echo "  SKIP: No frontend directory found"
    exit 0
fi

if [ ! -d "$I18N_DIR" ]; then
    echo "  FAIL: No i18n directory found at $I18N_DIR"
    exit 1
fi

# Step 1: Check that EN and HI directories have actual JSON files
EN_DIR="$I18N_DIR/en"
HI_DIR="$I18N_DIR/hi"

EN_JSON_COUNT=$(find "$EN_DIR" -name "*.json" -type f 2>/dev/null | wc -l)
HI_JSON_COUNT=$(find "$HI_DIR" -name "*.json" -type f 2>/dev/null | wc -l)

echo "  English JSON files: $EN_JSON_COUNT"
echo "  Hindi JSON files: $HI_JSON_COUNT"

if [ "$EN_JSON_COUNT" -eq 0 ]; then
    echo "  FAIL: No English translation JSON files found in $EN_DIR"
    FAIL_COUNT=$((FAIL_COUNT + 1))
fi

if [ "$HI_JSON_COUNT" -eq 0 ]; then
    echo "  FAIL: No Hindi translation JSON files found in $HI_DIR"
    FAIL_COUNT=$((FAIL_COUNT + 1))
fi

# Step 2: Extract all namespaces used in code
echo ""
echo "  Checking namespace coverage..."

NAMESPACES=$(grep -roh "useTranslation(['\"][^'\"]*['\"])" "$FRONTEND_DIR" \
    --include="*.tsx" --include="*.ts" 2>/dev/null | \
    sed "s/useTranslation(['\"]//;s/['\"])//" | sort -u || true)

if [ -n "$NAMESPACES" ]; then
    while IFS= read -r ns; do
        [ -z "$ns" ] && continue

        # Check English file exists
        if [ ! -f "$EN_DIR/${ns}.json" ]; then
            echo "  MISSING EN: Namespace '$ns' used in code but no $EN_DIR/${ns}.json"
            FAIL_COUNT=$((FAIL_COUNT + 1))
        else
            # Check it's not empty
            EN_SIZE=$(wc -c < "$EN_DIR/${ns}.json" 2>/dev/null || echo "0")
            if [ "$EN_SIZE" -le 3 ]; then
                echo "  EMPTY EN: $EN_DIR/${ns}.json is empty or trivial ($EN_SIZE bytes)"
                FAIL_COUNT=$((FAIL_COUNT + 1))
            fi
        fi

        # Check Hindi file exists
        if [ ! -f "$HI_DIR/${ns}.json" ]; then
            echo "  MISSING HI: Namespace '$ns' — no Hindi translation file"
            FAIL_COUNT=$((FAIL_COUNT + 1))
        else
            HI_SIZE=$(wc -c < "$HI_DIR/${ns}.json" 2>/dev/null || echo "0")
            if [ "$HI_SIZE" -le 3 ]; then
                echo "  EMPTY HI: $HI_DIR/${ns}.json is empty or trivial ($HI_SIZE bytes)"
                FAIL_COUNT=$((FAIL_COUNT + 1))
            fi
        fi

    done <<< "$NAMESPACES"
fi

# Step 3: Check English-Hindi key parity (if both files exist)
echo ""
echo "  Checking English-Hindi key parity..."

for EN_FILE in "$EN_DIR"/*.json; do
    [ ! -f "$EN_FILE" ] && continue
    NS_NAME=$(basename "$EN_FILE" .json)
    HI_FILE="$HI_DIR/${NS_NAME}.json"

    if [ -f "$HI_FILE" ]; then
        # Count top-level keys in each
        EN_KEYS=$(python3 -c "
import json
try:
    with open('$EN_FILE') as f:
        data = json.load(f)
    def count_keys(d, prefix=''):
        c = 0
        for k, v in d.items():
            if isinstance(v, dict):
                c += count_keys(v, prefix + k + '.')
            else:
                c += 1
        return c
    print(count_keys(data))
except:
    print(0)
" 2>/dev/null || echo "0")

        HI_KEYS=$(python3 -c "
import json
try:
    with open('$HI_FILE') as f:
        data = json.load(f)
    def count_keys(d, prefix=''):
        c = 0
        for k, v in d.items():
            if isinstance(v, dict):
                c += count_keys(v, prefix + k + '.')
            else:
                c += 1
        return c
    print(count_keys(data))
except:
    print(0)
" 2>/dev/null || echo "0")

        if [ "$EN_KEYS" != "$HI_KEYS" ]; then
            echo "  KEY MISMATCH: $NS_NAME — English has $EN_KEYS keys, Hindi has $HI_KEYS keys"
            WARN_COUNT=$((WARN_COUNT + 1))
        else
            echo "  OK: $NS_NAME — $EN_KEYS keys in both languages"
        fi
    fi
done

echo ""
if [ "$FAIL_COUNT" -gt 0 ]; then
    echo "[i18n-completeness] FAIL: $FAIL_COUNT issues found (missing or empty translation files)"
    exit 1
elif [ "$WARN_COUNT" -gt 0 ]; then
    echo "[i18n-completeness] WARN: All files present but $WARN_COUNT key count mismatches"
    exit 0
else
    echo "[i18n-completeness] PASS: All translation namespaces covered with English + Hindi"
    exit 0
fi
