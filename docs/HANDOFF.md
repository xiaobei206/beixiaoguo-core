# 当前接力摘要 — 2026-12-05（Dynamic malformed nested model 回退回归）

## 当前 SHA 与 CI

- **当前代码/测试 SHA：** [821db28da8d92242b2be6048c1b1fd39df76a597](https://github.com/xiaobei206/beixiaoguo-core/commit/821db28da8d92242b2be6048c1b1fd39df76a597)；新增 `malformed nested Dynamic model` 用例：当内层 `dynamic_video` 的 JSON 类型错误时，应记录 `PlaybackFailureInvalidResponse`，随后按已有 route policy 进入 Multi；测试期望不是把解析错误误判成不可恢复的网络/资源失败。
- **Go CI：** [#47484254250](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47484254250) 当前 in_progress。
- **Mobile CI：** [#47484254197](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47484254197) 当前 in_progress；等待 Android AAR、iOS XCFramework 与 paired artifact verifier。
- **最近完整 Go+Mobile 全绿 SHA：** `4430896d8c1cdb17d322cc6c548d12f8b4f7c985`：Go #47484000064、Mobile #47484000090、verifier #145561746433 全部成功。Android artifact #15917433132（13,046,843 bytes，ZIP SHA-256 `9d2d72f1fb8cacedc1014d3104f0ede2f143305f8691decc5039f35992154ec4`），iOS artifact #15917263664（20,213,017 bytes，ZIP SHA-256 `abe4f0cc2ab899aaa064c5797e11c3026a2159de4c6cf20dcc9cd1df8ee14437`）；该产物不覆盖当前 SHA。
- 本轮未运行本地 Go 工具链；不将 CI 成功等同于真实上游或设备验收。

## 本轮改动

- `177c297`：Dynamic response-body 上限终止性回归；Go+Mobile+产物复验全绿。
- `47c40c2`：Dynamic transport-error 终止性回归。Go CI 初次因测试格式门禁失败；Android/iOS+verifier 成功。
- `4430896`：按真实 `fmt-check` diff 修正 gofmt 对齐；Go+Mobile+产物复验全绿。
- `821db28`：给既有 `TestV103DynamicInvalidResponsesFallThroughToLegacyMulti` 增加 malformed nested Dynamic model 场景，覆盖 parse 错误的可控降级路径；当前 SHA 的 CI 正在运行。
- 历史交接流水完整保存在 [`docs/archive/HANDOFF_HISTORY_2026-12-05.md`](archive/HANDOFF_HISTORY_2026-12-05.md)。重复的 M2 rereview follow-up 路径是指向 canonical review 的说明页；原始报告保留。
- README、ROADMAP、M6 先更新，本文件最后更新；当前各状态文档均指向 821db28 的真实 CI 状态。

## Gemini 评估核对

- 根 `LICENSE` 不存在；许可证选择和依赖再分发审批必须由维护者决定。M3 目前只有一个单独 fixture；签名实现只有三份测试文件；Benchmark 只有 M1 桌面 smoke 基线。
- Gemini 指出的部分 mobile API 遗漏不成立：`bindings/mobile/client.go` 已有 `ShortRank`、`HotSearch`、`NewReleases`、`Person`、`PersonWorks`、`ShortFilterPanel` 和 `ShortFilter`。`rom_version` 已从 `profile.Device.PlaybackROMVersion()` 发送。`apiOrigins()` 的 B→A failover 是 `video_tab` 专用，不应盲目改变。
- 不为根目录观感在 M6 前做大规模公开 API/internal 重构；以真实缺陷、独立审核和可复现收益驱动。

## 未关闭门禁与下一步

- 根 LICENSE/legal、依赖再分发、API freeze、独立 M2 carry-forward/M3/M4 review、M5 consumer integration、live upstream、获授权媒体/DRM、低端设备测量、Android/iOS/TV 实机与维护者签署仍 **PENDING**。禁止创建 stable tag/Release。
- 核验 821db28 的 Go 1.26/1.27、Android、iOS 和 paired verifier；若失败按实际日志做最小修复。通过后，review M3 fixture 与 `internal/v103sign` 黄金向量的具体缺口，再申请独立 M2/M3/M4 targeted review。
- 所有旧 CI 结论都只对各自注明的 SHA 有效；完整旧交接流水见 [archive](archive/HANDOFF_HISTORY_2026-12-05.md)。