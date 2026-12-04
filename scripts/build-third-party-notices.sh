#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
if [[ "$#" -ge 1 ]]; then OUTPUT="$1"; else OUTPUT="build/THIRD_PARTY_NOTICES.txt"; fi
if [[ "$OUTPUT" != /* ]]; then OUTPUT="$ROOT/$OUTPUT"; fi
mkdir -p "$(dirname "$OUTPUT")"
: > "$OUTPUT"
{
  printf '%s\n' 'Beixiaoguo Core — Third-Party Notices'
  printf '%s\n' '======================================'
  printf '\n'
  printf '%s\n' 'These notices reproduce the license texts associated with the pinned Go module graph and adapted v1.0.3 source packages. Build/test transitive modules are included even where a module is not known to be linked into the final binary.'
  printf '\n'
} >> "$OUTPUT"
emit_license() {
  local component="$1"
  local version="$2"
  local license="$3"
  local source="$4"
  local snapshot="$5"
  local absolute="$ROOT/$snapshot"
  if [[ ! -s "$absolute" ]]; then
    printf 'ERROR: required license text missing: %s\n' "$snapshot" >&2
    exit 1
  fi
  {
    printf '%s\n' '==============================================================================='
    printf 'Component: %s\n' "$component"
    printf 'Version / source: %s\n' "$version"
    printf 'License: %s\n' "$license"
    printf 'Upstream source: %s\n' "$source"
    printf 'Local snapshot: %s\n\n' "$snapshot"
    cat "$absolute"
    printf '\n\n'
  } >> "$OUTPUT"
}
emit_license 'Go standard library and runtime' 'Go 1.27.4' 'BSD 3-Clause' 'https://github.com/golang/go/blob/go1.27.4/LICENSE' 'third_party/licenses/go-bsd/LICENSE'
emit_license 'github.com/google/go-cmp' 'v0.6.0' 'BSD 3-Clause' 'https://github.com/google/go-cmp/blob/c3ad8435e7bef96af35732bc0789e5a2278c6d5f/LICENSE' 'third_party/licenses/go-cmp/LICENSE'
emit_license 'github.com/yuin/goldmark' 'v1.4.13' 'MIT' 'https://github.com/yuin/goldmark/blob/c0856327b39b00b39b5d7e1f5ed0eed8bb1b6a23/LICENSE' 'third_party/licenses/goldmark/LICENSE'
emit_license 'golang.org/x/exp/shiny' 'v0.0.0-20261113113407-e3970619a1a4' 'BSD 3-Clause' 'https://github.com/golang/exp/blob/e3970619a1a4b3f898cbf8651d2ea7ae7541f583/LICENSE' 'third_party/licenses/go-bsd/LICENSE'
emit_license 'golang.org/x/image' 'v0.48.0' 'BSD 3-Clause' 'https://github.com/golang/image/blob/884d13f747188b6b8581f58ddb403e7a98874f3c/LICENSE' 'third_party/licenses/go-bsd/LICENSE'
emit_license 'golang.org/x/mobile' 'v0.0.0-20261202152028-1141fba19917' 'BSD 3-Clause' 'https://github.com/golang/mobile/blob/1141fba19917c1cb7abbe3fd785d0b301414fd4e/LICENSE' 'third_party/licenses/go-bsd/LICENSE'
emit_license 'golang.org/x/mod' 'v0.43.0' 'BSD 3-Clause' 'https://github.com/golang/mod/blob/d4f320b9266480df5ed3d791e0c68e64c58c5dde/LICENSE' 'third_party/licenses/go-bsd/LICENSE'
emit_license 'golang.org/x/net' 'v0.63.0' 'BSD 3-Clause' 'https://github.com/golang/net/blob/e573c118f8a9bddf68306f814cd38dbe11bf7b10/LICENSE' 'third_party/licenses/go-bsd/LICENSE'
emit_license 'golang.org/x/sync' 'v0.25.0' 'BSD 3-Clause' 'https://github.com/golang/sync/blob/1f920df1e8fcf601d1aaf0f2ea500e1d2ccce105/LICENSE' 'third_party/licenses/go-bsd/LICENSE'
emit_license 'golang.org/x/sys' 'v0.50.0' 'BSD 3-Clause' 'https://github.com/golang/sys/blob/00227f1d192842e243cba7763c1f9a1fcb1c4344/LICENSE' 'third_party/licenses/go-bsd/LICENSE'
emit_license 'golang.org/x/telemetry' 'v0.0.0-20261116191925-e77a43154acb' 'BSD 3-Clause' 'https://github.com/golang/telemetry/blob/e77a43154acb43940f8b0526a1ed64122397faa2/LICENSE' 'third_party/licenses/go-bsd/LICENSE'
emit_license 'golang.org/x/tools' 'v0.53.0' 'BSD 3-Clause' 'https://github.com/golang/tools/blob/611c7a41af35fc968bbb59e3b70933d90a04624c/LICENSE' 'third_party/licenses/go-bsd/LICENSE'
emit_license 'golang.org/x/tools/go/expect' 'v0.1.1-deprecated (nested module in golang.org/x/tools)' 'BSD 3-Clause' 'https://github.com/golang/tools/blob/611c7a41af35fc968bbb59e3b70933d90a04624c/LICENSE' 'third_party/licenses/go-bsd/LICENSE'
emit_license 'golang.org/x/tools/go/packages/packagestest' 'v0.1.1-deprecated (nested module in golang.org/x/tools)' 'BSD 3-Clause' 'https://github.com/golang/tools/blob/611c7a41af35fc968bbb59e3b70933d90a04624c/LICENSE' 'third_party/licenses/go-bsd/LICENSE'
emit_license 'Adapted source: internal/v103sign' 'openhongguo v1.0.3, commit c38e6e063173845b3f65f8f294981a38d41321ba' 'Apache License 2.0' 'https://github.com/xiaobei206/openhongguo/commit/c38e6e063173845b3f65f8f294981a38d41321ba' 'internal/v103sign/LICENSE'
emit_license 'Adapted source: internal/v103media' 'openhongguo v1.0.3, commit c38e6e063173845b3f65f8f294981a38d41321ba' 'Apache License 2.0' 'https://github.com/xiaobei206/openhongguo/commit/c38e6e063173845b3f65f8f294981a38d41321ba' 'internal/v103media/LICENSE'
printf 'Generated third-party notices: %s\n' "$OUTPUT"
