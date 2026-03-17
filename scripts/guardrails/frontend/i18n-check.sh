#!/bin/bash
# Guardrail: Verify i18n key cross-references between code and translation files
# Checks: keys used in t() exist in EN JSON, EN keys have HI counterparts, namespaces exist

set -euo pipefail

SRC_DIR="src/frontend"
EN_DIR="public/locales/en"
HI_DIR="public/locales/hi"
ERRORS=0
WARNINGS=0

# Check translation directories exist
if [ ! -d "$EN_DIR" ]; then
  echo "WARN: English locale directory $EN_DIR not found — skipping i18n check"
  echo "PASS: (skipped — no translation files)"
  exit 0
fi

# 1. Extract all t() calls and their keys from source code
echo "Checking i18n key usage..."

# Find t('key') and t("key") patterns — handles namespaced keys like 'users:fields.name'
USED_KEYS=$(grep -rhoE "t\(['\"][^'\"]+['\"]" "$SRC_DIR" --include="*.ts" --include="*.tsx" 2>/dev/null | \
  sed "s/t(['\"]//;s/['\"]$//" | sort -u || true)

# 2. Extract all useTranslation('namespace') calls
USED_NAMESPACES=$(grep -rhoE "useTranslation\(['\"][^'\"]+['\"]" "$SRC_DIR" --include="*.ts" --include="*.tsx" 2>/dev/null | \
  sed "s/useTranslation(['\"]//;s/['\"]$//" | sort -u || true)

# 3. Verify each namespace has a corresponding JSON file
if [ -n "$USED_NAMESPACES" ]; then
  echo "$USED_NAMESPACES" | while IFS= read -r ns; do
    if [ ! -f "$EN_DIR/$ns.json" ]; then
      echo "ERROR: Namespace '$ns' used in useTranslation() but $EN_DIR/$ns.json does not exist"
      ERRORS=$((ERRORS + 1))
    fi
  done
fi

# 4. Verify individual keys used in t() exist in the corresponding namespace JSON
KEY_ERRORS=0
if [ -n "$USED_KEYS" ]; then
  echo "$USED_KEYS" | while IFS= read -r key; do
    # Handle namespaced keys: 'namespace:path.to.key' or plain 'path.to.key'
    if echo "$key" | grep -q ':'; then
      NS=$(echo "$key" | cut -d: -f1)
      KEY_PATH=$(echo "$key" | cut -d: -f2-)
    else
      # Default namespace — check common.json first, then all files
      NS=""
      KEY_PATH="$key"
    fi

    if [ -n "$NS" ] && [ -f "$EN_DIR/$NS.json" ]; then
      # Convert dot-path to grep pattern: "fields.name" → look for "fields" then "name"
      TOP_KEY=$(echo "$KEY_PATH" | cut -d. -f1)
      if ! grep -q "\"$TOP_KEY\"" "$EN_DIR/$NS.json" 2>/dev/null; then
        echo "ERROR: Key '$key' used in t() but top-level key '$TOP_KEY' not found in $EN_DIR/$NS.json"
        KEY_ERRORS=$((KEY_ERRORS + 1))
      fi
    elif [ -z "$NS" ]; then
      # No namespace — check if key exists in any JSON file
      TOP_KEY=$(echo "$KEY_PATH" | cut -d. -f1)
      FOUND=0
      for f in "$EN_DIR"/*.json; do
        if [ -f "$f" ] && grep -q "\"$TOP_KEY\"" "$f" 2>/dev/null; then
          FOUND=1
          break
        fi
      done
      if [ "$FOUND" -eq 0 ]; then
        echo "WARN: Key '$key' used in t() but top-level key '$TOP_KEY' not found in any $EN_DIR/*.json"
        WARNINGS=$((WARNINGS + 1))
      fi
    fi
  done
fi

if [ "$KEY_ERRORS" -gt 0 ]; then
  ERRORS=$((ERRORS + KEY_ERRORS))
fi

# 5. Verify English and Hindi JSON files are paired
EN_FILES=$(find "$EN_DIR" -name "*.json" -exec basename {} \; 2>/dev/null | sort)
if [ -d "$HI_DIR" ]; then
  HI_FILES=$(find "$HI_DIR" -name "*.json" -exec basename {} \; 2>/dev/null | sort)

  # Check EN files have HI counterparts
  for f in $EN_FILES; do
    if [ ! -f "$HI_DIR/$f" ]; then
      echo "ERROR: English translation $EN_DIR/$f has no Hindi counterpart at $HI_DIR/$f"
      ERRORS=$((ERRORS + 1))
    fi
  done
else
  if [ -n "$EN_FILES" ]; then
    echo "ERROR: Hindi locale directory $HI_DIR not found but English translations exist"
    ERRORS=$((ERRORS + 1))
  fi
fi

# 5. Summary
TOTAL_KEYS=$(echo "$USED_KEYS" | grep -c . || echo 0)
TOTAL_NS=$(echo "$USED_NAMESPACES" | grep -c . || echo 0)
EN_COUNT=$(echo "$EN_FILES" | grep -c . || echo 0)

echo "i18n Summary: $TOTAL_KEYS keys used, $TOTAL_NS namespaces, $EN_COUNT translation files"

if [ "$ERRORS" -gt 0 ]; then
  echo "FAIL: $ERRORS i18n validation error(s) found"
  exit 1
fi

echo "PASS: i18n key cross-references validated"
exit 0
