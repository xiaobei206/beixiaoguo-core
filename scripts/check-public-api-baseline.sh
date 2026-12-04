#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
BASELINE="$ROOT/docs/release/api-baselines/PUBLIC-API.txt"
candidate="${1:-}"

if [[ ! -s "$BASELINE" ]]; then
  printf 'ERROR: committed public API baseline is missing: %s\n' "$BASELINE" >&2
  exit 1
fi

tmp=""
if [[ -z "$candidate" ]]; then
  tmp="$(mktemp)"
  trap 'rm -f "$tmp"' EXIT
  {
    printf '# Root Go Core API\n\n'
    GOOS=linux GOARCH=amd64 go doc github.com/xiaobei206/beixiaoguo-core
    printf '\n# Mobile bindings API\n\n'
    GOOS=linux GOARCH=amd64 go doc github.com/xiaobei206/beixiaoguo-core/bindings/mobile
  } > "$tmp"
  candidate="$tmp"
fi

if [[ ! -s "$candidate" ]]; then
  printf 'ERROR: candidate public API snapshot is missing or empty: %s\n' "$candidate" >&2
  exit 1
fi

if ! diff -u "$BASELINE" "$candidate"; then
  printf 'ERROR: public Go/mobile API differs from the committed compatibility baseline. Review the diff and update the baseline only after explicit API review.\n' >&2
  exit 1
fi

printf 'Public Go/mobile API matches the committed compatibility baseline.\n'
