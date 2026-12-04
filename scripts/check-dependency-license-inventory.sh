#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
MANIFEST="$ROOT/docs/release/DEPENDENCY_LICENSES.md"
if [[ ! -s "$MANIFEST" ]]; then
  printf 'ERROR: dependency license inventory is missing: %s\n' "$MANIFEST" >&2
  exit 1
fi
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

if ! awk -F '|' '
  {
    module = $2
    version = $3
    evidence = $5
    gsub(/^[[:space:]]+|[[:space:]]+$/, "", module)
    gsub(/^[[:space:]]+|[[:space:]]+$/, "", version)
    tick = sprintf("%c", 96)
    if (substr(module, 1, 1) == tick && substr(module, length(module), 1) == tick &&
        substr(version, 1, 1) == tick && substr(version, length(version), 1) == tick) {
      gsub(tick, "", module)
      if (index(evidence, "LICENSE") == 0 ||
          evidence !~ /BSD 3-Clause|MIT|Apache License 2[.]0/) {
        printf "ERROR: license evidence missing or unrecognized for %s: %s\n", module, evidence > "/dev/stderr"
        invalid = 1
      }
    }
  }
  END { if (invalid) exit 1 }
' "$MANIFEST"; then
  exit 1
fi
go list -m -f '{{.Path}} {{.Version}}' all \
  | awk 'NF == 2 && $2 != "" { print $1 " " $2 }' \
  | LC_ALL=C sort -u > "$tmp/module-graph.txt"
awk -F '|' '
  {
    module = $2
    version = $3
    gsub(/^[[:space:]]+|[[:space:]]+$/, "", module)
    gsub(/^[[:space:]]+|[[:space:]]+$/, "", version)
    tick = sprintf("%c", 96)
    if (substr(module, 1, 1) == tick && substr(module, length(module), 1) == tick &&
        substr(version, 1, 1) == tick && substr(version, length(version), 1) == tick) {
      gsub(tick, "", module)
      gsub(tick, "", version)
      print module " " version
    }
  }
' "$MANIFEST" | LC_ALL=C sort -u > "$tmp/inventory.txt"
if ! diff -u "$tmp/inventory.txt" "$tmp/module-graph.txt"; then
  printf 'ERROR: dependency license inventory does not match the current Go module graph. Update %s with the reviewed module version and license evidence.\n' "$MANIFEST" >&2
  exit 1
fi
module_count="$(wc -l < "$tmp/module-graph.txt" | tr -d '[:space:]')"
printf 'Dependency license inventory matches %s Go modules.\n' "$module_count"
