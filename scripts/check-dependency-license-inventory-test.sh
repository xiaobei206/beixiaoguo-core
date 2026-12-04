#!/usr/bin/env bash
set -euo pipefail
SOURCE_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
repo="$tmp/repo"
mkdir -p "$repo/scripts" "$repo/docs/release" "$repo/bin"
cp "$SOURCE_ROOT/scripts/check-dependency-license-inventory.sh" "$repo/scripts/"
cp "$SOURCE_ROOT/docs/release/DEPENDENCY_LICENSES.md" "$repo/docs/release/"
cat > "$repo/bin/go" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
if [[ "$*" != "list -m -f {{.Path}} {{.Version}} all" ]]; then
  printf 'unexpected fake go invocation: %s\n' "$*" >&2
  exit 64
fi
cat "$FAKE_GO_MODULES"
EOF
chmod +x "$repo/bin/go"
run_check() {
  (cd "$repo" && PATH="$repo/bin:$PATH" FAKE_GO_MODULES="$MODULES_FILE" bash scripts/check-dependency-license-inventory.sh)
}
expect_failure() {
  local label="$1"
  local expected="$2"
  local output
  if output="$(run_check 2>&1)"; then
    printf 'FAIL: %s unexpectedly passed\n%s\n' "$label" "$output" >&2
    exit 1
  fi
  if ! printf '%s\n' "$output" | grep -Fq "$expected"; then
    printf 'FAIL: %s failed for the wrong reason\nExpected: %s\nOutput:\n%s\n' "$label" "$expected" "$output" >&2
    exit 1
  fi
  printf 'PASS: %s\n' "$label"
}
MODULES_FILE="$tmp/current-modules.txt"
cat > "$MODULES_FILE" <<'EOF'
github.com/google/go-cmp v0.6.0
github.com/yuin/goldmark v1.4.13
golang.org/x/exp/shiny v0.0.0-20261113113407-e3970619a1a4
golang.org/x/image v0.48.0
golang.org/x/mobile v0.0.0-20261202152028-1141fba19917
golang.org/x/mod v0.43.0
golang.org/x/net v0.63.0
golang.org/x/sync v0.25.0
golang.org/x/sys v0.50.0
golang.org/x/telemetry v0.0.0-20261116191925-e77a43154acb
golang.org/x/tools v0.53.0
golang.org/x/tools/go/expect v0.1.1-deprecated
golang.org/x/tools/go/packages/packagestest v0.1.1-deprecated
EOF
if ! run_check; then
  printf 'FAIL: exact module inventory was rejected\n' >&2
  exit 1
fi
MODULES_FILE="$tmp/missing-module.txt"
grep -v '^golang.org/x/tools ' "$tmp/current-modules.txt" > "$MODULES_FILE"
expect_failure "missing dependency entry" "dependency license inventory does not match"
MODULES_FILE="$tmp/stale-module.txt"
cat "$tmp/current-modules.txt" > "$MODULES_FILE"
printf 'example.invalid/stale v9.9.9\n' >> "$MODULES_FILE"
expect_failure "unreviewed dependency added to graph" "dependency license inventory does not match"
cp "$repo/docs/release/DEPENDENCY_LICENSES.md" "$tmp/inventory-good.md"
sed 's/ — MIT/ — UNKNOWN/' "$tmp/inventory-good.md" > "$repo/docs/release/DEPENDENCY_LICENSES.new"
mv "$repo/docs/release/DEPENDENCY_LICENSES.new" "$repo/docs/release/DEPENDENCY_LICENSES.md"
expect_failure "unrecognized license label" "license evidence missing or unrecognized for github.com/yuin/goldmark"
cp "$tmp/inventory-good.md" "$repo/docs/release/DEPENDENCY_LICENSES.md"

printf 'Dependency license inventory regression tests passed.\n'
