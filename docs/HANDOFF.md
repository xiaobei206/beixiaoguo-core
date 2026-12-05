# 当前接力摘要 — 2026-12-05（Dynamic 响应体超限终止性回归）

## 精确 SHA 与 CI

- **同步前 main HEAD：** `22c90aa702f3ebf5e555c88defa954568fafb56f`。本轮 README、ROADMAP、M6 与本文件均为文档状态同步；最新 HANDOFF 提交本身是文档-only，代码/测试快照保持不变。
- **当前代码/测试 SHA：** [177c297d91612a8ba4180a486f9fef4556ad866d](https://github.com/xiaobei206/beixiaoguo-core/commit/177c297d91612a8ba4180a486f9fef4556ad866d)（`test: stop Dynamic fallback on oversized response`）。唯一代码测试变更是新增 `TestV103DynamicOversizedResponseIsTerminal`：配置 64-byte response limit，Dynamic 端点返回 65 bytes，检查 `CodeResponseTooLarge`、`PlaybackFailureResponseTooLarge` diagnostics，且请求必须在 Dynamic 处终止，不得进入 Multi/Legacy。
- **Go CI：** [47483479238](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47483479238) — 当前状态 `in_progress`。
- **Mobile bindings CI：** [47483479326](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47483479326) — 当前状态 `in_progress`。必须逐项确认 Go 1.26.x、Go 1.27.x、Android AAR、iOS XCFramework 和 paired artifact verifier；只有所有适用必需 job completed/success 才能标记本 SHA 通过。
- **最近完整双平台产物复验 SHA：** [39a4764dc02c2df18df0cf48375560b2aa14603e](https://github.com/xiaobei206/beixiaoguo-core/commit/39a4764dc02c2df18df0cf48375560b2aa14603e)。Go CI #47483079737、Mobile CI #47483079727 成功；Android artifact #15917187346（13,046,678 bytes）、iOS artifact #15917485953（20,213,019 bytes）；paired verifier job #145558983800 成功，校验 SHA-256 清单、源码 commit/workflow ID、module sums、跨端 API 快照与 NOTICE。此证据不覆盖新 SHA 177c297。
- **本地测试：** 本轮未运行 Go 工具链；不得写成本地 gofmt/vet/test/race/build 通过。

## Gemini 评估复核

- **确认：** 根 `LICENSE` 不存在；许可证与再分发审批必须由维护者决定，不自行选择。M3 当前只有一个独立 `testdata/m3/` fixture；签名实现有三个测试文件；性能基准记录目前仍只有 M1 桌面开发机基线。
- **纠正：** 当前 `bindings/mobile/client.go` 已暴露 `ShortRank`、`HotSearch`、`NewReleases`、`Person`、`PersonWorks`、`ShortFilterPanel` 和 `ShortFilter`；不要重复实现。V103 V5 query 已包含 `rom_version`，来自 `profile.Device.PlaybackROMVersion()`。`apiOrigins()` 的 B→A 顺序只供 bodyless `video_tab` host failover 使用；single/multi/Dynamic 使用主源，不应盲目更改。
- 两份 M2 rereview 文件曾有完全相同 blob SHA `18e1660aef5341b27d27572374e2021d04c9010d`。现保留 follow-up 路径作为说明指针，canonical 报告仍在 `docs/reviews/2026-12-03-m2-rereview.md`。
- 旧交接历史已原样归档到 [`docs/archive/HANDOFF_HISTORY_2026-12-05.md`](archive/HANDOFF_HISTORY_2026-12-05.md)，本文件只保留当前状态与下一步，避免历史追加继续稀释主状态。

## 当前门禁与下一步

- **当前最高优先级：** 检查 177c297 精确 SHA 的两个 workflow 所有 jobs。失败时读取相应日志并做最小原子修复；不得把先前 39a4764 的成功或产物套用到新 SHA。
- CI 闭环后，继续 Dynamic transport errors、response-body limit、malformed nested model 的终止/降级边界，以及所有 fallback 跨路线的 KeyMaterial source binding；避免重复已经覆盖的分支。
- 固定最新源码/测试 SHA 后，请独立 Reviewer 针对 M2 carry-forward、M3 与 M4 做 targeted review。开发者自审不替代独立审核。
- 根 LICENSE/法律与依赖再分发、API freeze、独立 M2/M3/M4 review、M5 consumer integration、真实上游接受、获授权媒体/DRM、低端设备性能测量、Android/iOS/TV 实机和维护者签署均保持 **PENDING**。不得创建 stable tag/Release。

## 历史记录

所有此前按时间追加的交接状态、失败尝试和 CI checkpoint 已完整保存在 [历史归档](archive/HANDOFF_HISTORY_2026-12-05.md)。历史 run 只适用于它们各自记录的 SHA。
