# Dependency and Build-Tool License Inventory

**Review status: PRELIMINARY — the M6 `DEPENDENCY_LICENSES` gate remains OPEN.**

This inventory is based on `go.mod`, `go.sum`, pinned source revisions and build workflows. Identical BSD license texts for the listed Go modules are stored once in `third_party/licenses/go-bsd/LICENSE` and rendered separately with component-specific upstream links in the bundled notice file. This remains an engineering inventory, not legal sign-off. Upstream license files were inspected at the listed revisions. This is an engineering inventory, not a legal opinion or maintainer sign-off.

## Go module graph

`go.sum` explicitly records the direct and indirect modules declared by `go.mod`; `go list -m all` expands the full tool graph to 13 entries, including nested modules used by the mobile toolchain. Most rows use BSD 3-Clause; `github.com/yuin/goldmark` is MIT. Each row links to the exact upstream source revision and license text inspected. The checker compares the complete graph including build/test tool dependencies, not just runtime imports.

| Module | Pinned version | Upstream source revision | License evidence | Role in this repository |
|---|---|---|---|---|
| `github.com/google/go-cmp` | `v0.6.0` | [`c3ad8435e7bef96af35732bc0789e5a2278c6d5f`](https://github.com/google/go-cmp/commit/c3ad8435e7bef96af35732bc0789e5a2278c6d5f) | [LICENSE](https://github.com/google/go-cmp/blob/c3ad8435e7bef96af35732bc0789e5a2278c6d5f/LICENSE) — BSD 3-Clause | Toolchain/test dependency in the full module graph; exact runtime inclusion is not assumed. |
| `github.com/yuin/goldmark` | `v1.4.13` | [`c0856327b39b00b39b5d7e1f5ed0eed8bb1b6a23`](https://github.com/yuin/goldmark/commit/c0856327b39b00b39b5d7e1f5ed0eed8bb1b6a23) | [LICENSE](https://github.com/yuin/goldmark/blob/c0856327b39b00b39b5d7e1f5ed0eed8bb1b6a23/LICENSE) — MIT | Go tooling/documentation dependency in the full module graph; review notices only if packaged. |
| `golang.org/x/exp/shiny` | `v0.0.0-20261113113407-e3970619a1a4` | [`e3970619a1a4b3f898cbf8651d2ea7ae7541f583`](https://github.com/golang/exp/commit/e3970619a1a4b3f898cbf8651d2ea7ae7541f583) | [LICENSE](https://github.com/golang/exp/blob/e3970619a1a4b3f898cbf8651d2ea7ae7541f583/LICENSE) — BSD 3-Clause | Module graph dependency pulled in by Go/mobile build tooling. |
| `golang.org/x/image` | `v0.48.0` | [`884d13f747188b6b8581f58ddb403e7a98874f3c`](https://github.com/golang/image/commit/884d13f747188b6b8581f58ddb403e7a98874f3c) | [LICENSE](https://github.com/golang/image/blob/884d13f747188b6b8581f58ddb403e7a98874f3c/LICENSE) — BSD 3-Clause | Module graph dependency pulled in by Go/mobile build tooling. |
| `golang.org/x/net` | `v0.63.0` | [`e573c118f8a9bddf68306f814cd38dbe11bf7b10`](https://github.com/golang/net/commit/e573c118f8a9bddf68306f814cd38dbe11bf7b10) | [LICENSE](https://github.com/golang/net/blob/e573c118f8a9bddf68306f814cd38dbe11bf7b10/LICENSE) — BSD 3-Clause | Module graph dependency pulled in by Go/mobile build tooling. |
| `golang.org/x/sys` | `v0.50.0` | [`00227f1d192842e243cba7763c1f9a1fcb1c4344`](https://github.com/golang/sys/commit/00227f1d192842e243cba7763c1f9a1fcb1c4344) | [LICENSE](https://github.com/golang/sys/blob/00227f1d192842e243cba7763c1f9a1fcb1c4344/LICENSE) — BSD 3-Clause | Module graph dependency pulled in by Go/mobile build tooling. |
| `golang.org/x/telemetry` | `v0.0.0-20261116191925-e77a43154acb` | [`e77a43154acb43940f8b0526a1ed64122397faa2`](https://github.com/golang/telemetry/commit/e77a43154acb43940f8b0526a1ed64122397faa2) | [LICENSE](https://github.com/golang/telemetry/blob/e77a43154acb43940f8b0526a1ed64122397faa2/LICENSE) — BSD 3-Clause | Go toolchain telemetry module in the transitive module graph; its runtime behavior and distribution remain separate review items. |
| `golang.org/x/tools/go/expect` | `v0.1.1-deprecated` | Nested module from [`611c7a41af35fc968bbb59e3b70933d90a04624c`](https://github.com/golang/tools/commit/611c7a41af35fc968bbb59e3b70933d90a04624c) | [Parent LICENSE](https://github.com/golang/tools/blob/611c7a41af35fc968bbb59e3b70933d90a04624c/LICENSE) — BSD 3-Clause | Nested Go module included in the complete tools module graph. |
| `golang.org/x/tools/go/packages/packagestest` | `v0.1.1-deprecated` | Nested module from [`611c7a41af35fc968bbb59e3b70933d90a04624c`](https://github.com/golang/tools/commit/611c7a41af35fc968bbb59e3b70933d90a04624c) | [Parent LICENSE](https://github.com/golang/tools/blob/611c7a41af35fc968bbb59e3b70933d90a04624c/LICENSE) — BSD 3-Clause | Nested test-support module included in the complete tools module graph. |
| `golang.org/x/mobile` | `v0.0.0-20261202152028-1141fba19917` | [`1141fba19917c1cb7abbe3fd785d0b301414fd4e`](https://github.com/golang/mobile/commit/1141fba19917c1cb7abbe3fd785d0b301414fd4e) | [LICENSE](https://github.com/golang/mobile/blob/1141fba19917c1cb7abbe3fd785d0b301414fd4e/LICENSE) — BSD 3-Clause | Direct module and Go tool-block dependency; `gomobile`, `gobind`, and bind support for Android/iOS packaging. Treat applicable license notices as potentially redistributed with generated bindings until artifact review confirms exact inclusion. |
| `golang.org/x/mod` | `v0.43.0` | [`d4f320b9266480df5ed3d791e0c68e64c58c5dde`](https://github.com/golang/mod/commit/d4f320b9266480df5ed3d791e0c68e64c58c5dde) | [LICENSE](https://github.com/golang/mod/blob/d4f320b9266480df5ed3d791e0c68e64c58c5dde/LICENSE) — BSD 3-Clause | Indirect Go tooling dependency. |
| `golang.org/x/sync` | `v0.25.0` | [`1f920df1e8fcf601d1aaf0f2ea500e1d2ccce105`](https://github.com/golang/sync/commit/1f920df1e8fcf601d1aaf0f2ea500e1d2ccce105) | [LICENSE](https://github.com/golang/sync/blob/1f920df1e8fcf601d1aaf0f2ea500e1d2ccce105/LICENSE) — BSD 3-Clause | Indirect Go tooling dependency. |
| `golang.org/x/tools` | `v0.53.0` | [`611c7a41af35fc968bbb59e3b70933d90a04624c`](https://github.com/golang/tools/commit/611c7a41af35fc968bbb59e3b70933d90a04624c) | [LICENSE](https://github.com/golang/tools/blob/611c7a41af35fc968bbb59e3b70933d90a04624c/LICENSE) — BSD 3-Clause | Indirect Go tooling dependency. |

The Go standard library/toolchain is supplied by the selected Go distribution (Go 1.26.x / 1.27.x in Core CI; Go 1.27.4 for mobile packaging). Its license and notices are distributed with the toolchain; the toolchain itself is a build environment component, not a separately bundled release asset. Verify the relevant toolchain notices during final packaging.

## Existing adapted source with package-level licenses

| Local path | Source attribution | Local license evidence | Release treatment |
|---|---|---|---|
| `internal/v103sign/` | Adapted from `xiaobei206/openhongguo` tag `v1.0.3`, immutable source commit [`c38e6e063173845b3f65f8f294981a38d41321ba`](https://github.com/xiaobei206/openhongguo/commit/c38e6e063173845b3f65f8f294981a38d41321ba) | [Local LICENSE](../../internal/v103sign/LICENSE), Apache License 2.0 | Preserve the license and attribution with the adapted package; review the upstream file mapping and local modifications before release. |
| `internal/v103media/` | Adapted from `xiaobei206/openhongguo` tag `v1.0.3`, immutable source commit [`c38e6e063173845b3f65f8f294981a38d41321ba`](https://github.com/xiaobei206/openhongguo/commit/c38e6e063173845b3f65f8f294981a38d41321ba) | [Local LICENSE](../../internal/v103media/LICENSE), Apache License 2.0 | Preserve the license and attribution with the adapted package; review the upstream file mapping and local modifications before release. |

These package-local Apache 2.0 files do **not** establish a license for the root repository. The root `LICENSE` file is absent and the root project license remains a maintainer decision. Do not add or infer a root license as part of automated development.

## Build and CI environment

| Component | Pin/configuration currently visible in workflow | Included in the Core release asset? | Audit status |
|---|---|---|---|
| Android JDK | Eclipse Temurin Java 17 (`actions/setup-java@v4`, `distribution: temurin`) | Build-time environment only; no JDK is intentionally bundled | Record the resolved Java version in build provenance and check the applicable Temurin/OpenJDK notices. |
| Android SDK | `platforms;android-35`; `platform-tools` | Build-time environment; target API metadata is used by the AAR build | Android SDK License Agreement applies to SDK use; review the exact package terms and any redistributed components. |
| Android NDK | `27.2.12479018` | Build-time environment; native objects may be part of generated AAR | Record NDK version and review notices for any included native runtime components. |
| iOS toolchain | GitHub-hosted `macos-15` runner; Xcode selected by runner image, not yet pinned to an exact version | Build-time environment only; Xcode itself is not included | Record exact Xcode and Apple SDK versions in provenance; comply with the Xcode and Apple SDKs Agreement. |
| GitHub Actions | `actions/checkout@v4`, `actions/setup-go@v5`, `actions/setup-java@v4`, `android-actions/setup-android@v3`, `actions/upload-artifact@v4` | CI-only; action implementations are not intended to be part of AAR/XCFramework | CI supply-chain inventory remains separate from the app/library distribution inventory; review action licenses and consider pinning actions to immutable commit SHAs. |

Authoritative tool terms: [Android SDK License Agreement](https://developer.android.com/studio/terms), [Apple developer agreements](https://developer.apple.com/support/terms/), and [Eclipse Temurin](https://adoptium.net/temurin/). The versions/terms exposed by hosted runner images can change, so release artifacts must retain the resolved build provenance rather than only the workflow YAML.

## Completion checklist

- [x] Enumerated current Go modules and located license evidence at their pinned revisions.
- [x] Recorded known adapted-source package licenses and source attribution.
- [x] Add a CI check that rejects a module/version missing from this inventory and module rows without a recognized upstream LICENSE link/type; the same check runs in both platform binding jobs.
- [x] Record resolved Java/Xcode/Apple SDK versions and Android SDK/NDK configuration into artifact `BUILD-INFO.txt`.
- [x] Automated generation and embedding of pinned module/adapted-source license texts in Android AAR `META-INF/THIRD_PARTY_NOTICES.txt` and at the iOS XCFramework root plus each framework `Resources/THIRD_PARTY_NOTICES.txt`; artifact checksums and post-upload verification cover these copies.
- [ ] Independent reviewer confirms the notice bundle is complete for the exact artifacts, including build-time tool terms where applicable.
- [ ] Review GitHub Actions implementation licenses and pinning policy.
- [ ] Maintainer/independent reviewer confirms the complete inventory.
- [ ] Select and commit a root `LICENSE`; this remains a separate blocking decision.

Until every relevant item above is reviewed, keep `DEPENDENCY_LICENSES=PENDING` in [the acceptance manifest](ACCEPTANCE.md).
