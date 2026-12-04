#!/usr/bin/env bash
set -euo pipefail

ROOT="$(git rev-parse --show-toplevel)"
cd "$ROOT"

failures=()
fail() { failures+=("$1"); }

: "${RELEASE_VERSION:?Set RELEASE_VERSION, for example v1.0.0}"
: "${RELEASE_SHA:?Set RELEASE_SHA to the exact reviewed commit SHA}"

if [[ ! "$RELEASE_VERSION" =~ ^v?[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  fail "RELEASE_VERSION must be a semantic version such as v1.0.0"
fi
if [[ ! "$RELEASE_SHA" =~ ^[0-9a-f]{40}$ ]]; then
  fail "RELEASE_SHA must be a full 40-character lowercase commit SHA"
fi

head_sha="$(git rev-parse HEAD)"
if [[ "$RELEASE_SHA" != "$head_sha" ]]; then
  fail "RELEASE_SHA does not match HEAD ($head_sha)"
fi

if [[ -n "$(git status --porcelain)" ]]; then
  fail "working tree is not clean"
fi

tag_version="$RELEASE_VERSION"
if [[ "$tag_version" != v* ]]; then
  tag_version="v$tag_version"
fi
tag="refs/tags/$tag_version"
if git show-ref --verify --quiet "$tag"; then
  fail "tag $RELEASE_VERSION already exists; preflight will not overwrite it"
fi

for file in LICENSE go.mod README.md docs/M6_RELEASE_READINESS.md docs/ROADMAP.md docs/TOOLCHAIN.md docs/release/ACCEPTANCE.md docs/release/DEPENDENCY_LICENSES.md docs/release/PUBLIC_API.md docs/release/api-baselines/PUBLIC-API.txt scripts/check-dependency-license-inventory.sh scripts/check-public-api-baseline.sh; do
  if [[ ! -s "$file" ]]; then
    fail "required release file is missing or empty: $file"
  fi
done

acceptance="docs/release/ACCEPTANCE.md"
required_gates=(
  ROOT_LICENSE
  DEPENDENCY_LICENSES
  API_FREEZE
  M2_REVIEW
  M3_REVIEW
  M4_REVIEW
  M5_APP_INTEGRATION
  LIVE_PROTOCOL
  ANDROID_DEVICE
  IOS_DEVICE
  TV_DEVICE
  OWNER_SIGNOFF
)

if [[ -s "$acceptance" ]]; then
  for gate in "${required_gates[@]}"; do
    declarations="$(grep -Ec "^${gate}=" "$acceptance" || true)"
    if [[ "$declarations" != "1" ]]; then
      fail "release acceptance gate must appear exactly once: $gate"
    elif ! grep -Fqx "${gate}=PASS" "$acceptance"; then
      fail "release acceptance gate is not PASS: $gate"
    fi
  done
fi

if (("${#failures[@]}" > 0)); then
  printf 'Release preflight BLOCKED (%d gate(s)):\n' "${#failures[@]}" >&2
  printf ' - %s\n' "${failures[@]}" >&2
  exit 1
fi

printf 'Release preflight for %s at %s\n' "$RELEASE_VERSION" "$head_sha"
bash scripts/check-dependency-license-inventory.sh
bash scripts/check-public-api-baseline.sh
go mod verify

unformatted="$(find . -type f -name '*.go' -not -path './vendor/*' -not -path './.git/*' -exec gofmt -l {} +)"
if [[ -n "$unformatted" ]]; then
  printf 'Go files need gofmt:\n%s\n' "$unformatted" >&2
  exit 1
fi

go vet ./...
go test ./...
go test -race ./...
go build ./...

printf 'Release preflight PASS. No tag or release was created.\n'
