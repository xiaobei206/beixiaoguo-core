# M6 Release Readiness

**Current state:** Release preparation only. No stable version/tag is approved or created.

## 2026-12-04 M6 checkpoint — public API drift guard

- Last confirmed green Go + Android/iOS artifact pipeline is source SHA [`86c0517f53cbee3f985d0f5379ea913d8b12e651`](https://github.com/xiaobei206/beixiaoguo-core/commit/86c0517f53cbee3f985d0f5379ea913d8b12e651): Go CI [#47238916260](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47238916260) passed both Go versions; Mobile CI [#47238916200](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47238916200) passed Android AAR, iOS XCFramework, and post-upload hash/API/module-sums verification.
- New release hardening commits since then: `ef0a23b` makes dependency inventory validation a blocking release-preflight step; `59b3527` tests fail-closed behavior on inventory drift; `38b3eae` adds a committed public API listing baseline with Go/mobile CI drift gates.
- Current API-gate implementation commit: [`38b3eaeac092e3e8fb9db2ecf170542c14900595`](https://github.com/xiaobei206/beixiaoguo-core/commit/38b3eaeac092e3e8fb9db2ecf170542c14900595). A fresh CI result for this commit was not visible at the time of this update; do not infer success from the earlier green SHA.
- `docs/release/api-baselines/PUBLIC-API.txt` was extracted from the previously verified artifact and is explicitly a regression baseline, not independent API approval. `API_FREEZE=PENDING` until the reviewer inspects the exact candidate SHA and any diff.
- Root `LICENSE` remains absent. Dependency redistribution notices, independent M2/M3/M4 reviews, live protocol/authorized-media checks, M5 consumer app integration, and Android/iOS/TV physical acceptance remain open. Do not create a stable tag/release.


## 1. Exact implementation baseline

- The last fully verified code/artifact checkpoint is `86c0517f53cbee3f985d0f5379ea913d8b12e651` (Go run #47238916260 and Mobile run #47238916200). The subsequent release preflight/API-baseline changes are committed separately and must be verified at their own SHA.

## 2. Blocking release gates

| Gate | Status | Evidence / owner |
|---|---|---|
| Root repository license selected and committed | **BLOCKED** | Root `LICENSE` is absent. The license choice belongs to the repository maintainer; package-level Apache license files do not license the whole repository. |
| Third-party dependency and tool license inventory | OPEN | Review direct and indirect modules in `go.mod`, gomobile/gobind, and Android/iOS toolchain components; retain notices required by each license. |
| Public Go API freeze and compatibility review | OPEN | Review exported Go API and `bindings/mobile` ABI against M2/M3/M4 contract. |
| Current SHA independent M2/M3/M4 review | OPEN | Existing review outcomes apply only to their recorded earlier SHAs. A fresh reviewer must inspect the release candidate SHA. |
| M2 live upstream protocol/device validation | OPEN | Local fixtures and Actions do not demonstrate live registration, heartbeat, catalog or signature acceptance. |
| M3 authorized media/DRM and real playback validation | OPEN | Parser/route CI does not demonstrate device decryption or sustained playback. |
| M4 current source two-platform artifacts | PASS at `86c0517`; latest release gate changes pending CI | Android/iOS artifacts and post-upload re-verification passed at `86c0517`. Later preflight/API baseline changes need their own green CI. Physical-device/API compatibility remains separately open. |
| M5 consuming-app integration | OPEN | Belongs to the separate `xiaobei206/beixiaoguo-android` repository; this Core-only work must not silently modify it. |
| Final maintainer physical-device acceptance | OPEN | Owner plans to perform this once development is finished; do not substitute fixture tests or CI for it. |
| Version tag, release assets, checksums and notes | NOT STARTED | Do not create a stable tag until every blocking gate is closed. |

## 3. API freeze evidence

- Every mobile build artifact carries a `PUBLIC-API.txt` snapshot from the exact build SHA and includes it in `SHA256SUMS`. `TestMobileFacadePublicAPIBaseline` freezes mobile method names and exact signatures; the existing supported-type test remains in force. Go CI and both mobile packaging jobs now compare generated output to `docs/release/api-baselines/PUBLIC-API.txt`.
- The root Go API still needs independent compatibility review against the generated snapshot. The committed snapshot is a drift guard, not API-freeze approval; baseline commit `38b3eae` needs a fresh exact-SHA CI result. See [PUBLIC_API.md](release/PUBLIC_API.md).

## 4. Dependency inventory and automated coverage

- Complete module/source/toolchain inventory: [DEPENDENCY_LICENSES.md](release/DEPENDENCY_LICENSES.md). It currently enumerates all 13 entries in the observed Go module graph, links each module to a pinned source revision/license, and documents the adapted packages and build tools. It remains a preliminary engineering inventory, not legal sign-off.
- Go CI and both platform jobs check module/version drift and reject module rows without a recognized upstream LICENSE link/type. The build records Java/Android SDK/NDK and Xcode/iOS SDK provenance. Final notice completeness and whether each item is actually redistributed still require review.

## 5. Preconditions for a stable tag

1. The maintainer commits a root `LICENSE` and confirms that its terms cover the intended repository contents. Recheck the existing Apache license notices under `internal/v103sign` and `internal/v103media`; do not assume those package notices define the root project license.
2. Review the 13-entry module/toolchain inventory, confirm all required notices for the exact AAR/XCFramework contents, and record independent license sign-off.
3. Obtain independent M2/M3/M4 review for the exact release candidate SHA; resolve P1/P2 findings and carry-forward items.
4. Finish M5 app integration in its own repository, locking the app to a fixed Core version rather than floating `latest`.
5. Verify Android AAR and iOS XCFramework from the same SHA, with `BUILD-INFO.txt`, `GO-SUMS.txt`, `PUBLIC-API.txt`, `SHA256SUMS`, and a passing post-upload download/re-verification job.
6. Complete maintainer-led Android/iOS/TV checks using the [final manual acceptance runbook](release/FINAL_MANUAL_ACCEPTANCE.md), including the target old hardware, anonymous lifecycle, catalog/detail, playback behavior with authorized test media, resource use and long-running stability.
7. Freeze and document public Go and mobile APIs. Prepare a release note that lists known limitations rather than claiming blanket compatibility.
8. Only then create a semantic version tag and publish a release with the matching Go module tag, AAR, XCFramework, checksums, source commit, CI run links and changelog.

## 6. Rollback and release policy

- Do not force-move or overwrite a published version tag.
- If a candidate fails before publication, fix on `main`, rerun all required CI and review gates, and issue a new candidate from the new SHA.
- If a published release is defective, publish a new patch version; do not rewrite released artifacts.
- Never publish AAR/XCFramework assets built from different Core commits under one version.
- Keep the existing `openhongguo v1.0.3` stable line untouched.

## 5. Current conclusion

M6 is **not complete**. The Core repository has meaningful implementation and CI progress, but root licensing, full dependency licensing, independent review, M5 integration and final real-device acceptance are unresolved. This document is the release gate checklist, not authorization to publish.


## Fail-closed release preflight

A maintainer can run `scripts/release-preflight.sh` with `RELEASE_VERSION`
and `RELEASE_SHA` set to the exact reviewed commit. It refuses to proceed if
the root `LICENSE` is absent, the tree is dirty, the tag already exists, or
any item in [the acceptance manifest](release/ACCEPTANCE.md) is not explicitly
marked `PASS`. Only after these gates pass does it run module verification,
formatting, vet, unit tests, race tests and builds. It never creates a tag or
release. The manifest is intentionally PENDING until the maintainer and final
device tests provide evidence.



## Current implementation note (2026-12-04)

The fail-closed preflight and acceptance manifest are implemented. This is release-process tooling, not a release approval. Until the root LICENSE is selected and all required declarations in `docs/release/ACCEPTANCE.md` are backed by evidence for one exact candidate SHA, preflight must fail and no stable tag should be published.


## 6. Release preflight regression coverage

`scripts/release-preflight-test.sh` exercises the preflight in isolated temporary Git repositories using a stub `go` executable. It verifies that invalid versions and SHAs, a mismatched candidate SHA, a dirty tree, an existing local version tag, a pending sign-off, a missing gate, duplicate/conflicting gate declarations, and a missing root LICENSE all fail closed. Its positive path asserts that module verification, vet, unit tests, race tests and builds are invoked in order, and that preflight itself creates no tag.

The test uses no real service credentials, network access, media, or release assets. It proves the release script's local gate behavior only; it does not validate whether human acceptance declarations are truthful or authorize a stable release.
