## Current verification snapshot — 2026-12-05 (bounded mobile JSON nesting)

- **Remote `main` immediately before this HANDOFF-only refresh:** [`a80c5587907cddad8f0ca9ae7a23c952af5e11f9`](https://github.com/xiaobei206/beixiaoguo-core/commit/a80c5587907cddad8f0ca9ae7a23c952af5e11f9), `fix: bound mobile JSON nesting depth`. This is the latest source/test SHA. The current edit is documentation-only and does not change that code/test SHA.
- **Confirmed resource-boundary gap and repair:** `bindings/mobile/client.go` used recursive token scanning to reject duplicate JSON members but had no explicit container-nesting limit of its own. The mobile input byte limits already constrained total payload size, but a compact deeply nested object could still drive avoidable recursive scanning and per-object duplicate-key maps before typed decoding. Added `maxMobileJSONNestingDepth = 64` and depth-aware object/array scanning; the scanner rejects a container beyond the 64-container limit before the typed decoder materializes it. Duplicate-member detection, escape-equivalent key handling, strict object roots, unknown-field rejection and existing byte/field caps remain in place. No exported API, dependency, workflow or generated binding changed.
- **Regression test:** `TestDecodeStrictJSONBoundsNestingDepth` accepts a payload at the supported 64-container boundary and rejects one extra nested object. This is a bounded mobile-input hardening change, not a change to the public method signatures.
- **Exact-SHA Go CI:** [run #47579873944](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47579873944), head SHA `a80c5587907cddad8f0ca9ae7a23c952af5e11f9`, completed/success. Go 1.27 job #145861659100 and Go 1.26 job #145861659492 both completed/success. Both passed formatting, vet, `go test`, race tests, package build, five-sample near-limit benchmark, heap-profile capture and evidence upload. Go 1.27 public API baseline passed; Go 1.26 public API baseline was skipped by configured matrix policy. Benchmark/heap evidence artifacts: Go 1.27 #15958450470 and Go 1.26 #15957597841.
- **Exact-SHA Mobile bindings CI:** [run #47579874016](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47579874016), same head SHA, completed/success. Android AAR job #145861659618, iOS device+simulator XCFramework job #145861659317, and paired artifact verification job #145862035188 all completed/success. The verifier passed checksum, source-SHA provenance and matching API-snapshot checks. Android artifact #15958230607 (13,335,408 bytes); iOS artifact #15957871790 (20,677,848 bytes).
- **Local validation limitation:** the repository worktree is not mounted in this session; the available local Go is 1.23.2 while the module requires Go 1.26+, so no local Go test/build/race, local `gofmt`, or local `git diff --check` is claimed. The exact-SHA GitHub Actions above are the automated evidence. They do not establish live upstream acceptance, authorized media/DRM decryption, sustained playback, consumer-app integration, low-resource performance or physical-device behaviour.
- **Review boundary:** this developer fix/self-check is not independent M2 carry-forward/M3/M4 sign-off. The strict mobile JSON hardening is now part of the fixed review target `a80c5587907cddad8f0ca9ae7a23c952af5e11f9`.
- **Next executable task:** an independent Reviewer should target SHA `a80c5587907cddad8f0ca9ae7a23c952af5e11f9` for M2 carry-forward/M3/M4 review, including the new nesting guard and prior strict JSON / category-filter path. The upstream activity-ranking API remains a source-backed API-scope candidate only; do not export it until the maintainer resolves that scope decision. Reopen code work for additional issues only with a reproducible defect or source-backed behaviour difference.
- **PENDING gates:** independent M2/M3/M4 review; independent SignRequestV3 oracle; live Passport/app-alert/upstream acceptance; authorized media/DRM and sustained playback; low-resource Android measurement; M5 consumer-app integration; physical Android/iOS/TV acceptance; root LICENSE/legal sign-off; public API freeze and explicit stable-release authorization. No stable tag or Release is authorized.

---

## Historical verification snapshot — 2026-12-05 (strict mobile JSON object inputs)

- **Verified source/test SHA:** [`6aadccf21bbf87e80c5874e5dd118744f39133cc`](https://github.com/xiaobei206/beixiaoguo-core/commit/6aadccf21bbf87e80c5874e5dd118744f39133cc), commit `test: correct escaped duplicate-key fixture`. Immediately before this HANDOFF-only refresh, `main` HEAD was the same SHA. This is the latest code/test snapshot; the HANDOFF refresh will be a docs-only commit and does not change that code/test SHA.
- **Production change 1:** [`ede4e4f8b8f8bf03bde033b09f00dc0ce898b161`](https://github.com/xiaobei206/beixiaoguo-core/commit/ede4e4f8b8f8bf03bde033b09f00dc0ce898b161), `fix: require object roots in strict mobile JSON`. `decodeStrictJSON` now requires a top-level JSON object (allowing leading JSON whitespace) instead of allowing `null`, arrays or scalar values to become a zero-value/no-op decode. Regression coverage rejects `null`, arrays, strings, numbers and booleans while retaining valid object input.
- **Production change 2:** [`e19e6702e4937fa9f538a9feefd96b1a487bd0cb`](https://github.com/xiaobei206/beixiaoguo-core/commit/e19e6702e4937fa9f538a9feefd96b1a487bd0cb), `fix: validate category filter JSON objects`. The mobile `CatalogCategoryLanding` path previously used raw `json.Unmarshal` for a documented object input, bypassing strict duplicate-member checks. It now uses bounded `decodeCatalogCategoryFilters`, preserving the empty string as “no filters” and rejecting `null`, arrays, malformed/oversized JSON and repeated keys.
- **Final test-fixture correction:** [`6aadccf21bbf87e80c5874e5dd118744f39133cc`](https://github.com/xiaobei206/beixiaoguo-core/commit/6aadccf21bbf87e80c5874e5dd118744f39133cc) fixes the escaped duplicate-key fixture so the JSON actually contains a single escaped member name (`\\u0062ook_status`) that decodes to the same key as `book_status`. No production code changed in this follow-up. Changes in this slice are confined to `bindings/mobile/client.go` and `bindings/mobile/client_test.go`; no exported API, dependency, workflow, or generated binding changed.
- **Regression coverage:** `TestDecodeStrictJSONRequiresObjectRoot`; `TestDecodeStrictJSONRejectsDuplicateMembersRecursively`; `TestDecodeCatalogSearchOptionsIsStrictAndBounded` (including root `null`); `TestDecodePlaybackOptionsIsStrictAndBounded` (including root `null`); and `TestDecodeCatalogCategoryFiltersIsStrictAndBounded` (empty filter input, normal and escaped duplicate keys, non-object roots, malformed JSON and size cap).
- **Exact-SHA Go CI:** [run #47579385832](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47579385832), head SHA `6aadccf21bbf87e80c5874e5dd118744f39133cc`, completed/success. Go 1.26 job #145860088692 and Go 1.27 job #145860088893 both completed/success.
- **Exact-SHA Mobile bindings CI:** [run #47579385829](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47579385829), same head SHA, completed/success. Android AAR job #145860187805, iOS device+simulator XCFramework job #145860188182, and Android+iOS artifact re-verification job #145860615454 all completed/success. The build/provenance/checksum/API-snapshot verifier passed.
- **Intermediate failure is retained accurately:** CI for intermediate commit `e19e6702e4937fa9f538a9feefd96b1a487bd0cb`, Go run [#47579317865](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47579317865), failed both Go matrix jobs at `Run tests` because the escaped-duplicate fixture accidentally contained two backslashes and did not describe duplicate JSON names. The failure was reproduced from job logs, the fixture was corrected in `6aadccf21bbf87e80c5874e5dd118744f39133cc`, and both Go matrix jobs plus both mobile platform builds and artifact verification passed on the corrected exact SHA. Intermediate Mobile run #47579317870 was cancelled by the subsequent push; it is not treated as passing evidence.
- **Local validation limitation:** no repository worktree is mounted, and the available local Go toolchain is Go 1.23.2 versus the repo requirement of Go 1.26+; no local Go tests/build/race, local `gofmt`, or `git diff --check` is claimed. The passing evidence for this slice is the exact-SHA GitHub Actions above. These results do not prove live upstream acceptance, authorized DRM/media decryption, sustained playback, consumer-app integration, low-resource performance or physical-device behaviour.
- **Source-backed API-scope candidate (not approved):** pinned OpenHongguo v1.0.7 exposes activity ranking at [`sdk/rank.go`](https://github.com/xiaobei206/openhongguo/blob/d4080728a1ee077ac776314e3a33b9d9b39b1146/sdk/rank.go) using `DistributionOrigin` and `/novel/reading/activity_api/get_rank_activity/v1/`. Core has classic rank groups/rows and short-rank APIs but no direct activity-ranking equivalent. Adding it would expand public Go/mobile APIs and require public API review/baseline handling; do not implement/export it until the maintainer resolves API scope. This source observation does not claim live service availability.
- **Next action:** an independent Reviewer should perform targeted M2 carry-forward/M3/M4 review against fixed code/test SHA `6aadccf21bbf87e80c5874e5dd118744f39133cc`, especially strict mobile JSON root/member validation and the category filter call path, alongside bounded series-batch budgeting/fallbacks, HTTP-200-only activation caching, playback route/error handling, and per-stream KeyMaterial ownership. Developer self-check is not independent sign-off. The activity-ranking API-scope decision is a separate maintainer decision.
- **PENDING gates:** independent M2/M3/M4 review; independent SignRequestV3 oracle; live Passport/app-alert/upstream acceptance; authorized media/DRM and sustained playback; low-resource Android measurement; M5 consumer-app integration; physical Android/iOS/TV acceptance; root LICENSE/legal sign-off; explicit public API freeze and stable-release authorization. No stable tag or Release is authorized.


---

## Historical verification snapshot — 2026-12-05 (bounded v1.0.7 series-batch chunking)

- **Remote `main` immediately before this HANDOFF-only update:** `7f625dae311ed7566d0d174e37a83bb44457808b`. Compare from source/test SHA `de303eba027db98cab4322a6bc72381df7346244` to that HEAD is three commits ahead, zero behind; the changed paths are documentation only: `docs/HANDOFF.md`, `docs/ROADMAP.md`, and the v1.0.7 migration matrix. No Go source, tests, workflows, dependencies or generated bindings changed after the source/test SHA. This final HANDOFF write is documentation-only. **Latest source/test SHA remains `de303eba027db98cab4322a6bc72381df7346244`.**
- **Atomic implementation:** `b3502949e87afb06076afd28f1e74f9ba5090f12` (`feat: support bounded multi-request series batches`) adds 20-ID/two-chunk loading and the `SeriesBatchRequestBudget` option; `de303eba027db98cab4322a6bc72381df7346244` (`style: format bounded series batch changes`) is the final formatting correction. Compare from prior main `74e50465279aa97007c914170737cb684bfb254a` is two commits ahead, zero behind, with three source/test paths: `client.go`, `catalog_series_batch.go`, and `catalog_series_batch_v103_test.go`.
- **Compatibility gap and bounded resolution:** pinned OpenHongguo v1.0.7 `sdk/series.go` deduplicates caller IDs and sends requests sequentially in groups of ten. Core previously rejected inputs over ten. Core now accepts up to 20 distinct IDs (at most 40 raw entries), issues up to two sequential chunks of at most ten, removes duplicates, preserves first-seen order and omits rows absent from the upstream response. All chunks share one device preflight, operation context and request budget. Per-request request-builder/parser limits remain ten. New Go option `Options.SeriesBatchRequestBudget` defaults to 10 exchanges and accepts 1..64 (zero selects the default).
- **Regression coverage:** `TestGetSeriesBatchChunksTwentyIDsInOrderAndSharesOneBudget` verifies two 10-ID requests, duplicate de-duplication, first-seen result order, omitted upstream row, signed V5 headers, one registration/activation preflight and a single shared operation budget. `TestNewClientValidatesSeriesBatchRequestBudget` covers negative/over-limit values and default selection.
- **Exact-SHA Go CI:** [run #47565787690](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47565787690), head SHA `de303eba027db98cab4322a6bc72381df7346244`, completed/success. Go 1.26 job #145817120720 and Go 1.27 job #145817120524 completed/success. Both passed release/dependency/API/notice guards, module verification, formatting, vet, unit tests, race tests, package build, five-sample series-batch benchmarks, heap-profile capture and artifact upload. Go 1.27 public API baseline passed; Go 1.26 public API baseline was skipped by matrix policy. Benchmark artifacts: Go 1.26 #15951194533 and Go 1.27 #15952182310.
- **Exact-SHA Mobile bindings CI:** [run #47565787727](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47565787727), same source/test SHA, completed/success. Android AAR job #145817233355, iOS device+simulator XCFramework job #145817233522 and paired artifact verifier #145817804142 completed/success. The verifier downloaded both uploaded artifacts and passed checksums, source-SHA/provenance and matching API-snapshot checks. Android artifact #15951942233 (13,325,131 bytes); iOS artifact #15951733270 (20,649,744 bytes). No separate manual archive inspection is claimed.
- **Intermediate CI truth:** first implementation SHA `b3502949e87afb06076afd28f1e74f9ba5090f12` failed Go run #47565735027 only at `make fmt-check` because of constant alignment and two extra blank lines. The exact issues were corrected in `de303eba027db98cab4322a6bc72381df7346244`. Its Mobile run #47565735004 was cancelled by the newer push. Neither intermediate run is counted as a final pass.
- **Review boundary:** this was developer implementation/source comparison against pinned v1.0.7, not an independent M2/M3/M4 review. The Go-native Options surface adds the batch budget field; Android/iOS mobile method signatures and JSON envelope are unchanged. Current exact-SHA CI is evidence of automated validation and packaging, not live protocol or device acceptance.
- **Local test limitation:** no repository worktree or local Go toolchain is mounted in this session; no local Go command, local build, or local `git diff --check` was run. The successful exact-SHA Actions results above are the only automated test/build claims for this source/test revision.
- **Next action:** independent Reviewer must inspect M2 carry-forward/M3/M4 against `de303eba027db98cab4322a6bc72381df7346244`, including the new multi-chunk request budget/fallback behavior, activation semantics, playback routes and KeyMaterial boundaries. Reopen implementation only for a reproducible defect or additional source-backed parity gap.
- **PENDING gates:** independent M2/M3/M4 review; independent SignRequestV3 oracle; live Passport/app-alert/upstream acceptance; authorized media/DRM and sustained playback; low-resource Android measurement; M5 consumer-app integration; physical Android/iOS/TV acceptance; root LICENSE and legal/redistribution sign-off; explicit stable-release authorization. No stable tag or Release is authorized.

---

## Historical verification snapshot — 2026-12-05 (session handoff re-check)

- **Remote `main` HEAD immediately before this HANDOFF-only update:** `11346626bece8b89a1df9ef909a76a608bda88dc`. GitHub compare from the last code/test SHA `296d0c3a13312f11c234faf355dbad5cdf31b93f` to this HEAD is three commits ahead, zero behind; the seven changed paths are documentation only: `README.md`, `docs/GPT_HANDOFF_PROMPT.md`, `docs/HANDOFF.md`, `docs/M2_PROTOCOL_BOUNDARIES.md`, `docs/ROADMAP.md`, the v1.0.7 migration matrix, and the M2 activation source-follow-up report. No Go source, tests, workflow, dependency, or generated binding changed. **Latest code/test SHA remains `296d0c3a13312f11c234faf355dbad5cdf31b93f`.**
- **Exact-SHA Go CI:** [run #47554678971](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47554678971), head SHA `296d0c3a13312f11c234faf355dbad5cdf31b93f`, completed/success. Go 1.26 job #145782075460 and Go 1.27 job #145782075767 both completed/success. Both jobs passed release/dependency/API/notice guards, module verification, formatting, vet, unit tests, race tests, package build, five-sample near-limit parser benchmark, heap-profile capture and evidence upload. The Go 1.27 API-baseline step passed; the Go 1.26 API-baseline step was skipped by the configured matrix policy.
- **Exact-SHA Mobile bindings CI:** [run #47554678924](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47554678924), same head SHA, completed/success. Android AAR job #145782142418, iOS device+simulator XCFramework job #145782142777, and paired artifact verifier #145782641681 all completed/success. Artifacts #15946709600 (Android, 13,327,722 bytes) and #15947581279 (iOS, 20,644,281 bytes) passed the workflow's download/checksum/source-SHA/provenance/API-snapshot verification. No separate manual archive inspection is claimed in this re-check.
- **Scope re-check and review boundary:** reviewed the current migration matrix, M3 playback research/absorption records, the V103 playback adapter and `internal/v103media` URL/Spade implementation, and the recent activation source-follow-up. No additional reproducible Core defect or source-backed v1.0.7 gap was established in this bounded pass. This is developer self-review, **not** an independent M2/M3/M4 review. GitHub search found no open PR in this repository at the time of the check. The activation follow-up report remains explicitly a developer evidence note, not a reviewer sign-off.
- **Local test limitation:** no repository worktree or local Go toolchain is mounted in this session; no local Go command, local build, or local `git diff --check` was run. Automated evidence is the exact-SHA Actions evidence above; it is not live upstream, DRM/media, consumer-app, or physical-device acceptance.
- **Next action:** an independent Reviewer must review M2 carry-forward/M3/M4 against fixed code/test SHA `296d0c3a13312f11c234faf355dbad5cdf31b93f`, including activation semantics and the playback/KeyMaterial call paths. Reopen implementation only for a reproducible Finding or new source-backed compatibility gap; do not repeat the closed parser inventory or create test-only/document-only progress loops.
- **PENDING gates:** independent M2/M3/M4 review; independent SignRequestV3 oracle; live Passport/app-alert/upstream acceptance; authorized media/DRM and sustained playback; low-resource Android measurement; M5 consumer-app integration; physical Android/iOS/TV acceptance; root LICENSE and legal/redistribution sign-off; explicit stable-release authorization. No stable tag or Release is authorized.

---
## Historical verification snapshot — 2026-12-05 (v1.0.7 device activation parity / M4 exact-SHA CI)

- **Remote `main` HEAD at verification start:** `35952768eab56f6504ddfc6da280e86491de00ca` (`docs: record v1.0.7 activation parity and exact CI handoff`). GitHub compare from source/test SHA `296d0c3a13312f11c234faf355dbad5cdf31b93f` to that HEAD is one commit / seven files, all documentation (`README.md`, `docs/GPT_HANDOFF_PROMPT.md`, `docs/HANDOFF.md`, `docs/M2_PROTOCOL_BOUNDARIES.md`, `docs/ROADMAP.md`, the v1.0.7 migration matrix and the developer source-follow-up note); no Go source, tests, workflow, dependency or generated binding changed. Therefore the **latest source/test SHA remains `296d0c3a13312f11c234faf355dbad5cdf31b93f`**, and the exact-SHA Go/Mobile CI and paired artifacts below apply to that code tree, not to a new code revision. This handoff refresh is documentation-only.
- **Atomic implementation commit:** `854c2893c4e796f0dd23bac8c8e953ccdafadb3e` (`fix: match v1.0.7 activation success semantics`) changed `device.go`, `v103_device.go` and `v103_device_test.go`. The follow-up `296d0c3a13312f11c234faf355dbad5cdf31b93f` (`style: format activation regression tests`) removed one extra blank line in the new test file after the first commit's Go CI correctly failed `make fmt-check`. Compare from `52b517b0c34881faa9eabbc3f4b74b87daf22cc6` to `296d0c3a13312f11c234faf355dbad5cdf31b93f` is two commits, three files; no exported API or dependency change.
- **Confirmed M2-Q1 source mismatch and repair:** the previous V103 activation path accepted any HTTP 2xx and cached `activatedDeviceID`. The pinned OpenHongguo v1.0.7 source (`d4080728a1ee077ac776314e3a33b9d9b39b1146`), `sdk/client.go` blob `69f3b2a422183d0282d0cf80f3c6f83180e44b02`, logs activation status/body length and only caches activation when `resp.StatusCode == 200`; it does not parse the response body. Core now uses a private optional validator on `DeviceProtocol` so custom implementations remain source-compatible; `V103DeviceProtocol` accepts exactly HTTP 200 and leaves the body opaque. 201/202/204 are rejected as `CodeHTTPStatus` and do not enter the activation cache.
- **Regression coverage:** `TestV103ActivationRequiresHTTP200AndDoesNotCacheOther2xx` proves a first 204 is rejected, the next request retries activation, a 200 succeeds and is cached; `TestV103ActivationHTTP200DoesNotParseResponseBody` proves an opaque non-JSON body is not parsed and other 2xx codes are rejected. The existing delete/recreate activation fixture now uses 200 rather than synthetic 204. This resolves the source-level M2-Q1 contract; it does not prove the live endpoint's current response.
- **Exact-SHA Go CI** [run #47554678971](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47554678971) completed/success on `296d0c3a13312f11c234faf355dbad5cdf31b93f`. Go 1.26 job #145782075460 and Go 1.27 job #145782075767 both passed release/dependency/API/notice guards, dependency verification, formatting, vet, `go test -count=1 ./...`, `go test -race -count=1 ./...`, package build, five-sample series-batch benchmarks, heap-profile capture and evidence upload. The Go 1.27 public API baseline passed; the Go 1.26 API-baseline step was skipped by matrix policy. Benchmark artifacts: Go 1.26 #15947411751 and Go 1.27 #15947526355.
- **Exact-SHA Mobile bindings CI** [run #47554678924](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47554678924) completed/success on the same SHA. Android AAR job #145782142418, iOS device+simulator XCFramework job #145782142777, and paired artifact verifier #145782641681 all passed, including artifact download, checksum, source-SHA and matching API-snapshot verification. Artifacts: Android #15946709600 (13,327,722 bytes); iOS #15947581279 (20,644,281 bytes). These latest artifacts were verified by the workflow's paired verifier; they were not separately downloaded and manually inspected in this round.
- **M4 API parity carry-forward:** the earlier `54db6f9...` baseline artifacts were manually inspected and showed 29 Go/Android/iOS mobile business methods with matching Android/iOS public API snapshots and no public KeyMaterial/raw-key export. The current `296d0c3a13312f11c234faf355dbad5cdf31b93f` change adds only a private validator and does not alter the public surface; its Go 1.27 baseline plus Android/iOS binding and paired artifact CI passed.
- **Intermediate CI truth:** the first implementation commit `854c2893c4e796f0dd23bac8c8e953ccdafadb3e` had Go run #47554644859 fail solely at formatting due one extra blank line; the log identified the exact line, which was removed in `296d0c3a13312f11c234faf355dbad5cdf31b93f`. Its mobile run #47554644954 was cancelled by the newer push. Both authoritative workflows for the final code/test SHA `296d0c3a13312f11c234faf355dbad5cdf31b93f` are green; do not describe the intermediate commit as green.
- No local Go command was run because this session has no mounted repository worktree/toolchain. No live Passport/app-alert activation request or captured production response was obtained; no Protocol-Verified/Device-Verified, authorized DRM/media, sustained playback, low-resource measurements, M5 consumer integration or physical Android/iOS/TV acceptance is claimed. No stable tag or Release was created.
- **Next action:** independent Reviewer to assess M2 carry-forward/M3/M4 against fixed SHA `296d0c3a13312f11c234faf355dbad5cdf31b93f`, including the M2-Q1 source-semantic repair. The source-level question is resolved by the pinned v1.0.7 implementation; live service acceptance remains open. Reopen Core code only for a reproducible review finding or new source-backed behavior gap; do not repeat the closed parser inventory. M5 stays in its separate consumer repository and is not changed here without explicit authorization.
- **PENDING gates:** independent M2 carry-forward/M3/M4 review; independent SignRequestV3 oracle; live Passport/app-alert/upstream acceptance; authorized media/DRM and sustained playback; low-resource Android measurement and physical Android/iOS/TV acceptance; M5 consumer integration; root LICENSE/legal sign-off; explicit stable-release authorization. No tag or Release is authorized.


---

## Historical verification snapshot — 2026-12-05 (series-batch nested JSON depth bound)

- **Remote `main` immediately before this final HANDOFF write:** source/test commit `a7fe146298e0ca4ac4db5b3377326285040f2f34` (`fix: bound series batch JSON nesting`), parent `d88760b7eb95e4e547b352b30f1835b6f9af629a`. This HANDOFF update is the final status-document write of the session; no other files are planned after it.
- **Latest source/test SHA:** `a7fe146298e0ca4ac4db5b3377326285040f2f34`. The atomic code/test commit changes only `catalog_series_batch_v103.go` and `catalog_series_batch_v103_test.go`; no public API, workflow, dependency or generated artifact changed.
- **Confirmed defect and fix:** the streaming series-batch preflight recursively skipped nested JSON values but had no explicit nesting-depth limit. An 8 MiB response containing deeply nested unknown row data could drive unnecessary recursive work before typed decoding. Added `maxCatalogSeriesBatchJSONDepth = 64` and propagated depth through every recursive skip path. `TestV103SeriesBatchPreflightBoundsNestedJSONDepth` accepts the exact depth-64 boundary and rejects depth 65 during preflight.
- **Bounded source review:** compared the current Core path against pinned OpenHongguo v1.0.7 (`d4080728a1ee077ac776314e3a33b9d9b39b1146`). Reviewed the series-batch recursive preflight alongside rank-groups depth/node bounds, discover depth/aggregate bounds, hot-search aggregate and nested-board rules, and related catalog parser collection budgets. No second reproducible defect was confirmed in this scoped pass. This is not an exhaustive or independent review of every parser.
- **Exact-SHA Go CI** [run #47549298537](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47549298537) completed/success on `a7fe146298e0ca4ac4db5b3377326285040f2f34`. Go 1.27 job #145765048164 and Go 1.26 job #145765048419 passed module/license checks, formatting, vet, tests, race tests, package build, five-sample near-limit series-batch benchmark, heap-profile capture and evidence upload. Go 1.27 public API baseline passed; Go 1.26 API baseline was skipped by matrix policy. Benchmark artifacts: Go 1.26 #15945270346, Go 1.27 #15944956535.
- **Exact-SHA Mobile bindings CI** [run #47549298538](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47549298538) completed/success on the same source/test SHA. Android AAR job #145765048429, iOS device+simulator XCFramework job #145765048309 and paired artifact verifier #145765517419 passed. Artifacts: Android #15945180905 and iOS #15945575073. This proves build/provenance/checksum/API-snapshot checks, not consumer-app integration or physical-device acceptance.
- No local Go command was run because a repository worktree/toolchain is not mounted in this session. The exact-SHA Actions runs above are the automated evidence; no live upstream acceptance, independent SignRequestV3 oracle, authorized media/DRM, low-resource measurements, M5 consumer-app integration or physical Android/iOS/TV acceptance is claimed. No stable tag or Release was created.
- **Next executable work:** continue the finite v1.0.7 source-to-Core parity audit, prioritizing only demonstrable behavior/resource-bound gaps; close the M2 parser sweep when the remaining scoped paths yield no further reproducible defect, then prepare the exact source SHA and CI evidence for independent M2 carry-forward/M3/M4 review. Do not modify consumer-app repositories without explicit authorization.
- **PENDING independent/external gates:** independent M2 carry-forward/M3/M4 review; independent SignRequestV3 oracle; live Passport/upstream service acceptance; authorized media/DRM and continued playback; low-resource Android and physical Android/iOS/TV acceptance; M5 consumer integration; root LICENSE/legal sign-off; explicit stable-release authorization. No tag/Release is authorized.

---

## Historical verification snapshot — 2026-12-05 (OpenHongguo v1.0.7 parity + M2 parser fan-out fix)

- **Remote `main` immediately before this final HANDOFF write:** docs-only sync commit `43dd9cc64aa521ce898002d5691225f8921a0d6e`, parent `8fdb54544507d846f1350e62fb4e7ede857377ea`. This HANDOFF is the final status-document write of the session; no other files are planned after it.
- **Latest source/test SHA:** `8fdb54544507d846f1350e62fb4e7ede857377ea`. The only later commit before this HANDOFF was documentation-only, touching README, ROADMAP and the v1.0.7 compatibility matrix. No code, test, workflow, dependency or generated artifact changed after this source/test SHA.
- **Compatibility baseline:** OpenHongguo v1.0.7, pinned at upstream source SHA `d4080728a1ee077ac776314e3a33b9d9b39b1146`. v1.0.3 is a historical regression baseline only.
- **Implemented work in the current source/test tree:**
  - Endpoint-specific signer-family routing for legacy GET/POST, allowlisted Search Suggest SignV3GET, and mapped Mobile V5 endpoints.
  - Restricted and bounded V5 api5→api3 host fallback for Series detail, Series batch, ShortRank and Danmaku; narrow legacy POST fallback for Series detail/Batch only. Retries rebuild/re-sign requests with the same caller context and operation budget; custom origins do not fall through to production backup hosts.
  - Danmaku Core API/parser, time-window pagination, duration fallback, bounded opaque series/episode-bound cursor, V5 host fallback, and Android/iOS JSON façade tests.
  - Safe staged anonymous-profile replacement: register and validate first, atomically persist completed profile, preserve old profile on registration/validation/save failure; invalidate activation/MiniReel caches only while Client remains open. Mobile `ReplaceDeviceProfile()` returns the committed `profile_json` envelope for encrypted/private app-side storage.
  - One-shot MiniReel whole-profile recovery only after a genuine route-local identity refresh changes generation and its retry is still rejected/final-empty. The default playback budget is 43 exchanges; reset starts only when at least 22 budget units remain. At most one replacement and one full retry; concurrent resolvers use profile generation to avoid duplicate registration.
  - The current M2 targeted parser sweep fixed Search preflight's missing **aggregate** episode fan-out bound for recognized series entries whose ID/title are valid and `episode_cnt` is zero/missing. Each nested series list remains capped at 20 and aggregate episode fan-out is limited to 400; the fixture with 420 entries fails before typed decode, and the exact 400-entry boundary passes. Discriminator fields are read leniently during preflight so malformed typed fields do not mask an aggregate resource-limit failure. Rank/discover preflight paths were also inspected in this bounded pass; no additional reproducible gap was found there. This is not an exhaustive or independent review of every parser.
- **Source/test commit trail for the recent work:** atomic profile replacement starts at `1744035bc02ec7d0e0dc4d53e583a4d36a0bee43`; bounded playback profile recovery starts at `c65cd3f44f080d2cea9b449477d0dae37e3e442c`; latest parser fix is `8fdb54544507d846f1350e62fb4e7ede857377ea` (`fix: preserve aggregate preflight error precedence`). An earlier CI attempt on `86a58ec7f49b6d2af77bc1fa97dd8a3517c85bf4` exposed an error-precedence regression in the new preflight discriminator fields; the fields were changed to `json.RawMessage` and read leniently. Do not report that intermediate SHA as green; only the exact SHA below is green.
- **Exact-SHA Go CI** [run #47548362170](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47548362170) completed/success on `8fdb54544507d846f1350e62fb4e7ede857377ea`. Go 1.27 job #145762069915 and Go 1.26 job #145762070146 passed formatting, `go vet`, tests, race tests, package build, five-sample near-limit series-batch benchmark, heap-profile capture and evidence upload. Go 1.27 public API baseline passed; Go 1.26 public-API baseline was skipped by matrix policy.
- **Exact-SHA Mobile bindings CI** [run #47548362176](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47548362176) completed/success on the same SHA. Android AAR job #145762163883, iOS device+simulator XCFramework job #145762163675 and paired artifact verifier #145762654734 passed. Build artifacts: Android #15944668483 and iOS #15944358942. Benchmark/heap-profile evidence artifacts: Go 1.27 #15944850847 and Go 1.26 #15944443229. The paired verifier checked checksums, source SHA and matching API snapshots/provenance.
- No local Go command was run because a repository worktree/toolchain is not mounted in this session. Exact-SHA CI, not an unrun local command, is the reported automated evidence. No live upstream acceptance, independent SignRequestV3 oracle, authorized media/DRM, low-resource measurements, M5 consumer-app integration, or physical Android/iOS/TV acceptance is claimed. No stable tag or Release was created.
- **Next executable work:** continue a finite source-to-Core v1.0.7 parity audit, changing code only for reproducible functional/resource-bound defects; then provide this fixed source SHA and exact CI evidence for independent M2 carry-forward/M3/M4 review. Do not modify consumer-app repositories without explicit authorization.
- **PENDING independent/external gates:** independent M2 carry-forward/M3/M4 review; independent SignRequestV3 oracle; live Passport/upstream service acceptance; authorized media/DRM and continued playback; low-resource Android and physical Android/iOS/TV acceptance; M5 consumer integration; root LICENSE/legal sign-off; explicit stable-release authorization. No tag/Release is authorized.



---

## Historical verification snapshot — 2026-12-05 (v1.0.7 signer-family routing)

- Remote `main` immediately before this final HANDOFF write: documentation commit `7d3bc8c11f745a88abf5cf8741c17bfc76a3dda5`. This session's documentation-only status commits are ROADMAP `baf6a1561354bc813622972f2766836b79f360af` and migration matrix `7d3bc8c11f745a88abf5cf8741c17bfc76a3dda5`. This HANDOFF update is the final status-document write.
- Latest source/test SHA: `9cc08e87d2cbfa7607af5255b67bf7211295600c`. Earlier atomic code/test commits in this sequence: `f4340e69b29b55c848706f73386ecdbf594d60d2` (endpoint-specific signing dispatch and V5 catalog builders), `b2b9ca1d8589f1c07335f13f948ae8d563f7ee4f` (route-family regression coverage and legacy wrapper correction), `9edb2cc78d4be01fe79ae2c374941b5c9d055fc2` (legacy signer test/import), `0e28d241844464ca55e70ed7d1e3f5b777b06919` (restore V5 query parser declaration and correct V5 ticket assertion), and `9cc08e87d2cbfa7607af5255b67bf7211295600c` (gofmt correction). Since `9cc08e8`, only documentation files have changed.
- Implemented on the source/test SHA:
  - `SignLegacyRequest` is separate from mobile `SignRequestV3` and Mobile V5. It follows the pinned v1.0.7 legacy request-family shape: 32-candidate ticket selection excluding F13 branch 1, timestamp-only Argus/Ladon, legacy Gorgon/Helios/Medusa and exact POST body binding. Compatibility `SignGET`/`SignPOST` wrappers now use the legacy family.
  - `V103Signer` has endpoint-specific dispatch: legacy GET for ordinary catalog GET paths and classic rank; dedicated mobile SignV3GET only for Search Suggest; Mobile V5 for Series detail, Series batch, ShortRank and existing playback V5 routes; legacy POST for Album detail, Person works and ShortFilter. ShortRank is distinguished from classic rank on their shared rank-cells path.
  - Series detail, Series batch and ShortRank builders now use the 7.4.3.32 Mobile V5 query/header profile, including device-derived `rom_version`; V5 query rejects `ts` and preserves the ticket slot/order. Added route-family and legacy signer regression tests.
- Exact-SHA Go CI [#47539597188](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47539597188) completed/success: Go 1.26 job #145734627724 and Go 1.27 job #145734627377 both passed formatting, vet, tests, race tests, package build, five-sample near-limit benchmark, heap-profile capture/upload and workflow guards. Go 1.27 public API baseline passed; Go 1.26 baseline was skipped by matrix policy.
- Exact-SHA Mobile CI [#47539596756](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47539596756) completed/success: Android AAR #145734720895, iOS device+simulator XCFramework #145734721008, and paired artifact verifier #145735160950 all passed. The verifier checked checksums, source SHA and matching API snapshots. This is build/provenance evidence, not consumer-app or physical-device acceptance.
- The initial commits in this session exposed parser and gofmt failures; both were corrected and the final exact source/test SHA `9cc08e8` passed the complete Go and Mobile workflows. Do not transfer earlier failed/cancelled run results to this final SHA.
- P0 endpoint→signer-family routing is implemented and source-level regression-tested, but P0 is not wholly closed: Series/SeriesBatch fallback to legacy POST on explicitly recoverable failure classes is still missing. P1 remains: mapped api5→api3 bounded host fallback for Series/SeriesBatch/ShortRank/Danmaku (only approved primary-origin requests, fresh signature per host, retry only eligible empty/transport/5xx/101116-class failures, terminal auth/rate-limit/signature/cancel, same operation budget); Danmaku API/parser/cursor/mobile façade. P2 MiniReel final fallback and safe atomic profile replacement also remain.
- No local Go commands were run because no working tree was mounted. No live upstream acceptance, independent V103 SignRequestV3 oracle, authorized media/DRM, low-resource measurements, consumer-app, Android/iOS/TV physical-device acceptance, or release authorization is claimed. No stable tag or Release was created.
- Next executable work: implement and test the explicitly scoped V5 api5→api3 host policy for Series detail, Series batch and ShortRank, including custom-origin fail-closed and same-budget/fresh-signature assertions; separately complete the Series/SeriesBatch recoverable legacy POST fallback. Then implement Danmaku API/parser/mobile façade.
- PENDING: independent M2 carry-forward/M3/M4 review; independent V103 SignRequestV3 oracle; live upstream and authorized media/DRM; low-resource and physical-device measurements; M5 consumer integration; root LICENSE/legal sign-off; Android/iOS/TV acceptance; explicit stable-release authorization.

---

## Historical verification snapshot — 2026-12-05 23:05 +0800

- Main HEAD before this documentation-only migration update: `82b7594916507589d9c6f0a15fe27b4052531c37`. Last source/test SHA is the same; latest source change fixes classic-rank pagination when offset is omitted/null.
- Current upstream reference: OpenHongguo [v1.0.7](https://github.com/xiaobei206/openhongguo/releases/tag/v1.0.7), source commit `d4080728a1ee077ac776314e3a33b9d9b39b1146`, published 2026-12-04. Exact-SHA upstream CI #47289373380 and Release workflow #47289377170 succeeded. v1.0.3 is historical baseline only.
- Core Go CI #47533259598 completed/success: Go 1.26.x and 1.27.x passed.
- Core Mobile CI #47533259619 completed with partial failure: Android AAR passed; iOS XCFramework failed at Upload iOS XCFramework; artifact verifier skipped. This SHA is not a dual-platform pass.
- Last complete Android+iOS artifact verification is source/test SHA `d1b27e6fd5578c5e12f8d73eed7518c1a0769a7e`, run #47532228875; it predates the current source change.
- No local Go commands, live upstream, authorized media/DRM, consumer-app or physical-device tests were run for `82b7594`. No stable tag/Release is authorized.
- Next: P0 signer-family alignment; P1 mapped V5 api5→api3 fallback and Danmaku API; P2 MiniReel final fallback/profile replacement. See [v1.0.7 migration matrix](compatibility/2026-12-05-openhongguo-v1.0.7-migration.md). M2 parser work is a bounded close-out only.
- PENDING: independent M2/M3/M4 review; independent V3 signing oracle; live upstream; authorized DRM/media; old/physical Android/iOS/TV acceptance; M5; root LICENSE/legal sign-off; release authorization.

- Next implementation order: P0 endpoint signer-family correction; P1 mapped V5 api5→api3 failover and Danmaku API; P2 MiniReel final fallback/profile replacement. See [v1.0.7 migration matrix](compatibility/2026-12-05-openhongguo-v1.0.7-migration.md). M2 parser hardening is a bounded close-out only.


## Historical verification snapshot — 2026-12-05 22:35 +0800

- Remote `main` immediately before this final HANDOFF write: `6236311b0fa2604c754a48b2537513344070ec50`. The status mirrors were committed first: README `0fb1dfcfbe9c0f9df6af53d5a8ae08c8647f8afa`, ROADMAP `4f5d55bed940140d2ff2e8d5f3b0926a6ce35f60`, M6 readiness `6236311b0fa2604c754a48b2537513344070ec50`; this HANDOFF update is the final status-document write.
- GitHub compare from source/test SHA `5a1570d2c9b8f95a85bd3eeada2bbfb5ec601546` to pre-HANDOFF main reports 15 documentation-only commits; changed files: README.md, docs/HANDOFF.md, docs/M6_RELEASE_READINESS.md, docs/ROADMAP.md. No source, test, workflow, dependency or generated-file changes.
- Latest source/test SHA remains `5a1570d2c9b8f95a85bd3eeada2bbfb5ec601546`. Implementation `6d3de26c0107b9db6eb3dccdbe358a939ab2f1d5` fixes duplicate top-level `"data": null` map-reset semantics in the series-batch streaming preflight; test commit `5a1570d2c9b8f95a85bd3eeada2bbfb5ec601546` adds object→null and object→null→object differential cases.
- Exact-SHA Go CI [#47530887110](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47530887110) completed/success: Go 1.26 job #145707602319 and Go 1.27 job #145707602058. Both passed required guards, module/license verification, format, vet, tests, race, build, five-sample benchmark, heap-profile capture and artifact upload; Go 1.27 API baseline passed, Go 1.26 baseline was policy-skipped.
- Exact-SHA Mobile CI [#47530886917](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47530886917) completed/success: Android AAR #145707603905, iOS device+simulator XCFramework #145707603581 and paired artifact verifier #145708179372 all passed. This is build/provenance/checksum/API-snapshot evidence, not consuming-app or physical-device acceptance.
- This session reviewed `catalog_short_rank_v103.go` and `catalog_hot_search_v103.go` including their preflight helpers. Short-rank enforces aggregate cell, work+actor row, nested-selector and actor-subtitle bounds; hot-search enforces aggregate outer/Lynx cells, rows, topics, boards and topic secondary-info, plus a nesting-depth guard. No deterministic defect was confirmed; no speculative change was made.
- No local Go commands were run because the repository worktree/toolchain is not mounted. No live upstream, authorized media/DRM, low-resource device, consumer-app or physical-device validation is claimed. No stable tag or Release was created.
- Next executable task: continue M2 parser compatibility audit across remaining response parsers, prioritizing duplicate JSON member semantics, nested fan-out and aggregate allocation before typed decode. Add code/tests only when a reproducible mismatch or missing bound is demonstrated.
- PENDING: independent M2 carry-forward/M3/M4 review; independent V103 SignRequestV3 oracle; live upstream and authorized-media/DRM validation; low-resource/physical-device measurement; M5 consumer integration; root LICENSE/legal decision; Android/iOS/TV acceptance; explicit stable-release authorization. No stable tag or Release is authorized.

## Historical verification snapshot — 2026-12-05 22:28 +0800

- Remote `main` immediately before this final HANDOFF write: `4fc1415c9c522b092b71b8a15905b9732a5b2195`. Status mirrors committed first: README `41ec1e9184733c67cc0a934e8d7a12f53a77c76c`, ROADMAP `a7f5baf8a76c5ca21189edd4ae1cb12f1effc432`, M6 readiness `4fc1415c9c522b092b71b8a15905b9732a5b2195`; this HANDOFF update is the final status-document write.
- Latest source/test SHA: `5a1570d2c9b8f95a85bd3eeada2bbfb5ec601546`. Implementation commit `6d3de26c0107b9db6eb3dccdbe358a939ab2f1d5` changes only `catalog_series_batch_v103.go`; test commit `5a1570d2c9b8f95a85bd3eeada2bbfb5ec601546` adds duplicate-null differential cases. No workflow, dependency, generated-file or public API changes.
- Defect fixed: Go `encoding/json` resets a map destination when a later duplicate `"data": null` appears. The streaming preflight previously retained keys from earlier `data` objects and could reject a payload that the typed envelope decoder would accept. It now clears its unique-key set and overflow state on null. Regression cases compare preflight with typed map decode for object→null and object→null→object.
- Exact-SHA Go CI [#47530887110](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47530887110) completed/success: Go 1.26 job #145707602319 and Go 1.27 job #145707602058 passed guards, dependency/license, format, vet, tests, race, build, five-sample benchmark, heap-profile capture and artifact upload. Go 1.27 API baseline passed; Go 1.26 baseline was policy-skipped.
- Exact-SHA Mobile CI [#47530886917](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47530886917) completed/success: Android AAR #145707603905, iOS device+simulator XCFramework #145707603581 and paired artifact verifier #145708179372 all passed, including checksum, source-SHA and matching API-snapshot re-verification. This is packaging/provenance evidence, not app or physical-device acceptance.
- No local Go commands were run because the repository worktree/toolchain is not mounted. No live upstream, authorized media/DRM, low-resource device, consumer-app or physical-device validation is claimed. No stable tag or Release was created.
- Next executable work: continue M2 parser compatibility and aggregate resource-boundary audit (duplicate envelope members, nested fan-out and malformed inputs), then inspect other catalog parsers for equivalent bounded-preflight semantic drift.
- PENDING: independent M2 carry-forward/M3/M4 review; independent V103 SignRequestV3 oracle; live upstream and authorized media/DRM validation; low-resource/physical-device measurement; M5 consumer integration; root LICENSE/legal decision; Android/iOS/TV acceptance; explicit stable-release authorization. No stable tag or Release is authorized.

## Historical verification snapshot — 2026-12-05 22:28 +0800

- Remote `main` immediately before this final HANDOFF write: `b0bd710621e01ecf2c6d61652d3ba2ec5e31bf53`. Status mirrors committed first: README `fbffc4d5404fa7a8114338741d33e653ff68b11c`, ROADMAP `b59b5e7a6d5cdd406209549922f1f8bf8b0203b5`, M6 readiness `b0bd710621e01ecf2c6d61652d3ba2ec5e31bf53`; this HANDOFF update is the final status-document write.
- Latest source/test SHA: `5a1570d2c9b8f95a85bd3eeada2bbfb5ec601546`. Implementation commit `6d3de26c0107b9db6eb3dccdbe358a939ab2f1d5` changes only `catalog_series_batch_v103.go`; test commit `5a1570d2c9b8f95a85bd3eeada2bbfb5ec601546` adds duplicate-null differential cases. No workflow, dependency, generated-file or public API changes.
- Defect fixed: Go `encoding/json` resets a map destination when a later duplicate `"data": null` appears. The streaming preflight previously retained keys from earlier `data` objects and could reject a payload that the typed envelope decoder would accept. It now clears its unique-key set and overflow state on null. Regression cases compare preflight with typed map decode for object→null and object→null→object.
- Exact-SHA Go CI [#47530887110](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47530887110): Go 1.27 job #145707602058 and Go 1.26 job #145707602319 were still in_progress at last query; formatting, vet, tests and build completed successfully on both, while race/benchmark stages were not all complete. Exact-SHA Mobile CI [#47530886917](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47530886917): Android job #145707603905 and iOS device+simulator job #145707603581 were in_progress at binding stage. No complete workflow pass is claimed.
- Previous full CI/artifact verification applies only to prior source/test SHA `899251d8a59ae0fe9ae3673f94d39bd3aa41165e`; it does not transfer to this changed SHA. No local Go commands were run because the repository worktree/toolchain is not mounted. No live upstream, authorized media/DRM, low-resource device, consumer-app or physical-device validation is claimed. No stable tag or Release was created.
- Next executable work: verify both exact-SHA workflows and all required jobs, inspect failures if any, then continue M2 parser compatibility and aggregate resource-boundary audit (duplicate envelope members, nested fan-out and malformed inputs) without duplicating coverage.
- PENDING: independent M2 carry-forward/M3/M4 review; independent V103 SignRequestV3 oracle; live upstream and authorized media/DRM validation; low-resource/physical-device measurement; M5 consumer integration; root LICENSE/legal decision; Android/iOS/TV acceptance; explicit stable-release authorization. No stable tag or Release is authorized.

## Historical verification snapshot — 2026-12-05 22:33 +0800

- Remote `main` immediately before this final HANDOFF write: `5a5800aa52dbb8c289727afa2b7c1882b04d510d`. Status mirrors committed first: README `eda126b0eb3e836934e7f75fd21a10242d516613`, ROADMAP `6d9e1d96e758878cad505ef64531474909f83e11`, M6 readiness `5a5800aa52dbb8c289727afa2b7c1882b04d510d`; this HANDOFF update is the final status-document write.
- Latest source/test SHA: `899251d8a59ae0fe9ae3673f94d39bd3aa41165e`. CI workflow SHA: `fa5ac0b6837f5e455061ec12213167ebeba834ef`; later commits in the current main history are documentation-only. No source/test SHA changed during this status sync.
- Exact workflow-SHA Go CI [#47529950335](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47529950335) completed/success. Go 1.26 job #145704670910 and Go 1.27 job #145704671190 passed guards, dependency/license, format, vet, tests, race, build, five-sample benchmarks, heap-profile capture and artifact upload. Go 1.26 API-baseline step was policy-skipped; Go 1.27 baseline passed.
- Exact workflow-SHA Mobile CI [#47529950387](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47529950387) completed/success: Android AAR #145704671301, iOS device+simulator XCFramework #145704671076 and paired artifact verifier #145705176225 all passed. This is CI build/provenance/checksum/API-snapshot evidence, not consuming-app or physical-device acceptance.
- Downloaded and inspected benchmark artifacts #15936477838 (Go 1.26) and #15936509169 (Go 1.27). Isolated five-sample ranges: Go 1.26 preflight 39.5–42.6 µs/op, 15,248 B/op, 640 allocs/op; typed map/RawMessage decode 14.4–14.6 µs/op, 3,136 B/op, 45 allocs/op; full parser 107.6–108.0 µs/op, 51,208 B/op, 1,059 allocs/op. Go 1.27 preflight 11.9–12.3 µs/op, 5,712 B/op, 185 allocs/op; decode 7.4–7.5 µs/op, 2,664 B/op, 29 allocs/op; full parser 58.9–60.0 µs/op, ~28,910 B/op, 437 allocs/op.
- Heap profiles were inspected. They combine isolated parser sub-benchmarks and the near-limit end-to-end benchmark; cumulative allocation attribution includes fixture construction/formatting as well as parser work, so they are not parser-only profiles. In-use snapshots are around 1 MiB and dominated by runtime/startup allocations; they do not establish retained parser growth. No optimization is justified from these mixed profiles or hosted-runner timings. Low-end Android and 8 MiB worst-case performance remain unmeasured.
- Reviewed `catalog_series_batch_v103.go` and `catalog_series_batch_v103_test.go`: current fixtures exercise novel linkage, subtitles, right-text, unknown `secondary_infos`, counts, platform and age-gate fields; malformed/oversized input and duplicate-key map semantics have regression coverage. No additional deterministic defect was established in this slice. Next executable work: continue M2 auxiliary-field, malformed-input and aggregate resource-boundary audit, avoiding duplicate coverage; only optimize with representative evidence.
- No local Go commands were run because the repository worktree/toolchain is not mounted. No live upstream, authorized media/DRM, low-resource device, consumer-app or physical-device validation is claimed. No stable tag or Release was created.
- PENDING: independent M2 carry-forward/M3/M4 review; independent V103 SignRequestV3 oracle; live upstream and authorized media/DRM validation; low-resource/physical-device measurement; M5 consumer integration; root LICENSE/legal decision; Android/iOS/TV acceptance; explicit stable-release authorization. No stable tag or Release is authorized.

## Historical verification snapshot — 2026-12-05 22:10 +0800 (session handoff correction)

- Verified remote `main` HEAD before this documentation sync: `7b98b50688cf7e1f335799fe1da0237b4415d4fc`. The prior 22:06 snapshot recorded `4e78faeb3cd81d639489956a1d67dcdf15f8e302`; actual current main had advanced. Compare from last code/test SHA `3114fc694b8f4cd7c478eef789a888829d658339` to `7b98b50688cf7e1f335799fe1da0237b4415d4fc` is 13 commits ahead and changes only README, HANDOFF, M6 readiness and ROADMAP. No source, tests, workflow, dependency or generated files changed. Status mirrors corrected in this sync: README `3d324dbed201b555e89d59310bdcc009e10c912c`, ROADMAP `11d755060edab88bf8e56ded0676c6e92e032b79`, M6 `6ab56846f11d65ff2d287f356357d8a2283bae19`; this HANDOFF write is last.
- Last code/test SHA remains `3114fc694b8f4cd7c478eef789a888829d658339`. Exact-SHA Go CI [#47528206567](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47528206567): Go 1.26 #145699375480 and Go 1.27 #145699375772 completed/success. Required guards, module/license verification, format, vet, tests, race, build, five-sample benchmark, heap profile and artifact upload succeeded; Go 1.26 API baseline was policy-skipped, Go 1.27 baseline passed.
- Exact-SHA Mobile CI [#47528206603](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47528206603): iOS #145699383063, Android #145699383145 and paired artifact verifier #145699827208 completed/success. Provenance/checksum/source-SHA/API-snapshot verification passed. This does not establish physical-device or consuming-app acceptance.
- Existing benchmark artifacts for `3114fc694b8f4cd7c478eef789a888829d658339`: Go 1.26 148.4–152.7 ms/op, ~17.953 MB/op, 1,088 allocs/op; Go 1.27 30.76–31.28 ms/op, ~17.938 MB/op, 483–485 allocs/op. Runner is GitHub-hosted AMD EPYC x86_64. Profile shows ~7.5 MiB fixture/harness allocation plus overlapping cumulative parser attribution; do not infer parser-only costs or Android memory from these figures.
- This session re-read the mandatory GPT handoff prompt, AGENTS, README, PROJECT_CHARTER, HANDOFF, ROADMAP, REVIEW_PROCESS and PERFORMANCE; verified current main commits/compare and enumerated all jobs for both exact-SHA workflows. No source/test edits, local Go execution, new CI run or artifact download occurred this session; repository worktree is not mounted.
- PENDING: independent M2 carry-forward/M3/M4 review; independent V103 SignRequestV3 oracle; live upstream and authorized media/DRM; low-resource/physical-device measurement; M5 consumer integration; root LICENSE/legal decision; Android/iOS/TV acceptance; explicit stable-release authorization. No tag or Release created.
- Next executable work: add isolated parser benchmarks using a prebuilt near-limit fixture, excluding setup and formatting from the timed loop; benchmark preflight-only, typed map/RawMessage decode-only and full parse on Go 1.26/1.27 with identical input. Preserve duplicate-key semantics, row order, error behaviour and the 8 MiB response cap. Use the isolated profiles—not prior mixed harness profiles—to decide whether streaming decode is justified.

## Historical verification snapshot — 2026-12-05 22:12 +0800

- Latest code/test SHA: `3114fc694b8f4cd7c478eef789a888829d658339`. The duplicate-key differential test was added in `f6a515151329b36c6d5f48adae9b79b92ada151f`; a formatting-only correction produced the final SHA `3114fc694b8f4cd7c478eef789a888829d658339`.
- Added `TestV103SeriesBatchPreflightMatchesJSONDuplicateKeyMapSemantics`: it compares preflight unique-key-limit decisions with Go `encoding/json` map merging for repeated row keys, exact-limit duplicates, repeated top-level `data` members and aggregate overflow. Existing malformed-input and repeated-data regression tests remain.
- Exact-SHA Go CI [run #47528206567](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47528206567) completed/success. Go 1.26 job `145699375480` and Go 1.27 job `145699375772` passed guards, release/dependency/API-baseline script checks, module/license verification, format, vet, tests, race, build, five-sample benchmark and heap-profile upload. Go 1.26 API baseline was skipped by matrix policy; Go 1.27 baseline passed.
- Exact-SHA Mobile bindings CI [run #47528206603](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47528206603) completed/success: iOS device+simulator XCFramework `145699383063`, Android AAR `145699383145`, and paired artifact verifier `145699827208` all completed/success, including checksum, source-SHA and matching API-snapshot re-verification.
- Status mirrors were updated after the code/test SHA: README `38fa4c568866c20b914a911a4cafd23546661c38`, ROADMAP `b10f7d9ff0583fc8cfa003043cca8dbc84a55017`, M6 `d874657197e8225d9eae2bb7f6609e170d5c5fb5`. This HANDOFF update is the final status-document write for this snapshot.
- Local Go commands were not run because the repository working tree is not mounted; exact-SHA Actions provide automated test evidence. No live upstream, authorized-media/DRM, consumer-app, low-resource-device or physical-device validation is claimed. No stable tag or Release created.
- Next: continue M2 batch/detail auxiliary-field and endpoint parity audit; inspect series-batch parser benchmark evidence and separate parser allocations from fixture/harness allocations before proposing scanner optimization. Independent M2 carry-forward/M3/M4 review, independent FQNovel V103 SignRequestV3 oracle, live upstream/authorized media/DRM, low-resource measurements, M5, root LICENSE/legal and explicit stable-release authorization remain PENDING.

## Historical verification snapshot — 2026-12-05 21:24 +0800

- Verified remote main HEAD: `10bdda0237648a7fba2610e45c473faf8e3312fb` (docs-only). Last source/test SHA remains `3ca3f241ad34c0bf4e78c6069336a583821f65f3`. GitHub compare reports 13 commits ahead from the source/test SHA and changes only README.md, docs/ROADMAP.md, docs/M6_RELEASE_READINESS.md and docs/HANDOFF.md; no source, tests, workflows, dependencies or generated artifacts changed.
- Exact-SHA Go CI [run #47522995643](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47522995643) completed/success. Go 1.27 job `145683293829` and Go 1.26 job `145683294117` both succeeded; Go 1.26 API-baseline step was policy-skipped, while Go 1.27 baseline passed. Both jobs passed guards, module verification, formatting, vet, tests, race tests, build and five-sample near-limit series-batch benchmark/heap-profile capture.
- Exact-SHA Mobile bindings CI [run #47522995585](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47522995585) completed/success: Android AAR job `145683261503`, iOS device+simulator XCFramework job `145683261726`, and paired artifact verifier `145683718169` all succeeded. Artifact provenance, checksums, source SHA and matching API snapshots were re-verified. These are CI/package proofs, not physical-device acceptance.
- This session re-read the mandatory handoff prompt, AGENTS, README, PROJECT_CHARTER, HANDOFF, ROADMAP and M6 gate. Re-audited recommendation cross-cell preflight (including both video_data/cell_data candidates), short-rank nested selector/video/actor/subtitle budgets, and hot-search recursive Lynx/board/row/topic/secondary-info budgets. No new deterministic defect was confirmed in those three paths; no duplicate implementation was added.
- Follow-up audit candidate: `ParseSeriesBatchResponse` currently unmarshals `data` directly into a Go map and checks `maxCatalogSeriesBatchIDs` only after map allocation. The response body is bounded by the Client transport, so this is not an unbounded network allocation; next session should inspect the actual response-body ceiling and decide whether a streaming object-member preflight is warranted before changing behaviour.
- No source/test changes or new CI runs were made in this session. Local Go commands were not run; CI is the verification evidence for the exact source/test SHA above. No live upstream, authorized-media/DRM, consumer-app or physical-device validation is claimed. No release/tag created.
- Next automated task: inspect batch-response size limits and add a bounded object-member preflight plus exact-limit/overflow tests only if it materially improves the existing transport bound; then continue remaining M2 parser audit. Independent M2 carry-forward/M3/M4 review, independent SignRequestV3 oracle, live upstream/authorized media, low-resource device measurement, M5 integration, root LICENSE/legal and explicit stable-release authorization remain PENDING.

## 历史接力摘要 — 2026-12-05（M2 recommendation cross-cell aggregate preflight）

- 本轮接手时 main HEAD 为 `61b593e5728901730b73a1117c4128efc757c449`。本轮源码实现提交：`e631ead78e70cd3225afddbec1bb8c3ea331d26b`（跨 cell preflight）、`5e87ec3ed132f82c9e15edf5face979d8142b8f6`（覆盖 fallback 候选）；测试提交：`221e7f83ddf34daed52641cd61ca160772289a01`、`3ca3f241ad34c0bf4e78c6069336a583821f65f3`。当前代码/测试 SHA 为 `3ca3f241ad34c0bf4e78c6069336a583821f65f3`。本轮状态文档同步前 main HEAD 精确为 `5291e087903af8d0d1bdf0f1876d2fa44820c9f3`，随后 README、ROADMAP、M6 的成功 CI 镜像更新均为 docs-only；本 HANDOFF 为最后一次状态文档写入。
- 实际缺陷：`ParseSeriesRecommendationsResponse` 原本仅限制单 cell 100 rows 和总 cell 128；多个 fallback cells 可能逐一展开，最大 128×100 行，而最终只保留一个 cell。新增 `preflightV103SeriesRecommendationRows`，跨所有 cells 累计 `video_data` 和 `cell_data` 两个候选列表，整体限制为现有公开结果上限 100。必须统计两者：当 `video_data` 存在但解析后没有可用 item 时，原解析逻辑仍会 fallback 到 `cell_data`。保留原 per-cell 限额、show_type=160 优先和 fallback 顺序。
- 测试覆盖跨 cell 合计 100 接受、101 拒绝，以及非空但无有效 ID 的 `video_data` 触发 `cell_data` fallback 时也计入 aggregate；旧单 cell / cell 数超限测试保留。
- 精确 SHA `3ca3f241ad34c0bf4e78c6069336a583821f65f3` 的 Go CI [#47522995643](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47522995643) completed/success：Go 1.27 job `145683293829`、Go 1.26 job `145683294117` 均 success。Mobile bindings CI [#47522995585](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47522995585) completed/success：Android AAR `145683261503`、iOS device+simulator XCFramework `145683261726`、paired artifact verifier `145683718169` 均 success。CI 证据仅覆盖该精确代码/测试 SHA；不代表实机或 live upstream 验证。
- 前一中间 SHA `221e7f83...` 的 Go CI 因多余空行格式检查失败，后续 SHA 已修正；最终 SHA 的两套 CI 全部成功。未提供本地 Go 工具链，未运行本地 gofmt、vet、go test、race、build 或 diff-check。无真实 upstream、授权媒体/DRM、消费端集成或实机验证；未创建 release/tag。
- 下一步：继续 M2 剩余 catalog parser 的 nested preflight / aggregate fan-out 审计。独立 M2 carry-forward/M3/M4 review、SignRequestV3 独立 oracle、真实 upstream/授权媒体/DRM、低资源测量、M5、根 LICENSE/legal、Android/iOS/TV 实机验收及明确 stable Release 授权仍未关闭。

## 历史接力摘要 — 2026-12-05（M2 recommendation cross-cell aggregate preflight）

- 本轮接手时 main HEAD 为 `61b593e5728901730b73a1117c4128efc757c449`。本轮源码实现提交：`e631ead78e70cd3225afddbec1bb8c3ea331d26b`（跨 cell preflight）、`5e87ec3ed132f82c9e15edf5face979d8142b8f6`（覆盖 fallback 候选）；测试提交：`221e7f83ddf34daed52641cd61ca160772289a01`、`3ca3f241ad34c0bf4e78c6069336a583821f65f3`。当前代码/测试 SHA 为 `3ca3f241ad34c0bf4e78c6069336a583821f65f3`。状态文档同步前 main HEAD 为该 SHA；README `0f9cedab...`、ROADMAP `f9609f2...`、M6 `0a9b79d...`、HANDOFF `9dfdae0...` 的历史文档写入随后使 main 前进，均为 docs-only。本轮状态文档同步顺序为 README `1d7e6be2...` → ROADMAP `980264d...` → M6 `0457a770...` → HANDOFF；写入 HANDOFF 前 main HEAD 精确为 `0457a7700816f6298f43598293f0a19b06f416e8`，本次 HANDOFF 是最后一次状态文档写入。
- 实际缺陷：`ParseSeriesRecommendationsResponse` 原本仅限制单 cell 100 rows 和总 cell 128；多个 fallback cells 可能逐一展开，最大 128×100 行，而最终只保留一个 cell。新增 `preflightV103SeriesRecommendationRows`，跨所有 cells 累计 `video_data` 和 `cell_data` 两个候选列表，整体限制为现有公开结果上限 100。必须统计两者：当 `video_data` 存在但解析后没有可用 item 时，原解析逻辑仍会 fallback 到 `cell_data`。保留原 per-cell 限额、show_type=160 优先和 fallback 顺序。
- 测试覆盖跨 cell 合计 100 接受、101 拒绝，以及非空但无有效 ID 的 `video_data` 触发 `cell_data` fallback 时也计入 aggregate；旧单 cell / cell 数超限测试保留。
- 精确 SHA `3ca3f241ad34c0bf4e78c6069336a583821f65f3` 的 Go CI [#47522995643](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47522995643) 与 Mobile bindings CI [#47522995585](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47522995585) 查询时均 in_progress；Go 1.26/1.27 与 Android/iOS jobs 均运行中，尚无失败步骤，但绝不可写成通过。此前 `221e7f83...` Go #47522739707 在两个 Go 版本的格式检查失败（仅多余空行，后续步骤 skipped）；格式修复 SHA `3c1f717...` 的 CI 被后续提交取消；`5e87ec3...` 的 Go #47522981183 曾 in_progress、Mobile #47522981223 cancelled。旧 SHA `7c1e3a2...` 的 Go #47521262011 / Mobile #47521262083 completed/success，不覆盖本轮新代码/测试。
- 本轮未提供本地 Go 工具链，未运行本地 gofmt、vet、go test、race、build 或 diff-check；CI 是唯一自动化验证。无真实 upstream、授权媒体/DRM、消费端集成或实机验证；未创建 release/tag。
- 下一步：检查 #47522995643 与 #47522995585 的全部必需 jobs，失败则修复；通过后继续 M2 剩余 catalog parser 的 nested preflight / aggregate fan-out 审计。独立 M2 carry-forward/M3/M4 review、SignRequestV3 独立 oracle、真实 upstream/授权媒体/DRM、低资源测量、M5、根 LICENSE/legal、Android/iOS/TV 实机验收及明确 stable Release 授权仍未关闭。

## 历史接力摘要 — 2026-12-05（M2 recommendation cross-cell aggregate preflight）

- 本轮接手时 main HEAD 为 `61b593e5728901730b73a1117c4128efc757c449`。实现提交：`e631ead78e70cd3225afddbec1bb8c3ea331d26b`（跨 cell preflight）、`5e87ec3ed132f82c9e15edf5face979d8142b8f6`（覆盖 fallback 候选）；测试提交：`221e7f83ddf34daed52641cd61ca160772289a01`、`3ca3f241ad34c0bf4e78c6069336a583821f65f3`。当前 main HEAD / 代码测试 SHA：`3ca3f241ad34c0bf4e78c6069336a583821f65f3`。
- 实际缺陷：`ParseSeriesRecommendationsResponse` 原本仅限制单 cell 100 rows 和总 cell 128；多个 fallback cells 可能逐一展开，最大 128×100 行，而最终只保留一个 cell。新增 `preflightV103SeriesRecommendationRows`，跨所有 cells 累计 `video_data` 和 `cell_data` 两个候选列表，整体限制为现有公开结果上限 100。必须统计两者：当 `video_data` 存在但解析后没有可用 item 时，原解析逻辑仍会 fallback 到 `cell_data`。保留原 per-cell 限额、show_type=160 优先和 fallback 顺序。
- 测试覆盖跨 cell 合计 100 接受、101 拒绝，以及非空但无有效 ID 的 `video_data` 触发 `cell_data` fallback 时也计入 aggregate；旧单 cell / cell 数超限测试保留。
- 精确 SHA `3ca3f241ad34c0bf4e78c6069336a583821f65f3` 的 Go CI [#47522995643](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47522995643) 与 Mobile bindings CI [#47522995585](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47522995585) 查询时均 pending。此前 `221e7f83...` Go #47522739707 在两个 Go 版本的格式检查失败（仅多余空行，后续步骤 skipped）；格式修复 SHA `3c1f717...` 的 CI 被后续提交取消；`5e87ec3...` 的 Go #47522981183 曾 in_progress、Mobile #47522981223 cancelled。不能将这些中间 SHA 视为通过。
- 本轮未提供本地 Go 工具链，未运行本地 gofmt、vet、go test、race、build 或 diff-check；CI 是唯一自动化验证，等待当前精确 SHA。无真实 upstream、授权媒体/DRM、消费端集成或实机验证；未创建 release/tag。
- 下一步：检查 #47522995643 与 #47522995585 的所有必需 jobs，失败则修复；通过后继续 M2 剩余 catalog parser 的 nested preflight / aggregate fan-out 审计。独立 M2 carry-forward/M3/M4 review、SignRequestV3 独立 oracle、真实 upstream/授权媒体/DRM、低资源测量、M5、根 LICENSE/legal、Android/iOS/TV 实机验收及明确 stable Release 授权仍未关闭。

## 历史接力摘要 — 2026-12-05（M2 recommendation cross-cell aggregate preflight）

- 本轮接手时 main HEAD 为 `61b593e5728901730b73a1117c4128efc757c449`。本轮源码实现提交 `e631ead78e70cd3225afddbec1bb8c3ea331d26b`，测试提交 `221e7f83ddf34daed52641cd61ca160772289a01`，格式修复提交及当前代码/测试 SHA 为 `3c1f717574524484eb0e2a56a706708c110b1d7e`。
- 实际发现 `ParseSeriesRecommendationsResponse` 仅限制单 cell 100 rows 和总 cell 128；遍历多个 fallback cells 时，可能依次展开最多 128×100 行，最终却只保留一个 cell。新增 `preflightV103SeriesRecommendationRows`，在 typed recommendation row 展开前累计每个 cell 的有效列表（`video_data`，为空时回退 `cell_data`），总量不得超过现有公开结果上限 100；保留原单 cell 限制及 show_type=160 / fallback 选择顺序。
- 回归测试覆盖跨 cell 合计 100 接受、101 拒绝；旧的单 cell 超限和 cell 数超限测试保留。初次测试提交触发 Go CI #47522739707，两个 Go 版本均在格式检查失败，日志确认唯一差异是新测试函数前多一个空行；未运行 vet/tests/race/build。已在 `3c1f717...` 修复格式。
- 当前精确 SHA `3c1f717574524484eb0e2a56a706708c110b1d7e` 的 Go CI [#47522856586](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47522856586) queued，Mobile bindings CI [#47522856647](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47522856647) pending；不能写成通过。前一 SHA `221e7f83...` 的 Mobile run #47522739733 在被新提交 supersede 时仍 in_progress；实现 SHA `e631ead...` 的两条 Actions 已 cancelled。此前 SHA `7c1e3a2...` 的 Go #47521262011 / Mobile #47521262083 completed/success，但不覆盖本轮新代码/测试。
- 未提供本地 Go 工具链，本轮未运行本地 gofmt、vet、go test、race、build 或 diff-check；自动化验证等待精确 SHA Actions。没有真实 upstream、授权媒体/DRM、消费端集成或实机验证；未创建 release/tag。
- 下一步：检查 #47522856586 与 #47522856647 的全部必需 jobs，失败则修复；通过后继续 M2 剩余 catalog parser 的 nested preflight / aggregate fan-out 审计。独立 M2 carry-forward/M3/M4 review、SignRequestV3 独立 oracle、真实 upstream/授权媒体/DRM、低资源测量、M5、根 LICENSE/legal、Android/iOS/TV 实机验收及明确 stable Release 授权仍未关闭。

## 历史接力摘要 — 2026-12-05（M2 recommendation cross-cell aggregate preflight）

- 本轮接手核实的 main HEAD 为 `61b593e5728901730b73a1117c4128efc757c449`；其后本轮源码实现提交 `e631ead78e70cd3225afddbec1bb8c3ea331d26b`，测试提交 `221e7f83ddf34daed52641cd61ca160772289a01`，当前 main HEAD 与最终代码/测试 SHA 均为 `221e7f83ddf34daed52641cd61ca160772289a01`。与旧代码/测试 SHA `7c1e3a2feda687673004ad41ec1928d7b7588b93` 的 compare 显示仅 README、两个 recommendation 源码/测试文件、HANDOFF、M6、ROADMAP 有变化。
- 实际发现 `ParseSeriesRecommendationsResponse` 只限制单个 cell 最多 100 rows 和总 cell 数最多 128；但它会遍历多个 fallback cells，逐个展开 `video_data`（为空才用 `cell_data`），直到命中 show_type=160 或记录第一个 fallback。此前最多可在一个响应中依次展开 128×100 行，尽管最终结果仅保留一个 cell。新增 `preflightV103SeriesRecommendationRows`，在逐 cell typed item materialization 前累计所有 cell 的有效 row list，整体限制为现有公开结果上限 100；保留原有单 cell 限制、字段选择及 fallback 顺序。
- 原子提交：实现 `e631ead78e70cd3225afddbec1bb8c3ea331d26b`；测试 `221e7f83ddf34daed52641cd61ca160772289a01`。测试覆盖跨 cell 合计 100 正常、101 拒绝；此前 max-cell 与单 cell oversized 测试保留。
- 最终精确 SHA `221e7f83ddf34daed52641cd61ca160772289a01` 的 Go CI [run #47522739707](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47522739707) 和 Mobile bindings CI [run #47522739733](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47522739733) 查询时均 pending；实现 SHA `e631ead78e70cd3225afddbec1bb8c3ea331d26b` 的 Go #47522714633 / Mobile #47522714546 仍 in_progress。不得记为通过。此前 SHA `7c1e3a2...` 的 Go #47521262011 / Mobile #47521262083 completed/success，但不覆盖本轮代码/测试。
- 本轮未运行本地 Go 工具链、gofmt、vet、go test、race、build 或 diff-check；自动化证据等待精确 SHA Actions。没有真实 upstream、授权媒体/DRM、消费端集成或实机验证；未创建 release/tag。
- 下一步：优先检查 #47522739707 与 #47522739733 的全部必需 jobs，若失败则修复；成功后继续 M2 剩余 catalog parser 的嵌套 preflight / aggregate fan-out 审计。独立 M2 carry-forward/M3/M4 review、SignRequestV3 独立 oracle、真实 upstream/授权媒体/DRM、低资源测量、M5、根 LICENSE/legal、Android/iOS/TV 实机验收及明确 stable Release 授权仍未关闭。

## 历史接力摘要 — 2026-12-05（性能证据复核与持续开发）

- 本轮开始时远程 `main` HEAD 为 `bb2dd3b6bb7271e95226502409b96651fe172f24`。与最后代码/测试 SHA `7c1e3a2feda687673004ad41ec1928d7b7588b93` 比较为 12 commits ahead，只有 README、HANDOFF、M6 readiness、ROADMAP 四份 Markdown 改动；无源码、测试、workflow、依赖或生成物变化。本轮状态镜像按 README `63e06c60261e23bc238af62d0b66f4b2b8652fe1` → ROADMAP `802c631dca91ac1829b7b9803b40287b34f1a9a7` → M6 `0cae5c13fe3670f3aeb4c8d0928233d5d102df44` 顺序更新；更新本 HANDOFF 前 main HEAD 为 `0cae5c13fe3670f3aeb4c8d0928233d5d102df44`。本 HANDOFF 是最后一份状态文档写入。
- 当前代码/测试 SHA 仍为 `7c1e3a2feda687673004ad41ec1928d7b7588b93`，本轮没有修改源码或测试。实现内容：将 `ParseSeriesDetailResponse` 的数据解析提取为 `parseSeriesDetailData(codeRaw, videoData, relatedBook)`；batch row 直接传入 `video_data` 和 `video_relate_book` RawMessages，移除每行 synthetic `json.Marshal({code,data})` envelope，同时保留 related Novel。原子实现提交链为 `5627599319c3799b683b6da109013954c6b7584d`、`eb1dd273acb6f5781e400a720d005704d6df8bd8`、`39817a7bb3b8465864719ebc7750073a535a49b3`、最终 `7c1e3a2feda687673004ad41ec1928d7b7588b93`；中间缺陷提交不作为验证点。
- 精确 SHA Go CI [run #47521262011](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47521262011) 已 completed/success：Go 1.27 job `145679101942`、Go 1.26 job `145679102243` 均完成 module/license checks、format、vet、tests、race、build、五样本 benchmark、heap profile 与报告上传；Go 1.27 API baseline success，Go 1.26 API baseline 按 workflow policy skipped。精确 SHA Mobile CI [run #47521262083](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47521262083) completed/success：Android AAR `145678011034`、iOS device+simulator XCFramework `145678011383`、paired artifact verifier `145678515641` 全部 success，含 source SHA、checksum、API snapshot 配对复验。
- 已实际下载并读取当前 Go CI artifacts：Go 1.26 artifact `15933098345`、Go 1.27 artifact `15932883019`；对照前一 benchmark run #47520486030 的 baseline artifacts `15932871486` / `15933295358`（baseline workflow/config SHA `c124ebd99f4d4c794d3186900bb720df5ccf5ecf`）。五次 B/op 平均值：Go 1.26 从 16,357,642 降至 7,980,596（-51.21%），allocs/op 从 458.8 降至 419；Go 1.27 从 16,341,513 降至 7,968,333（-51.24%），allocs/op 从 299 降至 261。两次 runner CPU 型号不同，不比较 ns/op。alloc_space profile 显示此前 synthetic marshal/RawMessage copy 主导的分配路径已消失/显著改变；当前 inuse_space 约 1.5 MiB 是单次 benchmark 后的 retained heap，不是峰值 RSS，也不是 Android 内存结论。B/op 含 benchmark fixture/harness 分配，不可表述为 parser-only allocation。
- 本轮没有本地 Go 工具链，未运行本地 gofmt、vet、go test、race、build、benchmark 或 diff-check；测试证据来自上述精确 SHA GitHub Actions。未进行真实 upstream、授权媒体/DRM、消费端集成或实机验证。
- 下一轮最高优先级：继续 M2 series detail/batch 辅助字段和跨父集合资源边界审计。沿真实调用链核对 secondary_infos、subtitles、right-text、related Novel、episodes 的 decode/materialization 顺序，确认现有限额是否在 typed allocation 前生效、batch 多 row 是否可能放大 aggregate；只有发现可达缺陷才添加 aggregate preflight 与 oversized-malformed/exact-limit fixtures。避免重复增加已有单字段限制。
- 未关闭门禁：独立 M2 carry-forward/M3/M4 review、独立 SignRequestV3 oracle、真实 upstream 与获授权媒体/DRM、低资源设备测量、M5 集成、根 LICENSE/legal、Android/iOS/TV 实机验收及明确 stable Release 授权。不得创建 stable tag/Release。

## 历史接力摘要 — 2026-12-05 20:36 +0800

- 本轮接手时实际 main HEAD 为 `65bfff1db3d8155d75fcd6605f056c67ffb74a2c`，并重新核对最近提交。最后源码/测试基线此前为 `df1071df5e14c3d8ef6cf564228f8146ff97ab88`；其后 16 个提交最初仅涉及 README、HANDOFF、M6、ROADMAP 和 benchmark 文档。随后本轮有意新增 CI workflow 改动，故当前 CI/configuration 代码快照提升为 `7c07e906fc5fbecb5aac6bc55691bc5568f1a433`。从该 SHA 到本 HANDOFF 写入前 main HEAD `ccc67404bad5f0dbf7f9a97e0312d0c507f90783` 的 compare 为 3 commits ahead，只有 README、ROADMAP、M6 三份 Markdown；本 HANDOFF 是状态同步最后写入。
- 本轮实际开发：Go CI 在 Go 1.26.x/1.27.x 两个 matrix job 中新增 `BenchmarkV103SeriesBatchNearResponseLimit` 五次 `-benchmem -count=5` 执行、独立单次 heap profile、`pprof inuse_space/alloc_space` 文本报告，并上传 14 天 Actions artifact。实现提交 `5d3705003d56ba0cd518cbc6172617bdb38c8372`；benchmark 说明文档提交 `382d50c60e75895b44466fe81b484c1f74caff94`。
- 发现 Mobile bindings CI 原本不会因仅修改 `.github/workflows/go.yml` 而触发。本轮将该路径加入 Mobile workflow 的 push/pull_request filters，使 CI workflow 配置变更也同时触发移动绑定验证。提交 `7c07e906fc5fbecb5aac6bc55691bc5568f1a433`。
- 最新精确 SHA `7c07e906fc5fbecb5aac6bc55691bc5568f1a433` 的 Go CI [run #47520210560](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47520210560) 与 Mobile bindings CI [run #47520210643](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47520210643) 均已创建，查询时均 `in_progress`。Go 1.26 job `145674745086`、Go 1.27 job `145674745257` 尚未完成；Go 1.27 API baseline success、Go 1.26 API baseline 按矩阵条件 skipped，其他当前完成步骤 success，但 tests/race/build/benchmark/profile/upload 仍 pending 或运行中。Mobile Android job `145674667150`、iOS job `145674667415` 均运行中，构建、归档校验、provenance 与产物上传尚无最终结论。不得写成通过。
- 前一 SHA `5d3705003d56ba0cd518cbc6172617bdb38c8372` 的 Go CI run #47520154458 也在查询时 in_progress；不把它的结果替代最新 SHA 验证。本轮尚未取得 benchmark 输出、heap profile 或 artifact，因此没有测量结论。
- 本轮未运行本地 Go 工具链、gofmt、vet、go test、race、build、benchmark、pprof 或 diff-check；仅通过 GitHub Actions 配置执行计划，自动化结果待精确 SHA job 完成。
- 下一轮首要任务：检查 #47520210560 / #47520210643 所有 jobs，确认两个 Go 版本都完成五次 benchmark、heap profile、pprof 报告与 artifact 上传；下载并检查 Go 1.26/1.27 artifacts，记录真实 `ns/op`、`B/op`、`allocs/op`、`inuse_space` 和 `alloc_space`，明确不等同峰值 RSS；然后基于数据决定是否存在值得增加 aggregate preflight 的资源放大。随后继续 M2 endpoint/response-shape audit。
- 未关闭门禁：独立 M2 carry-forward/M3/M4 review、独立 SignRequestV3 oracle、真实 upstream/授权媒体/DRM、低资源设备测量、M5、根 LICENSE/legal、Android/iOS/TV 实机验收及明确 stable Release 授权。不得创建 stable tag/Release。

## 历史接力摘要 — 2026-12-05 20:27 +0800

- 本轮开始时远程 `main` HEAD：`d9786afae59cd9b7e7b7567b33aea75c999f50d5`。从最后源码/测试 SHA `df1071df5e14c3d8ef6cf564228f8146ff97ab88` 到该 HEAD 的 compare 为 12 commits ahead，变更文件仅 README、HANDOFF、M6 readiness、ROADMAP 与 benchmark notes Markdown；无源码、测试、workflow、依赖或生成物变化。故最后代码/测试 SHA 仍为 `df1071df5e14c3d8ef6cf564228f8146ff97ab88`，文档 HEAD 与代码/测试 SHA 分开记录。
- 重新核验精确 SHA Actions：Go CI [#47519288267](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47519288267) completed/success；Go 1.26.x job `145671776196`、Go 1.27.x job `145671776401` 均 success，format/vet/tests/race/build 全部 success；Go 1.26 API baseline step 按 workflow 条件 skipped，Go 1.27 baseline success。Mobile bindings CI [#47519288286](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47519288286) completed/success；Android AAR `145671865353`、iOS device+simulator XCFramework `145671865588`、paired artifact checksum/source-SHA/API-snapshot verifier `145672311165` 均 success。
- Benchmark `BenchmarkV103SeriesBatchNearResponseLimit` 已存在，但本轮未执行 Go 1.26/1.27 `-benchmem -count=5`，未采集 `inuse_space` / `alloc_space` profile；本轮未运行本地 Go 工具链、benchmark、profile、vet、go test、race、build 或 diff-check。不得据此推断实际分配量、峰值 RSS 或需要 aggregate preflight。
- 本轮仅完成远程状态核验和 README、ROADMAP、M6、HANDOFF 状态同步；没有源码修复或新增测试。下一轮最高优先级：为 near-8-MiB benchmark 提供可复现的 Go 1.26/1.27 自动执行路径并采集 heap profiles；依据测量结果决定 aggregate preflight 是否必要；继续 M2 endpoint/response-shape audit。
- 未关闭门禁：独立 M2 carry-forward/M3/M4 review、独立 SignRequestV3 oracle、真实 upstream/授权媒体/DRM、低资源设备测量、M5、根 LICENSE/legal、Android/iOS/TV 实机验收及明确 stable Release 授权。不得创建 stable tag/Release。

## 历史接力摘要 — 2026-12-05 20:07 +0800

## 历史接力摘要 — 2026-12-05 20:00 +0800

- 本轮接手核实远程 `main` HEAD：`87dc595d15b75a16ac235214c837bf4b85b9eadb`（文档-only，`docs: finalize verified aggregate parser handoff`）；最后源码/测试 SHA 仍为 `286e0aa5a18767f87c7806c92194c0518c1f9f74`。本轮没有源码、测试、workflow、依赖或生成物改动。
- 对代码/测试 SHA `286e0aa5a18767f87c7806c92194c0518c1f9f74` 重新按精确 SHA 查询 Actions：Go CI run [#47516910020](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47516910020) completed/success；Go 1.27.x job `145664450059` 全部步骤 success，Go 1.26.x job `145664450190` 全部必需步骤 success，API baseline 步骤按 workflow policy skipped。Mobile bindings CI run [#47516910045](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47516910045) completed/success；Android AAR `145664450541`、iOS device+simulator XCFramework `145664450738`、paired artifact re-verification `145664901506` 均 completed/success。复验覆盖产物 checksum、source SHA 与匹配 API snapshots。该验证只适用于上述代码/测试 SHA，不适用于当前文档 HEAD。
- 本轮继续审计 M2 辅助解析器：Discover recursive cell parser 已有全树 aggregate entry/media 预算 `maxV103DiscoverAggregateEntries=512`，递归深度上限 12；series-seasons parser 对匹配 cell 的跨 cell seasons 累计限制 100；album parser 对 seasons 限制 100；series detail 的 episodes、subtitles、secondary_infos 分别有集合上限，right-text 有长度/控制字符校验。Series recommendations parser 对 cell 和每个 row 集合有上限，且仅保留首个 fallback 或目标 cell，未确认同等的跨父集合物化缺陷。本轮是开发者源码审计，不是独立审核；未发现可据此安全修复的新确定性缺陷，因此未制造代码改动。
- 本轮未运行本地 Go 工具链、gofmt、vet、go test、race、build 或 diff-check；测试证据来自上述精确 SHA GitHub Actions。没有真实 upstream、获授权媒体/DRM、低资源设备或 Android/iOS/TV 实机验证。
- 下一轮最高优先级：审计 `ParseSeriesBatchResponse` 与其复用的 series-detail 解析路径的跨 ID episode/secondary metadata 总量预算；先结合 batch ID 上限、单详情各字段上限及客户端响应体上限判定是否存在实际可达的资源放大，再决定是否增加 aggregate preflight 与 exact-limit/overflow fixtures。避免仅因“有多个父对象”就机械添加重复限制。
- 未关闭门禁：独立 M2 carry-forward/M3/M4 review、独立 SignRequestV3 oracle、真实 upstream 与获授权媒体/DRM、低资源测量、M5 集成、根 LICENSE/legal 决策、Android/iOS/TV 实机验收和明确 stable Release 授权。不得创建 stable tag/Release。

## 历史接力摘要（本次审计快照前的状态记录）

## 历史接力摘要 — 2026-12-05 19:58 +0800

- 本轮状态镜像提交顺序：README `6639027442faebd9828b4491d0adf3eee5793cd3` → ROADMAP `ee3662de1b6590d8f1b0f2a470d28d1d59313543` → M6 `240e1f9816d0112e614d11f3abc29cb6983dc42e`；更新本 HANDOFF 前远程 `main` HEAD 为 `240e1f9816d0112e614d11f3abc29cb6983dc42e`。当前最后代码/测试 SHA 为 `286e0aa5a18767f87c7806c92194c0518c1f9f74`。
- M2 short-rank parser 资源边界修复：所有 selector 的 board rows 聚合不超过 `maxShortRankSelectors`，所有 actor 的 subtitle rows 聚合不超过 `maxShortRankItems`；仍保留每个父集合自身的原有上限与顶层 items 上限。修复了多个父对象各自未超限、但累计子集合过量的 fan-out。原子提交：实现 `a7be9da2c8a89ed9f641d0377d00509466ad0c78`；聚合超限测试/当前代码测试 SHA `286e0aa5a18767f87c7806c92194c0518c1f9f74`。
- 精确 SHA Go CI [run #47516910020](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47516910020) **completed/success**：Go 1.26.x job `145664450190`、Go 1.27.x job `145664450059` 均通过 dependency verification、format、vet、tests、race tests、build；Go 1.26 API baseline 按 workflow policy skipped。
- 精确 SHA Mobile bindings CI [run #47516910045](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47516910045) **completed/success**：Android AAR job `145664450541`、iOS device+simulator XCFramework job `145664450738`、paired artifact re-verification job `145664901506` 均 completed/success。产物 provenance、checksum、source SHA 与匹配 API snapshots 复验通过。Android artifact SHA-256 `4a75a86bf7bc2ce151a5986336783821291c2c629ac4eb24e12fa73c8a6e004a`；iOS artifact SHA-256 `02c542740dd0e9bec8ad461e3b3b9120b7397935eb1192b228eb3b5d2870d91c`。
- 本轮未运行本地 Go 工具链、gofmt、vet、go test、race、build 或 diff-check；上述自动化验证均来自精确 SHA Actions。没有进行真实 upstream、获授权媒体/DRM、低资源设备测量或 Android/iOS/TV 实机验证。
- 下一轮最高优先级：继续审计其他 M2 auxiliary parser 的跨父集合聚合 fan-out 与 RawMessage 物化成本；只在找到明确缺陷后按源码证据补充聚合预算及 oversized-malformed/exact-limit fixtures。
- 未关闭门禁：独立 M2 carry-forward/M3/M4 review、独立 SignRequestV3 oracle、真实 upstream 与获授权媒体/DRM、低资源测量、M5 集成、根 LICENSE/legal 决策、Android/iOS/TV 实机验收和明确 stable Release 授权。不得创建 stable tag/Release。

## 历史接力摘要（已由下方当前摘要取代，2026-12-05 17:5x）

- 本次最终 HANDOFF 更新前远程 `main` HEAD：`bcd8fb49b002976a247e2b1144d734b4b89d7a94`（README、ROADMAP、M6 与前一版 HANDOFF 状态同步之后）；最新代码/测试 SHA：`f873d2ad4a03fa719048cf6b16c5ae72b967d1f6`。本 HANDOFF 为本轮最后一次状态文档写入。
- 完成 M2 `ParseHotSearchResponse` RawMessage preflight：typed decode 前限制外层 data、Lynx inline/string array、cell `video_data` / `video_topic` / `cell_data`、nested board rows/topics 与 `secondary_info_list`；board nesting 明确最多一层。新增 oversized-malformed 四类集合用例和 exact-limit video rows 接受用例，公共模型与正常输出映射保持不变。
- 原子提交链：实现 `a9937860f02ed1135883db5efa66efb079eb1ee5`；嵌套深度上限 `cf0ec69368c5bbdf907a60aa867716744316290a`；测试 `0305e482d1eccca4b4c541fa6af6108cfe08742e`；格式修正 `1a584d30413871caf18c1ed8ab8598fb97e302eb`、`2ca3bafbb19dbed52c8e4124e27bf6c983550e5a`、`7816c0ffcf6960f3fa9b568564bc3d4b8f0c47cd`、`1e4f0efdbae17143d27a4670b39e6feb76cdec1d`、`f873d2ad4a03fa719048cf6b16c5ae72b967d1f6`。
- 最新精确 SHA Go CI [#47506899417](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47506899417)：Go 1.26.x / 1.27.x 两个 jobs 均 completed/success，formatting、vet、tests、race、build 全部 success。Mobile bindings CI [#47506899411](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47506899411)：Android AAR 与 iOS device+simulator XCFramework 的 bind、archive verification、provenance/checksum、upload 均 completed/success；paired uploaded-artifact re-verification 也 completed/success。Go 双版本与 Mobile 双平台/paired verifier 对该 SHA 全部闭环；不代表真实上游、授权媒体/DRM 或实机验收。
- 失败记录：#47506639566（SHA `0305e482...`）、#47506708173（SHA `2ca3baf...`）、#47506764322（SHA `1e4f0efd...`）均在 gofmt 阶段失败；实际日志定位到测试/helper 格式问题，最终在 `f873d2a...` 修正。失败 SHA 的 vet/tests/race/build 均 skipped，不计通过。
- 前一代码/测试 SHA `ae37320b91cc5d7af28d89e62f4625e7fab405e7` 的 Go CI #47506055451 与 Mobile CI #47506055427 曾双端 success，但不覆盖本轮热搜改动。本轮未运行本地 Go 工具链。
- 下一轮最高优先级：以代码/测试 SHA `f873d2a...` 为基线，继续 M2 auxiliary parser 聚合预算审计，重点检查跨 outer Lynx cell、board、rows/topics 的总量预算与早停边界；新增可复现 oversized-malformed / exact-limit fixtures，再执行精确 SHA Go/Mobile CI。当前 Go 双版本及 Mobile 双平台/paired verifier 已全部通过。
- 未关闭门禁：独立 M2 carry-forward/M3/M4 review、独立 SignRequestV3 oracle、真实上游与获授权媒体/DRM、低资源测量、M5、根 LICENSE/legal、Android/iOS/TV 实机验收及 stable release 授权；不得创建 stable tag/Release。

## 历史接力摘要（2026-12-05 17:39 +0800）

- 本轮重新核实远程 `main` 最新提交仍为文档-only `71cf18db33e5777c8e61140229af7e254deb3264`（`docs: record short-rank parser audit handoff`）；最后代码/测试 SHA 仍为 `6fe97f01ceb533a1448b1865b8a2294917d147dd`。最近提交列表中该 HEAD 之后没有新提交；本轮没有源码/测试写入。
- 对代码/测试 SHA `6fe97f0...` 重新逐 job 核验精确 Actions：
  - Go CI [run #47504523146](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47504523146)：Go 1.26.x job #145625718007、Go 1.27.x job #145625718257 均 completed/success。两版本 module verify、format、vet、tests、race、build 均 success；Go 1.26 API baseline step skipped（workflow policy），Go 1.27 baseline success。
  - Mobile bindings CI [run #47504523114](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47504523114)：Android AAR job #145626327674、iOS device+simulator XCFramework job #145626327379、paired uploaded-artifact re-verification job #145626765186 均 completed/success。AAR/XCFramework 构建、NOTICE、归档验证、provenance/checksums 与双端上传产物 SHA/API snapshot 配对复验均 success。
  - 以上是 CI 对 `6fe97f0...` 的证据；不代表真实上游、授权媒体/DRM 或实机验收。
- 复核本轮工作边界：HANDOFF 指出的短榜与热搜 parser typed-slice 过早展开问题仍是下一项明确源码审计目标；当前未能通过 GitHub code-search connector 返回相关源码结果，因此没有在缺少完整调用路径证据时盲改代码，也没有声称修复。上一轮记录的资源边界候选仍未解决。
- 本轮未运行本地 Go 工具链；未执行 gofmt、vet、go test、race、build 或 diff-check。无新代码/测试 SHA、无新 CI。
- 下一轮最高优先级：定位并读取 `ParseShortRankResponse` / `ParseHotSearchResponse` 实际定义与调用链；对 selector 子项、cell_data、video_data、ugc_user_data、actor subtitle rows，以及热搜 video_data/video_topic/secondary_info_list，逐项确认 decode 前的数组预检与聚合预算。先为短榜建立 RawMessage preflight 和 oversized-malformed/exact-limit fixtures，再运行完整 Go 与 Mobile CI；随后处理热搜同类路径。不得仅凭本 HANDOFF 中的候选描述直接改代码。
- 未关闭门禁：独立 M2 carry-forward/M3/M4 review、独立 SignRequestV3 oracle、真实上游与获授权媒体/DRM、低资源测量、M5、根 LICENSE/legal、Android/iOS/TV 实机验收及 stable release 授权；不得创建 stable tag/Release。


- 本轮接手核验：远程 `main` HEAD 为 `8d9f0f0d54a9e6d879315669f19d83354bbdcb5c`（`docs: record verified search cue CI handoff`）；最后代码/测试 SHA 仍为 `6fe97f01ceb533a1448b1865b8a2294917d147dd`。HEAD 相对该代码/测试 SHA 的后续提交仅为状态文档同步；未把文档提交误记为新代码验证。
- 精确 SHA `6fe97f0...` 的 Go CI [#47504523146](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47504523146) completed/success：Go 1.26.x、Go 1.27.x jobs 均成功；Go 1.26 API baseline step 按 workflow policy skipped。Mobile bindings CI [#47504523114](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47504523114) completed/success：Android AAR（armv7/arm64）、iOS device+simulator XCFramework、上传产物复验 job 均成功。该证据只覆盖 `6fe97f0...`。
- 本轮对短榜与热搜 parser 做了代码路径审查，发现 `ParseShortRankResponse` 的 selector `sub_cell_selector.outer_row.items`、`cell_view.cell_data`、每个 cell 的 `video_data` / `ugc_user_data`、actor `sub_title_list` 仍以 typed slices 在 JSON decode 阶段展开，之后才检查部分外层计数；`ParseHotSearchResponse` 的 `video_data`、`video_topic`、`secondary_info_list` 也存在 typed-slice 先展开、后限量的路径。属于明确的资源边界审查候选，尚未修改或声称已修复。
- 本轮未运行本地 Go 工具链；未执行 gofmt、vet、go test、race、build 或 diff-check。没有新的代码/测试 SHA，也没有本轮新 CI。
- 下一轮最高优先级：先为短榜 parser 建立 RawMessage preflight（selector 子项、cell_data、video_data、ugc_user_data、actor subtitle rows），复用既有 `maxShortRankSelectors` / `maxShortRankItems` 预算并明确子项预算；新增超限 malformed-first-row 与 exact-limit fixture，再核验 Go 1.26/1.27 和 Mobile 双平台 CI。随后处理热搜 parser 相同模式。
- 未关闭门禁：独立 M2 carry-forward/M3/M4 review、独立 SignRequestV3 oracle、真实上游与获授权媒体/DRM、低资源测量、M5、根 LICENSE/legal、Android/iOS/TV 实机验收及 stable release 授权；不得创建 stable tag/Release。

## 历史接力摘要（2026-12-05 17:32 +0800）

- 本轮状态文档写入前远程 `main` HEAD：`b09d3c4fd16b91a23b0086dd6f67050be42278ad`；状态镜像按 README `1f6d94074ebdb0b2a10ac4d7a679ac375ade916e` → ROADMAP `c2e814e296de39a44327825496e34974e9e2e34e` → M6 `0d02c649c16453193a894f27626340da61b32b28` 顺序更新。本 HANDOFF 为最后一次状态文档写入。
- 当前最后代码/测试 SHA：`6fe97f01ceb533a1448b1865b8a2294917d147dd`。M2 auxiliary Search Cues parser 将 `data_v1` 保留为 `json.RawMessage`，先使用共享 `v103RequireJSONArrayLimit` 检查既有 20 项上限，再解码 typed rows；保持既有输出语义。实现提交 `d09e1149e6c3de191cd3f97e19b7323406c0ab9a`，测试及修正链最终落在 `6fe97f01ceb533a1448b1865b8a2294917d147dd`。
- 回归测试覆盖超限且首个 object 的 `text` 类型错误时先返回 item-limit 错误，以及恰好 20 个 object rows 接受。中间失败记录：`99f7bb3...`、`5188ec...` 因 gofmt 失败；`1d79803...` 的 exact-limit fixture 错误使用 `[]string`，导致 Go 1.26/1.27 `go test ./...` 失败；已按实际 CI 证据修正。上述失败 SHA 不计为通过。
- 精确 SHA Go CI [#47504523146](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47504523146) completed/success：Go 1.26.x 与 1.27.x 的 module verify、format、vet、tests、race、build 均成功；Go 1.26 API baseline 按 workflow policy skipped，Go 1.27 passed。
- 精确 SHA Mobile bindings CI [#47504523114](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47504523114) completed/success：Android AAR (armv7/arm64)、iOS device+simulator XCFramework、NOTICE embedding、archive verification、provenance/checksums、paired uploaded-artifact re-verification 全部成功。以上产物验证只覆盖代码/测试 SHA `6fe97f0...`。
- 本轮进一步检查 category/release-calendar、person profile/works、ranking、recommendations、seasons、short-filter 与 discover parser 的数组预检路径；在已检查路径中未发现另一个确定的 typed-slice-before-limit 缺陷。该结论属于开发者自查，不等同独立审核。未运行本地 Go 工具链。
- 下一轮最高优先级：继续审计 M2 response-shape / endpoint parity 与 nested search fan-out 的总量预算；只有确认具体缺陷后才改动并添加 oversized-malformed / exact-limit fixtures。独立 M2 carry-forward/M3/M4 review 与 SignRequestV3 oracle 继续作为独立门禁。
- 未关闭门禁：独立 M2 carry-forward/M3/M4 review、独立 SignRequestV3 oracle、真实上游与获授权媒体/DRM、低资源测量、M5、根 LICENSE/legal、Android/iOS/TV 实机验收和 stable release 授权。不得创建 stable tag/Release。


## 历史接力摘要（2026-12-05 17:32 +0800）

- HANDOFF 写入前远程 main HEAD：`76cc8b36df299e6637a94a2de1047c2f815d0a25`（README → ROADMAP → M6 镜像提交后）；最后代码/测试 SHA：`f7cbdcbef8db9a5d8c8c8529bea379ce4e52a460`。本次 HANDOFF 为最后状态文档写入。
- 修复 M2 release-calendar `categories` / `rec_tags` 的 typed-slice 过早展开：改为 RawMessage 先按既有 20 项限制预检，再解码。实现提交 `dc1a80b8feca0f2493929fe7e6ff6245d0b104a2`；测试提交 `569a6bf1d910c00511277555251f94d73ada5420`；gofmt 修正提交 `ea375e3139c548dd5fc30ac58457c7ffa4a41313`、`f7cbdcbef8db9a5d8c8c8529bea379ce4e52a460`。
- 测试新增 oversized malformed categories/rec_tags 拒绝和 exact-limit 接受。Go CI #47503303364（`569a6bf...`）先因测试文件格式失败；#47503412438（`a40efd0...`）仍因源码 struct field alignment 与测试额外空行失败，已按实际日志修正。两次失败 SHA 的 vet/tests/race/build 均 skipped，不代表功能测试失败，也不代表通过。
- 最新 SHA `f7cbdcb...` 的 Actions 刚触发，精确 Go/Mobile 运行仍待最终结果；尚无本 SHA 的 job 结论或 Android AAR/iOS XCFramework/paired verifier 结果。不得宣称 CI 通过。
- 本轮未本地执行 gofmt/vet/test/race/build/diff-check。状态镜像提交：README `9581546626f9070feaea97824e3fe59932a37ed4` → ROADMAP `e0df627e36d6fc203cdb913c5fe1111734ea335b` → M6 `76cc8b36df299e6637a94a2de1047c2f815d0a25`；本 HANDOFF 最后写入。
- 下一轮首要任务：按精确 SHA `f7cbdcb...` 检查 Go 1.26/1.27、Android AAR、iOS XCFramework 和 paired verifier 全部 job；失败读日志修复。随后继续其余 auxiliary parser 的 RawMessage preflight 审计。
- 未关闭门禁：独立 M2 carry-forward/M3/M4 review、SignRequestV3 独立 oracle、真实上游与获授权媒体/DRM、低资源测量、M5、根 LICENSE/legal、Android/iOS/TV 实机验收与 stable release 授权。不得创建 stable tag/Release。

## 历史接力摘要（2026-12-05 17:29 +0800）

- 本轮 HANDOFF 写入前远程 `main` HEAD：`f4bc0d3dacbbf30b908e854253d821acf611b338`（README → ROADMAP → M6 镜像提交之后）；最后代码/测试 SHA：`a40efd0ac7f9e5d962bbe4ef55b84442f6dd2d89`。本 HANDOFF 为最后一次状态文档写入。
- M2 release-calendar parser 资源边界修复：`ParseNewReleasesResponse` 的每项 `categories` / `rec_tags` 由 typed slices 改为 `json.RawMessage`，先分别按 20 项上限 preflight，再 typed decode。实现提交 `dc1a80b8feca0f2493929fe7e6ff6245d0b104a2`；测试提交 `569a6bf1d910c00511277555251f94d73ada5420`；CI fmt 修正提交/最终代码测试 SHA `a40efd0ac7f9e5d962bbe4ef55b84442f6dd2d89`。
- 新增超限且元素类型错误的拒绝测试，以及 categories/rec_tags 精确上限接受测试。Go CI #47503303364 在 `569a6bf...` 上因 compact test statements 未 gofmt 而失败；日志已确认纯格式问题，已在 `a40efd0...` 修正。该失败 SHA 的 vet/tests/race/build 均 skipped，不能视为逻辑测试失败或通过。
- 精确最终 SHA Actions：Go CI [#47503412438](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47503412438) 查询时 queued；Mobile CI [#47503412434](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47503412434) pending；无最终 job 结论、AAR/XCFramework/paired verifier 结果。不得宣称通过。
- 本轮未本地运行 gofmt、vet、go test、race、build 或完整 diff-check。上一代码/测试 SHA `7e644d9...` 的 Go/Mobile CI 与双平台产物 verifier 成功，但不覆盖本轮改动。
- 状态镜像提交顺序：README `f2da40f292910fb3ad2ace6ec7333108a4d03918` → ROADMAP `efce131399f6fbc1392437d019edf2c15eae7f49` → M6 `f4bc0d3dacbbf30b908e854253d821acf611b338`；本 HANDOFF 为最后状态写入。
- 下一轮最高优先级：检查 `a40efd0...` 的 Go 1.26/1.27、Android AAR、iOS XCFramework、paired verifier 所有 job；如失败读取日志修复并重跑。CI 闭环后继续剩余 auxiliary parser 的嵌套集合预检。
- 未关闭门禁：独立 M2 carry-forward/M3/M4 review、可追溯 SignRequestV3 独立 oracle、真实上游与获授权媒体/DRM、低资源测量、M5、根 LICENSE/legal、Android/iOS/TV 实机验收和 stable release 授权。不得创建 stable tag/Release。

## 历史接力摘要（2026-12-05 17:25 +0800）

- 本轮 HANDOFF 写入前远程 `main` HEAD：`7b90d622b44a07cf504d3dec22b1b74a28c59bc7`（README → ROADMAP → M6 状态镜像提交之后）；最后代码/测试 SHA：`569a6bf1d910c00511277555251f94d73ada5420`。本 HANDOFF 为最后一次状态文档写入。
- 继续 M2 parser “先限量再展开”审计，修复 `ParseNewReleasesResponse` 对 release-calendar 每项 `categories` 与 `rec_tags` 的 typed-slice 过早解码：两字段改为 `json.RawMessage`，先用既有上限（20）检查数组长度，再解码为类型化集合。公共模型与上限未改变。
- 实现原子提交：`dc1a80b8feca0f2493929fe7e6ff6245d0b104a2`；测试原子提交/最后代码测试 SHA：`569a6bf1d910c00511277555251f94d73ada5420`。新增超限且元素类型错误的 categories/rec_tags 用例，验证先拒绝超限而非落入 typed decode；新增两个集合恰好达到上限的接受用例。
- 精确 SHA Actions：Go CI [#47503303364](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47503303364) 查询时 `in_progress`；Mobile bindings CI [#47503303337](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47503303337) 查询时 `pending`。尚无必需 job 最终结论或 Android AAR/iOS XCFramework/paired artifact verifier 结果，不能宣称通过。前一代码测试 SHA `7e644d9415c7c1a7fddd607771302644dc5872ac` 的 Go CI #47503010608、Mobile CI #47503010618 均 completed/success；Go 1.26/1.27、Android AAR、iOS XCFramework、paired verifier 全部成功，但不覆盖本轮新代码。
- 本轮未执行本地 gofmt、go vet、go test、race、build 或完整 diff-check；这些必须以本轮精确 SHA Actions 最终结果为准。
- 状态镜像提交顺序：README `21e590f0d07d62b15f6e0aa8b80ccc321c9f6137` → ROADMAP `b99d44de1930afc96d1d134d261d2a0225dad833` → M6 `7b90d622b44a07cf504d3dec22b1b74a28c59bc7`；本 HANDOFF 是最后状态写入。
- 下一轮最高优先级：检查 SHA `569a6bf...` 的 Go 1.26/1.27 与 Mobile 全部 job；如失败读取日志修复并重新验证。CI 闭环后继续审计剩余 auxiliary parser 的嵌套集合预检。
- 未关闭门禁：独立 M2 carry-forward/M3/M4 review、可追溯 SignRequestV3 同协议独立 oracle、真实上游与获授权媒体/DRM、低资源测量、M5 集成、根 LICENSE/legal 决策、Android/iOS/TV 实机验收及 stable release 授权。不得创建 stable tag/Release。

## 历史接力摘要（2026-12-05 17:18 +0800）

- 本轮 HANDOFF 写入前远程 `main` HEAD：`beb69df180eef3798e58a94d8c4ddb99fc9e786d`（README → ROADMAP → M6 状态镜像提交之后）；当前最后代码/测试 SHA：`7e644d9415c7c1a7fddd607771302644dc5872ac`。本 HANDOFF 是最后一次状态文档写入。
- 本轮继续 M2 parser “先限量再展开”审计，修复 category parser 三类资源边界缺陷：
  - `ParseCategoryFrontResponse` 的 `tab_type_list`、`tab_name_list` 改为 `json.RawMessage`，先检查 `maxCatalogCategoryTabs`，再解码 typed slices；
  - `ParseCategoryLandingResponse` 的 `book_info` 改为 `json.RawMessage`，先检查 `maxCatalogCategoryItems`，再解码 typed book rows；
  - 每个受支持 category filter 的 options 在 typed slice decode 前检查 `maxCatalogCategoryFilterOptions`。
  - 公共数据模型、既有上限与正常解析语义未改变。
- 新增 `TestV103CategoryParsersPreflightCollectionLimits`：使用超限且元素类型不匹配的 tabs/names/books/options，验证 preflight 在 typed decode 前拒绝；新增 `TestV103CategoryParsersAcceptExactCollectionLimits` 覆盖 tabs、books、filter options exact-limit 接受。
- 原子提交链：运行时代码实现 `d865ed73ff4b69ac7770868f8825a9f78c5f8c83`；测试 `d4a4fdc300f6730aa21d408319eaa07e996520c0`；source formatting `bea078c74fb3c99403c61199d54250639ee70392`、`3001f92d83ff3d23bfd6736df3e513ad83dfaf69`；测试 formatting `32d38d5146c9df4796b077c26fe5f78b8e982f14`、`ffc1d9664cccfcec0e094c3eaa46484cb1cd89ec`、`b2e83937c1c5862e3bd9672e063ff341d72bba04`、`0a689495663ae331dcbc4d9a84056482f529a2bc`；修正测试 fixture 的 unsupported filter key，最终代码/测试 SHA `7e644d9415c7c1a7fddd607771302644dc5872ac`。
- 精确 SHA CI 当前真实状态：
  - Go CI [run #47503010608](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47503010608)：查询时 `in_progress`。Go 1.26 与 Go 1.27 jobs 已完成 module verify、format，正在 vet；tests/race/build 尚待执行。
  - Mobile bindings CI [run #47503010618](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47503010618)：查询时 `pending`，job 尚未返回。
  - 前一 SHA `0a689495...` 的 Go CI #47502927115 已到达 tests，但两条 Go 版本都因新增测试误用不受支持的 filter key `category_dim_theme` 而失败；读取日志确认并将 fixture 改为真实支持的 `book_status`。该失败是测试输入错误，不是 parser 运行时逻辑的失败结论。该 SHA 的 Mobile run #47502927146 未形成最终产物复验。
  - 更早 Go CI #47502786737（`d4a4fdc...`）、#47502843319（`ffc1d966...`）、#47502885460（`b2e8393...`）仅在 `make fmt-check` 失败，均已按日志修复；对应 Mobile runs 后续 push 后 cancelled。所有失败和取消均不计入最终通过。
- 本轮未本地运行 repository Go tests、vet、race、build 或完整 diff-check。最终 SHA 的 Go/Mobile workflow 尚未完成，不得宣称测试或双平台产物验证通过。
- 状态镜像提交顺序：README `15865c8256f7a5e426f3a404c91e3cc11499312b` → ROADMAP `d4518539c2e928cea91567509efe654a2842dce9` → M6 `beb69df180eef3798e58a94d8c4ddb99fc9e786d`；HANDOFF 本次最后写入。文档-only commits 不改变代码/测试 SHA `7e644d9415c7c1a7fddd607771302644dc5872ac`。
- 下一轮最高优先级：核验精确 SHA `7e644d9415c7c1a7fddd607771302644dc5872ac` 的 Go 1.26/1.27、Android AAR、iOS XCFramework 和 paired artifact verifier 全部 job；失败按日志修复。随后继续 M2 auxiliary parser 审计，下一项明确目标是 release-calendar 的 per-item `categories` / `rec_tags`，它们目前仍在 typed decode 后才检查长度。
- 未关闭门禁：独立 M2 carry-forward/M3/M4 review、可追溯的 SignRequestV3 同协议独立 oracle、真实上游与获授权媒体/DRM、低资源测量、M5 集成、根 LICENSE/legal 决策、Android/iOS/TV 实机验收和 stable release 授权。不得创建 stable tag/Release。

## 历史接力摘要（2026-12-05 16:5x +0800）

- 本轮 HANDOFF 写入前远程 `main` HEAD：`76f8e621051a7ec1074322265e29f809768b62e4`（README、ROADMAP、M6 同步之后）；最后代码/测试 SHA：`fd6e708bc3528601870cc23b924561c5dd514173`。本 HANDOFF 是最后状态文档写入。
- M2 短筛选 parser 修复：`ParseShortFilterResponse` 对 `video_data` 在 typed slice 解码前执行 `v103RequireJSONArrayLimit`。实现提交 `73374d95bcef36953963b9efb699019207910511`；测试提交 `600b26b06b32d8c1a8bdebdda20253024bd9633f`；格式修正/最终代码测试 SHA `fd6e708bc3528601870cc23b924561c5dd514173`。新增超限拒绝与 exact-limit 接受测试。
- CI 真实结果：中间测试 SHA `600b26b...` Go CI #47501434916 completed/failure；两个 Go 版本均在 `make fmt-check` 失败，日志仅指出测试文件多一个空行，vet/tests/race/build 因前置格式失败 skipped。已在 `fd6e708...` 修复该格式问题。最终 SHA Go CI #47501540300 查询时 in_progress，Mobile bindings CI #47501540310 pending；尚无最终结论或 Android AAR/iOS XCFramework/paired verifier 结果。前一 SHA `860ac987...` 两套 CI success 不覆盖本轮改动。
- 本地 Go 工具链不可用；未本地执行 gofmt、vet、go test、race、build 或 diff check。
- 状态镜像提交顺序：README `89b8cd6b44e476a1606bb40f03124927efce4ab3` → ROADMAP `e5fc6cc41305de523740d0ac07924b524ce79a37` → M6 `76f8e621051a7ec1074322265e29f809768b62e4`；本 HANDOFF 为最后写入。
- 下一轮最高优先级：检查 `fd6e708...` 精确 SHA 的 Go 1.26/1.27、Android AAR、iOS XCFramework、paired artifact verifier 所有 job；失败则读取日志修复并重新跑 CI。随后继续 category/detail 等剩余嵌套集合 parser 的 preflight 与 exact-limit 测试。
- 未关闭门禁：独立 M2 carry-forward/M3/M4 review、SignRequestV3 同协议独立 oracle、真实上游及获授权媒体/DRM、低资源测量、M5 集成、根 LICENSE/legal、Android/iOS/TV 实机验收及 stable release 授权。不得创建 stable tag/Release。

## 历史接力摘要（2026-12-05 16:5x +0800）

- 本轮状态文档写入前远程 `main` HEAD：`30aa108e4e2fb95b81cb0679f7b80cee6ee9b1d3`（README、ROADMAP、M6 顺序同步之后）；最后代码/测试 SHA：`600b26b06b32d8c1a8bdebdda20253024bd9633f`。本 HANDOFF 将作为本轮最后一次状态文档写入；其提交后 main HEAD 再前进一个文档提交。
- 修复 M2 短筛选 parser 的“先展开后限量”缺陷：`ParseShortFilterResponse` 对 `video_data` 先调用 `v103RequireJSONArrayLimit(..., maxCatalogShortFilterItems, ...)`，再解码 typed item slice；移除了分配后才检查长度的旧逻辑。实现提交：`73374d95bcef36953963b9efb699019207910511`。
- 测试提交/最终代码测试 SHA：`600b26b06b32d8c1a8bdebdda20253024bd9633f`。新增 oversized content array 拒绝与恰好达到配置上限的接受测试。
- 精确 CI：实现 SHA `73374d9...` 的 Go CI #47501421359、Mobile bindings CI #47501421475 查询时 in_progress；最终测试 SHA `600b26b...` 的 Go CI #47501434916、Mobile bindings CI #47501434918 查询时 pending。均不能记为通过；当前尚无该 SHA 的 job 结论或 AAR/XCFramework/paired verifier 结果。前一代码/测试 SHA `860ac987aaadfebc41155c68190a8ab5bf1d0432` 的 Go CI #47501108983、Mobile CI #47501108950 completed/success，但不覆盖本轮新变更。
- 本地 Go 工具链不可用；本轮未本地执行 gofmt、go vet、go test、race、build 或 diff check。不得把 CI 排队/运行中写成测试通过。
- 状态镜像提交顺序：README `d35b65c6c5ff5a8d8a22646adf1016fe48ba8ab0` → ROADMAP `b7a7c6974e48b368c88f3761969a7e9d4789074f` → M6 `30aa108e4e2fb95b81cb0679f7b80cee6ee9b1d3`；本 HANDOFF 是最后状态写入。
- 下一轮最高优先级：核查 `600b26b...` 的 Go 1.26/1.27、Android AAR、iOS XCFramework、paired artifact verifier 逐 job 结果；如失败按日志修复并重跑。随后继续剩余嵌套响应 parser 的预检审计，优先 category filter 与 detail 附属集合，并补超限/精确上限测试。
- 未关闭门禁：独立 M2 carry-forward/M3/M4 review、SignRequestV3 同协议独立 oracle、真实上游及获授权媒体/DRM、低资源测量、M5 集成、根 LICENSE/legal、Android/iOS/TV 实机验收及 stable release 授权。不得创建 stable tag/Release。

## 历史接力摘要（2026-12-05 16:54 +0800）

- 本轮 HANDOFF 写入前远程 `main` HEAD：`cd21e848f391217cb89efce8d4b37c048e2be889`（README、ROADMAP、M6 状态镜像提交之后）；最后代码/测试 SHA：`860ac987aaadfebc41155c68190a8ab5bf1d0432`。HANDOFF 本次提交之后的 main HEAD 将再前进一个文档提交，代码/测试 SHA 不变。
- 本轮完成 M2 Search parser 的“先限量再 typed decode”修复：`search_tabs`、每个 tab 的 `data` rows、嵌套 `video_detail_list` cards 均在 RawMessage 阶段经 `v103RequireJSONArrayLimit` 检查 `maxCatalogAuxiliaryItems`，再解码为 typed slices。既有 `video_data` 对象/数组与 fallback `video_list` 上限保持不变。
- 实现提交：`f5bdd469ed4a3dd8e6142652e3aa9c5d0e8f2d8b`；测试提交：`6a0c23aa0cb5c1e5c4dfff03888a494a7e5a001f`；格式修正提交、最终代码/测试 SHA：`860ac987aaadfebc41155c68190a8ab5bf1d0432`。测试覆盖超限 search tabs、rows、nested cards，及 tabs/rows 恰好达到配置上限的接受路径；原有 oversized video_data 用例仍保留。
- 真实 CI 记录：SHA `6a0c23a...` 的 Go CI #47501018060 在 Go 1.26/1.27 的 `make fmt-check` 均失败，日志指出 `catalog_v103_test.go` 多一个空行及 map literal 对齐不符；vet/tests/race/build 因前置格式步骤失败而 skipped。已在 `860ac98...` 修正。SHA `860ac98...` 的 Go CI #47501108983 与 Mobile bindings CI #47501108950 查询时均 in_progress；尚无任何最终结论或当前 SHA 的产物 verifier 结果。更早 SHA `f5bdd46...` 的 workflow 因后续 push 被取消，不能计为验证。
- 前一完整 Go + Mobile CI success 仅覆盖 `0e57e5188df0c3a2a6f08f2a88d59e3d91ef1bdf`，不覆盖当前代码。当前环境无本地 Go 工具链；gofmt、vet、go test、race、build、diff check 均未本地执行。
- 状态镜像按顺序提交：README `9988ca0369059f6a3adc8faba745fdec0c71d26c` → ROADMAP `2d60fbbdca55cbcf5e278a84b2772586114384e9` → M6 `cd21e848f391217cb89efce8d4b37c048e2be889`；本 HANDOFF 是最后一次状态文档写入。
- 下一轮最高优先级：检查 SHA `860ac98...` 的 Go 1.26/1.27、Android AAR、iOS XCFramework 与 paired artifact verifier 的精确结果；失败则按日志修复并重新跑完整 CI。随后继续 category filter option/response-shape 与剩余 nested detail parser preflight、exact-limit 测试。独立 Reviewer 仍须独立完成 M2 carry-forward/M3/M4 review。
- 未关闭门禁：SignRequestV3 同协议独立 oracle、真实上游与获授权媒体/DRM、低资源测量、独立 M2/M3/M4 review、M5 消费端集成、根 LICENSE/legal、Android/iOS/TV 实机验收及 stable release 授权。不得创建 stable tag/Release。

## 历史接力摘要


- 本轮核实并开发 `main`：当前写入本摘要前远程 main HEAD 为 `1fc40f5fe5cad4c04e669e23a1c615e6edcbae9a`（状态文档提交）；最后代码/测试 SHA 为 `ee305422e86cb97c83c7852ae7ecf2ea6f87f730`。
- 发现 `ParseShortFilterResponse` 在检查 selector row/option 数量前，已将其直接解码为嵌套 typed slices，违反“先限量再展开”资源边界。实现提交 `ce1a43f7bebc403d879b1aada1ed4fc94c54bfcb` 将 `selector_rows` 与每行 `items` 改为 RawMessage，并在 typed decode 前调用 `v103RequireJSONArrayLimit`；超限输入现在在分配完整 typed slice 前被拒绝。
- 测试提交 `8c5f2f2fe2468b659c428af6cb82ff04647f6a23` 添加超限/边界用例；`cf3529d1e136b540b12ab0243b9c6cbca3fa7ed4`、最终测试 SHA `ee305422e86cb97c83c7852ae7ecf2ea6f87f730` 为 fixture 修整提交。覆盖 selector rows 超限、单行 options 超限，以及两者恰好达到配置上限时可正常解析。
- CI 必须按精确 SHA 记录：最终 SHA `ee30542...` 的 Actions runs 与 combined status 在查询时均未返回。前一测试 SHA `8c5f2f2...` 有 Go CI [#47495581379](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47495581379)（in_progress）及 Mobile bindings CI [#47495581417](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47495581417)（pending）；这些不是最终 SHA 的验证，不能转记为通过。最终 SHA 的 Go/Mobile CI 和双平台产物验证仍 NOT VERIFIED。
- 本会话未执行本地 Go 工具链：gofmt、vet、go test、race、build 均未本地运行。必须继续查询 `ee30542...` 的 Actions；若未触发，查明原因并确保精确 SHA 验证。
- 本轮状态镜像提交：README `2c405bf044c6ba300324a725d9b285935d6ed39c` → ROADMAP `bb5737d13a92b4d4d77e58fff9f6e77ca290d000` → M6 `1fc40f5fe5cad4c04e669e23a1c615e6edcbae9a`；本 HANDOFF 为最后写入。
- 仍 PENDING：独立 M2/M3/M4 review、真实上游与授权媒体/DRM、低资源实测、根 LICENSE/legal、M5、Android/iOS/TV 实机验收及 stable release 授权。不得创建 stable tag/Release。
- 下一轮最高优先级：先完成 `ee30542...` 精确 Go CI + Mobile CI / artifact verifier；随后继续“先限量再展开”审计，优先 discover tabs、search-cues 与 person profile 的 tags/labels/works tabs；同时将独立 Reviewer 的 M2 carry-forward/M3/M4 review 作为独立门禁推进。

## 当前状态回核（2026-12-05）

- 本轮接手核实代码/测试 SHA `80d803c766c1189c5c660f8dac67fa8929e9f00f` 的 Go CI #47494420973、Mobile CI #47494420994 均 completed/success；Go 1.26/1.27、Android AAR、iOS XCFramework 与 paired artifact verifier 均成功。该结果仅覆盖 `80d803c...`。
- 本轮发现并修复搜索建议 parser 的“先展开后限量”问题：`query_result` 改为 RawMessage，`query_result_v2` / `suggest_result` 和 plain 数组均在 typed decode 前通过 `v103RequireJSONArrayLimit` 检查 `maxCatalogAuxiliaryItems`。新增回归测试分别覆盖超限 plain 与 structured suggestions。
- 源码提交：`f09f884c283648805515503a3e2b18e075d84552`；测试提交/最后代码测试 SHA：`170e491324ba930cb51cfd9aa45b7d071d8ee63d`。状态镜像提交：README `e2a69fa27fc7c3389168afbe8a9cd44a4d62efcc` → ROADMAP `956b0afcff8ea1a789ecd0b902b042e1961d93ca` → M6 `4bd248e976310accda5bdfacd3215a9ae022e18a`；写入本 HANDOFF 前 main HEAD 为 `4bd248e976310accda5bdfacd3215a9ae022e18a`。
- 精确 SHA `170e491...` Go CI [#47495037416](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47495037416) 与 Mobile bindings CI [#47495037389](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47495037389) 均 completed/success。Go 1.26 #145596182181、Go 1.27 #145596181928、Android AAR #145596179148、iOS XCFramework #145596179445、paired artifact verifier #145596504754 均成功；Go 1.26 API-baseline step 按 workflow policy skipped，Go 1.27 对应检查成功。完整双平台产物校验现已覆盖 `170e491...`。
- 本地 Go 工具链不可用，因此本会话未执行本地 go test/gofmt/vet/race/build；对应自动化步骤由精确 SHA 的 GitHub Actions 实际运行并成功。CI 结果不代表真实上游、授权媒体/DRM、低资源或实机验证。开发者自查不等于独立审核。
- 独立 M2/M3/M4 review、真实上游/授权媒体/DRM、低资源实测、M5、根 LICENSE/legal 与 Android/iOS/TV 实机验收仍 PENDING；不创建 stable tag/Release。
- 下一轮优先继续 M2 parser “先限量再展开”审计：discover tabs、search-cues、short-filter selector rows/options、person profile 标签与 works tabs 等 typed slices；同时按独立审核流程推进当前 SHA 的 M2 carry-forward/M3/M4 review。

## 当前状态回核（2026-12-05 15:5x +0800）

- 本轮接手核实此前代码/测试 SHA `80d803c766c1189c5c660f8dac67fa8929e9f00f` 的 Go CI #47494420973、Mobile bindings CI #47494420994 均 completed/success；Go 1.26/1.27、Android AAR、iOS XCFramework 与 paired artifact verifier 均成功。该结果只覆盖 `80d803c...`。
- 本轮新增 parser 防御：`ParseSearchSuggestionsResponse` 将 `query_result` 改为 RawMessage，并在反序列化成 string slice 前检查数组上限；`query_result_v2` / `suggest_result` 同样先通过 `v103RequireJSONArrayLimit` 预检，再解码 typed rows。新增测试覆盖 plain 与 structured 两种超限输入。
- 源码提交：`f09f884c283648805515503a3e2b18e075d84552`；测试提交（最后代码/测试 SHA）：`170e491324ba930cb51cfd9aa45b7d071d8ee63d`。状态文档按规程先更新 ROADMAP `985219dcc109afb21fe4629dd89f034c7fc8beab`、README `f7a7697e1913ae99bd2b9fc0bea41849dd5b0d6b`、M6 `73fc4c514fc5d91ed6c5e361fbf0e77ed1f8faa1`；写入本 HANDOFF 前 main HEAD 为 `73fc4c514fc5d91ed6c5e361fbf0e77ed1f8faa1`。
- 精确 SHA `170e491...` 的 Go CI [#47495037416](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47495037416) 与 Mobile bindings CI [#47495037389](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47495037389) 最近一次查询均为 `in_progress`；jobs 当时尚未返回，不能宣称通过。会话未提供本地 Go 工具链，因此 go test、gofmt、vet、race 与本地构建均未执行。新 SHA 的 AAR/XCFramework/paired verifier 尚无成功证据。
- 此轮是开发者自查与定向 parser 修复，不是独立审核。真实上游、授权媒体/DRM、低资源实测、独立 M2/M3/M4 review、M5、根 LICENSE/legal 与 Android/iOS/TV 实机验收仍 PENDING；不创建 stable tag/Release。
- 下一轮优先继续 M2 endpoint parser 的“先限量再展开”审计，重点检查 discover tabs、search-cues、short-filter selector rows/options、person profile 标签等 typed slice 是否在解码前执行上限检查；同时按独立审核流程推进当前 SHA 的 M2 carry-forward/M3/M4 review。

## 当前状态回核（2026-12-05 15:43 +0800）

- 本轮最后代码/测试 SHA：`80d803c766c1189c5c660f8dac67fa8929e9f00f`。代码提交 `4cb2d69a3e45fb75e636a7a9f3c4fcd28d6b365f` 增加短榜 parser 的 selector/cell/作品与演员合计行数上限；`cf807e33d908fe77f1a118137ebaa0fe05af99d0` 增加超限测试；`539e92c...` 修正 JSON fixture；`80d803c...` 修复 gofmt。
- 状态文档提交链：README `4ab68e749d83e89b5b979d570ce7c49691e0cde7` → ROADMAP `509a276cfd1277221726152a3197b62f20da034b` → M6 `350b8c9a7e894489ef5273993631523055e7af49`；本 HANDOFF 为最后写入。写入前 main HEAD：`350b8c9a7e894489ef5273993631523055e7af49`。
- 精确 SHA `80d803c...` Go CI [#47494420973](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47494420973) completed/success；Go 1.26 #145594198161、Go 1.27 #145594197944 均 success。Mobile bindings CI [#47494420994](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47494420994) completed/success；Android AAR #145594293673、iOS XCFramework #145594293934、paired uploaded-artifact verifier #145594814273 均 completed/success。Go + Android/iOS 构建及双平台产物复验均覆盖同一 SHA `80d803c...`。
- 前一尝试 SHA `539e92c...` 的 Go CI #47494330823 两个 Go job 曾因测试文件多余空行导致 `make fmt-check` failure；读取日志确认原因并在 `80d803c...` 修复。失败历史保留，修复 SHA 的两套 workflow 全部通过。
- 上一轮完整产物成功 SHA 为 `3d0352d...`；本轮现已在 `80d803c...` 重新取得 Go、Android AAR、iOS XCFramework 与 paired verifier 全绿证据。本地 Go 工具链/测试未执行。
- 本轮实际变更只涉及 `catalog_short_rank_v103.go` 与 `catalog_short_rank_v103_test.go`。parser 在展开响应前拒绝 selector >20、cell >20、work+actor rows 合计 >20；测试覆盖超限 selector 和 row 输入。
- 真实上游、授权媒体/DRM、低资源测量、独立 M2/M3/M4 review、V103 SignRequestV3 同协议独立 oracle、M5、根 LICENSE/legal 与 Android/iOS/TV 实机验收仍 PENDING；不得创建 stable tag/Release。
- 下一轮最高优先级：继续 M2 endpoint parity / response-shape fixture 审计，检查其它 parser 是否在展开嵌套集合前复用既有公开上限；同时保持独立 Reviewer 的 M2 carry-forward/M3/M4 review 为独立门禁，不以开发者自查替代。

## 当前状态回核（2026-12-05 15:24 +0800）

- 本轮 HANDOFF 写入前远程 `main` HEAD：文档-only `24ce1d9799110601c11e881f2af526c0e927558c`。最后代码/测试 SHA 仍为 `3d0352d21ca58c444113554d37e921ced9e19bb4`；GitHub compare 为 92 个后续提交，变更文件仅 README、HANDOFF、M6_RELEASE_READINESS、ROADMAP 与 `docs/compatibility/2026-12-05-independent-review-evidence-index.md` 五份 Markdown，无源码、测试、依赖或 workflow 变化。
- 精确代码/测试 SHA Go CI [#47485048094](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485048094) 与 Mobile CI [#47485047994](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485047994) completed/success。逐 job 回读：Go 1.26 #145564641254、Go 1.27 #145564641377、Android AAR #145564641026、iOS XCFramework #145564641268、paired artifact verifier #145565151975 均 success；Go 1.26 API baseline step 按 workflow policy skipped，Go 1.27 对应 step success。没有新 CI run；双平台产物验证只适用于代码/测试 SHA `3d0352d...`。
- 重新读取 `GPT_HANDOFF_PROMPT.md`、`AGENTS.md`、README、PROJECT_CHARTER、HANDOFF、ROADMAP、REVIEW_PROCESS、M6、独立审核证据索引及相关 M2/M3 review。抽查 `client.go`、`transport.go`、`device.go` 的 Body 生命周期、response limit、请求预算、redirect、Host authority 和设备校验；未确认新的确定性缺陷。属于开发者自查，不是独立审核；本地 Go 工具链/测试未执行。
- 修正独立审核证据索引的 HEAD/compare：`8b6a5c1...`、88 commits；README、ROADMAP、M6 当前状态镜像已同步。本 HANDOFF 是本轮最后一次状态文档写入。无新代码/测试 SHA、无新 CI run。
- 下一项最高优先级：继续对 `3d0352d21ca58c444113554d37e921ced9e19bb4` 做可自动化的 M2 endpoint parity / response-shape fixture 审计与补测；独立 Reviewer 需另行完成 M2 carry-forward/M3/M4 targeted review。FQNovel V103 SignRequestV3 同协议独立 oracle 尚未取得。真实上游、授权媒体/DRM、低资源测量、M5、独立审核、根 LICENSE/legal 与 Android/iOS/TV 实机验收仍 PENDING；不创建 stable tag/Release。

## 当前状态回核（2026-12-05 15:21 +0800）

- 本轮 HANDOFF 写入前远程 `main` HEAD：文档-only `7a4dfbe19144ba432e930b54c15747e84032c0a3`。最后代码/测试 SHA 仍为 `3d0352d21ca58c444113554d37e921ced9e19bb4`；GitHub compare 为 87 个后续提交，完整变更文件仅 README、HANDOFF、M6_RELEASE_READINESS、ROADMAP 与 `docs/compatibility/2026-12-05-independent-review-evidence-index.md` 五份 Markdown，无源码、测试、依赖或 workflow 变化。
- 精确代码/测试 SHA Go CI [#47485048094](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485048094) 与 Mobile CI [#47485047994](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485047994) completed/success。Go 1.26 #145564641254、Go 1.27 #145564641377、Android AAR #145564641026、iOS XCFramework #145564641268、paired artifact verifier #145565151975 均 success；Go 1.26 API baseline step 按策略 skipped，Go 1.27 对应 step success。无新 CI run；产物复验只适用于代码/测试 SHA `3d0352d...`。
- 本轮重新读取开发规程、AGENTS、README、PROJECT_CHARTER、HANDOFF、ROADMAP、REVIEW_PROCESS、M6、证据索引与 M2/M3 canonical review；抽查 `client.go`、`transport.go`、`device.go` 的 Body 生命周期、response limit、请求预算、redirect、Host authority、设备校验。未确认新的确定性缺陷。该检查属于开发者自查，不是独立审核；本地 Go 工具链/测试未执行。
- 更正证据索引过时的 HEAD/compare 记录；README、ROADMAP、M6 当前状态镜像已同步，HANDOFF 最后写入。无新代码/测试 SHA。
- 下一项：独立 Reviewer 固定审查 `3d0352d21ca58c444113554d37e921ced9e19bb4` 的 M2 carry-forward/M3/M4；开发侧继续可自动化的协议/解析契约审计与测试。FQNovel V103 SignRequestV3 同协议独立 oracle 尚未取得。真实上游、授权媒体/DRM、低资源实测、M5、独立审核、根 LICENSE/legal 与 Android/iOS/TV 实机验收仍 PENDING；不创建 stable tag/Release。

## 当前状态回核（2026-12-05 15:19 +0800）

- 本轮接手核实远程 `main` HEAD：`eabb59a2f5c1af24e24d4cf5e96e108ee396e6bf`；随后修正证据索引，文档提交为 `69abaa42c8729c291da5ae0d368e3352103627e7`，再依次同步 README `559261a4091a3a134d5a66bded989b64522ef6be`、ROADMAP `a53a44dc4e35c178dd72cd3da53b4e2673130301`、M6 `4a3c757db2305405fca3a6f7afa594ec16033e55`。本 HANDOFF 为本轮最后一次状态文档写入；其提交 SHA 以本次 GitHub 返回值为准。
- 最后代码/测试 SHA 仍为 `3d0352d21ca58c444113554d37e921ced9e19bb4`。对该 SHA 至本轮同步前 main `69abaa42...` 的 compare 为 80 commits，文件仅 README、HANDOFF、M6_RELEASE_READINESS、ROADMAP 和 `docs/compatibility/2026-12-05-independent-review-evidence-index.md` 五份 Markdown；无源码、测试、依赖或 workflow 变化。
- 精确代码/测试 SHA Go CI [#47485048094](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485048094) 与 Mobile CI [#47485047994](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485047994) completed/success。逐 job：Go 1.26 #145564641254、Go 1.27 #145564641377、Android AAR #145564641026、iOS XCFramework #145564641268、paired artifact verifier #145565151975 均 success；Go 1.26 API baseline step 按策略 skipped，Go 1.27 对应 step success。没有新 CI run；双平台产物校验成功仍只适用于代码/测试 SHA `3d0352d...`。
- 本轮重新读取持续开发规程、AGENTS、README、PROJECT_CHARTER、HANDOFF、ROADMAP、REVIEW_PROCESS、M6、证据索引及相关 M2/M3 审核报告；检查 default branch 为 main、当前提交与精确 CI jobs；抽查 `client.go`、`transport.go`、`device.go` 中 Body 生命周期、response limit、请求预算、redirect、Host authority 和 DeviceDescriptor 校验。未发现足以确认的新确定性缺陷。该工作是开发者自查，不是独立审核；未运行本地 Go 工具链或测试。
- 修正 `docs/compatibility/2026-12-05-independent-review-evidence-index.md` 中过时的 HEAD/compare 记录：当前记录为 `69abaa42...`、80 commits、五份文档。README、ROADMAP、M6 当前状态镜像已同步；本 HANDOFF 是最后写入。
- 下一轮最高优先级：独立 Reviewer 固定审查 `3d0352d21ca58c444113554d37e921ced9e19bb4` 的 M2 carry-forward/M3/M4；开发侧继续针对尚未完成的协议/解析契约做可自动化审计和测试，不等待实机。FQNovel V103 SignRequestV3 同协议独立 oracle 仍未取得。真实上游、授权媒体/DRM、低资源测量、M5、独立审核、根 LICENSE/legal、Android/iOS/TV 实机验收继续 PENDING；不创建 stable tag/Release。


## 当前状态回核（2026-12-05 15:14 +0800）

- 本轮接手时远程 `main` HEAD：`ddb93967e17d5ccfb34845bee3ce8d3e9b2ce856`；最后代码/测试 SHA 仍为 `3d0352d21ca58c444113554d37e921ced9e19bb4`。在最终交接写入前，main HEAD 为 `fe036fb84b3518e5ed6ccbc329876f6efa4aec41`；compare 文件清单为 `README.md`、`docs/HANDOFF.md`、`docs/M6_RELEASE_READINESS.md`、`docs/ROADMAP.md` 和本轮新增的 `docs/compatibility/2026-12-05-independent-review-evidence-index.md`；均为文档，无源码、测试、依赖或 workflow 变更。
- 精确代码/测试 SHA `3d0352d21ca58c444113554d37e921ced9e19bb4` 的 Go CI #47485048094 与 Mobile bindings CI #47485047994 均 completed/success。逐 job 回读：Go 1.26 #145564641254、Go 1.27 #145564641377、Android AAR #145564641026、iOS XCFramework #145564641268、paired artifact verifier #145565151975 均 completed/success；Go 1.26 API baseline step 按策略 skipped，Go 1.27 对应 step success。
- 本轮新增开发者准备材料 `docs/compatibility/2026-12-05-independent-review-evidence-index.md`，提交 `eec5d6738f896157c188dbd03233ee291299234e`。该文件汇总 M2/M3 历史 Finding、carry-forward、当前代码导航和精确 CI 证据；明确标注不是独立审核，不关闭任何 Finding，也不改变阶段状态。
- 本轮重新核对 `GPT_HANDOFF_PROMPT.md`、`AGENTS.md`、`HANDOFF.md`、`ROADMAP.md`、README、PROJECT_CHARTER、REVIEW_PROCESS、M6 与 canonical M2/M3 报告。没有修改产品源码/测试，未运行本地 Go 工具链；无新代码/测试 SHA、无新 CI run。CI 与双平台产物证据仍只适用于 `3d0352d...`，不证明真实上游、授权媒体/DRM、持续播放、性能或实机验收。
- 下一轮自动化重点：独立 Reviewer 应以 `3d0352d...` 为固定代码目标重新审查 M2/M3 carry-forward，重点复核 Body 生命周期、MaxInt64 response limit、DeviceDescriptor 校验、请求预算、Host authority 与错误码；开发侧继续审查可自动化的协议/解析/跨平台契约，不能等待实机验收而停工。根 LICENSE/legal、真实上游/授权媒体/DRM、低资源测量、M5 与 Android/iOS/TV 实机验收继续 PENDING；不创建 stable tag/Release。
## 当前状态回核（2026-12-05 15:11 +0800）

- 本轮状态文档提交链：README `8df5e9c886491c269bfc08d5224f27abdc023094` → ROADMAP `df2970baa3462cf413707a2c4e29ad45c2cdc23a` → M6 `e242806124843d9119578c9245fa7c71dc510bc0` → HANDOFF（前一版交接提交 `71751df717d6d890bb673f8d224db9ff9f6de11f`；本次最终交接更新以本次 GitHub 返回的 commit SHA 为准）。提交后读取验证：main HEAD 为 `71751df717d6d890bb673f8d224db9ff9f6de11f`；代码/测试 SHA 到该 HEAD 的 compare 为 74 个文档-only commits，文件仍仅 README、HANDOFF、M6、ROADMAP。
- 本轮接手时远程 `main` HEAD：文档-only `31ae5c30c7291ccd62bcca60c1966b535fe9df71`。GitHub compare 核实最后代码/测试 SHA `3d0352d21ca58c444113554d37e921ced9e19bb4` 到该 HEAD 共 70 个后续提交，变更文件仅 `README.md`、`docs/HANDOFF.md`、`docs/M6_RELEASE_READINESS.md`、`docs/ROADMAP.md`；无源码、测试、依赖或 workflow 改动。
- 精确代码/测试 SHA `3d0352d21ca58c444113554d37e921ced9e19bb4` 的 Go CI [#47485048094](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485048094) 与 Mobile bindings CI [#47485047994](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485047994) 均 completed/success。Go 1.26 job #145564641254、Go 1.27 job #145564641377、Android AAR #145564641026、iOS XCFramework #145564641268、paired artifact verifier #145565151975 均 completed/success；Go 1.26 的 API-baseline step 按 workflow policy skipped，Go 1.27 对应 step success。
- 本轮重新读取持续开发规程、AGENTS、HANDOFF、ROADMAP、README、PROJECT_CHARTER、REVIEW_PROCESS、M6 门禁及相关 canonical M2/M3 review 档案；确认 secondary metadata review 是实现会话自审，不是独立审核，M3 rereview 仅对旧 SHA 的指定修复集 PASS WITH CARRY-FORWARD。不得将其扩展为当前完整 M2/M3/M4 独立通过。
- 本轮未修改产品源码/测试，未运行本地 Go 工具链；无新代码/测试 SHA、无新 CI run。双平台产物复验成功仍只适用于代码/测试 SHA `3d0352d...`，不代表真实上游、授权媒体/DRM、持续播放或设备验收。
- 下一项自动化工作：整理固定 SHA `3d0352d...` 的 M2 carry-forward / M3 / M4 独立审核证据矩阵，逐项关联原始 finding、修复 commit、当前源码路径、测试与精确 CI；同时继续寻找同协议、可追溯、可复现的 V103 SignRequestV3 独立 oracle。独立审核结论必须由独立 Reviewer 出具，开发者不得自审冒充。
- 根 LICENSE/legal、依赖再分发审批、独立 M2/M3/M4 review、API freeze、M5、真实上游/授权媒体/DRM、低资源测量及 Android/iOS/TV 实机验收仍 PENDING；不创建 stable tag/Release。

## 最终当前状态（2026-12-05 15:07 +0800）

- 本轮接手时远程 `main` HEAD：`7e0a126dd6f3aa76953e69087ff33979fb98f54e`。本轮先更新 README、ROADMAP、M6 release readiness；本 HANDOFF 为最后一次状态文档写入。
- 最后代码/测试 SHA：`3d0352d21ca58c444113554d37e921ced9e19bb4`。GitHub compare 核实该 SHA 到本轮开始时 main 有 66 个后续提交，变更文件仅 README、HANDOFF、M6_RELEASE_READINESS、ROADMAP 四份 Markdown；无源码、测试、依赖或 workflow 变化。故仍以 `3d0352d...` 作为最后代码/测试 SHA。
- 精确代码/测试 SHA Go CI [#47485048094](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485048094) 与 Mobile bindings CI [#47485047994](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485047994) completed/success。逐 job 回核：Go 1.26 #145564641254 success（API-baseline step 按策略 skipped）、Go 1.27 #145564641377 success（API-baseline success）、Android AAR #145564641026 success、iOS XCFramework #145564641268 success、paired artifact verifier #145565151975 success。
- 本轮实际工作：重新读取 GPT_HANDOFF_PROMPT、AGENTS、README、PROJECT_CHARTER、HANDOFF、ROADMAP、REVIEW_PROCESS、M6；核实 repo default branch、main HEAD、66-commit compare 文件清单、精确代码 SHA 的 Go/Mobile workflows 和全部必需 jobs。未修改源码/测试，未运行本地 Go 工具链；没有新代码/测试 SHA 或新 CI run。
- 下一轮最高优先级：为 `3d0352d21ca58c444113554d37e921ced9e19bb4` 整理独立 M2 carry-forward/M3/M4 targeted review 材料，逐项追溯 canonical 报告、责任阶段和解除证据；同时继续寻找 FQNovel V103 SignRequestV3 同协议、可追溯、可复现的独立参考向量。不得用实现自身输出作为 oracle，也不得把开发者自审写成独立 PASS。
- series/detail secondary metadata 已有 parser、边界、batch 复用和 mobile JSON façade 测试，不重复实现。真实上游、授权媒体/DRM、持续播放、低资源测量及 Android/iOS/TV 实机验证未执行。
- 根 LICENSE/legal、独立 M2/M3/M4 review、API freeze、M5、真实上游/授权媒体/DRM、低资源测量和设备验收仍 PENDING；不创建 stable tag/Release。

## 最终当前状态（2026-12-05 15:01 +0800）

- 本轮接手时远程 `main` HEAD：`ae339746c063244e460b309c96ee7f7569afaf2e`。按状态同步顺序先提交 README `7d646a296db1dea0a34a620d7cb1f566ec759c87`、ROADMAP `6f8021cdf15649a2466321e08357f7311ac2966a`、M6 `17b70fbbeab13817cbe7aecb0183236ac3c042d2`；本 HANDOFF 为最后一次状态写入。
- 最后代码/测试 SHA：`3d0352d21ca58c444113554d37e921ced9e19bb4`。重新读取该 commit，唯一变更文件为 `internal/v103sign/sign_v3_test.go`。GitHub compare 核实该 SHA 到本轮状态同步前 main 的 54 个后续提交仅修改 README、HANDOFF、M6_RELEASE_READINESS、ROADMAP 四份 Markdown；无源码、测试、依赖或 workflow 变化。
- 精确代码/测试 SHA Go CI #47485048094、Mobile bindings CI #47485047994 均 completed/success。Go 1.26.x job #145564641254、Go 1.27.x job #145564641377、Android AAR #145564641026、iOS XCFramework #145564641268、paired artifact verifier #145565151975 全部 completed/success。Go 1.26 API-baseline step 按策略 skipped，Go 1.27 对应 step success。
- 本轮实际工作：重新读取持续开发规程、AGENTS、HANDOFF、ROADMAP、README、PROJECT_CHARTER、REVIEW_PROCESS；核实远程 main、代码/测试 SHA、compare 文件清单及精确 SHA 的 Go/Mobile workflow 和全部必需 jobs；复核 series/detail secondary metadata 已有实现与测试，不重复开发。未修改源码/测试，未运行本地 Go 工具链；没有新的代码/测试 SHA 或 CI run。
- 下一轮最高优先级：针对代码/测试 SHA `3d0352d21ca58c444113554d37e921ced9e19bb4` 准备并执行独立 M2 carry-forward/M3/M4 targeted review；按 `docs/REVIEW_PROCESS.md` 核对 canonical 报告与 carry-forward，独立 Reviewer 结论不得由开发者自审冒充。并行继续寻找可追溯、同协议、可复现的 FQNovel V103 SignRequestV3 独立参考向量。
- series/detail 附属字段（secondary_infos、subtitles、right_text 等）已由 parser、边界测试、batch 共用路径和 mobile JSON façade 覆盖，不作为未完成开发项。真实上游、授权媒体/DRM、持续播放、低资源测量及 Android/iOS/TV 实机验证未执行。
- 根 LICENSE/legal、独立 M2/M3/M4 review、API freeze、M5、真实上游/授权媒体/DRM、低资源测量和设备验收仍 PENDING；不创建 stable tag/Release。

## 历史状态快照（2026-12-05 14:48 +0800）

- 本轮开始时远程 `main` HEAD：文档-only `eb34c169f43fdeb16dd195633217b9076e436f91`。与代码/测试 SHA `3d0352d21ca58c444113554d37e921ced9e19bb4` 比较，42 个提交的变更文件仅为 README.md、docs/HANDOFF.md、docs/M6_RELEASE_READINESS.md、docs/ROADMAP.md；无源码、测试、依赖或 workflow 变化。
- 依照状态文档同步顺序，本轮先更新 README、ROADMAP、M6，再更新本文件；三份前置文档的提交 SHA 已记录在各自 Git 历史。本 HANDOFF 是本轮最后一次状态写入。
- 最后代码/测试 SHA：`3d0352d21ca58c444113554d37e921ced9e19bb4`；其唯一变更文件为 `internal/v103sign/sign_v3_test.go`。其后的提交均为文档-only。
- 精确代码 SHA Go CI #47485048094、Mobile CI #47485047994 均 completed/success。Go jobs：#145564641254、#145564641377；Mobile jobs：#145564641026、#145564641268、#145565151975，全部 completed/success。Go 1.26 API-baseline step 按策略 skipped，Go 1.27 step success。
- 本轮重新检查 `catalog_v103.go` 的 series detail 字段解析与校验、`catalog_detail.go` 模型、`catalog_v103_secondary_text_bounds_test.go`、`bindings/mobile/series_secondary_metadata_test.go` 和既有实现级审查档案。确认附属字段映射、限制、单条/batch 共用 parser 和移动 JSON 输出已有测试；未发现可确认的新问题，不能把实现级 review 误称为独立审核。
- 本轮未修改源码/测试，未运行本地 Go 工具链；无新代码 SHA/CI。未执行真实上游、授权 DRM/媒体、持续播放、低资源测量或实机验证。
- 下一轮最高优先级：针对代码/测试 SHA `3d0352d21ca58c444113554d37e921ced9e19bb4` 准备独立 M2 carry-forward/M3/M4 targeted review；核对 canonical M2/M3 报告及所有 carry-forward 的当前状态。并行继续寻找同协议、可追溯、可复现的 FQNovel V103 SignRequestV3 独立向量。
- 根 LICENSE/legal、独立 M2/M3/M4 review、API freeze、M5、真实上游/授权媒体/DRM、低资源测量和 Android/iOS/TV 实机验收仍 PENDING；不创建 stable tag/Release。



## 最终当前状态（2026-12-05 14:44 +0800）

- 本轮接手时远程 `main` HEAD：文档-only `cf1ee5dad1eddde12e8af59dba26d1c030451997`。按同步规程先更新 README（`9a4df268fab860f27c0bbeebb1eb4a01595b06c6`）、ROADMAP（`b557f68dc10b12cb209b69837e621229f5ee27f1`）、M6（`fb84920891d355b5c501434db26be830b4b9f5d0`），本 HANDOFF 为最后状态文档写入。
- 最后代码/测试 SHA：`3d0352d21ca58c444113554d37e921ced9e19bb4`。重新读取该 commit 的完整元数据，唯一变更文件为 `internal/v103sign/sign_v3_test.go`；后续提交均为文档-only。
- 精确代码 SHA Go CI #47485048094、Mobile CI #47485047994 均 completed/success。Go 1.26.x job #145564641254、Go 1.27.x job #145564641377、Android AAR job #145564641026、iOS XCFramework job #145564641268、paired artifact verifier job #145565151975 全部 completed/success。没有将这些结果扩展到真实上游或设备验收。
- 本轮复核 SignRequestV3 实现、固定熵测试和签名兼容档案，并搜索独立参考向量。未发现同时满足 FQNovel V103 同协议、来源可追溯、输入/输出可复现的独立 oracle；不同协议签名资料不采纳。不得用当前实现自身输出生成所谓 golden oracle。
- series/detail 附属字段与 mobile JSON façade 已在现有代码/测试覆盖，不重复开发。本轮未修改源码/测试，未运行本地 Go 工具链；本轮工作为精确 SHA/CI 回核、签名参考资料调查和状态文档同步。
- 下一轮最高优先级：准备针对代码/测试 SHA `3d0352d21ca58c444113554d37e921ced9e19bb4` 的独立 M2 carry-forward/M3/M4 targeted review 材料；并继续审查可独立验证的自动化缺陷。独立审核必须由独立审核流程完成，不能把本轮自审写成独立 PASS。
- 根 LICENSE/legal、独立 M2/M3/M4 review、API freeze、M5、真实上游/授权媒体/DRM、低资源测量和 Android/iOS/TV 实机验收仍 PENDING；不创建 stable tag/Release。

## 最终当前状态（2026-12-05 14:38 +0800）

- README、ROADMAP、M6 已按本轮精确证据同步；HANDOFF 为最后状态文档写入。本 HANDOFF 写入前 main HEAD 为文档-only `3461e7f2fb50d23d003d5806473b526f3c1dc4c2`，写入后本提交成为 main 最新 HEAD。
- 代码/测试 SHA：`3d0352d21ca58c444113554d37e921ced9e19bb4`。精确 Go CI #47485048094（Go 1.26.x/1.27.x）与 Mobile CI #47485047994（Android AAR、iOS XCFramework、paired verifier）所有 jobs completed/success。
- 本轮未运行本地 Go 工具链，未修改源码/测试。series/detail 附属字段审计尚未完成，下一轮先定位源码、fixture 与 mobile façade，再开展最小测试修复。
- 根 LICENSE/legal、独立 M2/M3/M4 review、API freeze、M5、真实上游/授权媒体/DRM、低资源测量及实机验收仍 PENDING；不发布 stable。

## 最终状态回核（2026-12-05 14:37 +0800）

- README、ROADMAP、M6 三份镜像已依次同步；HANDOFF 为最后一次状态文档写入。本次 HANDOFF 写入前 main HEAD 为文档-only `e3463812f1455e9cf8a45f0db0c1f1c0f72174ee`；本次提交后 HANDOFF 成为 main 最新提交。
- 最后代码/测试 SHA：`3d0352d21ca58c444113554d37e921ced9e19bb4`，仅修改 `internal/v103sign/sign_v3_test.go`。Go CI #47485048094（Go 1.26.x/1.27.x）与 Mobile CI #47485047994（Android AAR、iOS XCFramework、paired artifact verifier）所有 jobs completed/success。
- 本轮未运行本地 Go 工具链；未修改源码/测试。series/detail 附属字段审计尚未完成：GitHub code-search connector 未返回命中，因此没有臆测文件路径；下一轮先定位 parser、fixture 和移动 façade，再补有证据的最小回归。
- 根 LICENSE/legal、独立 M2/M3/M4 review、API freeze、M5、真实上游/授权媒体/DRM、低资源测量与 Android/iOS/TV 实机验收仍 PENDING；不发布 stable。

## 本轮接手复核（2026-12-05 14:35 +0800）

- 当前远程 `main` HEAD：文档-only `8225e7c8e3db484caf9ecb0794290f0d4af5b505`。
- 最后代码/测试 SHA：`3d0352d21ca58c444113554d37e921ced9e19bb4`；重新读取该 commit，变更文件仅 `internal/v103sign/sign_v3_test.go`，故其后的文档提交不改变代码/测试基线。
- 精确 SHA Go CI [#47485048094](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485048094)：completed/success，Go 1.26.x job #145564641254、Go 1.27.x job #145564641377 均 success。
- 精确 SHA Mobile bindings CI [#47485047994](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485047994)：completed/success，Android AAR #145564641026、iOS XCFramework #145564641268、paired artifact verifier #145565151975 均 success。
- 本轮未运行本地 Go 工具链。未执行真实上游、授权 DRM/媒体或实机验证；没有将 CI 结论扩展到这些证据层级。
- 本轮审查确认当前交接下一项仍为 series/detail 的 `secondary_infos`、subtitles、right-text 等附属字段映射与跨平台 façade 一致性审计。本轮未能从 GitHub code-search connector 获得这些字段的源码命中，因此没有臆测代码位置或修改实现；该项继续列为待执行任务。
- 根 LICENSE/legal、独立 M2/M3/M4 review、API freeze、M5、真实上游/授权 DRM、低资源设备测量、Android/iOS/TV 实机验收和维护者签署仍 PENDING；不创建 stable tag/Release。

## 文档回核补充（2026-12-05 14:33 +0800）

- README 中上一轮的 `da4d1c0...` 起始 HEAD 已明确标注为历史快照，避免与本轮开始时 `ded158064d4c70ca189becfbe28b36cb06feb9a7` 混淆。
- 本轮最终状态文档提交链：README 历史标签修正后再提交本 HANDOFF；当前 HANDOFF commit 将成为 main 最新提交。源码/测试 SHA 未变。

---

# 当前接力摘要 — 2026-12-05（附属目录字段审计待推进）

## 本轮接手复核（2026-12-05 14:32 +0800）

- 本轮开始时 main 最近提交：`ded158064d4c70ca189becfbe28b36cb06feb9a7`（文档-only）；代码/测试 SHA：`3d0352d21ca58c444113554d37e921ced9e19bb4`。
- 精确 SHA Go CI #47485048094 completed/success：Go 1.26 job #145564641254 与 Go 1.27 job #145564641377 success；Go 1.26 API-baseline step skipped 是 workflow policy，不是必需 job 失败。Mobile CI #47485047994 completed/success：Android AAR #145564641026、iOS XCFramework #145564641268、paired artifact verifier #145565151975 success。逐 job steps 已重新核验。
- 本轮未改源码/测试，未运行本地 Go 工具链；无新代码 SHA/CI。当前代码/测试 SHA 仍是最近一次完整双平台产物复验基线。
- V3 独立向量检索未找到适用的 FQNovel V103 oracle。公开 TikTok SignerPy 兼容项目/向量属于不同签名协议；商业签名 API 与逆向文章也不提供可审计、可复现的本协议参考输入/输出。因此不移植、不声称 golden verification。需要可合法使用、脱敏且可追溯的 FQNovel 同协议抓包或独立参考实现。
- 下一项最高优先级：审计 series/detail parser 的 `secondary_infos`、subtitles、right-text 等附属字段映射、未知字段容错及 Android/iOS façade 一致性；定位源码与现有 fixture 后补最小回归测试。并行等待同协议 V3 参考向量。根 LICENSE/legal、独立 M2/M3/M4 review、API freeze、M5、真实上游/授权 DRM、低资源测量与实机验收仍 PENDING；不创建 stable tag/Release。

## 当前精确 SHA 与 CI

- 代码/测试 SHA：`3d0352d21ca58c444113554d37e921ced9e19bb4`。
- Go CI [#47485048094](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485048094)：completed/success；Go 1.26/1.27 jobs success，API baseline 的 Go 1.26 step 按策略 skipped、Go 1.27 passed。
- Mobile CI [#47485047994](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485047994)：completed/success；Android、iOS、paired artifact verifier 全部 success。
- 本地 Go 测试：未执行。

---

# 当前接力摘要 — 2026-12-05（SignRequestV3 边界回归与 M6 门禁状态）

## 本轮接手复核（2026-12-05 14:28 +0800）

- 本轮开始时远程 `main` HEAD：`da4d1c0e3fa94974280aef1a5e660c4904743dbe`。其后仅更新 README、ROADMAP、M6 与 HANDOFF 状态文档；README 的旧“状态文档同步前 HEAD”表述也已修正（`d055f8f5dc43a46e8797fca5ef2e23f2259ddf57`）。这些提交不改变代码/测试基线；HANDOFF 写入前的 main HEAD 为该 README 修正提交。
- 当前代码/测试 SHA 仍为 `3d0352d21ca58c444113554d37e921ced9e19bb4`。重新查询精确 SHA：Go CI #47485048094 completed/success（Go 1.26/1.27 必需步骤均成功；Go 1.26 API baseline 按策略 skipped，Go 1.27 passed）；Mobile CI #47485047994 completed/success（Android AAR、iOS XCFramework、paired artifact verifier 全部 success）。
- 重新读取 `GPT_HANDOFF_PROMPT.md`、`AGENTS.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md`、`README.md`、`PROJECT_CHARTER.md`、`REVIEW_PROCESS.md`、`M6_RELEASE_READINESS.md` 与 Makefile。发现并修正了文档未明确区分本轮开始时 main HEAD 与代码/测试 SHA 的表述。
- 本轮未修改源码/测试；未运行本地 Go 工具链。独立 V3 参考向量尚未取得，不能声称密码学 golden verification。根 LICENSE/legal、独立 M2/M3/M4 review、M5、真实 upstream/授权 DRM、低资源测量与实机验收仍 PENDING。
- 下一步最高优先级：寻找可追溯来源的 V3/签名层参考向量并对照实现，建立非自证的 golden tests；随后请求当前代码 SHA 的独立 M2 carry-forward/M3/M4 targeted review。


## 当前精确 SHA 与 CI

- 当前代码/测试 SHA：[3d0352d21ca58c444113554d37e921ced9e19bb4](https://github.com/xiaobei206/beixiaoguo-core/commit/3d0352d21ca58c444113554d37e921ced9e19bb4)。本轮在 `internal/v103sign/sign_v3_test.go` 新增 UTF-8/保留字符 Query 编码的精确断言、8 KiB 参数不截断、非 nil 空 Body 与 nil Body 的 headers 差异、秒边界 `ts`/`x-khronos`/`_rticket` 一致性；原有非正 timestamp 测试扩展为 0、-1、-1000。
- Go CI [#47485048094](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485048094) completed/success：Go 1.26 job #145564641254、Go 1.27 job #145564641377 全部通过 `fmt-check`、vet、普通测试、race 和 build。
- Mobile CI [#47485047994](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485047994) completed/success：Android AAR #145564641026、iOS XCFramework #145564641268、paired artifact verifier #145565151975 全部成功。
- Android artifact #15917752871（13,046,728 bytes，下载 ZIP SHA-256 `0989ae153d9c7883715696fecb5810dafb2081ae9dd7d9417093ff9fdeb6127d`）；iOS artifact #15917901896（20,213,046 bytes，下载 ZIP SHA-256 `4ea0c96a2257e8239bbef996d94c8ac2db66c3468d74d8340708a36599c67a8c`）。Verifier PASS：两端 checksum manifests、当前源码 SHA、workflow run、module sums、public API snapshot 对齐，NOTICE 已嵌入。
- **本地测试：** 本轮没有运行本地 Go 工具链；所有执行证据来自 GitHub Actions。

## 本轮测试/格式修正历史

- `177c297`：Dynamic 响应体超限终止性回归，Go/Mobile/产物复验全绿。
- `47c40c2` → `4430896`：Dynamic transport-error 终止性回归；第一版仅因 gofmt 对齐失败，按真实 CI diff 修复后完整 CI 全绿。
- `821db28` → `04501ab`：为 Dynamic malformed nested model 增加 fallback 回归；首版仅因一处 map 字段 gofmt 对齐失败，修正后 Go 1.26/1.27、Android、iOS、verifier 全绿。
- `5e7e958` → `3d0352d`：增加 SignRequestV3 Query/Body/timestamp 边界覆盖；首版只因多余空行不符合 gofmt，后续 `3d0352d` 仅删除格式多余空行。最终普通测试、race、build 与双平台 artifact verification 全部通过。
- README、ROADMAP、M6、HANDOFF 已对齐当前 SHA；HANDOFF 最后写。旧交接长流水原样归档于 [`docs/archive/HANDOFF_HISTORY_2026-12-05.md`](archive/HANDOFF_HISTORY_2026-12-05.md)。M2 rereview follow-up 文件是指向 canonical 报告的说明页，canonical 报告仍保留。

## Gemini 评估的核验结论

- 根 `LICENSE` 不存在；选择许可和依赖再分发审批必须由维护者决定。`testdata/m3/` 只有一个独立 fixture；`internal/v103sign/` 目前有三个测试文件；benchmarks 仍只有 M1 桌面 smoke 基线。
- Gemini 指出的部分移动绑定遗漏不成立：`bindings/mobile/client.go` 已提供 `ShortRank`、`HotSearch`、`NewReleases`、`Person`、`PersonWorks`、`ShortFilterPanel` 与 `ShortFilter`。V5 `rom_version` 已由 `profile.Device.PlaybackROMVersion()` 发送。
- `apiOrigins()` 的 B→A failover 是 bodyless `video_tab` 专用行为；Single/Multi/Dynamic 使用主源。不应无证据地统一调整顺序。
- 本轮 V3 测试是编码/行为边界回归，不是来自独立设备抓包的完整密码学黄金向量。下一步应找有来源的参考向量，再加强算法 golden tests；不把当前输出自证为正确。
- 不在 M6 前仅为根目录观感做大规模 public API/internal 重构；以可复现缺陷、独立审查和可测收益驱动。

## 未关闭门禁与下一步

- 根 LICENSE/legal 与依赖再分发、API freeze、当前 SHA 独立 M2 carry-forward/M3/M4 review、M5 consumer integration、真实 upstream 接受、获授权媒体/DRM、低资源设备测量、Android/iOS/TV 实机与维护者签署仍 **PENDING**。不得创建 stable tag/Release。
- 下一步：获取可追溯来源的 V3/签名层参考向量，覆盖中文/特殊 query、空 Body、长参数与 timestamp；按证据增加 M3 fixtures。然后请求独立 M2 carry-forward/M3/M4 targeted review。
- 所有历史 CI 结论只适用于各自注明的 SHA；本 HANDOFF 是当前状态权威摘要，详细历史见 [archive](archive/HANDOFF_HISTORY_2026-12-05.md)。