# 当前接力摘要 — 2026-12-05（Dynamic malformed nested model 回退回归）

## 当前 SHA 与 CI

- **当前代码/测试 SHA：** [821db28da8d92242b2be6048c1b1fd39df76a597](https://github.com/xiaobei206/beixiaoguo-core/commit/821db28da8d92242b2be6048c1b1fd39df76a597)；在既有 Dynamic body-limit 与 transport-error 回归后，新增 malformed nested Dynamic model 用例，期望 `PlaybackFailureInvalidResponse` 后按既有策略进入 Multi。
- **Go CI：** [#47484254250](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47484254250) 在 `fmt-check` 失败；仅 `video_id` map key/value 需 gofmt 对齐，后续 vet/test/race/build 均未执行。
- **Mobile CI：** [#47484254197](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47484254197) 仍 in_progress；Android/iOS 与 paired artifact verifier 尚无最终结论。
- **最近完整 Go+Mobile 全绿 SHA：** `4430896d8c1cdb17d322cc6c548d12f8b4f7c985`（Go #47484000064、Mobile #47484000090、verifier #145561746433）。该 SHA 的双平台 artifacts 不覆盖当前 SHA。
- 本轮未运行本地 Go 工具链；不把 CI 结果写成本地测试通过。

## 近期变更

- `177c297`：Dynamic response-body limit 终止性回归，完整 Go/Mobile/产物复验全绿。
- `47c40c2`：Dynamic transport-error 终止性回归；Go 曾因 gofmt 失败，随后在 `4430896` 修复格式。
- `4430896`：Go 1.26/1.27、Android AAR、iOS XCFramework、paired verifier 全部通过。
- `821db28`：扩展 `TestV103DynamicInvalidResponsesFallThroughToLegacyMulti`，增加内嵌 `dynamic_video: []` 的 malformed nested model 场景，验证它是可诊断的 parse failure 而不是传输/资源终止错误。
- 历史交接原样归档在 [`docs/archive/HANDOFF_HISTORY_2026-12-05.md`](archive/HANDOFF_HISTORY_2026-12-05.md)；重复 M2 rereview follow-up 路径指向 canonical review，原报告保留。
- README、ROADMAP、M6 已同步到本 SHA 状态，本文件最后写入。

## Gemini 评估核对

- 根 `LICENSE` 不存在；许可证选择与依赖再分发审批必须由维护者决定。M3 只有一个单独 fixture；签名实现有三个测试文件；Benchmark 仅 M1 桌面 smoke 基线。
- Gemini 所说的部分移动绑定遗漏不成立：`bindings/mobile/client.go` 已有 `ShortRank`、`HotSearch`、`NewReleases`、`Person`、`PersonWorks`、`ShortFilterPanel` 和 `ShortFilter`。`rom_version` 已从 `profile.Device.PlaybackROMVersion()` 发送。`apiOrigins()` 的 B→A failover 是 `video_tab` 专用，不应盲目改变。
- 不为根目录观感在 M6 前做大规模公开 API/internal 重构；以真实缺陷、独立审核和可复现收益驱动。

## 未关闭门禁与下一步

- 根 LICENSE/legal、依赖再分发、API freeze、独立 M2 carry-forward/M3/M4 review、M5 consumer integration、live upstream、获授权媒体/DRM、低端设备测量、Android/iOS/TV 实机与维护者签署仍 **PENDING**；不创建 stable tag/Release。
- 等 821db28 的 Mobile 构建及复验结束后，只修复 Go `fmt-check` 指出的 map 字段缩进，然后重跑两个 Go 版本和双平台验证。若嵌套模型测试断言失败，按实际日志修正而非放宽期望。
- 所有旧 CI 结论都只适用于各自 SHA；完整旧交接流水见 [archive](archive/HANDOFF_HISTORY_2026-12-05.md)。