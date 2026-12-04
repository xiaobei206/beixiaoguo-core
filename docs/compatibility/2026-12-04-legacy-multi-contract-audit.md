# Legacy Multi 与 Core Legacy 路线契约审计（2026-12-04）

## 核心结论

Core 中的 `PlaybackRouteMultiV5`、Core 的 `PlaybackRouteLegacy`，以及 lvguo 配置名为 `legacy` 的 multi-model 调用，是三个需要区分的概念。**不能因为名称里有 Legacy，就把它们视为同一个 endpoint/body/signing contract。**

本轮已根据 OpenHongguo 当前 main 的兼容 Multi V5 请求体，给 Core 的 MultiV5 `biz_param` 补上 `caller_scene="player"`，并加入测试。没有把 Core 原有 Argus/Ladon Legacy 路线替换成 lvguo 的 V5 multi-model 变体。

## Core 当前契约（main SHA 代码）

- `PlaybackRouteMultiV5` endpoint：`/novel/player/multi_video_model/v1/`。
- V5 gzip body：`biz_param` 包含 `device_level=1`、`video_platform=1024`、`caller_scene="player"` 等参数；`mixed_video_id_map` 按 ContentType key 映射 episode ID；`dr_scene="player"`。
- MultiV5 使用 Core V5 signer；它是已有兼容路线，不是 Dynamic endpoint。
- `PlaybackRouteLegacy` endpoint：`/novel/player/video_model/v1/`。它使用独立的 Argus/Ladon/Gorgon/Helios/Khronos 预签名族，body 以 `video_id` 和 `biz_param.video_id_type / video_platform=3` 为核心，不走 V5 signer。

相关 Core 文件：`playback_v103.go`、`v103_signer.go`、`playback_v103_test.go`。Legacy 专属 builder regression 已校验 endpoint、POST、预签名模式与 Argus/Ladon headers。

## OpenHongguo 对照

只读参考仓库 `xiaobei206/openhongguo` main SHA `a2b21a97757ba5da0d2ec7a348ddbf0dbc4dd689`：

- `internal/protocol/playback_v5.go:PlaybackV5BodyFor` 的兼容 Multi body 使用 `mixed_video_id_map` + `dr_scene="player"`，并在 `biz_param` 中包括 `caller_scene="player"`。
- 同文件 `PlaybackDynamicBodyFor` 是独立 `/novel/player/multi_video_model/player/v1/` 请求，混合 map 固定 key `"1"`，包含 `caller_scene="player"`，不包含顶层 `video_id` / `content_type`。
- Core 本轮 commit `98b2f49276686d6ace2a00eaea645fda9e2844af` 将缺失的 MultiV5 `caller_scene` 补齐，并在 `TestV103PlaybackAdapterBuildsSingleAndMultiV5Requests` 验证。

## lvguo 对照

只读参考 `Amor5207/lvguo-core` main SHA `faa878c3c781b830c0781114751e5bb0f8dbbcdc`：

- 默认 routes 为 `videotab → single → dynamic → legacy`。其 `play_multi_model` 根据 `dr_scene` 是否为空决定构造动态 scene route 还是无 scene 的 multi-model route。
- dynamic scene 使用 `/novel/player/multi_video_model/player/v1/`，混合 map key 为 `"1"`，省略顶层 `video_id` / `content_type`。
- lvguo 名为 `legacy` 的 multi-model 变体使用 `/novel/player/multi_video_model/v1/`，请求 body 同时含 `mixed_video_id_map` 与顶层 `video_id` / `content_type=1`，但不含 `dr_scene`；默认 `video_platform=1024`，仍通过 V5 signing。
- 这与 Core 名为 `PlaybackRouteLegacy` 的 `/novel/player/video_model/v1/` + Argus/Ladon 预签名路线不是一回事。Core 的 MultiV5 也不完全等同于 lvguo legacy multi body。

## 后续决策

- 保留当前 Core MultiV5 和 Argus/Ladon Legacy 的语义，不为追求名字一致而改写。
- 若要吸收 lvguo 的 no-scene multi-model body，应新增私有独立 route 与 builder，不覆盖现有 MultiV5/Legacy；先验证具体 ContentType、字段组合、fallback 条件及与当前 Dynamic 路线的优先顺序。
- 需用 Core 自己的 determinisitic body/signature tests 与可脱敏授权的 wire evidence 验证，不复制 GPL-3.0 实现；lvguo 为只读行为参考，不是 Core 的代码依赖。

**状态：差异审计完成；新增 lvguo no-scene multi fallback 尚未实现。**
