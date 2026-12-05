## Current development snapshot — 2026-12-05 19:42 +0800

- Last source/test SHA: `90272c7b79ba14d5faa9ad880729e5ee5a771b1b`; this is the current `main` HEAD before the documentation-only status sync.
- Continued the M2 parser resource audit. The short-rank, hot-search, and generic search preflight helpers previously unmarshaled each candidate collection directly into `[]json.RawMessage` and only then checked its length. They now call the shared incremental `v103RequireJSONArrayLimit` decoder first, which stops at the first item beyond the configured limit; only accepted, bounded arrays are then materialized for traversal. Existing per-collection limits and output mapping are unchanged.
- Atomic source commits: short-rank preflight `2f050976b7e9994fa18f20fa8c61339e15dd2283`; hot-search preflight `eb2f6c66fe00479f380643a0b70eca753439d743`; generic search preflight and final source/test SHA `90272c7b79ba14d5faa9ad880729e5ee5a771b1b`.
- Existing regression coverage exercised by the change includes oversized malformed short-rank selectors/rows, hot-search nested collection limits and aggregate row limits, generic search aggregate fan-out limits, plus `TestV103JSONArrayLimitCountsIncrementally` exact-limit / over-limit / non-array / negative-limit cases. No public API or fixture contract was changed.
- Exact-SHA Go CI [run #47515580301](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47515580301), head SHA `90272c7...`: **in progress** at last query. Both Go 1.26.x and 1.27.x completed guards, module verification, formatting, vet and ordinary tests successfully; both were running race tests, with build pending. Go 1.26 public API baseline was skipped by workflow policy; Go 1.27 baseline passed.
- Exact-SHA Mobile bindings CI [run #47515580291](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47515580291), same head SHA: **pending**, no jobs reported yet. Android AAR, iOS XCFramework and paired artifact verifier are therefore not validated for this SHA. No CI or artifact success is claimed for Mobile.
- Local Go toolchain was not run. Formatting, vet and ordinary tests are confirmed only by the exact-SHA Go Actions steps; race/build and Mobile jobs remain pending. No live upstream, authorized-media/DRM, low-resource device measurement or physical-device validation was performed.
- Next automated task: first close and inspect the exact-SHA Go race/build and Mobile Android/iOS/paired-verifier jobs; fix any failure before treating this code slice as CI-verified. Then continue the M2 category-filter response-shape audit, especially dynamic rule-object handling and any remaining eager RawMessage collection materialization, with source evidence and bounded fixtures before changing behavior.
- Still pending: independent M2 carry-forward/M3/M4 review, independent SignRequestV3 oracle, live upstream and authorized-media/DRM validation, low-resource measurements, M5 integration, root LICENSE/legal decisions, Android/iOS/TV physical-device acceptance, and explicit stable-release authorization. No stable tag or Release is authorized.



- Last source/test SHA: `7110a747550278de332ea79f5f6c0b258375fa12`. Subsequent commits in this status-sync sequence are documentation-only; the authoritative current `main` HEAD is recorded at the top of `docs/HANDOFF.md`.
- Replaced `v103RequireJSONArrayLimit`'s eager `[]json.RawMessage` materialization with incremental `json.Decoder` counting over `bytes.Reader`. The helper now retains at most one element RawMessage at a time, returns as soon as the configured count is exceeded, validates array delimiters, and rejects negative limits. Existing callers across catalog parsers inherit the lower peak allocation behavior without changing collection limits or typed decode semantics.
- Atomic commits: helper implementation `3d72a0c45fc7a2ef16d1c6e48760213450109c4c`; regression tests `0e22838492a1e2db1c5d4e59616f1075cbf17ea5`; zero-copy input/closing-delimiter hardening and final code/test SHA `7110a747550278de332ea79f5f6c0b258375fa12`.
- Regression test `TestV103JSONArrayLimitCountsIncrementally` covers exact-limit acceptance, oversized-array limit rejection before typed decoding, non-array rejection and negative-limit rejection. Existing catalog preflight tests remain part of the same Go test suite.
- Exact-SHA Go CI [run #47513371119](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47513371119) is **in progress**; both Go 1.26.x and 1.27.x jobs have completed guards, dependency verification, formatting and entered vet; tests/race/build remain pending. Exact-SHA Mobile bindings CI [run #47513371099](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47513371099) is **in progress**; Android SDK setup and iOS gomobile installation are underway, with bind/archive/provenance/paired verifier steps pending. No CI pass or artifact verification is claimed yet.
- Intermediate runs for `3d72a0c...` and `0e22838...` were cancelled by subsequent pushes; they are not counted as validation. Previous complete Go/Mobile success remains on prior code/test SHA `1e9d6807c327c3dc777cea059246036a755fb0b5`, and does not cover this change.
- Local Go toolchain/tests were not run in this session. No live upstream, authorized-media/DRM, low-resource device measurement or Android/iOS/TV physical-device validation was performed.
- Next automated work: after exact-SHA CI closes, continue category-filter and remaining M2 parser response-shape/aggregate-fan-out audit; only introduce additional aggregate caps where source contract and bounded response behavior justify them.
- Still pending: independent M2 carry-forward/M3/M4 review, independent SignRequestV3 oracle, live upstream and authorized-media/DRM validation, low-resource measurements, M5 integration, root LICENSE/legal decisions, Android/iOS/TV physical-device acceptance and explicit stable-release authorization. No stable tag or Release is authorized.

## Historical snapshot superseded by the current handoff — 2026-12-05 17:5x +0800

- Remote `main` HEAD before this status sync: `f873d2ad4a03fa719048cf6b16c5ae72b967d1f6` (latest code/test SHA).
- M2 `ParseHotSearchResponse` now preflights RawMessage collections before typed decode: outer data, Lynx inline/string arrays, cell `video_data`, `video_topic`, `cell_data`, nested board rows/topics and `secondary_info_list`. Board nesting is capped at one level. Added oversized-malformed cases for all four nested collection types and exact-limit video-row acceptance. No public model/output mapping change.
- Atomic chain: implementation `a9937860f02ed1135883db5efa66efb079eb1ee5`; depth cap `cf0ec69368c5bbdf907a60aa867716744316290a`; tests `0305e482d1eccca4b4c541fa6af6108cfe08742e`; formatting/fix commits `1a584d30413871caf18c1ed8ab8598fb97e302eb`, `2ca3bafbb19dbed52c8e4124e27bf6c983550e5a`, `7816c0ffcf6960f3fa9b568564bc3d4b8f0c47cd`, `1e4f0efdbae17143d27a4670b39e6feb76cdec1d`, `f873d2ad4a03fa719048cf6b16c5ae72b967d1f6`.
- Exact SHA Go CI [#47506899417](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47506899417): both Go 1.26.x and 1.27.x jobs are in progress; formatting has completed/success on both, vet is running, tests/race/build are pending. Mobile bindings CI [#47506899411](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47506899411) is pending; no Android/iOS/paired artifact result yet. No final CI pass is claimed.
- Earlier actual failures: Go #47506639566 (SHA `0305e482...`), #47506708173 (SHA `2ca3baf...`) and #47506764322 (SHA `1e4f0efd...`) failed at gofmt; the first two were superseded by later formatting changes, while #47506764322 identified the remaining test indentation fixed in `f873d2a...`. Failed attempts' vet/test/race/build steps were skipped and are not passes.
- Previous code/test SHA `ae37320b91cc5d7af28d89e62f4625e7fab405e7` had its own Go/Mobile CI success; those results do not cover this parser change. No local Go toolchain was run.
- Remaining gates: independent M2 carry-forward/M3/M4 review, independent SignRequestV3 oracle, live upstream and authorized media/DRM validation, low-resource measurements, M5 integration, root LICENSE/legal decisions, physical-device acceptance and explicit stable-release authorization. No stable tag or Release is authorized.

- Latest code/test commit: `1e4f0efdbae17143d27a4670b39e6feb76cdec1d`; hot-search parser preflight implementation is in `a9937860f02ed1135883db5efa66efb079eb1ee5`, with bounded board nesting in `cf0ec69368c5bbdf907a60aa867716744316290a`, regression fixtures in `0305e482d1eccca4b4c541fa6af6108cfe08742e`, and formatting corrections in `1a584d30413871caf18c1ed8ab8598fb97e302eb`, `2ca3bafbb19dbed52c8e4124e27bf6c983550e5a`, `7816c0ffcf6960f3fa9b568564bc3d4b8f0c47cd`, `1e4f0efdbae17143d27a4670b39e6feb76cdec1d`.
- M2 `ParseHotSearchResponse` now runs RawMessage preflight before typed decoding for outer data, inline/string Lynx cells, per-cell `video_data`, `video_topic`, `cell_data`, nested board rows/topics and `secondary_info_list`. Board nesting is explicitly limited to one level. Tests cover oversized-malformed collections and exact-limit video rows. Existing public models and output mapping are unchanged.
- CI failures are recorded honestly: Go CI #47506639566 failed at formatting for SHA `0305e482...`; Go CI #47506708173 failed at formatting for SHA `2ca3baf...`. Logs identified gofmt-only issues, subsequently corrected in the later commits above. Vet/tests/race/build were skipped on those failed attempts. No test pass is inferred from them.
- The connector returned no Actions runs for exact latest SHA `1e4f0efd...` at the time of this snapshot. Go/Mobile CI and artifact verification for this SHA are therefore **not yet verified**. No local Go toolchain was run.
- Previous verified code/test SHA `ae37320b91cc5d7af28d89e62f4625e7fab405e7` retains its own Go CI #47506055451 and Mobile CI #47506055427 success evidence; those results do not cover the hot-search changes.
- Remaining gates: independent M2 carry-forward/M3/M4 review, independent SignRequestV3 oracle, live upstream and authorized media/DRM validation, low-resource measurements, M5 integration, root LICENSE/legal decisions, physical-device acceptance and explicit stable-release authorization. No stable tag or Release is authorized.

- Remote `main` HEAD before this documentation sync: `f6d7cb6a7d0e11b023232c875fab3a6a4e0ed1c8` (status-only README/ROADMAP/M6 sync); latest code/test SHA: `ae37320b91cc5d7af28d89e62f4625e7fab405e7`.
- M2 short-rank parser now performs a RawMessage-only preflight before typed decoding for top-level selectors, nested selector board items, cell_data, per-cell video_data/ugc_user_data, aggregate work+actor rows, and actor subtitle rows. Tests cover oversized arrays with malformed first entries (limit error wins before typed decoding) and exact-limit selector/video/subtitle arrays. Existing public limits and response models are unchanged.
- Atomic implementation/test chain: implementation `8b3127e60f2d1befb9eedd376991b93be58f070c`; formatting corrections `31918831426945af5adfee22edaf540255fed266` and `52bf350fc24f683dde55f4e8dedb510a4bde7cf9`; nested preflight tests `ca5e01120ac9d4da65101acba1a3a276cd61e064`; exact-limit tests `465e5485c3909b2f2099f91956d1ced73bee0524`; final malformed-fixture correction/code-test SHA `ae37320b91cc5d7af28d89e62f4625e7fab405e7`.
- Exact-SHA Go CI [#47506055451](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47506055451) completed/success on `ae37320...`: Go 1.26.x and 1.27.x jobs passed dependency verification, format, vet, tests, race tests and build; Go 1.26 API-baseline step was skipped by workflow policy and Go 1.27 passed.
- Exact-SHA Mobile bindings CI [#47506055427](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47506055427) completed/success: Android AAR job #145630557076, iOS device+simulator XCFramework job #145630556923, and paired uploaded-artifact re-verification job #145631002293 all completed/success. This verifies CI build artifacts for this SHA; it does not establish live upstream, authorized-media/DRM or physical-device acceptance.
- Intermediate failures were handled against actual logs: Go CI #47505804137 and #47505856041 failed at gofmt; #47505960034 reached tests and failed only because the nested-selector fixture had malformed JSON. These failures are not passing evidence and are superseded by the corrected SHA above. Earlier intermediate workflow runs were cancelled by subsequent pushes.
- No local Go toolchain checks were run. Automated Go CI is the evidence for format/vet/tests/race/build. Developer self-review is not an independent review.
- Next: continue the M2 hot-search parser audit and preflight nested video_data/video_topic/secondary_info_list collections before typed decoding; then add oversized-malformed and exact-limit fixtures and rerun Go/Mobile CI.
- Remaining gates: independent M2 carry-forward/M3/M4 review, independent SignRequestV3 oracle, live upstream and authorized media/DRM validation, low-resource measurements, M5 integration, root LICENSE/legal decisions, physical-device acceptance and explicit stable-release authorization. No stable tag or Release is authorized.


- Current main HEAD before this documentation sync and current code/test SHA: `6fe97f01ceb533a1448b1865b8a2294917d147dd`. The M2 auxiliary Search Cues parser now stores `data_v1` as `json.RawMessage`, applies the shared 20-item array preflight before typed row decoding, and preserves the previous output semantics. Regression coverage checks that an oversized array with a malformed first object fails on the item-limit guard before row decoding, while an exact-20 object array is accepted.
- Atomic commits for this slice: parser implementation `d09e1149e6c3de191cd3f97e19b7323406c0ab9a`; test introduction `99f7bb35ddea1d7d69b6fa4e9bcce11185e37d3d`; formatting/fix commits `8b0331a0b5a718cc52670787bd3e0bf6c5de4cb6`, `6d1c6cf9f2ed8176a2e8caa63f2961b99f5b368c`, `5188ecab698a5f9ff1d571812ea1f5208dc5bfc7`, `1d79803adaacac1da0887d4135665a048885d214`; latest fixture correction `6fe97f01ceb533a1448b1865b8a2294917d147dd`.
- Exact-SHA Go CI for `1d79803...` failed in both Go 1.26.11 and 1.27.4 during `go test ./...`: the exact-limit fixture used `[]string`, so marshaling produced JSON strings rather than row objects. Formatting and vet passed; race/build were skipped. The fixture now uses `[]json.RawMessage` in `6fe97f0...`.
- For exact SHA `6fe97f0...`, Go CI #47504523146 is in progress (both Go 1.26.x and 1.27.x jobs); Mobile bindings CI #47504523114 is pending. No final test, Android AAR, iOS XCFramework or paired artifact-verifier result is claimed. No local Go toolchain checks were run.
- Previous code/test SHA `53f3a91e529480f7cfef15fb4542fe4bc0230cbd` has exact-SHA Go CI #47503867543 completed/success (Go 1.26.x and 1.27.x; module verify, format, vet, tests, race, build success; Go 1.26 API-baseline step skipped by policy and Go 1.27 passed) and Mobile CI #47503867572 completed/success (Android AAR, iOS XCFramework and paired uploaded-artifact re-verification all success). These results do not cover `6fe97f0...`.
- Next: verify every job for `6fe97f0...`; repair any failure using the actual job logs. Continue the M2 auxiliary parser audit for typed slices decoded before count checks, adding oversized-malformed and exact-limit regression coverage.
- Remaining gates: independent M2 carry-forward/M3/M4 review, independent SignRequestV3 oracle, live upstream and authorized media/DRM validation, low-resource measurements, M5 integration, root LICENSE/legal decisions, physical-device acceptance and explicit stable-release authorization. No stable tag or Release is authorized.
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
