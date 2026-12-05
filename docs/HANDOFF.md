# 当前接力摘要 — 2026-12-05

## 当前 SHA 与 CI

- 当前代码/测试 SHA: [04501abe48efbfddcf36efedd95f72c363afb8b3](https://github.com/xiaobei206/beixiaoguo-core/commit/04501abe48efbfddcf36efedd95f72c363afb8b3)。测试覆盖 Dynamic 响应体超限、transport error 与 malformed nested model 的终止/降级路径。
- Go CI [#47484442313](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47484442313) 和 Mobile bindings CI [#47484442311](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47484442311) completed/success。
- Go 1.26.x job #145562698812、Go 1.27.x #145562699044、Android AAR #145562699268、iOS XCFramework #145562699003、paired artifact verifier #145563144046 全部成功。Go 1.26 的 public API baseline 按工作流策略 skipped；Go 1.27 基线检查成功。
- Android artifact #15918270285（13,047,135 bytes，ZIP SHA-256 `1f42e26f4722b422e66cf3352442596e86d38b0ac07aa62e788c7db611a9becc`）；iOS artifact #15917159993（20,213,038 bytes，ZIP SHA-256 `e9a39a5acd3580b90c94b85cd0a6bfd7ef0d7dc5506a10e2d7727c7a68da424a`）。Verifier PASS，确认 checksums、source SHA、workflow run、module sums 与 public API snapshot 一致，third-party notices 已嵌入。
- 本轮未运行本地 Go 工具链。CI/fixture/绑定构建不证明真实上游、授权 DRM/媒体、持续播放或实机表现。

## 本轮变化

- `177c297`：Dynamic 响应体超限终止性回归，完整 CI 通过。
- `47c40c2`：Dynamic transport-error 终止性回归；首次 CI 因 gofmt 失败，`4430896` 修复字段对齐后 Go/Mobile/复验全绿。
- `821db28`：为已有 `TestV103DynamicInvalidResponsesFallThroughToLegacyMulti` 增加 malformed nested Dynamic 场景；该 SHA 的 Go fmt-check 失败、Mobile 通过。`04501ab` 修复 `video_id` 字段对齐后，Go 1.26/1.27、Android、iOS 与 artifact verifier 全部通过。
- README、ROADMAP、M6、HANDOFF 已同步到当前精确代码/测试 SHA；本文件最后更新。旧 HANDOFF 长历史完整归档在 [`docs/archive/HANDOFF_HISTORY_2026-12-05.md`](archive/HANDOFF_HISTORY_2026-12-05.md)。重复 M2 review follow-up 已改为指向 canonical review 的说明页；canonical 报告保留。

## Gemini 评估核对

- 根 `LICENSE` 仍缺失；许可证选择和依赖再分发审批须由维护者决定。`testdata/m3/` 只有一个单独 fixture；`internal/v103sign/` 有三个测试文件；benchmark 目前只有 M1 桌面 smoke 基线。
- Gemini 提到的部分移动端遗漏不成立：`bindings/mobile/client.go` 已提供 `ShortRank`、`HotSearch`、`NewReleases`、`Person`、`PersonWorks`、`ShortFilterPanel`、`ShortFilter`。V5 的 `rom_version` 已由 `profile.Device.PlaybackROMVersion()` 发送。
- `apiOrigins()` 的 B→A failover 是 bodyless `video_tab` 专用行为；Single/Multi/Dynamic 使用主源，不应无证据改变。
- 不为目录观感在 M6 前大规模重构 public API/internal；应由可复现缺陷、独立审核和实际收益驱动。

## 待办与发布门禁

- 根 LICENSE/legal、依赖再分发、API freeze、独立 M2 carry-forward/M3/M4 review、M5 consumer integration、真实 upstream 接受、授权媒体/DRM、低资源设备测量、Android/iOS/TV 实机和维护者签署仍 PENDING；不得创建 stable tag/Release。
- 下一步评估 `internal/v103sign` 对中文/特殊字符 Query、空 Body、超长参数与时间戳边界的黄金向量覆盖；按证据补 M3 fixture/signing vectors，并申请独立 M2/M3/M4 targeted review。
- 历史 CI 结论只适用于各自注明的 SHA。