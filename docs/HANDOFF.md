# 当前接力摘要 — 2026-12-05（Passport Multi identity refresh failure）

**当前代码/测试 SHA：** [`e17bef9023695fc590cc598e7f1e41ab92019be8`](https://github.com/xiaobei206/beixiaoguo-core/commit/e17bef9023695fc590cc598e7f1e41ab92019be8)。当前代码变更均为测试增量，没有生产源码、公开 Go/mobile API、依赖、绑定或发布资产修改。

## 本轮实际审查与开发

- 本轮开始重新读取并遵守 `docs/GPT_HANDOFF_PROMPT.md`、`AGENTS.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md)，并检查 `README.md`、`docs/PROJECT_CHARTER.md`、`docs/TESTING.md`、Makefile、Go/Mobile workflows、main、近期提交与精确 SHA Actions。
- 代码提交 [`08d67ffa23ef5b450558bda0dbd042117fa447df`](https://github.com/xiaobei206/beixiaoguo-core/commit/08d67ffa23ef5b450558bda0dbd042117fa447df) 新增 `TestV103DynamicRouteUnavailableHTTPAdvancesToMulti`，对 Dynamic HTTP 404/405 做 table-driven fake transport 测试，断言 adapter 显式 endpoint-unavailable 分类、HTTP status、VideoTab → Single → Dynamic → Multi 路线顺序、Multi H.264 stream 选择及共享请求数。
- 检查发现 Passport refresh registration HTTP 503 E2E 此前覆盖 Dynamic；Multi/no-scene Multi 的第二次 110001 与“最多刷新一次”有 fake provider 覆盖，但缺少真实 Passport provider + fake RoundTripper 在这两个路线上的注册失败场景。新增 `TestV103MultiRoutesPassportRefreshRegistrationHTTPFailureIsTerminal`，分别覆盖普通 Multi 和 no-scene Multi：初次 TT-data 注册/激活成功，路线以 110001 拒绝身份，refresh 注册返回 HTTP 503；校验不做第二次 Passport activation、不带旧身份重试、不触发第三次注册或后续路线，保留原始 `CodeDeviceRejected`，诊断记载 HTTP 503 / `PlaybackFailureServer`，请求预算受限且 catalog ProfileStore 字节不变。
- 上述 Passport E2E 使用确定性 synthetic TT-data response 与 fake RoundTripper；它只验证 Core 的请求生命周期和失败语义，不是线上服务 acceptance。现有 Dynamic terminal HTTP、empty/malformed fallthrough、cancel/timeout、request budget、110001 retry、KeyMaterial 所属关系等矩阵已经检查，避免重复新增。
- 原子提交分别为 `08d67ffa...`（Dynamic 404/405）和当前 SHA `e17bef9023695fc590cc598e7f1e41ab92019be8`（Multi/no-scene Passport refresh failure）。当前 main 指向 `e17bef9023695fc590cc598e7f1e41ab92019be8`。
- 当前执行环境未运行本地 Go 工具链；不声称本地 gofmt/vet/test/race/build 通过。所有本轮测试结果按精确 SHA Actions 记载。

## 精确 SHA Actions（`e17bef9023695fc590cc598e7f1e41ab92019be8`）

- Go CI [#47385039330](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47385039330)，已 completed/success。Go 1.26.x job #145223004545 与 Go 1.27.x job #145223004906 均成功通过 release/dependency/API guards、module verify、gofmt、vet、普通 `go test`、race tests 和 build；Go 1.27.x public API baseline success，Go 1.26.x 按 workflow policy skipped。
- Mobile bindings CI [#47385039139](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47385039139)：Android AAR job #145223009104 已 completed/success，包括 gomobile Bind、NOTICE 注入、archive verify、provenance/checksum 和 upload；已上传当前 SHA artifact #15866251314（`beixiaoguo-core-android-aar`，13,047,480 bytes）。iOS XCFramework job #145223008914 仍 queued，iOS artifact 与最终 artifact re-verification 尚未完成；Mobile workflow 整体仍无 success 结论。
- 前一个代码/测试 SHA `08d67ffa23ef5b450558bda0dbd042117fa447df` 的 Go CI #47384206764 已双 Go 版本 success；Android AAR job #145220095187 success 并上传 artifact #15865039744（13,047,933 bytes），但 iOS job 仍 queued。后续 push `e17bef9...` 使前一 SHA Mobile run #47384206869 被取消；这些前序产物与状态不能代替当前 SHA 的 Mobile CI。

## 下一轮最高优先级

1. 继续核对精确 SHA `e17bef9023695fc590cc598e7f1e41ab92019be8` 的 Go 1.26/1.27 普通测试、race、build；失败时读取真实 job log，不凭猜测改代码。
2. 继续核对该 SHA Mobile CI 的 Android AAR、iOS XCFramework 与最终 artifact verifier。只报告该 SHA 实际完成的单端/双端结果，不把前一 SHA 的 Android artifact 记到当前 SHA 名下。
3. Go/Mobile CI 闭环后继续 M3 自动化审查，并固定目标代码 SHA 请求独立 M2 carry-forward / M3 / M4 targeted review。开发者自审与 CI 通过不等于独立审核通过。

## 仍开放的门禁

根 `LICENSE` 及法律/再分发确认、独立 M2/M3/M4 review、M5 consumer-app 集成、真实 upstream acceptance、获授权媒体/DRM 解密、低端设备资源测量、Android/iOS/TV 实机验收和维护者最终签署仍为 PENDING。不创建 stable tag/Release；synthetic fixture / fake transport / CI 不证明线上签名接受、真实 DRM 解密或实机播放。

---

# Mobile CI 状态更新（2026-12-05 00:28 +0800：396f11c）

- 当前代码/测试 SHA 仍为 `396f11c3ea5a3840828f83a4ded64c6f372c5352`。
- 同 SHA Mobile bindings CI [#47375887130](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47375887130)：Android AAR job #145190744291 已 completed/success，并已上传精确 SHA 产物 artifact #15862127685（`beixiaoguo-core-android-aar`，13,042,425 bytes）。该信息证明的是 Android AAR job 和上传步骤，不等于移动 workflow 全部完成。
- iOS XCFramework job #145190745054 截至本次轮询仍 queued，iOS artifact 及最终 Android+iOS artifact verifier 还未完成。Mobile run 整体为 queued/no conclusion；不宣称双平台通过。
- Go CI #47375887138 对同一 SHA 已两版本 completed/success（详见上一节）；该结果没有被此次文档-only 更新替代。
- 下一步继续检查 iOS job 与 verifier；避免源代码 push 中断当前尚未完成的 iOS 任务。若 iOS job 完成且 verifier 成功，立即更新本交接后再继续下一项源码工作。

---

# CI 最终进度（2026-12-05 00:27 +0800：396f11c 精确 SHA）

- 精确代码/测试 SHA [`396f11c3ea5a3840828f83a4ded64c6f372c5352`](https://github.com/xiaobei206/beixiaoguo-core/commit/396f11c3ea5a3840828f83a4ded64c6f372c5352) 的 Go CI [#47375887138](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47375887138) 已 completed/success。Go 1.27.x job #145190736652 与 Go 1.26.x job #145190737201 均 success，guards、依赖/许可证检查、module verify、gofmt、vet、go test、race、build 均成功；Go 1.27 public API baseline success，Go 1.26 按 workflow policy skipped。
- 同 SHA Mobile bindings CI [#47375887130](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47375887130) 仍 queued。Android AAR job #145190744291 最近一次检查正在 Bind Android AAR，iOS XCFramework job #145190745054 queued，artifact verifier 尚未最终执行。因此此时只可声称 Go 双版本全绿，不能声称 Mobile/双平台产物通过。
- `docs/HANDOFF.md` / `docs/ROADMAP.md` 只通过文档路径更新；这两类 Markdown 文件不匹配 Go 与 Mobile workflows 的 `paths` filter，因此不会以 docs-only commit 取消精确 SHA 的运行。
- 下一步继续核对 396f 的 Android、iOS 和 artifact verifier；完成后再继续下一次源码/测试提交，尽量避免用新 push 中断正在执行的移动绑定任务。若绑定队列/runner 长期延迟，可继续只读代码审计，但不虚报状态。

---

# 本轮交接补充（2026-12-05 00:26 +0800：no-scene Multi 解析失败降级）

## 当前代码与变更

- 当前 main 代码/测试 SHA：[`396f11c3ea5a3840828f83a4ded64c6f372c5352`](https://github.com/xiaobei206/beixiaoguo-core/commit/396f11c3ea5a3840828f83a4ded64c6f372c5352)，提交 `test: cover no-scene Multi parse fallback`。只修改 `playback_test.go`，无生产源码、公共 Go/mobile API、依赖、绑定或发布变更。
- 新增 `TestPlaybackNoSceneMultiParseFailureAdvancesToLegacy`，覆盖普通 Multi 解析成功但因 HEVC 不支持无法选用，随后 no-scene Multi 响应解析失败，resolver 再向 Legacy 降级；检查 no-scene parse failure diagnostics、route call 顺序，以及最终 Playback/Selection 只携带 Legacy stream 的 KeyMaterial，不会残留前一路线 KeyMaterial。
- 前序测试提交 [`c8f1e3f931cf6f2acee22965123b48713a0b6bb0`](https://github.com/xiaobei206/beixiaoguo-core/commit/c8f1e3f931cf6f2acee22965123b48713a0b6bb0) 已新增 `TestPlaybackNoSceneMultiSelectionDoesNotLeakKeyMaterialFromMulti`，覆盖普通 Multi 的合法但不兼容 stream 转到 no-scene Multi 后 KeyMaterial 所属关系。该 SHA 的 Go CI #47375426755 已双版本 success；Mobile CI #47375426793 因后续 push 取消，Android AAR 曾 success，但 iOS 与 verifier 未全部完成。

## 最新 SHA 的实际 Actions 状态（第一次查询）

- 精确 SHA `396f11c3ea5a3840828f83a4ded64c6f372c5352` 的 Go CI [#47375887138](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47375887138) 查询时为 `in_progress`；Go 1.26.x / 1.27.x jobs 正在执行测试和 race/build 流程，不能把早期运行中的状态称为通过。
- 同 SHA Mobile bindings CI [#47375887130](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47375887130) 查询时为 `queued`，Android、iOS 和 artifact re-verification 尚无最终结论。
- 未在本执行环境运行本地 Go 命令；不声称本地 gofmt/vet/test/race/build 通过。也未执行 live upstream、授权媒体/DRM 解密、消费端集成或 Android/iOS/TV 实机测试。

## 下一步

1. 继续查询当前 SHA `396f11c3ea5a3840828f83a4ded64c6f372c5352` 的 Go CI 两个版本以及 Mobile Android、iOS、artifact verifier。若失败，下载对应 job log，按实际失败做最小原子修复并重新验证新 SHA。
2. 在 CI 结果允许后继续自动化审计 no-scene Multi 的 endpoint-unavailable / parse-error 语义、Dynamic terminal HTTP/cancel/budget 的终止性，以及跨路线受保护 stream 的 KeyMaterial 所有权。先检查现有覆盖再补缺口。
3. 固定一个完整通过相关 Go/Mobile CI 的代码 SHA 后，请独立 Reviewer 重审 M2 carry-forward 和 M3/M4 适用边界；开发者自审不等于独立审核。
4. 根 LICENSE/法律确认、独立 M2/M3/M4 review、M5 consumer integration、live upstream/授权 DRM、低端设备测量及 Android/iOS/TV 实机验收继续 PENDING；不创建 stable tag/Release。

---

# CI 结果校正（2026-12-05 00:24 +0800：c8f1e3f 精确 SHA）

- 对代码/测试 SHA [`c8f1e3f931cf6f2acee22965123b48713a0b6bb0`](https://github.com/xiaobei206/beixiaoguo-core/commit/c8f1e3f931cf6f2acee22965123b48713a0b6bb0)，Go CI [#47375426755](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47375426755) 已 completed/success。Go 1.26.x job #145189122670 与 Go 1.27.x job #145189123268 均 success；两个版本的依赖/许可证 guard、格式、vet、test、race、build 均成功。Go 1.26 public API baseline 按 workflow policy skipped；Go 1.27 baseline success。
- 同 SHA Mobile bindings CI [#47375426793](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47375426793) 截至本次复核仍 queued。Android AAR job #145189132573 已 completed/success；iOS XCFramework job #145189131685 仍 queued，artifact re-verification job 尚未出现。因此只可报告 Android AAR 成功，不能报告 Mobile workflow、iOS 或 artifact verifier 通过。
- 本记录更正前一节在 Go CI 尚未最终完成时的快照；上一节作为其当时查询时间的历史记录保留。代码/测试 SHA 仍是 c8f1e3f，不以 docs-only 更新 SHA 冒充源码测试 SHA。
- 下一步先持续核查同 SHA 的 iOS XCFramework 与 artifact verifier 最终结果；若队列未完成，可继续独立静态审计，但不要把排队或已有 Android 单端结果写成双端成功。随后继续 no-scene Multi parse-error/Legacy advancement 的针对性回归覆盖，并在固定代码 SHA 后请求独立 M2/M3/M4 targeted review。

---

# 本轮交接补充（2026-12-05 00:22 +0800：no-scene Multi KeyMaterial 隔离）

## 当前精确状态

- 本轮开始时重新核对 `docs/GPT_HANDOFF_PROMPT.md`、`AGENTS.md`、`README.md`、`docs/PROJECT_CHARTER.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md`、`docs/REVIEW_PROCESS.md`，并检查 main、近期提交、Makefile 和实际 Actions。
- 本轮代码/测试提交：[`c8f1e3f931cf6f2acee22965123b48713a0b6bb0`](https://github.com/xiaobei206/beixiaoguo-core/commit/c8f1e3f931cf6f2acee22965123b48713a0b6bb0)，提交说明 `test: isolate no-scene Multi stream key material`。本轮只改 `playback_test.go`，没有修改运行时代码、公开 Go/mobile API、依赖、绑定或发布资产。
- 新增 `TestPlaybackNoSceneMultiSelectionDoesNotLeakKeyMaterialFromMulti`：普通 Multi V5 返回合法但设备不支持的受保护 HEVC stream，resolver 必须记录 `PlaybackFailureNoCompatibleStream`，随后选用 no-scene Multi 的 H.264 stream。测试明确比较两条路线的 wrapped KeyMaterial、最终 Playback/Selection 所属 stream、诊断和请求顺序，防止未选中的 Multi 候选的密钥材料泄漏到后续路线。
- 截至查询时，精确 SHA `c8f1e3f931cf6f2acee22965123b48713a0b6bb0` 的 CI 已实际触发，但未完成：
  - Go CI [#47375426755](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47375426755)：Go 1.26.x job #145189122670 与 Go 1.27.x job #145189123268 均 in progress。依赖/许可证/API guards、module verify 和 gofmt 已成功；vet 正在执行；test、race、build 尚 pending。Go workflow 不能称通过。
  - Mobile bindings CI [#47375426793](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47375426793)：Android AAR job #145189132573 正在安装 SDK/NDK，iOS XCFramework job #145189131685 queued，artifact verifier 尚未开始/产生结果。Mobile workflow 不能称通过。
- 前一个代码/测试 SHA `0d30cc6edb63e57799efc68d1876e752799cb871` 的 Go CI #47374147601 已 completed/success；同 SHA Mobile CI #47374147669 中 Android job #145184655627 success，但 iOS job #145184656275 当时仍 queued，未看到 artifact verifier 最终结果。不可把 Android 单端成功说成 Mobile 全绿。
- 更早 Passport refresh registration HTTP 503 测试 SHA `0a9beaef12d933fa0d60ba755a009216d6b07455` 的 Go CI #47370391262 两个 Go 版本均 success；Mobile CI #47370391280 的 Android job #145171437092、iOS job #145171437599 和 artifact verifier #145179016576 均 completed/success。此证据仅覆盖该旧 SHA。
- 本执行环境未运行本地 Go 命令；本轮不声称本地 gofmt/vet/test/race/build 成功。测试和绑定验证目前依靠对应精确 SHA 的 GitHub Actions。
- 未运行真实上游、授权媒体/DRM 解密、消费端应用集成或 Android/iOS/TV 实机验证。

## 本轮审查结论与下一步

- 现有 fallback selection-miss KeyMaterial 隔离测试与本轮 no-scene Multi 路线测试是两个不同场景；后者专门覆盖已成功解析但因 codec 能力未被选择的普通 Multi 候选跨路线边界。
- 最高优先级是继续轮询精确 SHA `c8f1e3f931cf6f2acee22965123b48713a0b6bb0` 的 Go 1.26/1.27、Android AAR、iOS XCFramework 和 artifact verifier；对失败 job 查看实际日志后做最小原子修复。不要以旧 SHA 的结果替代。
- CI 完成后继续 M3 自动化审计，重点审查 no-scene Multi 的 endpoint-unavailable/parse-error 分支、Dynamic terminal error/refresh terminality，以及受保护 stream 的 KeyMaterial 与 Selection 的一致性。只在确认缺少覆盖时补测试，避免重复建立已有 Series secondary metadata 或 Passport refresh tests。
- 固定代码 SHA 后安排独立 Reviewer 针对 M2 carry-forward 与 M3/M4 适用范围复审；开发者自查不能代替独立审核。
- 根 LICENSE/法律确认、独立 M2/M3/M4 review、M5 consumer integration、真实上游/授权媒体/DRM、旧设备资源测量和 Android/iOS/TV 实机验收仍为 PENDING；不创建 stable tag/Release。

---

# CI 最终轮询补充（2026-12-05 00:05 +0800）

- 精确代码 SHA `0a9beaef12d933fa0d60ba755a009216d6b07455` 的 Go CI #47370391262 已 completed/success：Go 1.26.x 与 1.27.x 的依赖/格式/vet/test/race/build 全部成功（1.26 API baseline 按 workflow policy skip）。
- 同 SHA Mobile CI #47370391280：Android AAR job 已 completed/success，Bind、archive verify、upload 成功；iOS XCFramework job 在最后一次轮询仍 queued，artifact re-verification 未完成。因此 Mobile CI 整体仍 pending，不能声称 Android+iOS 全部成功。
- 新增 Passport HTTP 503 E2E 已获 Go 双版本全套自动测试验证；无本地 Go 测试。后续继续轮询 iOS 与 verifier，再开展下一项自动化审计。

---
# CI 进度补充（2026-12-05 00:04 +0800，代码 SHA 0a9beaef）

- 精确代码 SHA `0a9beaef12d933fa0d60ba755a009216d6b07455` 的 Go CI #47370391262：Go 1.26.x 与 Go 1.27.x 的 dependency inventory、API baseline（1.26 按策略 skip）、module verify、gofmt、vet、普通 go test 均 success；两版本 race tests 当时仍 in_progress，build 尚 pending。故 Go CI 尚未最终完成。
- 同 SHA Mobile bindings CI #47370391280：Android AAR 已进入 gomobile Bind 阶段；iOS XCFramework job 仍 queued；尚无 artifact verifier 结果。Mobile CI 不可标记通过。
- 初始测试 SHA `5f3332360fa25fe403de41659b92d935d89fc397` 的 Go run #47370300931 最终 failure 原因已由日志确认仅为 gofmt 多一空行；对应 Mobile run #47370300952 被后续提交取消。格式修复提交为 `0a9beaef...`，其后续 CI 是本节唯一有效候选验证。
- 当前 main 文档提交指针：HANDOFF 更新后以 GitHub 返回的 SHA 为准；代码/测试 SHA 仍为 `0a9beaef...`。本地测试未执行。

---
# 最新交接补充（2026-12-05 00:02 +0800：Passport refresh registration HTTP failure E2E）

## 本轮实际工作
- 复核当前 main、GPT_HANDOFF_PROMPT、AGENTS、README、PROJECT_CHARTER、HANDOFF、ROADMAP；本轮只改 Core 仓库。
- 最新代码/测试提交：`0a9beaef12d933fa0d60ba755a009216d6b07455`（`style: format Passport refresh failure test`）。前一实现提交 `5f3332360fa25fe403de41659b92d935d89fc397` 新增 `TestV103DynamicPassportRefreshRegistrationHTTPFailureIsTerminal`，使用真实 `passportMiniReelIdentityProvider`、合成 TT-data 注册响应与 fake RoundTripper，覆盖 Dynamic 110001 后刷新注册 HTTP 503。
- 测试断言覆盖：最终错误保留 `CodeDeviceRejected`；Passport 注册总计两次（初次成功、刷新失败）；激活仅一次；Dynamic 仅一次；失败刷新不以旧身份重试、不触发第三次注册/激活；`identity_refresh` diagnostics 记录 transport failure；catalog ProfileStore 原始字节不变；请求序列与 operation request budget 精确匹配。
- 首次实现 SHA `5f333236...` 的 Go CI #47370300931 因唯一 gofmt 空行差异失败（Go 1.27.x fmt-check）；Mobile CI #47370300952 随主线后续提交被取消。失败已按日志修复，不计通过。
- 格式修正后的精确 SHA `0a9beaef12d933fa0d60ba755a009216d6b07455`：Go CI #47370391262、Mobile bindings CI #47370391280 已实际创建。最近一次查询时 Go 1.26.x/1.27.x 均 in_progress（1.27 已通过格式检查，进入 vet）；Android AAR in_progress，iOS XCFramework queued；尚无任何该 SHA 的最终 CI 全绿结论，后续必须继续核验各 job 与 artifact verifier。
- 本环境未执行本地 Go 命令；不能声称本地 gofmt/test/race/vet/build 通过。此前 445 SHA 的 Go/Mobile CI #47368019606/#47368019643 均成功，但它们不替代本次 0a SHA 的验证。

## 下一步
1. 继续检查精确 SHA `0a9beaef12d933fa0d60ba755a009216d6b07455` 的 Go 双版本和 Mobile Android/iOS/artifact verifier；若失败，读取具体 job log 并原子修复。
2. 检查新增 E2E 的行为断言是否与真实 provider HTTP status 处理及 diagnostics 一致；任何失败优先按 CI 证据修正，不降低断言强度。
3. 随后请求独立 Reviewer 固定当前代码 SHA 复审 M2 carry-forward 与 M3/M4 范围。开发者自查不等于独立审核。
4. 继续自动化审计 M3 Dynamic 错误/终止语义、DRM-KeyMaterial 不变量和 no-scene Multi fallback；不重复实现已覆盖的 series secondary metadata。
5. Root LICENSE/法律确认、M2/M3/M4 独立审核、M5 consumer integration、live upstream/授权媒体/DRM、旧设备测量及 Android/iOS/TV 实机验收仍 PENDING；不创建 stable tag/Release。

---
# 最新交接补充（2026-12-05 00:00 +0800：445 SHA 全部 CI 复核）

> 当前 main 文档 HEAD（本次开始时）：d8bddf51f2805671e8493ed5dce78d806215ba8e。当前最新代码/测试 SHA：445eb026606e9b5493ecd9537f4831718be1b34e。两者不同：d8bddf 是 docs-only handoff checkpoint，其父提交为 c4fa822；代码/测试 SHA 仍为 445eb026。

## 本轮重新核实

- 重新读取 GPT_HANDOFF_PROMPT、AGENTS、README、PROJECT_CHARTER、HANDOFF、ROADMAP、REVIEW_PROCESS；检查 main、最近提交和代码树。
- 精确代码 SHA `445eb026606e9b5493ecd9537f4831718be1b34e` 的 Go CI run #47368019606：Go 1.26.x job #145163021863 与 Go 1.27.x job #145163021484 均 completed/success。
- 同一精确 SHA 的 Mobile bindings CI run #47368019643：Android AAR job #145163022014、iOS XCFramework job #145163021424、artifact re-verification job #145167352889 均 completed/success。故该 SHA 的 Go/Mobile CI 全部通过；不将此前 pending 状态继续沿用。
- 本轮没有修改运行时代码，也没有本地 Go 1.26+ 工具链，因此未执行本地 gofmt/vet/test/race/build；以上仅为精确 SHA GitHub Actions 证据。
- 失败历史保留：前序 SHA `f106617...` 的 Go CI #47367430636 曾因测试断言逻辑矛盾失败，已由 445 SHA 修复；不计入当前通过结果。

## 发现的交接描述差异

- `playback_v103_identity_routes_test.go` 已有 `TestV103PlaybackKeepsRejectedIdentityFailureWhenRefreshFails`，覆盖注入式 provider 返回通用错误时的 refresh failure、原始 `CodeDeviceRejected`、不以旧身份重试、diagnostics 和 ProfileStore 隔离。
- 但 HANDOFF 指定的下一项更窄：真实 `passportMiniReelIdentityProvider` 在 Dynamic 110001 后，注册 HTTP 请求自身返回非 2xx 的 fake-transport E2E。该路径仍未在已检查的测试中看到；不能把通用 provider 注入失败测试描述成真实 Passport registration HTTP failure 覆盖。
- ROADMAP 的 M3 总览曾笼统写“refresh failure”已有自动化覆盖，需按上述边界理解；真实 Passport 注册/激活失败的 wire-level 端到端场景仍是明确的自动化缺口。

## 下一轮最高优先级

1. 新增真实 Passport provider + Dynamic 110001 + refresh registration 非 2xx 的 fake-transport E2E；断言仅一次刷新注册、刷新失败后不 activation、不复用被拒绝身份、不再请求 Dynamic、最终保留 `CodeDeviceRejected`、记录 `identity_refresh` failure diagnostics、catalog ProfileStore 原始字节不变。
2. 对新增测试 SHA 查询 Go 1.26/1.27 与 Mobile Android/iOS/artifact verifier 全部实际状态；失败按日志修复。
3. 随后请求独立 Reviewer 固定 SHA 复审 M2 carry-forward 与 M3/M4 范围。开发者自查不等于独立审核。
4. Root LICENSE/法律、M2/M3/M4 独立审核、M5 consumer integration、live upstream/授权媒体/DRM、旧设备测量及 Android/iOS/TV 实机验收继续 PENDING；不创建 stable tag/Release。

## 本轮交付边界

- 本轮只完成远程源码/文档核对与精确 SHA CI 复核；没有代码改动，没有新 commit。
- 下一轮代码任务已具体化为 Passport refresh registration HTTP 非 2xx E2E，不重复实现已存在的通用 provider failure 测试。

---

# 最新交接补充（2026-12-04 23:50 +0800：Dynamic terminality 与 CI 复核）

> 当前代码/测试 SHA：`445eb026606e9b5493ecd9537f4831718be1b34e`。本段优先于下方历史记录；文档 HEAD 以本次追加提交为准。

## 本轮事实复核

- 已重新读取 `docs/GPT_HANDOFF_PROMPT.md`、`AGENTS.md`、`README.md`、`docs/PROJECT_CHARTER.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md`、`docs/REVIEW_PROCESS.md`，并核对 Client 生命周期实现、ADR-0023、Passport identity provider/cache 与 Dynamic route 测试。
- 最新可确认的代码/测试 checkpoint 为 `445eb026606e9b5493ecd9537f4831718be1b34e`（`test: assert Dynamic rejection terminality`）。该提交修正第二次 Dynamic 110001 终止性测试的自相矛盾断言，明确要求返回 `CodeDeviceRejected`，并断言最多两次 Passport 注册/激活。
- 对精确 SHA `445eb026606e9b5493ecd9537f4831718be1b34e` 查询实际 Actions：
  - Go CI run `47368019606` completed/success；Go 1.26.x job `145163021863` 与 Go 1.27.x job `145163021484` 均成功，release/dependency/API guard、module verify、gofmt、vet、test、race、build 均通过。
  - Mobile bindings CI run `47368019643` 在本轮查询时仍 in_progress；Android AAR job `145163022014` completed/success；iOS XCFramework job `145163021424` 正在执行，artifact re-verification 尚未完成。**当前不能宣称该 SHA 的 Mobile CI、iOS 产物或 artifact verifier 全部通过。**
- 较早代码 SHA `5bccc4a37f0c04c67d8cadc3f34cacb41ab1ae06` 的 Go CI `47364996655` 与 Mobile CI `47364996705`（Android、iOS、artifact verifier）确实全部 success，但它们不替代 `445eb026...` 的精确 SHA 结果。
- 源码复核确认 Client lifecycle 已有实现与 ADR-0023：Client.Close 幂等关闭、取消已接纳 operation、拒绝新 operation；operation context 延续到未关闭 response body；body EOF/Close/timeout/Client.Close 共用一次性 cleanup。此项不再作为“尚未实现”的任务。真实服务、设备行为仍不由单测/CI证明。
- 本轮没有本地 Go 1.26+ 工具链；未执行本地 gofmt、go test、race、vet、build 或 gomobile。没有把 GitHub Actions 结果冒充本地测试，也没有修改运行时代码。
- MiniReel Passport 测试使用合成 TT-data 加密响应和 fake RoundTripper；不证明 live registration/activation、真实 110001 根因、授权 DRM/Spade 解密或持续媒体播放。

## 当前代码审查结论

- Dynamic 路线首次 110001 后使用真实 Core Passport provider 进行一次身份刷新并同路线重试的 E2E fixture 已覆盖；第二次 110001 后不再第三次注册的终止性测试已修复。
- 最新下一项自动化缺口仍是：Passport provider 在 Dynamic route 触发刷新后，**刷新注册请求本身返回非 2xx/失败**时的端到端覆盖。应验证不使用已拒绝身份再次请求、不执行不应发生的激活/第三次注册、保留原始稳定错误码并记录 `identity_refresh` diagnostics，且 catalog `ProfileStore` 不变。先检查当前测试是否已有等价覆盖，避免重复。
- Client lifecycle 已在 `client.go`、`client_lifecycle_test.go` 与 ADR-0023 中实现；后续仅在发现明确测试缺口时补强，不重复设计/实现。
- 系列详情 `secondary_infos`、subtitles/right-text、platform、age gate、counters 与 `CatalogNovel` 已有共用单条/批量 parser 和边界测试，不重复建模。

## 下一轮最高优先级

1. 先重新查询精确 SHA `445eb026606e9b5493ecd9537f4831718be1b34e` 的 Mobile bindings run `47368019643`，直到 Android、iOS XCFramework、artifact re-verification jobs 都有最终状态；若失败，读取 job logs 并修复。
2. 检查 Passport refresh-registration failure 是否已被现有 `playback_v103_identity_routes_test.go` 覆盖；若没有，新增独立 fake-transport E2E 测试，覆盖刷新注册非 2xx、错误码保留、diagnostic、请求次数与 ProfileStore 隔离。
3. 该测试切片完成后，对新精确 SHA 查询 Go 双版本与 Mobile 双平台/产物复验；任何失败按真实日志修复，保留失败记录。
4. 固定当前 SHA 请求独立 Reviewer 定向复核 M2 carry-forward 与 M3/M4 范围；开发者自审不替代独立审核。
5. Root LICENSE/依赖法律确认、独立审核、M5 consumer integration、live upstream/授权媒体/DRM、Android/iOS/TV 实机与旧设备资源测量继续 PENDING；不创建 stable tag/Release。

## 本轮交付边界

- 本轮完成当前代码 SHA、Go/Mobile Actions job 状态与 Client lifecycle 已实现事实的复核。
- 无运行时代码改动；本 HANDOFF 更新为 docs-only 原子提交。文档提交 SHA 以 GitHub update_file 返回值为准。
- 不将精确 SHA `445eb026...` 的 Mobile workflow 进行中状态写成通过；待下一轮继续核验。

---

# 最新交接补充（2026-12-04：Dynamic second-rejection test assertion fix）

> 当前代码/测试 SHA：`445eb026606e9b5493ecd9537f4831718be1b34e`。

- 接手时重新核对 `main`、GPT_HANDOFF_PROMPT、AGENTS、README、PROJECT_CHARTER、HANDOFF、ROADMAP、REVIEW_PROCESS 与 M6 readiness。当前 main 原先为 `f106617b09d74304e4f7013a55a586dbcedc7a31`，最新提交为本补充记录的代码测试提交。
- 精确 SHA `f106617...` 的 Go CI #47367430636 双版本均在 `go test ./...` 失败，失败用例为 `TestV103DynamicRouteDoesNotReregisterAfterRefreshedIdentityIsRejected`。失败原因是测试先把预期的 `CodeDeviceRejected` 当作错误 Fatal，再紧接着断言同一 err 必须非 nil，逻辑自相矛盾；不是生产代码或 Go vet 问题。已改为断言 ResolvePlayback 必须失败且 `ErrorCodeOf(err)==CodeDeviceRejected`。
- 修复提交：`445eb026606e9b5493ecd9537f4831718be1b34e`（`test: assert Dynamic rejection terminality`）。
- 精确 SHA Go CI #47368019606：Go 1.26.x job #145163021863 与 Go 1.27.x job #145163021484 均 completed/success；release/dependency/API guards、module verify、gofmt、vet、go test 均通过。此时 Mobile bindings CI #47368019643 尚 queued；不得把前一 SHA `f106617...` 的 Mobile CI #47367430720 success 当作 445 SHA 的验证。后续须重新核查 #47368019643 的 Android、iOS 与 artifact verifier。
- 失败记录保留：#47367430636（f106617）Go 1.26/1.27 test failure；同 SHA Mobile #47367430720 success。先前 #47367249115、#47367066193 等历史失败不因本次修复而删除。
- 本轮没有本地 Go 测试（本地 Go 1.23.2 低于仓库 Go 1.26+）；没有真实 Passport/live-service、授权媒体/DRM 或设备测试。所有 Passport 注册响应与业务码仍是 synthetic fake transport。
- 下一步最高优先级：核实 445 SHA Mobile CI 完整结果；随后补充真实 Core Passport provider 在 Dynamic 110001 后刷新注册返回非 2xx 的端到端覆盖，断言不激活/不重试旧身份、保留原始 `CodeDeviceRejected`、记录 `identity_refresh` diagnostics、ProfileStore 不变。再固定 SHA 请求独立 Reviewer 重审 M2 carry-forward 与 M3/M4。
- M2/M3/M4 独立审核、live upstream/授权 DRM、M5 consumer integration、Root LICENSE/法律审批、旧设备资源测量与 Android/iOS/TV 实机验收仍为开放门禁；不创建 stable Release。

---

# 最新交接补充（2026-12-04：Dynamic Passport terminality compile correction）

> 当前代码/测试 SHA：`f106617b09d74304e4f7013a55a586dbcedc7a31`。

- 精确 SHA `00d36f1...` 的 Go CI #47367249115 再次在 Go 1.26/1.27 vet 失败：`_, err := client.ResolvePlayback(...)` 在同一函数中重复短变量声明，报 no new variables。已修正为赋值 `_, err = ...`，提交 `f106617b09d74304e4f7013a55a586dbcedc7a31`。之前三个 vet 问题与修复链均在前一补充段落记录。
- 截至本记录，GitHub 尚未返回 f106617b 的 push workflow run；需要下一轮重新查询并确认 Go + Mobile workflow 的精确 head SHA 与 jobs，不得把前一 SHA 的失败/构建结果当成当前 SHA 结果。
- 新测试的目标仍是实际 Passport provider + encrypted synthetic registration response + Dynamic same-route retry；第二次 110001 后必须停止，不再注册第三个身份。尚未得到该新增测试的 Go vet/test/race 通过证据。
- 下一步最高优先级：核实 f106617b Actions；若通过，继续补 Passport refresh registration failure E2E。若失败，按日志继续修复，记录每个失败 SHA。

---

# 最新交接补充（2026-12-04：Dynamic Passport terminality follow-up）

> 当前代码/测试 SHA：`00d36f134817410e04c1a31acb3d3584c0189f01`。

- 当前新增测试 `TestV103DynamicRouteDoesNotReregisterAfterRefreshedIdentityIsRejected` 使用真实 Core Passport provider 与合成加密注册响应，验证刷新后的 Dynamic 身份再次收到 110001 后终止，不会第三次注册。前两轮 CI 已发现并修复测试自身静态问题：SHA 4883209 的 vet 报 `PlaybackResolution` 值类型不可与 nil 比较；SHA 380b9ce 的 vet 报 `successBody` 未使用；SHA e4a9764 的 vet 报 `resolution` 未使用。对应修复为 380b9ce、e4a9764、00d36f1，失败记录保留，均不计通过。
- 精确 SHA `00d36f1...` Go CI #47367249115（Go 1.26 job #145160281581、Go 1.27 job #145160281842）当前 in_progress；Mobile bindings CI #47367249082 已创建但 job 列表尚未可用。尚无通过结论。
- 下一步先检查这两个精确 SHA workflows；若再失败，按日志修复。通过后继续 Passport provider refresh registration failure 端到端测试，再请求独立 M2/M3/M4 targeted review。
- 本轮未执行本地 Go 测试（本地 Go 1.23.2 低于仓库 Go 1.26+）。所有 Passport、业务码及媒体响应均为 synthetic fake transport；live upstream、授权 DRM、持续播放和实机仍未验证。

---

# 当前交接补充（2026-12-04：Dynamic Passport terminality test iteration）

> 当前代码/测试 SHA：`e4a97646f188c567fecc7a8ca35ffdb6bd998786`。

- 在 `488320902ba2cb8ac7035a76e88e5cca53654ff6` 新增 Dynamic 第二次 110001 终止性测试后，真实 Actions 连续发现两个静态问题并已逐一修复：#47366693161 的 Go 1.26/1.27 vet 报值类型 `PlaybackResolution` 不可与 nil 比较；#47366903076 再报克隆测试遗留未使用的 `successBody`。修复提交分别为 `380b9ce434de4447008b19a6380e946b6bd0f8f2`、`e4a97646f188c567fecc7a8ca35ffdb6bd998786`。两组失败均如实保留，不计为通过。
- 当前精确 SHA `e4a97646...` 的 Go CI #47367066193（Go 1.26 job #145159622804、Go 1.27 job #145159623418）正在运行；Mobile bindings CI #47367066019 已创建但 job 列表尚未返回。尚无当前 SHA 通过结果。
- 测试逻辑：真实 Core Passport identity provider 使用 synthetic TT-data 加密响应；初次注册与刷新注册均成功并激活，但 Dynamic 对两个身份均返回合成 110001。预期 ResolvePlayback 返回错误、注册/激活仅各两次、Dynamic 仅两次，禁止第三次注册/旧身份重用，catalog ProfileStore 字节保持不变。
- 本地 Go 1.23.2 低于仓库 Go 1.26+，本轮未声称本地 Go 测试通过。所有 Passport 响应和媒体仍为 synthetic fake transport；真实服务、授权 DRM、持续播放和实机均未验证。
- 下一轮：先核查 #47367066193 与 #47367066019 的所有 jobs 和 verifier；修复当前 SHA 任何失败。随后增加 Passport provider 刷新注册失败时的端到端错误/diagnostic 覆盖，最后固定 SHA 请求独立 Reviewer 审核 M2 carry-forward 及 M3/M4 范围。

---

# 当前交接补充（2026-12-04：Dynamic second-rejection vet correction）

> 当前代码/测试 SHA：`380b9ce434de4447008b19a6380e946b6bd0f8f2`。

- 在 `488320902ba2cb8ac7035a76e88e5cca53654ff6` 新增的真实 Passport provider Dynamic 第二次 110001 终止性测试，首次 Go CI #47366693161 的 Go 1.26/1.27 vet 均失败：测试将值类型 `PlaybackResolution` 与 nil 比较。已按实际类型契约移除无效断言，修复提交为 `380b9ce434de4447008b19a6380e946b6bd0f8f2`。这次失败不隐瞒，也不计作测试通过。
- 修复 SHA 精确 Actions：Go CI #47366903076（当前 in_progress）；Mobile bindings CI #47366902957（当前 pending）。此前 #47366693131 的 iOS job 被后续 push 取消，Android 仍运行但不覆盖修复 SHA。当前没有该修复 SHA 的 CI 通过结论。
- 本轮测试断言核心范围不变：实际 Passport provider 注册/解密/激活链路、首次和刷新身份两次 Dynamic 110001、恰好两次注册与激活、恰好两次 Dynamic 请求、ProfileStore 不变。
- 下一步：检查 #47366903076 与 #47366902957 所有 jobs；若出现新的 vet/test/build 失败，按日志修复并继续精确 SHA 验证。随后补真实 Passport provider 刷新注册失败端到端场景，并请求独立 Reviewer 针对固定 SHA 复核。

---

# 当前交接

# 当前交接补充（2026-12-04：Dynamic Passport second-rejection terminality）

> 本轮代码/测试 SHA：`488320902ba2cb8ac7035a76e88e5cca53654ff6`。本段优先于下方历史交接快照；后续仅文档提交不改变代码/测试 SHA。

- 接手时核实 main 文档 HEAD `68b4beb407beca05d5e5e1d3d972bb04dc0c3ace`，最近代码/测试 SHA `5bccc4a37f0c04c67d8cadc3f34cacb41ab1ae06`；读取 GPT_HANDOFF_PROMPT、AGENTS、HANDOFF、ROADMAP、README、PROJECT_CHARTER、REVIEW_PROCESS、INDEPENDENT_REVIEW_PROMPT 及 Dynamic 迁移档案。当前提交只增加测试文件，无生产代码/API/依赖/绑定变化。
- 新增 `TestV103DynamicRouteDoesNotReregisterAfterRefreshedIdentityIsRejected`：复用真实 Core Passport provider、TT-data 加密注册响应、激活、V103 signer 和 Dynamic route fake-transport 全链路；初始身份和唯一一次刷新后的身份均收到合成 110001。断言 ResolvePlayback 失败、Passport 注册/激活严格为 2/2、Dynamic 请求严格两次、无第三次身份注册、ProfileStore 原始字节不变。
- 提交：`488320902ba2cb8ac7035a76e88e5cca53654ff6`（`test: stop Dynamic passport refresh after second rejection`）。
- 精确 SHA Actions：Go CI run #47366693161（Go 1.26.x job #145158293613、Go 1.27.x job #145158293189）与 Mobile bindings run #47366693131（Android job #145158295338、iOS job #145158294586）已创建；本次交接写入时均 in_progress，**不计为通过**。尚未查询到完成的 artifact verifier。
- 本地 Go 1.23.2 低于仓库 Go 1.26+ 要求；本轮未执行本地 Go 测试。真实 Passport/live service、授权媒体/DRM、实机行为仍未验证。
- 未完成：真实 Passport provider 刷新阶段失败（注册失败/激活失败）时的端到端原始错误保留与诊断覆盖；M2-RR-P2-01/02/03 及 M3/M4 独立审核；M5 consumer integration；LICENSE/法律审批及真实上游/授权媒体/设备验收。
- 下一轮：先检查上述精确 SHA Go/Mobile job 和 artifact verifier；修复任何真实失败。随后补 Passport refresh registration failure 的端到端测试，明确断言拒绝身份不会被再次使用、不会第三次注册、原始错误语义与 diagnostics 保留。之后固定 SHA 交独立 Reviewer 做 targeted re-review，不由开发会话自签 PASS。
（2026-12-04：Passport encrypted response / Dynamic 110001 end-to-end）

> 当前 main 代码/测试 SHA：5bccc4a37f0c04c67d8cadc3f34cacb41ab1ae06。后续文档提交如产生新 SHA，只改变交接/路线/README，不改变本代码/测试 SHA；请分别记录代码验证 SHA 与文档 HEAD。

## 本轮接手与范围

- 本轮首先读取 docs/GPT_HANDOFF_PROMPT.md，并检查 AGENTS.md、docs/HANDOFF.md、docs/ROADMAP.md、README、M6 readiness、独立审核流程、当前 main、GitHub Actions run/job/log 与相关实现。
- 仅写入 xiaobei206/beixiaoguo-core 的 main。OpenHongguo 与 lvguo-core 只作只读参考；没有更改外部仓库，没有复制 GPL-3.0 源码或增加运行时依赖。
- 本地可用 Go 1.23.2 低于仓库 Go 1.26+ 要求；没有将本地 Go test、race、vet、gofmt 或 build 记作通过。验证证据来自精确 SHA 的 GitHub Actions。

## 本轮自动化开发

- 新增 TestV103DynamicRouteUsesPassportProviderEndToEndAfter110001，并在后续原子提交中逐步加严。测试使用真实 Core passportMiniReelIdentityProvider、V103 signer/adapter、Client.ResolvePlayback 与完全合成的 RoundTripper，覆盖 catalog device activation、MiniReel Passport 首次注册、以注册请求 seed 加密的注册响应及真实 provider 解密/解析、best-effort activation、VideoTab host B→A、Single 不可用、Dynamic 首次身份收到合成 110001、身份刷新和同一 Dynamic route 用新身份重试成功。
- 断言 device_id、iid、cdid、klink_egdi 在两次 Dynamic 请求间更新；X-Khronos、X-Gorgon、X-Helios、X-Medusa、X-Argus、X-Ladon 等 V5 signer headers 均存在；rom_version 与设备画像一致；请求序列、10 次网络交换/12 次预算、两次且仅两次 Passport 注册/激活、diagnostic refresh 记录、Dynamic 选择成功与 catalog ProfileStore 原始字节不变。
- 这全部是 fake-transport / synthetic fixtures；不等于真实 Passport endpoint 接受、线上 110001 根因、真实媒体持续播放、Spade/DRM 解密或实机验证。

### 本轮原子提交

- 078bf54f92e9c63639adba51379695f365df25cf — 增加 Dynamic 路线接入真实 Passport provider 的首版集成测试。
- 03278cca5bea44b70a1c20401b90de073b55c995 — 测试格式整理。
- 9e4513256849673678ea163ec4f3253c81a40a8b — 修正 Go net/http 对空 GET 使用 http.NoBody sentinel 的测试断言。
- 5bccc4a37f0c04c67d8cadc3f34cacb41ab1ae06 — 加强注册响应加密/解密、EGDI 与 V5 signer-header 断言；最终代码/测试 SHA。

## 本轮兼容性审查：系列详情附属字段

- 对照 catalog_v103.go、catalog_detail.go、单条与 batch 测试、边界测试以及只读 OpenHongguo v1.0.6 协议快照后，确认 CatalogSeriesDetail 已实现 RightText、Subtitles、SecondaryInfos、Platform、AgeGate、Heat、PlayCount、FollowCount、DiggCount；CatalogNovel 也已在先前实现，不需要重复建模。
- wire mapping 覆盖 episode_right_text、series_sub_title_list、secondary_infos、video_platform、age_gate_info.age_gate、hot_score、series_play_cnt、followed_cnt、digg_cnt。单条和批量详情共用 parser。未知 data_type 保留为 Kind；整数及十进制字符串编码有严格解析。
- 现有上限包括 secondary rows ≤64、subtitles ≤16、文本/Schema 字节上限、platform/age-gate 范围和非负 counters；synthetic tests 覆盖类型错误、负数、超界、控制字符与 UTF-8 byte 边界。本轮未重复添加实现。
- docs/reviews/2026-12-04-series-detail-secondary-metadata-review.md 明确属于 implementing-session review，不是独立审核或 API freeze。

## 精确 SHA 的实际 CI 结果

- Go CI [run #47364996655](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47364996655)，精确 head SHA 5bccc4a37f0c04c67d8cadc3f34cacb41ab1ae06，completed/success。Go 1.26.x job #145152264827 与 Go 1.27.x job #145152264233 均通过 release/dependency/API guards、module verify、gofmt、vet、go test、race tests 与 package build。Go 1.27 API baseline passed，Go 1.26 baseline 按 workflow policy skipped。
- Mobile bindings CI [run #47364996705](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47364996705)，精确 head SHA 同为 5bccc4a...，completed/success。Android AAR job #145152274637、iOS XCFramework job #145152274292、artifact verifier job #145153364933 全部 success。
- 精确 SHA 5bccc4a artifacts：Android AAR #15854928885，13,042,227 bytes，SHA-256 863389984ae2e2acd16a9d0f2d61f0b9d636bf4994dae56e5a97f1de96636253；iOS XCFramework #15856980304，20,206,593 bytes，SHA-256 404c64170381b84e996ecf63732472bb55918409dacb345b4e62d0cfbdd50042。Verifier 日志实际下载两份产物并通过 SHA256SUMS、BUILD-INFO source SHA/workflow ID、Go module sums、Go/mobile PUBLIC-API 快照、third-party notices 与 iOS frameworks 检查。
- 历史失败如实记录：SHA 03278cca... 的 Go run #47364287371 在新测试断言 GET Body 必须 nil 处失败；实际 net/http 传入 http.NoBody。SHA 9e451325... 调整断言允许 nil 或 http.NoBody 且 ContentLength==0，该 SHA 的 Go run #47364492757 双版本成功；其 Mobile run 因随后的新提交取消，不计通过。最终 5b SHA 的 Go、Mobile 和 artifact verifier 均通过。
- 前序代码/测试 SHA 25254860883047de857ba8caf0dc8d39aff1aa9e 的 Go run #47361021814 与 Mobile run #47361021907 亦最终均成功；其 AAR #15855690648、iOS #15855492191、verifier #145146033401 成功。旧 artifacts 不冒充 5b 的产物。

## M2/M3/M4 仍未关闭的事项

- M2-RR-P2-01/02/03 代码整改与测试已存在，但仍等待独立 Reviewer 固定目标 SHA 逐项复审；开发者不替 Reviewer 关闭 carry-forward。
- MiniReel Passport 注册/激活、真实业务路由与响应 schema 未获得授权 live-service acceptance / 脱敏上游响应证明。
- Spade KeyMaterial unwrap、ContentKey、授权 DRM 解密、持续媒体播放未验证。
- Android/iOS/TV 实机与模拟器行为、目标旧 Android CPU/RAM/请求成本没有实测；gomobile CI 只证明绑定及 artifact packaging/provenance。
- M5 Android consumer integration 尚未在消费端仓库执行；Root LICENSE、依赖再分发/法律审批、API freeze 与 owner sign-off 均待维护者/独立审核决定。不创建 stable tag/Release。

## 下一轮最优先工作

1. 增加真实 Passport provider 在 Dynamic 路由刷新阶段失败的端到端 fake-transport 场景：断言不会用已拒绝身份重试、不会重复注册、保留原始 CodeDeviceRejected 并写入 refresh diagnostics。
2. 为 Dynamic route 补充“刷新后新身份再次收到 110001”的实际 Passport provider 端到端终止性覆盖；确认最多一次刷新。
3. 请求独立 Reviewer 针对当前固定 SHA 重审 M2-RR-P2-01/02/03 与 M3/M4 适用边界；不自行签发 PASS。
4. 继续准备合法、脱敏、可追溯的上游协议证据；M5 可自动化的 SDK integration preparation 不因实机等待而停止。
5. 许可证、依赖法律、授权 DRM、live-service acceptance 与实机验收继续作为明确门禁；不得虚报或创建 stable Release。

---

# 历史交接（2026-12-04：MiniReel identity concurrency / Passport wire contract / Multi refresh terminality；代码基线 2525486）

> **当前代码/测试基线 SHA：** `25254860883047de857ba8caf0dc8d39aff1aa9e`。当前 main 可在该代码/测试提交之后包含仅文档变更的交接提交；因此应区分当前分支 doc HEAD 与本节对应的代码/测试 SHA，不要把其他 SHA 的构建产物冒充为本 SHA 的精确来源证明。

## 本轮开发摘要

本轮在 main 上持续增加自动化覆盖，没有等待人工实机验收：

- `playback_v103_identity_routes_test.go` 新增 `TestV103ConcurrentResolvePlaybackSharesMiniReelIdentityRefresh`：两个并发 ResolvePlayback 先同时持有旧 generation 并收到合成 `110001`，确定性验证 generation-aware singleflight 只执行一次共享刷新；两个请求均用刷新后的身份重试原 VideoTab route 并成功。断言 provider 总调用数、旧/新身份请求数、单次请求预算及 catalog ProfileStore 字节保持不变。
- 同文件新增 `TestV103PlaybackKeepsRejectedIdentityFailureWhenRefreshFails`：刷新 provider 失败时保留原始 `CodeDeviceRejected`，不使用旧身份重试，并在 diagnostics 记录 `identity_refresh` transport failure。
- 同文件新增 `TestV103PlaybackIdentityRefreshStopsAtRequestBudget`：激活 + 注册 + 首次 VideoTab 请求耗尽预算后，刷新交换被阻止；断言 `CodeRequestBudgetExceeded`、诊断阶段和 ProfileStore 不变。
- 同文件新增 `TestV103MultiRoutesDoNotRefreshIdentityTwiceWhenRetryIsRejected`：标准 Multi V5 与 no-scene Multi V5 都覆盖“首次身份被拒绝 → 单次 refresh → 同路线使用新身份重试仍返回 110001”的终止行为；不触发第三次身份注册，也不切换到额外 fallback route。
- `passport_identity_test.go` 新增 `TestPassportMiniReelRegistrationPreservesCompleteWireContract`：检查注册 POST endpoint、完整有序 query 字段集合、HTTP headers、解密 TT-data envelope、header/OAID/custom 嵌套字段、seed、X-Argus、X-Gorgon 和 body stub。它是 deterministic synthetic fixture，不是线上服务验收。
- 此前已有的 Multi/no-scene empty-200 / 110001 四格矩阵、Dynamic protected DASH representation KeyMaterial 隔离、VideoTab/Single/Dynamic refresh 和非身份错误不刷新测试继续保留。

## 精确提交与 CI

本轮相关提交链（均为 main 原子提交）：

- `3570900fe697c12534c97e6e5f2c696590b6d3ab` — identity refresh 并发、失败恢复与预算测试。
- `229b880ece6ed19b26b138b7c85bb4fb57e700f0` — 上述路由测试 gofmt 修正。
- `c7a308f7a8f7d6b69242d593f079e511e4f26de7` — Passport 注册 wire contract 测试。
- `98a50e73da1089b5156d92922d014dc1c486dcb3` — 修正 deterministic timestamp fixture。
- `15f236958613f9ab8b9c20924a085110e5418b0f` — Passport wire test 格式修正；也是最近一个完整 Go + Mobile + artifact verification checkpoint。
- `7352f409ec9f866cf12de6a6b88677bae91fb579` — 标准/no-scene Multi 第二次 110001 不得第三次注册的表驱动测试。
- `25254860883047de857ba8caf0dc8d39aff1aa9e` — 修复上一提交中的多余空行格式问题；**当前代码/测试 SHA**。

GitHub Compare `15f2369...2525486` 显示 2 个提交、仅修改 `playback_v103_identity_routes_test.go`，新增 171 行、无删除；无生产源码、公开 Go/mobile API、依赖或移动绑定变化。

- Go CI [run #47361021814](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47361021814) 精确覆盖 `25254860883047de857ba8caf0dc8d39aff1aa9e`，completed/success。Go 1.27.x job `145138233041` 与 Go 1.26.x job `145138233670` 均完成 release/dependency/API guards、module verify、gofmt、vet、普通测试、race tests 和 package build。Go 1.27 public API baseline 成功；Go 1.26 baseline 按 workflow policy skipped。普通测试及 race 测试中 root、bindings/mobile、internal/passport、internal/v103media、internal/v103sign 各包均输出 `ok`。
- Mobile bindings CI [run #47361021907](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47361021907) 最终对精确 SHA `25254860883047de857ba8caf0dc8d39aff1aa9e` completed/success：Android AAR job `145138279571`、iOS XCFramework job `145138280816`、artifact verifier job `145146033401` 均成功；Android artifact #15855690648（13,042,274 bytes），iOS artifact #15855492191（20,206,625 bytes）。
- 更早的完整 Go + Mobile + artifact provenance checkpoint 是 `15f236958613f9ab8b9c20924a085110e5418b0f`：Go run #47359801323 成功；Mobile run #47359801340（attempt 3）成功；Android #15855236688（13,042,268 bytes，ZIP SHA-256 `3656c75b87206213d4b968491cfb8f5c7e729a81feec991d7c1f2984c9e5261c`）；iOS #15855755691（20,206,632 bytes，ZIP SHA-256 `79b04c9817a438e9e4383aaa54e39db11c64b48ea586e6650fbf6262a322be20`）；artifact re-verification job #145137180576 completed/success，并核验 manifest、source SHA、workflow run、module sums 与 public API snapshot。**这些产物属于 15f SHA，不是当前 252 SHA。**
- 中间失败记录：Passport wire test 在 `c7a308f` / `98a50e7` 阶段触发过 gofmt-only 失败，随后 `15f2369` 修正；Multi terminality 测试在 `7352f40` 阶段也触发 gofmt-only 失败，`2525486` 已修复。相应失败 run 不作为测试通过证据；最新 252 SHA Go CI 全套成功。
- 本地 Go 为 1.23.2，低于仓库要求的 Go 1.26+；本轮未声称本地 gofmt、test、race、vet 或 build 通过。

## 本轮实现复查与兼容性事实

- `V103PlaybackProtocol.apiOrigins()` 的默认顺序为 host B、host A；Single/Multi/no-scene Multi/Dynamic 选择配置主 host A，VideoTab 单独使用 B → A fallback。未发现此前疑问所述 Single/Multi host 顺序错误。
- V5 query 的 `rom_version` 来自 `profile.Device.PlaybackROMVersion()`：优先显式 `ROMVersion`，否则按既有 Build convention 推导。该项已在实现中，不再作为待办。
- Passport 注册 query/header/body 字段按当前构造器与 deterministic contract test 逐项核查；未发现本轮检查字段中的缺项或类型差异。此结论是 Code-inspected / Unit-tested，不等于真实上游接受或抓包 parity。
- 只读参考：OpenHongguo main `d4080728a1ee077ac776314e3a33b9d9b39b1146` 声明 Apache-2.0；lvguo-core main `faa878c3c781b830c0781114751e5bb0f8dbbcdc` 声明 GPL-3.0。这里只参考可观察行为和字段，不复制 GPL 源码、不新增运行时依赖，也未修改参考仓库。
- 本轮复查 M2 历史 carry-forward：当前 `device.go` 已对 registration/activation request body 使用 close guard；`TestM2DeviceProtocolRequestBodyClosedExactlyOnce` 覆盖 builder 返回 request+error、校验失败、构造后取消、slot/budget 拒绝、RoundTripper 与 legacy Transport 成功/失败，并断言恰好关闭一次。当前 `TestM2SafeGetAndHeadCanFollowSameOriginRedirect` 已覆盖 GET/HEAD × 301/302/303/307/308。当前 `Transport` GoDoc 明确 signed redirect 全禁、cross-origin 全禁、除 GET/HEAD 以外的所有方法都禁，仅 unsigned GET/HEAD 可考虑 same-origin redirect。上述代码/测试现状已在精确 252 SHA 的 Go CI 通过；**仍需独立 Reviewer 对 M2-RR-P2-01/02/03 逐项复核并正式关闭 carry-forward**，开发会话不冒充独立审核。

## 仍未完成 / 不能宣称通过

- 真实 MiniReel 注册/激活服务端 acceptance、真实 playback route adapter 与脱敏线上响应 fixture。
- Spade KeyMaterial unwrap / ContentKey、授权 DRM 解密、媒体持续播放。
- Android / iOS / TV 实机验收、模拟器差异和旧 Android CPU/内存/请求成本实测。
- 独立 M2/M3/M4 review；M5 Android 消费端集成。
- Root LICENSE、依赖再分发和法律审批、维护者 owner sign-off。不得自行选择许可证，不创建 stable tag/Release。
- Core 当前仍属持续开发中的 fixture-backed protocol/playback slice，不宣称 production-ready。

## 历史下一步清单

此前列出的 252 SHA Mobile 待核事项已完成；当前优先级以本文顶部 5bccc4a SHA 的最新交接为准。

---

# 历史交接（2026-12-04：9484 SHA 的 MiniReel route matrix 与 Dynamic KeyMaterial 回归）

> 本节以本次更新前的 main `75018ef68e87864d97a5233adb4a4046e5ea78d1` 为审查基线。最近代码/测试 SHA：`9484e202892ea432d559636f0fb0a61d54cfe761`。Go CI 在该精确 SHA 双版本通过；Mobile CI 仍 queued/partial，不能标记全绿。

## 本轮开发与自动化覆盖

- 本轮在 `playback_v103_identity_routes_test.go` 新增 `TestV103MultiRoutesRefreshMiniReelIdentityOnce`：标准 Multi V5 与 no-scene Multi V5 各覆盖空 200 与 `110001`，共四个组合；验证同路由使用新身份重试、device_id generation 顺序、请求序列/预算诊断、成功 refresh 记录和 catalog `ProfileStore` 不变。
- 同文件新增 `TestV103DynamicProtectedStreamsKeepDistinctKeyMaterialAfterIdentityRefresh`：Dynamic route 首次以旧 identity 收到 `110001`，刷新后新 identity 成功；两个合成受保护 DASH representation 保持各自的 wrapped KeyMaterial，选择结果仍绑定对应 stream，普通 Playback JSON 不泄露 wrapped key，catalog ProfileStore 不被改写。测试用 opaque fixture 不代表合法线上 key、真实 DRM 授权或解密。
- 主线既有 `playback_v103_test.go` 还覆盖 `TestV103PlaybackDoesNotRefreshMiniReelIdentityTwiceWhenNewIdentityIsRejected`，用于验证第二次仍收到 `110001` 时不进行第三次身份注册；同时已有 no-scene refresh、非身份类失败不刷新及 Dynamic/Single 等路由案例。
- 与完整 artifact checkpoint `2d50e36649d8f079c471661bb29cb19fc159467d` 比较，最新测试增量只涉及 `playback_v103_identity_routes_test.go`（net +224 lines）；无生产源码、公开 API、依赖或移动 binding 变化。

## 精确提交与验证结果

- Multi/no-scene 四格矩阵：`0d062d8a686173a5944ce3ed4b228e3253e2fea1`。
- no-scene fixture gofmt 修正：`5b0cd8abc74762695b25a34c2ad1b7ec773e2d6c`。
- Profile fixture / vet 修正：`2d50e36649d8f079c471661bb29cb19fc159467d`。
- Dynamic protected DASH KeyMaterial 回归：`27c097edf30ee26c4bd8cce4865fcae27f6ebb53`。
- Dynamic 测试 import 与格式修正：`49b28f94b3cdc09e682b7a76375fbb0e300e3fdc`、`9484e202892ea432d559636f0fb0a61d54cfe761`。
- Go CI [#47350886121](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47350886121)：精确 SHA `9484e202...` completed/success。Go 1.26.x job `145102716017`、Go 1.27.x job `145102715386` 的 guards、dependency/module checks、gofmt、vet、tests、race tests、build 全部 success；Go 1.27 public API baseline success，Go 1.26 baseline 按 workflow policy skipped。
- Mobile CI [#47350886195](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47350886195)：精确 SHA `9484e202...` 仍 queued。Android AAR job `145102731603` success；iOS XCFramework job `145102731947` queued；artifact re-verification 尚未执行。不可把它记为当前 SHA Mobile pass。
- 最近完整 Go+Mobile+artifact re-verification checkpoint 仍是 `2d50e36649d8f079c471661bb29cb19fc159467d`：Go run `47350269162`、Mobile run `47350269346` 全 success；Android job `145100709791`、iOS job `145100710109`、artifact verifier `145101707289` 全 success。Android artifact `15848268223` (13,041,205 bytes)，iOS artifact `15848737910` (20,201,196 bytes)，下载产物后按 manifest、source commit/workflow ID、module sums 和 PUBLIC-API snapshot 复验，输出 PASS。这些 artifact 属于 `2d50...`，不是 `9484...`。
- 中间真实失败不隐瞒：Go run `47349628618` 与 `47349805286` 因 gofmt 未对齐失败；`5b0cd8a...` 修正后，Go run `47350059702` 又因 Profile 类型误用在 vet 失败；`2d50e36...` 改用 `cloneProfile` / `.Data` 修复。更后的中间 Go/Mobile runs 由于 successor push cancelled，不计为成功。最终 `9484...` Go 双版本成功。
- 本地 Go 版本为 1.23.2，低于项目 1.26+ 门槛；本轮没有声称本地 gofmt/test/race/vet/build 通过。

## 下一轮可执行事项

1. 首先继续检查精确 SHA `9484...` 的 Mobile run `47350886195`，直到 iOS XCFramework 与 artifact re-verification 结束；如果仍 queued 或失败，记录真实状态，不虚报。
2. 补 Multi/no-scene 的 refresh failure、并发 `ResolvePlayback` 竞争和 request-budget 耗尽场景；验证这些情况下不会触发第二次注册、不会覆盖新 generation 或留下半成品缓存。
3. 逐字段审查 Passport registration query/header/body，与合法可用的 Apache-2.0 公开行为参考做证据化对照。已确认 Single/Multi 使用 API Host A、VideoTab 独有 B→A fallback，`rom_version` 使用 `PlaybackROMVersion()`；不要重复列为待办，也不要复制 GPL-3.0 源码。
4. 当前 SHA 的独立 M2/M3/M4 review、合法 live-service acceptance、授权 Spade/DRM、连续播放、M5 消费端集成和 Android/iOS/TV 实机验收仍未完成；自动化工作不等待人工验收。
5. Root LICENSE、依赖再分发/法律审批和 owner sign-off 仍 pending；未经维护者授权不自行选择许可证，不创建 stable tag/Release。

---

# 当前交接（2026-12-04，Multi/no-scene 身份刷新与 Dynamic/DASH KeyMaterial 自动化回归）

> 当前代码/测试精确 SHA：`9484e202892ea432d559636f0fb0a61d54cfe761`。Go CI 已在该 SHA 双版本通过；该 SHA 的 Mobile bindings CI 尚在队列中。最新完整 Go+Mobile+artifact 复验点为 `2d50e36649d8f079c471661bb29cb19fc159467d`。本节优先于下方历史交接，不能把旧 artifact checkpoint 说成新 SHA 的产物复验。

## 仓库规则与本轮基线

- 已重新读取并遵守 `docs/GPT_HANDOFF_PROMPT.md`、`AGENTS.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md`，并检查 README、M6 readiness、Makefile、main、Actions runs/jobs/logs 和当前播放实现。
- 所有本轮写入均限定于 `xiaobei206/beixiaoguo-core` 的 `main`。`openhongguo` 与 `lvguo-core` 仅作只读行为/协议参考；没有修改参考仓库、复制 GPL-3.0 源码或增加其运行时依赖。
- 与上一个完整 artifact checkpoint `2d50e366...` 比较，当前 `9484e202...` 的增量只修改 `playback_v103_identity_routes_test.go`（新增/整理 224 行测试）；没有生产源码、公开 Go/mobile API、依赖或绑定实现变化。
- 本地执行环境 Go 1.23.2 低于仓库 Go 1.26+ 要求，本轮未声称本地执行 gofmt/test/race/vet/build。以下测试结果均来自 GitHub Actions 对精确 SHA 的实际执行。

## 本轮自动化开发与覆盖

- `0d062d8a686173a5944ce3ed4b228e3253e2fea1` 新增 `TestV103MultiRoutesRefreshMiniReelIdentityOnce`：覆盖标准 Multi V5 与 no-scene Multi V5 两条路由，分别用 HTTP 200 空响应和业务码 `110001` 触发身份刷新，共 4 个子场景。断言同一路由重试、旧/新 device_id 顺序、请求序列与 request budget、成功 refresh diagnostics，以及 catalog `ProfileStore` 原始数据未被写回。
- `27c097edf30ee26c4bd8cce4865fcae27f6ebb53` 增加 `TestV103DynamicProtectedStreamsKeepDistinctKeyMaterialAfterIdentityRefresh`：旧 identity 的 Dynamic route 返回 `110001`，刷新后以新 identity 重试并解析两个受保护 DASH 表示；验证每个表示的 opaque wrapped KeyMaterial 仍绑定自己的 Definition/URL，`PlaybackSelection` 仍持有所选 stream 的 KeyMaterial，普通 Playback JSON 不泄露 wrapped key，且 catalog ProfileStore 不变。fixture 的 Spade 字符串仅用于测试绑定/隔离，不是合法线上 DRM key，也不证明实际解密。
- 已有 `b7e066c324cf7b03091a3b0c940a0d38a3d4f77d` 的 repeated-`110001` 测试验证 VideoTab 一次刷新后若仍被拒绝，不会出现第三次注册。本轮 Multi/no-scene 矩阵覆盖刷新成功路径；Multi/no-scene 自身的 repeated-rejection 专项仍可继续补。
- `5b0cd8abc74762695b25a34c2ad1b7ec773e2d6c` 修正既有 no-scene fixture 的 gofmt 对齐；`2d50e36649d8f079c471661bb29cb19fc159467d` 将新测试中的 `Profile` fixture 改为 `cloneProfile` 并按 `Profile.Data` 比较，修正 vet 类型错误。
- `49b28f94b3cdc09e682b7a76375fbb0e300e3fdc` 补齐 Dynamic 测试的 `strings` import；`9484e202892ea432d559636f0fb0a61d54cfe761` 清理函数间多余空行。最终 Go CI 对精确 SHA `9484e202...` 通过。

## 精确提交 SHA

- Multi/no-scene identity refresh matrix：`0d062d8a686173a5944ce3ed4b228e3253e2fea1`。
- no-scene 旧 fixture gofmt 修正：`5b0cd8abc74762695b25a34c2ad1b7ec773e2d6c`。
- Profile fixture clone/vet 修正：`2d50e36649d8f079c471661bb29cb19fc159467d`。
- Dynamic protected DASH KeyMaterial 回归：`27c097edf30ee26c4bd8cce4865fcae27f6ebb53`。
- Dynamic 测试 import 修正：`49b28f94b3cdc09e682b7a76375fbb0e300e3fdc`。
- 最新代码/测试 SHA：`9484e202892ea432d559636f0fb0a61d54cfe761`。

## 精确 SHA 的 CI 结果

- Go CI [run #47350886121](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47350886121)：精确 SHA `9484e202...` completed/success。Go 1.27.x job `145102715386` 与 Go 1.26.x job `145102716017` 均通过 release/dependency/API guards、module verify、gofmt、vet、tests、race tests 和 package build；Go 1.27 public API baseline passed，Go 1.26 baseline step 按 workflow policy skipped。
- Mobile bindings CI [run #47350886195](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47350886195)：本节写入时仍 queued；Android AAR job `145102731603` completed/success，iOS XCFramework job `145102731947` queued；artifact re-verification 尚未运行。不能把该精确 SHA 标为 Mobile 全绿。
- 最近完整双平台 checkpoint 为 `2d50e36649d8f079c471661bb29cb19fc159467d`：Go CI [#47350269162](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47350269162) 双版本 success；Mobile CI [#47350269346](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47350269346) Android job `145100709791`、iOS job `145100710109`、artifact re-verification job `145101707289` 均 success。Android artifact `#15848268223`（13,041,205 bytes；下载归档 SHA-256 `39a569ac57135d1c9faebe8f79ec95c893db2afae669094b033c7245b3aa18ea`）；iOS artifact `#15848737910`（20,201,196 bytes；下载归档 SHA-256 `09d7f244f0ee801a4e56a5874a8b28b79e1ca1c9ff896d1efc9569a15eaaebdd`）。复验 job 实际下载两个产物并成功检查 SHA256SUMS、BUILD-INFO 中 source commit/workflow ID、module sums 与 PUBLIC-API snapshots，日志输出 PASS。上述 artifact 属于 `2d50...`，不属于 `9484...`。
- 中间失败/取消如实保留：`e6548a0...` Go run `47349628618` 与 `0d062d8...` Go run `47349805286` 因先前 no-scene fixture gofmt 未对齐失败，后由 `5b0cd8a...` 修正；`5b0cd8a...` Go run `47350059702` 因把 `Profile` 当 `[]byte` 导致 vet 失败，后由 `2d50e36...` 修正。`27c097e...` / `49b28f9...` 的中间 workflow runs 被后续 push 取消，不计为通过；最终 `9484e20...` Go 双版本完整成功。
- 合成 fixture 和 CI 不证明真实 MiniReel 服务接受、Passport 注册成功、授权 DRM 实际解密、媒体持续播放或 Android/iOS/TV 实机表现。

## 剩余任务与下一轮可执行工作

1. 先确认精确 SHA `9484e202...` 的 Mobile run `47350886195` 是否完成；要求 Android、iOS 与上传后 artifact re-verification 三项均成功，并核对 artifact provenance 后，才可将它升级为完整 Go+Mobile checkpoint。
2. 继续逐字段审查 Passport registration query/header/payload，与公开兼容行为参考做证据化对照；复核 request budget、activation best-effort、失败分类及 concurrent identity generation 竞争边界。
3. 可补 Multi/no-scene route 上“刷新后仍返回 `110001` 不得第三次注册”的专项测试。目前 repeated rejection 的明确回归位于 VideoTab，resolver 的限制是 operation 级通用逻辑。
4. 继续当前 SHA 独立 M2/M3/M4 review、Passport/no-scene 真实服务 acceptance、合法授权媒体/DRM 与持续播放证据、M5 消费端集成和 Android/iOS/TV 实机验收；自动化开发不因实机等待而暂停。
5. Root LICENSE、依赖再分发/法律审批与 owner sign-off 仍 PENDING。没有维护者确认前不自行选择许可证，不创建 stable tag/Release。

---

# 当前交接（2026-12-04，Passport MiniReel identity 实现、V103 路由刷新与 Go/Mobile 双端验证）

## 接手与基线

- 本轮开始首先重新读取并遵守 `docs/GPT_HANDOFF_PROMPT.md`（blob `02e4421b4443f8e11843570c27476961e7732ec5`）与 `AGENTS.md`（blob `421363fe347581dc72eaea317a42e85db1909e27`），并审查 `README.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md`、`docs/M6_RELEASE_READINESS.md`、`docs/REVIEW_PROCESS.md`、`docs/DECISIONS.md`、`Makefile` 和 M2/M3 兼容档案。
- 只写入 `xiaobei206/beixiaoguo-core` 的 `main`。`xiaobei206/openhongguo` 仅作只读行为参考；`Amor5207/lvguo-core` 为 GPL-3.0 参考，不复制其源码、不引入运行时依赖。OpenHongguo 源仓 main 审查点为 `d4080728a1ee077ac776314e3a33b9d9b39b1146`；MiniReel Passport Gorgon legacy assignment 修正来源 commit 为 `fdbb9e31a9a53d92d26276d9a43c9731c6955d57`。
- 本轮起始 main 是 Core 代码/测试工作前的 docs-only HEAD；此后新代码/测试精确 SHA 为 `2ea5a87d0276a142d55366021466cf6b47d38b02`。本轮随后又提交了审计/ROADMAP/README/M6/HANDOFF 文档更新；文档 HEAD 与最后验证的代码/测试 SHA 不同。文档更新本身不改变代码，且不把代码 CI 错标到 docs-only commit。
- 当前执行容器 Go 版本实测为 `go1.23.2 linux/amd64`，低于仓库 Go 1.26+ 要求；本轮没有声称本地 gofmt/test/race/vet/build 结果。所有 Go 和绑定测试状态均以本节列出的精确 GitHub Actions SHA 为准。

## 本轮开发与审查结论

### Passport MiniReel playback identity

- 在 Core 内独立实现 `internal/passport`：TT-data envelope encrypt/decrypt 和 MiniReel endpoint-specific Gorgon。TT-data 格式固定了 magic、32-byte seed、gzip/SHA-512 digest、PKCS#7 和 AES-128-CBC 兼容处理，并设定 plaintext/compressed/envelope 和解压扩张上限。该 AES-CBC 是上游兼容格式，不是新协议的密码学设计建议。
- Gorgon 按 MiniReel 当前可审计实现保留 legacy permutation：KSA 使用 `state[i] = state[j]`，不是常见的 swap。OpenHongguo 修正记录 `fdbb9e31a9a53d92d26276d9a43c9731c6955d57`；Core 固定向量为 `84043412000036401e0f2cd05c97abd52ffdaa16feece34d7df6`。不要再将其改回普通 RC4 KSA。
- `passportMiniReelIdentityProvider` 仅在默认 V103 phone / ContentType=1 / Core 内建 transport 配置自动启用；传入自定义 `Transport`、`*http.Client` 或 `RoundTripper` 不会自动发起 Passport 注册。注册 POST 和 app_alert_check activation GET 走 HTTPS bounded exchange；activation 为 best-effort，普通 catalog device activation 的既有强制 preflight 语义不变。
- Passport identity 独立于 catalog `DeviceProfile`，使用 Client-owned process-local 2h generation-aware cache/single-flight；注册、激活、重试受共享 request budget、并发槽、operation context、响应体限制与 redirect policy 约束。不会写回 catalog `ProfileStore`。
- V103 resolver 仅对 `PlaybackFailureEmptyResponse`（成功 HTTP 下空响应）或精确业务码 `110001`（`PlaybackFailureDeviceRejected`）最多刷新一次，并以新 identity 重试当前失败 route 一次。401/403、429、5xx、malformed response、其它业务码、签名类错误和取消/超时/预算异常不触发无限身份轮换；Refresh fatal errors 仍中止操作。
- route/fake-transport 现有身份刷新覆盖：VideoTab + 110001、SingleV5 + empty-200、Dynamic + 110001。新增加的 Dynamic 测试提交为 `cdd991fd96daaca36324f6fd38bd6d7a1493bd20`；新增 custom `Transport` / `*http.Client` opt-out 保护提交为 `2ea5a87d0276a142d55366021466cf6b47d38b02`。
- 自动化 fixture 证明的是本地 wire builder/parser/cache/budget/route contract，不是 live request/response 抓包，不证明 Passport registration/activation 被上游接受，也不证明 `110001` 一定由 identity 导致。

### 本轮关键原子提交

1. `aedd55848751ac4b57025a3456f7d468e6fb2141` — `feat: add Passport-backed MiniReel playback identity`：独立播放身份 provider 与 V103 resolver 生命周期接入、refresh policy。
2. `41a3fd7a19e315a4a732bd71b649b06b5e6fe166` — `feat: add Passport TT and Gorgon primitives`：新增 `internal/passport` 算法包与固定向量测试。
3. `501c7077a042a98a428f7e0d002011810679395d` / `a0984dd06114ccc64210defe7da3116fd88bad90` / `13dc09bc68397e576b9ec1ec8a64531c61f854ee`：修正 primitive wiring、gzip canonical header 与 gofmt/测试格式。
4. `2ecf296192badc1a4b20f32a8af1483d3736c00e` — `fix: match Passport Gorgon legacy permutation`：对齐已审计的 MiniReel Gorgon assignment 变体，更新固定向量并补 plaintext size bound regression；这是本轮最新 production-code-bearing checkpoint。
5. `9cfdae69adb33e3901bf619386302bd96991972a` — `test: guard MiniReel identity from unrelated playback failures`：测试保证非相关错误不刷新身份。
6. `cdd991fd96daaca36324f6fd38bd6d7a1493bd20` — `test: cover Passport identity refresh on Dynamic route`：覆盖 Dynamic 110001 一次 refresh + same-route retry、请求数及 catalog ProfileStore 不变。
7. `a80c9525aa28bd9b636b6b9be00b2ac3103fde9a` — `style: format Dynamic identity refresh test`：仅修正 gofmt 空行。
8. `2ea5a87d0276a142d55366021466cf6b47d38b02` — `test: guard Passport provider with injected Transport`：新增 custom `Transport` 与注入 `*http.Client` 不自动启用 provider 的回归测试；无生产代码/API/依赖变化，是当前完整 Go/Mobile 验证 SHA。

## 精确 SHA CI / 绑定产物结果

### 最新精确代码/测试 SHA：`2ea5a87d0276a142d55366021466cf6b47d38b02`

- Go CI [#47347970216](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47347970216) **completed/success**：
  - Go 1.26.x job `145092559305`：release/dependency/API guard、module verification、gofmt、vet、tests、race tests、package build success；Go 1.26 public API baseline step 按 workflow policy skipped。
  - Go 1.27.x job `145092559708`：上述项目均 success，public API baseline passed。
- Mobile bindings CI [#47347970141](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47347970141) **completed/success**：
  - Android AAR job `145092565336` success：bind、AAR archive verify、third-party notices、provenance/checksum、upload 均通过。
  - iOS device+simulator XCFramework job `145092564928` success：bind、XCFramework verify、third-party notices、provenance/checksum、upload 均通过。
  - 上传产物复验 job `145093519755` success：下载 Android/iOS artifact 并核对 checksums、source SHA 与 matching API snapshots。
  - Android artifact `15847869874`：`beixiaoguo-core-android-aar`，13,040,847 bytes；iOS artifact `15847134377`：`beixiaoguo-core-ios-xcframework`，20,201,161 bytes。两者 `expired=false`（最后查询）。
- 因此当前最新完整 Go + Android + iOS + artifact re-verification 通过点是 **`2ea5a87...`**；当前 main 后续 docs-only 提交不会改变该代码/测试 SHA 的验证事实，但不能把 Actions 状态泛化到未来代码变更。

### 之前的成功点与失败/取消尝试

- 最新生产实现 SHA `2ecf296192badc1a4b20f32a8af1483d3736c00e` 的 Go [#47346316191](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47346316191) 和 Mobile [#47346316195](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47346316195) 均 completed/success：Go 1.26 job `145086839615`、Go 1.27 job `145086840278`；Android `145086845477`、iOS `145086845904`、re-verification `145087898020`。该 SHA 的 Gorgon production correction 和 Passport 算法包曾单独得到双端验证。
- Dynamic test SHA `cdd991f...` 的 Go run #47347014288 因 `playback_v103_test.go` 多一个空行而仅在 gofmt fail；其 Mobile run #47347014270 被后续 push cancelled。随后 `a80c952...` Go #47347203372 passed，Mobile #47347203418 被 `2ea5a87` 新测试提交取消。最终 `2ea5a87...` Go/Mobile 两套 workflow 均重新执行并完整通过。
- 更早 Passport primitive/provider wiring 的中间 commits 亦出现过 gofmt-only Go failure，后续格式修复后由 `2ecf296...` 的 Go/Mobile 双端成功验证覆盖；这些失败尝试没有计入通过记录。
- 当前容器 Go 1.23.2 低于项目要求，未执行本地 Go 格式化/测试/竞态/构建。无 live Passport endpoint 请求、真实上游注册/激活 acceptance、授权媒体/DRM、持续播放或 Android/iOS/TV 实机测试。

## 剩余任务与下一轮具体顺序

1. **继续 M3 自动化，不等待实机**：为 MultiV5 与 no-scene MultiV5 增加 identity refresh 行为矩阵（至少覆盖 110001 与 empty-200 的 route 内一次重试、第二次失败停止、route 不重复/不越过同 endpoint 404/405 skip）；当前共用 resolver logic 已存在，但这些 routes 尚缺单独 end-to-end regression。
2. 继续审查 Passport registration/activation 的 query/header/body、response decode、错误码与请求预算边界；必要时补固定字段测试。特别保持只在默认 V103 phone/ContentType=1/内建 transport 下启用、custom transport fail-closed。
3. 为 MiniReel 的服务接受、no-scene Multi 的真实 wire/service acceptance 收集合法、脱敏、可审计证据后再更新状态；不做无授权生产请求、不把源码和 deterministic fixture 当成上游接受证据。
4. 继续 M2/M3/M4 独立 review、依赖归属/NOTICE 与根 `LICENSE` 决策、M5 消费端集成和低端 Android/iOS/TV 实机验收。自动化开发不得因这些人工验收未做而停止。
5. 不创建 stable tag/Release，直到 root LICENSE、法律/依赖、独立 review、M5、真实服务/授权媒体/实机及 owner sign-off 门禁全部通过。

---
# 当前交接（2026-12-04，系列附属元数据 Go/Mobile parity 审查）

## 本轮接手、仓库基线与工作范围

- 本轮开始已读取并遵守 `docs/GPT_HANDOFF_PROMPT.md`；同时检查 `AGENTS.md`、`README.md`、`docs/PROJECT_CHARTER.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md`、`docs/DECISIONS.md`、`docs/REVIEW_PROCESS.md`、`docs/M6_RELEASE_READINESS.md`、`Makefile` 与 M2/M3 兼容档案。
- 接手时 main HEAD 为 docs-only `3b3c394ecef1f410a1943c6d409d0f5fd4eee8c2`，最近一次完整 Go+Mobile 通过的代码/测试 checkpoint 为 `478ddc072b0882325fd4a1af3c17de158e984c00`。本轮仅写入 `xiaobei206/beixiaoguo-core` 的 `main`；未改动 OpenHongguo 或 lvguo。
- 先审查 `CatalogSeriesDetail` 中的 `RightText`、`Subtitles`、`SecondaryInfos` 与 v1.0.3 parser，再补一个此前缺失的 Mobile `SeriesBatch` sidecar metadata regression。没有发现足以支持修改生产 parser 的契约差异，因此本轮不改生产逻辑。
- 参考源 `xiaobei206/openhongguo` 当前 main HEAD 核对为 `d4080728a1ee077ac776314e3a33b9d9b39b1146`，其最近 main CI [#47289373380](https://github.com/xiaobei206/openhongguo/actions/runs/47289373380) completed/success。v1.0.3 系列详情映射的固定参考仍是 tag commit `c38e6e063173845b3f65f8f294981a38d41321ba`。OpenHongguo 只作只读行为参考；lvguo-core 是 GPL-3.0 参考，不复制其源码、不引入运行时依赖。
- 本轮通过 GitHub Contents API 在 main 原子提交；没有可用的 Core 本地 checkout。执行容器 `go version` 实测为 `go1.23.2 linux/amd64`，低于仓库 Go 1.26+ 要求，因此未在本地运行 `gofmt`、`go test`、race、vet 或 build。

## 附属元数据审查结论

- `catalog_detail.go` 定义 `CatalogSecondaryInfo{Kind, Text, Schema}`，并在 `CatalogSeriesDetail` 保留 `RightText`、有序 `Subtitles` 与 `SecondaryInfos`。
- `catalog_v103.go` 对 `series_sub_title_list`、`episode_right_text`、`secondary_infos[].content/data_type/schema` 做类型解析、trim 与边界校验。整数及整数字符串 `data_type` 均可解析，未知未来 Kind 在既有限制内原样保留；空 content row 会被忽略，和 pinned v1.0.3 参考映射一致；`schema` 作为 opaque string 保留，不强制解释为 JSON。
- 已有测试覆盖单集详情解析、SeriesBatch parser 共用单集解析器、Go 字段边界、UTF-8 byte limit，以及 Mobile 单集 JSON 字段。未发现需要重复实现 Novel model 或改变 public contract 的理由。
- 找到的实际测试缺口是 Mobile `SeriesBatch` facade 没有断言这些附属字段穿过批量解析和 JSON envelope。本轮已补齐，测试使用 fake server/synthetic response，不伪称真实线上响应。

## 本轮原子提交

1. [`a6f54d617928f2c30be3a885f9303e088ec906c0`](https://github.com/xiaobei206/beixiaoguo-core/commit/a6f54d617928f2c30be3a885f9303e088ec906c0) — `test: verify mobile batch secondary metadata parity`
   - 只修改 `bindings/mobile/series_batch_test.go`。
   - Fake response 增加带空格的 `series_sub_title_list`、`episode_right_text`，以及 string Kind `"9876"`、future numeric Kind `9999`、`schema="douyin://cast/v2"` 的 `secondary_infos`。
   - 断言 Mobile SeriesBatch 返回值中的 right text/subtitles 已 trim；Kind 转成 int 且未知 Kind 保留；Text/Schema 原样语义保留。既有 malformed input cases 继续存在。
   - 此 commit 不改生产 parser、Go/mobile public API、依赖、签名或 wire behavior。文件新 blob SHA：`d7357958f9b0f8a6c0019cc293b8970e91a69ad1`。

## 精确 SHA 的 GitHub Actions 结果（`a6f54d6...`）

- Go CI [#47343271656](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47343271656) **completed/success**：
  - Go 1.27.x job `145076316402`：release/dependency/API guards、module verify、gofmt、vet、tests、race tests、package build 全部 success。
  - Go 1.26.x job `145076316865`：release/dependency guards、module verify、gofmt、vet、tests、race tests、package build success；public API baseline step 按 workflow 条件 skipped。
- Mobile bindings CI [#47343271476](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47343271476) **completed/success**：
  - Android AAR job `145076315686` success，包含 gomobile bind、AAR archive verify、provenance/checksum 写入和 artifact upload。
  - iOS device+simulator XCFramework job `145076316349` success，包含 XCFramework bind、framework verify、provenance/checksum 与 artifact upload。
  - 上传产物复验 job `145078994326` success；成功下载 Android/iOS 两个产物并校验 checksums、source SHA 与 matching API snapshots。
- 因此，精确测试 SHA `a6f54d617928f2c30be3a885f9303e088ec906c0` 的 Go 双版本、Android、iOS 和 artifact re-verification 均已通过。此前 SHA `478ddc072b0882325fd4a1af3c17de158e984c00` 仍是最新 production-code-bearing checkpoint；本轮 a6f54d6 只增加测试覆盖。
- 本轮没有 live upstream 请求/响应、授权媒体/DRM 或 Android/iOS/TV 实机测试。Synthetic fixture 与 CI 仅证明自动化合同和构建步骤。

## 剩余任务与下一轮优先顺序

1. 当前精确 SHA `a6f54d617928f2c30be3a885f9303e088ec906c0` 的 Go/Mobile 双端 CI 与 artifact re-verification 已全部通过；后续只需在有新提交时核查新 SHA 的真实结果，不要重复引用旧 SHA 作为新提交的证据。
2. 继续 M3 MiniReel/Passport clean-room work。Core 已有 Client-owned 2h playback identity cache 与 bounded exchange seam，但生产 Passport TT/Gorgon provider、注册/激活 wire adapter 和 V103 route lifecycle 接入仍未实现。先形成可信脱敏/固定 wire vectors 与签名输入测试；证据不足时不能猜协议，也不能复制 GPL-3.0 实现。
3. 继续 no-scene Multi 的真实 wire / service acceptance 证据；保留 ContentType=1 guard、单次请求与同 endpoint 明确 404/405 skip，不以源码或 CI 代替线上验收。
4. 根 `LICENSE` 与依赖再分发审查、当前 M2/M3/M4 独立 review、M5 消费端集成、授权媒体/DRM/持续播放和 Android/iOS/TV 实机验收、owner sign-off 仍 PENDING。自动化开发不得等待实机测试，但 stable tag/Release 仍不可创建。

---

# 当前交接（2026-12-04，no-scene Multi V5 fallback 与同端点降级保护）

## 本轮接手、范围与验证基线

- 本轮开始先读取并遵守 `docs/GPT_HANDOFF_PROMPT.md`，检查 `AGENTS.md`、`README.md`、`docs/PROJECT_CHARTER.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md`、`docs/DECISIONS.md`、`Makefile` 与相关 M3 兼容档案。
- 接手时 main HEAD 为 docs-only `e672cb000a2de8aaa24ab3ee7fefefa1707cd959`，前序代码/测试 checkpoint 为 `15f3b29814c8770c972ade989b47c616ab895998`。重新核验其历史 Go/Mobile CI 后，仍以本轮精确 SHA 新跑 CI 为准。
- 只写入 `xiaobei206/beixiaoguo-core` 的 `main`。`Amor5207/lvguo-core` 与 `xiaobei206/openhongguo` 均只读；本轮根据 lvguo main `faa878c3c781b830c0781114751e5bb0f8dbbcdc` 的 no-scene Multi 行为做独立实现，没有复制 GPL-3.0 源码或引入运行时依赖。
- 本轮目标是补齐已完成的契约差异审计所指向的 Core no-scene Multi 独立路线，并防止同一 endpoint 明确不可用后重复发送另一种 body。

## 本轮实现与原子提交记录

1. [`fdb0b3d55eeefaa69103af3c8ee7e802af1cd051`](https://github.com/xiaobei206/beixiaoguo-core/commit/fdb0b3d55eeefaa69103af3c8ee7e802af1cd051) — `feat: add no-scene multi playback fallback`
   - 增加私有 `playbackRouteNoSceneMultiV5`，顺序在 Core 现有 MultiV5 后、真正 Argus/Ladon Legacy 前；保留已有 Dynamic、MultiV5 与 Legacy 语义。
   - 使用 `/novel/player/multi_video_model/v1/`、V5 signing、POST gzip body。Body 包含 `mixed_video_id_map={"1":[episodeID]}`、顶层 `video_id`、`content_type=1` 与 no-scene 的 `biz_param`；省略 `dr_scene` / `caller_scene`。
   - 限定有效 ContentType=1（0 使用默认值 1）；该 route 只尝试一次。Resolver 支持 adapter 以 `MaxRouteAttempts=0` 表示该路线不适用；默认播放预算由 16 调整为 17。增加 deterministic body、ContentType gating、route-order 与 skip 测试。
   - 该中间 SHA 的 Go CI [#47337763727](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47337763727) 在 Go 1.26/1.27 的 gofmt 门禁失败；Mobile run #47337763773 被后续 push 取消。**不计为通过。**

2. [`ccfb3f4f93ead4743269a2421f2d76fcbc416537`](https://github.com/xiaobei206/beixiaoguo-core/commit/ccfb3f4f93ead4743269a2421f2d76fcbc416537) — `style: format no-scene playback route`
   - 修正首轮 gofmt 报告的格式。Go CI [#47337894133](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47337894133) 继而在 `TestPlaybackPreSignedLegacyHostOverrideRejectedBeforeTransport` 中发现测试期望未包含新 route 的调用；该 SHA 不计为通过。Mobile run #47337894148 被后续 push 取消。

3. [`0121b7f0b79d5b6357dfc73c25785732aac72b52`](https://github.com/xiaobei206/beixiaoguo-core/commit/0121b7f0b79d5b6357dfc73c25785732aac72b52) — `test: include no-scene route in legacy terminal case`
   - 修正旧终止错误测试对 route 顺序的期望。精确 SHA Go CI [#47338069100](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47338069100) completed/success：Go 1.26 job `145058453293`、Go 1.27 job `145058453822` 均通过。
   - 精确 SHA Mobile CI [#47338069043](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47338069043) completed/success：Android AAR `145058610480`、iOS XCFramework `145058609400`、上传产物复验 `145059399292` 均通过。此验证点随后由新的端点降级保护代码 supersede。

4. [`9a63bd44e06138309fade82ebaf14f5e241ea238`](https://github.com/xiaobei206/beixiaoguo-core/commit/9a63bd44e06138309fade82ebaf14f5e241ea238) — `fix: avoid retrying unavailable multi-model endpoint`
   - MultiV5 与 no-scene MultiV5 共用 endpoint。若 MultiV5 已被 adapter 按明确 404/405 分类为 `PlaybackFailureRouteUnavailable`，Resolver 不再对同一 endpoint 发送 no-scene body；如果是空 2xx / 解析或校验失败，则保留独立 body 的 fallback 机会。
   - Go CI #47338517163 再次只在 gofmt 对齐失败；Mobile run #47338517126 被后续格式修复 push 取消。**不计为通过。**

5. [`478ddc072b0882325fd4a1af3c17de158e984c00`](https://github.com/xiaobei206/beixiaoguo-core/commit/478ddc072b0882325fd4a1af3c17de158e984c00) — `style: format no-scene endpoint fallback test`
   - 按 Actions gofmt diff 对齐新增测试 map key。
   - 精确 SHA Go CI [#47338791623](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47338791623) **completed/success**：Go 1.27 job `145060921983`、Go 1.26 job `145060922653` 均通过 guards、module verification、gofmt、vet、tests、race tests 与 build。
   - 精确 SHA Mobile CI [#47338791787](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47338791787) **completed/success**：Android AAR job `145060938536`、iOS XCFramework job `145060938993`、上传产物 re-verification job `145061861330` 均通过（含下载后 checksum、source SHA 与 API snapshot 校验）。
   - 这是本轮最终 code-bearing、Go/Mobile 双 CI 均通过的精确 checkpoint。无公开 Go API、Mobile façade 或依赖变化。

## 本轮仍然没有证明的事项

- 本地未执行 Go 命令：当前执行容器 Go 1.23.2 低于项目 Go 1.26+ 要求；Go 测试、race、vet、build 的成功证据来自上面明确列出的 GitHub Actions 精确 SHA。
- no-scene route 的字段/body 与路由策略有 deterministic/fake-transport 测试；没有真实上游抓包/授权服务响应，因此不能声称线上接受。也没有由此证明 DRM 解密、授权媒体持续播放或 Android/iOS/TV 实机播放成功。
- Passport TT/Gorgon 生产 provider、MiniReel 独立 Passport 注册/激活/签名 wire contract、V103 resolver 中的 identity provider 接入、empty-200/110001 refresh policy 仍未完成。当前 Client-owned 2h identity cache 与 bounded exchange 仅提供安全边界，不代表线上 Passport 已可用。
- 根 `LICENSE`、依赖再分发审查、当前 SHA 独立 M2/M3/M4 review、M5 消费端应用集成、旧设备性能与实机验收、owner sign-off 仍开放；不得创建 stable tag/Release。

## 剩余任务与下一轮优先顺序

1. 继续审计 lvguo/OpenHongguo 当前 main 的 MiniReel/Passport 证据，优先形成 Core 自己的脱敏/固定 wire vectors 与签名输入测试；证据不足时不猜生产协议，也不复制 GPL 代码。
2. 将生产 Passport identity provider 与 V103 playback lifecycle seam 接入：明确 TT/Gorgon 生成/持久性/缓存/刷新范围，设备注册/激活请求的签名家族、HTTP/body/headers、失败与 110001/empty-200 刷新分类；对任何不可重放/越权请求保持 fail-closed。
3. 为 no-scene Multi 取得可授权的真实 wire/服务接受证据；维持 ContentType=1 guard、单请求和同 endpoint 404/405 skip，不用 fixtures 代替线上验收。
4. 继续 M2 协议字段边界和 Go/Mobile parity 自动化；为当前 M2/M3/M4 checkpoint 请求独立复审。M5/真实设备工作应在可自动化部分完成后安排，但不能阻止 Core 自动化开发。

---

# 当前交接（2026-12-04，Client.Close 迟到结果保护与目录解析生命周期覆盖）

## 本轮接手与当前代码状态

- 本轮开始先读取并遵守 `docs/GPT_HANDOFF_PROMPT.md`，并检查 `AGENTS.md`、`README.md`、`docs/PROJECT_CHARTER.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md`、`docs/DECISIONS.md`、`Makefile` 和相关 M2/M3 兼容档案。仅写入 `xiaobei206/beixiaoguo-core` 的 `main`；OpenHongguo 与 lvguo 均只读。
- 接手时 main HEAD 为 docs-only `cefc7e7d787ce8344a06af4d5b262f084df4af61`，前序代码/测试 checkpoint 为 `19212fafbc1e7647d6718f87f0f49b3ae6276271`。前序 SHA 的 Go CI #47330416255 与 Mobile CI #47330416313 均 success；该证据只作为本轮起点，不替代本轮 SHA 的验证。
- 本轮发现并修复两类同源生命周期缺口：同步 protocol/parser 忽略 context 时，`Client.Close()` 后可能返回迟到成功；部分目录辅助方法在 HTTP helper 返回后才同步解析/校验，解析阶段原先不在已登记的 Client operation 内。
- 当前代码/测试 checkpoint：`15f3b29814c8770c972ade989b47c616ab895998`。没有改变导出 Go API、Mobile façade 或依赖。

## 本轮代码与原子提交

1. [22a8739b3e5269f358a869f42da4b8e0da2a2dea](https://github.com/xiaobei206/beixiaoguo-core/commit/22a8739b3e5269f358a869f42da4b8e0da2a2dea) — `fix: reject late success after client close`
   - `withClientOperation` 在同步 callback 返回后再次检查 operation context；如果 caller cancel、deadline 或 `Client.Close()` 已取消本次 operation，拒绝发布 callback 的迟到成功/结果。
   - 新增 `TestClientCloseRejectsLateSynchronousOperationSuccess`，用阻塞 callback 复现 Close 与同步 callback 竞态，要求最终返回 `CodeCanceled`。

2. [b7f328cd0a12efde176d1dbaf516da9f2e82e174](https://github.com/xiaobei206/beixiaoguo-core/commit/b7f328cd0a12efde176d1dbaf516da9f2e82e174) — `fix: keep auxiliary catalog parsing in client lifecycle`
   - 首批将 `SearchSuggestions`、`HotSearch`、`SearchCues`、`NewReleases`、`GetSeriesSeasons` 的完整同步调用放入一个 `withClientOperation`。
   - 该中间 SHA 的 Go CI 因 gofmt 失败；后续格式修复后又在另一个中间提交发现测试表语法问题。两次失败均未记为通过，已在后续提交修复。

3. [d09ad11cc7688d41ead4e3e60b0342b94a5d9c7e](https://github.com/xiaobei206/beixiaoguo-core/commit/d09ad11cc7688d41ead4e3e60b0342b94a5d9c7e) — `style: format lifecycle regression tests`
   - 修复 gofmt 报告的对齐/空行。
   - 该 SHA 的 Go CI 随后指出 `catalog_auxiliary_lifecycle_test.go` 测试表缺少一个复合字面量闭合；该 SHA 不记为通过。

4. [37859164f4d2ddaccee66923470f960afd31a176](https://github.com/xiaobei206/beixiaoguo-core/commit/37859164f4d2ddaccee66923470f960afd31a176) — `fix: repair catalog lifecycle test table`
   - 修复测试表语法。该 SHA 的 Go CI #47335372115 和 Mobile bindings CI #47335372108 均 completed/success；作为首批 5 个辅助方法与通用生命周期修复的完整验证 checkpoint。

5. [15f3b29814c8770c972ade989b47c616ab895998](https://github.com/xiaobei206/beixiaoguo-core/commit/15f3b29814c8770c972ade989b47c616ab895998) — `fix: keep remaining catalog parsers in client lifecycle`
   - 同样包裹 `GetCatalogCategories`、`GetCatalogCategoryLanding`、`GetSeriesRecommendations`、`ShortFilterPanel`、`ShortFilter`。
   - 扩展 `TestAuxiliaryCatalogMethodsStayWithinClientLifecycle`：在 fake Transport 和会阻塞的同步 parser 下，覆盖上述 5 个入口及前一提交的 5 个入口。调用 `Client.Close()` 后释放 parser，十个调用都必须以 `CodeCanceled` 结束。
   - 变更只增加私有实现包装和测试，不改变公开函数签名。

## 精确 SHA 的真实自动化结果

- Go CI [#47335774229](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47335774229) 对精确代码 SHA `15f3b29814c8770c972ade989b47c616ab895998` completed/success。Go 1.27.x job `145050619973` 与 Go 1.26.x job `145050620192` 均 success；gofmt、vet、`go test ./...`、`go test -race ./...`、build 和相应 guard 均通过。
- Mobile bindings CI [#47335774361](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47335774361) 对同一 SHA completed/success：Android AAR job `145050620206`、iOS device+simulator XCFramework job `145050620632`、上传产物复验 job `145051912256` 全部 success。产物构建/复验通过不等于 Android/iOS 实机运行或真实服务播放通过。
- 本地未执行 gofmt/vet/test/race/build：当前执行环境的 Go 为 1.23.2，低于仓库要求的 Go 1.26+。本轮 PASS 只来自上述精确 SHA 的 GitHub Actions。
- 中间失败结果如上如实记录，不把失败 SHA 的结果合并到最终 SHA。当前已验证源代码 SHA 是 `15f3b29814c8770c972ade989b47c616ab895998`；本交接文档更新提交本身是 docs-only，不应冒充该代码 SHA 的 CI 结果。

## 审查结论与范围

- `withClientOperation` 的 callback 完成检查补齐了同步 callback 不响应取消时的迟到结果保护；这与既有 operation admission、Close cancel registry、response body 引用计数和 ProfileStore 结果检查共同构成 lifecycle 语义。
- 受 `fetchCatalogExtrasGET` / `fetchCatalogShortFilterPOST` 影响的十个公开目录方法，现已把请求、同步解析与结果验证统一纳入单次 Client operation。其他主要解析路径已在 `withOperationBudget` callback 中同步完成；本轮没有发现需要再加第二层 wrapper 的同类调用。
- 没有新增公开 Go/mobile API、依赖、后台 worker、重试或无界缓存。Fake Transport 结果不证明真实上游签名接受、真实媒体/DRM 或物理设备行为。

## 剩余任务与下一轮工作顺序

1. 继续 M3 no-scene Multi 的独立请求合同审计：只在 method/content-type/body/signing/route placement/fallback 条件有可审计证据和独立 fixture 时实现新的私有 route；不覆盖现有 Multi V5，也不从 GPL-3.0 源码复制实现。
2. 继续 MiniReel/Passport clean-room wire-contract 证据和确定性测试向量；现有 identity cache/exchange seam 尚无生产 Passport provider、注册/激活 wire adapter 或经证实的 empty-200/110001 refresh policy，不臆造协议字段。
3. 继续 M2 目录/详情 schema 与 Go/Mobile JSON parity 审查；仅修复能由现有契约或证据支持的问题。
4. 根 LICENSE 决策、独立 M2/M3/M4 review、M5 消费端集成、真实上游/授权媒体/DRM 及 Android/iOS/TV 实机验收仍 PENDING。不得创建 stable Release/tag。

---

# 当前交接（2026-12-04，系列附属元数据类型/字节边界与 Mobile JSON 回归）

## 本轮接手检查

- 本轮先读取并遵守 `docs/GPT_HANDOFF_PROMPT.md`，并检查 `AGENTS.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md`、`README.md`、`Makefile`、项目章程、M2 协议边界和相关 M2/M3 兼容/审核文档。只写入 `xiaobei206/beixiaoguo-core` 的 `main`。
- 接手时 main HEAD 为 `4b8653c51b314406a1487a476bc3bdcff6c4b483`（docs-only）；前置运行时代码/测试 SHA `9d264401370b627961722ac9c2800b10d84c418e` 的 Go CI #47328592843 与 Mobile bindings CI #47328592794 均 completed/success。Go 双版本、Android AAR、iOS XCFramework 和上传产物复验通过。本地 Go 仍未执行：容器版本 1.23.2 低于项目要求 1.26+。
- 本轮重点复核 `catalog_v103.go`、`catalog_detail.go`、SeriesBatch parser、`bindings/mobile/series_secondary_metadata_test.go` 和现有 Dynamic playback tests；没有增加新的公开 API 或依赖。

## 本轮代码与原子提交

1. [8b39b3d1a9fb2e3bc633c28c57f5e0fbbdfbc3ff](https://github.com/xiaobei206/beixiaoguo-core/commit/8b39b3d1a9fb2e3bc633c28c57f5e0fbbdfbc3ff) — `fix: harden series secondary metadata parsing`
   - 将 V1.0.3 `secondary_infos[].data_type` 的 wire 字段改为 `json.RawMessage`，并使用既有的严格 scalar/int 解析能力。
   - 非空 content 行接受 JSON integer 或 decimal integer string，保留合法的 kind 0 与未知未来 kind（上限 10000）；缺失/null、fraction、bool、object、负数和超界 kind 拒绝。content/schema 仍要求字符串。
   - 增加 malformed type matrix，以及 subtitle、right_text、secondary text 512/513 UTF-8 byte 和 schema 2048/2049 UTF-8 byte 边界测试；SeriesBatch fixture 同时覆盖 string-encoded kind。
   - 该 SHA 的 Go CI #47330024142 两个 Go job 均在 `make fmt-check` 失败，未执行 vet/test/race/build。准确 job log 显示 test 文件多出一个空行；这是格式门禁失败，不将此 SHA 记为通过。Mobile run #47330024063 被后续 push 取消。
2. [6d77b8eaaa4d723ad147bbb0f402f60ea8fd633f](https://github.com/xiaobei206/beixiaoguo-core/commit/6d77b8eaaa4d723ad147bbb0f402f60ea8fd633f) — `style: format series metadata regression tests`
   - 删除被 gofmt 指出的冗余空行。其 Go CI #47330121062 completed/success，Go 1.26.x job 145031362376 与 Go 1.27.x job 145031361907 均成功。
   - 该 SHA 的 Mobile run #47330121141 在下一次 push 前未完成；不将其当作已验证的 Mobile 结果。
3. [19212fafbc1e7647d6718f87f0f49b3ae6276271](https://github.com/xiaobei206/beixiaoguo-core/commit/19212fafbc1e7647d6718f87f0f49b3ae6276271) — `test: verify mobile string metadata kind compatibility`
   - Mobile façade 的 fake server fixture 将首条 secondary row 的 `data_type` 改为字符串 `"17"`，仍断言 Core 输出 Kind 为整数 17，并继续验证现有 JSON fields/profile envelope。用于验证 wire string → Core typed model → Mobile JSON 的完整兼容路径。

## 精确 SHA 的自动化结果

- Go CI [#47330416255](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47330416255) 对精确 SHA `19212fafbc1e7647d6718f87f0f49b3ae6276271` completed/success。Go 1.26.x job 145032318991 与 Go 1.27.x job 145032319394 均 success；gofmt、vet、`go test ./...`、`go test -race ./...`、build 成功。依赖/license guard 成功；Public Go/mobile API baseline guard 在 Go 1.27 job 成功，Go 1.26 job 按 workflow 条件 skipped。
- Mobile bindings CI [#47330416313](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47330416313) 对精确 SHA `19212fafbc1e7647d6718f87f0f49b3ae6276271` 最终 completed/success。Android AAR job 145032377115、iOS device+simulator XCFramework job 145032377729、uploaded-artifact re-verification job 145033677792 全部 success；产物构建、third-party notices、archive verification、provenance/checksums、source SHA 与 API snapshots 复验均通过。Mobile CI 不代表真实设备运行或上游媒体播放验收。
- 本地未执行 Go tests/race/vet/build/gofmt：容器 Go 1.23.2 低于要求的 Go 1.26+。所有 PASS 均来自上述 Actions 的精确 SHA，而非本地测试或源码目测。
- 后续 docs-only commit 不得被误写成跑过 Go/Mobile CI；代码/测试 checkpoint 是 `19212fafbc1e7647d6718f87f0f49b3ae6276271`。

## 审查结论与现有边界

- `data_type` string/number 不兼容和缺省值被静默误当 kind 0 的问题已修复；测试锁定整数/整数字符串的接受边界及严格拒绝项。UTF-8 限额按 Go `len(string)` 的字节语义验证。
- `CatalogSeriesDetail` 与 Mobile façade 对外 JSON 形状未改变；没有新增 root Go/mobile API。现有 `bindings/mobile/series_secondary_metadata_test.go` 也验证 string kind 被规范化为整数 Kind 后输出。
- 复查 Dynamic route 已有 fake-transport/client/signer 自动化矩阵：401/403/429/503 terminal HTTP errors 不继续到后续路线；empty HTTP 200 和 malformed Dynamic group 记录失败并允许既定 Multi fallback；共享 request budget、caller cancellation、timeout 均有 route-specific tests。Dynamic E2E 还覆盖两个受保护 representation 的 KeyMaterial 独立保留，以及选择 1080p 后仅选中流的 KeyMaterial 对应选中流。这些是本轮核验的既有覆盖，不冒充本轮新增测试。
- 复核 `apiOrigins()` 返回 B→A 顺序是为 VideoTab host failover；Single/Multi/Dynamic 选择列表最后一个 primary A，只有 VideoTab 使用 B→A 两次尝试。当前实现与测试一致，本轮未改。
- MiniReel 独立身份的 Client-owned 2h process-local cache 与 bounded exchange seam 已存在；Provider 默认 nil，没有 Passport TT/Gorgon wire adapter、注册/激活契约或 V103 route 集成。不能由此宣称 MiniReel 已接入或 110001 已解决。需要可审计 wire evidence 和独立 deterministic vectors 后再实现。
- lvguo no-scene Multi 与 Core 当前 MultiV5/Argus-Ladon Legacy 是不同请求契约；差异审计已完成，但 no-scene Multi 仍未实现。不得覆盖旧 Multi body 或将 GPL-3.0 参考源码/常量带入 Core。Spade 完整解密、真实服务接受、授权媒体/DRM 连播与 Android/iOS/TV 实机行为仍无证据。

## 下一轮可执行工作

1. 继续核实 no-scene Multi 的 content type、body/signing、route placement 和 fallback 条件；有足够独立 wire fixture 后新增独立私有 route/builder，不改写当前 MultiV5/Legacy。
2. 继续 MiniReel/Passport clean-room 协议证据与确定性 test vectors；无证据前不臆造字段、TT 加密、Passport Gorgon、activation best-effort 或 empty-200/110001 refresh policy。
3. 继续 M2 对其他已映射 wire 字段和 Mobile façade 的 type/size/parity 审查；series secondary metadata 本轮已覆盖。
4. 根 LICENSE/依赖再分发法律确认、独立 M2/M3/M4 review、M5 消费端集成、真实 upstream/授权媒体/DRM、Android/iOS/TV 实机验收仍 PENDING；不创建 stable Release/tag。

---

# 当前交接（2026-12-04，Playback 生命周期收口与受限播放身份 Exchange Seam 完成）

## 本轮接手与审查

- 本轮开始先读取并遵守 docs/GPT_HANDOFF_PROMPT.md，并检查 AGENTS.md、docs/HANDOFF.md、docs/ROADMAP.md、README.md、docs/PROJECT_CHARTER.md、docs/DECISIONS.md、Makefile 和相关兼容档案。只向 xiaobei206/beixiaoguo-core 的 main 写入。
- 本轮还读取了 docs/compatibility/2026-12-04-lvguo-dynamic-playback.md、2026-12-04-openhongguo-lvguo-absorption-status.md、2026-12-04-minireel-playback-identity-audit.md，以及 OpenHongguo 的吸收档案。它们用于厘清 MiniReel 身份生命周期与 Passport 协议证据边界；lvguo/OpenHongguo 均只读，没有修改其仓库。
- 初始 main HEAD 为 0428b0332acc78276a2b8d43f754fad30e7ff39c（docs-only），其代码验证基线 bc66285c2b0bb48deca2e2a747ee288b426c5984 的 Go 与 Mobile CI 均已通过。本轮对初始代码、CI 和当前主线重新审查，没有把旧 SHA 的状态挪用到本轮提交。

## 本轮运行时代码与原子提交

1. [15ef7881327c2648f93abc75b17c406d0b369a1a](https://github.com/xiaobei206/beixiaoguo-core/commit/15ef7881327c2648f93abc75b17c406d0b369a1a) — fix: scope playback resolution to client lifecycle。
   - ResolvePlayback 在 device preflight、所有 route/fallback 和同步 protocol parse 外层 admission 一次 withClientOperation，内部沿用同一 playback request budget。
   - 在 resolver 返回前再次检查 operation context；若 caller cancel、deadline 或 Client.Close 已取消 context，则丢弃迟到的 Playback/Selection 结果并返回取消错误。
   - 新增阻塞 protocol parser 回归：解析期间调用 Client.Close，放开 parser 后不允许发布成功播放结果。该 SHA 的 Go CI #47327873542 与 Mobile bindings CI #47327873406 均 completed/success。

2. [41d80d851b1eedeb4bdc94eb5281d61573f6b8b7](https://github.com/xiaobei206/beixiaoguo-core/commit/41d80d851b1eedeb4bdc94eb5281d61573f6b8b7) — feat: add bounded playback identity exchange seam。
   - Client 持有独立的 2 小时 process-local playback identity cache；Client.Close 会关闭/清空该 cache，并取消和唤醒在途 refresh/waiters。
   - 新增私有 playbackIdentityProvider 与 playbackIdentityExchange。Provider 不接收 Client、Transport 或 caller context，只拿到绑定到本次 refresh operation 的 exchange callback。
   - getPlaybackIdentity 要求 context 中存在同一 Client 的活跃 operation 和 requestBudget。Exchange 只能经由 doWithPolicy，复用已有 budget、requestSlots、timeout、响应体上限和 redirect policy；仅允许 HTTPS POST、拒绝 authority override，并在发送前校验可重放请求体大小。对于不能由 Client 集中保证 redirect policy 的自定义 legacy Transport，明确 fail closed。
   - 该提交随后由下一轮原子提交替代验证；它自己的 CI 因更快后续 push 被取消，不记作通过。

3. [d979a6af568ca16ade2524dff1bbcecff498304c](https://github.com/xiaobei206/beixiaoguo-core/commit/d979a6af568ca16ade2524dff1bbcecff498304c) — test: cover bounded playback identity exchanges。
   - 新增 fake provider/RoundTripper 回归：单次 operation budget、requestSlots 并发上限、请求体 byte limit、签名请求禁止重定向、caller cancel、Client.Close、single-flight 和 catalog ProfileStore 字节隔离。
   - 该 SHA 的 Go CI #47328433260 在 go vet 因测试文件中未使用的 sync import 失败；因此该 SHA 不记为通过。其 Mobile run #47328433139 被后续 push 取消。失败原因已从精确 job log 核实。

4. 最终修正与测试提交：[9d264401370b627961722ac9c2800b10d84c418e](https://github.com/xiaobei206/beixiaoguo-core/commit/9d264401370b627961722ac9c2800b10d84c418e) — fix: close bounded identity exchange request bodies。
   - 删除未使用 import，并用 exactly-once body-close wrapper 保证 provider 原始请求体与经 size-check 后实际发送的 clone body 均被收尾。
   - 这是本轮最终运行时代码/测试 checkpoint。新增实现未改变 public Go/mobile API，也没有增加依赖；Go CI 的 public API baseline guard 实际通过。

## 精确 SHA 的真实 CI 结果

- Go CI [#47328592843](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47328592843)：completed/success。Go 1.26.x job 145026088074 与 Go 1.27.x job 145026087614 均 success；包括 dependency/API guards、module verify、gofmt、vet、go test ./...、go test -race ./...、go build ./...。
- Mobile bindings CI [#47328592794](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47328592794)：completed/success。Android AAR job 145026246254、iOS device+simulator XCFramework job 145026245789、上传产物复验 job 145027215528 均 success；两个平台均完成 notices、构建验证、provenance/checksum 与 artifact 上传，复验 job 成功。
- 本地未执行 Go 命令：当前容器 Go 1.23.2 低于项目要求的 Go 1.26+；浅克隆仓库曾因 DNS 无法解析 github.com 失败。本轮所有 PASS 均只来自上述精确 SHA 的 GitHub Actions，不把文件审查或早期 SHA 的结果冒充本轮测试。
- 15ef788 的 lifecycle 修复也有其精确 SHA 的双 CI success；中间 41d80d8 是取消，d979a6a 的 Go CI 失败已如实记录。最终完整 Go + Mobile 证据以 9d264401370b627961722ac9c2800b10d84c418e 为准。

## 当前实现边界与审查结论

- 播放 resolver 的全部同步工作现在处于 Client 生命周期 operation 内，解决了同步 parser 期间 Client.Close 无法统一取消、以及 parser 迟到返回成功结果的缺口。
- Playback identity cache 目前只建立 Client 所有权和受限 exchange seam；Fake provider 证明预算、并发、请求/响应资源边界和取消路径。没有 Passport provider / TT wire adapter，没有注册/激活请求合同，也没有把 cache 接入实际 V103 routes。当前 provider 默认 nil，因此既有播放路线的身份行为没有被改变。
- 兼容审计明确指出：MiniReel identity 与 catalog DeviceProfile 应隔离；empty HTTP 200 与业务码 110001 是不同事实，不应无证据地一概刷新身份；401/403、429、5xx、malformed response、cancel/timeout 不应无条件注册。lvguo 源码声明 GPL-3.0，禁止复制代码/常量表或将其引为运行时依赖。
- 尚无足够可审计的 Passport 确定性请求/响应测试向量。不得臆造 TT 加密、Passport Gorgon、注册字段/签名、激活 best-effort 语义或 empty-200/110001 刷新触发条件；在证据补齐前，本轮只做了安全 seam，没有虚构线上协议实现。
- Fake fixtures / CI 不证明当前红果服务接受注册、授权媒体连续播放、DRM 实际解密或真实设备表现。

## 剩余工作与下一轮顺序

1. 先补 Passport/MiniReel wire contract 的可审计证据与独立确定性 test vectors；在此之前不实现生产 provider。具备证据后再在该 seam 上实现 provider，并以同一 playback operation 总预算覆盖 register/activate/refresh/route retry；只有已证实可恢复的响应才允许同一路线最多重试一次。
2. 继续补 M3 Dynamic route 的 401/403、429、5xx、cancel/timeout、empty-200、budget-exhaustion 和 per-stream DRM KeyMaterial 矩阵；单独审计 lvguo no-scene Multi fallback，不改写旧 Multi body，除非独立 fixture 证明差异。
3. 继续 M2 已映射 series secondary metadata 的类型错配、极端边界与 Go/Mobile JSON parity。
4. 根 LICENSE/依赖再分发法律确认、M2/M3/M4 独立审核、M5 消费端集成、真实 upstream/授权媒体/DRM 与 Android/iOS/TV 实机验收仍 PENDING；不创建 stable Release/tag。

---
# 当前交接（2026-12-04，Client.Close 同步取消与迟到 ProfileStore 结果保护完成）

## 本轮接手与审计

- 开始工作前已读取并遵守 `docs/GPT_HANDOFF_PROMPT.md`，同时检查 `AGENTS.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md`、`README.md`、`docs/PROJECT_CHARTER.md`、`docs/DECISIONS.md`、`Makefile`。只对 `xiaobei206/beixiaoguo-core` 主线执行写入。
- 本轮初始 `main` HEAD：`75e8922ee356010fea2de42c2b29be920e25bd75`（docs-only）。前置运行时代码 checkpoint `5449448ec0e61a5c712827e84b29b7e8148ddfc8` 的 Go CI #47317694004 与 Mobile CI #47317694046 均 success；该证据只作为接手基线。
- 复核 `client.go`、`transport.go`、`errors.go` 与已有 client tests，确认原 `Client.Close()` 仅关闭 idle connections：不能拒绝关闭后的新 operation，也没有主动取消在途 RoundTripper、调用方尚未读取完的 response body 或 ProfileStore callback。
- 本执行环境未能 shallow clone GitHub（DNS 无法解析 github.com），容器 Go 版本仅为 1.23.2，而项目要求 Go 1.26+；未执行本地 Go test/race/vet/gofmt/build。所有通过结论均来自 GitHub Actions 的精确 SHA，不把源码检查冒充测试。

## 本轮实现、修复迭代与最终 SHA

- 初始实现提交：[`20dd3fe6e437554f1d2940bb27acd1920d979dbd`](https://github.com/xiaobei206/beixiaoguo-core/commit/20dd3fe6e437554f1d2940bb27acd1920d979dbd)。它先引入 Client lifecycle cancellation、response body operation 引用与四组基础测试。Go CI #47325223191 在 fmt-check 因一处测试方法空格对齐停止，未进入测试阶段。
- 格式修复提交：[`3e50eed1364abb174b97f05d67ed325ad4488a58`](https://github.com/xiaobei206/beixiaoguo-core/commit/3e50eed1364abb174b97f05d67ed325ad4488a58)。该 SHA 首轮 Go CI #47325304437 与 Mobile CI #47325304505 均 success，证明基础生命周期实现可编译、测试和绑定构建通过。
- 随后新增了 ProfileStore callback 即使忽略取消也不得迟到发布成功的测试与后置 context 检查。提交 `16a4a93a093ed7af65ad11a33dd25c32cf7343e6` 的第一次 CI 因测试文件多余空行的 fmt-check 停止；格式修复 SHA `87ee6f2b3ba98f4ac769b0a175a569e329114515` 的 Go 测试随后暴露真实缺陷：用 `context.AfterFunc(ClientRoot, cancel)` 通知 operation context 是异步调度，Client.Close 返回后，忽略 context 的 ProfileStore Load/Save/Delete callback 可能立刻迟到返回 nil，导致成功穿透。对应测试的三个子用例均失败，未把该 SHA 记为通过。
- 最终修复提交：[`bc66285c2b0bb48deca2e2a747ee288b426c5984`](https://github.com/xiaobei206/beixiaoguo-core/commit/bc66285c2b0bb48deca2e2a747ee288b426c5984) — `fix: synchronously cancel active client operations on close`。最终实现放弃依赖异步 root-context AfterFunc，改用 Client 私有活跃 operation registry：operation 在生命周期锁内 admission 并登记；Close 在同一锁内标记 closed 并直接调用所有登记 operation 的 CancelFunc。operation 引用计数在无 response body 时于 callback 返回释放；response body 保留引用直到 EOF/Close/request deadline/Client.Close 触发 `boundedResponseBody.finish()`，由原有 `sync.Once` 确保底层 body Close 与 requestSlots release 各一次。关闭后新调用稳定返回 `CodeCanceled`。
- `LoadProfile`、`SaveProfile`、`DeleteProfile` 全部走相同 operation context；Store callback 即使忽略取消并返回成功，Core 也会再次检查 context，拒绝迟到的 Load 结果、Save/Delete 成功回报，以及 Delete 后的 activation-cache 清理。Delete 仍使用原 device lock。
- 新增/扩展 `client_lifecycle_test.go` 覆盖：关闭取消在途 RoundTripper 并拒绝新请求；关闭取消已返回 body 的阻塞 Read、底层 body exactly-once close 和 request slot release；ProfileStore Load 取消；Load/Save/Delete callback 在 Close 后忽略取消并返回成功时仍报告 CodeCanceled；迟到 Delete 不得清理 activation cache；16 个并发 Close 幂等。
- ADR-0023 已写入 `docs/DECISIONS.md`。未新增依赖、未变更公共 API、签名或 wire protocol。

## 最终精确 CI 结果（绑定 SHA bc66285）

- Go CI [#47326330056](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47326330056)：completed/success。Go 1.26.x job `145018303872` 与 Go 1.27.x job `145018304528` 均 success，包含依赖/API guards、module verify、gofmt、vet、`go test ./...`、`go test -race ./...`、`go build ./...`。
- Mobile bindings CI [#47326330564](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47326330564)：completed/success。Android AAR job `145018495285`、iOS device+simulator XCFramework job `145018494543`、uploaded-artifact re-verification job `145019405292` 全部 success。复验确认上传产物 SHA-256、source commit/run ID、Go module sums、public API snapshots 与 third-party notices 一致。
- 上述两条 CI 都绑定精确运行时代码/测试 SHA `bc66285c2b0bb48deca2e2a747ee288b426c5984`，不是文档 SHA。GitHub Actions 是本轮实际 Go 自动化测试和 Android/iOS 绑定验证证据；并未运行真实 upstream、Passport 注册、授权媒体/DRM 解密或 Android/iOS/TV 实机播放。

## 剩余任务与下一轮优先级

- 下一最高优先级：把现有私有 `playbackIdentityCache` 接入 playback operation，但只采用受 Client 控制的私有 exchange seam。Provider 不得持有独立 Transport 或直接自行发 HTTP；注册/刷新 exchange 只能使用 Client 提供的受限请求构造/交换能力，实际网络 I/O 必须由 Client 在当前 playback operation context 中走 `doWithPolicy`，复用同一个 request budget、requestSlots、timeout、响应体上限与 redirect policy。先用 fake provider/RoundTripper 覆盖 budget exhaust、caller cancel、Client.Close、single-flight、失败回滚、catalog ProfileStore 字节完全隔离。
- 没有 deterministic Passport 请求向量/协议证据前，不实现 Passport wire format，也不猜测 empty-200/`110001` 的身份刷新触发条件；不能把 identity cache 单元测试说成 MiniReel/真实播放链完成。
- 随后继续 M2 已映射 series secondary metadata 的类型错配、极端边界与 Mobile JSON parity；继续 M3 Dynamic terminal/error/DRM-KeyMaterial 与 no-scene Multi fallback 的独立契约审计。避免重复实现已有 multi-season、related IDs、`CatalogNovel` 和 secondary metadata。
- 根 LICENSE、依赖再分发法律确认、M2/M3/M4 独立审核、M5 消费端集成、真实 upstream/授权媒体/DRM 与 Android/iOS/TV 实机验收仍 PENDING；不创建 stable Release/tag。

---

# 当前交接（2026-12-04，Client.Close 生命周期实现与精确 CI 完成）

## 本轮接手核验

- 已先读取并遵守 `docs/GPT_HANDOFF_PROMPT.md`，并复核 `AGENTS.md`、`README.md`、`docs/PROJECT_CHARTER.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md`、`docs/DECISIONS.md` 与 `Makefile`。本轮只修改 `xiaobei206/beixiaoguo-core`；OpenHongguo/lvguo 仅作只读参考。
- 本轮接手时 GitHub `main` HEAD 为 `75e8922ee356010fea2de42c2b29be920e25bd75`（docs-only）。更早的 HANDOFF/ROADMAP 代码 checkpoint 已过时；本轮重新确认精确运行时代码 SHA 与 Actions，不沿用旧 CI 结论。
- 精确前置代码/测试 SHA `5449448ec0e61a5c712827e84b29b7e8148ddfc8` 的 Go CI #47317694004 与 Mobile bindings CI #47317694046 均已 success；它们只作为本轮开始时的基线，不覆盖本轮新增代码。
- 重新审查 `client.go`、`transport.go`、`errors.go` 与 `client_test.go`，确认此前 `Client.Close()` 只关闭 idle connections；没有拒绝 Close 后的新请求，也不能取消正在执行的 RoundTripper、已返回的 response body 或 ProfileStore callback。公开 `Do/DoSigned` 与各高层 operation 已有统一 budget wrapper，response body 的 request slot 由 `boundedResponseBody.finish()` 管理。

## 本轮实现与原子提交

- 运行时代码实现提交：[`20dd3fe6e437554f1d2940bb27acd1920d979dbd`](https://github.com/xiaobei206/beixiaoguo-core/commit/20dd3fe6e437554f1d2940bb27acd1920d979dbd) — `fix: enforce client close lifecycle cancellation`。
- 格式修复及最终验证提交：[`3e50eed1364abb174b97f05d67ed325ad4488a58`](https://github.com/xiaobei206/beixiaoguo-core/commit/3e50eed1364abb174b97f05d67ed325ad4488a58) — `style: format client lifecycle tests`。最终验证 SHA 包含前述完整实现；后续文档更新不改变该运行时代码快照。
- `client.go` 增加私有 Client 生命周期锁、closed 状态和根 context。每个通过 `withOperationBudgetLimit` 的公开操作在同一 lifecycle lock 下 admission；Close 幂等地标记 closed 并取消根 context，后续调用以稳定 `CodeCanceled` 拒绝。
- operation context 用引用计数管理：普通操作返回后，如果 Do 已返回仍需读取的 response body，则 body 保留 operation 引用；EOF、显式 Close、请求 deadline 或 Client.Close 触发 `boundedResponseBody.finish()`，一次性关闭 body、取消 request context 并释放 request slot/operation 引用。这样不会在 `Do` 返回时过早取消正常响应体。
- `LoadProfile`、`SaveProfile`、`DeleteProfile` 也在同一个 Client 生命周期上下文中执行；Delete 仍使用现有 device lock。未引入新依赖、未修改公开 API/签名/协议。
- 新增 `client_lifecycle_test.go`，覆盖：关闭取消在途 RoundTripper 并拒绝后续请求；关闭取消已返回 body 的阻塞 Read、底层 body 只 Close 一次且 request slot 释放；关闭取消 ProfileStore.Load 并拒绝后续 LoadProfile；16 个并发 Close 幂等。ADR-0023 已写入 `docs/DECISIONS.md`。

## 精确测试和 CI 证据

- 首次实现 SHA `20dd3fe6e437554f1d2940bb27acd1920d979dbd` 的 Go CI #47325223191 两个 Go job 因 `client_lifecycle_test.go` 一处 gofmt 空格对齐不一致而在 `make fmt-check` 停止；job log 明确指出格式差异，本次没有把它记为测试通过。
- 修正后的最终 SHA `3e50eed1364abb174b97f05d67ed325ad4488a58`：
  - Go CI [#47325304437](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47325304437)：completed/success。Go 1.26.x 与 1.27.x 两个 job 均通过依赖/API drift guards、module verify、gofmt、vet、`go test ./...`、`go test -race ./...` 与 `go build ./...`。
  - Mobile bindings CI [#47325304505](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47325304505)：completed/success。Android AAR job `145014972098`、iOS device+simulator XCFramework job `145014972485`、上传产物复验 job `145015835188` 均 completed/success；artifact re-verification 验证两端 SHA-256、source commit/run ID、Go sums、public API snapshots 与 notices 一致。
  - 本地没有可用的项目 Go 工具链/checkout：容器 Go 1.23.2，而项目要求 Go 1.26；shallow clone 因 DNS 无法解析 github.com 失败。因此本轮**没有**声称本地 gofmt/test/race/vet/build 通过。上述是 GitHub Actions 对精确 SHA 的真实执行结果。
- 没有进行真实 upstream、Passport 注册、授权媒体/DRM 解密或 Android/iOS/TV 实机验收；CI 不代表这些门禁完成。

## 审查结论、限制与下一轮优先级

- 本轮解决了 HANDOFF 中记录的 Client.Close 生命周期缺口；operation context 覆盖高层 budget wrapper 与 ProfileStore API。Close 触发取消，但不会等待忽略 context 的自定义 Transport/ProfileStore callback；注入实现仍必须遵守 context contract。这个边界已经写入 ADR-0023。
- 下一最高优先级：将现有 `playbackIdentityCache` 以**受 Client 控制的私有 exchange seam** 接入 playback operation；provider 不得持有独立 Transport 或直接发 HTTP，只能通过 Client 提供的受限请求构造/交换能力。所有注册/刷新 exchange 必须共享当前 playback operation context、同一 request budget、`doWithPolicy`、并发槽位、timeout、响应体上限与 redirect policy。先补 fake provider/RoundTripper 测试，覆盖预算耗尽、caller cancel、Client.Close、single-flight、失败回滚和 catalog `ProfileStore` 字节不变。
- 没有 deterministic Passport 请求向量/协议证据前，不实现 Passport wire format，也不猜测 empty-200/`110001` 的身份刷新触发条件；不能将 MiniReel identity cache 单元测试说成播放链路完成。
- 随后继续 M2 已映射 series secondary metadata 的类型错配、极端边界与 Mobile JSON parity，以及 M3 Dynamic terminal/error/DRM-KeyMaterial、no-scene Multi fallback 的独立契约测试。不得重复实现已有 multi-season、related IDs、`CatalogNovel` 和 secondary metadata。
- 根 LICENSE、依赖再分发法律确认、M2/M3/M4 独立审核、M5 消费端集成、真实 upstream/授权媒体与 Android/iOS/TV 实机验收仍 PENDING；不创建 stable Release/tag。

---

# 当前交接（2026-12-04 19:02 +0800，复核 main/CI 并确定 identity exchange 下一步）

## 本轮接手复核

- 已先读取并遵守 `docs/GPT_HANDOFF_PROMPT.md`，并检查 `AGENTS.md`、`README.md`、`docs/PROJECT_CHARTER.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md` 与 `Makefile`。本轮范围仅限 `xiaobei206/beixiaoguo-core`；OpenHongguo/lvguo 只读。
- GitHub 当前 `main` HEAD 经 GitHub commits API 确认为 `5485d103e437bd6d83e1f8543ed31f22f1cc5641`（`docs: pin identity audit handoff commit`）。本轮开始时 HANDOFF 顶部仍引用 `c350f8e...`，已落后；此前记录的本轮前一文档提交为 `651842bfa615307ef718a740d299094b99e8fa24`。
- 最新运行时代码/测试 SHA 仍为 `5449448ec0e61a5c712827e84b29b7e8148ddfc8`。重新读取 Actions runs 后确认：
  - Go CI run [#47317694004](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47317694004)：completed/success。
  - Mobile bindings CI run [#47317694046](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47317694046)：completed/success。
  - 两个 run 均绑定精确 SHA `5449448...`；既有 run/job 记录表明 Go 1.26.x/1.27.x、Android AAR、iOS XCFramework 与 artifact re-verification 均成功。此证据不覆盖 docs-only HEAD `5485d103...`。
  - 较新的 `0134ea92...` 两条 workflow 曾 cancelled；取消不等于测试失败，也不能用旧 SHA 的 success 覆盖它。
- 复核 `playback_identity.go`、`playback_identity_test.go`、`client.go` 与 `playback.go`：identity cache 仍为私有、独立状态组件，尚未接入 Client/Playback operation；现有播放请求通过 `doWithPolicy` 使用 operation request budget 与 `requestSlots`。目前没有可审计 Passport wire contract，不能臆造注册/刷新字段或触发条件。
- 本执行环境只有 GitHub 远程读写 connector，没有本地 checkout 与 Go toolchain。本轮未执行本地 `go test`、`go test -race`、`go vet`、`gofmt`、`go build` 或 gomobile；未进行真实 upstream、授权媒体/DRM 或 Android/iOS/TV 实机验证。

## 本轮审查结论与交接

- 未发现足以证明 identity cache 自身存在新缺陷的证据；现有自动化用例已覆盖 TTL、forced generation、single-flight、等待者取消、失败回滚、Close 取消/拒绝复用及 Close 后 provider 忽略取消的迟到成功拒绝。
- 本轮没有提交运行时代码。当前环境无法运行 Go 测试，且 provider seam 若允许任意 callback 直接访问 Transport，就无法强制其复用同一 playback operation budget 与 `requestSlots`；在没有本地可执行测试和协议证据时贸然接线会引入身份/预算边界风险。本次没有把源码阅读描述为测试通过。
- 下一轮最高优先级仍是设计受 Client 控制的私有 identity exchange seam：provider 只能构造/描述请求或使用 Client 提供的受限 exchange 能力；实际 exchange 必须由 Client 在现有 playback operation context 中调用 `doWithPolicy`，禁止 provider 持有 Transport、创建嵌套 budget 或绕过 `requestSlots`。先补 fake provider/transport 测试，覆盖预算耗尽、取消、Close、single-flight、失败回滚及 catalog `ProfileStore` 字节隔离，再考虑任何真实协议 adapter。
- 随后继续 M2 已映射 series 附属字段的类型错配/极端边界与 Mobile JSON parity 审计，以及 M3 Dynamic terminal/error/DRM-KeyMaterial、no-scene Multi fallback 契约核查。
- 根 LICENSE、依赖再分发确认、M2/M3/M4 独立审核、M5 消费端集成、真实 upstream/授权媒体/DRM 与 Android/iOS/TV 实机验收仍为 PENDING；不创建 stable Release/tag。


# 当前交接（2026-12-04 18:56 +0800，复核精确 CI 并校准主线文档状态）

## 本轮接手复核

- 已按要求先读取 `docs/GPT_HANDOFF_PROMPT.md`，并检查 `AGENTS.md`、`README.md`、`docs/PROJECT_CHARTER.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md` 与 `Makefile`。当前明确的持续开发要求优先于历史暂停记录；本轮仅操作 `xiaobei206/beixiaoguo-core`。
- GitHub 最近提交列表最新记录为 docs-only commit `8e842f33b6fa0fbcf4ae447f6001fdb860f3c329`（`docs: record handoff commit provenance`）；此前 HANDOFF 顶部仍引用 `2cdf8bd...`，属于过时的文档 HEAD。最近可验证的运行时代码/测试 SHA 仍为 `5449448ec0e61a5c712827e84b29b7e8148ddfc8`，本轮没有把 docs-only commit 当作代码验证 SHA。
- 独立重新查询精确 SHA `5449448...` 的 Actions jobs：
  - Go CI run [#47317694004](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47317694004)：Go 1.26.x 与 1.27.x 两个 job 均 completed/success；module verify、format、vet、tests、race tests、build 等步骤成功。
  - Mobile bindings run [#47317694046](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47317694046)：Android AAR、iOS XCFramework、上传产物复验三个 job 均 completed/success；复验步骤确认 checksums、source SHA 与 API snapshots。
- 代码 SHA `5449448...` 的 Mobile/Go CI 状态现已由本轮直接读取 job 结果确认，不再是上一轮“查询时 pending/queued”的旧状态。CI 证据只覆盖该代码 SHA。
- 当前执行环境没有本地 checkout / Go toolchain；本轮未执行本地 `go test`、`go test -race`、`go vet`、`gofmt` 或 gomobile。未进行真实服务、Passport wire、授权媒体/DRM 或 Android/iOS/TV 实机验收。
- 复核 `playback_identity.go`、相关 cache tests、`client.go`、`playback.go` 与 MiniReel identity audit：cache 仍是私有隔离状态层，尚未接入 Client/Playback operation；现有 Client 的 playback budget、requestSlots 和 device preflight 有各自边界。没有协议向量时，不实现 Passport wire 或凭猜测触发身份轮换。当前最有价值的自动化切片仍是先完成受控 provider/exchange callback 的预算与并发槽位设计，再以 fake transport 验证单一总预算和 ProfileStore 隔离；不得在此之前增加网络刷新行为。

## 本轮提交与下一步

- 本轮没有修改运行时代码：审查确认 provider 接入需要先证明不会嵌套预算或旁路 `requestSlots`，且没有足够协议证据安全实现 Passport 请求。为避免未经测试的协议/并发改动，本轮仅校准本交接文档中的主线与 CI 证据。
- 下一轮最高优先级：审计 `withPlaybackRequestBudget`、`requestBudget.consume`、`doWithPolicy`、`requestSlots` 与 `ResolvePlayback` 的完整调用链，定义仅接受受控 exchange callback/operation context 的私有 provider seam；以 fake provider/transport 覆盖预算耗尽、取消、Close、失败回滚、single-flight 和 catalog ProfileStore 字节不变。随后继续 M2 series 附属字段 Mobile JSON parity、M3 Dynamic terminal/error/DRM-KeyMaterial 与 no-scene Multi fallback 契约核查。
- 根 LICENSE、依赖再分发确认、M2/M3/M4 独立审核、M5 消费端集成、真实 upstream/授权媒体/DRM 与 Android/iOS/TV 实机验收仍为 PENDING；不创建 stable Release/tag。

---

# 当前交接（2026-12-04 18:52 +0800，复核 playback identity CI 并确认下一开发切片）

## 本轮接手复核与真实状态

- 本轮先读取并遵守 `docs/GPT_HANDOFF_PROMPT.md`，并检查 `AGENTS.md`、`README.md`、`docs/PROJECT_CHARTER.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md`、`Makefile`，以及 MiniReel identity audit、OpenHongguo/lvguo absorption status。维护者当前明确要求持续开发，覆盖历史暂停说明；OpenHongguo 与 lvguo 仅作只读参考。
- GitHub 最近提交核对到 main 文档 HEAD：`2cdf8bd40dd0c17e534d37c76690262d31af5f39`（docs-only，`docs: pin final main and CI handoff state`）。最近代码/测试 SHA：`5449448ec0e61a5c712827e84b29b7e8148ddfc8`（`test: reject late playback identity refresh after close`）。当前工作环境无本地 checkout，尝试 shallow clone 因 DNS/网络不可达失败；未修改本地文件。
- 重新读取 `playback_identity.go`、`playback_identity_test.go`、`playback_identity_close_race_test.go`、`client.go` 与 `playback.go`。Cache 仍为独立于 catalog `DeviceProfile/ProfileStore` 的私有状态组件，覆盖 TTL、forced generation、single-flight、等待者取消、失败回滚、Close 取消与拒绝复用，以及 provider 忽略取消后的迟到成功拒绝。当前 `ResolvePlayback` 仍先通过统一 playback budget 调用 `ensureActiveDevice`，再将 catalog profile 传给各播放 route；identity cache 尚未接入 Client 或 route。
- 精确代码 SHA `5449448ec0e61a5c712827e84b29b7e8148ddfc8` 的 Go Actions run [#47317694004](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47317694004)：两个 job（Go 1.26.x、Go 1.27.x）均 completed/success；步骤中的 module verify、gofmt、vet、tests、race tests、build 均 success。run [#47317694046](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47317694046)：Android AAR job `144988823142`、iOS XCFramework job `144988822932`、上传后 artifact re-verification job `144994832249` 均 completed/success；复验 checksum、source SHA 与 API snapshots。以上结论仅绑定代码 SHA `5449448...`，不能转移到后续 docs-only SHA。
- 本轮通过 GitHub connector 完成远程源码审查；没有本地 checkout/toolchain，因此未执行本地 `go test`、`go test -race`、`go vet`、`gofmt` 或 gomobile。GitHub Actions 是该代码 SHA 的实际验证证据。没有进行 Passport wire、真实服务、授权媒体、DRM 或设备验收。
- 审查未发现足以支持立即修改的确定性 cache 缺陷；不为制造代码提交而添加未经本地运行的测试。当前最重要的自动化开发任务仍是把 identity provider 的生命周期接到 Client playback operation 内部，并证明其所有 exchange 通过现有 request budget 与 `requestSlots`，同时保持 catalog ProfileStore 不变。不得在没有协议向量时实现 Passport wire 或身份刷新触发规则。

## 本轮提交与下一步

- 本轮接手复核本身未修改运行时代码。先行纠正上一交接中 Mobile CI 仍 queued 的过期状态，HANDOFF 原子提交：`d79907aefda160edb27e81e6e7b4dd9dd9dffea1`（docs-only）。随后本次记录该提交 SHA 的补充提交同样为 docs-only；代码验证 SHA 仍为 `5449448ec0e61a5c712827e84b29b7e8148ddfc8`，没有把文档提交冒充代码 CI。
- 下一轮优先完成可验证的私有 provider/exchange 注入边界：复核 `withPlaybackRequestBudget`、`requestBudget.consume`、`doWithPolicy`、`requestSlots` 与 `ResolvePlayback` 的完整调用链；设计 provider 只接收受控 exchange callback/operation context，避免嵌套预算或旁路并发槽。用 fake provider/transport 验证预算耗尽、取消、Close、失败回滚和 ProfileStore 字节隔离。先保持默认现有 catalog profile 行为，Passport adapter 与 empty-200/`110001` 刷新仍等待独立确定性协议证据。
- 后续继续 M2 series 附属字段 Mobile JSON parity、M3 Dynamic terminal/error/DRM-KeyMaterial 覆盖及 no-scene Multi fallback 的独立契约核查；不重复实现已有 Novel、multi-season、secondary_infos、subtitles/right-text。
- 根 LICENSE、依赖再分发确认、M2/M3/M4 独立审核、M5 消费端集成、真实服务/授权媒体/DRM 与 Android/iOS/TV 实机验收继续 PENDING；不创建 stable Release/tag。

---

# 当前交接（2026-12-04 18:40 +0800，复核 Close 竞态测试精确 CI）

## 本轮接手复核与结果

- 已先读取并遵守 `docs/GPT_HANDOFF_PROMPT.md`，并复核 `AGENTS.md`、`README.md`、`docs/PROJECT_CHARTER.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md`、`Makefile`，以及 MiniReel identity audit、Dynamic playback migration 与 OpenHongguo/lvguo absorption status。只操作本仓库 `main`；OpenHongguo 与 lvguo 均未修改。
- 本轮开始时 main HEAD：`8ee4313bd7872fc67b8693cadbbdcd630f28dfc2`（本次之前最新 docs-only 提交，父提交为代码测试 SHA `5449448ec0e61a5c712827e84b29b7e8148ddfc8`）。当前 main ref 已从 GitHub `refs/heads/main` 实际读取。
- 复核 `playback_identity.go` 与 `playback_identity_test.go`：私有 cache 独立于 catalog `DeviceProfile/ProfileStore`；已有测试覆盖 TTL、强制刷新/generation、single-flight、等待者取消、失败回滚、Close 取消与关闭后拒绝复用。本轮最新代码增量 `playback_identity_close_race_test.go` 补足了 provider 忽略取消、在 Close 后迟到成功时不得回填缓存的竞态。
- 精确代码 SHA `5449448ec0e61a5c712827e84b29b7e8148ddfc8` 的 Go CI run [#47317694004](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47317694004) 已 completed/success；Go 1.26.x 与 Go 1.27.x 两个 job 的脚本门禁、依赖/API 检查、module verify、gofmt、vet、tests、race tests、build 均成功。
- 同一 SHA 的 Mobile bindings CI run [#47317694046](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47317694046)：Android AAR (armv7 + arm64) job `144988823142` completed/success；iOS XCFramework job `144988822932` 查询时仍 queued；上传后跨平台产物复验尚未执行。因此 **Mobile bindings 尚未整体通过**，不得描述为 Android+iOS 全部成功。
- 本执行环境仅有 GitHub 远程 connector，没有仓库本地 checkout/toolchain；本轮未执行本地 `go test`、`go test -race`、`go vet`、`gofmt` 或 gomobile bind。以上 Go 结果是精确 SHA 的 GitHub Actions 证据，不是本地测试。没有进行真实服务、授权媒体、DRM 或设备验收。
- 当前 cache 仍是未接入 Client/Playback routes 的私有生命周期组件；没有 Passport registration/signing wire adapter，也没有可审计的 MiniReel Passport 确定性协议向量。不得将 identity cache 单元测试表述为 MiniReel 播放链路已完成。

## 本轮交付、提交与下一步

- 本轮完成最新 main/代码差异与精确 SHA Actions 的复核；没有证据支持擅自构造 Passport wire format，因此未做不安全的协议接入或运行时改动。
- 本轮 HANDOFF 首次原子提交：`e1cc31b1b1b11eb951377e77c0b1c10a8a238439`；随后 ROADMAP 原子提交：`105ed8fdc7ac85b9170ac8039cf5a0bd909da45e`。当前读取到的 main HEAD 为 `105ed8fdc7ac85b9170ac8039cf5a0bd909da45e`（ROADMAP docs-only）；本段记录的代码验证 SHA 仍为 `5449448ec0e61a5c712827e84b29b7e8148ddfc8`。
- 下一最高优先级是把 identity provider 生命周期从孤立 cache 推进到 Client playback operation 的可证明边界：先审计 `withOperationBudget`、`requestSlots`、`ResolvePlayback` 的真实调用链，定义 provider 如何接收已预算的 operation context/受控 exchange callback，避免嵌套预算或绕过并发槽位；以 fake provider/transport 验证预算耗尽、取消、Close、ProfileStore 字节隔离和失败回滚。没有协议向量前仍不实现 Passport 网络协议或触发空响应/110001 身份轮换。
- 随后补齐 route-local empty-200 / `110001` 的证据矩阵、Dynamic route 的 terminal/error/DRM-KeyMaterial 集成测试，并继续 M2 Mobile JSON parity 审计。不得重复实现已存在的 Series/Novel/secondary metadata。
- 根 LICENSE、依赖再分发确认、M2/M3/M4 独立审核、M5 消费端集成、真实服务/授权媒体/DRM 与 Android/iOS/TV 实机验收仍为 PENDING；不创建 stable Release/tag。

---

# 当前交接（2026-12-04 18:36 +0800，补充 identity cache Close 竞态回归）

## 本轮接手核验

- 已先读取并遵守 `docs/GPT_HANDOFF_PROMPT.md`，并复核 `AGENTS.md`、`README.md`、`docs/PROJECT_CHARTER.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md` 与 `Makefile`。本轮明确的持续开发指令覆盖历史暂停文字；OpenHongguo 仍为只读参考，未触碰其他仓库。
- 接手时 main HEAD 为 `24a4b55c6ca54fe23fa4943c9eabf22d7b3c25bb`（docs-only）。最近运行时代码 SHA `0199422b86b6129eabe41522d030d5af8b613083` 的 Go CI #47316477262 与 Mobile bindings CI #47316477415 均 completed/success；Go 双版本、Android AAR、iOS XCFramework 与上传产物复验均成功。其父代码 SHA `b30909bc5418e42051a51ddbec86e5515d6d2040` 的 Go #47315524555、Mobile #47315524720 也均 success。
- 复核发现当前 `playbackIdentityCache.close()` 已将 refresh 标记 finished、取消 provider context 并唤醒等待者；leader provider 若忽略取消并晚到返回，`get()` 的 finished 分支应拒绝发布结果。既有 Close 测试只覆盖 provider 响应取消，没有覆盖“忽略取消的迟到成功”竞态。
- 新增 `playback_identity_close_race_test.go`：模拟 provider 忽略取消，在 `close()` 后返回有效 identity；断言 leader 收到 `errPlaybackIdentityCacheClosed`，且缓存值与 generation 均未被回填。该测试不引入 Passport wire format、网络请求或公共 API 变化。
- 原子提交：`5449448ec0e61a5c712827e84b29b7e8148ddfc8` — `test: reject late playback identity refresh after close`。
- 精确 SHA CI：Go run #47317694004 查询时 in_progress；Mobile bindings run #47317694046 查询时 queued。**本 SHA 的 CI 尚未完成，不能记录为通过。** 本执行环境使用 GitHub 远程 connector，无本地 checkout/toolchain；本轮未执行本地 go test、race、vet 或 mobile bind。
- 当前 playback identity cache 仍是私有、进程内独立状态组件，尚未接入 Client/Playback routes；没有 Passport 注册/签名 wire adapter，也没有真实服务端协议证据。本轮不把缓存单元测试描述为 MiniReel 播放链路完成。

## 本轮交付与下一步

- 本轮只增加一项并发关闭竞态回归测试；无运行时代码、公共 API、依赖、许可证、Release/tag 变化。
- 首先继续核实 SHA `5449448ec0e61a5c712827e84b29b7e8148ddfc8` 的 Go #47317694004 与 Mobile #47317694046；若失败，读取失败 job/log 并修复。
- 下一最高优先级：在不臆造 Passport 协议的前提下，继续设计 identity provider 与 Client playback operation budget/requestSlots 的可证明连接点；所有潜在网络 exchange 必须复用同一 playback operation context 和 `doWithPolicy`，不得另起预算或绕过并发槽位。先补 fake provider / budget exhaustion / cancellation 测试，再决定是否接入。
- 后续继续补 M2 series 字段 Mobile JSON parity 与 M3 empty-200/`110001` route-local 错误矩阵。没有可审计协议向量时，Passport wire adapter、真实上游验证保持 PENDING。
- 根 LICENSE/依赖再分发确认、M2/M3/M4 独立审核、M5 消费端集成、真实授权媒体/DRM 与 Android/iOS/TV 实机验收仍 PENDING；不得创建 stable Release/tag。

---

# 当前交接（2026-12-04 18:06 +0800，核验最新 main 与 MiniReel 前置条件）

## 当前事实与精确验证

- 接手时 GitHub main HEAD：`ee0397135a331c57881e323b5ce6ce1475f9fc67`（docs-only，`docs: record MiniReel identity audit handoff`）。其父链最近代码/测试 SHA：`daf2f8d0765db112e0705142f957633291dd1f60`；compare 确认 HEAD 相对该 SHA 仅前进 6 个文档提交、无落后提交，改动文件仅 `docs/HANDOFF.md`、`docs/ROADMAP.md`。
- 精确代码 SHA `daf2f8d0765db112e0705142f957633291dd1f60` 的 Go CI run [47311472274](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47311472274)：查询时 completed/success；Go 1.26.x、1.27.x 两个 job 成功。Mobile bindings CI run [47311472282](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47311472282)：completed/success；Android AAR、iOS XCFramework、上传产物复验三个 job 成功。证据只绑定该 SHA，不将 docs-only HEAD 误写为已跑过代码 CI。
- 已按持续开发要求重新阅读 `GPT_HANDOFF_PROMPT.md`、`AGENTS.md`、`README.md`、`PROJECT_CHARTER.md`、`HANDOFF.md`、`ROADMAP.md`，并复核 MiniReel identity audit、Dynamic migration 与 OpenHongguo/lvguo absorption status。
- 源码检查确认 `ResolvePlayback` 仍通过 catalog `ensureActiveDevice` 获取 `DeviceProfile`；`V103PlaybackProtocol.BuildPlaybackRequest` 仍以该 profile 构造播放 query/header。Core 尚无独立 playback identity provider/cache。
- MiniReel audit 明确 Passport TT 注册/签名与现有 V103 catalog 注册协议不等价；当前 Core 仓库未发现可审计的独立 Passport 确定性向量。本轮不伪造协议字段、不把随机身份注入现有 V103 builder，也不复制 GPL-3.0 lvguo 源码。身份缓存/状态机代码若未与预算和真实 request lifecycle 接通，会成为无效孤岛，因此本轮没有提交未接入的占位实现。
- 当前执行环境通过 GitHub connector 远程读取/写入，没有本地 checkout/toolchain；本轮未执行本地 go test、race、vet 或 mobile bind。没有进行线上服务、授权媒体、DRM 解密或设备实测。

## 本轮工作与剩余任务

- 本轮完成远程 main/CI 核验及 `device.go`、`client.go`、`playback.go`、`playback_v103.go` 的身份边界审查；未改变运行时代码、API、依赖、许可证、Release/tag。交接文档首个原子提交：`76eb09cbc25b8bf2f27c1b56100b652497f4340d`（本次随后提交的补充记录不改变代码验证 SHA）。
- 下一步应直接完成一个与现有 Client 请求生命周期相连的最小私有身份 provider 切片：先明确 provider 如何在 `withOperationBudget` / playback request slots 内执行，避免嵌套 budget 或绕过并发上限；以 fake provider 验证 catalog ProfileStore 字节隔离、TTL、generation-aware single-flight、取消与失败回滚。只有能证明每个网络 exchange 由统一预算计数时才接入 Passport adapter。
- 随后补 route-local empty-200 / `110001` 的精确错误矩阵和一次性刷新测试；terminal HTTP、429、5xx、cancel、timeout、malformed response 不得轮换身份。Passport wire contract 缺少证据时保持协议接入 PENDING。
- M2/M3/M4 独立审核、根 LICENSE 与依赖再分发确认、M5 集成、真实 upstream/授权媒体和 Android/iOS/TV 实机验收仍为 PENDING；不得创建 stable tag/Release。

---

# 当前交接（2026-12-04，复核 M3 MiniReel 身份边界与精确 CI）

## 本轮接手核验

- 已读取并遵守 `docs/GPT_HANDOFF_PROMPT.md`；复核 `AGENTS.md`、`README.md`、`docs/PROJECT_CHARTER.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md`、`docs/M2_PROTOCOL_BOUNDARIES.md`、MiniReel identity audit、Dynamic migration 与 series compatibility 记录。
- 当前 main HEAD：`160317ee66bd1c31721d8b5b174debb89d0ec8ec`（docs-only，`docs: clarify handoff commit chain`）；其代码/测试基线：`daf2f8d0765db112e0705142f957633291dd1f60`。main 的最新文档链与代码测试 SHA 分开记录，不把 docs-only SHA 冒充代码测试 SHA。
- 精确代码 SHA `daf2f8d0765db112e0705142f957633291dd1f60` 的 Go CI run `47311472274` completed/success：Go 1.27.x job `144967646835`、Go 1.26.x job `144967647306` 均通过依赖/发布/API guards、module verify、gofmt、vet、tests、race、build。Mobile bindings CI run `47311472282` completed/success：Android AAR job `144967647861`、iOS XCFramework job `144967647242`、上传产物复验 job `144968714527` 均 success，复验包含 checksum、source SHA 与 API snapshots。
- 复核 `device.go` 与 `playback.go`：当前 `ResolvePlayback` 预检仍通过 `ensureActiveDevice` 使用 catalog `DeviceProfile`；V103 playback adapter 的请求身份参数仍由该 profile 提供。没有独立 MiniReel playback identity provider/cache，也没有将其与 `ProfileStore` 隔离的实现。
- MiniReel audit 已明确参考项目注册 payload、Passport TT 加密/签名与 Core 现有 V103 注册协议并不等价。当前仓库没有足以实现 Passport wire contract 的独立确定性向量；因此本轮不臆造注册/签名协议，也不接入 GPL-3.0 源码。未经协议证据先把随机本地身份注入 V103 query 会制造伪兼容，故本轮没有提交运行时代码。
- 本轮重新核验了上一轮代码 SHA 的真实 Actions jobs；没有在当前环境 checkout 仓库，未执行本地 Go 测试、race、vet 或 mobile bind。CI 结果仅绑定上述精确 SHA；合成 fixture 不代表线上服务、授权媒体或实机验收。

## 本轮提交与状态

- 本轮仅更新本交接文件；无运行时代码、公共 API、依赖或 Release/tag 变更。
- 本次文档提交 SHA 由本次 GitHub Contents API 返回值记录；该 docs-only SHA 不改变代码验证基线 `daf2f8d0765db112e0705142f957633291dd1f60`。
- 未完成正式独立 M2/M3/M4 review；根 LICENSE、依赖再分发审查、M5 集成、真实 upstream/授权媒体与 Android/iOS/TV 实机验收仍为 PENDING。

## 下一轮最高优先级（继续实际开发）

1. 在不实现 Passport wire format 的前提下，先完成 M3 最小可注入身份端口：检查 `Client` 初始化/关闭、播放预检与 request-budget context 的真实结构；设计一个仅内部使用、默认保持现有 catalog profile 行为的 provider 边界，并用 fake provider 测 TTL、generation-aware single-flight、取消、失败回滚和 catalog `ProfileStore` 字节不变。此切片必须证明所有身份获取/刷新网络交换都经过统一预算与并发槽位；若无法证明则不接入网络实现。
2. 独立建立 MiniReel Passport registration/signing 的 clean-room 契约来源和确定性向量；在证据缺失前不声称协议实现完成，不触发空响应刷新或 `110001` 轮换。
3. 继续审计 M2 series 附属字段的 Mobile JSON parity 与类型/边界；不重复实现已存在的 `CatalogNovel`、多季/关联 ID、secondary_infos、subtitles/right-text。
4. M2/M3/M4 独立审核、根 LICENSE/依赖再分发确认、M5 App 集成、真实服务/授权媒体与设备验收仍由对应责任方完成；不得创建 stable tag/Release。

---

# 当前交接（2026-12-04，核验 subtitle/right-text CI 并恢复 M3 工作）

## 本轮接手事实与审查

- 已重新读取并遵守 `docs/GPT_HANDOFF_PROMPT.md`；同时检查 `AGENTS.md`、`README.md`、`docs/PROJECT_CHARTER.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md`、`Makefile`，以及 MiniReel identity audit、Dynamic migration 和 OpenHongguo/lvguo absorption status。历史暂停档案与本轮维护者明确恢复开发的指令冲突，以较新的恢复指令为准；OpenHongguo 仍只读。
- 接手时远程 main HEAD：`7e579cd381e625dbcf2fe5f58e390825d27a2f49`（docs-only，提交信息 `docs: track pending series text bounds CI`）；本轮先后提交 HANDOFF `b65b36508f4212044d76f77c3464978329ae7c72` 与 ROADMAP `64e1625e5e85e1f4c65579f71cf7008c92ab4c3d`，最终 main HEAD 随后更新；其代码父链最新测试 SHA：`daf2f8d0765db112e0705142f957633291dd1f60`。
- 已核实 SHA `daf2f8d0765db112e0705142f957633291dd1f60` 的 Go CI run `47311472274`：completed/success，Go 1.27.x 与 Go 1.26.x 两个 job 均 success；Mobile bindings CI run `47311472282`：completed/success，Android AAR (armv7 + arm64)、iOS XCFramework (device + simulator)、上传后 artifact re-verification 三个 job 均 success。此证据只绑定该精确测试 SHA；本轮未在当前执行环境 checkout 仓库或本地运行 Go 命令。
- 该 SHA 新增 subtitle 与 episode right-text 的 512-byte 接受、513-byte 拒绝回归测试。测试使用合成输入；不构成真实上游响应、授权媒体或实机验收证据。
- 复核 M3 档案后确认：Core Dynamic 路线已具备 client/signer、terminal HTTP、空/畸形响应 fallback、cancel/timeout、shared request budget 等自动化覆盖；MiniReel 独立播放身份仍只是研究审计，尚未实现。现有 `V103PlaybackProtocol` 的播放请求仍直接接收 catalog `DeviceProfile`，因此不能声称播放身份隔离已经存在。
- M3 开发前置约束：保持 playback identity 与 catalog `DeviceProfile` / `ProfileStore` 隔离；所有注册、激活、播放、retry、fallback 共用现有预算；single-flight/TTL/失败回滚必须可测；仅在协议证据支持的 route-local empty-200 / `110001` 条件下考虑一次刷新；401/403、429、5xx、取消、超时和 malformed response 不得触发身份轮换。Passport TT/Gorgon 等协议实现须先有独立可审计契约和确定性向量；不得复制 GPL-3.0 lvguo 源码或引入运行时依赖。

## 本轮提交与测试

- 本轮未修改运行时代码、公共 API、依赖或 OpenHongguo；未创建 Release/tag。
- 本轮文档原子提交：`b65b36508f4212044d76f77c3464978329ae7c72`（HANDOFF）与 `64e1625e5e85e1f4c65579f71cf7008c92ab4c3d`（ROADMAP）。第二次更新后本段中的接手时 main SHA 不代表最终 main HEAD；最终 HEAD 以最新 GitHub ref 为准。代码测试证据仍为 `daf2f8d0765db112e0705142f957633291dd1f60` 及上述两个精确 SHA Actions run。
- 本轮未执行本地 `go test`、`go test -race`、`go vet`、mobile bind；原因是当前会话使用 GitHub connector 进行远程仓库操作，没有本地仓库 checkout/toolchain。不得将远程 CI 描述为本地测试。

## 下一轮最高优先级（继续自动化开发）

1. M3 MiniReel：先建立 Core 自有的私有 playback identity lifecycle 设计/接口和 fake transport 测试切片；优先实现可独立验证的 TTL、generation-aware single-flight、并发取消/失败回滚与 catalog ProfileStore 隔离，不先臆造 Passport wire format。
2. 审计现有 Client 请求预算、并发槽位与 playback preflight 调用路径，证明新增 identity registration/activation/retry 均被统一预算计数；若现有接口无法注入独立身份，先做最小私有端口改造并保留现有行为。
3. 按 clean-room 原则继续核实 MiniReel registration/activation/query/signature 确定性协议向量；没有合法、可复现证据时保持协议接入和 live verification 为 PENDING。
4. 并行补齐 M2 series 附属字段及 Mobile JSON parity 审查；不要重复实现已存在的 `CatalogNovel`、多季/关联 ID。
5. M2/M3/M4 独立审核、根 LICENSE/依赖再分发确认、M5 App 集成、真实 upstream/授权媒体与 Android/iOS/TV 实机验收仍为 PENDING。不得创建 stable tag/Release。

---

# 当前交接（2026-12-04，series subtitle/right-text 边界回归）

## 本轮接手核验与实际变更

- 已重新读取 `docs/GPT_HANDOFF_PROMPT.md`、`AGENTS.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md`、`README.md` 与 `docs/PROJECT_CHARTER.md`，并核对 GitHub main、commit 与 Actions。维护者本轮恢复开发的明确指令覆盖旧兼容档案中的“暂停”文字；OpenHongguo 仍只读。
- 接手时远程 main 文档最新 commit 为 `73954da484a605b7a666b2ee669ad759a88e4c5b`；对应最新代码/测试基线为 `2dc75de7ddb151b7ca336156ef3904edd6908f42`。该 SHA 的 Go CI run `47310697213` 和 Mobile bindings CI run `47310697231` 均 completed/success；Go 双版本、Android AAR、iOS XCFramework、上传后 artifact re-verification 均成功。该提交测试代码未在本执行环境本地运行，CI 证据绑定其精确 SHA。
- 复核 `catalog_v103.go` 的 `parseV103SeriesSubtitles` 与 `episode_right_text` 验证：原有实现已有字幕数量上限、文本/控制字符校验、right-text 控制字符校验；缺少两者 512-byte 文本上限的明确边界回归测试。
- 新增 `catalog_v103_secondary_text_bounds_test.go`，覆盖 subtitle 与 right-text 恰好 512 bytes 接受、513 bytes 拒绝；仅增加测试，不改变运行时代码、公共 API 或 Mobile façade。
- 原子提交：`daf2f8d0765db112e0705142f957633291dd1f60` — `test: cover series subtitle and right text bounds`。
- 精确 SHA Actions：Go CI run `47311472274` 已启动（查询时 in_progress）；Mobile bindings CI run `47311472282` 已创建（查询时 queued）。**本 SHA 的 CI 尚未完成，不能记为通过。** 本轮未在本地运行 Go tests（当前执行环境未建立仓库 checkout/toolchain）；等待 Actions 精确 SHA 结果。
- 未修改 OpenHongguo/lvguo 仓库；未新增依赖、API、许可证声明或 Release/tag。

## 下一轮最高优先级

1. 首先核实 `daf2f8d0765db112e0705142f957633291dd1f60` 的 Go CI run `47311472274` 和 Mobile bindings CI run `47311472282`；若失败，读取 job steps/logs，修复后再提交并重新验证。
2. 继续 M2 附属字段审查：核对系列详情剩余字段、episode 元数据和 batch/mobile JSON 兼容边界；优先找出可证明的 parser 缺陷/缺失回归，不为增加字段而增加字段。
3. 并行推进 M3 MiniReel clean-room 身份切片的协议前置核实：重新检查 OpenHongguo main 与其精确 CI、MiniReel identity audit、Dynamic 迁移档案；先建立 Core 自有接口/预算/状态机与 fake transport 测试，再实现独立身份缓存/单飞刷新。只允许明确的 empty-200/110001 路线局部刷新，terminal HTTP、cancel、timeout、malformed response 不触发身份轮换；不得复制 GPL-3.0 lvguo 源码。
4. M2/M3/M4 独立审核、根 LICENSE/依赖再分发确认、M5 消费端集成、真实 upstream/授权媒体与 Android/iOS/TV 实机验收仍为 PENDING。不得创建 stable tag/Release。

---

# 当前交接（2026-12-04，secondary metadata 边界回归补齐）

## 本轮接手核验与开发结果

- 重新读取 `docs/GPT_HANDOFF_PROMPT.md`、`AGENTS.md`、`README.md`、`docs/PROJECT_CHARTER.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md`；当前 main 及精确 SHA Actions 为事实来源。
- 接手时最新 main 文档提交为 `99972f018943da68e07738cb5bfc40fb1fe3feb5`；最近代码提交为 `1cbe5c91ecbf091ee385a3d6c3755605701eb6b9`（series secondary metadata）。OpenHongguo 只读参考 main 为 `d4080728a1ee077ac776314e3a33b9d9b39b1146`。
- 复核 Core 的 `parseV103SecondaryInfos`、`validateCatalogSeriesDetail` 和 OpenHongguo `sdk/model/catalog.go`：字段映射及未知 data_type 保留与参考模型一致；既有测试已覆盖负 kind、过量行/字幕、空白规范化、未知 kind 和基本 control-char 场景。
- 本轮增加四项针对 `secondary_infos` 的明确边界回归：kind 超过 10000、content 超过 512 bytes、schema 超过 2048 bytes、schema 含控制字符。没有改变运行时行为或公共 API。
- 原子测试提交：`2dc75de7ddb151b7ca336156ef3904edd6908f42` — `test: cover secondary info metadata boundaries`。
- 精确 SHA Actions：Go CI [#47310697213](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47310697213) 与 Mobile bindings CI [#47310697231](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47310697231) 均已创建；Go CI 两个 job（Go 1.26.x、Go 1.27.x）现已 **completed/success**；Mobile bindings CI 中 Android AAR (armv7 + arm64) job 已 **completed/success**；iOS XCFramework (device + simulator) job 现已 **completed/success**；上传后 Android/iOS artifacts re-verification job 现已 **completed/success**。Mobile run #47310697231 的 Android AAR、iOS XCFramework 与上传后复验三个 job 全部 success。Go run #47310697213 的精确 SHA 为 `2dc75de7ddb151b7ca336156ef3904edd6908f42`。以上 CI 结果均绑定测试代码 SHA `2dc75de7ddb151b7ca336156ef3904edd6908f42`；测试代码未在本执行环境本地运行。
- 上一代码 SHA `1cbe5c91ecbf091ee385a3d6c3755605701eb6b9` 的 Go CI [#47293194375](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47293194375) 与 Mobile bindings CI [#47293194333](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47293194333) 均为 **success**；这些结果不替代新 SHA 的 CI。
- 本轮没有新增协议字段，不改变 mobile façade 方法签名/API baseline，不产生 release/tag。测试仍为合成 fixture，不能证明实时上游或实机行为。

## 下一轮最高优先级

1. 查询并核实 `2dc75de7ddb151b7ca336156ef3904edd6908f42` 的 Go 与 Mobile 两条 CI 完整结果；若失败，读取对应 job/日志并修复。
2. 继续 M3 MiniReel clean-room 实现前置审计：阅读 Core 的 MiniReel identity audit、Dynamic migration 与 OpenHongguo 吸收状态记录，核对 OpenHongguo 当前 main 和 CI；明确身份生命周期、single-flight、统一请求预算及仅允许特定 empty-200 refresh/retry 的错误矩阵。不得复制 GPL-3.0 lvguo 源码。
3. OpenHongguo 当前 main `d4080728a1ee077ac776314e3a33b9d9b39b1146` 的 CI #47289373380 success，MiniReel 源码 SHA `d229629f187f47d6e8160d664ee81b3d0b9d175a` 的 Go/Node CI #47287183240 success；这只是 fake-server/自动化证据。对照其可观察行为，在 Core 设计隔离于 catalog DeviceProfile 的 playback identity 端口与 fake transport fixtures，再实现最小可测试切片；401/403、429、5xx、cancel、timeout 不得触发身份轮换。
4. M2/M3/M4 独立 review、根 LICENSE/依赖再分发法律确认、M5 App 集成、真实 upstream/授权媒体及 Android/iOS/TV 实机验收仍为 **PENDING**。不创建 stable tag/Release。

---

# 当前交接（2026-12-04，Core 持续开发已恢复）

> 维护者已明确恢复 Beixiaoguo Core 持续开发。以下“当前”状态以本轮刚核实的 main 和精确 SHA CI 为准；更早内容保留为历史档案。继续自动化审查、修复、开发、测试和原子提交，不因等待人工实机验收而停工。

## 当前 main 与本轮完成项

- 当前 main HEAD（代码提交）：`7172b3b5c4483b16e27e53967f505f5157cb8027`，PR [#10](https://github.com/xiaobei206/beixiaoguo-core/pull/10) squash merge。其父提交是 `8f334ca0ce03b735e0da61cf786b0bd82dcb8cfe`。
- 第一段目录改进仍在主线：PR [#8](https://github.com/xiaobei206/beixiaoguo-core/pull/8) 的代码提交 `9a0da65342119d544f23885697180c9216a1a6f7` 为 `CatalogSeriesDetail` 增加多季标记、季序号、关联合集 ID 和关联原著 ID，批量详情共享同一 parser。
- 本轮 Novel 补齐：PR #10 增加只包含公开元数据的 `CatalogNovel`，并在 `CatalogSeriesDetail.Novel` 暴露；解析 V1.0.3 顶层 `video_relate_book` 中的 `book_info` 与 `ShowInEpisodeIndex`。字段包括 BookID、标题/短标题、创作状态、标签、阅读量、封面 URL/解析出的过期时间、推荐展示集数。数字/字符串编码均可解析；缺失或 0 BookID 不生成 Novel；缺失创作状态保持 -1（unknown）；验证状态、阅读量、展示序号/列表、标签、文本和 HTTP(S) 封面 URL 边界。GetSeriesBatch 复用相同详情解析器，所以 batch 同步支持。
- 回归测试覆盖单条详情、批量详情、数字/字符串字段、缺失/null/0 BookID、未知状态默认值、封面 URL expiry、非法 ID/status/reads、负展示序号和不安全 URL。全部是合成 fixtures，不包含真实用户响应、身份或凭据。
- 精确 main SHA `7172b3b5c4483b16e27e53967f505f5157cb8027` 的 Go CI [run #47290965500](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47290965500)：**success**。Go 1.27.x job #144899003121、Go 1.26.x job #144899003327 均完成 release/dependency/API guard、module verify、gofmt、vet、unit tests、race tests、package build。
- 同一 SHA 的 Mobile bindings CI [run #47290965508](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47290965508)：**success**。Android AAR job #144899002459、iOS XCFramework job #144899002673、上传后复验 job #144899769937 均 success。Artifacts：Android #15819133107（12,876,671 bytes），iOS #15819663225（19,930,886 bytes）；复验确认 checksum、source SHA 和 API snapshots。
- PR #10 的最终 head `90a99a80764f9e92ed288c767f8ddd75f25bc3af` 的 PR checks 也全绿：Go run #47290683368、Mobile run #47290683359。合并后的 main push workflows 又在精确 squash SHA `7172b3b5c4483b16e27e53967f505f5157cb8027` 上重跑并全绿。PR 中早期 revision 曾被 API baseline/gofmt 门禁拦截；已补充 baseline、实现级 review 记录和格式修正，失败/取消的旧尝试未计为成功。
- Root Go API 增加一个 export type `CatalogNovel` 和 `CatalogSeriesDetail.Novel` 字段。PR #10 同步更新 `docs/release/api-baselines/PUBLIC-API.txt` 与 `docs/release/PUBLIC_API.md`，另有 `docs/reviews/2026-12-04-catalog-novel-api-review.md`。这是实现者兼容审查，不是独立 M2/M3/M4 review，也不代表 API_FREEZE；`docs/release/ACCEPTANCE.md` 的人类验收项保持 PENDING。未改变现有 mobile façade 方法签名或 allowlist。
- CI 证明 Go 1.26/1.27 测试、race、静态检查、构建和 Android/iOS 包装/上传产物复验通过；**不证明**真实上游服务接受、匿名账户协议稳定、授权 DRM 媒体播放、Android/iOS/TV 实机运行或低端设备性能。

## OpenHongguo / lvguo 兼容情报

- OpenHongguo 是只读参考，不修改或强制同步。本轮核实其 main 为 `d4080728a1ee077ac776314e3a33b9d9b39b1146`；CI run #47289373380 success，release workflow #47289377170 的 CLI build/upload job #144893803277 success。此处只确认 workflow 成功，不据此虚报 GitHub Release 已发布。
- MiniReel route-local empty/`110001` retry 的 OpenHongguo 源码 SHA `d229629f187f47d6e8160d664ee81b3d0b9d175a` 对应 CI #47287183240 success； fake-server 结果不是线上服务接受或实机播放证据。Core 仍需 clean-room 独立实现，并纳入统一请求预算。
- lvguo-core 是 GPL-3.0 行为参考，不复制源码、不引入运行时依赖；只研究可观察行为并设计 Core 自己的实现。

## 下一轮可执行任务（不要停留在规划）

1. 继续 M2 series-detail parity：审计 `secondary_infos`、subtitles/right-text、系列详情其他附属字段的真实上游解析合同；先从只读 OpenHongguo 的模型/parser 逐项建立字段矩阵，再为 Core 选入稳定公共模型，补合成 fixture/parser/API baseline regression。
2. 再复核 Seasons/Album/series relationship 字段的边界与空值行为；没有脱敏线上证据时，明确保持 live verification PENDING。
3. M3：评估 Core clean-room MiniReel identity 生命周期与 lvguo no-scene Multi fallback，逐路线明确 header/body/error classification/retry semantics，并受统一 request budget 约束；不可扰动 Dynamic/MultiV5/Legacy 既有行为。
4. M2/M3/M4 独立 review、根 LICENSE/依赖再分发法律确认、M5 Android app 集成、真实 upstream/授权媒体、Android/iOS/TV 实机与低端机性能验收仍未完成。
5. 不创建 stable tag/Release，除非上述门禁全部完成且维护者明确 sign-off。

## 本轮代码提交

- `9a0da65342119d544f23885697180c9216a1a6f7` — 多季/关联 ID 元数据（PR #8）。
- `7172b3b5c4483b16e27e53967f505f5157cb8027` — `CatalogNovel` / `video_relate_book` 解析、验证、单条/批量回归与 additive API baseline（PR #10）。
- 历史 docs-only handoff PR #9 squash SHA `ab435678518f023ead4aa2c20bc598719562891b`；后续 main doc metadata commit `8f334ca0ce03b735e0da61cf786b0bd82dcb8cfe`。
- 本轮文档交接 PR #11 squash SHA：`65b46206b2af37b2281220d9cc8ba47a77eb0537`（README、HANDOFF、ROADMAP、GPT_HANDOFF_PROMPT、M6 readiness 与系列兼容记录更新；docs-only，不改变代码验证 SHA `7172b3b5c4483b16e27e53967f505f5157cb8027`）。

---

# 历史交接记录

# 最近交接（2026-12-04）

## 当前代码状态：Dynamic 全链路自动化覆盖已补齐，Go 双版本通过

- 当前 main 代码 SHA：`98b2f49276686d6ace2a00eaea645fda9e2844af`（`fix: align Multi V5 caller scene contract`）。本段的代码 CI 证据只绑定此 SHA。
- 当前路线顺序：`VideoTab → SingleV5 → Dynamic → MultiV5 → Legacy`。Dynamic 已不只是 builder/parser：测试通过真实 `V103PlaybackProtocol`、`NewV103Signer`、Core Client 和 fake RoundTripper，从 VideoTab 两个 host、Single 不可用一路走到 Dynamic 成功。
- Dynamic 集成测试验证：POST path/host、设备 query、V5 签名 headers、gzip 头/内容、`dr_scene` / `biz_param.caller_scene` / `mixed_video_id_map`、response group `data["1"][episodeID]`，以及多 representation 各自的受保护 KeyMaterial 不串流。
- 新增/补强的动态路线回归测试：
  - `TestV103PlaybackClientResolvesDynamicAfterVideoTabAndSingleUnavailable`：真实 Core V103 adapter/signing/client 闭环。
  - `TestV103DynamicRouteTerminalHTTPFailuresDoNotAdvance`：401/403、429、503 分类为终止错误，不继续尝试下一路由。
  - `TestV103DynamicInvalidResponsesFallThroughToLegacyMulti`：空 200、畸形 Dynamic group 作为可恢复响应错误进入既有 MultiV5。
  - `TestV103DynamicRouteRespectsSharedPlaybackRequestBudget`：预算耗尽前不发送 Dynamic 请求。
  - `TestV103DynamicRouteCancellationAndTimeoutAreTerminal`：Dynamic 请求中的 caller cancel 和 request timeout 均立即终止，不推进后续路线。
- 修正 V103 Signer 的 POST path allowlist，明确允许 `v103PlaybackDynamicPath`；之前 builder 虽然生成请求，但 Signer 未允许该 path，会导致真实 client 在签名阶段失败。这是本轮发现并修复的实际集成缺陷。
- 默认播放请求预算现为 **16**：全新身份预检最多 3 次（registration + 首次 heartbeat + activation）+ route 最大尝试 8 次（VideoTab 2 + Single 2 + Dynamic 1 + Multi 2 + Legacy 1）+ 全调用共享 fallback_api 5 次。上一版 14/15 都不足以覆盖所有最坏情况；`TestPlaybackRequestBudgetConfigurationIsBounded` 通过读取 V103 adapter 各路线最大尝试数和 3 次预检公式约束预算，避免增加路线后预算静默不足。
- 对照 OpenHongguo 当前 main `a2b21a97757ba5da0d2ec7a348ddbf0dbc4dd689` 的 `PlaybackV5BodyFor`，Core 的既有 MultiV5 body 补齐 `biz_param.caller_scene="player"`，并新增 body regression assertion。Dynamic 与 MultiV5 是不同请求契约；未将旧 Multi 路线替换成 Dynamic。
- 播放身份研究见 [MiniReel 播放身份审计](compatibility/2026-12-04-minireel-playback-identity-audit.md)；请求体/路线差异见 [Legacy Multi 契约审计](compatibility/2026-12-04-legacy-multi-contract-audit.md)。结论：值得借鉴独立 playback identity 生命周期，但不要复制 GPL-3.0 的 lvguo 实现；`110001` 根因尚无证据确认。

## 本轮原子提交链（每个 SHA 均为 GitHub main 上的实际 commit）

| Commit | 变更 |
|---|---|
| `cbe72b6a7f21520ba92efbe0d283410ea938d305` | 修复 V103 Signer 对 Dynamic POST path 的 allowlist，并加入 Dynamic client E2E/terminal HTTP 测试 |
| `d8e4c187417ccd1cdcd2f85dfe512e4fb878e401` | 修正首批 Dynamic 测试 gofmt |
| `76b2214aed7d8fa2c26f2eed618f4b622f69779d` | 补充 Dynamic empty/malformed fallback 和 shared request-budget 测试 |
| `e81528f0b44bb8611e370fdad37685e41d277607` | 修正 fallback 测试 gofmt |
| `950dfa2acfe21ac4539fb02c72923a1a5b2d4e6a` | 将播放预算从 14 提到 15（后由下一个 commit 证明仍少算首次 heartbeat） |
| `a57c33d627444dd03da7f03b21c271b8ef838803` | 修正最坏情况预算为 16，覆盖 registration + initial heartbeat + activation |
| `96fe4c46868831586eba830247e3b4c8da93ff04` | 增加 Dynamic cancellation/timeout 终止行为测试（该 SHA 仅因多余空行未通过 gofmt） |
| `cd2566e433f679b08db944a4c0782dc03a6894f9` | 修正 gofmt；随后 CI vet 发现测试引用未导入的 `errors` |
| `76ce7132b5c04908746416032bbcc7f235d5f421` | 将测试错误构造改为已导入的 `fmt.Errorf`；Go CI 双版本 success |
| `98b2f49276686d6ace2a00eaea645fda9e2844af` | MultiV5 `biz_param.caller_scene="player"` 补齐，并加入 request-body regression test；当前代码 CI 基线 |

## 当前 SHA 的精确 CI 与失败历史

- Go CI [run #47270217412](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47270217412)，精确 SHA `98b2f49276686d6ace2a00eaea645fda9e2844af`：**success**。Go 1.27.x job #144830725720、Go 1.26.x job #144830725983 均通过 release/dependency/API preflight、module verify、gofmt、vet、unit tests、race tests、package build。
- Mobile bindings CI [run #47270217456](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47270217456)：当前 workflow 状态为 **queued**，Android AAR job #144830813170 已 **success** 并上传 artifact #15810728935（12,861,733 bytes）；iOS XCFramework job #144830812750 仍 **queued**，artifact re-verification 尚未完成。需继续核验，不得把 Android 单项成功描述为 M4 全绿。
- 作为历史对照：SHA `950dfa2acfe21ac4539fb02c72923a1a5b2d4e6a` 的 Go run #47269224547 和 Mobile run #47269224551 全绿；Android artifact #15810097004、iOS artifact #15810930037，re-verification job #144828085617 成功。该 SHA 后续还有预算修正和测试/契约提交，因此不是当前 main 的最终验证证据。
- 本轮真实修复过的 CI 失败均保留记录：`cbe72b6`、`76b2214` 曾只因 gofmt 失败；`d8e4c18`、`e81528f` 的后续 Go run 全绿。`96fe4c4` 在 gofmt 失败；`cd2566e` 通过格式但 vet 报告新增测试引用未导入的 `errors`，因此 tests/race/build 未执行；`76ce713` 修正为已导入的 `fmt.Errorf`，精确 Go CI run #47270050903 双版本 success。`98b2f49` 再次触发最新完整 Go 与 Mobile workflows。
- 未在本执行环境本地运行 Go 命令；本轮自动化测试结论来自上述 GitHub Actions 的精确 SHA。CI fixture/fake transport 不等于真实 upstream 接受、授权媒体播放、真实 DRM 解密或 Android/iOS/TV 实机验收。

## MiniReel / Legacy Multi 后续方向

1. 先实现独立的 playback identity lifecycle 边界：与 catalog `DeviceProfile` 隔离、双小时 TTL、并发 single-flight、仅在被证实的 empty-200 条件下 force-refresh + 同路线重试一次；所有网络交换计入统一预算，不因 401/403、429、5xx、cancel、timeout 轮换身份。
2. 再基于可验证的协议字段/确定性向量独立实现 MiniReel registration 与 Passport 签名。lvguo 仓库为 GPL-3.0，本项目只保留行为观察与契约结论；不复制实现、不引入 GPL 运行时依赖。不得因错误码 `110001` 未解释就盲目循环注册或轮换。
3. LV 的 `legacy multi_model` body 与 Core 的 `PlaybackRouteLegacy` 并不是同一路线；审计文档记录了 endpoint、body 和 signer 差异。需要新增兼容路线时应独立建 route 与 fixtures，不改变现有 Argus/Ladon Legacy 路线。
4. 继续审查 M2 的 GetSeriesBatch、GetAlbum、SeriesRecommend、Seasons parity；每项先核实 Core 已有覆盖与 pinned SDK wire contract，再做最小自动化切片。

## 未完成门禁

- 根 `LICENSE` 与依赖许可/再分发的法律审核、当前 SHA 独立 M2/M3/M4 review、M5 消费端 App 集成、真实 upstream 脱敏证据、授权媒体持续播放、Android/iOS/TV 实机验收、低端设备性能与 maintainer sign-off 仍为 **PENDING**。
- 不创建 stable tag/release；不能把代码 CI 全绿写成 M3/M4/M6 验收完成。

---
# 历史交接记录（以下状态属于各自历史 SHA，不覆盖上方当前状态）

# 最近交接（2026-12-04）

## 本轮代码基线

- 本轮开发代码 SHA：`805594ce44cf0a562e1337fc88cd9672244740fa`（`test: use empty genre for default filter scene`）；本次交接只更新文档，代码不变。
- 本轮短剧筛选提交链：`64ac3689f380adae337d6e0411221b0d3bfd658c`（输入/游标加固）、`b29653a01b7159c0e41d2ee00911312062fc20cc`（panel 行原地规范化）、`ff532b64bb7dcf8a1a2eed28d3a058ef2d7aca90`（独立 DistributionOrigin）、`fa8def3b72cfdb763bd7dba50ba5715b4dd23a25` 与 `e26bf2a4adac1df1e7294fe369c75d6e832d5ee1`（gofmt 修正）、`805594ce44cf0a562e1337fc88cd9672244740fa`（修正默认 scene 测试参数）。
- ShortFilter 已实现 selector panel、筛选作品分页、八个受限 filter keys、V103 签名 POST、`sf1.` 不透明有界游标和 Mobile JSON façade。Core 游标绑定 selections、offset、service session 与 seen series IDs；输入拒绝 null/多段 JSON、未知 key、空值/重复值、超界尺寸及伪造/重复历史 ID。
- `V103CatalogProtocol` 已将 `DistributionOrigin` 与 `APIOrigin` 独立配置。固定 v1.0.3 默认 distribution host 与 API host 相同，但 API 区域覆盖不会隐式改变 `/reading/distribution/` 路由。
- 兼容依据：`xiaobei206/openhongguo@c38e6e063173845b3f65f8f294981a38d41321ba`，只读参考；未修改参考仓库，未新增运行时依赖或复制上游源码。

## 精确 SHA 的实际 CI

- Go CI [run #47261116175](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47261116175)，精确 SHA `805594ce44cf0a562e1337fc88cd9672244740fa`：**success**。Go 1.26.x、1.27.x 两个 job 均通过 release/dependency/API preflight、依赖清单、module verify、gofmt、vet、unit tests、race tests 和 package build。
- Mobile bindings CI [run #47261115930](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47261115930)，精确 SHA 相同：记录时 workflow 尚未完成；Android AAR job `144800620972` **success**，上传 artifact `15807700389`；iOS XCFramework job `144800620253` 当时仍为 **queued**，上传后双平台 re-verification 尚未执行。不得将此状态描述为 M4 全绿。
- 上一轮错误测试参数已定位：`BuildShortFilterPanelRequest` 的 public 参数以空字符串表示默认 genre，而非字符串 `default`。SHA `e26bf2a` 的 Go CI #47260956319 在 Go 1.26/1.27 的 Run tests 步骤失败；提交 `805594c` 将两个 distribution-origin 测试调用改为传入空 genre，当前 SHA 的两组 Go CI 已通过。
- 之前 Go CI 的 gofmt-only 失败也均有修正提交：`64ac368` 的空行问题、`ff532b6` 的常量对齐、`fa8def3` 的测试结构体字段对齐。它们不是最终通过证据；当前 Go 通过证据仅指向 SHA `805594c`。
- 未在本执行环境本地运行 Go 测试（没有可写的仓库工作树）；实际自动化测试结论来自上述 GitHub Actions。fixture/httptest 不证明线上服务接受、真实匿名身份可用或 Android/iOS/TV 实机兼容。

## 已完成的自动化开发

- Core 当前已包含搜索/发现/榜单、上新日历、小说分类、Person/PersonWorks、ShortFilter panel/content 和签名/分页。
- PersonWorks 保持独立默认 5 次请求预算；普通请求预算 4、播放预算独立。
- ShortFilter 已补 panel 选项 trim/重复项拒绝、单页重复 series ID 拒绝、cursor 历史重复 ID 拒绝、Mobile JSON 严格解码和跨页 façade 测试。
- DistributionOrigin 的单独配置、默认 host 和请求路由有独立 protocol 测试；移动测试 fixture 通过注入相同本地测试 origin 覆盖请求闭环。
- 短剧筛选兼容说明见 `docs/compatibility/2026-12-04-short-filter.md`；本轮未将旧 SDK 的非续接空页行为误报为 Core 可续页。

## 未完成 / 风险与审核边界

- ShortFilter、Person/PersonWorks 及其它目录接口均未取得本轮真实 upstream 响应/真实匿名设备/真实设备验证；不得标记 Protocol-Verified 或 Device-Verified。
- 仍需审计并优先迁移 pinned SDK 中的系列周边能力：`GetSeriesBatch`、`GetAlbum`、`SeriesRecommend`、`Seasons`；先核实 Core 当前覆盖和真实 wire contract，再选择最小可自动化切片。
- 旧审核报告的 PASS WITH CARRY-FORWARD 只适用于报告所列 SHA/范围，不覆盖本轮新增的 ShortFilter/DistributionOrigin 代码。当前 SHA 尚无独立 M2/M3/M4 review。
- M2 仍有真实注册/激活和目录查询闭环、激活 2xx body 业务判据、旧 Android 资源测量、根 License 决策等门禁；M3 的真实播放 adapter/授权媒体持续播放与 key-material 关联验证仍开放。
- 根 `LICENSE`、依赖/再分发法律审查、独立 M2/M3/M4 review、M5 消费端集成、Android/iOS/TV 实机验收和维护者签署均未完成；本轮没有发布 release 或 tag。

## 下一轮工作

1. 先复核 SHA `805594c` 的 Mobile run #47261115930：检查 iOS job、双平台上传 artifact 和 re-verification；以 run/job 实际状态更新本文件。
2. 继续审计 `openhongguo@c38e6e0` 的系列周边公开入口，优先 `GetSeriesBatch` / `SeriesRecommend` / `GetAlbum` / `Seasons` 中证据充分、可 fixture 测试的最小切片；参考仓库保持只读。
3. 对 ShortFilter/PersonWorks 最新变更补独立定向 review 需求；不得由开发者自审伪装独立 PASS。
4. 继续推进尚可自动化的 M2/M3/M4 工作，不等待最终人工实机验收；每次写入前校验 main SHA，原子提交并记录精确 CI。
5. 后续将真实服务、授权媒体、License、独立 review 和实机门禁保持 PENDING，直到各自有对应责任方和证据解除。

---

# 会话交接档案（Handoff）

> 以下内容为历史交接快照，用于保留当时的提交、CI 和决策记录。历史段落中的“下一步 / Next automatable task”只描述当时状态；如与本文件顶部“最近交接”冲突，以顶部最新交接为准。不要按旧快照重复执行已完成的 Person/PersonWorks 或 ShortFilter 迁移。

## 2026-12-04 M2/M4 update — mobile novel-category façade test and exact-SHA pipeline checkpoint

- Latest code-bearing main SHA: 5fa02fd503637ae0b83a8ea8f3687c9953ad7b36 (test-only follow-up to the category front/landing implementation). The preceding test commit 597a0ab74ad4b17c2f4f2b4c2fd253aa12f7969d was caught by Go CI's formatting gate because of one extra blank line at EOF; 5fa02fd removes it.
- Added TestMobileNovelCategoryFacadeReturnsPagesAndUpdatedProfile in bindings/mobile/client_test.go. The fake-server integration test covers device registration/activation, signed category-tabs and landing requests, audience/filter parameters, cursor continuation without resending filters, JSON envelopes and stable profile persistence. It does not claim live upstream acceptance.
- For code SHA 5fa02fd503637ae0b83a8ea8f3687c9953ad7b36: Go CI run #47255147168, workflow #224, passed Go 1.26.x and 1.27.x including release/dependency/API checks, gofmt, vet, unit tests, race tests and build. Mobile CI run #47255147158, workflow #101, passed Android AAR, iOS XCFramework and post-upload artifact verification. Artifacts #15803448678 (Android, SHA-256 2ff186dab2df7a4f6e7c7149d8cc39a99399dde5c720c9668ac1160851958201) and #15803443685 (iOS, SHA-256 e9ae944ffe6c9f4fe3a793d414b51f573d0a343b41d349ea58ded24c720859f3) were re-downloaded and checked against SHA256SUMS, exact source SHA/workflow ID, module sums, API snapshots and third-party notices.
- Documentation sync commit 0c71dce36e317308d3367889458cd22e339d29f1 updates README, ROADMAP and M6 status and reconciles docs/release/PUBLIC_API.md with the 19-method allowlist in TestMobileFacadePublicAPIBaseline. This docs change triggered a fresh exact-SHA pipeline: Go CI run #47255653755, workflow #225, passed both Go versions; Mobile CI run #47255653777, workflow #102, passed Android AAR job #144782156755, iOS XCFramework job #144782156374 and post-upload re-verification job #144782865850. Artifacts #15803664007 (Android, SHA-256 e32aaf21d1390564466016666803d100b7b1647173f6674192b5c0446277ce19) and #15802084865 (iOS, SHA-256 049d741900f71940d086bb1b86796a7811f0f05bb94660970d3ee923d74d1847) were downloaded and verified against archive manifests, exact source SHA/workflow run ID, module sums, API snapshots and third-party notices.
- Next automatable M2 task: migrate the public Person/PersonWorks surfaces after reviewing their contracts in xiaobei206/openhongguo revision c38e6e063173845b3f65f8f294981a38d41321ba (sdk/person.go, internal/protocol/request.go, internal/protocol/parse.go, internal/protocol/cursor.go). Person is GET /reading/user/profile/get/v1/; PersonWorks first discovers the device-specific “剧作” tab via POST /novel/commentapi/user/profile/{userID}/v1, then fetches paged works with a per-user/per-tab cursor. Core has not migrated these endpoints yet. Keep the reference repository read-only and add bounded cursor, protocol/parser, lifecycle, invalid-input and mobile façade tests before marking parity done.
- Still PENDING: root LICENSE, legal/dependency redistribution approval, independent M2/M3/M4 reviews on the candidate SHA, live upstream/device validation, authorized-media playback, M5 consumer-app integration, physical Android/iOS/TV acceptance and owner sign-off. No stable tag/release is authorized.

> 新会话先核对当前 main HEAD 和所有最新 workflow；如 Mobile CI #102 已结束，先检查 iOS/Android job 与 artifact re-verification，再推进 Person/PersonWorks.


## 2026-12-04 M2/M4 update — new-release calendar + novel category endpoints, exact-SHA CI green

- Current code-bearing main SHA: `d72e1e16c49b15c27be063c114a4ddda1329d2a1`. The category feature landed in `f5467cf53bc8021e0c186044c8750a14c4b2fb23`, followed by two gofmt-only correction commits; no force-push or branch rewrite.
- Migrated source-informed v1.0.3 public 上新日历 `/reading/user/subscribe/list/v1/` and its mobile façade `NewReleases(date,cursor)`: released/upcoming rows, calendar dates, bounded date/session-bound `nr1.` cursor, URL/text validation, lifecycle/signing/budget integration, parser/request/lifecycle/pagination/negative tests.
- Migrated novel category front/landing `/reading/bookapi/new_category/front/v1/` and `/reading/bookapi/new_category/landing/v1/`: audience tabs, category book rows, author/word-count/score metadata, four observed filter groups, bounded `cat1.` cursor bound to category/tab/filters/offset, strict parser/input limits, signer allowlist, lifecycle/pagination/negative tests, and gomobile `CatalogCategories` / `CatalogCategoryLanding` methods. Category books stay a separate model from playable short-drama catalog items.
- Source comparison used only `xiaobei206/openhongguo` commit `c38e6e063173845b3f65f8f294981a38d41321ba`; the reference repository was not modified and no runtime dependency was added.
- Go CI [run #47254589487](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47254589487): **success** on Go 1.26.x and 1.27.x. Both jobs passed release/dependency/API preflight, dependency verification, gofmt, vet, unit tests, race tests and package build.
- Mobile bindings CI [run #47254589531](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47254589531): **success**. Android AAR job #144778700761 and iOS XCFramework job #144778700394 passed; post-upload re-verification job #144779480837 passed. Artifacts: Android #15801778767, downloaded archive SHA-256 `731342fe25daa3e48c20d9e772b10460ea463fd110bc111f8a2ccad619a421fb`; iOS #15801778850, downloaded archive SHA-256 `95036a0c647c95b4384c0ee7c8fa473bde8a515fd6ac3ca7e242d532ddf45df6`. Re-verification checked both internal SHA256SUMS, exact Core SHA/run ID, matching GO-SUMS/PUBLIC-API/THIRD_PARTY_NOTICES, and notice embedding in AAR and both iOS frameworks.
- Intermediate category code CI attempts exposed only formatting defects: `f5467cf` and `c934f29` failed gofmt; these were corrected before `d72e1e1`. Earlier green baseline `222ba843` remains valid for the preceding release-calendar feature, not the category change. Final current evidence is bound specifically to `d72e1e16...`.
- Next automatable M2 task: continue old v1.0.3 parity review. Start by comparing `Person` / `PersonWorks` source contracts (public profile GET + works-tab/list POST and per-person cursor) against current Core before deciding the smallest safe migration; then review short-filter and other still-justified public endpoints. Keep each adapter bounded and fixture-tested.
- Still PENDING: root LICENSE decision, dependency/legal/redistribution approval, independent M2/M3/M4 reviews on the current candidate, live upstream/device validation, authorized-media/real playback validation, M5 consumer-app integration, physical Android/iOS/TV acceptance and owner sign-off. No stable tag or release.

> 新会话请先读本文件、根目录 AGENTS.md、ROADMAP、REVIEW_PROCESS 和相关审核报告。开始新工作前核对 main HEAD；下面的 CI 证据明确绑定到已验证的源码 commit。



## Historical CI checkpoint — 2026-12-04, SHA 181395f (superseded by newer main checkpoints)

- Historical code/test SHA at that checkpoint: `181395ff05d34bbd84f5cf51cbd61f0a2cb26f5c`.
- Go CI [#47244893800](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47244893800) passed both Go 1.26.x/1.27.x jobs, including release preflight's dependency inventory and API baseline gates.
- Mobile CI [#47244893746](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47244893746) passed Android AAR artifact #15793632534, iOS XCFramework artifact #15794361089, and re-verification job #144746451261.
- This was a historical checkpoint. Its evidence was later superseded by the release-calendar checkpoint `222ba843` and the current category-endpoint checkpoint `d72e1e16`, each with exact-SHA Go/Mobile CI records above.
- Root license/legal notice approval, independent M2/M3/M4 review, real protocol/authorized media, M5 integration, and physical Android/iOS/TV tests remain pending; no stable release.


## 2026-12-04 M6 update — final device acceptance runbook

- Added `docs/release/FINAL_MANUAL_ACCEPTANCE.md` covering exact-SHA artifact selection, AAR/XCFramework SHA-256 and provenance checks, Android/iOS physical-device checks, M5/TV checks, sanitized evidence and explicit mapping to the acceptance manifest.
- Linked the runbook from `docs/release/ACCEPTANCE.md` and `docs/M6_RELEASE_READINESS.md`. All acceptance values remain PENDING; the runbook intentionally does not auto-approve live protocol, device or owner gates.
- Current code-bearing API-baseline implementation is `38b3eae`; the newest workflow runs for SHA `8f693e1` were pending at the latest check. This commit is documentation-only and does not change Go source or workflows.

## 2026-12-04 M6 checkpoint — public API drift guard

- Last confirmed green Go + Android/iOS artifact pipeline remains SHA `86c0517f53cbee3f985d0f5379ea913d8b12e651`: Go run #47238916260 passed on both versions; Mobile run #47238916200 passed Android AAR, iOS XCFramework, and post-upload artifact verification.
- Latest API guard implementation is commit `38b3eaeac092e3e8fb9db2ecf170542c14900595`: committed baseline `docs/release/api-baselines/PUBLIC-API.txt`, checker/test scripts, Makefile targets, Go CI drift gate, and checks in both mobile build jobs. A fresh CI result for this SHA was not visible at the time of this update.
- API baseline comes from the `86c0517` verified Android artifact #15790186125. It is a compatibility regression snapshot, not reviewer approval. Keep `API_FREEZE=PENDING` until independent review of the exact candidate SHA.
- Root `LICENSE`, complete license/redistribution notice review, independent M2/M3/M4 reviews, live protocol and authorized-media verification, M5 consumer-app integration, and physical Android/iOS/TV acceptance remain open. Do not publish stable tags/releases.


## 2026-12-04 M6 接力更新（Go CI 已通过，移动构建核验中）

- 本轮直接提交到 `main`，没有建立长期开发分支。最新已验证源码快照为 `bc32ff583c1fb84d42238578668f96117cc8aba3`（`test: cover invalid ranking score shapes`）。该 SHA 的 Go CI [run #47236271940](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47236271940) 已实跑成功：Go 1.26.x 和 1.27.x 均通过 go mod verify、gofmt、vet、test、race、build，并执行了发布预检 shell 回归测试。
- 同一源码 SHA 的 Mobile bindings CI [run #47236271974](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47236271974) 当时 Android AAR 与 iOS XCFramework 任务仍在执行；未将它们标记为通过。随后如有纯文档提交，源码内容保持不变，但 artifact provenance 仍精确记录实际构建 SHA。
- 本轮源码原子提交：
  - `f12c780` — 修复榜单测试的 Go 格式。
  - `cb58321` — 新增发布预检隔离回归测试、Makefile target 和 Go CI 门禁。
  - `10b5831` — 修复临时验收清单目录创建问题。
  - `0ddd7e1` — 增加 `content_unavailable` 稳定错误码、修复导入/空白榜单 cell ID 校验并补测试。
  - `10a9bc1` — 验收清单要求每个 gate 恰好出现一次，重复/缺失项 fail-closed。
  - `57978c1` — 解析榜单 `rank_score` 时兼容数字/字符串标量；修正请求序列断言（5 次请求）。
  - `bc32ff5` — 增加非标量 `rank_score` 的失败回归测试，并修整重复 gate 测试夹具。
- 许可证初步清单现记于 [DEPENDENCY_LICENSES.md](release/DEPENDENCY_LICENSES.md)。它列出 `go.mod/go.sum` 当前四个模块、固定源码 revisions、已检查的上游 license 文件，以及 v1.0.3 适配包的 Apache 2.0 归属。这个文件不是法律签署：根 `LICENSE` 仍缺失，CI 工具链与 AAR/XCFramework 实际带入的 license notice 仍需审核，`DEPENDENCY_LICENSES=PENDING`。
- M6 仍未完成；不创建版本 tag 或 GitHub Release。未关闭的门禁包括根 license、完整第三方和工具链许可证复核、Go/mobile API freeze、当前 SHA 的独立 M2/M3/M4 审查、真实上游/设备验收、M5 消费端集成和维护者 sign-off。维护者计划最后人工测试，自动化 fixture/CI 不能替代实机结果。

## 1. 项目与当前状态

- 仓库：https://github.com/xiaobei206/beixiaoguo-core
- 主分支：main
- Go Module：github.com/xiaobei206/beixiaoguo-core，go.mod 最低 Go 1.26.0。
- 最新代码/测试基线：`7d214ffba6985b33f39041a9a9dbaaa4557e1cb4`，提交 `fix: share sign_v3 Gorgon and Helios nonce`。Go CI [run #47191051962](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47191051962) 对该精确 SHA 的 Go 1.26.x/1.27.x 均通过 verify、gofmt、vet、test、race、build。Mobile bindings [run #47191051491](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47191051491)：Android AAR job success，artifact #15768442236；iOS XCFramework job ID `144556562364` 仍 queued。该 Mobile run 不能记作双平台完成；Android artifact 下载后的 hash 复验尚未执行。本次文档提交不改变上述源码验证基线。
- 稳定行为参考：xiaobei206/openhongguo v1.0.3；M2 没有修改该仓库。
- M1/M1.1 已完成；M1.1 独立审核结论为 PASS WITH CARRY-FORWARD。
- M2 主线已包含设备档案、V103 匿名注册/激活/heartbeat、guest state、V103Signer、搜索及单作品详情/分集解析；这些为 source-informed、fixture/httptest 验证的实现，不等同真实服务验收。
- M2 第一版源码 SHA `233201d5ea2e19e1fed7187740bca55822997ce5` 的旧 CI 证据为 run #22。
- M2 初审 1 项 P1/4 项 P2、第一轮复审 3 项 P2、第二轮继续复审 3 项 P2 均已提交开发整改。最终提交 SHA `ae5d9b4a46da915f5496afcc488437194a652574` 的 GitHub Actions [run #45](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47059854637) 在 Go 1.26.x / 1.27.x 的 go mod verify、gofmt、vet、test、race、build 全部成功。
- M2 最新第三轮修复后独立定向复审结论为 **PASS WITH CARRY-FORWARD**；审核报告所在 [PR #4](https://github.com/xiaobei206/beixiaoguo-core/pull/4) 已关闭但未合并，报告仍未进入 main，原报告保持不变。完整 M2 仍未验收，真实注册/激活/目录协议、线上证据、设备联调和老设备性能门禁继续 carry-forward。

## 2. M1 / M1.1 审核和 CI 历史

M1 源码：
- M1 工程骨架：commit 4aa2ba2bf34651ff763eeec2b975bf2276fa8d61。
- CI 修正：commit 0e40d7343e5bd94e28c00d54bd50754c8736bd8d。
- Actions [run #2](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47017239015)：Go 1.26.x、1.27.x 均通过。

M1.1 源码：
- 功能实现：98add5dc558ef1fccf37cd089b252c6acc043fec。
- 格式修正：a5cc1ef4ceb52009c564de58273472c085e0e4e4。
- 测试文件最后一处格式修正：8265ae20083fd8c5dcf89112d474312139395b80。
- Actions [run #3](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47019082402)：Go 1.26.x、1.27.x 的 go mod verify、gofmt、vet、test、race、build 均通过。
- 独立审核报告：[2026-12-03-m1.1-review.md](reviews/2026-12-03-m1.1-review.md)，结论 PASS WITH CARRY-FORWARD。

## 3. M2 第一版源码提交和初版 CI 历史证据

M2 实现按小步直接提交到 main。主要源码提交：
- transport 重定向与 RoundTripper boundary：45b66b7119ea61f308518a1533721e53b826c0a6。
- 稳定错误码：3bd2215e3b4d6807403b2630abfe6668f0ced1c9。
- ProfileStore.Load ownership contract：2eef41c2c209eb086bd84d938e9e453f8cef7943。
- DeviceProfile、注册/激活生命周期：da22c564cb1b1e125f83fcad7c7457eff98c5717。
- Signer DTO：1e878574b96e492ccfb339e409c3417eb0f461f5。
- SearchCatalog 最小垂直切片：42c6e81466a0044db987c1c16f9bc96e7aff57ff。
- Client 的请求预算、签名执行、并发和响应体上限：0921e2c3b104b079abdd56e3191023e2d835e7c0；随后格式同步。
- M2 fixture 测试：1af695977c5783b6370aa695335c565cf6a53751；随后格式同步。
- 控制字符校验修正：a2fb25ee7c79ac0e8eb867a83c8d6ea832e2e2f0。
- catalog query 校验修正：b7fb7e66ed227119e6c9f238662406b0d059feed。
- 错误码 gofmt 修正：5d3517467c59835e9fc9d6a98fa27ab968ff72af。
- Response Body timeout cleanup race 修复：61f252f9f5c2043ff1562b2f35bf9188bd1eb7d2。
- **第一版垂直切片的源码 commit（run #22 验证）：233201d5ea2e19e1fed7187740bca55822997ce5。**

正式 GitHub Actions：
- [Go CI run #22](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47023785952)
- head SHA：233201d5ea2e19e1fed7187740bca55822997ce5
- 状态：completed / success。
- Go 1.26.x 与 Go 1.27.x 两个 job 均通过：go mod verify、make fmt-check、make vet、make test-go、make test-race、make build。
- 最后一次代码变更之后的 README、ROADMAP、ARCHITECTURE、TESTING、DECISIONS、M2_PROTOCOL_BOUNDARIES 和 HANDOFF 更新均为文档改动；CI 工作流对 Markdown 路径设置 paths-ignore，未改变上述已验证源码。

### M2 CI 中间失败记录（透明保留）

- run #15 / #17：gofmt 阶段发现 device.go、catalog.go 的控制字符字符串被写成实际 NUL/换行；更换为 Unicode control-character 校验 helper 后修正。
- run #19：gofmt 发现 errors.go 的常量列对齐；修正。
- run #20：普通测试通过，race 测试发现 context.AfterFunc 回调句柄与 Body 创建流程之间的数据竞争；已移除共享句柄写入，保留 sync.Once 的关闭/释放保护。
- run #21：移除回调句柄后，boundedResponseBody 结构字段对齐未同步，gofmt 再次拦截；随后修正。
- run #22：最终 Go 1.26.x / 1.27.x 全部门禁通过。
- 以上失败均是真实 Actions 结果；不能只引用最后成功记录而抹去修正过程。

## 4. M2 已实现的代码边界

### 设备档案与注册/激活
- device.go 定义 DeviceDescriptor、schema v1 DeviceProfile 和版本化 JSON 编解码。
- CDID、OpenUDID、ClientUDID、OAID、ReqID 使用 crypto/rand 本地生成；测试可注入 entropy/clock。
- 设备档案默认最多 64 KiB；设备字段、标识格式、注册 ID 成对关系均校验。
- DeviceProtocol 只构造注册请求、解析注册响应和构造激活请求；adapter 不允许隐藏 I/O。
- RegisterDevice / ActivateDevice / EnsureActiveDevice 串行化设备生命周期，避免同一个 Client 并发重复注册。
- 注册完成必须获得合法 DeviceID 和 InstallID；无效响应不持久化成已注册状态。
- 激活状态目前只在 Client 内存中记忆；进程重启后允许重新激活。
- 当前没有自动换设备/轮换策略；也没有持久化 access token、Cookie 或 attestation。

### Transport 与重定向
- 保留原有高层 Transport.Do 作为兼容边界；其实现若内部自建 http.Client 并跟随重定向，Core 无法拦截隐藏的每一跳，因此该 Transport 实现者必须遵循 GoDoc 中的 redirect 责任。
- 新代码推荐 Options.RoundTripper。Core 包装为受控 http.Client，执行统一 CheckRedirect 和 operation budget。
- 未签名、只读 GET/HEAD 仅允许 same-origin redirect；跨 Origin 及带副作用的 method 均拒绝。
- signed、注册 POST、激活请求一律禁用自动重定向。
- 自定义 *http.Client 走特殊识别路径：Clone 后保留原配置并在原 CheckRedirect 前叠加 Core 策略。

### 签名
- signer.go 定义 SigningInput、Signature、Signer。
- DoSigned 和 SearchCatalog 均由 Client 控制签名前后的请求。
- Signer 不得改变 HTTP method、origin、path 或 body；只允许签名所需的 query 和合法签名 headers。
- 拒绝 Cookie、Authorization、Host、Content-Length、Transfer-Encoding、Connection 等敏感/消息 framing header，以及空签名材料、非法 header 名和 CR/LF。
- 缺失 Signer、签名失败或越权修改均返回稳定错误；不静默 fallback。
- 所有签名请求的 301/302/303/307/308 均不自动跟随，same-origin 也不例外。

### 响应体、并发和请求预算
默认值均可由 Options 覆盖，且不是 Android 实机性能承诺：
- RequestTimeout：15 秒，包含 Response Body 读取阶段。
- MaxResponseBodyBytes：8 MiB，超限 CodeResponseTooLarge。
- MaxProfileBytes：64 KiB。
- 签名请求 body：1 MiB，需 GetBody 才可快照给 signer。
- MaxConcurrentRequests：每 Client 4 个 in-flight 请求；直到 Body EOF/Close 才释放槽位，超限 fail-fast 返回 CodeConcurrencyLimit。
- RequestBudget：每次高层 operation 默认 4 次网络交换；注册、激活、目录搜索共享同一预算；超限 CodeRequestBudgetExceeded。
- HTTP/2 MaxConnsPerHost 只控制连接池，不代替 Core semaphore。
- context cancel/deadline 会自动结束 response body 并释放槽位；sync.Once 保证清理仅发生一次。

### 目录协议垂直切片
- `catalog.go` 提供搜索与基础目录模型；`catalog_detail.go` 提供 `SeriesProtocol`、`Client.GetSeriesDetail` 和 episode DTO/校验。
- `catalog_v103.go` 的 `V103CatalogProtocol` 构造 v1.0.3 搜索 GET、单作品详情 POST，并解析搜索卡片、作品详情与分集列表；缺失 `disable_play` 保留为未知状态，不当作可播放。
- `V103Signer` 为已接入的搜索/详情请求提供 v1.0.3 签名；设备侧 `V103DeviceProtocol` 覆盖注册、激活、heartbeat 与 guest cookie allowlist。
- 本地 httptest/fake signer 覆盖注册 → heartbeat → 激活 → 搜索/详情调用链、查询顺序和响应结构；testdata 中的样本是合成 fixture，不是线上抓包。
- 发现、分类、榜单及其它未接入的独立目录 endpoint 仍未实现；详情接口已返回作品下的 episode 列表。

详细 API/adapter/资源约束见 [M2_PROTOCOL_BOUNDARIES.md](M2_PROTOCOL_BOUNDARIES.md)。架构、测试与决策同步在 ARCHITECTURE.md、TESTING.md、DECISIONS.md 和 ROADMAP.md。

## 5. 未完成事项与明确限制

1. **Source-informed v1.0.3 adapters 已接入，Live Protocol-Verified 仍 Open。** Core 已有 V103DeviceProtocol、V103Signer、V103CatalogProtocol、V103PlaybackProtocol；真实红果服务对当前请求签名、设备参数、响应 schema 和灰度行为的接受情况尚未通过脱敏 live capture 验证。
2. 当前实现依据固定 `openhongguo v1.0.3` 源码、签名回归向量与合成 fixture；线上样本应继续登记来源/日期/版本并脱敏。不要把合成 fixture 描述成线上抓包。
3. 至少一轮真实设备联网注册、激活、搜索、详情和持续播放尚未完成；本地 fake transport/Go CI 不等于线上兼容。
4. M2/M3 在旧 Android 设备的 CPU、内存、请求成本和持续解码性能实测尚未完成。
5. 搜索与单作品详情/episode 列表已有实现；发现、分类、榜单等其它独立目录 endpoint 仍待证据与开发。
6. gomobile façade、Android AAR、iOS XCFramework、Android UI 尚未实现。
7. Spade 派生有固定 v1.0.3 回归向量，但真实受保护媒体的下载、DRM/CENC 解密与播放器验证仍未完成。
8. 稳定仓库 openhongguo 未修改，亦未增加对 beixiaoguo-core 的依赖。

## 6. 当前审核结论与下一步

2026-12-03 对 M2 第一版 fixture-backed vertical slice 的独立审核已完成：
- 报告：[2026-12-03-m2-review.md](reviews/2026-12-03-m2-review.md)。
- 结论：**CHANGES REQUIRED**。
- 原始初审的核心阻塞项为 `M2-P1-01`（`transport.go` 的非完整方法黑名单）；该项已在 `17810e6` 修复为 GET/HEAD 安全方法白名单，等待独立定向复审确认。
- 另外记录 `M2-P2-01` 至 `M2-P2-04`：DoSigned 原始请求 Body 生命周期、MaxInt64 响应上限整数溢出、零值 DeviceDescriptor 延迟失败、1 MiB 签名请求体限制与可配置性文档不一致。
- M2-P1-01 与 M2-P2-01..04 已在修复源码 SHA `17810e6ef0a7acc57790593123e4db8ba5ee5999` 中处理；完整双版本 CI run #38 成功。
- 源码实现整改已完成，但没有把初审报告的历史结论改写成 PASS；需要独立审核者对新 SHA 做定向复审，并在审核报告的 Re-review 区域登记结果。
- 这次只审核 M2 第一版切片。真实注册加密 envelope、线上请求字段和签名算法/向量、真实服务联调、实际设备联调、低端 Android 性能数据以及其他目录接口仍未完成；这些不得因 M2 fixture CI 通过而标记完成。
- 是否完成完整 M2，仍须按 `docs/ROADMAP.md` 中的真实上游/设备门禁验收，或由维护者明确记录阶段范围调整。未经用户明确要求，不开始 M3，不做 Playback/DRM。

## 7. 历史性能与移动边界

- M1 benchmark 见 docs/benchmarks/2026-12-03-m1.md，仅是开发机数据。
- M1 只建立低端 Android 测量方法/设备清单；M2 测 Go Core 请求成本；M4 测 AAR/XCFramework；M5 测完整应用。
- 根包是 Go 原生 API；未来 gomobile 目标仍为 M4 单独建立的 bindings/mobile。没有为 M2 提前生成移动绑定。
- 当前容器仅有 Go 1.23.2；M2 正式源码验证以 Actions Go 1.26.x / 1.27.x 为准。不要把临时兼容测试环境当成目标工具链证明。

## 8. 审核接力流程

- 开发按 ROADMAP 完成可验收切片，更新 Handoff 与 CI 证据。
- 独立审核 GPT 按 REVIEW_PROCESS 审核精确源码 SHA，并将报告存入 docs/reviews/。
- 修复者按报告逐项改动；审核者对修复后的新 SHA 定向复核。
- AGENTS.md、HANDOFF、ROADMAP 与 review archive 是跨会话交接依据，不要求某个单一对话一直持续。


## 9. M2 审核整改进展（2026-12-03）

### 修复源码与 CI
- 修复目标 SHA：17810e6ef0a7acc57790593123e4db8ba5ee5999。
- 正式 CI：[Go CI run #38](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47039337557)，head SHA 与上述修复源码一致，Go 1.26.x / Go 1.27.x 两个 job 的 go mod verify、gofmt、vet、test、race、build 全部 success。
- run #38 相较于之前 run #37 还增加 MaxInt64 / MaxInt64-1 响应体上限测试，以及证明配置为 2 MiB 后可签名/发送超过默认 1 MiB 请求体的测试。
- 期间格式检查曾真实失败数次；最后以 run #38 全套门禁结果为准，不隐藏中间失败。

### Findings 对照
- **M2-P1-01 Resolved in code; re-review pending：** transport.go 只允许 GET/HEAD 在 same-origin 下自动重定向；OPTIONS、TRACE、PROPFIND、LOCK、PURGE、未知自定义方法及写操作方法均被拒绝。测试对 10 种方法 × 301/302/303/307/308 验证目标不收到第二跳，错误码为 CodeRedirectRejected。
- **M2-P2-01 Resolved in code; re-review pending：** DoSigned 接管输入 Body 所有权并在每个返回路径关闭一次；SearchCatalog 同样清理 adapter 构造的 Body。计数型 Body 覆盖成功、Signer 失败和超限路径。
- **M2-P2-02 Resolved in code; re-review pending：** 通过比较 remaining 与当前读取缓冲区长度后再裁切，避免 remaining+1 溢出；MaxInt64 和 MaxInt64-1 皆有回归用例。
- **M2-P2-03 Resolved in code; re-review pending：** 若配置 DeviceProtocol 或 CatalogProtocol，NewClient 即刻验证 DeviceDescriptor；零值在构造阶段返回 CodeInvalidArgument，不构造虚假默认型号。
- **M2-P2-04 Resolved in code; re-review pending：** 新增 Options.MaxRequestBodyBytes；0 对应默认 1 MiB，正值最高 8 MiB，负值或超过硬上限立即拒绝。GoDoc、M2 协议文档、测试与 ADR 已同步。
- 初审报告 docs/reviews/2026-12-03-m2-review.md 保留原始 SHA 的 **CHANGES REQUIRED** 历史结论；开发者没有替代独立审核者填写 Re-review 结果。

### 复审新增三项 P2 的开发整改（2026-12-03）

- **M2-RR-P2-01：已修复，等待独立复审。** 对 DeviceProtocol 构造出的注册/激活请求 Body 加入 close-once guard，并在 Build 返回后立即取得所有权、通过 defer 覆盖错误、校验、取消、请求预算/并发提前拒绝及 dispatch 路径。成功/失败由 transport 提前关闭也不会导致底层 Body 双重 Close。回归测试 `TestM2DeviceProtocolRequestBodyClosedExactlyOnce` 对注册、激活各覆盖 9 种路径，验证底层 Close 恰好一次；改动提交 `2bc2087deb9b4e031e07365ceeb173aa9c0d8017`。
- **M2-RR-P2-02：已修复，等待独立复审。** 正向测试改为 GET/HEAD × 301/302/303/307/308 表驱动矩阵，验证目标收到一次请求、最终状态成功且请求方法保持不变。
- **M2-RR-P2-03：已修复，等待独立复审。** `Transport` 和 `Options.Transport` GoDoc 明确同源 GET/HEAD 白名单、所有其他方法拒绝跳转、signed 请求拒绝重定向，以及高层 Transport 的 Body 生命周期责任。
- 代码/测试格式修正提交：`e8779831cb666ca942cf5bac2788bc57b2989d61`。Go CI [run #40](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47053874581) 精确覆盖该 SHA；Go 1.26.x、1.27.x 所有 job 及 go mod verify/gofmt/vet/test/race/build 全部成功。先前 run #39 的格式检查失败已由该提交修正，不隐藏该次失败。
- 独立复审报告只存在于审核分支/开放的 [PR #3](https://github.com/xiaobei206/beixiaoguo-core/pull/3)；开发者没有更改审核报告中的结论或自行填写 Reviewer 的复审结果。

### 仍未解除的 M2 门禁与观察项
- **M2-Q1 Open：** 激活 HTTP 2xx Response Body 是否包含业务失败码，必须在真实脱敏上游响应中确认；目前不做猜测性解析。
- **设备轮换 Deferred：** 在获得真实的失效/设备拒绝触发条件与协议契约前，不自动轮换身份；避免破坏已注册设备状态。
- 仍缺真实注册/heartbeat/激活、搜索/详情请求被线上服务接受的证据，真实 guest cookie/EGDI 生命周期对照，异常业务码语义，低端 Android 性能及真实设备验收。
- 发现、分类、榜单等独立目录 endpoint 仍未接入。
- M3 的真实播放请求/媒体下载/DRM 解密、gomobile façade、AAR/XCFramework 和 Android UI 尚未交付。
- 下一步是继续完成 M3 source-contract 缺口和 M4 façade；最终将线上协议、真实设备与老电视持续播放列入一次性人工验收。

### 第二轮继续复审新增问题整改（2026-12-03）

- **M2-RR2-P2-01：已修复。** `signRequest` 在签名副本 Header 为 nil 时初始化 `make(http.Header)`；不修改调用方原始 Header。测试用 nil Header 请求和真实 httptest server 验证签名头正常发送。
- **M2-RR2-P2-02：已修复。** 空 Request.Method 在签名前规范化为 GET，并写入 SigningInput 和发送副本；真实 httptest server 断言实际收到 GET，原 Request.Method 不被修改。
- **M2-RR2-P2-03：已修复。** DeviceID/InstallID 只接受同时为空的 Pending pair 或同时存在的规范 Registered pair；仅空白、首尾空格、单边缺失、`0` 均在 Profile encode/decode 返回 CodeProfileInvalid。损坏存档不会跳过注册。
- **M2-RR2-Q1：安全默认已落地。** 若 Request.Host 非空且与 Request.URL.Host 不同，DoSigned 在调用 Signer 和 Transport 前返回 CodeSignatureInvalid；不会假设未验证的 Host authority 应被签名器忽略。真实协议若将来需要 Host override，需另有签名向量与显式 authority 契约后重新设计。
- 修复代码最终 SHA：`ae5d9b4a46da915f5496afcc488437194a652574`；[Go CI run #45](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47059854637) 精确覆盖该 SHA。Go 1.26.x/1.27.x 的 go mod verify、gofmt、vet、test、race、build 全部成功。
- 开发者没有修改三份独立审核报告，也没有自行写入 Reviewer 的复审结论；当前等待对新 SHA 的独立定向复核。

最后更新日期：2026-12-03（初审及前两轮复审共 11 项代码 Finding 均已完成开发整改；最终提交 SHA `ae5d9b4a46da915f5496afcc488437194a652574` 的 Go 1.26.x / 1.27.x run #45 全绿；等待独立定向复审；完整 M2 门禁未完成）。


## 10. M3 第一版开发交接（2026-12-03）

### 已实现范围（2026-12-03）

当前已有第一版 fixture-backed 播放编排代码，尚不代表 M3 完成：
- 根包新增 playback.go，提供固定四路线顺序、路由尝试策略、错误分类、统一预算、流模型、codec 能力选择和脱敏诊断。
- PlaybackProtocol 是纯适配端口，只构造/解析，不执行网络 I/O；真实 V5/Legacy 请求体、真实签名向量和响应 parser 尚未接入。
- single/multi V5 保留 2 次尝试（只对 2xx 空响应重试一次）；video_tab 允许 1 或 2 次（第 2 次由 adapter 切换 host，并只对空响应或明确标记的 404/405 降级）；Legacy 固定一次。
- 默认播放 operation budget 为 14 次：最坏情况下注册/激活 2 + single 2 + multi 2 + video_tab 2 + legacy 1 + 全调用共享 fallback_api 变体 5。最大可配置 64；普通 operation 默认预算仍为 4。两种预算均使用现有同一 Client requestBudget 与并发/响应体限制。
- fallback_api 仅在主模型无法选出兼容流或主模型解析/校验失败时尝试；有效主流直接成功后不再调用备用接口。备用结果整体替换原候选，不跨响应合并 streams。
- 流级 KeyMaterial 单独持有，密钥上下文不同的同清晰度流也不合并。明文/受保护混合、全部受保护与含受保护流由不同语义表达。当前只校验并保存 Base64 包装 envelope；Spade 解包、真实 DRM 解密和播放器实测尚未实现/验证。
- 当前 fixture 是新 Core 归一化 DTO 的合成样本，不是红果上游原始响应，也不证明真实 API 或设备兼容。
- Actions [run #54](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47074891215) 对精确 SHA `2bd43050cbe0a4a04d7553b353b6e7ea7abf33fb` 的 Go 1.26.x 和 1.27.x 双 job 全部成功：go mod verify、gofmt、go vet、普通测试、race 测试和 build。run #46–#53 曾因格式、枚举编译和一项设备激活诊断断言失败；均按实际日志修正，最终结果以 #54 为准。Android/iOS 绑定及真实设备播放未验证。

完整差异与外部研究见 docs/compatibility/2026-12-03-playback-m3-research.md。

### M2 状态提醒
- M2 第三轮修复集复审报告：[2026-12-03-m2-rereview-third.md](https://github.com/xiaobei206/beixiaoguo-core/blob/review/m2-third-rereview-2026-12-03/docs/reviews/2026-12-03-m2-rereview-third.md)，结论 PASS WITH CARRY-FORWARD；报告归档 PR #4 仍 Open，main HEAD 不含此报告。
- CI run #45 精确验证 `ae5d9b4a46da915f5496afcc488437194a652574`，不能把 CI 结果说成覆盖后续文档 SHA `6ab86b8`。
- 完整 M2 继续未完成：真实匿名注册加密 envelope、激活 2xx 业务码核实、V5/目录签名向量与 parser、真实设备注册激活目录闭环、老 Android 资源实测、消费端 ProfileStore 与许可证/代码迁移许可决策。

### M3 当前未完成项
- 没有红果真实 single/multi/video_tab/Legacy protocol adapter；当前仅存在 adapter port 与合成 fixture test double。
- 尚无可公开的真实脱敏播放响应 fixture；normalized candidate JSON 只覆盖新 DTO。
- 没有实际 Spade unwrap/ContentKey API，Base64 格式检查不代表 key 可解包。
- 没有真实上游请求、真实 Android/iOS、模拟器或播放器解码实测；均为 Not Verified。
- 本提交 SHA 的 CI 已通过 Actions run #54；该结果仅覆盖 fixture-backed Core 实现，不覆盖真实 API 或设备解码。
- M3 独立审核报告必须由独立 Reviewer 生成，开发者不写入 `docs/reviews/`。

### 下一步
1. 由独立 Reviewer 对 SHA `2bd43050cbe0a4a04d7553b353b6e7ea7abf33fb` 做 M3 第一版 fixture-backed route/model/DRM-safety 范围的定向审查，不写入开发者自建审核结论。
2. 补齐真实协议 adapter 所需的 M2 registration/profile/Signer 契约与脱敏播放响应证据，再增加真实 fixtures。
3. 实施 Spade KeyMaterial unwrap 的独立测试向量，并在确认密钥—流关系后再开放真实 DRM 交付。
4. 在至少一台 Android 实机验证实际媒体持续解码/解密；不能以 URL、HTTP 200 或封面作为通过。
5. iOS 共享模型 fixture 验证与 M3 全部验收门禁未满足前，不得标记 M3 完成。

最后更新日期：2026-12-03（main `c7f1c3cd6f82d3bcd535a35297ce5c2bd4ebeafa`；M3 审核 P1/P2 已作代码修复；Actions run #56 双版本全项通过；待独立 targeted re-review，完整 M2 与 M3 真实协议/DRM 解包/实机门禁未完成）。

## M3 独立审核整改记录（2026-12-03）

- 独立审核报告：[M3 第一版独立技术审核报告](https://github.com/xiaobei206/beixiaoguo-core/blob/review/m3-independent-review-2026-12-03/docs/reviews/2026-12-03-m3-review.md)；报告目标 SHA 为 `e3c624cdf3262473446c782707bc964786dfa4e2`，结论 **CHANGES REQUIRED**。原始审核报告未被修改。
- **P1-01（已由代码修复，待独立定向复审关闭）：** 在公共 `doWithPolicy` 的 signed policy 边界拒绝 `Request.Host != "" && Request.Host != Request.URL.Host`，返回稳定 `CodeSignatureInvalid`，且在扣请求预算和进入 Transport 前拒绝。覆盖 Legacy 与 fallback 两条预签名请求回归测试，验证请求未达到 Transport、错误不可降级。
- **P2-01（已由代码修复，待独立定向复审关闭）：** 播放预检继续记录通用的 `PlaybackFailureDevicePrecondition` 诊断，但公开错误包装会保留原始稳定 Core ErrorCode，不再把注册、ProfileStore、档案错误统一改成 `CodeDeviceActivation`。测试覆盖注册构造失败、Store Load/Save 失败、Store 缺失、档案无效、激活构造失败；另验证缺失档案按既有流程进入注册而非错误地向调用方返回 ProfileNotFound。
- 代码修复提交：`96bf47b3bd1053a7a7cd5e88e4cd5abbad1cb5e4`；格式修正提交：`c7f1c3cd6f82d3bcd535a35297ce5c2bd4ebeafa`。
- GitHub Actions [run #56](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47081407322) 对精确代码/测试 SHA `c7f1c3cd6f82d3bcd535a35297ce5c2bd4ebeafa` 的 Go 1.26.x 和 Go 1.27.x 均通过依赖校验、gofmt、vet、普通测试、race、build。
- 当前 `main` 的 M3 切片仍**等待独立 Reviewer 对新 SHA 做 targeted re-review**；本记录不是自审通过声明。真实协议 adapter、Spade 解包、Android 实机持续解码/解密、iOS fixture 验证以及完整 M2/M3 阶段门禁仍未完成。


## M2 增量切片：v1.0.3 搜索与作品详情（2026-12-03）

- 历史开发 PR：[ #7 — feat: add v1.0.3 catalog detail adapter](https://github.com/xiaobei206/beixiaoguo-core/pull/7) 后来关闭且未合并；其搜索/详情及后续 signer/device 代码已由 main 提交 `bc83bf1ca8bfaba0ae95e1759c7d91c9292347ef` 迁入主线。以下记录是当时 PR 分支开发快照，不代表当前分支状态。
- 代码/测试 SHA：`616364f19cc2cb8d2ad07068b322334a891d31e7`。Actions [run #58](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47085848223) 对精确 head SHA 的 Go 1.26.x（实际 1.26.11）和 Go 1.27.x（实际 1.27.4）均通过 `go mod verify`、`gofmt`、`vet`、`test`、`race`、`build`。首次 run #57 只因新 Go 文件未 gofmt 失败；提交 `616364f` 修正格式后 run #58 全绿。
- 已实现：`SeriesProtocol`、`Client.GetSeriesDetail`、v1.0.3 搜索/单作品详情请求构造与对应 parser；测试覆盖查询字段顺序、详情 POST body/headers、数字/字符串 ID、分集编号、缺失 `disable_play`、错误/畸形响应，以及假注册 → 假激活 → fixture signer → 详情请求链。
- Fixture 是本地合成结构样本，含测试 ID/标题和 `media.invalid` 域名；并非线上抓包。测试通过只证明 Core orchestration 与 parser contract，不证明服务端接受请求。
- 状态：Implemented / CI-Verified（以上述 SHA 为界）；Protocol-Verified = Open；Device-Verified = Not verified。
- 尚未完成的 M2 阻塞：v1.0.3 内置签名算法与其 entropy/timestamp 选择、真实加密 device_register 请求、线上激活/匿名 guest cookie 与 profile 补充字段、真实脱敏响应对照。不能把当前 adapter 当作端到端可用客户端。


## M2 端到端代码切片更新（2026-12-03，当前分支状态）

**当前开发 PR：** [#7](https://github.com/xiaobei206/beixiaoguo-core/pull/7)  
**最新代码/测试 SHA：** `304c5e5302cff955c5d6a64cdee2f3e9da6726cb`  
**精确 CI（该历史分支 SHA）：** [Actions run #70](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47098088220) — Go 1.26.11 / Go 1.27.4 均通过 `go mod verify`、`gofmt`、`vet`、`test`、`race`、`build`。该 PR 未合并；代码后来已由 `bc83bf1` 等主线提交迁入 main，当前状态以本文件顶部和后续记录为准。

### 当前已经实现的能力

- `SeriesProtocol` / `Client.GetSeriesDetail` 与 `V103CatalogProtocol`：短剧搜索、单作品详情和分集解析。
- `V103Signer`：对当前实现的搜索 GET 和单作品详情 POST 使用 v1.0.3 签名家族；保留请求 authority/path，进行时间戳候选选择，发送非空签名 headers。算法源自 `openhongguo` v1.0.3 的 `internal/protocol/sign`，上游测试向量随内置包保留。
- `V103DeviceProtocol`：匿名 `device_register` 初始注册；构造 `ss_app_log`、gzip、SHA-512、AES-CBC、tt-data envelope；解析身份与 EGDI。
- 真实源码已确认的 `app_alert_check` 激活 GET：`log5-applog-lf.fqnovel.com/service/2/app_alert_check/`。
- allowlist guest state：仅保留 `klink_egdi`、`ttreq`、`store-region`、`store-region-src`；目录搜索在有 `ttreq` 时带上匿名 guest Cookie。
- 匿名 heartbeat：复用 `device_register`，使用原有 device/install ID；6 小时更新间隔、30 分钟失败重试冷却；仅在服务器返回完全相同的身份对时接受新的 EGDI/Cookie，不轮换身份。
- 所有设备 HTTP 调用继续经过 Core 的请求预算、响应大小限制、取消/超时、redirect 禁止和资源清理边界。

### 证据状态

- **Implemented：** 上述请求构造、签名适配、解析、生命周期、guest state 与 heartbeat 代码。
- **Unit-Tested：** 本地 fixture / httptest 覆盖签名向量、请求字段、TTEncrypt envelope 解包、响应解析、注册→heartbeat→激活顺序、身份保持、guest Cookie 持久化与下游使用。
- **CI-Verified：** 仅对精确 SHA `304c5e5302cff955c5d6a64cdee2f3e9da6726cb` 有效；Actions run #70 的两套 Go、race 和 build 全绿。
- **Protocol-Verified：Open。** 目前没有以真实红果服务接受的请求/响应证明此完整链路；本地服务器不会被算作线上验证。目录结构 fixture 是合成样本，不是脱敏抓包。
- **Device-Verified：Not verified。** 尚未在真实手机/电视执行注册、搜索、详情和持续播放验收。

### M2 尚存门禁

真实线上注册、激活、搜索、详情、heartbeat 的请求/响应对照；真实 Cookie 及 EGDI 生命周期；异常业务码和真实服务端拒绝原因的验证；实际设备验收。M2 的代码切片显著推进，但在这些事实验证完成前，不把 M2 标为完整通过。

早期 HANDOFF 中“Core 尚无内置 signer / 注册 / 激活”的文字，是 SHA `616364f19cc2cb8d2ad07068b322334a891d31e7` 时点的历史状态；后续提交已实现这些能力，请以本节最新 SHA 为准。


## M2 最新修正：heartbeat 实现已进入源码并通过 CI（2026-12-03）

**当前精确代码/测试 SHA：** `86593b11eae29c4f72ce04bdd721ba9e14cf7c6b`  
**GitHub Actions：** [run #76](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47099641668) — Go 1.26.11 与 Go 1.27.4 两套 job 均成功，包含 go mod verify、gofmt、vet、test、race、build。  
**历史开发 PR：** [#7](https://github.com/xiaobei206/beixiaoguo-core/pull/7) 后来关闭未合并；本节代码随 `bc83bf1` 等提交已经迁入 main。此处 SHA/CI 是历史开发快照，不应覆盖当前分支状态。

前一轮 heartbeat mismatch 回归先于实现被提交；因此此前某一段交接文字把 heartbeat 描述为已实现是不准确的。**本节 SHA 才是包含完整 heartbeat 实现的版本**：
- `DeviceProfile` 持久化 `LastDeviceHeartbeatAt` 与 `LastDeviceHeartbeatAttemptAt`。
- 新增可选 `DeviceHeartbeatProtocol` 扩展；`V103DeviceProtocol.BuildHeartbeatRequest` 复用设备注册 endpoint 与 TTEncrypt envelope，但在 body 中放入已注册的原始 `device_id/install_id`。
- `Client.ensureActiveDevice` 在需要激活时调用 best-effort heartbeat：EGDI 缺失、从未成功 heartbeat 或距成功超过 6 小时则尝试；失败后 30 分钟冷却。请求失败不阻断后续激活。
- 只有 heartbeat 响应的 device/install ID 与原档案完全一致时才采纳新的 EGDI/Cookie 并更新成功时间。身份不匹配时保留原 ID 和所有原 guest state，只保存 attempt 时间。
- 回归测试覆盖成功路径的 register → heartbeat → activation 顺序及加密 body 中的原 ID；另覆盖 mismatch 不轮换身份、不采纳 EGDI/Cookie、30 分钟内不重复 heartbeat。

状态：Implemented / Unit-Tested / CI-Verified（精确 SHA 如上）。真实服务是否接受当前 heartbeat 与它返回的 cookie/EGDI 仍为 Protocol-Verified = Open；真实手机/电视操作仍为 Device-Verified = Not verified。

## 当前开发接力：v1.0.3 Playback adapter 与媒体密钥（2026-12-03）

本轮直接在 `main` 开发，无功能分支和 PR。新增一体化切片包括：
- `V103PlaybackProtocol` 的 single/multi V5、video_tab、Legacy 请求构造；V5 与 Legacy 分别使用 `V103Signer` 和独立 Argus/Ladon 预签名。
- 原始播放响应 parser，覆盖 video_model 字符串/对象、episode keyed response、array/map representations、dynamic DASH/audio、expiry、fallback_api 和 per-stream protection metadata。
- `internal/v103media` 提供 key_seed URL 解码与 Spade wrapped key 派生；`PlaybackSelection.DeriveContentKey` 显式返回当前选中流的派生 key，默认格式化脱敏。
- 新增 adapter、签名链、parser、URL 解码、Spade 固定向量和密钥格式化测试。测试全部是本地合成数据/公开固定向量，不是红果在线测试。

**当时验证状态（基础 adapter 切片提交前）：** 代码和测试准备进入 main；CI 结果尚未产生。后续源码、CI 证据与当前未完成项以本节后续记录和 HANDOFF 顶部状态为准。线上 API、Android/iOS/电视及真实媒体解密均 Not Verified。

**执行约束继续有效：** 直接在 main；一个可测试 slice 一次原子提交；提交后检查精确 SHA 的 CI；及时同步 ROADMAP/HANDOFF/TESTING；不要求用户在开发中间手工操作；不得用合成测试冒充真实服务或设备验收。
### v1.0.3 Playback adapter CI 结果（2026-12-03）

**当前精确代码 SHA：** `3bc093e326e47e05665a998112ea44b0159e2a5d`。
**GitHub Actions：** [Run #90](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47123073431)，run ID `47123073431`，结论 `success`。
**矩阵：** Go 1.26.11 与 Go 1.27.4 两个 job 均通过 `go mod verify`、`make fmt-check`、`make vet`、`make test-go`、`make test-race`、`make build`。

此前针对该切片的多轮 CI 先后发现并修正 gofmt 对齐、helper 命名冲突、与已有 route path 常量重复、遗留 signingBody 检查以及 dynamic_video_list 的 RawMessage 类型定义；**以本节精确 SHA/Run #90 为通过依据**。这不是线上请求证据，也不是 Android、iOS、电视或 CENC 播放验收。

下一切片重点：Playback `ResolvePlayback` 的 v1.0.3 adapter 集成级端到端 fixture；补全 fallback_api 真实 wire schema 的边界梳理，完善 HLS/DASH 表示、过期/错误业务码分类、受保护与明文混合流验证，再继续 M3 余下工作。
## 当前会话协议复核与原子修复（2026-12-03）

本轮从 `main` HEAD `762ec12722ae35aa854c62ddf6ca4405501c86e4` 接手，并在 `main` 直接提交，没有将旧的未合并 M2 分支混入主线。

### 已修复

- **single/multi 主机选择：** `apiOrigins()` 的 `[B, A]` 顺序只服务 `video_tab` 的备用查询。常规 single/multi V5 改为使用列表最后一项，即配置主机 A；`video_tab` 仍为 B → A。回归断言覆盖 single/multi 指向 A、video_tab 第一次 B、第二次 A。
- **V5 rom_version：** 对照 `openhongguo v1.0.3` 的 `sdk/model/device.go` 和 `internal/protocol/playback_v5.go`，确认显式 ROMVersion 优先，否则从 Build 派生 `+release-keys`，且已有后缀不重复。Core 的 DeviceDescriptor 已增加可选 ROMVersion；公共 V5 query builder 将 rom_version 放到 iid 前，覆盖 single/multi/video_tab。
- **不伪造设备默认值：** Core 不自动探测 ROM，也不写死特定厂商值。设备若使用非 release-keys 格式，应由调用方提供真实 ROMVersion。可选 JSON 字段不改变 schema v1，旧档案无字段时继续解码。

源码提交 `e54b3c0cfe5be3d490c8aa77b921e747b5d88e79`；格式修正 `da341dbb67687af85fc2c8894dcace5bea2b1003`。
- Actions Run #93 对 e54b3c0 的结果为 failure，失败点仅是 gofmt，没有运行 vet/test/race/build；按实际日志修正后，Run [#94](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47129205221) 对精确 SHA da341db 重新验证，Go 1.26.11 / 1.27.4 两套 job 的 verify、gofmt、vet、test、race、build 全部成功。
- 这些测试只证明 Core 请求构造与固定 v1.0.3 源码契约相符；真实服务是否接受当前设备/签名、实际播放与媒体解密仍是 Not verified。

### 下一步优先级

1. 核实 Run #94 的两个 Go job 完整结果，再处理任何实际失败。
2. 继续按 ROADMAP 完成 M3 余下的协议/parser/fallback 和安全边界代码测试；不要将合成 fixture 宣称为线上抓包。
3. 推进 M2 尚缺的真实注册/激活/目录证据、M3 实际服务/媒体验证准备与 M4 gomobile façade/AAR/XCFramework 可构建性；将不可在云端完成的实机事项列为最终人工验收，不虚报通过。

## M3 fallback 解析失败恢复修复（2026-12-03）

源码复核 `openhongguo v1.0.3` 的 `internal/protocol/playback_fallback.go` 后确认，旧 SDK 会先独立提取 `fallback_api`，再尝试解析主播放模型。因此即使主 `video_model` 不可用，只要 envelope/entry 可读且包含备用地址，仍能进入 fallback。

Core 之前只在主模型字段、时长、过期时间和 streams 全部解析成功后才把 `FallbackAPI` 放入 candidate；parser 在主模型错误时返回零值 candidate，导致 `ResolvePlayback` 无法调用本已有的 fallback 编排。现已修正：先从 entry 提取备用地址构造 partial candidate，主模型后续任何字段/representation 校验失败时均返回该 partial candidate + error；成功解码模型后再补充 nested `video_model.fallback_api`。

### 提交与 CI

- 实现提交：`33da77f47aae8612c28496d46c123bcae7ce8880`。
- 初始手写 nested JSON 测试样本在 Actions Run #95 中失败（JSON fixture 转义错误，不是实现回归）；改为 `json.Marshal` 构造样本：`dcc42c66720083836d4ee4b982cb5ba87a97ded5`。
- Run #96 曾因两处 map 对齐不符合 gofmt 而失败；格式提交 `7a5bde9ca3d0088036ccba41b5740c9839bd0ea3` 后，Actions [Run #97](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47130387343) 精确 SHA 双版本全项通过。
- 追加完整调用链测试 `TestV103PlaybackClientUsesFallbackAPIAfterPrimaryModelParseFailure`：真实 Core V103 signer + adapter + bounded Transport，本地响应模拟首个 single V5 返回无可用视频列表但带 fallback_api，验证 fallback GET 保留原签名 query、添加第一组 codec selector、解析备用 streams，并精确断言 activation → primary V5 host A → fallback host 的请求顺序。实现/测试提交 `c6f05665adc438399ad566cde6ee183f47ccc994`。
- Run #98 只因新测试函数前多余空行导致 gofmt 失败；格式提交 `533c2699d02e5a789d9256bafa60b02218a2ba4e` 后，Actions [Run #99](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47131319132) Go 1.26.11 / 1.27.4 均通过 go mod verify、gofmt、vet、test、race、build。

### 当前 M3 证据与边界

- 现在代码已验证主模型解析失败时的备用 API 保留与 Core 级 fallback 请求完整链路，但响应仍是本地构造数据，非线上抓包；服务端签名接受、真实 fallback response schema、媒体下载/解密/播放均未实测。
- M3 仍需独立 targeted re-review，并核对原始上游样本与流字段（尤其动态 DASH/audio、状态码及设备 codec 选择）；完整 M2 真实设备、线上注册/激活/目录门禁仍未关闭。
- 期间保留早期 CI 失败记录：Run #95 nested JSON fixture 构造失败；Run #96 gofmt 失败；Run #98 gofmt 多余空行失败。它们已分别由后续提交修正，不能当成最终 SHA 的失败结果，也不应从历史中删除。

### 当前接力顺序（此处记录已被下方 M4 进度更新）

1. 这份历史记录写入时 M4 尚未启动；后续不要照搬此处旧顺序，先看文末“2026-12-04 M4 当前进度”。
2. M2/M3 真实服务、原始脱敏响应、设备及低端设备性能门禁仍然开放；fixture CI 不能关闭这些门禁。
3. 用户计划在 Core 开发阶段结束后统一进行最终人工测试；开发过程继续依靠可复现的自动化检查和 GitHub Actions 证据，不提前宣称线上/实机通过。

## M3 Codec 兼容与 ByteVC2/VVC fallback（2026-12-03）

对照固定 `openhongguo v1.0.3` `internal/protocol/parse.go`：旧 parser 会将 `bytevc2`/`bvc2`/`vvc`/`h266` 归为不兼容流；同一响应中存在 H.264/HEVC/ByteVC1 等其它流时只过滤这类表示，若仅剩 ByteVC2/VVC 则返回 no-compatible-stream，让既有 fallback/route budget 处理。ByteVC1 和 HEVC 不会被误删。

- Core 已在 `V103PlaybackProtocol` parser 层实现同一策略：混合流过滤 ByteVC2/VVC；unsupported-only 返回 `PlaybackFailureNoCompatibleStream`，并保留 entry `fallback_api`。
- 实现提交 `659417ff81ec2e608901ede30e5c2ae152e36426`；混合/unsupported-only 回归测试由 Actions [Run #100](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47132450378) 对 Go 1.26.11 / 1.27.4 双版本全项通过。
- 端到端测试提交 `099099882190ac7d4934ab80a664822d4bede87e` 将主 V5 fixture 改为 ByteVC2-only，fallback fixture 返回 H.264；验证诊断明确记录 `no_compatible_stream`、请求 fallback、最终选择 H.264。Actions [Run #101](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47132740388) 双版本 verify/gofmt/vet/test/race/build 全部通过。
- 这证明 Core 按 v1.0.3 契约过滤不兼容流并走本地 fallback；不等于用户的真实电视/播放器已经验证，仍需最终实机播放、视频解码与持续播放验收。

## 当前继续开发顺序

1. 继续核对 V103 parser 的 DASH/audio、protected/clear mixed stream、expire 和 service error 语义，不猜测缺省。
2. M3 源码完成后安排独立 targeted review，保存未修复/待线上验证项。
3. 启动 M4 `bindings/mobile` façade 与 gomobile bind 验证；根包原生 API 不直接作为移动绑定 API。
## 2026-12-04 M4 当前进度与后续接力

### 当前主线切片

- `91f9042` / `72a826a`：移动 façade 不再提供 `DeriveSelectedContentKey` 或相应的原始密钥 JSON 出口；播放结果只给常规媒体元数据、protected flags 和诊断。移动 API 签名回归测试 `TestMobileFacadeDoesNotExportProtectedContentKeys` 防止无意恢复此出口。
- `eccf274`：把 gomobile 绑定所需的 `golang.org/x/mod`、`x/sync`、`x/tools` 间接依赖明确写入 `go.mod`。
- `418de6d`：将绑定依赖图准备集中到 `make install-gomobile`；固定工具版本的 `go get -tool`、`go mod download`、`go mod verify`、`go list golang.org/x/mobile/bind` 先于工具安装执行。
- `271e49f`：增加 `DeviceProfile.Validate()`，让 mobile `NewClient` 在恢复档案时做完整 profile 校验；新增缺失注册 ID 配对、缺少 CreatedAt、非法 guest state 三项回归测试。不得只验证 JSON 结构或 DeviceDescriptor 而延迟发现 profile 内部不变量损坏。
- `ba3a3cd`：移动构建 CI 增加构建 provenance 与 SHA-256 manifest；Android 和 iOS artifacts 将包含 `BUILD-INFO.txt` 与 `SHA256SUMS`，用于记录 core commit、workflow run、Go/gomobile 版本和目标平台。

### CI 证据与当前阻塞

- Go Core [run #129](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47151729052) 对精确源代码 SHA `271e49fce32b0ece1a65cf17811616addce55f93` 的 Go 1.26.x / Go 1.27.x 全部通过。
- 首次移动绑定成功基线是 SHA `72a826a027c3973ae08a19835fc05acb0ebfbd1d` 的 [Mobile bindings run #6](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47150274359)：Android AAR 和 iOS XCFramework 两个 job 均成功。Artifacts 为 [Android AAR](https://api.github.com/repos/xiaobei206/beixiaoguo-core/actions/artifacts/15746319771/zip) 与 [iOS XCFramework](https://api.github.com/repos/xiaobei206/beixiaoguo-core/actions/artifacts/15748529978/zip)，但这些旧产物不包含后续 source/profile validation 和新 provenance manifest，不能用于替代最新 SHA 的构建。
- SHA `bfbd62e` 的 Mobile bindings run #10 明确失败，因为干净 checkout 中 `go list golang.org/x/mobile/bind` 缺少 `go.sum` 校验项。已将必要前置收敛进 Makefile，不再只依赖 workflow 里临时执行的步骤；这是失败后的修复方向，不应在更新 CI 结论前提前标记通过。
- **历史状态，现已被 run #17 覆盖：** SHA `ba3a3cd` 的 Mobile bindings run #14 当时等待 iOS job，随后因持续提交被取消；不要把此早期 pending/cancelled 状态当作当前门禁结果。最终成功证据见本文新增的“最新 M4 完成记录”。
- 近期 Go CI 的 Run #121/#120 等格式失败发生在更早的中间 SHA；最新已通过的完整 Go 源代码证据为 Run #129。历史失败记录应保留，不与最新通过结果混淆。

### 下一步执行顺序

1. 先确认 Mobile run #23 attempt 2 的 iOS job `144492824528` 完成；若成功，下载 XCFramework 并核验 `BUILD-INFO.txt`、`GO-SUMS.txt`、`SHA256SUMS` 与当前 SHA `d0aa794`。若失败，按日志最小修复并重跑。
2. 最新 Go CI #139 已通过；动态 DASH/audio fixture、新增 32 条音轨限制和最终 Playback 音轨保留测试已在 `d0aa794` 通过 Go 双版本。继续增加能证明真实边界的 parser/options/profile lifecycle 回归，避免为测试而堆用例。
3. 准备独立 M4 targeted review 材料（精确 SHA、API 导出、构建记录、未验收事项），不得由主开发者自行签署 reviewer PASS。
4. M2/M3 的真实上游授权/响应 schema、Protocol-Verified / Device-Verified、低端 Android 性能和持续播放仍是最终人工验收门禁。用户计划最后统一人工测试；开发阶段不向用户反复要求中间验收。
5. M5 Android UI 位于另一个仓库，本轮不要擅自修改消费端。M6 不发布正式版本，直到许可证确认、独立审核与必要的验收门禁关闭。

## 最新 M4 完成记录（2026-12-04）

### 当前验证基线

- 当前源码/测试 SHA：`b4b9d4907ff60a671a2a4f39120f232b61ffb6f0`。
- Go CI [run #133](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47153810325)：Go 1.26.x / 1.27.x 两个矩阵全绿，包含 `go mod verify`、gofmt、vet、tests、race 与 build。
- Mobile bindings CI [run #17](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47153810356)：Android AAR 和 iOS XCFramework 两个 job 全部 success。
- Artifacts：[Android AAR #15750226710](https://api.github.com/repos/xiaobei206/beixiaoguo-core/actions/artifacts/15750226710/zip)，[iOS XCFramework #15749369850](https://api.github.com/repos/xiaobei206/beixiaoguo-core/actions/artifacts/15749369850/zip)。
- 两个平台的构建清单都指向 `core_commit=b4b9d4907ff60a671a2a4f39120f232b61ffb6f0` 与 `workflow_run_id=47153810356`。下载后复验 SHA-256 全通过，`GO-SUMS.txt` 与已提交 `go.sum` 字节一致。
- Android `classes.jar` 的 `javap -public` 和 iOS `Mobile.objc.h` 均已检查。只发现契约内的 JSON/string/basic numeric facade 与生命周期方法；无 `DeriveSelectedContentKey`、`DeriveContentKey`、`SelectedContentKey` 或 `KeyMaterial` 公共导出。
- 新增 `TestOperationTimeoutStopsAnInFlightMobileOperation`，在本地 HTTP server 一直等待请求取消的情况下验证移动客户端超时返回 `timeout` 而非 `canceled`；它包含在上述 run #133 中。

### M4 实际状态

- **CI build/package gate：PASS（SHA b4b9d49）**
- **构建产物可追溯/校验：PASS（SHA b4b9d49 / run #17）**
- **实际 App integration：Not verified**
- **Android/iOS 实机生命周期、网络和播放器：Not verified**
- **独立 M4 targeted review：Open**
- **M2/M3 真实服务、媒体解码/授权 DRM、低端 Android 资源与持续播放：Open / Not verified**

之前依赖临时 `go get -tool` 的方案已去除；当前 `go.mod` 固定工具与间接依赖、`go.sum` 纳入主线，`make install-gomobile` 从干净 checkout 执行下载/校验/包图检查后安装固定工具。run #17 成功说明这条配置在两类 runner 上可用。

### 后续接手必须遵守

1. 只把 run #133 和 run #17 的结论应用于精确 SHA `b4b9d49`。后续任何源代码/Makefile/workflow 修改都需要对应新的 CI 证据。
2. 同步更新 `docs/ROADMAP.md`、`docs/TESTING.md`、`docs/MOBILE_BINDINGS.md` 与本 HANDOFF；历史失败如实保留，不把 pending/cancelled 的 runs 写成成功或失败的产品测试。
3. 当前可继续 Core 层的单测和 fixture 增量。最终实机测试交给用户，但这不授权把未验证功能描述为已通过。
## 2026-12-04 最新 M3/M4 增量进度

- 源码提交 `84f6d9f` 增加 `v103PlaybackMaxRepresentations`，统一约束视频表示最多 32 条，并将 `dynamic_audio_list` 最多 32 条校验加入 parser；超过上限以明确错误 fail closed。其后 `fd5e7e3` 修正 gofmt。
- 测试提交 `d0aa794` 强化 `TestV103PlaybackAdapterParsesDynamicDASHVideoAndAudio`：不仅检查 adapter 解析出的 `AudioURL` 和 DASH stream，还调用 `buildPlayback`，确认最终 `Playback.AudioURL` 与 stream 元数据没有丢失。
- 精确 SHA `d0aa79490a940cd95f6b29212a90bc33c7250a6c` 的 Go CI [run #139](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47156742725) 两个版本全部通过。
- Mobile bindings [run #23](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47156742669)：Android success，artifact #15752066238 下载后 checksum 全通过；iOS attempt 1 cancelled，重跑 attempt 2 的 job ID `144492824528` 处于 queued。该取消不是源代码编译错误，但当前 SHA 的 iOS 构建还不能记为通过。
- Android AAR provenance：`core_commit=d0aa79490a940cd95f6b29212a90bc33c7250a6c`、`workflow_run_id=47156742669`、Go 1.27.4、gomobile 固定版本、ARMv7/ARM64、API 21；`SHA256SUMS` 三项全 OK。
- 下一步：完成 attempt 2 iOS 构建并下载复验；然后继续 Core 层 fixture/解析边界与独立 M4 review 准备。真实上游、DRM 解密和物理设备持续播放仍未验证。

## 2026-12-04 handoff — catalog expansion

### Exact source checkpoint

- Branch: `main`
- Commit: `dfec7ff11d29202cdba32b60d6fdd8166a2f5563`
- Go CI: [47184536217](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47184536217) — PASS, exact same SHA.
- Mobile bindings CI: [47184536037](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47184536037) — PASS, exact same SHA.

### Implemented since the earlier handoff

1. Search suggestions and search-box cues on the v1.0.3 protocol, including bounded parsers and Core-owned signed GET execution.
2. Search landing hot-search page, including Lynx cell decoding, guess rows, work ranking boards and topic boards.
3. Short-drama rankings, including selector metadata, work/actor row decoding, rank movement, first/next page request differences, session/filter IDs, de-duplication and Core-owned `sr1.` cursor.
4. Mobile bindings for each new surface; Android AAR and iOS XCFramework generation/archive checks pass.

### Test evidence and limits

The Go CI matrix passed formatting, vet, unit tests, race tests and package builds on Go 1.26/1.27. The mobile workflow passed Android and iOS binding/archive jobs. New protocol tests use synthetic local fixtures. No live upstream request, physical device playback, or consuming-app integration was performed in this checkpoint.

### Next work

- Continue M2 protocol coverage by selecting the next endpoint from the roadmap only after checking that it is relevant to short-drama catalog behaviour and that its request/response contract is sufficiently grounded.
- Add parser and request fixtures before marking each endpoint done.
- Keep M4 façade and generated binding tests in sync with each public API addition.
- Keep M5 consumer UI/application integration separate; do not modify a consumer repository as part of this Core task.
- Keep the outstanding API-origin ordering review and the V5 `rom_version` source-value question visible until resolved with concrete source evidence.
- User's final manual validation remains outstanding by design.


## 2026-12-04 handoff — sign_v3 generic catalog/detail migration

### Exact source checkpoint

- Branch: `main`
- Source/test SHA: `7d214ffba6985b33f39041a9a9dbaaa4557e1cb4`
- Commit: `fix: share sign_v3 Gorgon and Helios nonce`
- Go CI [run #47191051962](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47191051962): **success** on both Go 1.26.x and Go 1.27.x; go mod verify, gofmt, vet, unit tests, race tests and package builds passed.
- Mobile bindings CI [run #47191051491](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47191051491): Android AAR job **success**, artifact #15768442236. iOS XCFramework job #144556562364 was still **queued** at this handoff; do not mark the exact SHA's two-platform workflow complete until iOS succeeds and its artifact is verified.

### Code changes in this slice

- Added `internal/v103sign.SignRequestV3`, which accepts the actual absolute HTTPS request origin/path and returns an error rather than silently hiding signing failures.
- Changed generic v1.0.3 catalog GET and series-detail POST requests in `V103Signer` to use this sign_v3 profile. The independent playback V5 signing path remains separate.
- Holds `ts` fixed while testing up to 128 millisecond `_rticket` candidates; accepts only branch 0.
- Emits full locally generated Argus/Ladon envelopes with odd nonces; Gorgon flags are zero. Gorgon and Helios share the same random field, covered by a decoded-envelope test.
- The actual request URL keeps the original HTTPS host/path. The upstream Medusa implementation accepts the absolute URL but hashes only its query and body; origin/path are not part of that Medusa digest. A previous test assumption that host changes must change Medusa was incorrect and was corrected after inspecting upstream source.
- Added deterministic sign_v3 tests for branch/ticket selection, full Argus/Ladon envelope structure, exact POST body, query/body-only Medusa behaviour, invalid URL/timestamp rejection and Gorgon/Helios random sharing. Core integration tests assert full Argus/Ladon envelopes for catalog GET and detail POST.

### Upstream evidence and licensing boundary

- Reference release: [lvguo-core core-v1.1.10](https://github.com/Amor5207/lvguo-core/releases/tag/core-v1.1.10), published 2026-12-03.
- Relevant source commit: [870e8f7bd479dec711bc9fe689fc00b3e03398af](https://github.com/Amor5207/lvguo-core/commit/870e8f7bd479dec711bc9fe689fc00b3e03398af).
- Focused analysis: [sign_v3 compatibility report](compatibility/2026-12-04-sign-v3-true-headers.md).
- Upstream is GPL-3.0. This slice used it for behavioural research only; no GPL source was copied or added as a dependency. The local implementation reuses the pre-existing Core v1.0.3 / locally implemented signing primitives.
- This is source-informed compatibility, not proof of live upstream acceptance. Protocol-Verified / Device-Verified remain Open.

### Intermediate CI results (preserve these failures)

- Run #47190296951 on `2f82c28`: Go CI failed `gofmt` on the new sign_v3 test file; test, race and build stages were not reached.
- Run #47190415965 on `47576c8`: the same formatting issue remained; fixed by `16da3f7`.
- Run #47190512007 on `16da3f7` and #47190661120 on `9a86c32`: formatting/vet passed, but the Medusa origin-change test failed. Upstream source inspection confirmed Medusa hashes query/body only, not origin; the assertion/comments were corrected in `484923a`.
- Latest `7d214ff` is the first SHA in this sequence with a successful full Go CI matrix. Earlier failures remain historical evidence and are not reclassified as successful.

### Immediate next work

1. Verify the iOS XCFramework job/artifact for run #47191051491.
2. Complete a fresh code review of generic sign_v3 implementation against the upstream algorithm and local Core signing contracts; this developer session is not an independent review.
3. Continue only evidence-backed M2 catalog parity work; preserve fake/local fixtures and do not call live upstream services.
4. Keep M3/M4 independent reviews, M5 consumer app integration and final physical-device tests open.
5. Continue M6 preparation, but do not create a stable tag until root LICENSE, dependency licensing, API freeze, independent reviews, consumer app and manual device gates are closed.


## 本轮文档原子提交链（2026-12-04）

- `e313325bd942b4485f83e2077ac1a0e62164f895` — 更新本交接，记录代码 SHA `1cbe5c91ecbf091ee385a3d6c3755605701eb6b9` 与精确 CI 结果。
- `b1d9f5479d49aec2be6c7a0c22dec75a3ea9b163` — 同步路线图当前代码/CI checkpoint 与后续任务。
- `13a30017af9483efcec2feee0694e94bb5efa621` — 更新 README 当前验证状态。
- `13bb06430ff5b882c70a199b6a86c6592de10e46` — 补充系列附属元数据兼容档案和测试证据。
- 上述均为 GitHub main 上已创建的 docs commit；本段更新后的 HANDOFF commit 将成为本轮最后一个文档提交。文档变更不改变代码验证 SHA。


---

# 当前交接（2026-12-04 18:10 +0800，本轮重新核验 main 与 series/MiniReel 工作边界）

## 接手核验

- 已重新读取并遵守 `docs/GPT_HANDOFF_PROMPT.md`、`AGENTS.md`、`README.md`、`docs/PROJECT_CHARTER.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md`，并检查 Dynamic migration、OpenHongguo/lvguo absorption status、MiniReel identity audit。维护者本轮明确要求持续开发，覆盖历史暂停标记；OpenHongguo 继续只读，lvguo-core 仅行为参考且不复制 GPL-3.0 源码。
- GitHub main 最新提交经 commit search 核实为 `d1528ff02928e32a27a1b8555cff7ad5621ad19e`（docs-only，`docs: record handoff commit SHA`）。最近的代码/测试 checkpoint 为 `daf2f8d0765db112e0705142f957633291dd1f60`；其前序功能提交 `1cbe5c91ecbf091ee385a3d6c3755605701eb6b9` 已将字幕、right-text、secondary_infos、platform、age gate 和公开计数映射到单条/批量 series detail，共用 parser。
- 精确代码 SHA `daf2f8d0765db112e0705142f957633291dd1f60` 的 Go CI run [#47311472274](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47311472274) 与 Mobile bindings CI run [#47311472282](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47311472282) 均为 completed/success。Go CI 双版本 job 成功；Mobile workflow Android AAR、iOS XCFramework、artifact re-verification 均成功（以 Actions run 的实际结论为准）。测试证据只绑定该精确代码 SHA，不把 docs-only main HEAD 冒充代码测试 SHA。
- 本轮使用 GitHub connector 远程读取/写入，没有本地 checkout/toolchain；未执行本地 go test、race、vet 或 gomobile bind。没有真实 upstream、授权媒体、DRM 解密或 Android/iOS/TV 实机验证。

## 本轮审查结论与提交

- 复核了最近的 series secondary metadata 代码差异：未知 `secondary_infos.data_type` 作为原始 Kind 保留；subtitle、right-text、secondary row、schema、计数器、platform/age gate 均有显式边界；单条与批量详情复用 parser。最近的额外回归覆盖 subtitle/right-text 512 bytes 接受、513 bytes 拒绝。没有从 synthetic fixtures 推导线上 schema 已稳定。
- MiniReel 身份仍未实现：现有播放预检使用 catalog `DeviceProfile`，没有独立 playback identity provider/cache；Passport TT/Gorgon wire contract 与确定性向量仍不足。不能把 catalog profile 伪装成 MiniReel identity，也不能因空响应或 `110001` 盲目轮换。
- 本轮未发现有充分协议证据可安全接入 Passport registration/signing 的代码切片；没有提交未经证实的运行时代码。本轮交接文档提交为本 commit，未改运行时代码、公共 API、依赖、LICENSE、Release/tag。

## 下一轮最高优先级（必须继续可自动化开发）

1. 先从 Core 自身源码审计 Client 初始化/关闭、`withOperationBudget`、in-flight semaphore、playback preflight 与 `ResolvePlayback` 调用链，建立一份具体调用图；在明确所有网络 exchange 如何消耗同一个 operation budget 前，不接入身份网络请求。
2. 在此基础上实现最小私有 playback identity provider/cache（默认行为保持现有 V103/catalog profile 路径不变），用 fake provider/clock/transport 覆盖 catalog `ProfileStore` 字节隔离、TTL、generation-aware single-flight、并发等待者取消、刷新失败回滚与关闭行为；所有测试必须证明无 budget bypass、无额外无界 goroutine。
3. 单独审查 series secondary metadata 的 Mobile JSON 序列化与 additive API baseline guard；确认未知 Kind、空数组、omitempty 与零值在 Go/Mobile JSON 两侧语义稳定。若现有 façade 自动序列化已足够，则用测试证明而非增加重复 API。
4. Passport wire contract、route-local empty-200/`110001` 精确刷新条件缺少证据时保持 PENDING；401/403、429、5xx、cancel、timeout、malformed response 不得触发身份轮换。
5. M2/M3/M4 独立 review、根 LICENSE/依赖再分发法律确认、M5 App 集成、真实 upstream/授权媒体、Android/iOS/TV 实机与低端设备性能验收仍为 PENDING；不得创建 stable tag/Release。


---

# 当前交接（2026-12-04 18:12 +0800，重新核验 main / CI 并完成 M2 字段审计）

## 当前事实

- 本轮接手时远程 `main` HEAD：`00cf584f67af7b78e65698c924026430f218b301`（`docs: refresh Core handoff after series audit`）。本轮文档更新后，ROADMAP 提交为 `62bbad45e59bdb2b3ce421e04cfb05b7430bd71c`，当前 main 最新 HEAD 将由本次 HANDOFF 校准提交推进；这两项均为 docs-only，最近代码祖先仍为 `daf2f8d0765db112e0705142f957633291dd1f60`。
- 已重新读取 `docs/GPT_HANDOFF_PROMPT.md`、`AGENTS.md`、`README.md`、`docs/PROJECT_CHARTER.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md`，并核对 M3 MiniReel identity audit、Dynamic migration、OpenHongguo/lvguo absorption status。历史暂停文字由维护者本轮恢复开发的明确指令覆盖；OpenHongguo 仍只读。
- 精确代码 SHA `daf2f8d0765db112e0705142f957633291dd1f60`：Go CI run [47311472274](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47311472274) completed/success，Go 1.27.x、Go 1.26.x 两个 job 均 success；Mobile bindings CI run [47311472282](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47311472282) completed/success，Android AAR (armv7 + arm64)、iOS XCFramework (device + simulator)、上传产物复验三个 job 均 success。结果只绑定该代码 SHA，不把 docs-only main HEAD 当成代码 CI SHA。
- 本轮复核 `catalog_v103.go`：series 附属字段已映射 subtitles、episode right-text、secondary_infos、hot/play/follow/digg counters、video_platform、age_gate，以及相关 novel metadata。字幕/right-text 512-byte 边界测试存在；secondary_infos 的 kind/content/schema 限额与控制字符校验已在 parser 实现。没有发现足够证据支持修改运行时行为；避免为制造提交而添加重复测试。
- M3 审计确认 `ResolvePlayback` 仍通过 `ensureActiveDevice` 取得 catalog `DeviceProfile`，`V103PlaybackProtocol` 仍以该 profile 构造播放 query/header。Core 尚无独立 MiniReel playback identity provider/cache。Passport TT/Gorgon 的 clean-room 确定性协议向量仍缺失；本轮不臆造 wire format、不将随机身份注入现有 V103 builder、不复制 GPL-3.0 lvguo 源码。
- 当前执行环境通过 GitHub connector 远程读写，没有本地 checkout/toolchain。本轮未执行本地 `go test`、`go test -race`、`go vet` 或 mobile bind；未执行线上服务、授权媒体、DRM 解密或设备实测。

## 本轮交付

- 本轮完成 main/CI 核验、M2 series 附属字段 parser 边界审查及 M3 身份生命周期/请求预算边界复核。没有确认到安全且可独立落地的运行时代码修复，因此不提交未接入的 identity/cache 占位代码；本轮仅提交交接与路线状态校准。
- 本轮文档原子提交：HANDOFF `0f2408d70b6829aa954bd16d93897af5493d3eac`、ROADMAP `62bbad45e59bdb2b3ce421e04cfb05b7430bd71c`、HANDOFF 提交链校准 `48c189df6439bffbacf37f03be4ce4409f540d7f`。均为 docs-only，不改变代码验证基线 `daf2f8d0765db112e0705142f957633291dd1f60`。
- 未创建 Release/tag，未修改依赖、公共 API 或许可证。

## 下一轮最高优先级（必须继续自动化开发）

1. M3：基于当前 Core 的 `withOperationBudget`、`requestSlots`、`doWithPolicy` 与 playback preflight 实际调用链，设计并实现能在同一 operation budget 内执行的私有 playback identity provider；先落可测试的 provider/state 接口，再接 fake registration transport。测试必须证明 catalog `ProfileStore` 字节不变、TTL、generation-aware single-flight、取消/失败回滚、请求计数与并发槽位统一受限；禁止嵌套 operation budget 或绕过 Client I/O。
2. 在 identity provider 接入后，补 route-local empty-200 / `110001` 精确错误矩阵和单次 refresh/retry；401/403、429、5xx、cancel、timeout、malformed response、普通业务错误不得触发身份轮换。Passport 协议缺少可审计向量时，协议 adapter 保持 PENDING。
3. M2：继续对系列附属字段做 Mobile JSON parity / 类型错配审计，重点核对实际 gomobile façade 输出与 API snapshots；只修复可证明的丢字段、类型错误或边界缺陷，不重复已完成的字段实现。
4. M2/M3/M4 独立审核、根 LICENSE 与依赖再分发确认、M5 集成、真实 upstream/授权媒体与 Android/iOS/TV 实机验收仍为 PENDING。不得创建 stable tag/Release。


---

# 当前交接（2026-12-04 18:18 +0800，补齐 series Mobile JSON parity 回归）

## 本轮核验与代码提交

- 按 docs/GPT_HANDOFF_PROMPT.md 恢复持续开发；本轮同时复核 AGENTS.md、README.md、docs/PROJECT_CHARTER.md、docs/HANDOFF.md、docs/ROADMAP.md 与 docs/MOBILE_BINDINGS.md。main 由 GitHub branch API 核实。
- 本轮代码提交：059a53dd5997094d42dbe4a1a3460d7c75bbd044（test: verify mobile series metadata JSON parity）。
- 新增 bindings/mobile/series_secondary_metadata_test.go：经真实 mobile façade 的 GetSeriesDetail 调用和本地 fake HTTP server，检查字幕空白规范化、episode right-text、secondary_infos（包含未知未来 Kind 与 schema）、platform、age gate、heat/play/follow/digg 计数是否完整进入 Mobile JSON；同时检查 populated 字段的 JSON key 与 profile envelope。测试仅为本地合成 fixture，不代表真实上游 schema/线上服务验证。
- 本轮没有修改运行时代码、公共 API、依赖、LICENSE、其他仓库或 Release/tag。

## CI 与验证状态（严格绑定 SHA）

- Go CI run 47314598373，Mobile bindings CI run 47314598256，均对应精确 SHA 059a53dd5997094d42dbe4a1a3460d7c75bbd044。最后一次查询时两条 workflow 均为 in_progress，Go 1.26.x/1.27.x 与 Android AAR/iOS XCFramework jobs 尚未全部完成；不得记为通过。下一轮首先复查这两个 run 的最终结论和每个 job。
- 最近已完成的代码验证基线仍为 daf2f8d0765db112e0705142f957633291dd1f60：Go CI 47311472274 和 Mobile bindings CI 47311472282 均 completed/success。此结果不覆盖本轮新增测试 SHA。
- 当前执行环境仅使用 GitHub 远程读写；未执行本地 go test、go test -race、go vet、gofmt 或 gomobile bind。真实上游、授权媒体/DRM 与 Android/iOS/TV 实机均未验证。

## M3 请求预算审计与下一步

- 已沿源码确认 ResolvePlayback 通过 withPlaybackRequestBudget 建立播放级预算，并将同一 budgeted context 传入 ensureActiveDevice、route、fallback；withOperationBudgetLimit 会复用 context 中已有的 requestBudget，不会嵌套创建第二个预算。
- doWithPolicy 是统一网络出口：每次 exchange 调用 budget.consume()，再尝试获取有界 requestSlots；请求 context 继续携带同一 budget。未来 identity registration/activation/refresh 若接入，必须接收当前播放 context 并通过该 Client 网络出口执行，不得另建 Transport、另建预算或后台 goroutine。
- 当前仍无独立 MiniReel playback identity provider/cache；catalog DeviceProfile 与 ProfileStore 不能被复用或覆盖为 MiniReel 身份。Passport registration/signing 确定性契约仍缺证据，不实现猜测的 wire format；empty-200/110001 轮换也必须等 identity lifecycle 与错误矩阵测试具备后才考虑。
- 下一轮最高优先级：先核实本轮两条 CI；若通过，继续为 M3 设计最小私有、可注入 playback identity state/provider，先完成纯状态/并发测试（TTL、generation-aware single-flight、等待者取消、刷新失败回滚、Close 行为及 catalog ProfileStore 字节隔离），再证明所有网络交换均使用统一 budget/context/slots 后才接入 fake registration transport。不得复制 GPL-3.0 lvguo 源码。
- M2/M3/M4 独立审核、根 LICENSE/依赖再分发确认、M5 集成、真实 upstream/授权媒体与实机验收继续保持 PENDING；不得创建 stable tag/Release。


### 本轮 CI 进度补记（2026-12-04 18:19 +0800）

- Go CI run 47314598373 对应代码 SHA 059a53dd5997094d42dbe4a1a3460d7c75bbd044，现已 completed/success；Go 1.26.x 与 Go 1.27.x 两个 job 均 success。
- Mobile bindings CI run 47314598256 对应同一精确代码 SHA，最近查询仍为 in_progress；Android AAR 与 iOS XCFramework 两个 job 均运行中，尚无最终结论。必须在下一轮复查；不可把 Go CI 成功等同于移动绑定成功。
- HANDOFF 本轮文档提交链：代码测试提交 059a53dd5997094d42dbe4a1a3460d7c75bbd044；首个交接提交 3122dcf969b0c75696a5f8ae18177783ca4943f6；本补记提交 SHA 由 GitHub 返回值为准。最新 main 还需在提交后再次核实。


---

# 当前交接（2026-12-04 18:22 +0800，M3 独立播放身份缓存状态层）

## 本轮核验与上轮 CI 复查

- 已重新读取并遵守 `docs/GPT_HANDOFF_PROMPT.md`、`AGENTS.md`、`README.md`、`docs/PROJECT_CHARTER.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md` 与 `docs/MOBILE_BINDINGS.md`；同时复核 MiniReel identity audit。OpenHongguo 仍只读，lvguo-core 仍仅作行为参考，不复制 GPL-3.0 源码。
- main 接手时最新代码/测试提交为 `059a53dd5997094d42dbe4a1a3460d7c75bbd044`，新增 Mobile façade series metadata JSON parity 回归。此前等待的 CI 已复查完成：Go CI run [47314598373](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47314598373) completed/success，Go 1.26.x 与 1.27.x 两个 job 全部成功；Mobile bindings CI run [47314598256](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47314598256) completed/success，Android AAR、iOS XCFramework、上传产物复验三个 job 全部成功。均严格对应 SHA `059a53dd5997094d42dbe4a1a3460d7c75bbd044`。
- 本轮未执行本地 Go 命令；当前执行环境只有 GitHub 远程读写能力。以上 CI 证明对应 SHA 的 Go 与移动绑定自动化通过，不证明线上协议或实机播放。

## 本轮 M3 开发切片

- 沿 `Client.ResolvePlayback` → `withPlaybackRequestBudget` → `ensureActiveDevice` → route/fallback 调用链复核：播放预算通过 context 传递；`withOperationBudgetLimit` 复用已存在的 `requestBudget`；`doWithPolicy` 是统一 exchange 出口，每次 exchange 消耗同一预算并使用 Client 的有界 `requestSlots`。
- 新增私有 `playbackIdentity` 与 `playbackIdentityCache` 状态层，完全独立于 catalog `DeviceProfile` / `ProfileStore`。该层只管理进程内身份快照，不定义 Passport wire format、不发网络请求、不修改现有 V103 playback builder，也不宣称已接入播放路线。
- 新增 `playback_identity_test.go`，覆盖 TTL 命中/过期、强制刷新与 generation、并发 single-flight、等待者取消、刷新失败回滚、Close 后拒绝复用/阻止迟到结果发布、TTL 与身份字段边界。
- 原子提交：`eaca04f294335983f9cef75b6a883b613730ad99`（cache state）；`0134ea92f2d3d128613191e8fb3dfebe7a11c034`（测试）；`b30909bc5418e42051a51ddbec86e5515d6d2040`（刷新完成时再次检查 caller context，避免忽略取消的 provider 发布结果）。
- 中间 SHA `0134ea92f2d3d128613191e8fb3dfebe7a11c034` 的 Go run #47315461990 在后续 push 后仍处于 in_progress；Mobile run #47315461998 被 GitHub 取消。它们不作为最终验证结论。最新 SHA `b30909bc5418e42051a51ddbec86e5515d6d2040` 的 Go run #47315524555 与 Mobile run #47315524720 在本段编写时均为 in_progress，尚不能标记通过；必须继续查询其最终 job 结论。
- 未执行本地 `gofmt`、`go test`、`go test -race`、`go vet`、`go build` 或 gomobile bind。不得将 Actions 尚未完成的状态写成成功。未执行真实 upstream、Passport registration、授权媒体/DRM 或 Android/iOS/TV 实机验证。

## 风险与边界

- Cache 是已测试的私有状态组件，尚未接入 `Client` 或 V103 playback routes；这是刻意的安全边界。下一步需把 provider 作为 Client 私有依赖注入，并让注册/激活网络请求复用 playback budget、`doWithPolicy`、requestSlots、response-size/deadline/redirect 约束。
- 当前 cache 的 refresh 函数由调用方提供，initiator context 取消会使该次 refresh 失败；等待者可独立取消，不会取消共享 refresh。Close 会阻止结果发布和后续调用，但不会主动中断一个忽略 context 的 provider；接入真实 provider 时必须遵守 context 取消契约。
- Passport TT/Gorgon 协议确定性向量仍不足；不得猜测 wire format。empty-200 / `110001` 触发刷新与同路线重试仍未实现，必须先建立严格错误矩阵，401/403、429、5xx、cancel、timeout、malformed response 与普通业务错误不得触发身份轮换。
- 本轮没有变更公共 API、依赖、LICENSE、其他仓库或 Release/tag。M2/M3/M4 独立审核、根 LICENSE/依赖再分发确认、M5 消费端集成、真实 upstream/授权媒体和 Android/iOS/TV 实机验收仍 PENDING。

## 下一轮最高优先级

1. 首先查询 SHA `b30909bc5418e42051a51ddbec86e5515d6d2040` 的 Go run #47315524555 和 Mobile run #47315524720 的最终结果及全部 jobs；若失败，按日志修复并重新验证。
2. 对 cache 进行代码级审查，尤其 single-flight 中 refresh 与 Close 的竞态、generation 语义、等待者结果发布；若有必要先修复再进入 Client 集成。
3. 增加 Client 私有 provider 注入与统一 budget 的 fake-provider 测试：证明 catalog ProfileStore 字节完全不变；provider 任何网络 exchange 只能经现有 Client `doWithPolicy` 消耗同一播放预算与并发槽位，且无第二套 Transport/预算/后台 goroutine。
4. 在 Passport 协议证据充分前只完成状态层与 fake transport 契约，不伪造线上兼容；之后再做 route-local empty-200 / `110001` 单次 refresh/retry 与禁止轮换错误矩阵。
5. 继续 M2/M3/M4 自动化工作；独立审核、真实服务/授权媒体、设备实测与 M6 发布门禁保持 PENDING，不创建 stable tag/Release。


### 本轮交接校准（2026-12-04 18:24 +0800）

- 路线图同步提交：`f460ebee963c1e3a8906e60e1d6267fc3ab0c2b5`，记录私有播放身份 cache 已实现但尚未接入 Client，以及最新 SHA CI 尚在运行。
- 本 HANDOFF 校准提交：`8b1b8e215ac814708e4e46654221cdd768e70704`。代码/测试 SHA 仍为 `b30909bc5418e42051a51ddbec86e5515d6d2040`，不因 docs-only 提交改变。随后再次追加本轮最终 CI 结果，见下节。
- 最近一次 job 复查：Go CI #47315524555 的 Go 1.26.x success、Go 1.27.x in_progress；Mobile bindings #47315524720 的 Android AAR success、iOS XCFramework in_progress。两条 workflow 总体仍 in_progress；尚无完整 Go 双版本与双平台绑定成功结论。


### 最终 CI 结果补记（2026-12-04 18:25 +0800）

- 精确代码 SHA `b30909bc5418e42051a51ddbec86e5515d6d2040` 的 Go CI run [#47315524555](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47315524555) 已 completed/success：Go 1.26.x、Go 1.27.x 两个 job 均 success，实际执行 dependency/license/API guards、module verify、gofmt、vet、tests、race tests 与 build。
- 同一 SHA 的 Mobile bindings CI run [#47315524720](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47315524720) 已 completed/success：Android AAR、iOS XCFramework、上传产物 checksum/source SHA/API snapshot re-verification 三个 job 均 success。
- 因后续提交已触发新 CI，早期 SHA `0134ea9` 的 run #47315461990/#47315461998 被取消/替代，不作为最终结论。最终证据仅绑定 `b30909b`。
- 本轮最终文档链：HANDOFF 首次提交 `52ebb27077a78be73dd204fc0ba111bc28efb14a`；ROADMAP 状态提交 `f460ebee963c1e3a8906e60e1d6267fc3ab0c2b5`，CI 成功状态校准 `8d655bed2a91cecb4005eb4ac53a378b77b1477c`；本段 HANDOFF 最终校准 SHA 以 GitHub 返回值为准。代码测试 SHA 不变。

---

# 当前交接（2026-12-04 18:28 +0800，播放身份缓存 Close 取消语义修复）

## 本轮接手核验

- 已重新读取 docs/GPT_HANDOFF_PROMPT.md、AGENTS.md、README.md、docs/PROJECT_CHARTER.md、docs/HANDOFF.md、docs/ROADMAP.md、docs/REVIEW_PROCESS.md；并核对 main 最近提交、仓库权限和 Actions。
- 本轮接手时 main HEAD 为 0beca0f45d70f40e824f63ec59b68b13e2a64de9（docs-only handoff pin）。最近已验证代码 SHA b30909bc5418e42051a51ddbec86e5515d6d2040 的 Go CI run 47315524555 与 Mobile bindings CI run 47315524720 均 completed/success：Go 1.26.x/1.27.x、Android AAR、iOS XCFramework、上传产物复验全部成功。
- 当前执行环境只有 GitHub 远程读写能力，没有本地 checkout/Go toolchain；本轮未执行本地 gofmt、go test、race、vet、build 或 gomobile bind。

## 本轮代码审查与修复

- 复核 playback_identity.go 的 refresh/Close 竞态。发现原 close() 只清空缓存状态，既不取消正在执行的 provider，也不能立即唤醒 single-flight 等待者；若 provider 忽略或长期阻塞，其等待者可能一直悬挂。该行为与 Close 作为生命周期终止边界不一致。
- 已实现 refresh context 派生取消、flight 完成状态保护，以及 Close 时原子设置 errPlaybackIdentityCacheClosed、取消 provider、立即关闭 flight 通知 channel。迟到 provider 返回会检查 flight 已完成并退出，不会二次 close、覆盖已关闭状态或发布身份。
- 新增回归测试验证 Close 会取消 provider context，刷新调用以 cache-closed 错误结束，关闭后拒绝新请求。
- 原子提交：
  - 4ccddedd29e10b9787d33f2ca673cc089297de0b — fix: cancel playback identity refresh on close
  - 0199422b86b6129eabe41522d030d5af8b613083 — test: verify close cancels identity refresh
- 已检查修复提交 diff；没有改公共 API、依赖、协议 wire format、catalog ProfileStore、LICENSE、其他仓库或 Release/tag。

## 精确 SHA CI 状态

- SHA 0199422b86b6129eabe41522d030d5af8b613083：
  - Go CI run 47316477262：https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47316477262 — 查询时 pending，jobs 尚未返回。
  - Mobile bindings CI run 47316477415：https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47316477415 — 查询时 pending，jobs 尚未返回。
- 前一修复 SHA 4ccddedd29e10b9787d33f2ca673cc089297de0b 的 workflow 尚处于 in_progress；本轮不将其作为最终通过证据。最终验收必须以测试提交 0199422 对应的实际 CI 为准。
- 本轮未执行线上服务、Passport registration、授权媒体/DRM、Android/iOS/TV 实机或低端设备性能验证。以上均不得由 fixture/CI 代替。

## 仍待完成与下一轮最高优先级

1. 首先复查 SHA 0199422b86b6129eabe41522d030d5af8b613083 的 Go run #47316477262 与 Mobile run #47316477415 全部 jobs；若失败，按真实日志修复。
2. 对 playback identity cache 做进一步并发审查：force-refresh 与并发 join 的 generation 语义、等待者在 Close 与自身取消同时发生时的结果、provider 失败后的重试/旧值保留；补 race-sensitive tests。
3. 继续 Client 私有 provider 接入设计，但 Passport wire contract 无确定性证据前不实现猜测协议。所有未来 provider I/O 必须通过现有 Client doWithPolicy、同一 playback operation budget、requestSlots、timeout、response-body 与 redirect policy；不得另建 Transport/预算/后台 goroutine。
4. 补 route-local empty-200 / 110001 严格错误矩阵；401/403、429、5xx、cancel、timeout、malformed response 和普通业务错误禁止触发身份轮换。
5. M2/M3/M4 独立审核、根 LICENSE/依赖再分发确认、M5 消费端集成、真实 upstream/授权媒体与 Android/iOS/TV 实机验收仍 PENDING；不得创建 stable tag/Release。

### 交接提交链校准（2026-12-04 18:29 +0800）

- HANDOFF 更新提交：1dd9a35c1e7b72aaffb91d7bbc206e8a543299b7。
- ROADMAP 更新提交：8dff90663f089b1c9f71f45c523b2ace9195446f。
- 本次最新 main（本校准提交之前）为 8dff90663f089b1c9f71f45c523b2ace9195446f；本 HANDOFF 校准提交将成为新的 docs HEAD，不改变代码测试 SHA 0199422b86b6129eabe41522d030d5af8b613083。
- 最后复查时 Go CI #47316477262 的 Go 1.26.x/1.27.x 与 Mobile bindings CI #47316477415 的 Android AAR/iOS XCFramework 均 in_progress；job 尚未结束，结果继续标记 PENDING。
### CI 进度更新（2026-12-04 18:30 +0800）

- SHA 0199422b86b6129eabe41522d030d5af8b613083 的 Go CI run #47316477262 已 completed/success；Go 1.26.x 与 Go 1.27.x 两个 jobs 均 success。
- 同一 SHA 的 Mobile bindings CI run #47316477415 仍 in_progress；Android AAR 与 iOS XCFramework jobs 均 in_progress，不能宣称移动绑定通过。
- Go 成功仅覆盖 Go CI 的该 SHA，不替代 Mobile CI；移动绑定最终结果待下一次查询。
### Mobile CI 进度更新（2026-12-04 18:31 +0800）

- SHA 0199422b86b6129eabe41522d030d5af8b613083 的 Mobile bindings run #47316477415：Android AAR (armv7 + arm64) job completed/success；iOS XCFramework (device + simulator) job 仍 in_progress，workflow 总体仍 in_progress。
- Android job 成功不代表 iOS job 或整条 Mobile workflow 成功；最终移动绑定状态继续 PENDING，必须复查 iOS job 与 artifact re-verification（若该 workflow 配置有该 job）。

---

# 当前交接（2026-12-04 18:33 +0800，Close 生命周期修复 CI 复核与 cache 并发审查）

## 本轮接手与精确 CI 事实

- 本轮重新读取 `docs/GPT_HANDOFF_PROMPT.md`、`AGENTS.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md`，并核对 README、PROJECT_CHARTER、M3 Dynamic/identity 兼容档案及当前 main。
- GitHub branch API 确认当前 `main` HEAD：`0b43e12bb03f78655ec40353a6919917b4126a8e`（docs-only，记录 Android binding job 结果）。最近代码/测试 SHA：`0199422b86b6129eabe41522d030d5af8b613083`。
- 精确 SHA `0199422b86b6129eabe41522d030d5af8b613083` 的 Go CI run [#47316477262](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47316477262) completed/success：Go 1.26.x、Go 1.27.x 两个 job 均成功；实际步骤包含 dependency/license/API guard、module verify、gofmt、vet、tests、race tests、build。
- 同一 SHA 的 Mobile bindings CI run [#47316477415](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47316477415) completed/success：Android AAR（armv7 + arm64）、iOS XCFramework（device + simulator）、artifact checksum/source SHA/API snapshot re-verification 三个 job 均成功。以上只证明该 SHA 的自动化构建/测试，不代表消费端集成或实机播放。
- 当前执行环境只有 GitHub 远程读写；未执行本地 Go 命令、gomobile bind、真实 upstream、Passport 注册、授权媒体/DRM 或 Android/iOS/TV 实机验证。

## 本轮源码审查

- 复核 `playback_identity.go` 与完整 `playback_identity_test.go`：cache 的 TTL 上限、身份字段校验、单飞刷新、旧身份保留、generation 递增、等待者独立取消，以及 Close 对刷新 context 的取消和对 flight waiter 的即时唤醒均有实现；Close 后迟到 provider 不会二次 close 或发布身份。
- 复核 `Client.ResolvePlayback` 调用链：播放 operation budget 在入口创建并随 context 传递；`withPlaybackRequestBudget` 对已有 budget 复用；网络交换统一经 `doWithPolicy`，由其消耗 requestBudget 并获取有界 `requestSlots`。现有 cache 仍未接入 Client，尚无独立 provider I/O，因此目前不存在身份注册绕过预算的问题。
- 当前不安全的实现方向仍然明确：不能把 catalog `DeviceProfile` 当作 MiniReel 身份；不能为 provider 新建 Transport、第二份 budget 或后台 goroutine；Passport TT/Gorgon wire contract 缺少可审计确定性向量时，不实现猜测协议；也不能在未建立严格错误矩阵前对空响应或 `110001` 轮换身份。
- 本轮未发现可以仅凭现有源码证据安全落地的 Passport/route 运行时代码变更；因此没有提交未经证实的协议代码或重复测试。此次完成的是精确 CI 复核和 cache/预算调用链审查。

## 下一轮最高优先级（继续自动化开发，不等待实机）

1. 开始 Client 私有 provider seam 的最小实现：只允许内部注入 provider，不新增公共 gomobile/API surface；provider 接收播放操作 context，且所有网络请求必须通过 Client 现有 request builder / signer / `doWithPolicy` 出口。先用 fake provider 和 fake RoundTripper 证明同一 playback budget、requestSlots、timeout、response-size、redirect policy 被复用。
2. 增加 Client 级测试：catalog ProfileStore 序列化字节在身份获取/刷新前后完全一致；provider 请求计数包含在播放 operation budget；budget 耗尽、并发槽位限制、取消、超时和 Close 均有确定结果；无额外 Transport、嵌套 budget 或后台 goroutine。
3. 在协议证据不足时 provider 仅允许 fake implementation 注入，真实 Passport adapter 保持未实现；独立 identity 不得改变现有 V103 路由行为。
4. 随后建立 route-local empty-200 / `110001` 分类矩阵，明确只有经证据确认的可恢复条件才能刷新并对同一路线重试一次；401/403、429、5xx、cancel、timeout、malformed response 与普通业务错误必须不触发身份轮换。
5. M2/M3/M4 独立审核、根 LICENSE/依赖再分发确认、M5 App 集成、真实 upstream/授权媒体/DRM 与 Android/iOS/TV 实机验收继续 PENDING；不得创建 stable tag/Release。

## 本轮提交与验证声明

- 本轮没有运行时代码提交；本 HANDOFF 更新是 docs-only 原子提交，SHA 以 GitHub 返回值为准。
- 代码测试 SHA 仍为 `0199422b86b6129eabe41522d030d5af8b613083`，对应 Go run #47316477262 与 Mobile run #47316477415，均 completed/success。不要将 docs-only HEAD 的提交 SHA 误写为代码测试 SHA。


---

# 当前交接（2026-12-04 18:43 +0800，identity cache CI 复核与 Client 接入边界审查）

## 本轮接手核验

- 已重新读取并遵守 `docs/GPT_HANDOFF_PROMPT.md`；复核 `AGENTS.md`、`README.md`、`docs/PROJECT_CHARTER.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md`、`Makefile` 与 `go.mod`。继续只操作本仓库，不修改 OpenHongguo、lvguo 或消费端仓库。
- 最新可见 main 文档提交为 `105ed8fdc7ac85b9170ac8039cf5a0bd909da45e`（ROADMAP/HANDOFF 记录的最新 checkpoint）；最近代码/测试 SHA 为 `5449448ec0e61a5c712827e84b29b7e8148ddfc8`。
- 精确 SHA `5449448ec0e61a5c712827e84b29b7e8148ddfc8` 的 Go CI run [#47317694004](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47317694004) 已 completed/success：Go 1.26.x 与 Go 1.27.x jobs 均 success。
- 同一 SHA 的 Mobile bindings CI run [#47317694046](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47317694046)：Android AAR job `144988823142` completed/success；iOS XCFramework job `144988822932` 查询时仍 queued，artifact re-verification 尚未执行。因此 Mobile bindings 整体仍 PENDING，不能宣称双平台通过。
- 当前执行环境仅提供 GitHub 远程文件/提交/Actions 能力；未执行本地 Go、gofmt、race、vet、build 或 gomobile 命令。真实服务、Passport 注册、授权媒体/DRM 与 Android/iOS/TV 实机均未验证。

## 本轮源码审查结论

- 复核 `playback_identity.go`、`playback_identity_test.go` 与新增 `playback_identity_close_race_test.go`：cache 的 TTL、身份字段约束、generation、single-flight、等待者取消、失败时保留旧值、Close 取消 refresh、Close 后拒绝新调用，以及忽略取消的 provider 迟到成功不得回填，均有对应实现/测试。
- 沿 `ResolvePlayback` → `withPlaybackRequestBudget` → `ensureActiveDevice` → route/fallback → `doWithPolicy` 复核：播放级 requestBudget 随 context 传递；`doWithPolicy` 统一扣减 budget 并获取有界 `requestSlots`；`doSigned` 最终也通过该出口执行。若未来 provider 产生 I/O，必须复用这条已预算的 Client 出口，不得创建第二个 Transport、预算或后台任务。
- 当前 cache 没有 Client 生命周期所有权，也没有被 ResolvePlayback 调用；它不是可工作的 MiniReel 身份 provider。现有证据不足以实现 Passport registration/signing wire format，因此本轮没有臆造协议或接入猜测请求。
- 复核现有 playback route 行为：HTTP 200 空 body 已按各 route 的既有 attempt 上限处理；401/403、429、5xx、cancel/timeout 已有分类与终止路径测试。empty-200 与上游业务码 `110001` 并非同一证据类别；在缺少可审计 Passport 契约前，不得把 `110001` 直接映射为身份轮换条件。

## 本轮交付与下一轮最高优先级

- 本轮完成精确 SHA CI 复核及 identity cache / playback budget 调用链审查；未发现可在缺少 Passport wire 证据时安全落地的运行时代码改动，未制造无意义代码提交。
- 下一轮先重新查询 Mobile run #47317694046 的 iOS job 与 artifact re-verification；若失败，按真实日志修复。
- 随后推进一个不依赖 Passport wire format 的最小内部 provider seam：限定为非导出的测试注入边界，provider 只能通过 Client 提供的、绑定当前 playback operation context 的受控 exchange callback 发起请求；callback 必须统一调用现有签名/Transport/response-size/redirect/requestSlots 逻辑。先写 fake provider/transport 测试，证明预算耗尽、并发槽位、取消、超时、Close 和 ProfileStore 字节隔离；如果接口无法强制这些约束，则不接入并记录原因。
- 再补 route-local empty-200 与明确业务错误分类矩阵；只有有上游确定性证据的可恢复条件才允许同一路线单次刷新重试。401/403、429、5xx、cancel、timeout、malformed response 和普通业务错误必须禁止身份轮换。
- 根 LICENSE/依赖再分发确认、M2/M3/M4 独立审核、M5 消费端集成、真实 upstream/授权媒体/DRM 与设备验收仍 PENDING；不创建 stable tag/Release。




---

# 当前交接（2026-12-04 18:47 +0800，main/CI 复核与 provider seam 安全边界）

## 本轮接手核验

- 已重新读取 `docs/GPT_HANDOFF_PROMPT.md`、`AGENTS.md`、`README.md`、`docs/PROJECT_CHARTER.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md`、`Makefile` 与 `go.mod`；本轮范围仅限 `xiaobei206/beixiaoguo-core`。
- GitHub main 当前 HEAD：`4be309d18f6472b4a4be4a92e1b7a72ed507bfa9`（本轮开始时已核对最近提交列表及提交 diff；该提交只更新 HANDOFF）。最近代码/测试 SHA：`5449448ec0e61a5c712827e84b29b7e8148ddfc8`。
- 精确代码 SHA `5449448ec0e61a5c712827e84b29b7e8148ddfc8` 的 Go CI run #313 / ID `47317694004`：completed/success；Go 1.26.x、Go 1.27.x jobs 均成功。
- 同一 SHA 的 Mobile bindings CI run #190 / ID `47317694046`：Android AAR job `144988823142` completed/success，AAR 构建、third-party notices、archive verify、provenance/checksum 与 upload 步骤均成功；iOS XCFramework job `144988822932` 仍 in_progress，当前停留在 Bind iOS XCFramework，后续 notices、verify、provenance/checksum、upload 尚 pending。故双平台 Mobile CI 与 iOS artifact re-verification 均不得标记通过。
- 本轮执行环境仅提供 GitHub 远程文件/提交/Actions 能力；未执行本地 gofmt、go test、go test -race、go vet、go build 或 gomobile bind。不得把远程 CI 结果写成本地测试结果。

## 本轮审查与判断

- 复核当前 `client.go`、`playback_identity.go`、`playback.go`、`transport.go`。Client 现有签名/Transport/redirect/response-size/requestSlots/requestBudget 约束统一落在 `doWithPolicy`；播放 operation budget 通过 context 传入 route/fallback。任何身份 provider 网络 I/O 都必须复用此入口，不能自建 HTTP client、绕过签名策略或另起预算。
- `playbackIdentityCache` 仍是私有、进程内状态组件，未被 Client 持有，也未进入 `ResolvePlayback`；它不构成可用的身份 provider。cache 已覆盖 TTL、generation、single-flight、等待者取消、刷新失败保留旧值、Close 取消/唤醒和迟到 provider 结果拒绝发布。
- Passport registration/signing 的 wire contract 目前没有足够可审计证据。没有新增猜测 endpoint、字段、签名或错误码映射。特别是 route-local HTTP 200 empty body 与业务码 `110001` 必须分开建模；不得仅凭空响应就触发身份轮换。
- 当前可以安全推进的下一片是**不暴露公共 API 的内部 provider seam 设计/测试**：provider 只能拿到绑定当前 playback operation context 的受控 exchange callback；callback 必须强制走现有 `doWithPolicy`，并在 fake transport 下证明 request budget、并发槽位、cancel/timeout 与 Client close 生命周期约束。若现有 Client 生命周期没有可靠 Close 语义，先补齐/界定生命周期而不是接入 provider。此 seam 不得定义 Passport wire format。

## 剩余任务与下一轮顺序

1. 继续轮询 Mobile run `47317694046` 的 iOS job；若失败，读取实际 job/log 并按失败步骤修复。只有 iOS job 与 artifact re-verification 均成功后，才记录双平台产物通过。
2. 读取 Client 生命周期、Close 及现有 operation budget 的完整实现与测试，明确 Client close 是否可安全取消正在进行的 playback operation；再实现最小非导出 provider seam 与 fake-transport 测试。
3. 为 route-local empty response、HTTP 状态、协议业务错误、取消/超时建立显式分类回归矩阵；仅允许由确定性协议证据支持的单次刷新重试。
4. 继续 M2 附属字段类型/边界与 Mobile JSON parity 审查；优先复用已有 Series/Novel 模型，不重复实现。
5. 根 LICENSE、依赖再分发确认、M2/M3/M4 独立审核、M5 消费端集成、真实 upstream/授权媒体/DRM 和 Android/iOS/TV 实机验收保持 PENDING；不创建 stable tag/Release。

## 本轮交付边界

- 本轮完成 main 精确 HEAD、最近提交、代码 SHA 对应 Go/Mobile Actions job 级状态复核，以及 Client request path 与 identity cache 接入边界审查。
- 没有运行时代码改动：当前最高优先级 provider seam 需要先确认 Client Close/operation 生命周期，避免先造接口再发现无法保证取消与预算；本轮不以猜测实现冒充进展。
- 本 HANDOFF 更新本身为 docs-only 原子提交；其 SHA 与代码测试 SHA 必须分别记录。



## 18:50 +0800 — Mobile bindings CI 最终复核补记

- 对精确代码 SHA `5449448ec0e61a5c712827e84b29b7e8148ddfc8` 重新查询后，Mobile bindings run #190 / ID `47317694046` 已 completed/success。
- Android job `144988823142` completed/success；iOS XCFramework job `144988822932` completed/success；artifact re-verification job `144994832249` completed/success。复验步骤明确完成 Android AAR、iOS XCFramework 下载，以及 checksums、source SHA、matching API snapshots 校验。
- 因此该代码 SHA 的 Go CI run `47317694004`（Go 1.26.x/1.27.x）与 Mobile bindings run `47317694046`（Android/iOS/artifact re-verification）现均为 completed/success。此结果不改变真实上游、授权媒体/DRM、消费端集成和物理设备均未验证的边界。
- 随后 ROADMAP 状态同步提交：`8b11634b837b8fd3edba16c58e90386556e0d8b1`。当前 main HEAD 在本补记提交前至少已到该 SHA；本 HANDOFF 补记提交后以 GitHub 最新 main 查询为准。以上均为 docs-only SHA，不替代代码测试 SHA `5449448ec0e61a5c712827e84b29b7e8148ddfc8`。



## 最终仓库指针校准（2026-12-04 18:52 +0800）

- 最终复核前的 main HEAD 为 `67c2a1f7f0e10b62f114cdcf70bf5df6c85dc3b0`（ROADMAP chronology docs-only 校准）；本条 HANDOFF 追加提交后以该新提交作为 main HEAD。
- 最新代码/测试 checkpoint 仍为 `5449448ec0e61a5c712827e84b29b7e8148ddfc8`，其 Go CI `47317694004` 和 Mobile bindings CI `47317694046` 均 completed/success；Mobile artifact re-verification job `144994832249` completed/success。docs-only 后续提交没有触发或冒充代码测试。
- 后续工作应从当前 main 最新 HANDOFF/ROADMAP 继续，先检查 Client 生命周期/Close 与 operation context 的完整实现，再决定 provider seam 是否能在统一预算和并发槽位内安全落地。


---

# 当前交接（2026-12-04 19:04 +0800，identity provider 接入前生命周期审查）

## 本轮接手核验与 CI

- 重新读取并遵守 `docs/GPT_HANDOFF_PROMPT.md`、`AGENTS.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md`，并复核 `README.md`、`docs/PROJECT_CHARTER.md`、MiniReel identity audit、`client.go`、`playback_identity.go` 与对应测试。
- GitHub branch API 确认本轮接手时 `main` HEAD 为 `d83762439fdaf248af89577505a8eb689bfa7923`，最近提交为 docs-only handoff refresh。最近代码/测试 SHA 仍为 `5449448ec0e61a5c712827e84b29b7e8148ddfc8`。
- 精确 SHA `5449448ec0e61a5c712827e84b29b7e8148ddfc8` 的 Go CI run `47317694004` completed/success（Go 1.26.x、1.27.x）；Mobile bindings CI run `47317694046` completed/success（Android AAR、iOS XCFramework、artifact re-verification job `144994832249` 均 success）。这两条 CI 只覆盖该代码 SHA，不覆盖当前 docs-only HEAD 的新代码（当前无新代码）。
- 当前工具执行环境只有 GitHub 远程文件/提交/Actions 能力；本轮未执行本地 gofmt、go test、race、vet、build 或 gomobile。没有将远程 CI 冒充成本地测试。

## 本轮源码审查结论

- `playback_identity_cache` 仍是私有、独立于 catalog `DeviceProfile/ProfileStore` 的进程内状态组件；TTL、single-flight、generation、失败保留旧值、等待者取消、Close 取消刷新与唤醒等待者、拒绝迟到 provider 发布均已有代码/测试覆盖。
- 进一步检查 `Client.Close()`（`client.go`）发现它目前只调用底层 HTTP client/transport 的 `CloseIdleConnections`；它没有 Client closed 状态，也不取消正在执行的 operation context。Client 的请求预算通过 context 传递，`doWithPolicy` 统一扣预算并获取 `requestSlots`，响应 body close 负责释放槽位。
- 因此，前一交接提出的 provider seam 尚不能直接安全接入：仅把 callback 绑定当前 playback context 可以复用预算/并发/超时/响应体策略，但不能让 `Client.Close()` 终止已在运行的 provider/播放 operation。若 provider 接入后需要保证 Client 生命周期终止语义，必须先设计并测试 Client 级 operation cancellation/Close 协议；不能误以为现有 Close 已具备该能力。
- Passport registration/signing wire contract 仍缺少可审计确定性向量。本轮未添加猜测 endpoint、payload、签名或 `110001` 轮换规则；HTTP 200 empty 与业务码 `110001` 仍须分别建模。未改公共 API、依赖、LICENSE、其他仓库或 Release/tag。

## 本轮交付与测试声明

- 本轮完成精确 main/CI 复核及 Client Close/operation 生命周期审查；未发现可在现有 Close 语义下安全接入 provider 的最小运行时代码改动，因此没有提交未经测试的 seam。
- 本轮没有运行时代码提交，也没有新增测试结果。最近代码/测试 SHA 及其 Go/Mobile CI 证据仍为上文所列的 `5449448ec0e61a5c712827e84b29b7e8148ddfc8`。
- 本 HANDOFF 更新为 docs-only 提交；提交 SHA 以本次 GitHub API 返回值为准。

## 下一轮最高优先级

1. 设计 Client 生命周期关闭语义：对新 operation 拒绝接收；对已开始 operation 派生可取消 context；Close 幂等并取消活动 operation；不破坏调用方 context 取消、请求预算和 response body/request slot 释放语义。
2. 先为 Client Close 增加并发/取消回归测试：Close 前后 operation、新请求拒绝、in-flight RoundTripper/provider 取消、Close 并发调用、response body 清理、普通调用方取消与 Close 竞态。若无法安全改变现有公共语义，先写 ADR 并保持 provider 未接入。
3. 生命周期具备确定测试后，再实现非导出 provider seam；provider 只能通过 Client 提供的受控 exchange callback 使用现有 signer、`doWithPolicy`、同一 playback operation budget、requestSlots、timeout、response-size 与 redirect policy。禁止独立 Transport、第二套预算或后台 goroutine。
4. Passport wire evidence 不足时只使用 fake provider/transport；不猜测协议，不让 empty-200、`110001` 或其他普通错误触发身份轮换。
5. 继续 M2 附属字段与 M2/M3/M4 自动化工作。根 LICENSE、独立审核、M5 消费端集成、真实 upstream/授权媒体/DRM 与 Android/iOS/TV 实机验收继续 PENDING；不创建 stable tag/Release。


---

# 当前交接（2026-12-04 19:07 +0800，本轮复核远程 main、生命周期边界与精确 CI）

## 本轮接手与事实复核

- 重新读取 docs/GPT_HANDOFF_PROMPT.md、AGENTS.md、docs/HANDOFF.md、docs/ROADMAP.md、README.md、docs/PROJECT_CHARTER.md 与 Makefile；本轮范围仍仅为 xiaobei206/beixiaoguo-core，OpenHongguo/lvguo 只读。
- GitHub 最近提交列表确认当前 main 最新提交为 docs-only：95ab708cbc2e952e13db3a235bc0857a5721e6a4（docs: hand off client lifecycle audit）。其变更仅追加 docs/HANDOFF.md 的生命周期审查记录；没有发现其引入运行时代码差异。当前最新运行时代码/测试 checkpoint 仍为 5449448ec0e61a5c712827e84b29b7e8148ddfc8。
- 对精确代码 SHA 5449448ec0e61a5c712827e84b29b7e8148ddfc8 重新读取 Actions job 明细：
  - Go CI run 47317694004：Go 1.26.x、Go 1.27.x 两个 job 均 completed/success；依赖清单/API baseline 检查、module verify、gofmt、vet、普通测试、race 测试和 build 均成功。
  - Mobile bindings CI run 47317694046：Android AAR、iOS XCFramework、上传后 artifact re-verification 三个 job 均 completed/success；复验 job 对 checksums、source SHA 与 matching API snapshots 执行成功。
  - 以上只证明代码 SHA 5449448...；不将 CI 结果移植到 docs-only main HEAD 95ab708...。本轮未能取得当前 docs-only HEAD 的独立 workflow run 记录，故不声称它触发了代码 CI。
- 重新审查 playback_identity.go、playback_identity_test.go、client.go、playback.go：identity cache 仍未接入 Client/Playback；ResolvePlayback 已在同一 context 中建立 playback request budget，设备 preflight、各 route 和 fallback 继续共享它；实际 HTTP exchange 由 doWithPolicy 扣预算并占用 requestSlots。
- 生命周期审查确认 Client.Close() 当前仅关闭 idle connections；Client 没有 closed 状态，也没有跟踪/取消 in-flight operation。该限制已由上一轮 HANDOFF 记录，本轮源码复核未发现它已被修复。不能把 CloseIdleConnections 误解为取消活动请求。
- 当前执行环境只有 GitHub 远程文件/提交/Actions connector，没有本地 checkout 与 Go toolchain。本轮未执行本地 gofmt、go test、go test -race、go vet、go build 或 gomobile。未进行真实 Passport/upstream、授权媒体/DRM 或 Android/iOS/TV 实机验证。

## 本轮审查结论

- 本轮没有发现足以支持在现有生命周期契约下直接接入 provider 的安全代码切片。若只向 provider 传入 playback context，provider 可复用请求预算与取消信号，但 Client.Close 仍不会取消该 operation；若 provider 获得任意 Transport/HTTP client，则又可能绕开 doWithPolicy、requestSlots、response-size/redirect 策略。两种简单接法都不满足工程边界。
- Passport wire contract、刷新触发条件与空响应/业务码 110001 的精确语义仍无足够可审计证据。本轮没有臆造 endpoint、payload、签名或轮换规则。
- 因远程 connector 无法执行 Go 测试，本轮不提交未经执行的运行时代码或测试；也不把源码审查称作测试通过。

## 下一轮最高优先级（必须形成可执行切片）

1. 先定义 Client lifecycle 的状态机与兼容策略：新 operation 在 Close 后的行为、并发 Close、operation 注册/注销与 Close 的竞态、调用方 context 与 Client context 的组合取消规则。
2. 用最小实现和 fake RoundTripper 建立回归测试：Close 前后新请求、Close 取消 in-flight request、provider/exchange cancellation、并发 Close、响应 body 关闭及 request slot 释放、调用方取消与 Close 竞争。若需要改变现有公共语义，先记录 ADR。
3. Client lifecycle 测试通过后，才把私有 identity provider seam 接入 playback operation；provider 只能经 Client 控制的 exchange 能力发送请求，必须复用同一个 budget、doWithPolicy、requestSlots、timeout、响应体限制和 redirect policy。
4. 继续 M2 series 附属字段 Mobile JSON parity 与 M3 Dynamic terminal/error/DRM-KeyMaterial、no-scene Multi fallback 的自动化审计；不重复实现已存在的 Novel、multi-season、secondary_infos、subtitles/right-text。
5. Passport wire adapter 继续等待确定性协议证据。根 LICENSE、依赖再分发确认、M2/M3/M4 独立审核、M5 消费端集成、真实 upstream/授权媒体/DRM 和 Android/iOS/TV 实机验收继续 PENDING；不创建 stable tag/Release。


---

# 当前交接补正（2026-12-04 19:11 +0800，复核 19:07 交接后的代码 CI）

## 精确状态更正

- 当前 main HEAD（本次读取时）为 `c43589291a5df394a1af59f203db5716d3e2afc4`，提交标题 `docs: hand off playback lifecycle audit`。最近提交序列还包括 `95ab708`、`d837624` 等 docs-only 交接提交；最新 main 不是此前交接中记录的 `95ab708`。
- 上一交接把最近代码/测试 SHA 记为 `5449448...`，该信息已过时。更晚的代码/测试提交为 `0199422b86b6129eabe41522d030d5af8b613083`（playback identity cache Close/迟到 provider 并发测试）。其前序实现提交为 `4ccddedd29e10b9787d33f2ca673cc089297de0b`。
- 对精确代码 SHA `0199422b86b6129eabe41522d030d5af8b613083` 重新查询 GitHub Actions：
  - Go CI run `47316477262` completed/success；Go 1.26.x 与 Go 1.27.x 两个 job 均 success，包含 release/dependency/API guard 脚本测试、依赖校验、gofmt、vet、普通测试、race 测试和 build。
  - Mobile bindings CI run `47316477415` completed/success；Android AAR job `144984924544`、iOS XCFramework job `144984924214`、上传产物复验 job `144985885851` 均 completed/success。复验覆盖 AAR/XCFramework 下载、checksums、source SHA 与 matching API snapshots。
  - 这两条 CI 仅证明代码 SHA `0199422...`。当前 docs-only HEAD `c435892...` 的 push workflow 查询为空、combined status 无状态项；不将代码 SHA 的成功错误套用为 HEAD 自身的运行测试。
- 代码状态边界未变：`playbackIdentityCache` 仍未接入 Client/Playback；`Client.Close()` 仍只关闭 idle connections，没有 Client closed 状态或 in-flight operation 取消。Passport wire contract 仍无足够确定证据。
- 本次工具环境仍只有 GitHub 远程文件/提交/Actions 能力；本轮未在本地执行 Go 命令。远程 CI 是上述精确 SHA 的真实证据，不是本地测试结果。

## 本轮结论与下一步

- 本轮纠正了 HANDOFF/ROADMAP 中过时的代码 checkpoint 和 CI 状态认知；未更改运行时代码，未宣称新增测试通过。
- 下一轮首先针对 `client.go`、所有公开 operation 入口及 response-body 生命周期，设计 Client Close 的并发状态机与兼容语义；用 fake RoundTripper 覆盖 Close 前后新 operation、in-flight 请求取消、并发 Close、body close/request slot 释放、调用方取消竞争。需要时先追加 ADR，再实现最小代码切片。
- Client lifecycle 测试闭环后，才允许继续实现受控、非导出的 identity provider exchange seam；禁止独立 Transport、绕开 `doWithPolicy`、另起请求预算或引入无界后台任务。Passport wire adapter 继续等待可审计协议证据。
- 其后继续 M2 series 附属字段类型/边界与 Mobile JSON parity，以及 M3 Dynamic terminal/error/DRM-KeyMaterial/no-scene Multi fallback 自动化审查。根 LICENSE、M2/M3/M4 独立审核、M5、真实 upstream/授权媒体/DRM 和 Android/iOS/TV 实机验收仍 PENDING；不创建 stable tag/Release。


---

# 当前交接（2026-12-04 19:13 +0800，Client Close 生命周期审计）

## 本轮接手事实与验证边界

- 本轮先读取并遵守 `docs/GPT_HANDOFF_PROMPT.md`，并检查 `AGENTS.md`、`README.md`、`docs/PROJECT_CHARTER.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md`。仅操作 `xiaobei206/beixiaoguo-core`；OpenHongguo/lvguo 保持只读。
- GitHub 最近提交检索显示最新 main 文档提交为 `3f2df0129654f1405d3c4f280e0a0ceef69e4087`（`docs: correct lifecycle CI handoff checkpoint`）。该提交仅更新 HANDOFF；其内容明确指出此前代码/测试 checkpoint 为 `0199422b86b6129eabe41522d030d5af8b613083`。
- 重新查询精确代码 SHA `0199422b86b6129eabe41522d030d5af8b613083` 的 push Actions：Go CI run `47316477262` completed/success；Mobile bindings run `47316477415` completed/success。上一交接记录的 Go 1.26.x/1.27.x 两个 job、Android AAR、iOS XCFramework 与 artifact re-verification 均成功。该证据只绑定代码 SHA `0199422...`，不代表 docs-only HEAD `3f2df01...` 自身执行了 Go 测试。
- 审查当前 `client.go`：`Client.Close()` 仅调用底层 `CloseIdleConnections()`，没有 closed 状态；公开 `Do`、`DoSigned`、ProfileStore 操作与目录/播放操作也没有统一的 Client 生命周期拒绝/取消机制。当前 `doWithPolicy` 在 response body 关闭或 context 取消前持有 request slot，并通过 request timeout / `context.AfterFunc` 管理 body 生命周期。若要让 Close 取消 in-flight operation，必须同时考虑 response body 收尾、slot 恰好释放一次、请求体所有权、并发 Close 和已经返回给调用方的 response body，不能只加一个 bool 或仅关闭 idle connections。
- 本轮工具环境只有 GitHub 远程读写 connector，没有本地 checkout/Go toolchain；未执行本地 `go test`、`go test -race`、`go vet`、`gofmt`、`go build` 或 gomobile。未修改运行时代码，也没有将源码审查描述为测试通过。

## 本轮结论与下一步

- 本轮确认 Client Close 是可执行的生命周期缺口，但它跨越所有公开 operation 与 response-body ownership，需先形成状态机和回归矩阵，再做最小实现。避免在没有本地工具链、无法快速迭代 race 测试的情况下直接改动高风险并发代码。
- 下一轮最高优先级：阅读所有公开 operation 入口与现有 `client_test.go` 生命周期测试，设计 Client lifecycle 状态机（Open → Closing/Closed）；明确 Close 对新 operation、in-flight request、已返回 response body、ProfileStore callback 的语义。优先采用 Client 根 context + cancel、operation admission 同步和 once-only slot/body cleanup；补 fake RoundTripper 测试覆盖 Close 前后新请求、in-flight 请求取消、并发 Close、body read/close 竞争、调用方取消竞争及 request slot 复用。若 Close 语义改变需新增 ADR；实现后必须以精确 SHA 的 Go 双版本、race、Android AAR、iOS XCFramework 和 artifact re-verification CI 验证。
- Client lifecycle 闭环后，再实现受控 identity provider exchange seam；provider 不能持有 Transport、嵌套 budget 或绕过 `doWithPolicy`/`requestSlots`。Passport wire adapter 继续等待可审计协议证据。随后继续 M2 series 附属字段 Mobile JSON parity 与 M3 Dynamic terminal/error/DRM-KeyMaterial/no-scene Multi fallback 自动化审计。
- 根 LICENSE、依赖再分发确认、M2/M3/M4 独立审核、M5 消费端集成、真实 upstream/授权媒体/DRM 与 Android/iOS/TV 实机验收仍为 PENDING；不创建 stable tag/Release。


## 本轮交接提交指针

- HANDOFF 本轮记录提交：`fe380fb15fb686fedd05b6ce0cc71db6934fb4d4`。
- ROADMAP 同步提交：`91423280865096b4fd9dab539ee99b4be4be7d42`。
- 上述均为 docs-only 提交；最新运行时代码/测试 SHA 仍为 `0199422b86b6129eabe41522d030d5af8b613083`，其 Go CI `47316477262` 与 Mobile bindings CI `47316477415` 已 success。文档提交未触发/未查询到可用的代码验证 workflow，不把 docs-only 提交标为测试通过。


---

# 当前交接（2026-12-04 19:16 +0800，复核 main/CI 并重新审计 Client Close）

## 本轮事实核验

- 已重新读取并遵守 `docs/GPT_HANDOFF_PROMPT.md`、`AGENTS.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md`，并复核 `README.md`、`docs/PROJECT_CHARTER.md`、`Makefile` 与 `docs/DECISIONS.md`。本轮只操作 Core 仓库；OpenHongguo/lvguo 仍为只读参考。
- GitHub main 分支查询确认当前最新提交为 docs-only：`49034d377c7641abd24990c05a4ea452ae65547a`（`docs: pin lifecycle handoff commit provenance`）。此前连续 docs-only 提交为 `91423280865096b4fd9dab539ee99b4be4be7d42`、`fe380fb15fb686fedd05b6ce0cc71db6934fb4d4` 等；没有证据显示它们包含运行时代码变更。
- README 当前声明的最新代码/测试 checkpoint 是 `1cbe5c91ecbf091ee385a3d6c3755605701eb6b9`（增加系列详情多季/关联 ID 与 `CatalogNovel`）。对该精确 SHA 查询到：
  - Go CI run `47293194375` completed/success；Go 1.26.x 与 Go 1.27.x job 均成功，包含 release/dependency/API guard、module verify、gofmt、vet、test、race、build。
  - Mobile bindings CI run `47293194333` completed/success；Android AAR、iOS device+simulator XCFramework、上传产物 checksum/source SHA/API snapshot re-verification 三个 job 均成功。
  - 以上只证明代码 SHA `1cbe5c91...`；当前 main HEAD `49034d3...` 是后续 docs-only 提交，不将前述代码 CI 错写成对 docs-only HEAD 运行了代码测试。
- 本轮通过 GitHub 远程源码复核 `client.go`：`Client.Close()` 仍仅调用 HTTP client/legacy transport 的 `CloseIdleConnections()`；没有 closed 状态、Client 根 context 或 in-flight operation cancellation。公开 `Do/DoSigned` 走 `withOperationBudget`，ProfileStore 操作由 `checkProfileStore` 检查调用方 context；`doWithPolicy` 的 request slot 仍由 response body 的 `boundedResponseBody.finish()` 释放。故 Client Close 生命周期缺口仍存在，上一轮对风险边界的判断没有被代码修复。
- 本轮执行环境只有 GitHub 远程文件/Actions connector，没有本地 checkout/Go toolchain；未执行本地 gofmt、go test、race、vet、build 或 gomobile。也未修改运行时代码、未新增测试，不把远程 CI 冒充本地测试。

## 本轮审查结论与纠偏

- README 的最新代码 checkpoint `1cbe5c91...` 比 HANDOFF 末尾记录的 `0199422...` 更新；HANDOFF 之前的交接链已落后于实际主线。当前事实应以本节的 main HEAD、代码 SHA 和精确 Actions 记录为准。后续若有新的代码提交，必须再次查询精确 SHA 的 Go/Mobile workflow 与 job。
- Client Close 不只是 idle connection 清理问题：要实现关闭语义，需定义 operation admission 与 Close 的线性化点、Client context 与 caller context 的合并取消、ProfileStore callback 是否受生命周期控制、已返回 response body 在 Close 后如何结束，以及 body close/timeout/caller cancel/Close 竞争时 request slot 只释放一次。不能仅添加 bool 或只取消 HTTP request context。
- 当前工具环境不支持本地快速 race 迭代，因此本轮不直接提交未经执行的并发代码。下一轮应先通过可用的开发执行环境取得 checkout/toolchain，再按下列测试矩阵实现；在此之前 provider seam 不得接入，也不得让 provider 持有独立 Transport。

## 下一轮最高优先级（明确可执行）

1. 在可运行 Go 工具链的执行环境中获取当前 main，先检查 `client.go`、所有公开 operation 入口、`boundedResponseBody` 与相关测试的完整实现。
2. 设计并记录 Client lifecycle ADR：Open → Closing/Closed；Close 幂等；关闭后拒绝新 operation；已接纳 operation 由 Client 根 context 取消；caller context 取消仍保留原有错误语义；明确已返回 response body 的强制关闭和 slot 清理策略。
3. 以 fake RoundTripper/ProfileStore 增加测试：Close 前后新请求、in-flight 请求取消、并发 Close、response body 正在 Read 时 Close、body Close 与 caller cancel/timeout 竞态、request slot 恰好释放一次并可复用、ProfileStore callback 取消/拒绝、关闭后所有公开入口行为一致。先跑针对测试，再跑 gofmt、go test、go test -race、go vet、go build；随后以精确新 SHA 查询双版本 Go CI 与 Android/iOS/artifact re-verification。
4. lifecycle 闭环后再实现非导出 identity provider exchange seam，严格复用同一 playback operation context/budget、`doWithPolicy`、requestSlots、timeout、response-size 与 redirect policy；Passport wire format/刷新触发条件没有确定性证据前不实现猜测 adapter。
5. 并行继续 M2 series secondary metadata 与 Mobile JSON parity、M3 Dynamic terminal/error/DRM-KeyMaterial/no-scene Multi fallback 的自动化审查；不重复实现已存在的 multi-season、related IDs、`CatalogNovel`。根 LICENSE、独立 M2/M3/M4 review、M5、真实 upstream/授权媒体/DRM 和 Android/iOS/TV 实机验收继续 PENDING；不创建 stable tag/Release。

## 本轮交付指针

- 本节仅为 HANDOFF 文档追加；提交 SHA 由 GitHub update_file 返回值记录于本次会话交付。没有运行时代码提交或新增测试结果。
- 当前 main HEAD（更新本节之前）：`49034d377c7641abd24990c05a4ea452ae65547a`；最新代码/测试 SHA：`1cbe5c91ecbf091ee385a3d6c3755605701eb6b9`；其 Go CI `47293194375` 与 Mobile bindings CI `47293194333` 均 completed/success。


## 2026-12-05 自动化代码审查补充（Passport refresh E2E 后续审计）

- 当前代码/测试 SHA 仍为 `0a9beaef12d933fa0d60ba755a009216d6b07455`；本次未改运行时代码。
- 对 `playback_v103_identity_routes_test.go` 做定向源码审查：现有测试已覆盖标准 Multi 与 no-scene Multi 在 110001 / empty-200 后仅刷新一次并以新身份重试；Dynamic protected-stream 测试验证 1080p/720p 各 representation 的 KeyMaterial 不串用、所选 Stream 的 KeyMaterial 一致、JSON 不泄露 wrapped material，并确认 catalog ProfileStore 不变。上述为 code-inspected；测试未在本环境本地执行。
- 精确 SHA `0a9beaef...` 的 Go CI #47370391262 completed/success（Go 1.26.x/1.27.x，含 verify/fmt/vet/test/race/build）；Mobile CI #47370391280 中 Android AAR job #145171437092 completed/success（Bind、archive verify、provenance/checksum、upload），iOS XCFramework job #145171437599 在本次复查时仍 queued，故 Mobile workflow 和 artifact verifier 仍不可标记整体通过。
- 本次未发现应重复实现的 Multi refresh 或 Dynamic KeyMaterial 基础覆盖；后续应审计 refresh 失败/终止语义在 Multi 与 no-scene Multi 路线上的覆盖，以及 protected-stream 在 fallback/route 失败边界中的 KeyMaterial 保留。只补确有缺口的最小 fixture，不复制已有成功路径测试。
- 下一步：继续轮询 #47370391280 的 iOS 与 verifier；随后针对上述失败边界做测试缺口审查，并对新增代码 SHA 核验 Go/Mobile 精确 CI。独立 M2/M3/M4 review、真实 upstream/授权 DRM/媒体、M5、LICENSE/legal 与实机门禁仍 PENDING；不创建 stable tag/Release。


## 2026-12-05 — Mainline 复核与 M3 失败边界审计

### 本轮事实
- 当前 main HEAD：`dd7522bcb98d46ed707158b921eeae0b7eb411ba`（`docs: record playback identity coverage audit`，docs-only）。当前运行时代码/测试 SHA：`0a9beaef12d933fa0d60ba755a009216d6b07455`。
- 已重新读取 `docs/GPT_HANDOFF_PROMPT.md`、`AGENTS.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md`、`README.md` 与 `docs/PROJECT_CHARTER.md`；确认本轮继续只在 Core 仓库工作。
- 精确代码 SHA `0a9beaef...` 的 Go CI #47370391262 已 completed/success，Go 1.26.x/1.27.x 的 dependency/module verify、gofmt、vet、test、race、build 均成功（1.26 API baseline 按 workflow policy skip）。
- 同 SHA Mobile CI #47370391280：Android AAR job #145171437092 completed/success，Bind、archive verify、provenance/checksum 与 upload 成功；iOS XCFramework job #145171437599 在本轮复查时仍 queued，artifact re-verification 尚未完成。Mobile workflow 整体仍不可标记 success。

### 本轮源码审查（code-inspected，未本地执行）
- `playback_v103_identity_routes_test.go` 当前包含标准 Multi refresh、Dynamic protected-stream KeyMaterial 隔离、并发 refresh singleflight、注入式 refresh failure、request-budget exhaustion、Multi/no-scene Multi 第二次拒绝终止性，以及 Passport Dynamic 端到端与 refresh registration HTTP 503 终止性测试。
- 已有覆盖证明 Dynamic Passport refresh registration HTTP 503 时只发出初始注册 + 一次失败刷新注册、只激活初始身份、Dynamic 不使用被拒绝身份重试、最终保留 `CodeDeviceRejected`、写入 `identity_refresh/PlaybackFailureTransport` diagnostics、请求预算精确且 catalog ProfileStore 不变。
- 当前测试命名与内容没有发现 Multi/no-scene Multi 的 refresh-registration HTTP failure 同等 wire-level E2E；已有 Multi/no-scene 覆盖主要是成功刷新或重复拒绝终止性。下一项应评估将 HTTP 503 failure fixture 参数化到两条 Multi 路线是否能捕获独有状态机缺陷，避免复制 Dynamic 测试全文。
- Dynamic KeyMaterial 现有测试验证 representation 间材料隔离与所选 stream 一致性；尚需定向检查主路线失败进入 fallback/其他 route 时，已解析 protected candidate 的 KeyMaterial 是否可能被丢弃、错配或泄漏。当前仅记录为待审计假设，不宣称已发现缺陷。
- 本轮没有运行本地 Go 命令；上述代码结论是源码检查，不是新增测试结果。没有改运行时代码。

### 下一轮最高优先级
1. 继续轮询 Mobile CI #47370391280，确认 iOS XCFramework 与 artifact re-verification 的最终状态；若失败，读取对应 job logs。
2. 审计 Multi 与 no-scene Multi 在 Passport refresh registration HTTP failure 下的状态机差异；若共享 resolver 已覆盖则补最小表驱动 E2E，否则记录具体差异，不为覆盖率复制测试。
3. 审计 protected-stream KeyMaterial 在 route fallback、candidate 解析失败、route terminal error 与 selection 失败路径的保留/清理不变量；只在发现可复现缺口时补 fixture。
4. 新代码提交后核验精确 SHA 的 Go 1.26/1.27、Android、iOS 与 artifact verifier；继续请求独立 Reviewer 固定 SHA 复审 M2 carry-forward 及 M3/M4 范围。
5. Root LICENSE/legal、独立 M2/M3/M4 review、M5 consumer integration、live upstream/授权媒体/DRM、旧设备资源测量及 Android/iOS/TV 实机验收仍 PENDING；不创建 stable tag/Release。

### 本轮交付边界
- 本次未修改运行时代码、未新增测试、未执行本地 Go 测试；仅完成远程源码/CI 复核并更新本交接。
- main HEAD（本次 HANDOFF 更新前）：`dd7522bcb98d46ed707158b921eeae0b7eb411ba`；代码/测试 SHA 仍为 `0a9beaef12d933fa0d60ba755a009216d6b07455`。


## 2026-12-05 00:06 +0800 — Mobile CI 再轮询与当前交接

- 重新查询精确代码/测试 SHA `0a9beaef12d933fa0d60ba755a009216d6b07455`：Go CI run `47370391262` 为 completed/success；Go 1.26.x 与 1.27.x 的 verify、gofmt、vet、test、race、build 均通过（1.26 API baseline 按 workflow policy skip）。
- Mobile bindings CI run `47370391280` 再次查询：Android AAR job `145171437092` completed/success，Bind、archive verify、provenance/checksum 与 upload 均成功；iOS XCFramework job `145171437599` 仍 queued，artifact re-verification 尚未运行。Mobile workflow 整体仍 pending；不能声称 iOS 或双平台 artifact verifier 通过。
- 复核 `playback_v103_identity_routes_test.go`，确认 `TestV103DynamicPassportRefreshRegistrationHTTPFailureIsTerminal` 已存在，覆盖真实 Passport provider 在 Dynamic 110001 后刷新注册 HTTP 503 的终止性；不重复实现该测试。
- 本轮只进行了远程 GitHub 源码与 Actions 审查；没有本地 checkout/Go toolchain，未执行本地 gofmt、vet、test、race、build 或 gomobile。没有运行时代码变更，也没有将源码审查描述为本地测试。
- 当前 main 最近可见 docs-only commit：`a9541d78167d973b80dfcfe59bbe313739dac51a`（`docs: fix handoff audit heading`）；当前运行时代码/测试 SHA 仍为 `0a9beaef12d933fa0d60ba755a009216d6b07455`。

### 下一轮最高优先级
1. 继续轮询 Mobile CI `47370391280`，直至 iOS XCFramework 与 artifact re-verification 有最终结果；若失败，读取 job logs 并按证据修复。
2. 审计 Multi 与 no-scene Multi 的 Passport refresh registration HTTP failure 是否存在共享状态机测试覆盖；只有发现独有缺口才补最小表驱动 E2E。
3. 继续检查 protected-stream KeyMaterial 在 fallback、候选解析失败、终止错误和 selection failure 路径中的保留/清理不变量；确认问题后再补回归测试。
4. 任何新代码 SHA 均需核验 Go 1.26/1.27、Android、iOS 与 artifact re-verification 精确 SHA CI；随后请求独立 Reviewer 对固定 SHA 复审 M2 carry-forward 与 M3/M4 范围。
5. LICENSE/legal、独立 M2/M3/M4 review、M5 consumer integration、live upstream/授权媒体/DRM、旧设备资源测量及 Android/iOS/TV 实机验收仍 PENDING；不创建 stable tag/Release。


# 持续开发交接（2026-12-05 00:08 +0800：精确 SHA CI 完成与 M3 失败边界审计）

## 当前事实
- 本轮接手时 main HEAD：`6cd84706ee38bfb1517554447e7cd1162a607848`（docs-only，记录 Mobile CI 轮询）；最新运行时代码/测试 SHA：`0a9beaef12d933fa0d60ba755a009216d6b07455`。
- 已重新读取 `docs/GPT_HANDOFF_PROMPT.md`、`AGENTS.md`、`README.md`、`docs/PROJECT_CHARTER.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md`、`docs/REVIEW_PROCESS.md` 与 Makefile；范围仅限 Core。
- 精确代码 SHA `0a9beaef12d933fa0d60ba755a009216d6b07455` 的 Go CI run [#47370391262](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47370391262) completed/success：Go 1.26.x job #145171388816 与 Go 1.27.x job #145171388140 均成功；dependency/license/API guards、module verify、gofmt、vet、test、race、build 均成功。Go 1.26 API baseline 按 workflow policy skipped。
- 同一精确 SHA 的 Mobile bindings CI run [#47370391280](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47370391280) completed/success：Android AAR job #145171437092、iOS XCFramework job #145171437599、artifact re-verification job #145179016576 均 success。AAR/XCFramework 的 archive 检查、provenance/checksum 上传及最终 source SHA/checksum/API snapshot 复验均成功。
- 上述 CI 验证的是代码 SHA `0a9beaef...`，不把后续 docs-only SHA 混写成新的代码构建验证。本轮没有本地 checkout/Go 1.26+ 工具链，未执行本地 gofmt/vet/test/race/build/gomobile；也没有真实上游、授权 DRM 或设备验收。

## M3 失败边界源码审计（code-inspected）
- `resolvePlaybackBudgeted` 的 identity refresh 位于统一 route loop，而非 Dynamic 专属分支；Multi 与 no-scene Multi 的身份拒绝/空响应 refresh 复用同一代际缓存、一次 refresh 与 retry 状态机。因此 Dynamic Passport 注册 HTTP 503 E2E 已覆盖 provider 的共享 refresh-failure 分支；目前没有证据证明 Multi/no-scene 需要复制同一条 wire-level fixture。保留为后续路线级验证，而非宣称已有 Multi 独立 E2E。
- `resolvePlaybackRoute` 每次 route 仅返回该次调用的局部 `PlaybackCandidate`；fallback 解析返回独立 Playback/Selection，并明确替换原候选，不跨响应合并 streams。后续 route 的 candidate 不会继承前一路线的 KeyMaterial。
- `buildPlayback` 对每个 protected stream 强制要求 Encryption 与非空 KeyMaterial；clear stream 携带 KeyMaterial/Encryption 会被拒绝。构建时逐 stream 复制到私有字段，selection 直接携带所选 stream；无兼容流时不产生 selection。以上是源码检查，不是新增测试或独立审核结论。
- 未发现可据此确认的 KeyMaterial 错配/泄漏缺陷；剩余有价值的自动化工作是为 fallback 解析失败、候选验证失败和 no-scene Multi 的成功/失败组合补充精确的 stream-key provenance 断言，避免重复已有 representation isolation 测试。

## 下一轮最高优先级
1. 审计并补齐 fallback failure / invalid candidate / selection failure 时 protected-stream KeyMaterial 不会泄漏到后续 route 或错误返回值的回归测试；先确认现有覆盖再最小增量。
2. 对 no-scene Multi 与 Multi 共用 endpoint 的实际成功、终止错误、第二次拒绝及 fallback 组合做定向 fixture 审查；只对独有状态差异补表驱动测试。
3. 固定最新代码 SHA，继续请求独立 Reviewer 对 M2 carry-forward、M3/M4 适用范围复审；开发者自查不代替独立审核。
4. Root LICENSE/legal、独立 M2/M3/M4 review、M5 consumer integration、live upstream/授权媒体/DRM、旧设备资源测量及 Android/iOS/TV 实机验收仍 PENDING；不创建 stable tag/Release。

## 本轮交付边界
- 本轮未修改运行时代码、未新增测试；完成精确 SHA Go/Mobile CI 最终核实及 M3 resolver/KeyMaterial 源码审计。
- 本 HANDOFF 更新前 main HEAD 为 `6cd84706ee38bfb1517554447e7cd1162a607848`；本次 docs commit SHA 以 GitHub update_file 返回值为准。


## 2026-12-05 00:11 +0800 — invalid fallback candidate KeyMaterial isolation regression

### 本轮工作
- 接手时 main HEAD 为 `e7802df9399bd1d5f3d27657e98b8596f806d55a`；此前 HANDOFF 指定的下一项是检查 fallback failure / invalid candidate / selection failure 的 protected-stream KeyMaterial provenance。
- 复核 `playback.go` 的 resolver：fallback 解析/构建失败后不会赋值到最终 `resolution.Playback`；只有成功的 fallback candidate 才整体替换原模型；后续 route 独立解析自己的 candidate。
- 新增 `TestPlaybackInvalidFallbackCandidateDoesNotLeakKeyMaterialIntoLaterRoute`：primary protected ByteVC2 candidate 触发 fallback；fallback 返回缺少 KeyMaterial 的无效 protected candidate；随后 Dynamic route 返回独立 protected stream。断言最终 Playback 仅包含 Dynamic stream，Selection 的 KeyMaterial 与该 stream 完全匹配，invalid fallback 未产生完成记录。
- 代码/测试提交：`547c1116a2095931bbdd37d41b8565ee558cd050`（`test: isolate key material after invalid fallback`）。该提交仅改 `playback_test.go`，未改运行时代码或公共 API。
- 精确 SHA Go CI run `47373288005` 已创建，初次查询状态 queued；尚无测试通过结论。Mobile CI 尚未在本次查询结果中出现；等待 GitHub Actions 实际触发/结果。未执行本地 Go 工具链、gofmt、vet、test、race、build 或 gomobile。
- 本轮未执行真实上游请求、授权 DRM 解密、媒体播放或实机验收。

### 当前门禁与下一步
1. 轮询 `547c1116a2095931bbdd37d41b8565ee558cd050` 的 Go CI，检查双版本所有 jobs；同时检查 Mobile bindings CI 的 Android、iOS 和 artifact verifier。
2. 若测试失败，按实际日志修正 fixture/test，再对新精确 SHA 重新核验 CI；不得把旧 SHA 结果移作证明。
3. 继续补充 selection failure / no-scene Multi 的 stream-key provenance 断言前，先检查现有覆盖，避免重复；必要时对 fallback parser error、candidate validation error、fallback selection miss 分开建表。
4. 固定 SHA 后请求独立 Reviewer 对 M2 carry-forward、M3/M4 范围复审。开发者自审不等于独立审核。
5. Root LICENSE/legal、独立 M2/M3/M4 review、M5 consumer integration、live upstream/授权媒体/DRM、旧设备资源测量及 Android/iOS/TV 实机验收继续 PENDING；不创建 stable tag/Release。

### 精确交接
- 本节代码 SHA：`547c1116a2095931bbdd37d41b8565ee558cd050`。
- 本节文档提交 SHA：以本次 GitHub 更新返回值为准。
- CI：Go run `47373288005` queued（查询时）；Mobile / artifact re-verification 未确认。


### CI 结果校正（2026-12-05 00:12 +0800）
- Go CI run `47373288005` 对代码 SHA `547c1116a2095931bbdd37d41b8565ee558cd050` 已 completed/failure：Go 1.26.11 与 1.27.4 均在 `make fmt-check` 失败，原因仅为新增测试 map literal 的 key/value 对齐；因此 vet/test/race/build 均 skipped，不能声称测试逻辑已通过。
- 已按日志完成最小 gofmt 修正，提交 `7c782cc5222a111472f00a15dad475a283ef50b9`（`style: format fallback key isolation test`）。截至本次记录，尚未查询到该 SHA 的 Go/Mobile workflow run；等待触发与最终结果。
- 前一 SHA 的 Mobile CI run `47373287916`：Android job 在 gomobile 工具安装阶段因新 push 被取消；iOS job 当时仍在 Bind 阶段。该 run 不作为当前修复 SHA 的双平台产物证据。
- main 当前文档 HEAD 在本节提交之前为 `7a3ef11fdc271cf044fc52ae6838bd7730c60855`；本次 HANDOFF 文档提交 SHA 以 GitHub 返回值为准。当前代码/测试 SHA 为 `7c782cc5222a111472f00a15dad475a283ef50b9`。


### 修复 SHA CI 实时状态（2026-12-05 00:13 +0800）
- 精确 SHA `7c782cc5222a111472f00a15dad475a283ef50b9` 的 Go CI run `47373425436` 已启动。Go 1.26.11 / 1.27.4 两个 job 的依赖校验、gofmt、vet 均 success；两版本的普通测试当时均 in_progress，race/build 尚 pending。**不能称 Go CI 通过。**
- 同一 SHA Mobile bindings CI run `47373425550` 已创建，查询时 queued；Android、iOS、artifact re-verification 尚无 job 结果。
- 最新 main HEAD（本次文档更新前）为 `66562698c88aa64e366d6e1786eed91a1022c658`，包含本 HANDOFF 状态记录；运行时代码/测试 SHA 仍为 `7c782cc5222a111472f00a15dad475a283ef50b9`。
- 下一轮首先轮询以上两条精确 SHA workflow，直至 Go 双版本 race/build 与 Android/iOS/artifact verifier 全部最终完成；任何失败按 job log 修复。此时不得用 `547c111` 的 fmt 失败或旧 SHA 通过结果替代当前证据。


### 00:14 +0800 CI 复查快照
- Go CI `47373425436`：Go 1.26.11 与 1.27.4 的 module/license/API guards、module verify、gofmt、vet、普通 `go test` 均 success；两版本 race tests 正在运行，build 尚 pending。
- Mobile CI `47373425550`：Android AAR job `145182358525` 正在安装 Android SDK/NDK，iOS XCFramework job `145182357890` queued；artifact re-verification 尚 pending。
- 因 race/build 与双平台产物验证未结束，当前精确代码 SHA `7c782cc5222a111472f00a15dad475a283ef50b9` 的整体 Go/Mobile CI 均保持 pending，不作全绿声明。


## 2026-12-05 — fallback selection miss KeyMaterial 隔离回归

### 本轮事实与变更
- 本轮重新读取了持续开发规程、AGENTS、README、PROJECT_CHARTER、HANDOFF、ROADMAP、REVIEW_PROCESS，并复核当前 main 的播放 resolver 与 fallback 测试。
- 前一代码 SHA `7c782cc5222a111472f00a15dad475a283ef50b9` 的 Go CI run #47373425436 最终 completed/success（Go 1.26.x/1.27.x，含依赖/许可证/API guard、module verify、gofmt、vet、test、race、build）；其 Mobile CI #47373425550 因后续提交而 cancelled，不能视为双平台通过。
- 在已有 invalid fallback candidate（build/validation failure）隔离测试基础上，新增 `TestPlaybackFallbackSelectionMissDoesNotLeakKeyMaterialIntoLaterRoute`：fallback candidate 结构合法但 codec 不受支持，导致 fallback selection miss；后续 Dynamic route 成功时，断言最终 Playback/Selection 仅携带后续 route 的 Stream 与 KeyMaterial，fallback 记录全部为 selection miss 且没有 fallback_complete。
- 本次仅增加测试，不改运行时代码、公共 API、依赖或绑定。

### 精确提交与 CI
- 代码/测试提交：`0d30cc6edb63e57799efc68d1876e752799cb871`（`test: isolate key material after fallback selection miss`）。
- 精确 SHA Go CI run #47374147601：已创建；截至本次记录，Go 1.26.x 与 1.27.x 均已通过 dependency/license/API guard、module verify、gofmt，正在 vet；test/race/build 尚未完成。**Go CI 保持 in_progress，不宣称通过。**
- 精确 SHA Mobile bindings CI run #47374147669：已创建；Android AAR job #145184655627 正在 setup Android SDK，iOS XCFramework job 尚 queued，artifact re-verification 尚未开始。**Mobile CI 保持 in_progress，不宣称通过。**
- 前一 SHA #47373425550 的 Mobile workflow 被本次新 push 取消；其 Android AAR 曾 success，但不能代替新 SHA 的 Android/iOS 产物验证。
- 本环境未执行本地 Go 工具链；本地 gofmt、vet、test、race、build、gomobile 均未执行。新增测试目前只有源码提交与 CI 运行中的证据，尚无测试通过结论。

### 下一轮最高优先级
1. 轮询精确 SHA `0d30cc6edb63e57799efc68d1876e752799cb871` 的 Go 双版本及 Mobile Android/iOS/artifact verifier，读取任何失败 job 的日志并按证据修复。
2. 若 CI 通过，继续审计 no-scene Multi 与 Multi 的 selection failure / fallback parser error / candidate validation failure 组合是否有独有状态差异；只补缺失的最小测试，不重复已有 route refresh、invalid candidate 与 selection miss 覆盖。
3. 固定代码 SHA 后请求独立 Reviewer 对 M2 carry-forward、M3/M4 范围复审；开发者自审不代替独立审核。
4. Root LICENSE/legal、独立 M2/M3/M4 review、M5 consumer integration、live upstream/授权媒体/DRM、旧设备资源测量及 Android/iOS/TV 实机验收继续 PENDING；不创建 stable tag/Release。

### 交接指针
- 本 HANDOFF 更新前 main HEAD / 本轮代码测试 SHA：`0d30cc6edb63e57799efc68d1876e752799cb871`。
- 本次 HANDOFF 文档提交 SHA 以 GitHub 返回值为准；代码/测试 SHA 不因 docs-only 更新改变。



## 2026-12-05 00:19 +0800 — fallback KeyMaterial 回归精确 SHA CI 复核

### 当前主线与代码审计
- 当前 main HEAD（本轮开始）为 `4585531e5bb7f631906183d21e316a14bf313359`，是 docs-only handoff 提交；本轮代码/测试目标 SHA 为 `0d30cc6edb63e57799efc68d1876e752799cb871`。
- 已重新读取 GPT_HANDOFF_PROMPT、AGENTS、README、PROJECT_CHARTER、HANDOFF、ROADMAP、REVIEW_PROCESS 与 Makefile。
- 复核 `playback.go`、`playback_test.go` 与 `playback_v103_identity_routes_test.go`：当前 fallback selection miss 回归覆盖合法但不支持 codec 的 fallback protected candidate，随后 Dynamic route 成功时，最终 Playback/Selection 的 KeyMaterial 必须来自后续 route；invalid candidate 场景另有独立覆盖。Multi/no-scene Multi 的身份刷新/第二次拒绝终止性已有 route-level E2E，但 protected KeyMaterial 跨 fallback 后进入 Multi/no-scene 的专门组合尚未覆盖，作为下一项窄范围测试审计，不预设存在运行时缺陷。
- 本轮没有修改生产代码，也没有执行本地 Go 工具链；源码审计不记作本地测试。

### 精确 SHA Actions 结果
- Go CI run `47374147601` 对精确 SHA `0d30cc6edb63e57799efc68d1876e752799cb871`：Go 1.26.x 与 Go 1.27.x 两个 job 均 completed/success。
- Mobile bindings CI run `47374147669` 对同一 SHA：Android AAR job `145184655627` completed/success（armv7 + arm64 bind、archive verify、provenance/checksum 与 artifact upload 均成功）；iOS XCFramework job `145184656275` 在本次最后查询时仍 queued，故 Mobile workflow 整体仍 pending，iOS 与 artifact re-verification 不宣称通过。
- 前一 SHA `7c782cc5222a111472f00a15dad475a283ef50b9` 的 Go CI run `47373425436` 已 success；其 Mobile run 因后续 push cancelled，不替代当前 SHA 的 iOS 验证。
- 本环境没有运行本地 gofmt/vet/test/race/build/gomobile。当前新增测试的验证证据是精确 SHA Go CI 通过；不能描述为本地测试通过。

### 下一轮最高优先级
1. 继续轮询当前精确 SHA 的 Mobile run `47374147669`，确认 iOS XCFramework 与 artifact re-verification；若失败，读取对应 job log 后按证据修复。
2. 继续审计 protected-stream KeyMaterial 在 fallback selection miss / parser error 后进入 Multi 与 no-scene Multi route 的组合；先确认现有测试是否已间接覆盖，再仅补最小表驱动回归，避免复制 Dynamic 测试全文。
3. 若形成新代码 SHA，重新核验该 SHA 的 Go 1.26/1.27、Android、iOS 与 artifact verifier；随后固定 SHA 请求独立 Reviewer 对 M2 carry-forward、M3/M4 适用范围复审。
4. Root LICENSE/legal、独立 M2/M3/M4 review、M5 consumer integration、live upstream/授权媒体/DRM、旧设备资源测量及 Android/iOS/TV 实机验收继续 PENDING；不创建 stable tag/Release。

### 本次交接指针
- 本次交接更新前 main HEAD：`4585531e5bb7f631906183d21e316a14bf313359`。
- 代码/测试 SHA：`0d30cc6edb63e57799efc68d1876e752799cb871`。

---


# 2026-12-05 本轮接手复核与 M3 诊断分类审计

## 当前 main、代码 SHA 与 CI（按本轮实查）

- 本轮开始时 GitHub `main` HEAD 为 `9283dc660b218ce072a096762af9d6a35cad8bb0`（docs-only commit）。Compare `396f11c3ea5a3840828f83a4ded64c6f372c5352...main` 显示 main 领先 6 个文档提交，变更文件仅 `docs/HANDOFF.md` 与 `docs/ROADMAP.md`；因此当前运行时代码/测试基线仍是 `396f11c3ea5a3840828f83a4ded64c6f372c5352`，不可把 docs SHA 当成测试 SHA。
- 精确 SHA `396f11c3ea5a3840828f83a4ded64c6f372c5352` 的 Go CI [#47375887138](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47375887138) 已 completed/success。Go 1.26.x job `145190737201` 与 Go 1.27.x job `145190736652` 均通过本 workflow 的 guards、module verify、gofmt、vet、tests、race 与 build；Go 1.27 API baseline 通过，Go 1.26 按 workflow policy skip。
- 同 SHA Mobile CI [#47375887130](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47375887130) 本轮最新状态为 in_progress。Android AAR job `145190744291` 已 success，artifact `15862127685` 已上传（13,042,425 bytes）；iOS XCFramework job `145190745054` 正在执行 Bind iOS XCFramework，notice / archive verification / provenance / upload 尚待执行；artifact verifier 尚无结果。不得报告 Mobile workflow 或双平台产物复验已通过。
- 本执行环境没有仓库 checkout，系统 Go 为 1.23.2，低于 CI 的 Go 1.26.x/1.27.x；尝试获取 checkout 时 DNS 无法解析 github.com。因此本轮没有运行本地 Go 测试，测试证据只采用上述精确 SHA 的真实 Actions。未执行 live upstream、授权媒体/DRM、消费端集成或设备测试。

## 本轮只读 M3 审计结论

- no-scene Multi 当前已有针对 inapplicable route、Multi endpoint unavailable 时跳过共享 endpoint、普通 Multi selection miss 后 KeyMaterial 隔离，以及 no-scene parse failure 后继续到 Legacy 的测试；不重复增加相同成功/降级用例。
- Dynamic 现有测试已覆盖实际 V103 HTTP 401/403/429/503 terminality、110001 身份刷新、刷新后再次被拒绝时不第三次注册、Passport refresh registration HTTP 503 terminality，以及刷新后受保护 DASH Stream 的 KeyMaterial 归属。
- 发现一个明确但局限于诊断分类的缺口：`parsePassportMiniReelRegistration` 将非 2xx HTTP 状态与空响应合并为普通 `errors.New("Passport registration returned an unusable response")`。该错误进入 `classifyPlaybackFailure` 的 `identity_refresh` 阶段时没有可检查的状态码/稳定错误类型，最终被分类为 `PlaybackFailureTransport`。当前 `TestV103DynamicPassportRefreshRegistrationHTTPFailureIsTerminal` 对 HTTP 503 也断言为 Transport。HTTP 503 是已收到的 HTTP server response，不是网络传输失败；这会降低诊断精度，但本轮没有证据表明它会绕过单次刷新、重用被拒绝身份或推进后续路线。
- 下一次允许运行时代码提交后，最小修复为在内部保留 Passport 注册 HTTP status（不暴露新公共 API），并让身份初始化/刷新诊断对 401/403、429、5xx 分别归类为 Authentication、RateLimited、Server；空 2xx 响应与无效 JSON 保持独立的响应/协议失败语义。新增 table-driven fake-RoundTripper 回归，保留“只刷新一次、注册失败后不 activation、不用旧身份重试、不请求后续 route、catalog ProfileStore 不变”的既有断言，再运行双版本 Go 与 Android/iOS/artifact verifier。
- 遵循 workflow 的 `concurrency.cancel-in-progress: true` 和当前交接策略：在精确 SHA `396f11c...` 的 iOS job 与 artifact verifier 完成前，不推送会取消当前 Mobile workflow 的源码/测试 commit。期间可做只读审查和 docs-only 交接。

## 下一轮顺序

1. 先核查 Mobile run `47375887130` 的 iOS XCFramework 与最终 artifact verifier；只记录实际最终状态。
2. 若当前 SHA 双平台验证完成，开发上述 Passport HTTP status-preserving diagnostic fix，补单元/E2E 回归并原子提交；若 Mobile 先失败，先读取真实 job log 并按证据处理。
3. 新代码 SHA 必须重新通过 Go 1.26/1.27、Android AAR、iOS XCFramework 和 artifact re-verification；不能借用 `396f11c...` 的 CI 结果。
4. 然后继续自动化 M3 审查；独立 M2/M3/M4 review、根 LICENSE/法律确认、M5、真实上游/授权媒体/DRM、低端设备测量和 Android/iOS/TV 实机验收仍保持 PENDING，不创建 stable tag/Release。

