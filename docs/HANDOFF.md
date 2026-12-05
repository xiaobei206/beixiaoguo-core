# 当前接力摘要 — 2026-12-05（Dynamic 响应体超限终止性回归）

## 当前 SHA 与真实 CI

**当前代码/测试 SHA：** [177c297d91612a8ba4180a486f9fef4556ad866d](https://github.com/xiaobei206/beixiaoguo-core/commit/177c297d91612a8ba4180a486f9fef4556ad866d)；仅在 `playback_v103_test.go` 增加 Dynamic 响应体超限终止性测试。
**状态文档同步前 main HEAD：** [bd6541c6c42b1c95d623137b1ca55d1a7765d19e](https://github.com/xiaobei206/beixiaoguo-core/commit/bd6541c6c42b1c95d623137b1ca55d1a7765d19e)；后续提交只同步状态文档，不改变代码/测试 SHA。
**精确 SHA CI：** Go CI [#47483479238](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47483479238) 与 Mobile bindings CI [#47483479326](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47483479326) 均 completed/success。
**最近完整双平台产物复验 SHA：** [177c297d91612a8ba4180a486f9fef4556ad866d](https://github.com/xiaobei206/beixiaoguo-core/commit/177c297d91612a8ba4180a486f9fef4556ad866d)；Go 1.27.x、Go 1.26.x、Android AAR、iOS XCFramework、paired artifact verifier 均成功。Android artifact #15916883674（13,047,890 bytes，ZIP SHA-256 `9ac08c0bb0b03728dd093a0b5ca8a10f3f95fa82ddebcb78699f42b2006be762`），iOS artifact #15917203139（20,213,036 bytes，ZIP SHA-256 `1ffafc4bb619d60845c38ae4086fdb2adc5dac20156c2cfe343d5a28b5aa3208`）。
**验证边界：** Go 1.26 API baseline 按工作流策略 skipped；其他适用步骤成功。本轮未执行本地 Go 工具链。CI/合成 fixture 不证明真实上游、获授权媒体/DRM、持续播放或实体设备。根 LICENSE/legal、独立 M2/M3/M4 review、API freeze、M5、真实服务/授权媒体与实机验收仍 PENDING；不得创建 stable Release。

- Go run #47483479238: [Go 1.27.x job #145559585176](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47483479238/job/145559585176) 与 [Go 1.26.x job #145559585436](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47483479238/job/145559585436) completed/success。1.27 的 API baseline success；1.26 按策略 skipped。两个版本的脚本门禁、依赖/许可 inventory、module verify、format、vet、tests、race 和 build 均成功。
- Mobile run #47483479326: Android job #145559586060、iOS job #145559585737、verifier #145560287969 completed/success。Verifier log 最终输出 PASS；下载的 Android/iOS artifact ZIP SHA-256 分别为 `9ac08c0bb0b03728dd093a0b5ca8a10f3f95fa82ddebcb78699f42b2006be762` 与 `1ffafc4bb619d60845c38ae4086fdb2adc5dac20156c2cfe343d5a28b5aa3208`。
- **最近完整双平台产物复验 SHA 已更新为当前代码/测试 SHA 177c297。** 之前 SHA 39a4764 的成功产物是历史 checkpoint，不再是最新产物。
- 本轮未执行本地 Go 工具链，不把 GitHub Actions 的通过表述为本地通过。

## 本轮完成的代码与文档

- [177c297d91612a8ba4180a486f9fef4556ad866d](https://github.com/xiaobei206/beixiaoguo-core/commit/177c297d91612a8ba4180a486f9fef4556ad866d) — `test: stop Dynamic fallback on oversized response`；新增 `TestV103DynamicOversizedResponseIsTerminal`。64-byte response limit + 65-byte Dynamic body 必须返回 `CodeResponseTooLarge`、记录 `PlaybackFailureResponseTooLarge`，不发起 Multi/Legacy 后续请求。
- 历史交接已原样保存至 [`docs/archive/HANDOFF_HISTORY_2026-12-05.md`](archive/HANDOFF_HISTORY_2026-12-05.md)，主 `HANDOFF.md` 从约 236,527 字符精简到约 3 KB。
- `docs/reviews/2026-12-03-m2-rereview-followup.md` 已改为指向 canonical review 的说明页；原件在 `docs/reviews/2026-12-03-m2-rereview.md` 保留。替换前两个文件 blob SHA 完全相同。
- README、ROADMAP、M6 当前状态快照先后更新，本文件最后写入。提交期间只变更状态文档，不改代码/测试 SHA。

## 对 Gemini 评估的源码复核

- **真实发布问题：** 根 `LICENSE` 不存在；法律/再分发与许可证选择只能由维护者决定。M3 只有一份单独的 `testdata/m3/` fixture；签名实现有三份测试文件；Benchmark 只有 M1 桌面 smoke 基线。
- **不成立的遗漏：** `bindings/mobile/client.go` 已暴露 `ShortRank`、`HotSearch`、`NewReleases`、`Person`、`PersonWorks`、`ShortFilterPanel`、`ShortFilter`。`v103PlaybackQueryPairs` 已发送 `rom_version`，值来自 `profile.Device.PlaybackROMVersion()`。
- `apiOrigins()` 的 B→A host 顺序被 `video_tab` bodyless GET host-failover 专门使用；Single/Multi/Dynamic 使用主源。当前证据不支持不加区分地改变顺序。
- 没有必要为满足“根目录整洁”而在 M6 前做大规模根包/internal 重构；先保持公开 API 和已验证协议行为稳定，以真实缺陷/可复现收益驱动重构。

## 未关闭门禁 / 下一项

- 根 LICENSE 与依赖法律/再分发、API freeze、独立 M2 carry-forward/M3/M4 review、M5 消费端集成、真实 upstream、获授权媒体/DRM、旧设备资源测量、Android/iOS/TV 实机与维护者签署仍为 **PENDING**；不创建 stable tag/Release。
- 下一步继续 Dynamic transport error / body-limit / malformed nested model 的终止与降级边界审计，以及跨路线 KeyMaterial source binding；先核对现有测试再补明确缺口。固定源码 SHA 后请求独立 Reviewer 对 M2 carry-forward、M3、M4 targeted review。
- 所有此前交接流水与历史 CI 快照保存在 [handoff history archive](archive/HANDOFF_HISTORY_2026-12-05.md)。旧结论仅对各自写明的 SHA 有效。
