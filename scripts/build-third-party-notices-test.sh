#!/usr/bin/env bash
set -euo pipefail
SOURCE_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
fixture="$tmp/repo"
mkdir -p "$fixture/scripts" "$fixture/third_party/licenses" "$fixture/internal/v103sign" "$fixture/internal/v103media"
cp "$SOURCE_ROOT/scripts/build-third-party-notices.sh" "$fixture/scripts/"
cp -R "$SOURCE_ROOT/third_party/licenses/." "$fixture/third_party/licenses/"
cp "$SOURCE_ROOT/internal/v103sign/LICENSE" "$fixture/internal/v103sign/LICENSE"
cp "$SOURCE_ROOT/internal/v103media/LICENSE" "$fixture/internal/v103media/LICENSE"
(cd "$fixture" && bash scripts/build-third-party-notices.sh "$tmp/notices.txt")
for expected in \
  'Go standard library and runtime' \
  'github.com/google/go-cmp' \
  'github.com/yuin/goldmark' \
  'golang.org/x/tools/go/expect' \
  'golang.org/x/tools/go/packages/packagestest' \
  'internal/v103sign' \
  'internal/v103media' \
  'Apache License' \
  'MIT License' \
  'BSD 3-Clause'; do
  if ! grep -Fq "$expected" "$tmp/notices.txt"; then
    printf 'FAIL: generated notices do not include %q\n' "$expected" >&2
    exit 1
  fi
done
(cd "$fixture" && bash scripts/build-third-party-notices.sh "$tmp/notices-second.txt")
cmp "$tmp/notices.txt" "$tmp/notices-second.txt"
printf 'PASS: notice generation is complete and deterministic\n'
rm "$fixture/third_party/licenses/goldmark/LICENSE"
if output="$(cd "$fixture" && bash scripts/build-third-party-notices.sh "$tmp/notices-missing.txt" 2>&1)"; then
  printf 'FAIL: notice generation succeeded after a required license snapshot was removed\n' >&2
  exit 1
fi
if ! printf '%s\n' "$output" | grep -Fq 'required license text missing: third_party/licenses/goldmark/LICENSE'; then
  printf 'FAIL: missing license was rejected for the wrong reason\n%s\n' "$output" >&2
  exit 1
fi
printf 'PASS: missing license snapshot is rejected\n'
printf 'Third-party notice regression tests passed.\n'
