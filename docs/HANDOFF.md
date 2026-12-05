# 当前接力摘要 — 2026-12-05（Dynamic transport-error 终止性回归）

## 当前 SHA 与 CI

- **当前代码/测试 SHA：** [47c40c27b7e0d165e6773224cb74bd41c6bfb862](https://github.com/xiaobei206/beixiaoguo-core/commit/47c40c27b7e0d165e6773224cb74bd41c6bfb862)；新增 `TestV103DynamicTransportErrorIsTerminal`，模拟 Dynamic 请求底层传输失败，验证对外 `CodeTransport`、诊断 `PlaybackFailureTransport` 且不继续 Multi/Legacy。
- **Go CI：** [#47483845412](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47483845412) 当前 queued，针对当前 SHA 尚无最终结果。
- **Mobile CI：** [#47483845418](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47483845418) 当前 queued，Android AAR、iOS XCFramework 与 paired artifact verifier 尚无本 SHA 最终结果。
- **最近完整成功快照：** SHA `177c297d91612a8ba4180a486f9fef4556ad866d`：Go #47483479238 两个 Go 版本成功；Mobile #47483479326 的 Android job #145559586060、iOS job #145559585737、verifier #145560287969 均成功。Android artifact #15916883674（13,047,890 bytes，ZIP SHA-256 `9ac08c0bb0b03728dd093a0b5ca8a10f3f95fa82ddebcb78699f42b2006be762`），iOS artifact #15917203139（20,213,036 bytes，ZIP SHA-256 `1ffafc4bb619d60845c38ae4086fdb2adc5dac20156c2cfe343d5a28b5aa3208`）。此证据不覆盖当前 `47c40c2`。
- 本轮未运行本地 Go 工具链；不将 GitHub Actions 描述成本地测试通过。

## 本轮完成

- [47c40c27b7e0d165e6773224cb74bd41c6bfb862](https://github.com/xiaobei206/beixiaoguo-core/commit/47c40c27b7e0d165e6773224cb74bd41c6bfb862) — `test: stop Dynamic fallback on transport errors`；只增加 Dynamic transport-error 回归。
- 上一测试 SHA [177c297](https://github.com/xiaobei206/beixiaoguo-core/commit/177c297d91612a8ba4180a486f9fef4556ad866d) 增加 Dynamic response-body limit 回归，Go/Mobile/产物 verifier 已全绿。
- 历史交接完整保存于 [`docs/archive/HANDOFF_HISTORY_2026-12-05.md`](archive/HANDOFF_HISTORY_2026-12-05.md)；`docs/HANDOFF.md` 由约 236,527 字符精简至约 3–4 KB。重复的 M2 rereview follow-up 文件目前是指向 canonical review 的说明页，原始报告保留。
- README、ROADMAP、M6 已先后同步到当前 SHA 与 queued 状态，本文件最后写入。之后只做读取式回核，避免与现有 CI 发生冲突。

## 对 Gemini 评估的源码复核

- 根 `LICENSE` 不存在；许可证选择和依赖再分发审批必须由维护者决定。M3 只有一个单独 fixture；签名实现有三个测试文件；Benchmark 仍只有 M1 桌面 smoke 基线。
- Gemini 所说的部分 mobile API 遗漏不成立：`bindings/mobile/client.go` 已有 `ShortRank`、`HotSearch`、`NewReleases`、`Person`、`PersonWorks`、`ShortFilterPanel` 和 `ShortFilter`。`rom_version` 已从 `profile.Device.PlaybackROMVersion()` 发送。`apiOrigins()` 的 B→A failover 是 `video_tab` 专用，不应盲目改变。
- 不应为根目录“看起来更整齐”在 M6 前大规模重构公开 API 或协议；以有证据的缺陷/可复现收益驱动。

## 未关闭门禁与下一步

- 根 LICENSE/legal 与依赖再分发、API freeze、独立 M2 carry-forward/M3/M4 review、M5 消费端集成、真实 upstream、获授权媒体/DRM、低端设备测量、Android/iOS/TV 实机和维护者签署仍 **PENDING**。禁止创建 stable tag/Release。
- 下一步：核验当前 SHA 两条 CI 的 Go 1.26/1.27、Android、iOS 和 paired verifier；如失败按实际 job log 修复。之后审计 Dynamic malformed nested responses 和跨路线 KeyMaterial source binding，再请求独立 M2/M3/M4 targeted review。
- 所有旧交接流水和历史状态见 [handoff archive](archive/HANDOFF_HISTORY_2026-12-05.md)；任何历史 CI 结论都只对它记录的 SHA 有效。