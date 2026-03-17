#!/bin/bash
# Guardrail: Verify i18n key cross-references between code and translation files
# Checks: namespace files exist, EN/HI paired, keys used in t() exist in JSON

set -euo pipefail

SRC_DIR="src/frontend"
EN_DIR="public/locales/en"
HI_DIR="public/locales/hi"
ERROR_FILE=$(mktemp)
WARN_FILE=$(mktemp)
echo "0" > "$ERROR_FILE"
echo "0" > "$WARN_FILE"

increment_errors() {
  local current
  current=$(cat "$ERROR_FILE")
  echo $((current + 1)) > "$ERROR_FILE"
}

increment_warnings() {
  local current
  current=$(cat "$WARN_FILE")
  echo $((current + 1)) > "$WARN_FILE"
}

# Check translation directories exist
if [ ! -d "$EN_DIR" ]; then
  echo "WARN: English locale directory $EN_DIR not found — skipping i18n check"
  echo "PASS: (skipped — no translation files)"
  rm -f "$ERROR_FILE" "$WARN_FILE"
  exit 0
fi

# Check source directory exists
if [ ! -d "$SRC_DIR" ]; then
  echo "PASS: Source directory $SRC_DIR does not exist yet"
  rm -f "$ERROR_FILE" "$WARN_FILE"
  exit 0
fi

echo "Checking i18n key usage..."

# 1. Extract all useTranslation('namespace') calls
USED_NAMESPACES=$(grep -rhoE "useTranslation\(['\"][^'\"]+['\"]" "$SRC_DIR" --include="*.ts" --include="*.tsx" 2>/dev/null | \
  sed "s/useTranslation(['\"]//;s/['\"]$//" | sort -u || true)

# 2. Verify each namespace has a corresponding JSON file
if [ -n "$USED_NAMESPACES" ]; then
  while IFS= read -r ns; do
    if [ ! -f "$EN_DIR/$ns.json" ]; then
      echo "ERROR: Namespace '$ns' used in useTranslation() but $EN_DIR/$ns.json does not exist"
      increment_errors
    fi
  done <<< "$USED_NAMESPACES"
fi

# 3. Extract all t() keys and verify they exist in JSON files
USED_KEYS=$(grep -rhoE "t\(['\"][^'\"]+['\"]" "$SRC_DIR" --include="*.ts" --include="*.tsx" 2>/dev/null | \
  sed "s/t(['\"]//;s/['\"]$//" | sort -u || true)

if [ -n "$USED_KEYS" ]; then
  while IFS= read -r key; do
    # Handle namespaced keys: 'namespace:path.to.key'
    if echo "$key" | grep -q ':'; then
      NS=$(echo "$key" | cut -d: -f1)
      KEY_PATH=$(echo "$key" | cut -d: -f2-)
    else
      NS=""
      KEY_PATH="$key"
    fi

    TOP_KEY=$(echo "$KEY_PATH" | cut -d. -f1)

    if [ -n "$NS" ] && [ -f "$EN_DIR/$NS.json" ]; then
      if ! grep -q "\"$TOP_KEY\"" "$EN_DIR/$NS.json" 2>/dev/null; then
        echo "ERROR: Key '$key' — top-level key '$TOP_KEY' not found in $EN_DIR/$NS.json"
        increment_errors
      fi
    elif [ -z "$NS" ]; then
      # No namespace prefix — search all JSON files
      FOUND=0
      for f in "$EN_DIR"/*.json; do
        if [ -f "$f" ] && grep -q "\"$TOP_KEY\"" "$f" 2>/dev/null; then
          FOUND=1
          break
        fi
      done
      if [ "$FOUND" -eq 0 ]; then
        echo "WARN: Key '$key' — top-level key '$TOP_KEY' not found in any $EN_DIR/*.json"
        increment_warnings
      fi
    fi
  done <<< "$USED_KEYS"
fi

# 4. Verify English and Hindi JSON files are paired
EN_FILES=$(find "$EN_DIR" -name "*.json" -exec basename {} \; 2>/dev/null | sort || true)
if [ -d "$HI_DIR" ]; then
  for f in $EN_FILES; do
    if [ ! -f "$HI_DIR/$f" ]; then
      echo "ERROR: English translation $EN_DIR/$f has no Hindi counterpart at $HI_DIR/$f"
      increment_errors
    fi
  done
else
  if [ -n "$EN_FILES" ]; then
    echo "ERROR: Hindi locale directory $HI_DIR not found but English translations exist"
    increment_errors
  fi
fi

# 5. Summary
TOTAL_KEYS=$(echo "$USED_KEYS" | grep -c . 2>/dev/null || echo 0)
TOTAL_NS=$(echo "$USED_NAMESPACES" | grep -c . 2>/dev/null || echo 0)
EN_COUNT=$(echo "$EN_FILES" | grep -c . 2>/dev/null || echo 0)
ERRORS=$(cat "$ERROR_FILE")
WARNINGS=$(cat "$WARN_FILE")
rm -f "$ERROR_FILE" "$WARN_FILE"

echo "i18n Summary: $TOTAL_KEYS keys used, $TOTAL_NS namespaces, $EN_COUNT translation files, $WARNINGS warnings"

if [ "$ERRORS" -gt 0 ]; then
  echo "FAIL: $ERRORS i18n validation error(s) found"
  exit 1
fi

echo "PASS: i18n key cross-references validated"
exit 0
