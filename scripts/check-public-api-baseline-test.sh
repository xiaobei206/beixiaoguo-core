#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
fixture="$tmp/repo"
mkdir -p "$fixture/scripts" "$fixture/docs/release/api-baselines"
cp "$ROOT/scripts/check-public-api-baseline.sh" "$fixture/scripts/"
printf "stable api\n" > "$fixture/docs/release/api-baselines/PUBLIC-API.txt"
printf "stable api\n" > "$tmp/candidate.txt"
if ! (cd "$fixture" && bash scripts/check-public-api-baseline.sh "$tmp/candidate.txt"); then
  printf 'FAIL: matching API snapshot was rejected\n' >&2
  exit 1
fi
printf "new api\n" > "$tmp/candidate.txt"
if output="$(cd "$fixture" && bash scripts/check-public-api-baseline.sh "$tmp/candidate.txt" 2>&1)"; then
  printf 'FAIL: changed API snapshot unexpectedly passed\n%s\n' "$output" >&2
  exit 1
fi
if ! printf "%s\n" "$output" | grep -Fq "public Go/mobile API differs"; then
  printf 'FAIL: API drift was rejected for the wrong reason\n%s\n' "$output" >&2
  exit 1
fi
printf 'PASS: API drift is rejected\n'
rm "$fixture/docs/release/api-baselines/PUBLIC-API.txt"
if output="$(cd "$fixture" && bash scripts/check-public-api-baseline.sh "$tmp/candidate.txt" 2>&1)"; then
  printf 'FAIL: missing API baseline unexpectedly passed\n' >&2
  exit 1
fi
if ! printf "%s\n" "$output" | grep -Fq "committed public API baseline is missing"; then
  printf 'FAIL: missing baseline was rejected for the wrong reason\n%s\n' "$output" >&2
  exit 1
fi
printf 'PASS: missing API baseline is rejected\n'
printf 'Public API baseline regression tests passed.\n'
