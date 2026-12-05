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
- **M4:** Current code/test SHA 3d0352d21ca58c444113554d37e921ced9e19bb4 passed Go 1.26/1.27, Android AAR, iOS XCFramework and paired artifact verification. The verifier checked artifact manifests, source/workflow provenance, module sums and public API snapshots. This is not physical-device acceptance.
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
