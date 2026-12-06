## Current milestone snapshot — 2026-12-05 (v1.0.7 explicit anonymous-device rejection recovery)

- **Current source/test SHA:** `7345d2f4edd4ffd40d34320859d6cc44b4854350`, current `main` before this docs sync. The code delta from the prior CI-tested `7a8021426efcb3fce81223633bef23656daa8b89` is one commit, zero behind, with only `device_recovery.go` and `catalog_device_recovery_test.go` changed.
- **Compatibility repair:** Core parses 2xx `BaseResp.StatusCode` 263175/263176 with top-level business-code precedence, then performs at most one generation-aware fresh-profile replacement and replays the complete public read. Only the private upstream-response sentinel triggers recovery; unrelated errors carrying public `CodeDeviceRejected` do not.
- **Surface coverage and limits:** Search, series detail/album/discover, rank, batch/seasons, categories/landing, search extras, person/works, short filter, new releases, recommendations, short rank and Danmaku use the shared operation wrapper. Playback separates direct upstream rejection from route-local MiniReel/110001 failures. Nested requests share the same finite budget. Default budgets: general 8, PersonWorks 10, SeriesBatch 10, SeriesSeasons 24; one automatic replacement maximum.
- **Exact-SHA Go CI:** [run #47622240027](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47622240027), SHA `7345d2f4edd4ffd40d34320859d6cc44b4854350`, **completed/success**. Go 1.26 #145995699107 and Go 1.27 #145995698808 passed guards, formatting, vet, tests, race, builds, five-sample benchmarks, heap profiles and uploads. Python sign_v3 check passed on both; Go 1.27 API baseline passed and Go 1.26 was skipped by matrix policy. Benchmark artifacts #15975823902 and #15975639270.
- **Exact-SHA Mobile CI:** [run #47622240055](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47622240055), same SHA, **completed/success**. Android #145995698691, iOS #145995699021 and paired verifier #145996142476 passed. Artifacts: Android #15975848781 (13,357,456 bytes; SHA-256 `a4c51c146a3e6174a1f38909ba6095c7fd4fb31e37453b6c6c93680c2743998f`); iOS #15976575370 (20,720,665 bytes; SHA-256 `ad2d306172a0d6c400191a7ed195bd91ce295b3284397fbd78d4eb6ef598f569`).
- **Corrections and local limits:** intermediate commits had formatting failures and one route-classification test failure; the final exact-SHA workflows above are the only claimed pass for this change. No local Go tests/build/race/gofmt or `git diff --check` is claimed because the worktree is not mounted and local Go 1.23.2 is below CI.
- **Next:** add tests for concurrent rejection, cancellation during replacement and profile-store commit failure; obtain independent M2 carry-forward/M3/M4 review. Live upstream/Passport, authorized DRM/media, M5 app integration, low-resource and physical-device acceptance, legal review, API freeze and release authorization remain separate pending gates. No tag or Release is authorized.

---

## Historical milestone snapshot — 2026-12-05 (superseded by explicit anonymous-device rejection recovery)

- **Current source/test SHA:** `5c865e69bf9889a9d2a30f12c1d287f35c465efc`. Main HEAD immediately before this status-document sync is `e61d9fc0c5b2312bb1b435c6c268177f3a29069b`; compare from the source/test SHA is four commits ahead, zero behind, with only documentation paths changed: `README.md`, `docs/HANDOFF.md`, `docs/M6_RELEASE_READINESS.md`, `docs/ROADMAP.md` and `docs/compatibility/2026-12-05-openhongguo-v1.0.7-migration.md`. No source, test, generated binding, dependency, workflow or release asset changed after the source/test SHA.
- **Implementation-diverse vectors:** the standard-library Python script now independently implements the v1.0.7 Argus 551 and Medusa V3 paths (including protobuf, SIMON/AES, F13, XMXOR and the profile AES transform) without importing or executing Core Go code. Its pinned expected outputs now cover query/ticket, Gorgon, Helios, Ladon, Argus and Medusa. The Go regression `TestSignRequestV3MatchesIndependentArgusAndMedusaVectors` verifies the same profile's x-argus/x-medusa values and the exact query against those independently generated outputs.
- **Evidence boundary:** the vector implementation is derived from the pinned OpenHongguo v1.0.7 source contract `d4080728a1ee077ac776314e3a33b9d9b39b1146`; it is implementation-diverse regression evidence, not an independently captured device signature or live service acceptance. No real upstream, Passport, app-alert, authorized media/DRM or sustained playback result is claimed.
- **Exact-SHA Go CI:** [run #47615643116](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47615643116), head SHA `5c865e69bf9889a9d2a30f12c1d287f35c465efc`, **completed/success**. Go 1.26 job #145975052055 and Go 1.27 job #145975051883 both passed formatting, vet, full Go tests, race tests, package builds, five-sample SeriesBatch benchmarks, heap-profile capture and evidence upload. Both jobs ran `python3 internal/v103sign/testdata/sign_v3_golden.py --check` and reported `independent sign_v3 stable-vector check: PASS`; the Go test step, including the new Argus/Medusa comparison, passed. Go 1.27 public API baseline passed; Go 1.26 baseline was skipped by matrix policy. Benchmark artifacts: Go 1.26 #15973287259 (5,647 bytes); Go 1.27 #15973391910 (6,550 bytes).
- **Exact-SHA Mobile bindings CI:** [run #47615643153](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47615643153), same SHA, **completed/success**. Android AAR job #145975118846, iOS device+simulator XCFramework job #145975119049 and paired artifact verifier #145975498585 all completed/success. The verifier re-downloaded both artifacts and confirmed their SHA-256 manifests, source SHA, workflow run, module sums and matching public API snapshots. Android artifact #15973690399 (13,350,505 bytes; Actions artifact ZIP SHA-256 `033f068966c67d57d55e524970f364dd7e9808b28e294fdeb259cda040055ae1`); iOS artifact #15972903225 (20,709,424 bytes; Actions artifact ZIP SHA-256 `ba23bb84ca69a45edbe1f12236b47176bc688a40d2623725b7fda299d7d5f4e7`).
- **Intermediate correction:** initial test commit `4df7af540cd405df01e28f4a1a6a6b5159786367` failed the Go formatting guard due to one extra blank line; downstream Go test/build steps were skipped on that intermediate SHA. The whitespace was corrected in `5c865e69bf9889a9d2a30f12c1d287f35c465efc`. The passing CI cited above is on the final corrected SHA only.
- **Local validation limitation:** no local Go test/build/race, Python script, formatting command or `git diff --check` is claimed; this session has no mounted repository worktree and its Go toolchain is below the CI matrix. The Python and Go tests passed in the exact-SHA GitHub Actions jobs.
- **Next:** request an independent Reviewer for M2 carry-forward/M3/M4 against fixed code/test SHA `5c865e69bf9889a9d2a30f12c1d287f35c465efc`; developer self-review is not independent sign-off. M2 parser hardening remains closed unless a reproducible defect or independent-review finding appears.
- **Remaining external gates:** independent M2/M3/M4 review; independent device/wire-capture or other external signer confirmation (the Python vectors do not prove upstream acceptance); live Passport/app-alert/upstream acceptance; authorized DRM/media and sustained playback; M5 consumer integration; low-resource and physical Android/iOS/TV acceptance; root LICENSE/legal approval; public API freeze and explicit stable-release authorization. No tag or Release is authorized.
---

## Historical milestone snapshot — 2026-12-05 (v1.0.7 sign_v3 header parity)

- **Single current-state source:** [docs/HANDOFF.md](HANDOFF.md) records the source/test SHA, exact-SHA CI evidence and remaining gates. Current source/test SHA: `084be76f2819bf6090b1ab4355e4b6f1a1c00505`; main HEAD immediately before this documentation sync was the same SHA.
- **Compatibility correction:** pinned OpenHongguo v1.0.7 uses AID `8662` by default for both Argus and Ladon, feeds the supplied registered device ID to Argus, and calls V3 Medusa with the zeroed device-risk marker. Core now matches those behaviors; legacy Medusa's historical marker is preserved.
- **Regression evidence:** `TestSignRequestV3UsesPinnedAIDAndDeviceArgument` and `TestSignRequestV3UsesZeroedMedusaRiskMarker` cover the AID default/override, Argus device-ID source and separate sign_v3 Medusa path. No public API changed.
- **Exact-SHA Go CI:** [run #47585552486](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47585552486), head SHA `084be76f2819bf6090b1ab4355e4b6f1a1c00505`, **completed/success**. Go 1.26 job #145879602370 and Go 1.27 job #145879602535 both completed/success: release/dependency/NOTICE guards, module verification, formatting, vet, tests, race tests, package builds, five-sample near-limit SeriesBatch benchmark, heap-profile capture and evidence upload all passed. Go 1.27 public API baseline passed; Go 1.26 baseline was skipped under matrix policy. Benchmark artifacts: Go 1.26 #15960985340 (6,028 bytes) and Go 1.27 #15960950380 (5,756 bytes).
- **Exact-SHA Mobile bindings CI:** [run #47585552415](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47585552415), head SHA `084be76f2819bf6090b1ab4355e4b6f1a1c00505`, **completed/success**. Android AAR job #145879690604, iOS device+simulator XCFramework job #145879690325 and paired artifact verifier #145880261278 all completed/success. The verifier downloaded both artifacts and passed checksum, source-SHA provenance and matching API-snapshot checks. Android artifact #15960850247 (13,338,012 bytes; SHA-256 `fc52308dff9e1033f8e3f9de23ad8ea39bd696ae7db1318439dc5ebdd172b6af`); iOS artifact #15960461702 (20,684,348 bytes; SHA-256 `b35a216f0b78edf110897ab337cd74ff5cd03889d4ffce37b3ea6d7242b3e12a`).
- **Validation limits:** local Go tests/build/race/formatting and `git diff --check` were not run because this session has no mounted worktree or Go 1.26+ toolchain. CI does not establish an independent cryptographic vector, live upstream acceptance, authorized DRM/media playback, consumer-app integration, low-resource performance or physical-device behavior.
- **Next task:** independent M2 carry-forward/M3/M4 review against `084be76f2819bf6090b1ab4355e4b6f1a1c00505`, especially sign_v3 request construction and headers alongside request budgets, playback route/error handling, mobile JSON, activation and KeyMaterial paths. Developer self-review is not independent sign-off. Activity-ranking API remains a maintainer scope decision.
- **PENDING gates:** independent SignRequestV3 oracle; live Passport/app-alert/upstream acceptance; authorized DRM/media and sustained playback; low-resource Android measurement; M5 integration; Android/iOS/TV acceptance; root LICENSE/legal sign-off; public API freeze and explicit stable-release authorization. No stable tag or Release is authorized.

---

## Historical verification snapshot — 2026-12-05 (v1.0.7 short-play search filters; superseded)

- **Remote `main` before this status-document sync:** `db31fed6ec88cf96be67dd55b45e11aa89251309`; this is also the latest source/test SHA. This status sync does not change code.
- **Source-backed parity gap:** pinned OpenHongguo v1.0.7 `sdk/catalog.go` supports a bounded allowlist of SearchOptions.Filters serialized as `selected_items`. Core's previous search builder omitted this field and the mobile façade exposed only the legacy three-argument call.
- **Implementation:** `CatalogSearchOptions.Filters` accepts five pinned values, rejects unknown values and over-limit input (16 raw entries), and removes duplicates in first-seen order. The V103 builder adds comma-joined `selected_items` only when supplied, after the existing search parameters. Additive `SearchCatalogWithOptions(optionsJSON)` uses strict, size-bounded JSON; existing `SearchCatalog(query,cursor,pageSize)` remains unchanged. The Core parser remains limited to `tab_type=11`.
- **Regression coverage:** `TestV103BuildSearchRequestAddsDeduplicatedFilters`, `TestV103BuildSearchRequestRejectsInvalidFilters`, `TestDecodeCatalogSearchOptionsIsStrictAndBounded`, and the mobile façade's explicit method/signature allowlist. These tests do not claim live server acceptance.
- **Exact-SHA Go CI:** [run #47574661534](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47574661534), exact head SHA `db31fed6ec88cf96be67dd55b45e11aa89251309`, completed/success. Go 1.26 job #145845121063 and Go 1.27 job #145845120757 both passed; Go 1.27 public API baseline passed and Go 1.26 baseline was policy-skipped. Benchmark artifacts: #15955906337 (Go 1.26) and #15956180618 (Go 1.27).
- **Exact-SHA Mobile bindings CI:** [run #47574661460](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47574661460), same head SHA, completed/success. Android AAR job #145845120674, iOS device+simulator XCFramework job #145845120970 and paired verifier #145845663223 all passed. Artifacts: Android #15955896921 (13,333,903 bytes); iOS #15955103412 (20,670,581 bytes). The verifier checked artifact hashes, source provenance and matching public API snapshots; generated selector inventory and consumer app/device tests were not performed in this round.
- **Local test limitation:** no repository worktree or local Go toolchain was mounted; no local Go command or local `git diff --check` was run. Automated results are from the exact-SHA Actions above. No live endpoint acceptance, protected media/DRM playback, low-resource measurement or consumer-device validation is claimed.
- **Next action:** independent Reviewer to assess M2 carry-forward/M3/M4 against fixed source/test SHA `db31fed6ec88cf96be67dd55b45e11aa89251309`, including new filter validation/query order and mobile JSON API alongside existing batch, activation, playback-route and per-stream KeyMaterial paths. Developer self-review is not independent sign-off.
- **PENDING gates:** independent M2/M3/M4 review; independent SignRequestV3 oracle; live Passport/app-alert/upstream acceptance; authorized media/DRM and sustained playback; low-resource Android measurement; M5 consumer-app integration; physical Android/iOS/TV acceptance; root LICENSE/legal sign-off; explicit stable-release authorization. No stable tag or Release is authorized.

---


## Historical verification snapshot — 2026-12-05 (bounded v1.0.7 series-batch chunking)

- **Remote `main` before this status-document sync:** `de303eba027db98cab4322a6bc72381df7346244`. Compare from previous main `74e50465279aa97007c914170737cb684bfb254a` is two commits ahead, zero behind, with only three source/test files changed: `client.go`, `catalog_series_batch.go`, and `catalog_series_batch_v103_test.go`. The first commit `b3502949e87afb06076afd28f1e74f9ba5090f12` implements the feature; `de303eba027db98cab4322a6bc72381df7346244` is the immediate formatting correction and final source/test SHA.
- **Source-backed compatibility gap and fix:** pinned OpenHongguo v1.0.7 `sdk/series.go` deduplicates arbitrary input and sequentially issues `multi_video_detail` requests in chunks of ten. Core previously rejected any input longer than ten. Core now accepts at most 20 distinct IDs (maximum 40 raw entries), sends up to two sequential chunks of ten, deduplicates in first-seen order, omits missing rows, and keeps the same operation context/budget across device preflight, both chunks and eligible fallbacks. Per-request builder/parser limits remain ten. New `Options.SeriesBatchRequestBudget` defaults to 10 and is configurable up to 64.
- **Regression coverage added:** `TestGetSeriesBatchChunksTwentyIDsInOrderAndSharesOneBudget` verifies 20 IDs split 10+10, duplicates, first-seen ordering, omitted upstream rows, signed request headers, one register/activate preflight and one shared operation budget. `TestNewClientValidatesSeriesBatchRequestBudget` covers negative/over-limit values and the default.
- **Exact-SHA Go CI:** [run #47565787690](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47565787690), head SHA `de303eba027db98cab4322a6bc72381df7346244`, completed/success. Go 1.26 job #145817120720 and Go 1.27 job #145817120524 completed/success. Both passed guards, module verification, gofmt, vet, tests, race tests, package build, five-sample series-batch benchmarks, heap-profile capture and evidence upload. Go 1.27 API-baseline step passed; Go 1.26 baseline was skipped by workflow policy. Benchmark artifacts: Go 1.26 #15951194533; Go 1.27 #15952182310.
- **Exact-SHA Mobile bindings CI:** [run #47565787727](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47565787727), same head SHA, completed/success. Android AAR job #145817233355, iOS device+simulator XCFramework job #145817233522 and paired verifier #145817804142 all completed/success. The verifier downloaded both uploaded artifacts and passed checksum, source-SHA/provenance and matching API-snapshot checks. Artifacts: Android #15951942233 (13,325,131 bytes); iOS #15951733270 (20,649,744 bytes). No separate manual archive inspection is claimed.
- **Intermediate failure truth:** initial implementation SHA `b3502949e87afb06076afd28f1e74f9ba5090f12` had Go run #47565735027 fail only `make fmt-check` for constant alignment and two extra blank lines; those formatting issues were corrected in `de303eba027db98cab4322a6bc72381df7346244`. The intermediate Mobile run #47565735004 was cancelled by the newer push. Neither intermediate run is counted as a final pass.
- **Local test limitation:** no repository worktree or local Go toolchain is mounted in this session; no local Go command, local build, or local `git diff --check` was run. All claimed automated results above come from exact-SHA GitHub Actions. This does not establish live upstream acceptance, DRM/media decryption, consumer-app integration, low-resource performance, or physical-device behaviour.
- **Next action:** independent Reviewer must assess M2 carry-forward/M3/M4 against source/test SHA `de303eba027db98cab4322a6bc72381df7346244`, including the batch chunking budget/fallback behavior, activation semantics, playback routing and KeyMaterial boundaries. This developer pass is not independent sign-off.
- **PENDING gates:** independent M2/M3/M4 review; independent SignRequestV3 oracle; live Passport/app-alert/upstream acceptance; authorized media/DRM and sustained playback; low-resource Android measurement; M5 consumer-app integration; physical Android/iOS/TV acceptance; root LICENSE and legal/redistribution sign-off; explicit stable-release authorization. No stable tag or Release is authorized.

---

## Historical verification snapshot — 2026-12-05 (v1.0.7 activation parity / exact-SHA Go and mobile CI)

- **Current source/test SHA:** `296d0c3a13312f11c234faf355dbad5cdf31b93f`; compare base `52b517b0c34881faa9eabbc3f4b74b87daf22cc6`, two commits ahead, three changed files. The production correction is `854c2893c4e796f0dd23bac8c8e953ccdafadb3e`; the current tip is a formatting-only follow-up. No exported API or dependency changed.
- **M2-Q1 activation semantics:** pinned OpenHongguo v1.0.7 `sdk/client.go` at `d4080728a1ee077ac776314e3a33b9d9b39b1146` only marks the device activated on HTTP 200 and ignores/parses none of the response body. Core now enforces exact 200 using a private optional validator, leaves the body opaque and rejects/cannot cache other 2xx results. Regression tests cover 204 retry, 200 cache and opaque body. Source-level contract resolved; live activation acceptance remains unverified.
- **M4 baseline carried forward:** prior `54db6f9...` work verified 29 Android/iOS business methods against the Go mobile façade and matching public API snapshots. The activation change is private and introduces no public API change.
- **Exact-SHA Go CI** [#47554678971](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47554678971) completed/success. Go 1.26 job #145782075460 and Go 1.27 job #145782075767 passed formatting, vet, unit tests, race tests, build, five-sample benchmark, heap-profile capture and artifact upload. Go 1.27 API baseline passed; Go 1.26 baseline was skipped by matrix policy. Benchmark artifacts #15947411751 and #15947526355.
- **Exact-SHA Mobile bindings CI** [#47554678924](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47554678924) completed/success. Android job #145782142418, iOS device+simulator job #145782142777 and paired verifier #145782641681 all passed. Artifacts: Android #15946709600; iOS #15947581279. Latest archives passed the workflow's checksum/source-SHA/API-snapshot verifier; no separate manual archive inspection is claimed this round.
- The intermediate implementation SHA `854c2893c4e796f0dd23bac8c8e953ccdafadb3e` had an honest formatting failure in Go CI (one extra blank line); it was fixed in current tip `296d0c3a13312f11c234faf355dbad5cdf31b93f`. The intermediate mobile run was cancelled on the newer push. The final source/test SHA is the one covered by both successful workflows above.
- No local Go command was run because this session has no mounted worktree/toolchain. No live upstream, authorized media/DRM, consumer-app, low-resource or physical-device acceptance is claimed. No stable tag or Release was created.

## Current priorities

| Priority | Workstream | Core status | Next acceptance |
|---|---|---|---|
| P0 | Endpoint signer families | Implemented with endpoint/path-family regression tests and implementation-diverse Argus/Medusa vectors | Keep the allowlist narrow; independently observed device/wire signer confirmation and live acceptance remain pending |
| P1 | V103 device activation semantics | Matches pinned v1.0.7 source: only HTTP 200 caches activation; response body is intentionally opaque; 201/202/204 regression-tested as failures | Live app-alert endpoint acceptance and independently captured response evidence remain pending |
| P1 | V5 api5→api3 fallback | Implemented for Series detail, Series batch, ShortRank and Danmaku; mapped routes only, bounded, re-signed and charged to the shared request budget | Keep auth/rate-limit/cancellation terminal and custom origins fail-closed |
| P1 | Series/Batch legacy POST fallback | Narrow fallback for empty 2xx, service code 101116, and HTTP 404/405; stays on configured origin | Preserve path allowlist and bounded replay |
| P1 | Danmaku API | Time-window pagination, duration fallback, opaque series/episode-bound cursor, parser and Android/iOS JSON façade | Live authorized data and consumer display remain external acceptance |
| P2 | MiniReel shared-profile recovery | Staged atomic replacement plus at most one bounded playback retry after a confirmed route-local identity refresh/retry failure | Keep old profile on failure, avoid post-close cache mutation and prevent retry-budget overruns |
| P2 | M2 parser resource bounds | The documented bounded Core-side audit is closed; no further reproducible gap was found in that scoped inventory | Reopen only for a reproducible defect or independent review finding |
| P2 | M4 mobile façade lifecycle/API parity | 29-method Go/Android/iOS business API parity; exclusive profile Cancel/Close/1,000 ms timeout coverage; exact-SHA Go and paired Android+iOS CI passed | Independent M2/M3/M4 review; consumer integration and physical-device lifecycle acceptance remain open |
| Gate | M3/M4/M5/M6 | Core automation and exact-SHA CI evidence are recorded; independent review, live service, app integration and physical acceptance remain open | Keep review, live authorized media, app integration, device acceptance and release authorization as separate gates |

Preserve Core-specific Dynamic/no-scene Multi, VideoTab-first routing, diagnostics, budgets and per-stream KeyMaterial; do not downgrade these only to mirror upstream structure. The compatibility matrix is in [the v1.0.7 migration document](compatibility/2026-12-05-openhongguo-v1.0.7-migration.md), and the authoritative next-session state is in [HANDOFF.md](HANDOFF.md).

**Next action:** an independent Reviewer should target the fixed current source/test SHA `5c865e69bf9889a9d2a30f12c1d287f35c465efc` for M2 carry-forward/M3/M4 review, including the v1.0.7 Seasons fallback, signer families and implementation-diverse SignRequestV3 vectors, request budgets, playback routes, activation semantics and KeyMaterial boundaries. Reopen Core changes only for a reproducible review finding or a new source-backed parity gap; do not repeat the closed parser inventory. M5 remains a separate consumer-repository phase and must not be modified without explicit authorization.

**PENDING external/review gates:** independent M2 carry-forward/M3/M4 review; independent SignRequestV3 oracle; live Passport/app-alert and authorized media/DRM validation; low-resource Android and physical Android/iOS/TV acceptance; M5 consumer integration; root LICENSE/legal sign-off; explicit stable-release authorization. No tag/Release is authorized.

## Historical verification snapshot — 2026-12-05 22:35 +0800

- Verified remote `main` before this status sync: `74f31f2088530c8bb0a2e0b16635edc7af60d005`. GitHub compare from source/test SHA `5a1570d2c9b8f95a85bd3eeada2bbfb5ec601546` reports 12 later commits, all limited to README, HANDOFF, M6 readiness and ROADMAP; no source, test, workflow, dependency or generated-file changes.
- Current source/test SHA remains `5a1570d2c9b8f95a85bd3eeada2bbfb5ec601546`; implementation `6d3de26c0107b9db6eb3dccdbe358a939ab2f1d5`, differential tests `5a1570d2c9b8f95a85bd3eeada2bbfb5ec601546`.
- Exact-SHA Go CI [#47530887110](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47530887110) completed/success: Go 1.26 job #145707602319 and Go 1.27 job #145707602058. Exact-SHA Mobile CI [#47530886917](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47530886917) completed/success: Android AAR #145707603905, iOS device+simulator XCFramework #145707603581 and paired artifact verifier #145708179372. This proves CI/package provenance only, not app or device acceptance.
- This session audited the short-rank and hot-search parser/preflight paths. Short-rank checks aggregate cells, work+actor rows, nested selectors and actor subtitles before typed expansion. Hot-search checks aggregate outer/Lynx cells, rows, topics, boards and topic secondary-info, and rejects nested board fan-out. No deterministic defect was established in these inspected paths; no speculative code change was made.
- No local Go commands were run because the repository worktree/toolchain is not mounted. No live upstream, authorized media/DRM, low-resource device, consumer-app or physical-device validation is claimed. No stable tag or Release was created.
- Next executable work: continue M2 parser audit on remaining response parsers, focusing on duplicate-member semantics, nested fan-out and aggregate allocation before typed decode; add a fix only with a reproducible mismatch or missing bound.
- PENDING: independent M2 carry-forward/M3/M4 review; independent V103 SignRequestV3 oracle; live upstream and authorized-media/DRM validation; low-resource/physical-device measurement; M5 consumer integration; root LICENSE/legal decision; Android/iOS/TV acceptance; explicit stable-release authorization. No stable tag or Release is authorized.


- Current source/test SHA: `5a1570d2c9b8f95a85bd3eeada2bbfb5ec601546`; implementation commit `6d3de26c0107b9db6eb3dccdbe358a939ab2f1d5`, regression-test commit `5a1570d2c9b8f95a85bd3eeada2bbfb5ec601546`. The later status-document commits do not change source or tests.
- Parser audit fix: a later duplicate top-level `"data": null` resets the destination map under Go `encoding/json`; streaming preflight now clears its unique-key set and overflow flag on null. Differential regression cases cover object→null and object→null→object duplicate-member sequences.
- Exact-SHA Go CI [#47530887110](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47530887110) completed/success: Go 1.26 job #145707602319 and Go 1.27 job #145707602058 passed module/license checks, formatting, vet, unit tests, race tests, build, five-sample benchmark, heap-profile capture and artifact upload. Go 1.27 API baseline passed; Go 1.26 baseline was policy-skipped.
- Exact-SHA Mobile bindings CI [#47530886917](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47530886917) completed/success: Android AAR #145707603905, iOS device+simulator XCFramework #145707603581, and paired artifact verifier #145708179372 all passed, including checksum, source-SHA and matching API-snapshot re-verification. This is CI packaging/provenance evidence, not consumer-app or physical-device acceptance.
- No local Go commands were run because the repository worktree/toolchain is not mounted. No live upstream, authorized media/DRM, low-resource device, consumer-app or physical-device validation is claimed. No stable tag or Release was created.
- Next executable work: continue M2 parser compatibility and aggregate resource-boundary audit (duplicate envelope members, nested fan-out and malformed inputs), then inspect other catalog parsers for equivalent bounded-preflight semantic drift.
- PENDING: independent M2 carry-forward/M3/M4 review; independent V103 SignRequestV3 oracle; live upstream and authorized media/DRM; low-resource/physical-device measurement; M5 consumer integration; root LICENSE/legal decision; Android/iOS/TV acceptance; explicit stable-release authorization. No stable tag or Release is authorized.

## Historical verification snapshot — 2026-12-05 22:28 +0800

- Current source/test SHA: `5a1570d2c9b8f95a85bd3eeada2bbfb5ec601546`; implementation commit `6d3de26c0107b9db6eb3dccdbe358a939ab2f1d5`, regression-test commit `5a1570d2c9b8f95a85bd3eeada2bbfb5ec601546`.
- Parser audit found a compatibility edge: a later duplicate top-level `"data": null` resets the destination map under Go `encoding/json`, but streaming preflight previously retained keys from earlier duplicate data members and could reject a response the typed decoder would accept. Preflight now clears its unique-key set and overflow flag on null. Differential cases cover object→null and object→null→object sequences.
- Exact-SHA Go CI [#47530887110](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47530887110): Go 1.27 job #145707602058 and Go 1.26 job #145707602319 are still in_progress; formatting, vet, tests and build steps completed successfully on both, race/benchmark steps not all complete. Exact-SHA Mobile CI [#47530886917](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47530886917): Android #145707603905 and iOS #145707603581 are in_progress at binding stage. No workflow is yet completed; no full CI pass is claimed.
- Previous full CI/artifact verification applies only to source/test SHA `899251d8a59ae0fe9ae3673f94d39bd3aa41165e`; it does not transfer to this changed SHA. No local Go commands were run because the repository worktree/toolchain is not mounted. No live upstream, authorized media/DRM, low-resource device, consumer-app or physical-device validation is claimed.
- Next executable work: verify both exact-SHA workflows/jobs, inspect failures if any, then continue M2 parser compatibility and aggregate resource-boundary audit. Preserve the 8 MiB response cap and existing map decode semantics.
- PENDING: independent M2 carry-forward/M3/M4 review; independent V103 SignRequestV3 oracle; live upstream and authorized media/DRM; low-resource/physical-device measurement; M5 consumer integration; root LICENSE/legal decision; Android/iOS/TV acceptance; explicit stable-release authorization. No stable tag or Release is authorized.

## Historical verification snapshot — 2026-12-05 22:31 +0800

- Current source/test SHA: `899251d8a59ae0fe9ae3673f94d39bd3aa41165e` (isolated series-batch parser benchmark fixture); workflow SHA: `fa5ac0b6837f5e455061ec12213167ebeba834ef` (runs both isolated parser and near-response-limit benchmark families).
- Exact workflow-SHA Go CI [#47529950335](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47529950335) completed/success. Go 1.26 job #145704670910 and Go 1.27 job #145704671190 passed guards, dependency/license checks, formatting, vet, unit tests, race tests, build, five-sample benchmarks, heap-profile capture and artifact upload. Go 1.26 API-baseline step was policy-skipped; Go 1.27 baseline passed.
- Exact workflow-SHA Mobile CI [#47529950387](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47529950387) completed/success: Android AAR #145704671301, iOS device+simulator XCFramework #145704671076, and paired artifact verifier #145705176225 all passed. This proves CI packaging/provenance/checksum/API-snapshot consistency, not app or physical-device acceptance.
- Downloaded and inspected both benchmark artifacts (Go 1.26 artifact #15936477838; Go 1.27 artifact #15936509169). Isolated five-sample ranges match the recorded job logs: Go 1.26 preflight 39.5–42.6 µs/op (15,248 B, 640 allocs), typed map/RawMessage decode 14.4–14.6 µs/op (3,136 B, 45 allocs), full parser 107.6–108.0 µs/op (51,208 B, 1,059 allocs); Go 1.27 preflight 11.9–12.3 µs/op (5,712 B, 185 allocs), decode 7.4–7.5 µs/op (2,664 B, 29 allocs), full parser 58.9–60.0 µs/op (~28,910 B, 437 allocs).
- Heap profiles were inspected. The benchmark profile combines isolated sub-benchmarks and the near-limit end-to-end benchmark; cumulative allocation attribution includes fixture construction/formatting and parser work, so it is not a parser-only profile. In-use snapshots are dominated by runtime/startup allocations around 1 MiB and do not demonstrate retained parser growth. No optimization is justified by these mixed profiles or hosted-runner timings; low-end Android and 8 MiB worst-case performance remain unmeasured.
- Source review of `catalog_series_batch_v103.go` and its tests confirms the batch fixture already exercises novel linkage, subtitles, right-text, unknown `secondary_infos`, counts, platform and age-gate fields; malformed/oversized input and duplicate-key map semantics have regression coverage. No additional deterministic defect was established in this slice. Continue remaining M2 auxiliary-field, malformed-input and aggregate resource-boundary audit without duplicating implemented coverage.
- No local Go commands were run because the repository worktree/toolchain is not mounted. No live upstream, authorized media/DRM, low-resource device, consumer-app or physical-device validation is claimed. No stable tag or Release was created.
- PENDING: independent M2 carry-forward/M3/M4 review; independent V103 SignRequestV3 oracle; live upstream and authorized media/DRM validation; low-resource/physical-device measurement; M5 consumer integration; root LICENSE/legal decision; Android/iOS/TV acceptance; explicit stable-release authorization. No stable tag or Release is authorized.

## Historical verification snapshot — 2026-12-05 22:10 +0800 (session handoff correction)

- Verified remote `main` HEAD: `7b98b50688cf7e1f335799fe1da0237b4415d4fc` (`style: normalize handoff snapshot spacing`). The prior 22:06 snapshot named `4e78faeb3cd81d639489956a1d67dcdf15f8e302` as its handoff HEAD; the actual current main has advanced to the SHA above.
- GitHub compare `3114fc694b8f4cd7c478eef789a888829d658339...7b98b50688cf7e1f335799fe1da0237b4415d4fc`: 13 commits ahead, 4 files changed only: `README.md`, `docs/HANDOFF.md`, `docs/M6_RELEASE_READINESS.md`, `docs/ROADMAP.md`. No source, test, workflow, dependency or generated-file changes. Last code/test SHA remains `3114fc694b8f4cd7c478eef789a888829d658339`.
- Exact-SHA Go CI [run #47528206567](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47528206567): Go 1.26 job #145699375480 and Go 1.27 job #145699375772 completed/success. Both passed guards, module/license checks, format, vet, tests, race, build, five-sample benchmark, heap profile and artifact upload. Go 1.26 API-baseline step was policy-skipped; Go 1.27 baseline passed.
- Exact-SHA Mobile bindings CI [run #47528206603](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47528206603): iOS XCFramework #145699383063, Android AAR #145699383145 and paired artifact verifier #145699827208 completed/success. This is build/provenance/checksum/API-snapshot evidence, not physical-device acceptance.
- Benchmark artifacts for `3114fc694b8f4cd7c478eef789a888829d658339` were inspected previously: Go 1.26 five samples 148.4–152.7 ms/op, ~17.953 MB/op, 1,088 allocs/op; Go 1.27 30.76–31.28 ms/op, ~17.938 MB/op, 483–485 allocs/op. GitHub-hosted AMD EPYC x86_64 only; not low-end Android evidence. Heap profile attributed ~7.5 MiB to fixture/harness and showed overlapping cumulative parser attribution; no optimization conclusion is justified until isolated benchmarks separate preflight, typed decode and full parse.
- This session rechecked current main, the 13-commit compare, exact-SHA workflow jobs, and the governing handoff/review/performance instructions. No source/test change was made; no local Go commands were run because the repository worktree is not mounted. No new CI run or artifact was created.
- Remaining PENDING: independent M2 carry-forward/M3/M4 review; independent V103 SignRequestV3 oracle; live upstream and authorized media/DRM validation; low-resource/physical-device measurements; M5 consumer integration; root LICENSE/legal decision; Android/iOS/TV acceptance; explicit stable-release authorization. No tag or Release created.
- Next automated task: add isolated series-batch benchmarks with fixture construction outside the timer and no per-iteration formatting; independently measure preflight-only, typed map/RawMessage decode-only, and full parser using the same prebuilt payload. Preserve duplicate-key semantics, ordering, error behaviour and the 8 MiB response bound. Only consider streaming decode if the isolated profile demonstrates material duplicate allocation.

- Latest code/test SHA: `3114fc694b8f4cd7c478eef789a888829d658339`. The duplicate-key differential test was added in `f6a515151329b36c6d5f48adae9b79b92ada151f`; a formatting-only correction produced the final SHA `3114fc694b8f4cd7c478eef789a888829d658339`.
- Added `TestV103SeriesBatchPreflightMatchesJSONDuplicateKeyMapSemantics`: it compares preflight unique-key-limit decisions with Go `encoding/json` map merging for repeated row keys, exact-limit duplicates, repeated top-level `data` members and aggregate overflow. This supplements existing malformed-input and repeated-data regression coverage.
- Exact-SHA Go CI [run #47528206567](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47528206567) completed/success. Go 1.26 job `145699375480` and Go 1.27 job `145699375772` passed guards, release/dependency/API-baseline script checks, module/license verification, format, vet, tests, race, build, five-sample benchmark and heap-profile upload. Go 1.26 API baseline was skipped by matrix policy; Go 1.27 baseline passed.
- Exact-SHA Mobile bindings CI [run #47528206603](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47528206603) completed/success: iOS device+simulator XCFramework `145699383063`, Android AAR `145699383145`, and paired artifact verifier `145699827208` all completed/success, including checksum, source-SHA and matching API-snapshot re-verification.
- Mainline status-document mirrors were updated after the code/test SHA: README `1befd7598c5743dc85509c53c96f328d5c2c85a0`, ROADMAP `490645c0c8258cdf5e7685bec9c12137f604b0d2`, M6 `47233344a8c473d539cc13130cf1c09b0f844b8f`; those snapshots initially recorded Actions as pending. This new snapshot supersedes that temporary status and records the completed exact-SHA results.
- Local Go commands were not run because the repository working tree is not mounted in this session; exact-SHA Actions provide the automated test evidence. No live upstream, authorized-media/DRM, consumer-app, low-resource-device or physical-device validation is claimed. No stable tag or Release created.
- Next: continue M2 batch/detail auxiliary-field and endpoint parity audit; inspect the series-batch parser benchmark evidence and separate parser allocations from fixture/harness allocations before proposing scanner optimization. Independent M2 carry-forward/M3/M4 review, independent FQNovel V103 SignRequestV3 oracle, live upstream/authorized media/DRM, low-resource measurements, M5, root LICENSE/legal and explicit stable-release authorization remain PENDING.

## Historical snapshot — 2026-12-05 19:58 +0800

- Current source/test SHA: `286e0aa5a18767f87c7806c92194c0518c1f9f74`; main HEAD before this status sync: `973ce2e1c480cf8bc0be27fc923cdb8f7933e539`.
- M2 short-rank parser now enforces aggregate budgets across all selector-board rows (maximum `maxShortRankSelectors`) and all actor subtitle rows (maximum `maxShortRankItems`), in addition to existing per-parent and top-level limits. This prevents individually valid nested collections from multiplying into an oversized aggregate.
- Atomic commits: implementation `a7be9da2c8a89ed9f641d0377d00509466ad0c78`; aggregate overflow regression tests and final source/test SHA `286e0aa5a18767f87c7806c92194c0518c1f9f74`.
- Exact-SHA Go CI [run #47516910020](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47516910020): **completed/success**. Go 1.26.x job `145664450190` and Go 1.27.x job `145664450059` passed dependency verification, format, vet, tests, race tests and build; Go 1.26 API baseline step was skipped under workflow policy.
- Exact-SHA Mobile bindings CI [run #47516910045](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47516910045): **completed/success**. Android AAR job `145664450541`, iOS device+simulator XCFramework job `145664450738`, and paired uploaded-artifact re-verification job `145664901506` all completed/success. Artifact provenance, checksums, source SHA and matching API snapshots were re-verified. Android artifact SHA-256: `4a75a86bf7bc2ce151a5986336783821291c2c629ac4eb24e12fa73c8a6e004a`; iOS artifact SHA-256: `02c542740dd0e9bec8ad461e3b3b9120b7397935eb1192b228eb3b5d2870d91c`.
- Local Go toolchain/tests/diff-check were not run. CI evidence applies to source/test SHA `286e0aa5...` only; it does not prove live upstream, authorized-media/DRM or physical-device behaviour.
- Next automated work: continue M2 auxiliary parser audit for cross-parent aggregate fan-out and RawMessage materialization; add source-backed limits and oversized-malformed/exact-limit fixtures only where a concrete gap is found.
- Still pending: independent M2 carry-forward/M3/M4 review, independent SignRequestV3 oracle, live upstream and authorized-media/DRM validation, low-resource device measurements, M5 integration, root LICENSE/legal decisions, Android/iOS/TV physical-device acceptance, and explicit stable-release authorization. No stable tag or Release is authorized.
## 当前状态回核（2026-12-05 15:24 +0800）

- 本轮核实远程 `main` HEAD：文档-only `8b6a5c1dbf93cec020a13a0aa2723fc6aff63299`；最后代码/测试 SHA 仍为 `3d0352d21ca58c444113554d37e921ced9e19bb4`。GitHub compare 为 88 个后续提交，变更仅 README、HANDOFF、M6_RELEASE_READINESS、ROADMAP 与独立审核证据索引五份 Markdown，无源码、测试、依赖或 workflow 变化。
- 精确代码/测试 SHA 的 Go CI [#47485048094](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485048094) 与 Mobile CI [#47485047994](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485047994) completed/success。Go 1.26 #145564641254、Go 1.27 #145564641377、Android AAR #145564641026、iOS XCFramework #145564641268、paired artifact verifier #145565151975 均 completed/success；Go 1.26 API baseline step 按 workflow policy skipped，Go 1.27 对应 step success。无新 CI run；双平台产物复验仅覆盖代码/测试 SHA `3d0352d...`。
- 本轮按规程重读关键工程/审核文档，抽查 `client.go`、`transport.go`、`device.go` 的 Body 生命周期、响应上限、请求预算、redirect、Host authority 与设备校验；未确认新的确定性缺陷。属于开发者自查，不是独立审核；本地 Go 工具链和测试未执行。
- 已将独立审核证据索引的 main HEAD / compare 更新为 `8b6a5c1...` / 88 commits。真实上游、授权媒体/DRM、独立签名 oracle、低资源测量、M5、独立 M2/M3/M4 review、根 LICENSE/legal 与 Android/iOS/TV 实机验收仍 PENDING；不创建 stable tag/Release。
- 下一步：继续对固定代码/测试 SHA `3d0352d...` 做可自动化协议与解析契约审计，优先检查尚未覆盖的 M2 endpoint parity / response-shape fixtures；独立 Reviewer 另行完成 M2 carry-forward/M3/M4 targeted review。

## 当前状态回核（2026-12-05 15:20 +0800）

- 本轮状态文档写入 HANDOFF 前的远程 `main` HEAD：文档-only `4a3c757db2305405fca3a6f7afa594ec16033e55`。最后代码/测试 SHA 仍为 `3d0352d21ca58c444113554d37e921ced9e19bb4`；GitHub compare 为 83 个后续提交，完整变更文件仅 README、HANDOFF、M6_RELEASE_READINESS、ROADMAP 与独立审核证据索引五份 Markdown，无源码、测试、依赖或 workflow 改动。
- 精确代码/测试 SHA `3d0352d21ca58c444113554d37e921ced9e19bb4` 的 Go CI [#47485048094](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485048094) 与 Mobile bindings CI [#47485047994](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485047994) 均 completed/success。Go 1.26 #145564641254、Go 1.27 #145564641377、Android AAR #145564641026、iOS XCFramework #145564641268、paired artifact verifier #145565151975 均 completed/success；Go 1.26 API baseline 按 workflow policy skipped，Go 1.27 对应步骤 success。
- 本轮复核了持续开发规程、AGENTS、README、PROJECT_CHARTER、HANDOFF、ROADMAP、REVIEW_PROCESS、M6、证据索引及 M2/M3 canonical review；抽查 `client.go`、`transport.go`、`device.go` 的 Body 生命周期、response limit、请求预算、redirect、Host authority 和设备校验路径，未确认新的确定性缺陷。属于开发者自查，不是独立审核；未运行本地 Go 工具链或测试。
- 修正证据索引中的旧 HEAD/compare 记录；README、ROADMAP、M6 与 HANDOFF 当前状态已同步。无新代码/测试 SHA、无新 CI run；双平台产物复验仍只适用于 `3d0352d21ca58c444113554d37e921ced9e19bb4`。
- 下一项：独立 Reviewer 固定审查 `3d0352d21ca58c444113554d37e921ced9e19bb4` 的 M2 carry-forward/M3/M4；开发侧继续对未完成协议/解析契约做自动化审计和测试。FQNovel V103 SignRequestV3 同协议独立 oracle 尚未取得。真实上游、授权媒体/DRM、低资源实测、M5、独立审核、根 LICENSE/legal 与 Android/iOS/TV 实机验收仍 PENDING；不创建 stable tag/Release。

## 当前状态回核（2026-12-05 15:11 +0800）

- 本轮接手时远程 `main` HEAD：文档-only `31ae5c30c7291ccd62bcca60c1966b535fe9df71`。GitHub compare 核实最后代码/测试 SHA `3d0352d21ca58c444113554d37e921ced9e19bb4` 到该 HEAD 共 70 个后续提交，变更文件仅 `README.md`、`docs/HANDOFF.md`、`docs/M6_RELEASE_READINESS.md`、`docs/ROADMAP.md`；无源码、测试、依赖或 workflow 改动。
- 精确代码/测试 SHA `3d0352d21ca58c444113554d37e921ced9e19bb4` 的 Go CI [#47485048094](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485048094) 与 Mobile bindings CI [#47485047994](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485047994) 均 completed/success。Go 1.26 job #145564641254、Go 1.27 job #145564641377、Android AAR #145564641026、iOS XCFramework #145564641268、paired artifact verifier #145565151975 均 completed/success；Go 1.26 的 API-baseline step 按 workflow policy skipped，Go 1.27 对应 step success。
- 本轮重新读取持续开发规程、AGENTS、HANDOFF、ROADMAP、README、PROJECT_CHARTER、REVIEW_PROCESS、M6 门禁及相关 canonical M2/M3 review 档案；确认 secondary metadata review 是实现会话自审，不是独立审核，M3 rereview 仅对旧 SHA 的指定修复集 PASS WITH CARRY-FORWARD。不得将其扩展为当前完整 M2/M3/M4 独立通过。
- 本轮未修改产品源码/测试，未运行本地 Go 工具链；无新代码/测试 SHA、无新 CI run。双平台产物复验成功仍只适用于代码/测试 SHA `3d0352d...`，不代表真实上游、授权媒体/DRM、持续播放或设备验收。
- 下一项自动化工作：整理固定 SHA `3d0352d...` 的 M2 carry-forward / M3 / M4 独立审核证据矩阵，逐项关联原始 finding、修复 commit、当前源码路径、测试与精确 CI；同时继续寻找同协议、可追溯、可复现的 V103 SignRequestV3 独立 oracle。独立审核结论必须由独立 Reviewer 出具，开发者不得自审冒充。
- 根 LICENSE/legal、依赖再分发审批、独立 M2/M3/M4 review、API freeze、M5、真实上游/授权媒体/DRM、低资源测量及 Android/iOS/TV 实机验收仍 PENDING；不创建 stable tag/Release。

## 当前状态回核（2026-12-05 15:07 +0800）

- 当前远程 `main` HEAD：文档-only `7e0a126dd6f3aa76953e69087ff33979fb98f54e`（`docs: finalize verified core handoff snapshot`）。
- 最后代码/测试 SHA：`3d0352d21ca58c444113554d37e921ced9e19bb4`。GitHub compare 核实该 SHA 到当前 main 共 66 个后续提交，变更文件仅为 `README.md`、`docs/HANDOFF.md`、`docs/M6_RELEASE_READINESS.md`、`docs/ROADMAP.md`；无源码、测试、依赖或 workflow 改动。因此文档提交没有产生新的代码/测试 SHA。
- 精确代码/测试 SHA Go CI [run #47485048094](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485048094) 与 Mobile bindings CI [run #47485047994](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485047994) 均 completed/success。Go 1.26 job #145564641254、Go 1.27 job #145564641377、Android AAR #145564641026、iOS XCFramework #145564641268、paired artifact verifier #145565151975 均 completed/success；Go 1.26 API-baseline step 按 workflow policy skipped，Go 1.27 对应 step success。
- 本轮重新核实 main ref、66-commit compare 文件清单，以及两条精确代码 SHA workflow 的所有 jobs。没有修改产品源码/测试；本轮未运行本地 Go 工具链。双平台产物复验成功仍只适用于代码/测试 SHA `3d0352d21ca58c444113554d37e921ced9e19bb4`，不扩展到真实上游或实机。
- 下一项自动化工作：按 `docs/REVIEW_PROCESS.md` 将 canonical M2/M3 carry-forward 与当前代码路径逐项对照，整理独立 Reviewer 可直接复核的固定 SHA 材料；并继续寻找同协议、可追溯、可复现的 V103 SignRequestV3 独立 oracle。不能由开发者自审冒充独立审核。发布及真实环境门禁维持 PENDING。

## 当前状态回核（2026-12-05 15:01 +0800）

- 本轮状态同步前远程 `main` HEAD：文档-only `ae339746c063244e460b309c96ee7f7569afaf2e`（`docs: finalize verified core handoff snapshot`）。
- 最后代码/测试 SHA：`3d0352d21ca58c444113554d37e921ced9e19bb4`。重新读取该 commit 元数据，代码/测试变更仅为 `internal/v103sign/sign_v3_test.go`；GitHub compare 核实从该 SHA 到当前 main 的后续提交只改动 README、HANDOFF、M6_RELEASE_READINESS、ROADMAP 四份 Markdown，没有源码、测试、依赖或 workflow 变化。
- 精确代码/测试 SHA Go CI [#47485048094](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485048094) 与 Mobile bindings CI [#47485047994](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485047994) 均 completed/success。Go 1.26 job #145564641254、Go 1.27 job #145564641377、Android AAR #145564641026、iOS XCFramework #145564641268、paired artifact verifier #145565151975 全部 completed/success；Go 1.26 API-baseline step 按 workflow policy skipped，Go 1.27 对应 step success。
- 本轮重新核实 main、代码 SHA、54-commit compare 文件清单及精确 SHA 的 workflow/jobs；复查 Dynamic transport regression 与 SignRequestV3 边界测试的目标 commit 归属。未修改源码/测试，未运行本地 Go 工具链；没有新的代码/测试 SHA 或 CI run。
- series/detail secondary metadata 已有 parser、边界和 mobile JSON façade 测试，不重复实现。当前可执行的下一项是继续准备当前代码 SHA 的独立 M2 carry-forward/M3/M4 targeted review 资料，并逐条核对 canonical review carry-forward；并行寻找同协议、可追溯、可复现的 FQNovel V103 SignRequestV3 独立参考向量，不得以实现自身输出构造 oracle。
- 真实上游、授权媒体/DRM、持续播放、低资源测量及 Android/iOS/TV 实机验证未执行。根 LICENSE/legal、独立 M2/M3/M4 review、API freeze、M5 与维护者验收仍 PENDING；不创建 stable tag/Release。详见 [HANDOFF](docs/HANDOFF.md)。

## 历史状态快照（2026-12-05 14:48 +0800）

- 本轮开始时 GitHub 远程 `main` HEAD：文档-only `eb34c169f43fdeb16dd195633217b9076e436f91`。与最后代码/测试 SHA `3d0352d21ca58c444113554d37e921ced9e19bb4` 比较，42 个后续提交仅修改 README、HANDOFF、M6_RELEASE_READINESS、ROADMAP 四份 Markdown 文档；未改变源码、测试、依赖或 workflow。
- 最后代码/测试 SHA `3d0352d21ca58c444113554d37e921ced9e19bb4` 的 Go CI #47485048094、Mobile bindings CI #47485047994 均 completed/success。Go 1.26.x、Go 1.27.x、Android AAR、iOS XCFramework、paired artifact verifier jobs 全部 completed/success；Go 1.26 的 API-baseline step 按 workflow policy skipped，Go 1.27 对应 step success。
- 本轮复查 series/detail 附属字段 parser、边界 helper、单条与 batch 复用路径及 mobile JSON façade；确认既有测试覆盖 subtitle/right-text/secondary_infos、unknown kind、边界拒绝和 façade 序列化。未发现可据当前证据确认的新缺陷，不重复实现已存在功能。
- 本轮未修改产品源码/测试，未运行本地 Go 工具链；没有新增代码 SHA 或新 CI run。真实上游、授权媒体/DRM、持续播放、低资源设备测量及 Android/iOS/TV 实机均未验证。
- 下一步最高优先级：对 `3d0352d21ca58c444113554d37e921ced9e19bb4` 准备独立 M2 carry-forward/M3/M4 targeted review 输入，核对最近 canonical review 与 carry-forward；同时继续寻找可追溯的 FQNovel V103 SignRequestV3 独立向量。根 LICENSE/legal、独立审核、API freeze、M5、线上/授权媒体及实机门禁保持 PENDING；不得创建 stable tag/Release。

## 2026-12-05 14:44 接手审查校正

- 本轮状态文档同步前远程 `main` HEAD：文档-only `cf1ee5dad1eddde12e8af59dba26d1c030451997`；最后代码/测试 SHA：`3d0352d21ca58c444113554d37e921ced9e19bb4`。该代码 commit 仅变更 `internal/v103sign/sign_v3_test.go`；其后提交仅为状态文档同步。
- 精确代码 SHA 的 Go CI #47485048094、Mobile CI #47485047994 均 completed/success；Go 1.26/1.27、Android AAR、iOS XCFramework、paired artifact verifier jobs 全部 success。未运行本地 Go 工具链。
- 本轮重新检查 SignRequestV3 实现、固定熵回归及签名兼容档案，并检索 FQNovel V103 SignRequestV3 独立向量。未找到同时具备同协议、可追溯来源和可复现输入/输出的独立 oracle；其他签名协议资料不能替代。不得伪造 golden test 或用实现自身输出自证。
- series/detail 附属字段与移动 JSON façade 已由现有代码/测试覆盖，不再作为待开发项。下一步准备当前代码 SHA 的独立 M2 carry-forward/M3/M4 targeted review，并继续审计有明确证据的自动化问题。
- 真实上游、授权媒体/DRM、低资源设备测量、M5 和实机门禁仍 PENDING；不发布 stable。详见 [HANDOFF](HANDOFF.md)。

## 2026-12-05 14:38 当前状态回核

- 本次文档同步开始时 main HEAD：文档-only `347c73e254afea4747d62b6b26d932f5681aea10`；代码/测试 SHA：`3d0352d21ca58c444113554d37e921ced9e19bb4`。
- 精确 SHA Go CI #47485048094（Go 1.26.x/1.27.x）与 Mobile CI #47485047994（Android、iOS、paired verifier）全部 jobs completed/success。
- 本轮未运行本地 Go 工具链。下一项为 series/detail 附属字段与移动 façade 审计。详见 [HANDOFF](HANDOFF.md)。

## 2026-12-05 14:32 接手复核

- 当前 main 最近提交：`ded158064d4c70ca189becfbe28b36cb06feb9a7`（文档-only）；代码/测试 SHA：`3d0352d21ca58c444113554d37e921ced9e19bb4`。
- 精确 SHA Go CI #47485048094、Mobile CI #47485047994 均 completed/success；Go 1.26 API-baseline step skipped 属 workflow policy，其余必需步骤成功；Android、iOS 与 paired verifier 成功。未运行本地工具链。
- 独立 V3 向量检索结果：公开 TikTok SignerPy 兼容向量与 FQNovel V103 SignRequestV3 协议不匹配，商业 API/逆向文章不构成可审计 oracle；不采纳、不宣称 golden verification。
- 下一项自动化切片：审计 series/detail 的 `secondary_infos`、subtitles、right-text 等附属字段与跨平台 façade 映射，基于源码和真实 fixture 补测试。完整事实与证据层级见 [HANDOFF](HANDOFF.md)。

---

## 2026-12-05 接手审计基线

- 本轮开始时远程 `main` HEAD：`da4d1c0e3fa94974280aef1a5e660c4904743dbe`（文档-only）；最后代码/测试 SHA 仍为 `3d0352d21ca58c444113554d37e921ced9e19bb4`。
- 精确 SHA 的 Go CI #47485048094 与 Mobile bindings CI #47485047994 已 completed/success；Go 1.26/1.27、Android、iOS 和 paired artifact verifier 均成功。没有把后续文档提交误记为新的代码/测试验证。
- 当前自动化优先项仍为取得有来源的 V3/签名层独立参考向量；不得以实现自身输出作为黄金标准。其后进行当前代码 SHA 的独立 M2 carry-forward/M3/M4 targeted review。

## 2026-12-05 当前状态快照（3d0352d SignRequestV3 边界测试 — Go/Mobile/产物复验全绿）

- 当前代码/测试 SHA：[3d0352d21ca58c444113554d37e921ced9e19bb4](https://github.com/xiaobei206/beixiaoguo-core/commit/3d0352d21ca58c444113554d37e921ced9e19bb4)。本轮新增精确 UTF-8/保留字符 Query 编码向量、8 KiB 参数不截断、V3 空 Body 与 nil Body 的 header 语义差异、秒边界 ts/x-khronos/_rticket 一致性，并扩展非正时间戳拒绝测试。
- Go CI [#47485048094](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485048094) 与 Mobile bindings CI [#47485047994](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485047994) completed/success。Go 1.26 #145564641254、Go 1.27 #145564641377、Android AAR #145564641026、iOS XCFramework #145564641268、paired verifier #145565151975 全部成功。
- Android artifact #15917752871（13,046,728 bytes，ZIP SHA-256 `0989ae153d9c7883715696fecb5810dafb2081ae9dd7d9417093ff9fdeb6127d`）；iOS artifact #15917901896（20,213,046 bytes，ZIP SHA-256 `4ea0c96a2257e8239bbef996d94c8ac2db66c3468d74d8340708a36599c67a8c`）。Verifier PASS：产物 checksum、源码 SHA、workflow run、module sums 与 public API snapshots 一致。
- 本地 Go 工具链未运行。以上是自动化边界/签名回归，不是由独立设备抓包得出的完整签名黄金向量，也不证明真实上游、获授权 DRM/媒体、持续播放或实机。

**下一步：** 获取有来源的独立签名参考向量，优先核对中文/特殊参数、空 Body、长参数和时间戳的算法输出；随后请求独立 M2 carry-forward/M3/M4 targeted review。根 LICENSE/legal、API freeze、M5、live protocol/authorized DRM、设备测量/实机与维护者签署仍 PENDING；不发布 stable。

> 此分隔线后的旧状态、排队记录和 CI 结果均为按时间保存的历史 checkpoint，只适用于其中明确注明的 SHA；当前状态以本节为准。

---

## Mobile CI 状态快照（2026-12-05 00:28 +0800）

- 精确代码/测试 SHA `396f11c3ea5a3840828f83a4ded64c6f372c5352` 的 Go CI 双版本已 success（run #47375887138）。
- Mobile run [#47375887130](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47375887130)：Android AAR job #145190744291 completed/success，已上传 artifact #15862127685（13,042,425 bytes）；iOS XCFramework job #145190745054 仍 queued，artifact verifier 未完成。Mobile 不标记全绿。
- 在双平台产物 verifier 结束前不做新的运行时代码/测试 push，以免取消当前 iOS queue；可继续只读审计并维护交接。下一次 source commit 的精确 SHA 必须重新通过 Go 与 Mobile workflow。

---

## CI 最终进度补充（2026-12-05 00:27 +0800）

- 当前代码/测试 SHA `396f11c3ea5a3840828f83a4ded64c6f372c5352` 的 Go CI [#47375887138](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47375887138) 已 completed/success：Go 1.26.x job #145190737201 和 Go 1.27.x job #145190736652 均通过 guards、module verify、gofmt、vet、test、race、build；API baseline 在 Go 1.27 成功，在 Go 1.26 按策略跳过。
- 同一 SHA Mobile bindings CI [#47375887130](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47375887130) 最近一次查询仍 queued。Android AAR job #145190744291 当时正在 Bind，iOS XCFramework job #145190745054 queued，artifact verifier 尚未最终运行；继续标记 PENDING。
- 本次仅记录 Go 结果，不改变代码 SHA。文档更新不匹配当前 Go/Mobile workflows 的 `paths` filter，不会取消上述绑定验证。
- 下一项：获取 396f 精确 SHA 的 Android/iOS/artifact verifier 最终结果。全部验证完成后再继续下一次源代码/测试 push，尽量避免取消尚未结束的移动绑定 job。后续继续 no-scene Multi route terminality 与 KeyMaterial 不变量审查；独立 M2/M3/M4 review、Root LICENSE/legal、M5、真实上游/授权 DRM、旧设备测量与实机验收仍 PENDING。

---

## 最新自动化进度（2026-12-05 00:26 +0800）

**当前代码/测试 SHA：** [`396f11c3ea5a3840828f83a4ded64c6f372c5352`](https://github.com/xiaobei206/beixiaoguo-core/commit/396f11c3ea5a3840828f83a4ded64c6f372c5352)。

- 本轮追加 `TestPlaybackNoSceneMultiParseFailureAdvancesToLegacy`，覆盖 no-scene Multi 的 parse-error 允许继续降级到 Legacy，并断言诊断、请求次序与最终 stream/KeyMaterial 归属。本次只变更测试，不改生产源码/API/依赖/绑定。
- 前一代码 SHA `c8f1e3f931cf6f2acee22965123b48713a0b6bb0` 的 Go CI #47375426755 两个 Go 版本全部 success；其 Mobile run #47375426793 在新 push 后 cancelled。Android AAR job 曾 success，但 iOS 与产物复验未完成，不能记为双平台通过。
- 精确 SHA `396f11c3ea5a3840828f83a4ded64c6f372c5352` 的 Go CI [#47375887138](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47375887138) 查询时仍 in progress；Mobile CI [#47375887130](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47375887130) 查询时 queued。测试、race/build、iOS 和 artifact verifier 尚待最终结果。
- 本地未执行 Go 工具链。真实上游、授权 DRM/媒体、M5 consumer integration、物理设备与低端设备测量均未由这些 fixture/CI 证明。

**下一步：** 等待并核验精确 SHA 的全部相关 CI；失败按日志修复。然后继续 no-scene Multi endpoint-unavailable、Dynamic terminal errors 与 protected-stream KeyMaterial 跨路线不变量测试，并对固定 SHA 请求独立 M2/M3/M4 review。Root LICENSE/legal、M5、live protocol/DRM、旧设备资源测量和 Android/iOS/TV 实机门禁保持 PENDING；不创建 stable Release。

---

## CI 结果校正（2026-12-05 00:24 +0800）

- 代码/测试 SHA [`c8f1e3f931cf6f2acee22965123b48713a0b6bb0`](https://github.com/xiaobei206/beixiaoguo-core/commit/c8f1e3f931cf6f2acee22965123b48713a0b6bb0) 的 Go CI [#47375426755](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47375426755) 已最终 completed/success：Go 1.26.x #145189122670、Go 1.27.x #145189123268 的 guards、module verify、gofmt、vet、go test、race 和 build 均成功；Go 1.26 API baseline 按 policy skipped，Go 1.27 baseline passed。
- 同 SHA Mobile bindings CI [#47375426793](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47375426793) 总体仍 queued；Android AAR job #145189132573 success，iOS XCFramework job #145189131685 queued，artifact verifier 尚未产生结果。保持 Mobile/iOS/artifact 状态为 PENDING，不将 Android 单端结果视为双平台通过。
- 本次只更新状态，不改变代码/测试 SHA。此前 00:23 部分是查询时的早期快照，现以本节 Go CI 最终结果为准。
- 下一项自动化工作：核验 iOS 与 artifact verifier；继续审计 no-scene Multi parse-error 进入 Legacy 路线的行为并补充针对性回归，然后继续 M3 terminality/KeyMaterial 不变量。独立 M2/M3/M4 review、Root LICENSE/法律、M5、真实服务/授权 DRM、低端设备测量与实机验收保持 PENDING。

---

## 当前开发状态（2026-12-05 00:23 +0800）

**当前代码/测试 SHA：** [`c8f1e3f931cf6f2acee22965123b48713a0b6bb0`](https://github.com/xiaobei206/beixiaoguo-core/commit/c8f1e3f931cf6f2acee22965123b48713a0b6bb0)（`test: isolate no-scene Multi stream key material`）。本次仅增加 `playback_test.go` 的自动化回归，没有运行时代码/API/依赖/移动绑定变更。

- 新增 `TestPlaybackNoSceneMultiSelectionDoesNotLeakKeyMaterialFromMulti`，覆盖普通 Multi V5 返回合法但 codec 不受支持的受保护 stream 后，resolver 转入 no-scene Multi 并选中不同 stream/key 的情况；验证最终 Playback 与 Selection 只拥有 no-scene 候选的 KeyMaterial、Multi selection miss diagnostics 及请求路线顺序。
- 精确 SHA Go CI [#47375426755](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47375426755)：Go 1.26.x job #145189122670、Go 1.27.x job #145189123268 均 in progress。guards、module verify、gofmt 已成功；vet 正在执行，test/race/build 尚 pending。当前不可标记 Go CI 通过。
- 精确 SHA Mobile bindings CI [#47375426793](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47375426793)：Android job #145189132573 正在安装 SDK/NDK，iOS job #145189131685 queued，artifact verifier 尚无结果。当前不可标记 Mobile CI 通过。
- 上一代码/测试 SHA `0d30cc6edb63e57799efc68d1876e752799cb871` 的 Go CI #47374147601 completed/success；其 Mobile CI #47374147669 的 Android job #145184655627 success，但 iOS job #145184656275 当时 queued，未确认 verifier 完成。不能称该 SHA 双平台产物验证全绿。
- Passport refresh registration HTTP 503 E2E SHA `0a9beaef12d933fa0d60ba755a009216d6b07455` 的 Go CI #47370391262 以及 Mobile CI #47370391280 已确认全部 jobs success（Android #145171437092、iOS #145171437599、artifact verifier #145179016576）。这只证明旧 SHA，不替代当前 c8 的验证。
- 未执行本地 Go 工具链；未执行真实上游、授权 DRM/媒体、消费端集成或实机测试。

**下一步：** 优先完成 c8 精确 SHA 的 Go 1.26/1.27、Android、iOS 和 artifact verifier 状态核查；失败则根据真实日志做最小修复。随后继续审查 no-scene Multi endpoint-unavailable/parse-error 分支、Dynamic 终止错误/身份刷新终止性与受保护 stream KeyMaterial 归属测试。固定 SHA 后请求独立 Reviewer 对 M2 carry-forward 和 M3/M4 适用范围复审。Root LICENSE/法律、M2/M3/M4 独立审核、M5、真实 upstream/授权 DRM、老设备测量和实机验收保持 PENDING；不发布 stable。

---

## CI 最终轮询（2026-12-05 00:05）

- `0a9beaef12d933fa0d60ba755a009216d6b07455` Go CI #47370391262 completed/success：Go 1.26.x/1.27.x dependency, format, vet, test, race, build 全部成功。
- Mobile CI #47370391280 的 Android AAR job success（Bind/archive verify/upload）；iOS XCFramework job 最后查询仍 queued，artifact verifier 未完成。Mobile 整体不标记通过。
- 下一步：核验 iOS 与 artifact verifier 后继续 M3 自动化审计。本地测试未执行。

---

## CI 进度补充（2026-12-05 00:04 +0800）

- 精确代码 SHA `0a9beaef12d933fa0d60ba755a009216d6b07455`：Go CI #47370391262 两个 Go 版本的 module verify、gofmt、vet、普通测试均通过；race tests 正在运行，build 尚未执行完成。Go workflow 尚未最终完成。
- Mobile CI #47370391280：Android AAR 正在 Bind；iOS XCFramework queued；artifact verifier 未出结果。不能标记双平台/产物验证通过。
- 初始 SHA `5f333236...` 的 Go CI 因额外空行 fmt-check 失败，已在 `0a9beaef...` 修复；其 Mobile run 被取消，不计成功。
- 下一步：继续核验 `0a9beaef...` 的 race/build、Android/iOS 与 artifact verifier，失败按日志修复。本地 Go 测试未执行。

---

## 2026-12-05 Passport refresh registration HTTP failure E2E

- 最新代码/测试 SHA：`0a9beaef12d933fa0d60ba755a009216d6b07455`。新增真实 `passportMiniReelIdentityProvider` + Dynamic 110001 + refresh registration HTTP 503 fake-transport E2E；断言保留 `CodeDeviceRejected`、只初始激活一次、注册仅一次刷新、Dynamic 不用旧身份重试、diagnostics 记录 refresh transport failure、ProfileStore 不变及请求预算/顺序。
- 初始测试提交 `5f3332360fa25fe403de41659b92d935d89fc397` 的 Go CI #47370300931 因 Go 1.27 fmt-check 的额外空行失败；已在 `0a9beaef...` 修正。初始 Mobile CI #47370300952 后续被新提交取消。
- 精确 SHA `0a9beaef...` Go CI #47370391262 与 Mobile CI #47370391280 已启动。最近一次状态：Go 1.26.x/1.27.x 均 in_progress（Go 1.27 已过 fmt，正在 vet）；Android AAR in_progress；iOS XCFramework queued。**CI 尚未最终通过，artifact re-verification 也尚未确认。**
- 本地 Go 测试未执行；不将 GitHub Actions 说成本地测试。之前 `445eb026...` 的 Go/Mobile 全绿不替代新 SHA 的 CI。
- 下一步：核验精确 SHA 的 Go 双版本、Android、iOS、artifact verifier；若失败按 job log 修复。其后继续 M3 Dynamic error/terminality、DRM-KeyMaterial 与 no-scene Multi fallback 自动化审查，并请求独立 M2/M3/M4 targeted review。Root LICENSE/法律、M5、真实 upstream/授权媒体和设备验收继续 PENDING。

---

## 2026-12-05 CI 状态校正与 Passport refresh failure 范围澄清

- 当前代码/测试 SHA：`445eb026606e9b5493ecd9537f4831718be1b34e`；本次交接文档提交之前 main 文档 HEAD 为 `d8bddf51f2805671e8493ed5dce78d806215ba8e`。
- 精确 SHA Go CI #47368019606：Go 1.26.x #145163021863、Go 1.27.x #145163021484 均 completed/success。
- 精确 SHA Mobile bindings CI #47368019643：Android #145163022014、iOS #145163021424、artifact re-verification #145167352889 均 completed/success。
- 测试边界：`TestV103PlaybackKeepsRejectedIdentityFailureWhenRefreshFails` 使用注入式 provider 返回通用错误，不能等同于真实 Passport provider 的注册 HTTP 非 2xx。真实 Passport provider + Dynamic 110001 + refresh registration HTTP failure 的 E2E 仍待实现。
- 本地 Go 1.26+ 测试未执行；不将 GitHub Actions 结果称为本地测试。真实 upstream、授权 DRM、M5 与实机验收仍未验证。

---

## 2026-12-04 自动化进度补充（Dynamic second-rejection terminality test）

当前代码/测试 SHA：`445eb026606e9b5493ecd9537f4831718be1b34e`。本轮修正新增 Passport provider + Dynamic 第二次 110001 终止性 E2E 测试中的断言矛盾：测试原先先要求 ResolvePlayback 不得返回错误，随后又要求同一调用必须返回错误。现改为要求返回错误并检查稳定码 `CodeDeviceRejected`。

- 修复提交：`445eb026606e9b5493ecd9537f4831718be1b34e`（仅修改 `playback_v103_identity_routes_test.go`）。
- 精确 SHA Go CI #47368019606：Go 1.26.x #145163021863、Go 1.27.x #145163021484 均 completed/success，guards、module verify、gofmt、vet、go test 均通过。
- 精确 SHA Mobile CI #47368019643 在本记录写入时仍 queued；须后续核对 Android AAR、iOS XCFramework 和 artifact verifier。前一 SHA `f106617...` 的 Mobile success 不可替代 445 SHA 证据。
- 前一 SHA `f106617...` 的 Go CI #47367430636 双版本因上述测试逻辑矛盾在 go test 阶段失败；已保留失败历史，不计通过。
- 下一步：补充真实 Passport provider 刷新注册失败（HTTP 非 2xx）的端到端 fake-transport 场景，验证不激活失败身份、不重试被拒绝身份、保留原始 CodeDeviceRejected、记录 refresh diagnostics 且不修改 catalog ProfileStore；随后请求独立 M2/M3/M4 targeted review。
- 所有线上 Passport、授权 DRM/媒体、持续播放、旧设备性能和实机结论仍未验证；LICENSE/法律、M5 与 owner sign-off 门禁保持开放。

---

## 2026-12-04 自动化进度补充（current main：代码/测试 SHA 5bccc4a）

当前代码/测试 SHA：5bccc4a37f0c04c67d8cadc3f34cacb41ab1ae06。相对前一 docs/main HEAD c6e50a4fd2d50445260cb1d856972486d368cbdf，Compare 为 4 commits，只有 playback_v103_identity_routes_test.go 改动（+240 行），无生产源码、公开 Go/mobile API、依赖或绑定实现变化。

- Go CI [#47364996655](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47364996655)：精确 SHA 双版本 completed/success；Go 1.26.x、1.27.x 均通过 guards、module verify、gofmt、vet、test、race、build；1.27 API baseline passed，1.26 按 workflow policy skipped。
- Mobile CI [#47364996705](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47364996705)：精确 SHA completed/success；Android job #145152274637、iOS job #145152274292、artifact verifier #145153364933 均 success。
- AAR #15854928885（13,042,227 bytes，SHA-256 863389984ae2e2acd16a9d0f2d61f0b9d636bf4994dae56e5a97f1de96636253）；XCFramework #15856980304（20,206,593 bytes，SHA-256 404c64170381b84e996ecf63732472bb55918409dacb345b4e62d0cfbdd50042）。Verifier 实际下载并检查 manifests、source SHA/run ID、module sums、public API snapshots 与 notices。
- 本地 Go 1.23.2 低于仓库最低 Go 1.26+；没有声称本地 Go 测试通过。中间 SHA 03278cca... 的测试因空 GET 的 http.NoBody 断言失败，9e451325... 修正，最终 5b 的双版本 Go CI 成功。

M3 新增真实 Core Passport provider + 加密注册响应解密 + Dynamic 110001 same-route retry 的集成测试；全链路用 fake transport，不能证明 live service acceptance、真实业务码根因或 DRM/设备播放。

本轮另完成 series detail secondary metadata 复核：CatalogSeriesDetail 的右侧文本、字幕、secondary rows、platform、age gate、heat、播放/关注/点赞数都已实现，单条与 batch 共用 parser，既有 bounded tests 覆盖；未重复建模。该复核是实现会话自查，不是独立 Reviewer 结论。

M2-RR-P2-01/02/03 的整改与测试在当前代码树中，但须独立 Reviewer 对固定 SHA 重审后才可关闭。仍开放：M2/M3/M4 独立 review、合法脱敏上游证据、Spade/DRM 授权解密、持续播放、Android/iOS/TV 实机与旧机资源测量、M5 consumer integration、Root LICENSE/法律审批及 owner sign-off。
# 路线规划（Roadmap）

> **开发状态（2026-12-04）：Core 持续开发已恢复。** 持续审查、修复、自动化测试、原子提交和交接；不等待人工实机测试才继续可自动化 M2/M3/M4。发布仍受根 LICENSE、独立审核、M5、真实服务/授权媒体和实机验收门禁约束，不提前创建 stable tag/Release。

**当前代码/测试 checkpoint：** 5bccc4a37f0c04c67d8cadc3f34cacb41ab1ae06（代码/测试 SHA；后续文档提交不改变本 SHA）。
- Go CI [#47364996655](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47364996655)：Go 1.26.x job #145152264827 与 Go 1.27.x job #145152264233 均 success；release/dependency/API guards、module verify、gofmt、vet、test、race、package build 均通过。Go 1.27 API baseline passed，Go 1.26 baseline 按 workflow policy skipped。
- Mobile CI [#47364996705](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47364996705)：Android #145152274637、iOS #145152274292、artifact verifier #145153364933 全 success。AAR #15854928885（13,042,227 bytes；SHA-256 863389984ae2e2acd16a9d0f2d61f0b9d636bf4994dae56e5a97f1de96636253）；XCFramework #15856980304（20,206,593 bytes；SHA-256 404c64170381b84e996ecf63732472bb55918409dacb345b4e62d0cfbdd50042）。Verifier 验证 source SHA/run ID、checksums、module sums、public API snapshots 和 third-party notices。
- 上一个完整双端 artifact checkpoint 25254860883047de857ba8caf0dc8d39aff1aa9e 的 Go run #47361021814 与 Mobile run #47361021907 也最终均 success；其 artifacts 属于 252，不与当前 5b 混用。
- 本地 Go 1.23.2 低于仓库 Go 1.26+ 门槛，不计本地测试通过。中间 032 SHA 的过严空 GET Body 断言曾失败；9e 修正后 5b 的 Go/Mobile 均完整通过。

**M3 自动化覆盖更新：** 新增真实 Passport provider 的 Dynamic 110001 end-to-end fake-transport 流程，覆盖以注册 seed 加密的 Passport 响应、真实 provider 解密、best-effort activation、VideoTab B→A / Single fallback、Dynamic refresh 与 same-route retry；并断言 device/install/CDID/EGDI、V5 signer headers、ROM version、总预算与 catalog ProfileStore 隔离。另已复核 series detail secondary metadata：单条与 batch 共用 parser，RightText、Subtitles、SecondaryInfos、Platform、AgeGate、Heat、PlayCount、FollowCount、DiggCount 已实现且 bounded tests 已存在。均为代码检查/合成 fixture，不等同真实上游或 DRM 验证。

**M2 follow-up 复核状态：** 当前 main 已有 DeviceProtocol request Body close-guard 与 once-only 关闭测试、GET/HEAD × 301/302/303/307/308 同源 redirect 测试，以及 legacy Transport GoDoc 的 GET/HEAD allowlist 说明；精确 252 SHA Go CI 已执行相关测试。仍需独立 Reviewer 固定当前代码 SHA 复审 M2-RR-P2-01/02/03 后，才可正式关闭历史审核 carry-forward。

**当前下一步：** 已有通用注入式 identity provider refresh-failure 测试及 Passport Dynamic 第二次 110001 终止性测试；仍缺真实 passportMiniReelIdentityProvider 在 Dynamic 110001 后遇到注册 HTTP 非 2xx 的 wire-level E2E。下一项应补该路径，验证不激活失败身份、不复用被拒绝身份、错误码/diagnostics 与 ProfileStore 隔离。并行请求独立 Reviewer 固定 SHA 重审 M2-RR-P2-01/02/03 和 M3/M4 适用边界。真实服务/授权 DRM、M5 消费端集成、Root LICENSE/法律审批、旧设备测量与实机验收仍开放。

**Client lifecycle 修复范围：** `withClientOperation` 在同步 callback 返回后再次检查 context；SearchSuggestions、HotSearch、SearchCues、NewReleases、GetSeriesSeasons、GetCatalogCategories、GetCatalogCategoryLanding、GetSeriesRecommendations、ShortFilterPanel、ShortFilter 的同步解析/验证现均位于单次 Client operation 中。新增通用迟到 callback 测试和十方法阻塞 parser/fake Transport 测试；不改变公开 Go/mobile API，也不增加依赖。

## 总览

| 阶段 | 目标 | 状态 |
|---|---|---|
| M0 | 项目章程、架构、兼容、性能、测试、规则和交接档案 | 档案已建立；许可证待维护者确认 |
| M1 | Go Core 骨架、工具链、测试框架、CI | 工程骨架、M1.1 双版本 CI 与独立审核通过 |
| M2 | 设备、Transport、签名、协议和目录能力 | 设备生命周期、签名/Transport 边界及多个目录 vertical slice 已实现；当前 main 的 DeviceProtocol Body 关闭、GET/HEAD 五状态 redirect 和 Transport GoDoc 均有对应代码/测试，精确 SHA Go CI 通过；相关历史 carry-forward 等待独立 re-review。真实注册/激活业务语义、真实目录协议/签名证据、设备闭环、生产 Store 责任、旧 Android 资源测量与 License 决策仍开放 |
| M3 | Playback / signing / identity / DRM KeyMaterial | Current code/test SHA 3d035 adds V3 query, body and timestamp boundary regressions; Go 1.26/1.27, Android, iOS and artifact verifier all pass. Source-backed cryptographic golden vectors, independent M3 review, authorized live DRM and sustained playback remain open |
| M4 | Android AAR 与 iOS XCFramework 绑定 | SHA 3d035 Go 1.26/1.27, Android AAR, iOS XCFramework and paired artifact verification all successful; independent M4 review, consumer integration and physical-device acceptance remain open |
| M5 | 新 Android 应用集成及老设备验收 | 本 Core 仓库不含 UI；消费端 `beixiaoguo-android` 集成/低端设备验收尚未在其仓库执行 |
| M6 | 首个稳定 Release 和后续维护机制 | CI/artifact gate green at SHA 3d035; root LICENSE/legal approval, dependency redistribution review, independent M2/M3/M4 reviews, API freeze, M5 integration, live upstream/authorized media and device acceptance, owner sign-off remain pending; no stable release |

---

## M0 — 项目初始化与档案

### 工作项
- [x] 确认新仓库存在且是空仓库。
- [x] 建立项目 README 与 AI/人工协作规则。
- [x] 记录旧 SDK v1.0.3 与已验证播放行为。
- [x] 定义轻量模块化单体方向。
- [x] 定义旧设备性能策略。
- [x] 定义参考 `lvguo-core` 的兼容修复工作流。
- [x] 建立测试策略、决策记录与新会话交接。
- [ ] 维护者确认新仓库许可证。

### 验收
仓库档案能够独立回答：项目做什么、如何分层、为什么不照搬外部架构、怎么保护老设备、怎么验证协议修复、下一步做什么。

## M1 — Core 工程骨架

### 工作项
- [x] 创建 Go Module：`github.com/xiaobei206/beixiaoguo-core`。
- [x] 确认 Go 工具链、gomobile 固定版本及 CI runner；见 `docs/TOOLCHAIN.md`。
- [x] 实现最小公开 Client、Options、稳定错误类型。
- [x] 建立可注入的 Transport 与 ProfileStore 边界。
- [x] 建立本地 fixture server、fake transport、测试目录和脱敏规则。
- [x] 配置 gofmt、go vet、go test、race 检查入口与 GitHub Actions；M1 及 M1.1 双版本结果均已实跑。
- [x] 完成本地假服务器端到端样例，覆盖取消/超时路径。
- [x] 增加基础 benchmark 与测量记录格式；开发机记录见 `docs/benchmarks/`。
- [x] 建立低端设备清单模板和分阶段测量方法；实际测量按 M2/M4/M5 执行。

### 验收
- 新仓库从干净 checkout 可以重复测试。
- CI 对当前 commit 的结果可查。
- 无真实上游网络依赖的单元/协议测试可以运行。
- 没有无必要的大型依赖。
- M1 只建立测量方法与设备清单；不得把尚无移动产物时的开发机测量写成 Android 实测。

## M1 — 实施与验证记录（2026-12-03）

- 代码实现提交：[4aa2ba2](https://github.com/xiaobei206/beixiaoguo-core/commit/4aa2ba2bf34651ff763eeec2b975bf2276fa8d61)。
- CI 工作流修正提交：[0e40d73](https://github.com/xiaobei206/beixiaoguo-core/commit/0e40d7343e5bd94e28c00d54bd50754c8736bd8d)。
- GitHub Actions [run #2](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47017239015)：**success**。Go 1.26.x 与 Go 1.27.x 两个 job 均通过依赖校验、gofmt、vet、go test、race 和 build。
- 本地开发机 smoke test：make lint、make test、make test-race、make build、make bench 均通过；本地环境 Go 1.23.2，测试时临时把 go.mod 版本降至 1.23.0，结束后恢复提交值 1.26.0。目标版本的正式通过证据以 GitHub Actions 为准。
- 开发机 benchmark 见 [记录](benchmarks/2026-12-03-m1.md)，不代表 Android 实机性能。
- **仍未完成的验收门禁：** 低端 Android 真实设备启动/内存/CPU/请求资源基线；设备型号、系统 API、SoC/RAM 及运行数据尚未采集。仓库 License 仍待维护者确认。
- 代码范围严格限于最小 Go 工程、注入边界、测试与 CI；未实现上游协议、设备注册、签名、目录、播放/DRM、gomobile 绑定或 Android UI。
- 当前暂停后续大规模开发，等待独立架构审核；审核和设备实测完成前不启动 M2。

## M1.1 — 网络与跨平台 API 边界加固

### 工作项
- [x] 默认 HTTP Client 拒绝跨 Origin 自动重定向；同 Origin redirect 仍按受控规则工作。
- [x] 将 `net.Error.Timeout()` 纳入超时错误分类；覆盖 DNS、拨号与 Response Body 读取超时。
- [x] Profile 保存入口复制 `[]byte`，并明确调用方与 Store 的数据所有权。
- [x] 明确 Go 原生 API 与未来 `bindings/mobile` façade 的边界，不在本阶段生成绑定或实现 UI。
- [x] 将性能测量拆分到 M1 方法/设备清单、M2 Core 请求、M4 绑定产物、M5 完整应用。
- [x] 重新运行 Go 1.26.x / 1.27.x 的完整 CI；见 M1.1 验证记录。

### 验收
- 跨 Origin 目标不会收到带自定义签名 Header 的请求；同 Origin redirect 回归通过。
- DNS/拨号网络超时和响应体读取阶段超时均稳定映射为 `CodeTimeout`。
- 修改调用方原始 Profile 切片不会改变 Store 收到的数据。
- 移动绑定设计独立成文；没有把不兼容 Go 类型暴露到未来 façade 的承诺。
- 双版本 CI 完整通过；未生成 Android/iOS 产物，不宣称移动兼容已经验证。

## M1.1 — 实施与验证记录（2026-12-03）

- 功能实现提交：[98add5d](https://github.com/xiaobei206/beixiaoguo-core/commit/98add5dc558ef1fccf37cd089b252c6acc043fec)。
- gofmt 修正提交：[a5cc1ef](https://github.com/xiaobei206/beixiaoguo-core/commit/a5cc1ef4ceb52009c564de58273472c085e0e4e4)。
- 测试文件最后一处顶层声明格式修正：[8265ae2](https://github.com/xiaobei206/beixiaoguo-core/commit/8265ae20083fd8c5dcf89112d474312139395b80)。
- GitHub Actions [run #3](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47019082402)：**success**。Go 1.26.x、1.27.x 均通过 go mod verify、gofmt、vet、普通测试、race 和 build。
- 期间两次 M1.1 CI 尝试因 gofmt 门禁失败：第一轮四个 Go 文件未格式化；第二轮只剩 client_test.go 顶层声明之间缺空行。修正后 run #3 全部通过，未隐藏失败记录。
- 测试新增跨 Origin 重定向拦截和同 Origin 跳转兼容、DNS/拨号超时分类、Response Body 读取超时和 Profile.Data 深拷贝回归。
- 新增 [MOBILE_BINDINGS.md](MOBILE_BINDINGS.md)，明确 root Go API 是原生接口，未来只对独立 bindings/mobile façade 做 gomobile bind；本阶段未生成绑定。
- 性能测量阶段调整为 M1 方法/设备清单、M2 Core 请求、M4 AAR/XCFramework、M5 完整应用。
- 独立审核已通过，审核归档见 [M1.1 Review](reviews/2026-12-03-m1.1-review.md)。M2 可以开始，但须落实审核报告中的 carry-forward 项。

## M1.1 — 独立架构审核（2026-12-03）

- 审核报告：[M1.1 独立审核](reviews/2026-12-03-m1.1-review.md)。
- 结论：**PASS WITH CARRY-FORWARD**；未发现阻止 M1.1 通过的 P0/P1 缺陷。
- 审核范围：M1.1 代码 commit `8265ae2`，以及审核时 main 文档 HEAD `9f53e09`。
- CI：Actions run #3 对 Go 1.26.x / 1.27.x 的测试、race、vet、build 均成功。
- M2 必须继承的事项：自定义 Transport 重定向边界、签名请求 redirect policy、ProfileStore.Load 快照契约、响应体上限、HTTP/2 并发预算。

## M2 — 设备、请求与目录能力

### M2 开工前继承的 M1.1 审核事项
- [x] 在 Transport GoDoc 说明自定义 Transport 的重定向责任；默认防护不会自动包住自定义 `http.Client`。
- [x] 将 ProfileStore.Load 独立快照要求提升为 MUST；Client 防御性复制，并有别名 Store 回归测试。
- [x] 签名请求与注册/激活请求禁用自动 redirect；覆盖 301/302/303/307/308，未签名安全 GET 只允许 same-origin。
- [x] Response Body 读取硬上限 8 MiB，超限返回稳定 CodeResponseTooLarge。
- [x] Core 级 in-flight semaphore 默认 4、operation request budget 默认 4；不依赖 MaxConnsPerHost 限制 HTTP/2 streams。

### 工作项
- 迁移并重新组织匿名设备注册、激活、档案持久化和轮换。
- 在 M1.1 边界基础上建立 Transport 的超时、取消、重试分类和统一请求预算。
- 测量 Go Core 请求数、分配量和响应体处理成本，记录真实设备数据（无设备数据时明确标记未测量）。
- 独立整理签名家族；确认内置/远程签名服务的真实契约。
- [x] 迁移搜索建议/提示、热搜、发现、短剧/演员榜单、上新日历和小说分类 front/landing；完整旧 SDK endpoint parity 继续逐项核对。
- 迁移详情、分集等实际需要的目录接口。
- 建立协议 fixture，覆盖真实响应字段变化和异常结构。
- 每项迁移与 v1.0.3 基线做差异对照。

### 验收
- 搜索、详情、分集等核心业务可由 fake transport 回放。
- 签名输入和实际请求可被测试验证，敏感值不泄露。
- 设备持久化、取消、超时与设备拒绝行为可复现。
- 至少一轮真实设备联调成功；不能以 fixture 通过宣称线上协议已通过。

## M2 — 第一版实现与验证记录（2026-12-03）

### 已实现（第一版垂直切片；初审后整改已完成代码提交，等待定向复审）
- 设备档案 schema v1：CSPRNG 本地身份字段、设备描述校验、版本化 JSON 持久化、64 KiB 上限。
- 注册/激活生命周期：纯 DeviceProtocol adapter、注册 ID 成对校验、按 Client 串行化、幂等注册、每 Client 激活状态；注册和激活均禁止重定向。
- Transport 边界：保留历史高层 Transport 入口，明确自定义实现的 redirect 责任；推荐 RoundTripper，由 Core 管理 http.Client 和跳转策略。
- 签名边界：Signer 接收不可变输入快照；限制其不能更改 method/origin/path/body；拒绝凭据和 framing headers；所有已签名请求禁止 301/302/303/307/308 自动跟随。
- 资源边界：默认 15 秒请求/响应体 deadline、8 MiB 响应体、64 KiB profile、签名请求体默认 1 MiB（MaxRequestBodyBytes 可配置至 8 MiB）、4 个并发请求、每 operation 4 次网络交换预算；读取响应体期间占用并发槽位。
- 目录垂直切片：SearchCatalog 和 GetSeriesDetail 分别串起 profile → registration/heartbeat → activation → build → sign → fetch → parse；V103CatalogProtocol 解析搜索卡片与单作品 episode list。
- 新增 M2 fixture 和测试：设备档案生成/校验、Store Load 快照防御、注册/激活/目录调用顺序、签名 redirect 全状态、响应体上限/MaxInt64 边界、DoSigned 原始 Body 关闭、可配置请求体限额、并发与请求预算、签名器越权/缺失场景。
- 架构/协议契约见 [M2_PROTOCOL_BOUNDARIES.md](M2_PROTOCOL_BOUNDARIES.md)；决策记录 ADR-0011 至 ADR-0013。

### 尚未完成（不能用 fixture 通过替代）
- 真实上游注册加密报文、endpoint 字段与注册响应协议 adapter。
- 真实目录搜索请求字段、签名家族/签名输入向量与响应 schema。
- 脱敏的上游协议样本来源登记、License 决策与真实设备联调。
- 独立发现、分类、榜单等目录 endpoint；单作品详情已返回 episode 列表。真实服务对现有搜索/详情接口的接受仍待 live verification。
- Go Core 在旧 Android 设备的实际 CPU/内存/请求性能测量。

以上是 M2 最初第一版范围快照；此后 source-informed v1.0.3 搜索/作品详情、签名和匿名设备链已通过主线提交进入 main，具体以本文后续增量记录和 docs/HANDOFF.md 顶部状态为准。初审 1 项 P1/4 项 P2、两轮复审共 6 项 P2 已完成开发整改；新增问题覆盖请求 Body 所有权、重定向、签名 Header/Method/Host 输入和注册身份规范化。最终提交 SHA `ae5d9b4a46da915f5496afcc488437194a652574` 的 [Go CI run #45](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47059854637) 已在 Go 1.26.x / 1.27.x 通过，等待独立定向复审。Host override 采用安全默认拒绝，未宣称真实协议签名 authority 已验证。此结果不代表真实上游协议已经打通。没有实现 Playback/DRM、gomobile、Android UI，也没有修改 openhongguo。

## M2 — 独立审核记录（2026-12-03）

- 审核报告：[M2 独立审核](reviews/2026-12-03-m2-review.md)。
- 审核目标 SHA：`7502017c4b103eb500b24418faaec54cb5ea046c`；最后一次源码 SHA：`233201d5ea2e19e1fed7187740bca55822997ce5`。
- CI 证据：[run #22](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47023785952)，Go 1.26.x 与 1.27.x 的 go mod verify、gofmt、vet、test、race、build 均成功；该 run 验证的是最后源码提交，不是实机或真实上游。
- 结论：**CHANGES REQUIRED**。
- P1：`M2-P1-01`，普通 Do 的重定向检查采用不完整方法黑名单，未安全地限制为 GET/HEAD。
- P2：`M2-P2-01` 至 `M2-P2-04`，涉及 DoSigned Body 生命周期、最大响应上限整数溢出、DeviceDescriptor 延迟校验和签名请求体上限的文档/API 不一致。
- M2 初审五项（M2-P1-01、M2-P2-01..04）、第一轮复审三项（M2-RR-P2-01..03）和第二轮继续复审三项（M2-RR2-P2-01..03）均已由开发者完成整改；最终提交 SHA `ae5d9b4a46da915f5496afcc488437194a652574` 由 [Go CI run #45](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47059854637) 在 Go 1.26.x/1.27.x 双版本完整验证。M2-RR2-Q1 采用安全默认：拒绝 Request.Host 与 URL.Host 不同的签名请求，暂不支持未验证的 Host override。上述均为开发者整改记录，仍须独立审核者对新 SHA 定向复核；不得把代码整改和 CI 通过等同于独立审核通过。
- 完整 M2 门禁仍未通过：真实注册/激活与目录协议 adapter、脱敏线上证据、至少一轮真实设备联调、老设备性能测量和更广目录接口仍待完成。自动设备轮换**明确延期**到获得真实协议/失效触发证据后再设计；当前不自动轮换身份，以免未经证实地破坏注册状态。激活响应 2xx Body 是否还需业务码校验（M2-Q1）仍需真实脱敏响应确认。
- 本次不将 M3 Playback/DRM、M4 gomobile 绑定或 M5 Android 应用列为当前缺陷；它们仍按后续里程碑处理。

## M3 — Playback 与 DRM

### 2026-12-04 自动化增量（当前代码 SHA `98b2f49276686d6ace2a00eaea645fda9e2844af`）

- 路线顺序更新为 `VideoTab → SingleV5 → Dynamic → MultiV5 → Legacy`。V103 signer POST path allowlist 已包含 Dynamic path。
- Dynamic 现有真实 Core Client + V103 adapter + V103 signer 的 fake-RoundTripper E2E，断言完整 route sequence、签名 headers、gzip body、group parser、两个 protected representations 独立 KeyMaterial。
- 额外覆盖 Dynamic 401/403/429/503 terminal 分类、empty HTTP 200 与 malformed group fall through to MultiV5、统一 request budget exhausted、caller cancellation 和 request timeout。
- 默认播放预算改为 16：新设备注册/heartbeat/activation 最多 3 + 路由尝试 VideoTab 2 / Single 2 / Dynamic 1 / Multi 2 / Legacy 1 共 8 + fallback API 全局 5。测试从 V103 adapter 动态求和 route maxima 并约束 3 次设备预检。
- 对照 OpenHongguo 当前 main `a2b21a97757ba5da0d2ec7a348ddbf0dbc4dd689`，MultiV5 `biz_param.caller_scene="player"` 已补齐并有 body assertion；不改变 MultiV5 path/route。
- MiniReel 身份与 lvguo legacy multi contract 审计见 [MiniReel identity audit](compatibility/2026-12-04-minireel-playback-identity-audit.md) 和 [Legacy Multi contract audit](compatibility/2026-12-04-legacy-multi-contract-audit.md)。
- Actions [Go run #47270217412](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47270217412) 在精确 SHA `98b2f49` 的 Go 1.26/1.27 双版本通过；Mobile run #47270217456 当时尚未完成。CI 不替代真实 upstream、授权媒体或设备验收。
- 本段是 98b2f49 时点的历史快照；其中 MiniReel identity provider、Passport registration/signing 与 route-local refresh 已在后续 2ecf296（生产实现）及其测试 checkpoint 2ea5a87 中完成自动化接入。当前尚未完成：Multi/no-scene identity refresh matrix、refresh 后 no-third-registration 回归、protected Stream 的 KeyMaterial 绑定验证、当前 SHA 独立 M3 review、Spade/DRM 授权真实媒体验证及 Android/iOS/TV 设备验收。no-scene Multi 是否需要额外 legacy 变体仍须按证据审查，不复制 GPL-3.0 源码或推断线上行为。


### 第一版实现状态（2026-12-03）

- 根包新增 `playback.go`，提供固定四路线顺序、路由尝试策略、错误分类、统一预算、流模型、codec 能力选择和脱敏诊断。
- `PlaybackProtocol` 仍是纯适配端口；新增 `V103PlaybackProtocol` 已构造 single/multi V5、bodyless video_tab 和预签名 Legacy 请求，并解析视频列表、动态 DASH、视频 Tab 与 fallback 响应。
- single/multi V5 保留 2 次尝试（只对 2xx 空响应重试一次）；video_tab 允许 1 或 2 次（第 2 次由 adapter 切换 host，并只对空响应或明确标记的 404/405 降级）；Legacy 固定一次。
- 默认播放 operation budget 为 14 次：最坏情况下注册/激活 2 + single 2 + multi 2 + video_tab 2 + legacy 1 + 全调用共享 fallback_api 变体 5。最大可配置 64；普通 operation 默认预算仍为 4。两种预算均使用现有同一 Client requestBudget 与并发/响应体限制。
- fallback_api 仅在主模型无法选出兼容流或主模型解析/校验失败时尝试；有效主流直接成功后不再调用备用接口。备用结果整体替换原候选，不跨响应合并 streams。
- 流级 KeyMaterial 单独持有，密钥上下文不同的同清晰度流也不合并。明文/受保护混合、全部受保护与含受保护流由不同语义表达。当前只校验并保存 Base64 包装 envelope；Spade 解包、真实 DRM 解密和播放器实测尚未实现/验证。
- 当前 fixture 是新 Core 归一化 DTO 的合成样本，不是红果上游原始响应，也不证明真实 API 或设备兼容。
- 本次新增的 27 项 `TestPlayback*`；Actions [run #54](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47074891215) 在精确 SHA `2bd43050cbe0a4a04d7553b353b6e7ea7abf33fb` 的 Go 1.26.x/1.27.x 双矩阵中，go mod verify、gofmt、vet、test、race、build 全部成功。独立审核、Android/iOS 绑定及真实设备播放未完成。
- ByteVC2/VVC 流兼容策略现与 `openhongguo v1.0.3` 一致：同响应有 H.264/HEVC/ByteVC1 时过滤 ByteVC2/VVC；仅有该类流时以 no-compatible-stream 进入 fallback。Run #100 覆盖 parser，Run #101 覆盖 ByteVC2-only → H.264 fallback，均双 Go 版本全项成功。
- 差异和外部研究见 [M3 播放路线与 DRM 兼容研究](compatibility/2026-12-03-playback-m3-research.md)。
- v1.0.3 adapter 固定 7.4.3.32 V5 查询字段与 gzip body；video_tab 使用非 nil 空 signing body 但不发送 HTTP Body；默认 host failover 顺序为 sinfonlineb → sinfonlinea。Legacy 使用独立 Argus/Ladon 预签名，不复用 V5 Signer。
- 原始响应 parser 已读取 `video_model` 字符串/对象、`video_model_data[episodeID]`、数组/键值 video_list、dynamic_video/audio、backup URLs、过期时间和每 Stream encryption metadata；错误业务码保持终止，损坏/不完整 media model 作为解析错误进入既有状态机。
- `internal/v103media` 已实现 key_seed URL AES-CBC 解码与 Spade `spade_a` 派生。Spade 使用公开 v1.0.3 回归向量；导出的选择 API 仅在显式调用 `PlaybackSelection.DeriveContentKey` 时返回派生 AES hex，默认格式化仍脱敏。
- 当前代码精确 SHA `3bc093e326e47e05665a998112ea44b0159e2a5d` 的自动化测试、Go 1.26.11/1.27.4 CI、race 与 build 全部通过（Actions [Run #90](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47123073431)）。独立 targeted re-review、真实线上协议与真实设备播放仍未完成；本地向量通过不构成线上或媒体解密验收。



### 工作项
- 实现清晰的 playback route state machine。
- 保留基线路线顺序：single V5 → multi V5 → video_tab → legacy。
- 设置有限的总请求预算；分类 401/403、429、5xx、设备拒绝、空结果和解析失败。
- 让 fallback_api 变体请求在条件允许时提前终止，不对终止错误盲目继续。
- 实现结果校验与流选择；按设备能力选择可播放 codec。
- 重新定义 Protected/Encryption/KeyMaterial 数据不变量。
- 针对加密与未加密混合、不同 key source、重复分辨率不同加密等边界建立测试。
- 建立诊断摘要，可定位路线和阶段但不泄露密钥、设备凭据及完整敏感 URL。

### 验收
- 四条路线各有成功/失败/降级测试。
- 重试和路线请求总量有明确上限及测试。
- DRM 合并与密钥一致性测试通过。
- Android 至少一台真实设备播放成功；iOS 兼容用例可通过相同 fixture。
- 不以“得到播放 URL”代替完整可播放/可解密验证。

## M4 — 跨平台绑定

### 当前实现

- [x] 建立唯一 gomobile 目标 `bindings/mobile`，不直接绑定仓库根包。
- [x] 提供窄 façade：创建/恢复 Client、搜索、作品详情、设备预检、播放元数据解析、profile 快照/显式重置、超时、取消与关闭。
- [x] 用 JSON 字符串承载复杂模型，并限制输入长度、验证设备/档案结构、保留稳定低细节错误码。
- [x] 为 façade 建立 Go 单测，覆盖新建与恢复 profile、输入校验、重置/关闭和操作生命周期等。
- [x] 建立 Android AAR（ARMv7/ARM64）与 iOS XCFramework CI，并校验构建产物结构。
- [x] 根据真实 Actions 日志修复 gomobile 当前模块依赖图：`go.mod` 固定工具/间接依赖，仓库提交了 `go.sum`；`make install-gomobile` 先执行 `go mod download`、`go mod verify` 和 `go list golang.org/x/mobile/bind`，再安装固定版本工具。干净 checkout 无需在构建中隐式改写依赖图。
- [x] 移动 façade 不导出 `KeyMaterial`、派生内容密钥或 key hex；当前仅返回播放元数据、受保护状态与诊断。架构决策见 ADR-0020。

### 未关闭事项

- [x] 在精确 SHA `b4b9d49` 上生成 Android AAR 与 iOS XCFramework；Mobile bindings run #17 两个 job 均 success。
- [x] 检查生成的 Java/Objective-C API；错误分别映射为 Java `Exception` 与 Obj-C `NSError **`；未发现原始内容密钥导出方法。
- [x] 下载两端 artifact，复验 `BUILD-INFO.txt`、`GO-SUMS.txt` 与 `SHA256SUMS`；两个平台 manifest 指向同一 Core SHA/run，GO-SUMS 与仓库 `go.sum` 逐字节一致。
- [ ] 由另一审核者完成独立 M4 targeted review；开发者不自行签署 PASS。
- [ ] 真实 Android/iOS 应用集成、实机生命周期、低端设备资源与长时间播放属于 M5/最终人工验收，不能由绑定 CI 自动代替。


### 最新 main 构建快照（2026-12-04）

- 当前 main SHA：`d0aa79490a940cd95f6b29212a90bc33c7250a6c`。
- [Go CI run #139](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47156742725)：Go 1.26.x 与 Go 1.27.x 均 success。
- [Mobile bindings run #23](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47156742669)：Android AAR job success；iOS job 的 attempt 1 被取消，已重新运行该 iOS job。当前 attempt 2 的 iOS job `144492824528` 为 queued，不能算通过。
- Android artifact [#15752066238](https://api.github.com/repos/xiaobei206/beixiaoguo-core/actions/artifacts/15752066238/zip) 已下载复验：`BUILD-INFO.txt` 精确记录当前 SHA/run #23，`SHA256SUMS` 全部 OK，`GO-SUMS.txt` 已包含。
- 最新 iOS attempt 2 完成后再补充 manifest、checksum 和产物验收记录；此前 SHA `b4b9d49` 的 run #17 双平台验收记录继续有效，但不替代 `d0aa794` 的最新 iOS 验证。

### 当前验证记录（2026-12-04）

- 首次 Mobile bindings CI [run #3](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47139912699) 在 Android/iOS 两端均因 `golang.org/x/mobile/bind` 不在当前模块依赖图而失败；这不是已证实的源代码编译失败。
- 修复后的首个成功基线是精确 SHA `72a826a027c3973ae08a19835fc05acb0ebfbd1d`：Go CI [run #122](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47150274268) 与 Mobile bindings [run #6](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47150274359) 均成功；run #6 确认 Android AAR 和 iOS XCFramework 两个 job 成功，并上传了 [AAR artifact](https://api.github.com/repos/xiaobei206/beixiaoguo-core/actions/artifacts/15746319771/zip) 和 [XCFramework artifact](https://api.github.com/repos/xiaobei206/beixiaoguo-core/actions/artifacts/15748529978/zip)。这些产物对应 SHA `72a826a`，不应与后续源代码混用。
- 中间修复期间的 run #14/#15/#16 被后续主线提交取消，不能记作成功。run #10 暴露 `go.sum` 缺失，之后从受校验的 Mobile artifact 中提取 8 行 `go.sum`，原子提交到 main；`make install-gomobile` 已改为使用该锁定文件、不再运行 `go get -tool` 修改依赖。

## M5 — 新 Android 应用集成

### 工作项
- 新应用 `beixiaoguo-android` 锁定 Core 的明确 release/tag 或 commit。
- 定义安装包 ID、最低 API、播放器和设备能力策略。
- 完成搜索、详情、分集、播放、切集、错误提示、日志导出等用户路径。
- 对旧设备进行启动、内存、CPU、网络和长时间播放测试；形成完整应用基线。
- 与旧稳定应用并行安装，不共享或覆盖旧应用数据。

### 验收
- 新应用可与旧应用并存。
- 核心播放路径和异常恢复通过真实设备检查。
- 低端设备资源数据在档案中记录。
- 不因新应用适配而破坏 Core 的 iOS/API 设计。

## M6 — 稳定发布

### 工作项
- 完成公开 API 冻结检查、许可证确认、依赖许可证清单和 Release 文档。
- 生成 Go module tag、Android AAR、iOS XCFramework、checksums 和变更说明。
- 发布前对照全部回归样本和设备验收记录。
- 新应用依赖固定 Core 版本；不使用浮动 latest。

### 验收
发布内容可追溯到 commit、CI run、产物哈希和真实设备结果；未验证的功能明确标注限制。

## 变更规则

若实际证据要求改变阶段顺序或架构，应在 `docs/DECISIONS.md` 记录原因、替代方案、兼容影响和回滚方式，再更新本路线。不能只在聊天里临时改变长期计划。


## M3 独立审核整改记录（2026-12-03）

- 独立审核报告：[M3 第一版独立技术审核报告](https://github.com/xiaobei206/beixiaoguo-core/blob/review/m3-independent-review-2026-12-03/docs/reviews/2026-12-03-m3-review.md)；报告目标 SHA 为 `e3c624cdf3262473446c782707bc964786dfa4e2`，结论 **CHANGES REQUIRED**。原始审核报告未被修改。
- **P1-01（已由代码修复，待独立定向复审关闭）：** 在公共 `doWithPolicy` 的 signed policy 边界拒绝 `Request.Host != "" && Request.Host != Request.URL.Host`，返回稳定 `CodeSignatureInvalid`，且在扣请求预算和进入 Transport 前拒绝。覆盖 Legacy 与 fallback 两条预签名请求回归测试，验证请求未达到 Transport、错误不可降级。
- **P2-01（已由代码修复，待独立定向复审关闭）：** 播放预检继续记录通用的 `PlaybackFailureDevicePrecondition` 诊断，但公开错误包装会保留原始稳定 Core ErrorCode，不再把注册、ProfileStore、档案错误统一改成 `CodeDeviceActivation`。测试覆盖注册构造失败、Store Load/Save 失败、Store 缺失、档案无效、激活构造失败；另验证缺失档案按既有流程进入注册而非错误地向调用方返回 ProfileNotFound。
- 代码修复提交：`96bf47b3bd1053a7a7cd5e88e4cd5abbad1cb5e4`；格式修正提交：`c7f1c3cd6f82d3bcd535a35297ce5c2bd4ebeafa`。
- GitHub Actions [run #56](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47081407322) 对精确代码/测试 SHA `c7f1c3cd6f82d3bcd535a35297ce5c2bd4ebeafa` 的 Go 1.26.x 和 Go 1.27.x 均通过依赖校验、gofmt、vet、普通测试、race、build。
- 当前 `main` 的 M3 切片仍**等待独立 Reviewer 对新 SHA 做 targeted re-review**；本记录不是自审通过声明。真实协议 adapter、Spade 解包、Android 实机持续解码/解密、iOS fixture 验证以及完整 M2/M3 阶段门禁仍未完成。


## 2026-12-03 — v1.0.3 搜索/作品详情切片

PR #7 在独立分支增加 `SeriesProtocol` / `Client.GetSeriesDetail` 和 source-informed `V103CatalogProtocol`。提交 `616364f19cc2cb8d2ad07068b322334a891d31e7` 的 Actions [run #58](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47085848223) 在 Go 1.26.11、1.27.4 下的 verify / format / vet / test / race / build 均成功。测试数据明确为合成结构 fixture，不是原始线上响应。

此项为 M2 的代码与测试增量，并不关闭 M2：真实 signer、加密注册、真实匿名激活/guest state、Protocol-Verified 与 Device-Verified 仍为 Open/Not verified。

## 2026-12-03 — M2 签名、匿名设备生命周期与 heartbeat 续接

PR [#7](https://github.com/xiaobei206/beixiaoguo-core/pull/7) 当前开发分支已在搜索/详情 adapter 之外增加：
- v1.0.3 搜索及单作品详情签名器，包含上游签名测试向量和 Apache 2.0 来源副本；
- 加密匿名初始注册、身份/EGDI 解析和 guest Cookie allowlist 持久化；
- 有源码证据的 `app_alert_check` 激活请求；
- 使用原身份对的匿名 heartbeat、6h 到期检查、30min 失败冷却以及身份不匹配拒绝更新；
- 搜索请求复用已存 guest Cookie 的回归测试。

当前最新精确代码/测试 SHA：`304c5e5302cff955c5d6a64cdee2f3e9da6726cb`。Actions [run #70](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47098088220) 在 Go 1.26.11 与 Go 1.27.4 的依赖校验、格式、vet、单元测试、race 和 build 均通过。

状态：Implemented / Unit-Tested / CI-Verified。真实服务的 Protocol-Verified 与手机/电视 Device-Verified 仍为 Open / Not verified；不能把 httptest 通过称为真实红果注册或线上播放成功。M2 仍需真实响应对照和设备验收，之后继续 M3 真实播放/DRM。


## 2026-12-03 — heartbeat 实现的最终校验结果

Heartbeat 的可选协议扩展和 Core 生命周期调用现在已真正进入代码（修正于提交 `86593b11eae29c4f72ce04bdd721ba9e14cf7c6b`），不再只是测试或文档占位。它使用已有身份对构造 TTEncrypt body，执行 6 小时到期策略和 30 分钟失败冷却，并在身份对不匹配时拒绝更新 guest state。注册→heartbeat→激活及 heartbeat 身份不匹配两个回归场景已覆盖。

[Actions run #76](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47099641668) 对精确 SHA `86593b11eae29c4f72ce04bdd721ba9e14cf7c6b` 的 Go 1.26.11 / 1.27.4 依赖校验、gofmt、vet、test、race、build 均通过。真实服务和设备验证仍未完成。

## 2026-12-03 — M3 V5 请求主机与 rom_version 修正

- 源码复核发现 `apiOrigins()` 的顺序专用于 `video_tab` 的备用路线（B → A）；single/multi 不应读取列表第一项，而应固定使用配置主机 A。`e54b3c0` 已修正并新增 single/multi 主机断言，同时保留 video_tab B → A 测试。
- `openhongguo v1.0.3` 的 `Device` 有独立可选 `ROMVersion` 与 `PlaybackROMVersion()`：显式值优先，未提供时从 `Build` 按 `+release-keys` 规则生成。Core 的 `DeviceDescriptor` 原来没有这个字段；现已增加可选 `ROMVersion`，不设置硬编码设备默认值，保留 `DeviceProfile` schema v1 的向后读取兼容。
- `rom_version` 已放入公共 V5 query builder，位于 `iid` 前，使 single、multi、video_tab 都进入签名查询；`TestDeviceDescriptorPlaybackROMVersion` 和请求测试覆盖显式值、派生值、已带后缀、非法字段以及 host 选择。
- 修复源码提交：`e54b3c0cfe5be3d490c8aa77b921e747b5d88e79`；gofmt 修复：`da341dbb67687af85fc2c8894dcace5bea2b1003`。Run #93 仅因 gofmt 未过而失败，已按日志修正；Run #94 为格式修复后的精确 SHA 验证，结果见 HANDOFF。
- 本地 fixture/CI 只能证明请求构造符合已核对的 v1.0.3 源码契约，不代表红果当前线上服务或设备接受请求。真实服务与物理设备门禁保持 Open。

## 2026-12-03 — M3 fallback 解析失败恢复与端到端验证

- 对照 v1.0.3 的 `PlaybackFallbackAPI` 后发现 Core parser 丢弃 partial fallback candidate 的缺陷，已在 `33da77f` 修正。解析主模型失败时，若 entry 已经能提供合法 fallback_api，parser 仍将地址保留在返回的 candidate 中，供 `ResolvePlayback` 根据既定策略进行备用调用。
- 测试提交：`dcc42c6` 使用 `json.Marshal` 生成两种失败 envelope；`7a5bde9` 只修 gofmt。Run #97 对精确 SHA 双版本通过。
- `c6f0566` 增加端到端测试：V103 signer + primary single V5 + partial candidate + fallback GET + alternate response parse + stream selection；`533c269` 修正 gofmt。Run #99 对精确 SHA 双版本 verify/fmt/vet/test/race/build 全部通过。
- 本地测试不访问外网，不证明服务端真实响应或设备播放；M3 的代码验证范围扩展，但其 Protocol-Verified/Device-Verified 与独立审核门槛仍 Open。

## 2026-12-03 — ByteVC2/VVC 流过滤与 fallback

- `V103PlaybackProtocol` 按 v1.0.3 兼容规则识别 ByteVC2/VVC：混合表示时只删除 bytevc2/bvc2/vvc/h266；ByteVC1 与 HEVC/H.264 保留。
- 只有 ByteVC2/VVC 的主 V5 响应返回 `PlaybackFailureNoCompatibleStream`，partial candidate 的 fallback_api 保留并由有界 fallback 状态机处理。
- 实现 SHA `659417f` / Run #100 通过；ByteVC2-only → H.264 的 Core 完整链测试 SHA `0990998` / Run #101 通过。两次 CI 均为 Go 1.26.11/1.27.4 的 verify、gofmt、vet、test、race、build 全绿。
- 这属于代码/固定源码兼容验证，不表示真实电视已经播放或解码成功；M3 的实际媒体和设备门禁仍 Open。

### M4 当前通过记录（2026-12-04；本节状态覆盖此前待验证描述）

- Core 代码与测试精确 SHA：`b4b9d4907ff60a671a2a4f39120f232b61ffb6f0`。
- [Go CI run #133](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47153810325)：Go 1.26.x、Go 1.27.x 全部成功，含 verify、格式、vet、test、race、build；超时回归 `TestOperationTimeoutStopsAnInFlightMobileOperation` 已纳入该 SHA。
- [Mobile bindings CI run #17](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47153810356)：Android AAR 与 iOS XCFramework 两个 job 均 success。Artifacts：[Android AAR](https://api.github.com/repos/xiaobei206/beixiaoguo-core/actions/artifacts/15750226710/zip)；[iOS XCFramework](https://api.github.com/repos/xiaobei206/beixiaoguo-core/actions/artifacts/15749369850/zip)。
- 两端 `BUILD-INFO.txt` 都记录 `core_commit=b4b9d4907ff60a671a2a4f39120f232b61ffb6f0` 和 `workflow_run_id=47153810356`。下载后重新执行 SHA-256 验证全部通过，artifact 内 `GO-SUMS.txt` 与提交在仓库的 `go.sum` 完全一致。
- Android AAR 使用 `javap -public` 检查；iOS 检查 `Mobile.objc.h`。两端只公开预期的字符串/数值 façade 和 lifecycle API，不含派生密钥/KeyMaterial 导出方法。已把准确 API 签名记录到 [MOBILE_BINDINGS.md](MOBILE_BINDINGS.md)。
- **门禁边界：** 当前可标记“绑定 CI、生成 API 与产物校验通过”，但不能标记“独立 M4 审核通过”、“真实 App 集成通过”或“设备播放通过”。后者仍须另一审核者/最终人工验收。

## 2026-12-04 implementation progress snapshot

This section records work merged into `main`; it does not supersede the milestone exit criteria above.

### M2 catalog coverage — delivered slices

- Search suggestions: `SearchSuggestions(ctx, prefix)`; v1.0.3 signed GET; structured and plain response forms; bounded/normalized output.
- Search-box cues: `SearchCues(ctx)`; v1.0.3 signed GET; bounded output.
- Search landing page: `HotSearch(ctx)`; parses Lynx cells whether `lynx_data` is inline JSON or a JSON string; exposes guess rows, work ranking boards and topic boards.
- Short-drama rankings: `ShortRank(ctx, CatalogShortRankOptions)`; selector metadata, work and actor rows, actor rank changes, cross-page filter IDs/session, de-duplication and Core-owned `sr1.` continuation cursor.
- Mobile façade exports the above catalog surfaces as string-returning JSON methods, with the existing updated-profile envelope.

These are implemented slices, not a declaration that every old SDK endpoint has been migrated. Remaining M2 coverage and real upstream compatibility checks stay open until independently verified.

### M4 binding checkpoint

- The current Go package and mobile façade pass the Go 1.26/1.27 CI matrix.
- Android AAR binding and archive verification pass.
- iOS XCFramework device/simulator binding and archive verification pass.
- These workflow results prove source compilation/export and packaging for the recorded commit. They do not prove a consuming app's integration or runtime behaviour on a physical device.

### Current mainline evidence

- Source checkpoint: `dfec7ff11d29202cdba32b60d6fdd8166a2f5563`.
- Go CI: [run 47184536217](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47184536217) — success.
- Mobile bindings CI: [run 47184536037](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47184536037) — success.
- The run SHA for both workflows is the same as the source checkpoint above.

### Still intentionally not marked complete

- Full M2 endpoint parity against every legacy SDK surface.
- Live upstream response validation for the newly added catalog endpoints.
- Consumer application integration, release packaging and manual device verification (tracked outside this Core repository where appropriate).


## M6 release gate implementation (2026-12-04)

- Added `scripts/release-preflight.sh` as an executable, fail-closed preflight. It checks exact candidate SHA, a clean tree, semantic version, root license and an explicit human acceptance manifest before running `go mod verify`, gofmt, vet, tests, race tests and builds.
- Added `docs/release/ACCEPTANCE.md`. The required license, API freeze, independent review, consumer app, live protocol and Android/iOS/TV acceptance declarations remain PENDING.
- The script does not create tags or GitHub Releases. Root license selection remains a maintainer decision; M6 is not complete.

### 2026-12-04 18:28 — playback identity cache Close lifecycle hardening

- 在精确代码 SHA 0199422b86b6129eabe41522d030d5af8b613083 上修复 playback identity cache 的关闭语义：Close 取消正在执行的 refresh context、立即唤醒 single-flight 等待者，迟到 provider 完成不能再次关闭通知或发布身份。测试新增 Close → provider context cancellation 回归。
- 提交：4ccddedd29e10b9787d33f2ca673cc089297de0b（实现），0199422b86b6129eabe41522d030d5af8b613083（测试）。本次状态仍是私有缓存状态层，未接入 Client/Playback routes，不包含 Passport wire protocol。
- 对 0199422 的 Go CI #47316477262 与 Mobile bindings CI #47316477415 已触发；最后查询时均 pending，尚不能宣称通过。前一 SHA 的 workflow 也未作为最终验证证据。当前未在本地运行 Go 工具链。
- 下一步：先核对精确 SHA 两条 CI；随后补 race-sensitive concurrency tests，并继续评估统一 operation budget 内的私有 provider 注入。Passport wire contract 证据不足前保持未实现。M2/M3/M4 独立审核、LICENSE、M5、真实 upstream/授权媒体和设备验收继续 PENDING。


## 2026-12-04 当前进展补充（代码/测试 SHA 4883209）

- 新增 `TestV103DynamicRouteDoesNotReregisterAfterRefreshedIdentityIsRejected`，覆盖真实 Core Passport provider + 合成加密注册响应 + V103 Dynamic route 的第二次 110001 终止性；确认仅两次注册/激活、两次 Dynamic 请求、没有第三次注册，catalog ProfileStore 不变。
- 代码/测试 SHA：`488320902ba2cb8ac7035a76e88e5cca53654ff6`。精确 SHA Go CI #47366693161（Go 1.26/1.27）与 Mobile bindings CI #47366693131（Android/iOS）已触发；截至本次记录均 in_progress，不能宣称通过，artifact verifier 尚未完成。
- 下一步仍是 Passport provider 刷新注册失败端到端覆盖、CI 复核及独立 M2/M3/M4 targeted review。线上服务、授权 DRM、实机、M5、LICENSE/法律门禁仍未验证/待维护者处理。


## 2026-12-04 Dynamic second-rejection follow-up

- 代码/测试 SHA：`380b9ce434de4447008b19a6380e946b6bd0f8f2`。新增真实 Passport provider 的 Dynamic 第二次 110001 终止性端到端 fake-transport 覆盖：刷新身份再次被拒绝后只进行两次注册/激活和两次 Dynamic 请求，不发生第三次注册。
- 前一 SHA `4883209` 的 Go CI vet 因测试将值类型 `PlaybackResolution` 与 nil 比较而失败；`380b9ce` 已移除该错误断言。修复 SHA 的 Go CI #47366903076、Mobile bindings CI #47366902957 已触发；记录时 Go 两个版本与 Android/iOS 构建均进行中，尚无通过结论。
- 继续任务：核验精确 SHA CI，补 Passport 刷新注册失败的真实 provider fake-transport 覆盖，再请求独立 M2/M3/M4 targeted review。真实 upstream、授权 DRM、实机、M5、LICENSE/legal 门禁保持开放。


## 2026-12-04 当前代码/测试快照更新

- 当前代码/测试 SHA：`e4a97646f188c567fecc7a8ca35ffdb6bd998786`。Dynamic 第二次 110001 终止性测试已修复两次 vet 问题；前两个 SHA 的 vet 失败分别是值类型与 nil 比较、未使用 successBody，均已记录且不计通过。
- 精确 SHA Go CI #47367066193（Go 1.26/1.27）运行中；Mobile bindings CI #47367066019 已创建，等待 job 状态。当前没有该 SHA 的 CI 通过结论。
- 下一步先完成精确 SHA CI 复核，再继续 Passport provider refresh failure 端到端覆盖；独立审核、真实服务、授权 DRM、M5、实机及 LICENSE/legal 门禁不变。


## Latest 2026-12-04 code/test checkpoint

- SHA `00d36f134817410e04c1a31acb3d3584c0189f01` includes the Dynamic Passport second-rejection terminality test. Earlier exact-SHA Go CI attempts exposed test-only vet errors (invalid nil comparison, unused successBody, unused resolution); all three were corrected in successive atomic commits. Those failed runs are not counted as passes.
- Exact SHA Go CI #47367249115 (Go 1.26/1.27) is in progress; Mobile bindings CI #47367249082 is pending. No green result is claimed yet.
- Next: verify both workflows, then add Passport refresh-registration failure coverage and request independent targeted review. Real upstream/DRM/device, M5 and license/legal gates remain open.


## Dynamic Passport terminality follow-up — latest code SHA

- Latest code/test SHA: `f106617b09d74304e4f7013a55a586dbcedc7a31`. The latest vet failure on predecessor `00d36f1` was a repeated short declaration (`no new variables`); corrected to assignment in `f106617`.
- GitHub had not yet returned workflow runs for `f106617` when this note was written. Exact-SHA Go/Mobile validation remains pending; no pass claimed.
- Next action: inspect exact-SHA Actions, then continue provider refresh-registration failure coverage.

## 2026-12-05 — Dynamic route 404/405 fallback coverage

- 在代码/测试 SHA [`08d67ffa23ef5b450558bda0dbd042117fa447df`](https://github.com/xiaobei206/beixiaoguo-core/commit/08d67ffa23ef5b450558bda0dbd042117fa447df) 中新增 `TestV103DynamicRouteUnavailableHTTPAdvancesToMulti`，用合成 fake RoundTripper 分别覆盖 Dynamic 返回 404 与 405：两种状态按 V103 adapter 的显式 endpoint-unavailable 证据推进至 MultiV5，验证诊断分类及 HTTP status、路线顺序、最终选中的 H.264 stream 和共享请求计数。该改动只增测试，不修改运行时路由策略。
- 精确 SHA Go CI [run #47384206764](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47384206764) 已在 Go 1.26.x 与 1.27.x 完整 success，包含 guards、module verify、格式、vet、go test、race 和 build；Go 1.27 public API baseline success，Go 1.26 按策略 skipped。
- 精确 SHA Mobile bindings CI [run #47384206869](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47384206869)：Android AAR job #145220095187 已 success，并上传 artifact #15865039744（13,047,933 bytes）；iOS XCFramework job #145220094540 仍 queued，最终 artifact re-verification 尚未运行。不得标记 M4 双端验证完成。
- 此测试证明的是 Core 本地 route state machine 的显式 404/405 降级行为，不代表真实 upstream 接口确实返回这些状态，也不构成协议 acceptance、独立 M3 review、DRM 或设备验收。

## 2026-12-05 — Multi/no-scene Multi Passport refresh failure E2E

- 当前代码/测试 SHA：[`e17bef9023695fc590cc598e7f1e41ab92019be8`](https://github.com/xiaobei206/beixiaoguo-core/commit/e17bef9023695fc590cc598e7f1e41ab92019be8)。新增 `TestV103MultiRoutesPassportRefreshRegistrationHTTPFailureIsTerminal`，通过确定性的 TT-data Passport 注册响应和 fake RoundTripper，分别覆盖标准 Multi 与 no-scene Multi 因 110001 触发 refresh、随后 refresh registration HTTP 503 的终止行为。
- 测试断言第二次 Passport registration 失败后不再 activation、不以旧身份 retry、不进行第三次 registration；原始设备拒绝错误、HTTP 503 / server 诊断、共享 request budget 和 catalog ProfileStore 不变均被固定检查。
- 精确 SHA Go CI [run #47385039330](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47385039330) 已双版本 completed/success：Go 1.26.x / 1.27.x 的 guards、依赖校验、格式、vet、普通 tests、race tests 和 build 全部 success；1.27 public API baseline success，1.26 按策略 skipped。Mobile CI [run #47385039139](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47385039139)：Android AAR job #145223009104 success，上传 artifact #15866251314（13,047,480 bytes）；iOS XCFramework job #145223008914 仍 queued，artifact verifier 尚无结论。
- 以上均为 synthetic fake-transport 验证，不代表 Passport 线上服务接受、真实播放/DRM 或设备验收。
