## Current source/test snapshot — 2026-12-15 (OpenHongguo V103 compatibility batch)

- **Current code/test SHA:** `f5935b7a0c128a40d4a58ed3d05b8a4601f611f0`. The parser/DRM implementation is the combined batch from commits `9df2061a7e7611b9f52b7867144516d8c7c43064`, `ef79213bcd3f248054478edc549af87e1d5747db`, and follow-up fixes through `f5935b7a0c128a40d4a58ed3d05b8a4601f611f0`.
- **Behavior absorbed:** unpadded standard Base64 for wrapped Spade material (narrow fallback only when the string has no `=`); `gear_des_key` and `check_info` alone no longer imply DRM protection; direct response models and JSON-string-wrapped model/group/episode/list/row objects; flexible string/number metadata; legacy width/height aliases; bounded URL arrays/object wrappers and backup URL fields; string-wrapped Dynamic video/audio collections. Existing 32-representation and 32-audio-representation error contracts remain covered.
- **Regression tests:** clear video_tab rows with legacy metadata; unpadded Spade/key-envelope parsing; direct models and string-wrapped collections; flexible metadata; URL wrapper and dynamic audio parsing; pre-existing representation limits and parser regressions.
- **Exact-SHA Go CI:** [run 49566592291](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/49566592291) completed/success. Both Go 1.26.x and Go 1.27.x jobs passed format, vet, tests, race tests, build, parser benchmarks and heap-profile checks.
- **Exact-SHA Mobile bindings CI:** [run 49566592260](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/49566592260) completed/success. Android AAR and iOS device+simulator XCFramework built, and the paired artifact verifier completed successfully.
- **Release status and limits:** this SHA is not tagged or published. `docs/release/ACCEPTANCE.md` remains PENDING for root/dependency/license and API review, independent M2/M3/M4 review, M5 app integration, live protocol, Android/iOS/TV device acceptance, and owner sign-off. No live Episode 31 or physical-device playback pass is claimed.

---

## Current source/test snapshot — 2026-12-15 (OpenHongguo playback compatibility fixes)

- **Current source/test SHA:** `b7f8c7be5a71c547104b9e3b9d9d2b57ae097a81`. The implementation batch is `9df2061a7e7611b9f52b7867144516d8c7c43064`; the follow-up commit `b7f8c7be5a71c547104b9e3b9d9d2b57ae097a81` only corrects Go formatting in the added regression tests.
- **Upstream behavior reviewed:** OpenHongguo v1.1.1 unpadded standard-Base64 Spade material (`b8578eab8320772b2ab5a41b63f2a6af42e4f98c`); v1.1.2 playback-model compatibility (`0c48ce7f7c1a69c2503a09f943313c6a04b832eb)); v1.1.3 clear video_tab DRM detection (`d4fdb29e23cdede88f8fa68e54b6171069e204e0`). The latest v1.1.3 release commit is `1709879da9a20c520e66fc12aeaacadd3419011f`. These are behavior references; the Go implementation remains native to this repository.
- **Applied fixes:** (1) `gear_des_key` and `check_info` no longer make a stream protected by themselves; (2) nested `encrypt_info` DRM fields remain recognized; (3) key-envelope validation and Spade derivation accept standard Base64 with omitted padding, while malformed strings that contain padding are not silently normalized.
- **Regression coverage:** `TestV103PlaybackAdapterDoesNotInferDRMFromLegacyMetadata`, `TestNewPlaybackKeyMaterialAcceptsUnpaddedStandardBase64`, and `TestDeriveSpadeAcceptsUnpaddedStandardBase64`.
- **Exact-SHA CI:** [Go CI #49560123644](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/49560123644) and [Mobile bindings CI #49560123866](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/49560123866) both completed/success on this source/test SHA. Go 1.26/1.27 and Android/iOS artifact verification jobs completed successfully.
- **Release status:** this source/test SHA has not been tagged or published. `docs/release/ACCEPTANCE.md` still records ROOT_LICENSE, DEPENDENCY_LICENSES, API_FREEZE, M2/M3/M4 review, M5 app integration, live protocol, Android/iOS/TV device acceptance and OWNER_SIGNOFF as PENDING. No live episode-31 or physical-device pass is claimed. The release preflight remains fail-closed until its required evidence is recorded.

---

## Current release gate snapshot — 2026-12-05 (v1.0.7 explicit anonymous-device rejection recovery)

- **Current source/test SHA:** `7345d2f4edd4ffd40d34320859d6cc44b4854350`, current `main` before this docs sync. The final code delta is limited to sentinel-scoped recovery and its regression test.
- **Go CI:** [run #47622240027](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47622240027) completed/success on this exact SHA. Go 1.26 job #145995699107 and Go 1.27 job #145995698808 passed formatting, vet, full tests, race tests, builds, five-sample SeriesBatch benchmarks and heap capture/upload. Python sign_v3 stable-vector checks passed on both. Go 1.27 public API baseline passed; Go 1.26 baseline was skipped by matrix policy. Benchmark artifacts #15975823902 and #15975639270.
- **Android/iOS CI:** [run #47622240055](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47622240055) completed/success. Android AAR #15975848781 and iOS device+simulator XCFramework #15976575370 built; verifier #145996142476 re-downloaded both and passed SHA manifests, source/workflow provenance, module sums, matching public API snapshots and embedded third-party notices. ZIP SHA-256: Android `a4c51c146a3e6174a1f38909ba6095c7fd4fb31e37453b6c6c93680c2743998f`; iOS `ad2d306172a0d6c400191a7ed195bd91ce295b3284397fbd78d4eb6ef598f569`.
- **Release status:** automated CI/package provenance is green for the recorded SHA, but independent M2/M3/M4 review, live upstream/Passport/app-alert, external signer/device evidence, authorized DRM/media and sustained playback, M5 consumer integration, low-resource and physical Android/iOS/TV acceptance, root LICENSE/legal review, public API freeze and explicit maintainer release authorization remain PENDING. No stable tag or Release was created.
- **Local validation:** no local Go tests/build/race or local formatting/`git diff --check` is claimed; no worktree is mounted and Go 1.23.2 is below the CI matrix.
- **Next required work:** test concurrent rejection, cancellation during staged replacement and store-commit failure; request independent targeted M2 carry-forward/M3/M4 review against `7345d2f4edd4ffd40d34320859d6cc44b4854350`. External and legal gates remain separate from CI.

---

## Historical release gate snapshot — 2026-12-05 (superseded by explicit anonymous-device rejection recovery)

- **Current source/test SHA:** `5c865e69bf9889a9d2a30f12c1d287f35c465efc`. The only source/test changes since the previous checkpoint are an independent standard-library Python Argus 551/Medusa V3 reference implementation with pinned outputs and a Go regression that compares the same deterministic profile. No production code, exported API, dependencies, generated bindings, workflow, release asset, tag or Release changed.
- **Signing-vector evidence:** Python `sign_v3_golden.py --check` now pins query/ticket, Gorgon, Helios, Ladon, Argus and Medusa. It implements Argus/Medusa separately from Core Go code, following the pinned OpenHongguo v1.0.7 source contract `d4080728a1ee077ac776314e3a33b9d9b39b1146`. The Go test `TestSignRequestV3MatchesIndependentArgusAndMedusaVectors` confirms exact x-argus and x-medusa values and the signed query. This is independent implementation-vector evidence, not an observed device/wire capture or live server acceptance.
- **Exact-SHA Go CI:** [run #47615643116](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47615643116), head SHA `5c865e69bf9889a9d2a30f12c1d287f35c465efc`, **completed/success**. Go 1.26 job #145975052055 and Go 1.27 job #145975051883 passed formatting, vet, full Go tests, race tests, builds, five-sample parser benchmarks, heap-profile capture and upload. Both ran the Python golden script and reported PASS; the new Go vector test passed as part of full Go tests. Go 1.27 public API baseline passed; Go 1.26 baseline was matrix-skipped.
- **Exact-SHA Mobile bindings CI:** [run #47615643153](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47615643153), same SHA, **completed/success**. Android AAR job #145975118846, iOS device+simulator XCFramework job #145975119049 and paired artifact verifier #145975498585 passed. The verifier re-downloaded both artifacts and confirmed SHA-256 manifests, source-SHA/workflow provenance, module sums and identical public API snapshots. Android artifact #15973690399 (13,350,505 bytes; ZIP SHA-256 `033f068966c67d57d55e524970f364dd7e9808b28e294fdeb259cda040055ae1`); iOS artifact #15972903225 (20,709,424 bytes; ZIP SHA-256 `ba23bb84ca69a45edbe1f12236b47176bc688a40d2623725b7fda299d7d5f4e7`).
- **Release readiness:** Go/Mobile CI and artifact provenance are green for this source/test SHA. Independent M2/M3/M4 review, external device/wire signer confirmation, live upstream/Passport/app-alert acceptance, authorized DRM/media and sustained playback, M5 consumer integration, low-resource and physical-device acceptance, root LICENSE/legal review, public API freeze and explicit maintainer release authorization remain PENDING. No stable tag or Release is authorized.
- **Next required work:** an independent Reviewer should target `5c865e69bf9889a9d2a30f12c1d287f35c465efc` for M2 carry-forward/M3/M4. Developer self-review is not independent sign-off. No further implementation-vector gap is currently known; external signer capture and live-service acceptance must not be inferred from the Python oracle.
- **Local test limitation:** no local Go tests/build/race, Python script, formatting or `git diff --check` is claimed; the worktree is not mounted and the available Go toolchain is below the CI matrix. Exact-SHA Actions results are the automated test evidence.
---

## Historical verification snapshot — 2026-12-05 22:42 +0800

- Current source/test SHA: `d1b27e6fd5578c5e12f8d73eed7518c1a0769a7e`; later main commits in this status sync are documentation-only. The exact current main HEAD is recorded in `docs/HANDOFF.md`. Source implementation: `f706d507b65fe18abd6252c2ee76c66709c99f4d`; regression-test commit: `d1b27e6fd5578c5e12f8d73eed7518c1a0769a7e`.
- Classic rank-groups parser now streams a token preflight before decoding its interface tree, enforcing its existing 12-level/512-node limits before allocation. Regression tests cover exactly 512 nodes, 513 nodes, nesting overflow and trailing JSON.
- Exact-SHA Go CI [#47532228865](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47532228865) completed/success: Go 1.26.x job #145711838460 and Go 1.27.x job #145711838171 passed guards, dependency/license inventory, formatting, vet, tests, race tests, build, five-sample benchmark, heap-profile capture and evidence upload. Go 1.27 public API baseline passed; Go 1.26 baseline was policy-skipped.
- Exact-SHA Mobile bindings CI [#47532228875](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47532228875) completed/success: Android AAR job #145711810894, iOS device+simulator XCFramework job #145711811089 and paired artifact verifier #145712307471 all passed. Artifacts: Android #15937752984 (13,185,474 bytes; SHA-256 `a323caa38fff97c2006eda7884a3d131067d3c8a5176d610af2af5a9e0e521d5`); iOS #15937134341 (20,417,244 bytes; SHA-256 `c3d33e1bcdf9f585ca2e544df9ce9f895e710afb402bcd437f144ea504cfd3fd`). The verifier confirmed checksums, source SHA and matching API snapshots. This is CI packaging/provenance evidence, not consuming-app or physical-device acceptance.
- No local Go commands were run because the repository worktree/toolchain is not mounted in this session. No live upstream, authorized media/DRM, low-resource device, consumer-app or physical-device validation is claimed. No stable tag or Release was created.
- Next executable task: continue M2 parser compatibility/resource audit across remaining response parsers, prioritizing duplicate JSON member semantics, nested fan-out and aggregate allocation before typed decode. Review rank-row and remaining catalog parser preflight semantics for reproducible gaps.
- PENDING: independent M2 carry-forward/M3/M4 review; independent V103 SignRequestV3 oracle; live upstream and authorized-media/DRM validation; low-resource/physical-device measurement; M5 consumer integration; root LICENSE/legal decision; Android/iOS/TV acceptance; explicit stable-release authorization. No stable tag or Release is authorized.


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
- 本次状态回核未改变发布授权或门禁：根 LICENSE/legal 决策、依赖再分发审批、API freeze、独立 M2/M3/M4 review、M5 消费端集成、真实上游/授权 DRM/媒体、低资源测量及 Android/iOS/TV 实机验收仍 PENDING。不得创建 stable tag 或 GitHub Release。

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

- 本轮状态文档同步前远程 `main` HEAD：文档-only `cf1ee5dad1eddde12e8af59dba26d1c030451997`；最后代码/测试 SHA：`3d0352d21ca58c444113554d37e921ced9e19bb4`。
- 精确代码 SHA Go CI #47485048094、Mobile CI #47485047994 均 completed/success；Go 1.26/1.27、Android AAR、iOS XCFramework、paired artifact verifier jobs 全部成功。未运行本地 Go 工具链。
- 本轮检索未发现可审计的 FQNovel V103 SignRequestV3 独立参考向量；不同签名协议资料不作为 oracle。series/detail 附属字段和 mobile JSON façade 已由现有代码/测试覆盖。独立 M2/M3/M4 review 仍 PENDING。
- 根 LICENSE/legal、API freeze、M5、真实上游/授权媒体/DRM、低资源测量和 Android/iOS/TV 实机验收仍 PENDING；不创建 stable tag/Release。

## 当前状态回核（2026-12-05 14:38 +0800）

- 本次文档同步开始时 main HEAD：文档-only `347c73e254afea4747d62b6b26d932f5681aea10`；代码/测试 SHA：`3d0352d21ca58c444113554d37e921ced9e19bb4`。
- 精确 SHA Go CI #47485048094 与 Mobile CI #47485047994 的 Go 1.26/1.27、Android、iOS、paired verifier jobs 均 completed/success。
- 本轮未运行本地 Go 工具链。根 LICENSE/legal、独立审核、API freeze、M5、真实上游/授权媒体/DRM、低资源测量和实机验收仍 PENDING；不发布 stable。

## 接手复核补充（2026-12-05 14:32 +0800）

- 当前 main 最近提交：文档-only `ded158064d4c70ca189becfbe28b36cb06feb9a7`；代码/测试 SHA 仍为 `3d0352d21ca58c444113554d37e921ced9e19bb4`。
- 精确 SHA Go CI #47485048094、Mobile CI #47485047994 completed/success；Go 1.26/1.27、Android AAR、iOS XCFramework 与 paired artifact verifier 结果已逐 job 复核。未运行本地 Go 工具链。
- 未找到可适用于 FQNovel V103 SignRequestV3 的独立 V3 golden vector；公开 TikTok 签名向量不属于同一协议，不作为验证依据。发布门禁维持 PENDING，不产生 stable 发布授权。

## 2026-12-05 接手审计基线补充

- 本轮开始时 `main` HEAD 为文档-only commit `da4d1c0e3fa94974280aef1a5e660c4904743dbe`；当前代码/测试 SHA 仍为 `3d0352d21ca58c444113554d37e921ced9e19bb4`。该 SHA 的 Go CI #47485048094、Mobile CI #47485047994 及双平台产物 verifier 均成功；文档提交不构成新的源码/测试验证。
- 所有既有 M6 阻塞门禁维持 PENDING；此状态同步不授权选择根许可证、独立审核、真实媒体/设备验收或 stable 发布。

## 当前发布门禁快照（2026-12-05）

- **当前代码/测试 SHA：** [3d0352d21ca58c444113554d37e921ced9e19bb4](https://github.com/xiaobei206/beixiaoguo-core/commit/3d0352d21ca58c444113554d37e921ced9e19bb4)；新增 V3 签名 Query、长参数、空 Body 与时间戳边界回归。
- **Go CI：** [#47485048094](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485048094) completed/success。Go 1.26 job #145564641254 和 Go 1.27 job #145564641377 均成功；格式、vet、普通测试、race 和 build 通过。
- **Mobile bindings CI：** [#47485047994](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485047994) completed/success。Android AAR job #145564641026、iOS XCFramework job #145564641268、paired artifact verifier #145565151975 全部成功。
- **当前 SHA 双平台产物：** Android artifact #15917752871（13,046,728 bytes；下载 ZIP SHA-256 `0989ae153d9c7883715696fecb5810dafb2081ae9dd7d9417093ff9fdeb6127d`）；iOS artifact #15917901896（20,213,046 bytes；下载 ZIP SHA-256 `4ea0c96a2257e8239bbef996d94c8ac2db66c3468d74d8340708a36599c67a8c`）。Verifier PASS：checksums、source SHA、workflow run、module sums 和 public API snapshot 对齐，third-party notices 已嵌入产物。
- **本地测试：** 本轮未运行本地 Go 工具链。边界回归与 CI 不证明实际上游、独立密码学参考向量、获授权 DRM/媒体或设备播放。
- **发布阻塞项：** 根 `LICENSE` 文件仍不存在；许可证选择和依赖再分发审批、API freeze、当前 SHA 独立 M2/M3/M4 review、M5 消费端集成、真实上游接受、获授权媒体/DRM、低资源设备测量、Android/iOS/TV 实机验收及维护者签署仍为 PENDING。不得创建 stable tag/Release。

历史 checkpoint 只适用于其注明的 SHA。当前交接状态以 [HANDOFF](HANDOFF.md) 为准。

---

## Historical checkpoint (2026-12-04) — encrypted Passport response and Dynamic route E2E

- Historical code/test SHA at that checkpoint: [5bccc4a37f0c04c67d8cadc3f34cacb41ab1ae06](https://github.com/xiaobei206/beixiaoguo-core/commit/5bccc4a37f0c04c67d8cadc3f34cacb41ab1ae06). Since docs/main baseline c6e50a4, compare shows only playback_v103_identity_routes_test.go changed (+240 lines); production source, public Go/mobile API, dependencies and binding implementation are unchanged.
- Added TestV103DynamicRouteUsesPassportProviderEndToEndAfter110001: real Core Passport provider, V103 signer/adapter and ResolvePlayback with synthetic transport; fake server encrypts registration responses using each request seed, which the provider decrypts. Dynamic receives synthetic 110001, refreshes once and succeeds on same-route retry with new device/install/CDID/EGDI identity. Signer headers, ROM version, request sequence/budget and catalog ProfileStore immutability are asserted.
- Go CI [run #47364996655](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47364996655): completed/success. Go 1.26.x job #145152264827 and Go 1.27.x job #145152264233 passed release/dependency/API guards, module verification, gofmt, vet, tests, race tests and package builds. Go 1.27 public API baseline passed; Go 1.26 baseline skipped by workflow policy.
- Mobile bindings CI [run #47364996705](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47364996705): completed/success. Android AAR job #145152274637, iOS XCFramework job #145152274292 and artifact re-verification job #145153364933 all passed. Android artifact #15854928885 (13,042,227 bytes; ZIP SHA-256 863389984ae2e2acd16a9d0f2d61f0b9d636bf4994dae56e5a97f1de96636253); iOS artifact #15856980304 (20,206,593 bytes; ZIP SHA-256 404c64170381b84e996ecf63732472bb55918409dacb345b4e62d0cfbdd50042). Verifier downloaded both and checked embedded manifests, source commit/workflow ID, module sums, matching public API snapshots and third-party notices.
- Intermediate failure recorded: Go run #47364287371 for SHA 03278cca failed because the test asserted empty GET Body must be nil; net/http supplied http.NoBody. SHA 9e451325 corrected the assertion; exact-SHA Go CI #47364492757 passed, while its Mobile run was cancelled by the subsequent source push. Final exact 5bccc4a Go+Mobile+artifact verifier all passed.
- Local Go 1.23.2 is below the project's Go 1.26+ minimum; no local Go test/build claim. Synthetic transport does not prove live service acceptance, authorized Spade/DRM decryption, sustained playback or physical-device behavior. Root LICENSE, dependency/legal approval, independent M2/M3/M4 review, M5 integration and owner/device acceptance remain PENDING; no stable release is approved.


## Historical code/test checkpoint — 9484 SHA Multi/no-scene identity refresh and protected Dynamic/DASH regression

- Latest code/test SHA: [`9484e202892ea432d559636f0fb0a61d54cfe761`](https://github.com/xiaobei206/beixiaoguo-core/commit/9484e202892ea432d559636f0fb0a61d54cfe761). This test-only increment follows `2d50e36649d8f079c471661bb29cb19fc159467d`: only `playback_v103_identity_routes_test.go` changed (224 added lines); no production source, public Go/mobile API, dependency or binding implementation changed.
- The added Multi/no-scene matrix covers empty-200 and exact business `110001` for both standard Multi V5 and no-scene Multi V5, asserting one identity refresh, same-route retry, device ID generation change, request sequence/budget and unchanged catalog ProfileStore. The Dynamic regression uses two synthetic protected DASH representations with distinct opaque wrapped-key fixtures and verifies per-stream KeyMaterial binding, selection binding and JSON redaction after a `110001` refresh. It does not prove valid upstream Spade decryption or media playback.
- Go CI for exact SHA `9484e202...` [run #47350886121](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47350886121): **completed/success**. Go 1.26.x job #145102716017 and Go 1.27.x job #145102715386 passed release/dependency/API guards, module verification, gofmt, vet, tests, race tests and package build. Go 1.27 public API baseline passed; Go 1.26 public API baseline step was skipped by workflow policy.
- Mobile bindings CI for exact SHA `9484e202...` [run #47350886195](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47350886195): **queued / partial** at this checkpoint. Android AAR job #145102731603 passed; iOS XCFramework job #145102731947 remained queued; post-upload artifact re-verification had not run. Do not mark M4 current-SHA artifacts verified yet.
- Last completed full Go+Mobile+artifact checkpoint: `2d50e36649d8f079c471661bb29cb19fc159467d`. Go run #47350269162 and Mobile run #47350269346 passed; Android job #145100709791, iOS job #145100710109 and re-verification job #145101707289 passed. Android artifact #15848268223 (13,041,205 bytes; downloaded ZIP SHA-256 `39a569ac57135d1c9faebe8f79ec95c893db2afae669094b033c7245b3aa18ea`) and iOS artifact #15848737910 (20,201,196 bytes; downloaded ZIP SHA-256 `09d7f244f0ee801a4e56a5874a8b28b79e1ca1c9ff896d1efc9569a15eaaebdd`) were downloaded and checked against embedded manifests, source commit/workflow ID, module sums and matching public API snapshots; verifier output PASS. These artifacts are from `2d50...`, not `9484...`.
- Intermediate failed/cancelled attempts are not counted as passes: Go #47349628618 and #47349805286 failed gofmt on the preceding no-scene fixture; `5b0cd8a` corrected formatting. Go #47350059702 then failed vet because the new test treated `Profile` as `[]byte`; `2d50e36` corrected the fixture with `cloneProfile` and `Profile.Data`. The interim Mobile/Go runs cancelled by successor pushes are not passes. The final exact `9484...` Go run passed both toolchains.
- Local Go checks were not run because the available Go 1.23.2 is below project Go 1.26+. Synthetic fixtures/CI do not prove live MiniReel service acceptance, authorized media/Spade/DRM decryption, sustained playback or physical Android/iOS/TV behavior. Root `LICENSE`, dependency/legal sign-off, independent current-SHA M2/M3/M4 review, M5 consumer integration, live service evidence and owner-led device acceptance remain **PENDING**. No stable tag or release is approved.

## Previous M2/M4 checkpoint — related Novel model and API baseline (before the latest M3 playback slice)

- Latest code-bearing main SHA: [`7172b3b5c4483b16e27e53967f505f5157cb8027`](https://github.com/xiaobei206/beixiaoguo-core/commit/7172b3b5c4483b16e27e53967f505f5157cb8027). Adds `CatalogNovel` and `CatalogSeriesDetail.Novel` for V1.0.3 `video_relate_book`, in addition to the previously merged multi-season/relationship IDs. The additive root Go API baseline was updated; an implementation-level API review is recorded, but independent API freeze approval is still pending.
- Go CI [run #47290965500](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47290965500): **success** on Go 1.26.x job #144899003327 and Go 1.27.x job #144899003121, including API/dependency/release guards, module verification, gofmt, vet, tests, race tests and package builds.
- Mobile bindings CI [run #47290965508](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47290965508): **success**. Android AAR job #144899002459; iOS XCFramework job #144899002673; post-upload re-verification job #144899769937. Artifacts: Android #15819133107 (12,876,671 bytes), iOS #15819663225 (19,930,886 bytes); checksum, exact source SHA and matching API snapshots re-verified.
- PR-head CI for #10 also passed on `90a99a80764f9e92ed288c767f8ddd75f25bc3af` (Go #47290683368, Mobile #47290683359); the exact merged main SHA above was then rerun via push events and passed.
- Tests use synthetic fixtures. This verifies parser behavior and build artifacts, not live upstream acceptance, DRM playback, sustained authorized media, or physical Android/iOS/TV operation.
- Root `LICENSE`, independent dependency redistribution approval, independent M2/M3/M4 review, API freeze, live upstream/device verification, M5 consumer-app integration and owner sign-off remain **PENDING**. No stable tag or release is approved.

## Historical M2/M4 checkpoint — short-filter panel/content and distribution-origin isolation (superseded by the newer SHA above)

- Latest code-bearing main SHA: [`805594ce44cf0a562e1337fc88cd9672244740fa`](https://github.com/xiaobei206/beixiaoguo-core/commit/805594ce44cf0a562e1337fc88cd9672244740fa). ShortFilter now includes panel/content POSTs, eight validated selector keys, signed V103 requests, strict mobile JSON inputs, bounded `sf1.` continuation state, duplicate/whitespace rejection, and a separately configurable `DistributionOrigin`.
- Go CI [run #47261116175](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47261116175): **success** on Go 1.26.x and 1.27.x; release/dependency/API guards, module verification, gofmt, vet, tests, race tests and package builds passed.
- Mobile bindings CI [run #47261115930](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47261115930) was **not complete at this checkpoint**. Android AAR job #144800620972 passed and uploaded artifact #15807700389. iOS XCFramework job #144800620253 was queued; the post-upload cross-platform provenance/checksum/API/notice verification job had not run. M4 current-source two-platform evidence therefore remains **OPEN / PARTIAL**, not PASS.
- The preceding Go CI attempt for SHA `e26bf2a4adac1df1e7294fe369c75d6e832d5ee1` failed both matrix jobs at tests because the new origin test passed protocol scene text `default` as a genre; the protocol contract expects empty string for default genre. Commit `805594c` corrected both test calls, and the exact-SHA Go run above passed.
- Earlier formatter-only failures in this short-filter slice were corrected in subsequent commits; see [HANDOFF](HANDOFF.md) for exact SHAs and failed run IDs. These failed attempts are not counted as passes.
- Root `LICENSE`, dependency/license redistribution review, independent M2/M3/M4 review on the current candidate, live upstream/device validation, authorized-media playback, M5 consumer-app integration, and Android/iOS/TV physical-device acceptance remain open. All acceptance declarations remain **PENDING**; no stable tag or release is approved.

**Current state:** Release preparation only. No stable version/tag is approved or created.

## Historical M6 checkpoint — SHA 181395f (superseded by newer exact-SHA checkpoints)

- Historical code/test SHA at that checkpoint: [`181395ff05d34bbd84f5cf51cbd61f0a2cb26f5c`](https://github.com/xiaobei206/beixiaoguo-core/commit/181395ff05d34bbd84f5cf51cbd61f0a2cb26f5c). It makes release preflight validate dependency-license inventory and the public API baseline before module verification, formatting, vet, tests, race and build checks.
- Go CI [run #47244893800](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47244893800): **success** on Go 1.26.x and 1.27.x.
- Mobile bindings CI [run #47244893746](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47244893746): **success** for Android AAR artifact #15793632534, iOS XCFramework artifact #15794361089, and post-upload re-verification job #144746451261. Re-verification checked downloaded artifact SHA-256 manifests, exact source SHA/run ID, and cross-platform module sums/API snapshots.
- Current main before this documentation refresh is `85121726909e2f8e136037356d7c2eefa99a7f91` (documentation only relative to the verified code SHA). This refresh also edits `docs/release/PUBLIC_API.md`, which is covered by CI path filters and will trigger a fresh verification run.
- Root `LICENSE`, independent license/redistribution notice approval, independent M2/M3/M4 review, real upstream/authorized-media validation, M5 consumer app integration, and physical Android/iOS/TV acceptance remain open. All twelve acceptance declarations stay `PENDING`; no stable tag/release.


## 1. Exact implementation baseline

- Latest code-bearing checkpoint: `478ddc072b0882325fd4a1af3c17de158e984c00` (no-scene Multi V5 route). Latest test-only code/test SHA: `a6f54d617928f2c30be3a885f9303e088ec906c0`; its exact-SHA Go run #47343271656 and Mobile run #47343271476 both completed/success, including Go 1.26/1.27 tests/race/build, Android AAR, iOS XCFramework and post-upload artifact re-verification. Physical-device/API acceptance remains separately open.

## 2. Blocking release gates

| Gate | Status | Evidence / owner |
|---|---|---|
| Root repository license selected and committed | **BLOCKED** | Root `LICENSE` is absent. The license choice belongs to the repository maintainer; package-level Apache license files do not license the whole repository. |
| Third-party dependency and tool license inventory | OPEN | Review direct and indirect modules in `go.mod`, gomobile/gobind, and Android/iOS toolchain components; retain notices required by each license. |
| Public Go API freeze and compatibility review | OPEN / independent review pending | `CatalogNovel` additive API baseline and implementing-session compatibility note are committed; independent review and owner freeze approval are still required. Mobile façade signatures/allowlist did not change. |
| Current SHA independent M2/M3/M4 review | OPEN | Existing review outcomes apply only to their recorded earlier SHAs. A fresh reviewer must inspect the release candidate SHA. |
| M2 live upstream protocol/device validation | OPEN | Local fixtures and Actions do not demonstrate live registration, heartbeat, catalog or signature acceptance. |
| M3 authorized media/DRM and real playback validation | OPEN | Parser/route CI does not demonstrate device decryption or sustained playback. |
| M4 current source two-platform artifacts | CI PASS at `7172b3b` | Go run #47290965500 passed; Android AAR #15819133107 and iOS XCFramework #15819663225 were produced by Mobile run #47290965508; post-upload source/checksum/API re-verification job #144899769937 passed. Physical-device compatibility remains separately open. |
| M5 consuming-app integration | OPEN | Belongs to the separate `xiaobei206/beixiaoguo-android` repository; this Core-only work must not silently modify it. |
| Final maintainer physical-device acceptance | OPEN | Owner plans to perform this once development is finished; do not substitute fixture tests or CI for it. |
| Version tag, release assets, checksums and notes | NOT STARTED | Do not create a stable tag until every blocking gate is closed. |

## 3. API freeze evidence

- Every mobile build artifact carries a `PUBLIC-API.txt` snapshot from the exact build SHA and includes it in `SHA256SUMS`. `TestMobileFacadePublicAPIBaseline` freezes mobile method names and exact signatures; the existing supported-type test remains in force. Go CI and both mobile packaging jobs now compare generated output to `docs/release/api-baselines/PUBLIC-API.txt`.
- The root Go API still needs independent compatibility review against the generated snapshot. The committed snapshot is a drift guard, not API-freeze approval. Release preflight now compares against this baseline before running the Go release checks. See [PUBLIC_API.md](release/PUBLIC_API.md).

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

## Historical conclusion from prior checkpoint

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



## Historical implementation note (2026-12-04)

The fail-closed preflight and acceptance manifest are implemented. This is release-process tooling, not a release approval. Until the root LICENSE is selected and all required declarations in `docs/release/ACCEPTANCE.md` are backed by evidence for one exact candidate SHA, preflight must fail and no stable tag should be published.


## 6. Release preflight regression coverage

`scripts/release-preflight-test.sh` exercises the preflight in isolated temporary Git repositories using a stub `go` executable. It verifies that invalid versions and SHAs, a mismatched candidate SHA, a dirty tree, an existing local version tag, a pending sign-off, a missing gate, duplicate/conflicting gate declarations, and a missing root LICENSE all fail closed. Its positive path asserts that module verification, vet, unit tests, race tests and builds are invoked in order, and that preflight itself creates no tag.

The test uses no real service credentials, network access, media, or release assets. It proves the release script's local gate behavior only; it does not validate whether human acceptance declarations are truthful or authorize a stable release.
