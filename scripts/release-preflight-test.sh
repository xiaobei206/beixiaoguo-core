#!/usr/bin/env bash
set -euo pipefail

source_root="$(cd "$(dirname "$0")/.." && pwd)"
tmp_root="$(mktemp -d)"
trap 'rm -rf "$tmp_root"' EXIT

prepare_repo() {
  REPO="$tmp_root/$1"
  mkdir -p "$REPO/scripts" "$REPO/docs/release/api-baselines" "$REPO/bin"
  cp "$source_root/scripts/release-preflight.sh" "$REPO/scripts/release-preflight.sh"
  cat > "$REPO/scripts/check-dependency-license-inventory.sh" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
printf 'dependency inventory\n' >> "$GO_LOG"
EOF
  chmod +x "$REPO/scripts/check-dependency-license-inventory.sh"
  cat > "$REPO/scripts/check-public-api-baseline.sh" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
printf 'public API baseline\n' >> "$GO_LOG"
EOF
  chmod +x "$REPO/scripts/check-public-api-baseline.sh"
  printf '# test API baseline\n' > "$REPO/docs/release/api-baselines/PUBLIC-API.txt"
  printf 'test-only license placeholder\n' > "$REPO/LICENSE"
  printf 'module example.invalid/release-test\n\ngo 1.26.0\n' > "$REPO/go.mod"
  printf '# test README\n' > "$REPO/README.md"
  printf '# test release readiness\n' > "$REPO/docs/M6_RELEASE_READINESS.md"
  printf '# test roadmap\n' > "$REPO/docs/ROADMAP.md"
  printf '# test toolchain\n' > "$REPO/docs/TOOLCHAIN.md"
  printf '# test dependency license inventory\n' > "$REPO/docs/release/DEPENDENCY_LICENSES.md"
  printf '# test public API baseline\n' > "$REPO/docs/release/PUBLIC_API.md"
  cat > "$REPO/docs/release/ACCEPTANCE.md" <<'EOF'
ROOT_LICENSE=PASS
DEPENDENCY_LICENSES=PASS
API_FREEZE=PASS
M2_REVIEW=PASS
M3_REVIEW=PASS
M4_REVIEW=PASS
M5_APP_INTEGRATION=PASS
LIVE_PROTOCOL=PASS
ANDROID_DEVICE=PASS
IOS_DEVICE=PASS
TV_DEVICE=PASS
OWNER_SIGNOFF=PASS
EOF
  cat > "$REPO/bin/go" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
printf '%s\n' "$*" >> "$GO_LOG"
EOF
  chmod +x "$REPO/bin/go"
  git -C "$REPO" init -q
  git -C "$REPO" config user.name "Release preflight test"
  git -C "$REPO" config user.email "release-test@example.invalid"
  git -C "$REPO" add .
  git -C "$REPO" commit -qm "test fixture baseline"
  SHA="$(git -C "$REPO" rev-parse HEAD)"
  LOG="$tmp_root/$1-go.log"
}

run_preflight() {
  local version="$1"
  local sha="$2"
  (cd "$REPO" && PATH="$REPO/bin:$PATH" GO_LOG="$LOG" RELEASE_VERSION="$version" RELEASE_SHA="$sha" bash scripts/release-preflight.sh)
}

expect_blocked() {
  local label="$1"
  local expected="$2"
  shift 2
  local output
  if output="$("$@" 2>&1)"; then
    printf 'FAIL: %s unexpectedly passed\n%s\n' "$label" "$output" >&2
    exit 1
  fi
  if ! printf '%s\n' "$output" | grep -Fq "$expected"; then
    printf 'FAIL: %s failed for the wrong reason; expected %q\n%s\n' "$label" "$expected" "$output" >&2
    exit 1
  fi
  printf 'PASS: %s\n' "$label"
}

prepare_repo invalid-version
expect_blocked "invalid semantic version" "RELEASE_VERSION must be a semantic version" run_preflight "latest" "$SHA"

prepare_repo invalid-sha
expect_blocked "invalid commit SHA" "RELEASE_SHA must be a full 40-character lowercase commit SHA" run_preflight "v1.2.3" "abc"

prepare_repo mismatched-sha
expect_blocked "candidate SHA differs from HEAD" "RELEASE_SHA does not match HEAD" run_preflight "v1.2.3" "0000000000000000000000000000000000000000"

prepare_repo dirty-tree
printf 'dirty\n' > "$REPO/untracked.txt"
expect_blocked "dirty working tree" "working tree is not clean" run_preflight "v1.2.3" "$SHA"

prepare_repo existing-tag
git -C "$REPO" tag v1.2.3
expect_blocked "existing local tag" "tag v1.2.3 already exists" run_preflight "v1.2.3" "$SHA"

prepare_repo pending-gate
sed 's/^OWNER_SIGNOFF=PASS$/OWNER_SIGNOFF=PENDING/' "$REPO/docs/release/ACCEPTANCE.md" > "$REPO/docs/release/ACCEPTANCE.new"
mv "$REPO/docs/release/ACCEPTANCE.new" "$REPO/docs/release/ACCEPTANCE.md"
git -C "$REPO" add docs/release/ACCEPTANCE.md
git -C "$REPO" commit -qm "leave owner gate pending"
SHA="$(git -C "$REPO" rev-parse HEAD)"
expect_blocked "pending acceptance gate" "release acceptance gate is not PASS: OWNER_SIGNOFF" run_preflight "v1.2.3" "$SHA"

prepare_repo missing-gate
sed '/^TV_DEVICE=PASS$/d' "$REPO/docs/release/ACCEPTANCE.md" > "$REPO/docs/release/ACCEPTANCE.new"
mv "$REPO/docs/release/ACCEPTANCE.new" "$REPO/docs/release/ACCEPTANCE.md"
git -C "$REPO" add docs/release/ACCEPTANCE.md
git -C "$REPO" commit -qm "remove required TV gate"
SHA="$(git -C "$REPO" rev-parse HEAD)"
expect_blocked "missing acceptance gate" "release acceptance gate must appear exactly once: TV_DEVICE" run_preflight "v1.2.3" "$SHA"

prepare_repo duplicate-gate
printf '%s\n' 'OWNER_SIGNOFF=PENDING' >> "$REPO/docs/release/ACCEPTANCE.md"
git -C "$REPO" add docs/release/ACCEPTANCE.md
git -C "$REPO" commit -qm "duplicate owner gate with conflicting value"
SHA="$(git -C "$REPO" rev-parse HEAD)"
expect_blocked "duplicate conflicting acceptance gate" "release acceptance gate must appear exactly once: OWNER_SIGNOFF" run_preflight "v1.2.3" "$SHA"

prepare_repo missing-license
rm "$REPO/LICENSE"
git -C "$REPO" add -u LICENSE
git -C "$REPO" commit -qm "remove required root license"
SHA="$(git -C "$REPO" rev-parse HEAD)"
expect_blocked "missing root license" "required release file is missing or empty: LICENSE" run_preflight "v1.2.3" "$SHA"

prepare_repo missing-api-doc
rm "$REPO/docs/release/PUBLIC_API.md"
git -C "$REPO" add -u docs/release/PUBLIC_API.md
git -C "$REPO" commit -qm "remove required API review document"
SHA="$(git -C "$REPO" rev-parse HEAD)"
expect_blocked "missing public API review document" "required release file is missing or empty: docs/release/PUBLIC_API.md" run_preflight "v1.2.3" "$SHA"

prepare_repo missing-api-baseline
rm "$REPO/docs/release/api-baselines/PUBLIC-API.txt"
git -C "$REPO" add -u docs/release/api-baselines/PUBLIC-API.txt
git -C "$REPO" commit -qm "remove required public API baseline"
SHA="$(git -C "$REPO" rev-parse HEAD)"
expect_blocked "missing public API baseline" "required release file is missing or empty: docs/release/api-baselines/PUBLIC-API.txt" run_preflight "v1.2.3" "$SHA"

prepare_repo dependency-inventory-failure
cat > "$REPO/scripts/check-dependency-license-inventory.sh" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
printf 'ERROR: dependency license inventory does not match the current Go module graph.\\n' >&2
exit 1
EOF
chmod +x "$REPO/scripts/check-dependency-license-inventory.sh"
git -C "$REPO" add scripts/check-dependency-license-inventory.sh
git -C "$REPO" commit -qm "replace dependency inventory checker with failing fixture"
SHA="$(git -C "$REPO" rev-parse HEAD)"
expect_blocked "dependency inventory mismatch" "dependency license inventory does not match the current Go module graph" run_preflight "v1.2.3" "$SHA"
if [[ -s "$LOG" ]]; then
  printf 'FAIL: preflight continued to Go checks after dependency inventory failure\\n' >&2
  cat "$LOG" >&2
  exit 1
fi

prepare_repo public-api-baseline-failure
cat > "$REPO/scripts/check-public-api-baseline.sh" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
printf 'ERROR: public Go/mobile API differs from the committed compatibility baseline.\n' >&2
exit 1
EOF
chmod +x "$REPO/scripts/check-public-api-baseline.sh"
git -C "$REPO" add scripts/check-public-api-baseline.sh
git -C "$REPO" commit -qm "replace API checker with failing fixture"
SHA="$(git -C "$REPO" rev-parse HEAD)"
expect_blocked "public API baseline mismatch" "public Go/mobile API differs from the committed compatibility baseline" run_preflight "v1.2.3" "$SHA"
expected_before_api="$(printf '%s\n' 'dependency inventory')"
actual_before_api="$(cat "$LOG")"
if [[ "$actual_before_api" != "$expected_before_api" ]]; then
  printf 'FAIL: preflight continued beyond the API gate\nexpected:\n%s\nactual:\n%s\n' "$expected_before_api" "$actual_before_api" >&2
  exit 1
fi

prepare_repo positive
run_preflight "v1.2.3" "$SHA"
expected_commands="$(printf '%s\n' 'dependency inventory' 'public API baseline' 'mod verify' 'vet ./...' 'test ./...' 'test -race ./...' 'build ./...')"
actual_commands="$(cat "$LOG")"
if [[ "$actual_commands" != "$expected_commands" ]]; then
  printf 'FAIL: successful preflight ran unexpected Go commands\nexpected:\n%s\nactual:\n%s\n' "$expected_commands" "$actual_commands" >&2
  exit 1
fi
if git -C "$REPO" show-ref --verify --quiet refs/tags/v1.2.3; then
  printf 'FAIL: preflight must never create a tag\n' >&2
  exit 1
fi
printf 'PASS: all gates accepted and all Go checks invoked; no tag created\n'
printf 'Release preflight regression tests passed.\n'
