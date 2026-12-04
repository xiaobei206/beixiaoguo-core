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

## Core 独立实现状态（2026-12-04）

Core 按上述边界新增了私有 `playbackRouteNoSceneMultiV5`，没有覆盖既有 `PlaybackRouteMultiV5` 或真正的 `PlaybackRouteLegacy`：

- 当前 route 顺序为 `video_tab → single_v5 → dynamic_v5 → multi_v5 → no_scene_multi_v5 → legacy`。
- no-scene route 复用 `/novel/player/multi_video_model/v1/` endpoint，但单独构造 V5 gzip body：`mixed_video_id_map={"1":[episodeID]}`，顶层 `video_id`、`content_type=1`；`biz_param` 保留 no-scene 参数集合。Body 不含 `dr_scene` 与 `caller_scene`，签名仍由 Core V5 signer 负责。
- 仅当有效 ContentType=1 时 route 适用，且最多发送一次。若此前 MultiV5 对同 endpoint 收到并分类为明确 404/405，则跳过 no-scene body，避免对已知不可用 endpoint 重复请求；若 MultiV5 是空成功/解析或媒体校验失败，则仍可尝试独立 body。
- Core 回归覆盖 request path/method/signing/content-encoding、解压后精确 body fields/omissions、ContentType gating、route order、inapplicable skip、same-endpoint 404/405 skip。无公开 API 或依赖变化。

最终 code-bearing SHA [`478ddc072b0882325fd4a1af3c17de158e984c00`](https://github.com/xiaobei206/beixiaoguo-core/commit/478ddc072b0882325fd4a1af3c17de158e984c00) 的 Go CI [#47338791623](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47338791623) 与 Mobile bindings CI [#47338791787](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47338791787) 均 completed/success（含上传产物复验）。这些证据仅说明 Core 本地确定性测试和绑定产物构建成功，不证明真实 upstream 接受、授权媒体可解密或实机播放。

## 后续决策

- 保持 Core MultiV5 与 Argus/Ladon Legacy 语义独立；不得因上游配置名 `legacy` 覆盖真正 Legacy。
- 继续验证 no-scene route 在真实服务/授权环境中的接受情况；当前 ContentType=1 与 body 字段来自 lvguo 行为参考，仍缺 Core 自己的线上 wire evidence。
- MiniReel Passport、身份 provider、签名 wire contract 和 refresh policy 是后续 M3 优先项；依赖固定脱敏向量或授权证据，不根据猜测接入生产。
- lvguo GPL-3.0 仓库继续只读行为参考，不作为 Core 运行时依赖，也未复制其实现。

**状态：Core no-scene Multi V5 请求构造与路由 fallback 已实现并通过精确 SHA Go/Mobile CI；真实服务接受/授权 wire 验收仍开放。**
