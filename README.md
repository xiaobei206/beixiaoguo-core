## Current verification snapshot — 2026-12-05 22:42 +0800

- Current source/test SHA: `d1b27e6fd5578c5e12f8d73eed7518c1a0769a7e`; later main commits in this status sync are documentation-only. The exact current main HEAD is recorded in `docs/HANDOFF.md`. Source implementation: `f706d507b65fe18abd6252c2ee76c66709c99f4d`; regression-test commit: `d1b27e6fd5578c5e12f8d73eed7518c1a0769a7e`.
- Classic rank-groups parser now streams a token preflight before decoding its interface tree, enforcing its existing 12-level/512-node limits before allocation. Regression tests cover exactly 512 nodes, 513 nodes, nesting overflow and trailing JSON.
- Exact-SHA Go CI [#47532228865](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47532228865) completed/success: Go 1.26.x job #145711838460 and Go 1.27.x job #145711838171 passed guards, dependency/license inventory, formatting, vet, tests, race tests, build, five-sample benchmark, heap-profile capture and evidence upload. Go 1.27 public API baseline passed; Go 1.26 baseline was policy-skipped.
- Exact-SHA Mobile bindings CI [#47532228875](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47532228875) completed/success: Android AAR job #145711810894, iOS device+simulator XCFramework job #145711811089 and paired artifact verifier #145712307471 all passed. Artifacts: Android #15937752984 (13,185,474 bytes; SHA-256 `a323caa38fff97c2006eda7884a3d131067d3c8a5176d610af2af5a9e0e521d5`); iOS #15937134341 (20,417,244 bytes; SHA-256 `c3d33e1bcdf9f585ca2e544df9ce9f895e710afb402bcd437f144ea504cfd3fd`). The verifier confirmed checksums, source SHA and matching API snapshots. This is CI packaging/provenance evidence, not consuming-app or physical-device acceptance.
- No local Go commands were run because the repository worktree/toolchain is not mounted in this session. No live upstream, authorized media/DRM, low-resource device, consumer-app or physical-device validation is claimed. No stable tag or Release was created.
- Next executable task: continue M2 parser compatibility/resource audit across remaining response parsers, prioritizing duplicate JSON member semantics, nested fan-out and aggregate allocation before typed decode. Review rank-row and remaining catalog parser preflight semantics for reproducible gaps.
- PENDING: independent M2 carry-forward/M3/M4 review; independent V103 SignRequestV3 oracle; live upstream and authorized-media/DRM validation; low-resource/physical-device measurement; M5 consumer integration; root LICENSE/legal decision; Android/iOS/TV acceptance; explicit stable-release authorization. No stable tag or Release is authorized.


## Current verification snapshot — 2026-12-05 22:35 +0800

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

## Current verification snapshot — 2026-12-05 22:28 +0800

- Current source/test SHA: `5a1570d2c9b8f95a85bd3eeada2bbfb5ec601546`; implementation commit `6d3de26c0107b9db6eb3dccdbe358a939ab2f1d5`, regression-test commit `5a1570d2c9b8f95a85bd3eeada2bbfb5ec601546`.
- Parser audit found a compatibility edge: a later duplicate top-level `"data": null` resets the destination map under Go `encoding/json`, but streaming preflight previously retained keys from earlier duplicate data members and could reject a response the typed decoder would accept. Preflight now clears its unique-key set and overflow flag on null. Differential cases cover object→null and object→null→object sequences.
- Exact-SHA Go CI [#47530887110](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47530887110): Go 1.27 job #145707602058 and Go 1.26 job #145707602319 are still in_progress; formatting, vet, tests and build steps completed successfully on both, race/benchmark steps not all complete. Exact-SHA Mobile CI [#47530886917](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47530886917): Android #145707603905 and iOS #145707603581 are in_progress at binding stage. No workflow is yet completed; no full CI pass is claimed.
- Previous full CI/artifact verification applies only to source/test SHA `899251d8a59ae0fe9ae3673f94d39bd3aa41165e`; it does not transfer to this changed SHA. No local Go commands were run because the repository worktree/toolchain is not mounted. No live upstream, authorized media/DRM, low-resource device, consumer-app or physical-device validation is claimed.
- Next executable work: verify both exact-SHA workflows/jobs, inspect failures if any, then continue M2 parser compatibility and aggregate resource-boundary audit. Preserve the 8 MiB response cap and existing map decode semantics.
- PENDING: independent M2 carry-forward/M3/M4 review; independent V103 SignRequestV3 oracle; live upstream and authorized media/DRM; low-resource/physical-device measurement; M5 consumer integration; root LICENSE/legal decision; Android/iOS/TV acceptance; explicit stable-release authorization. No stable tag or Release is authorized.

## Current verification snapshot — 2026-12-05 22:31 +0800

- Current source/test SHA: `899251d8a59ae0fe9ae3673f94d39bd3aa41165e` (isolated series-batch parser benchmark fixture); workflow SHA: `fa5ac0b6837f5e455061ec12213167ebeba834ef` (runs both isolated parser and near-response-limit benchmark families).
- Exact workflow-SHA Go CI [#47529950335](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47529950335) completed/success. Go 1.26 job #145704670910 and Go 1.27 job #145704671190 passed guards, dependency/license checks, formatting, vet, unit tests, race tests, build, five-sample benchmarks, heap-profile capture and artifact upload. Go 1.26 API-baseline step was policy-skipped; Go 1.27 baseline passed.
- Exact workflow-SHA Mobile CI [#47529950387](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47529950387) completed/success: Android AAR #145704671301, iOS device+simulator XCFramework #145704671076, and paired artifact verifier #145705176225 all passed. This proves CI packaging/provenance/checksum/API-snapshot consistency, not app or physical-device acceptance.
- Downloaded and inspected both benchmark artifacts (Go 1.26 artifact #15936477838; Go 1.27 artifact #15936509169). Isolated five-sample ranges match the recorded job logs: Go 1.26 preflight 39.5–42.6 µs/op (15,248 B, 640 allocs), typed map/RawMessage decode 14.4–14.6 µs/op (3,136 B, 45 allocs), full parser 107.6–108.0 µs/op (51,208 B, 1,059 allocs); Go 1.27 preflight 11.9–12.3 µs/op (5,712 B, 185 allocs), decode 7.4–7.5 µs/op (2,664 B, 29 allocs), full parser 58.9–60.0 µs/op (~28,910 B, 437 allocs).
- Heap profiles were inspected. The benchmark profile combines isolated sub-benchmarks and the near-limit end-to-end benchmark; cumulative allocation attribution includes fixture construction/formatting and parser work, so it is not a parser-only profile. In-use snapshots are dominated by runtime/startup allocations around 1 MiB and do not demonstrate retained parser growth. No optimization is justified by these mixed profiles or hosted-runner timings; low-end Android and 8 MiB worst-case performance remain unmeasured.
- Source review of `catalog_series_batch_v103.go` and its tests confirms the batch fixture already exercises novel linkage, subtitles, right-text, unknown `secondary_infos`, counts, platform and age-gate fields; malformed/oversized input and duplicate-key map semantics have regression coverage. No additional deterministic defect was established in this slice. Continue remaining M2 auxiliary-field, malformed-input and aggregate resource-boundary audit without duplicating implemented coverage.
- No local Go commands were run because the repository worktree/toolchain is not mounted. No live upstream, authorized media/DRM, low-resource device, consumer-app or physical-device validation is claimed. No stable tag or Release was created.
- PENDING: independent M2 carry-forward/M3/M4 review; independent V103 SignRequestV3 oracle; live upstream and authorized media/DRM validation; low-resource/physical-device measurement; M5 consumer integration; root LICENSE/legal decision; Android/iOS/TV acceptance; explicit stable-release authorization. No stable tag or Release is authorized.

## Current verification snapshot — 2026-12-05 22:10 +0800 (session handoff correction)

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
- 自动化后续工作：准备当前代码 SHA 的独立 M2 carry-forward/M3/M4 targeted review 输入，并继续调查可追溯的 FQNovel V103 SignRequestV3 独立参考向量；不得用实现自身输出构造 oracle。真实上游、授权媒体/DRM、低资源测量、M5、独立审核、LICENSE/legal 与 Android/iOS/TV 实机验收仍 PENDING；不创建 stable tag/Release。详见 [HANDOFF](docs/HANDOFF.md)。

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

**当前状态回核（2026-12-05 14:44 +0800）：** 本轮状态文档同步前远程 `main` HEAD 为文档-only `cf1ee5dad1eddde12e8af59dba26d1c030451997`；最后代码/测试 SHA 仍为 `3d0352d21ca58c444113554d37e921ced9e19bb4`（该 commit 仅修改 `internal/v103sign/sign_v3_test.go`，其后均为文档提交）。精确 Go CI #47485048094 与 Mobile CI #47485047994 均 completed/success；Go 1.26/1.27、Android AAR、iOS XCFramework、paired artifact verifier jobs 全部 success。本轮未运行本地 Go 工具链。检索未发现可审计且与 FQNovel V103 SignRequestV3 同协议的独立 golden vector；不采纳其他签名协议的向量，不把实现自身输出当 oracle。下一步准备当前 SHA 的独立 M2 carry-forward/M3/M4 targeted review，并继续有证据的自动化审查。详见 [HANDOFF](docs/HANDOFF.md)。

**接手复核（2026-12-05 14:35 +0800）：** 当前远程 main HEAD 为文档-only `8225e7c8e3db484caf9ecb0794290f0d4af5b505`；最后代码/测试 SHA 仍为 `3d0352d21ca58c444113554d37e921ced9e19bb4`（经 commit 变更文件核实，仅 `internal/v103sign/sign_v3_test.go`）。精确 SHA Go CI #47485048094 completed/success（Go 1.26.x、1.27.x jobs success）；Mobile bindings CI #47485047994 completed/success（Android AAR、iOS XCFramework、paired artifact verifier jobs 全部 success）。本轮未运行本地 Go 工具链。当前没有发现更新的代码/测试提交。复核源码确认系列详情附属字段映射、边界校验、batch 复用及移动 JSON façade 已在既有代码与测试中实现；本轮补做代码检查，不把它重复列为待开发任务。详见 [HANDOFF](docs/HANDOFF.md)。
**接手复核（2026-12-05 14:32 +0800）：** 当前 main 最近提交为文档-only `ded158064d4c70ca189becfbe28b36cb06feb9a7`；代码/测试 SHA 仍为 `3d0352d21ca58c444113554d37e921ced9e19bb4`。该 SHA 的 Go CI #47485048094 与 Mobile CI #47485047994 均 completed/success，包含 Go 1.26/1.27、Android AAR、iOS XCFramework 和 paired artifact verifier。未运行本地 Go 工具链；未取得适用于 FQNovel V103 的独立 V3 golden vector。详见 [HANDOFF](docs/HANDOFF.md)。

# Beixiaoguo Core

**前一轮审计基线（2026-12-05，历史快照）：** 前一轮开始时 `main` HEAD 为 `da4d1c0e3fa94974280aef1a5e660c4904743dbe`（仅文档提交，未改变代码/测试）；当前代码/测试 SHA 仍为 `3d0352d21ca58c444113554d37e921ced9e19bb4`，其 Go 与 Mobile CI 证据见下方。后续状态文档提交不改变该代码/测试 SHA。

**当前代码/测试 SHA：** [3d0352d21ca58c444113554d37e921ced9e19bb4](https://github.com/xiaobei206/beixiaoguo-core/commit/3d0352d21ca58c444113554d37e921ced9e19bb4)；本轮只增加 V3 签名边界回归测试和 gofmt 修正。
**前一轮开始时 main HEAD：** [da4d1c0e3fa94974280aef1a5e660c4904743dbe](https://github.com/xiaobei206/beixiaoguo-core/commit/da4d1c0e3fa94974280aef1a5e660c4904743dbe)；后续提交仅同步状态文档。
**精确 SHA CI：** Go CI [#47485048094](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485048094) 与 Mobile bindings CI [#47485047994](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485047994) completed/success。Go 1.26 #145564641254、Go 1.27 #145564641377、Android AAR #145564641026、iOS XCFramework #145564641268、paired artifact verifier #145565151975 全部成功。
**双平台产物：** Android artifact #15917752871（13,046,728 bytes，下载 ZIP SHA-256 `0989ae153d9c7883715696fecb5810dafb2081ae9dd7d9417093ff9fdeb6127d`）；iOS artifact #15917901896（20,213,046 bytes，下载 ZIP SHA-256 `4ea0c96a2257e8239bbef996d94c8ac2db66c3468d74d8340708a36599c67a8c`）。Verifier PASS：清单、源码 SHA、workflow run、module sums 与 public API snapshot 一致。
**验证边界：** 本轮未运行本地 Go 工具链。CI/fixture 不证明真实上游、授权 DRM/媒体、持续播放或实体设备表现。根 LICENSE/legal、独立 M2/M3/M4 review、API freeze、M5、真实服务/授权媒体与实机验收仍 PENDING；不得创建 stable Release。

> A lightweight, cross-platform media protocol and playback core.

**Repository:** `xiaobei206/beixiaoguo-core`  
**Go Module:** `github.com/xiaobei206/beixiaoguo-core`  
**Status:** See [HANDOFF](docs/HANDOFF.md) for exact-SHA CI, artifact and gate evidence.

## Why this project exists

The previous `openhongguo` SDK reached a verified stable point at **v1.0.3**. The owner has confirmed successful real-device playback on both Android and iOS. That release is the behavioral reference for the first generation of Beixiaoguo Core; it is not a codebase that should be casually destabilized.

The new project exists to:

- make protocol, signing, device lifecycle, playback resolution, DRM and diagnostics easier to understand and repair independently;
- keep the runtime lightweight enough for older Android devices;
- support Android and iOS from one platform-neutral core;
- incorporate externally observed compatibility fixes (including work studied from `lvguo-core`) through evidence, adapters and regression tests;
- let the new Android application evolve without affecting the existing stable applications.

## Current status

- **M1/M1.1:** Core engineering skeleton, boundaries and baseline workflow are established; M1.1 has a historical independent-review pass for its reviewed SHA.
- **M2:** Device lifecycle, signing/Transport boundaries and multiple catalog APIs (search, detail/episodes, series metadata, discovery/ranking and related novel data) are implemented with bounded fixture tests. Real upstream request/response acceptance, full protocol evidence, current-SHA independent review and older-device measurement remain open.
- **M3:** Playback routing, Dynamic/DASH parsing, bounded fallback/request budgets, MiniReel Passport registration/activation, isolated playback identity refresh, diagnostics and per-stream KeyMaterial ownership have substantial synthetic regression coverage. Real upstream acceptance, authorized DRM decryption, sustained media playback and current-SHA independent M3 review are not verified.
- **M4:** Code/test SHA 33644d11077a4fa6a25bd1b6e8591cc66779ee5b passed Go 1.26/1.27, Android AAR, iOS XCFramework and paired artifact verification. This is not physical-device acceptance.
- **M5/M6:** Consumer-app integration, Android/iOS/TV device acceptance, release/legal review and maintainer sign-off remain pending. No stable release is approved.

Use [HANDOFF](docs/HANDOFF.md) as the single current status source, [ROADMAP](docs/ROADMAP.md) for milestone scope, and [M6 Release Readiness](docs/M6_RELEASE_READINESS.md) for release gates. Historical CI successes apply only to the exact SHA recorded for them.

## Quick start

```sh
go test ./...
make lint
make test
make test-race
make build
make bench
```

默认 HTTP Transport 使用 Go 标准库，连接池、响应体大小、并发、单次操作请求数和请求/响应体 deadline 均有明确上限。签名、注册与激活请求不自动跟随重定向。Client 构造时不执行网络/存储 I/O，不启动后台 goroutine。M2 设备档案和协议边界见 [M2 协议与请求边界](docs/M2_PROTOCOL_BOUNDARIES.md)。Go 原生 API 与 `bindings/mobile` façade 严格分离；移动入口、profile JSON 生命周期和 M4 验收边界见 [移动绑定契约](docs/MOBILE_BINDINGS.md)。当前模块将固定 gomobile 工具与其间接构建依赖记录在 `go.mod`，避免只依赖 CI 临时修改。

## Engineering principles

1. **Compatibility before cleverness.** Preserve verified wire behavior unless evidence justifies changing it.
2. **Lightweight modular monolith.** Clear package boundaries, direct calls, small interfaces only where they earn their cost.
3. **Measure on old hardware.** Bound memory, cache size, concurrency, retries and background work. Do not guess performance from desktop CI.
4. **Own the architecture.** Learn from external fixes; do not blindly import external architecture or code.
5. **One source of truth.** Android and iOS bindings expose the same core models, errors and playback semantics.
6. **Tests before risky changes.** Every protocol or playback fix needs a reproducible test and a regression fixture where appropriate.
7. **No production-line coupling.** Do not modify or make the stable `openhongguo` repository depend on this project.

## Read these files first

| File | Purpose |
|---|---|
| [AGENTS.md](AGENTS.md) | Mandatory working rules for every human or AI contributor |
| [GPT handoff development prompt](docs/GPT_HANDOFF_PROMPT.md) | Full persistent instructions for Rotator-driven GPT review, development, commits and session handoff |
| [Project charter](docs/PROJECT_CHARTER.md) | Goals, scope, non-goals and constraints |
| [Architecture](docs/ARCHITECTURE.md) | Intended package boundaries and dependency rules |
| [Roadmap](docs/ROADMAP.md) | Milestones and acceptance gates |
| [Compatibility workflow](docs/COMPATIBILITY.md) | How to study and incorporate `lvguo-core` and other external fixes |
| [Dynamic playback migration record](docs/compatibility/2026-12-04-lvguo-dynamic-playback.md) | Concrete lvguo Dynamic request/parser/route/DRM guidance, linked to the implemented OpenHongguo reference |
| [Performance policy](docs/PERFORMANCE.md) | Older-device resource and measurement rules |
| [v1.0.3 baseline](docs/BASELINE.md) | Verified behavior that must not be accidentally lost |
| [Test strategy](docs/TESTING.md) | Unit, fixture, binding, CI and real-device validation |
| [Go toolchain](docs/TOOLCHAIN.md) | Minimum Go version, CI matrix and pinned gomobile tool |
| [Mobile binding boundary](docs/MOBILE_BINDINGS.md) | Separate Go-native API from future gomobile façade |
| [Benchmark records](docs/benchmarks/) | Development and physical-device measurement records |
| [Decision log](docs/DECISIONS.md) | Architectural decisions and why they were made |
| [Review process](docs/REVIEW_PROCESS.md) | Independent review workflow, evidence standards, milestone checklists and report template |
| [Independent review prompt](docs/INDEPENDENT_REVIEW_PROMPT.md) | Copy-ready prompt for a fresh GPT to audit a milestone |
| [Review archive](docs/reviews/) | Auditable milestone review records |
| [M2 protocol boundaries](docs/M2_PROTOCOL_BOUNDARIES.md) | Device, registration, signing, transport, catalog and resource contracts |
| [Handoff](docs/HANDOFF.md) | Current state and the exact next task for a new conversation |

## Non-goals

At the start, this project is **not**:

- a UI framework or a video player implementation;
- a media proxy, streaming relay or server deployment;
- a microservice system;
- a general-purpose plugin platform;
- a wholesale fork of `lvguo-core`;
- a reason to rewrite the stable `openhongguo` release line.

The core resolves catalog and playback data and exposes a stable platform-neutral API. The consuming app remains responsible for UI and player integration.

## Repository links

- New core: https://github.com/xiaobei206/beixiaoguo-core
- New Android app: https://github.com/xiaobei206/beixiaoguo-android
- Stable reference SDK: https://github.com/xiaobei206/openhongguo
- Stable reference release: https://github.com/xiaobei206/openhongguo/releases/tag/v1.0.3

## Working language

Project documentation, issue summaries, handoffs and user-facing explanations should primarily be in **Chinese**. Keep code identifiers, public API names, protocol fields and conventional commit messages in English where appropriate.

## Stable release readiness

Stable release packaging is intentionally gated. Review [M6 release readiness](docs/M6_RELEASE_READINESS.md), the [human acceptance manifest](docs/release/ACCEPTANCE.md), and the [consumer integration handoff](docs/M5_CONSUMER_INTEGRATION.md). The fail-closed preflight is `scripts/release-preflight.sh`; it validates the exact `RELEASE_SHA`, license/acceptance gates and Go checks, but never creates a tag or release. The manifest remains PENDING until the maintainer, independent reviews and final device acceptance provide evidence.
