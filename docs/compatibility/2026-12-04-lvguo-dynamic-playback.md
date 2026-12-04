# Dynamic 播放路线：lvguo 行为吸收与 Core 迁移说明

- 日期：2026-12-04
- 参考仓库：<https://github.com/Amor5207/lvguo-core>
- 参考分支/commit：`main` / `faa878c3c781b830c0781114751e5bb0f8dbbcdc`
- 参考代码：`core/src/upstream/content.rs`、`core/src/config.rs`
- OpenHongguo 实现：<https://github.com/xiaobei206/openhongguo>
- OpenHongguo 吸收记录：<https://github.com/xiaobei206/openhongguo/blob/main/docs/lvguo-core-absorption-2026-12-04.md>
- OpenHongguo Dynamic route 源码提交：`b978dad`、`8a2d0f8`、`a71e69f`；请求/解析/签名测试：`310bc46`、`7f4db3e`、`2fe1e19`，gofmt 修正：`b77982b`
- Core 状态：**首轮 Dynamic adapter/parser/route 已进入 main**。精确代码 SHA `8b7088364daacafe953ed425dd615e77881c0337` 的 Go CI [#47267711837](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47267711837) 与 Mobile bindings CI [#47267711996](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47267711996) 均 success；Android、iOS 和上传后 artifact re-verification 全通过。真实 V103 Dynamic transport 组合测试、专属 error/DRM-KeyMaterial 矩阵、线上与实机验证仍未完成。

## 1. 为什么不能只把现有 Multi 换一个 URL

lvguo 的播放配置默认顺序为：

`videotab → single → dynamic → legacy`

Dynamic 与 Legacy Multi 是两个不同请求契约，不是同一个 endpoint 的两个别名。

| 项目 | Dynamic | Legacy Multi |
|---|---|---|
| URL | `/novel/player/multi_video_model/player/v1/` | `/novel/player/multi_video_model/v1/` |
| 方法/请求体 | POST / gzip JSON | POST / gzip JSON |
| Mobile V5 摘要输入 | 有序 query 参数 + gzip 后请求体字节；路径用于选择 endpoint，不进入 V5 digest | 有序 query 参数 + gzip 后请求体字节；路径用于选择 endpoint，不进入 V5 digest |
| 场景字段 | URL path 含 `player`；body `dr_scene=player` | 无 `dr_scene` |
| caller scene | `biz_param.caller_scene=player` | 无 |
| mixed map | `mixed_video_id_map["1"]=[vid]` | 同样使用 `"1"` 分组 |
| 顶层字段 | 不包含 `video_id`、`content_type` | 含 `video_id`、`content_type` |
| 上游请求类型注释 | `MGetVideoModelV2Request` | `GetVideoModelRequest` |

Dynamic 的 `biz_param` 当前参考值为 `device_level=1`、`video_platform=1024`、`need_all_video_definition=true`，并保留 `detail_page_version`、digg/relation 开关、MP4 align、OS player、server DNS 等字段。不要从 Single 路线的参数推导 Dynamic 参数。

## 2. 响应解析

lvguo 的多模型响应解包顺序包括：

1. `data["1"][vid]`
2. `data["1004"][vid]`
3. `data[vid]`

OpenHongguo 的 `ParsePlayback` 已开始兼容 Dynamic 的 `data["1"]` 分组，同时保留原有 `1004`、`video_model_data` 与直接 episode key 结构。Core 应把响应 envelope 解包放在 parser adapter 中，不能把类型分组判断散落进播放器或移动 UI。

## 3. OpenHongguo 当前实现与边界

OpenHongguo 当前播放路线为：

`VideoTab → Single → Dynamic → 原有 Multi 兼容路线 → Legacy`

Dynamic 使用自己的 body builder 和 `PathPlaybackDynamic`，复用 OpenHongguo 现有 V5 signer；V5 digest 输入是按协议顺序编码的 query 参数和 gzip 后请求体字节。`/player/v1/` 是实际请求目标路径，但不直接参与 V5 digest。失败分类继续复用原有 playback fallback 规则：取消、鉴权、限流、签名错误等终止错误不应盲目继续 fallback；空响应、接口不可用和模型结构不可用才按既有策略考虑下一路线。当前 playback 110001 设备轮换仍由播放调用的 bounded `withFreshDevice` 恢复机制包围，默认上限由 SDK Options 控制。

重要的未完成审计点：

- OpenHongguo 原有 `PathPlaybackV5` Multi body 是历史兼容形态，尚未完全调整成 lvguo Legacy 的请求体形状；应单独对照 fixture 后再决定是否统一，不能顺便悄悄改动。
- lvguo 的 `MiniReelDevice` 播放身份有独立缓存与空响应刷新/重新注册路径；OpenHongguo 当前复用同一持久化匿名 `DeviceProfile` 并针对 110001 做有界轮换。这些生命周期差异值得独立审计，但尚无证据证明它们就是用户遇到 110001 的根因。
- OpenHongguo 当前 Dynamic CI 先有一次 gofmt 失败（run [#47265405791](https://github.com/xiaobei206/openhongguo/actions/runs/47265405791)，只失败于 `internal/protocol/parse_test.go` 格式门禁）；已提交 `b77982b` 修正，修正后精确 SHA CI 状态必须重新查询，不能引用前一轮失败或更早的绿灯作为通过证据。

### 身份生命周期差异（独立任务，不混入 Dynamic request builder）

lvguo 使用专用的 `MiniReelDevice` 播放身份缓存；播放 route 返回空响应时，可强制重新获取/注册该身份并重试该 route。OpenHongguo 当前把目录和播放请求都放在同一个持久化匿名 `DeviceProfile` 上，播放 `ErrAnonymousLimited`（所有当前路由尝试结束后）或播放业务码 `110001` 会触发 bounded `withFreshDevice` profile rotation，再从 VideoTab 开始重试整条路线。它与 Green 的 route-local playback identity refresh 不是同一种机制，也没有证据证明它就是 110001 的根因。

Core 后续应作为独立兼容切片研究 `MiniReelDevice` 的注册 endpoint、字段、有效期、刷新触发、并发去重和持久化。若确认对 Core 有益，可在 device/playback port 边界设计独立的 playback identity state；不得简单把它覆写到通用 catalog device profile，也不得无界地每条 route 注册新身份。该切片需要专用 fake-server/fixture 与并发、空响应、失败回滚和预算测试。

## 4. Beixiaoguo Core 迁移实施状态（截至 2026-12-04）

本轮已完成首轮可自动化迁移，代码与测试均在 Core main；下列状态只描述已提交的实现和对应自动化证据，不替代线上、设备或独立审核。

1. **协议 builder — DONE**：增加私有 `dynamic_v5` route，独立请求目标 `/novel/player/multi_video_model/player/v1/`，POST + gzip；Dynamic body 使用 `dr_scene=player`、`biz_param.caller_scene=player`、`mixed_video_id_map["1"]=[vid]`，不包含顶层 `video_id` / `content_type`。旧 Multi builder 未被改写。
2. **请求契约 fixture — PARTIAL**：builder test 已断言准确 path、POST、V5 signing mode、ordered query、gzip headers/body 和关键 JSON 字段。当前尚无使用真实 `V103PlaybackProtocol` 与 fake RoundTripper 的完整 client test，证明整个 resolver 通过前序失败后向 Dynamic 发起已签名请求；path 与 digest 输入的区别仍按“path 是 request target、V5 digest 使用有序 query + gzip body”处理。
3. **响应 adapter — DONE（基础分组）**：优先匹配 `data["1"][vid]`，并保留 `1004`、`video_model_data`、direct episode-key 兼容；当较早 group 没有请求 episode 时继续检查后续 group。builder/parser tests 已覆盖 Dynamic group 优先级与 unmatched group fallback。
4. **路线协调 — DONE（首轮）**：路线顺序为 `VideoTab → Single → Dynamic → 既有 Multi → Legacy`；Dynamic 最大一次尝试，不删除旧 Multi/Legacy。resolver fake-protocol tests 覆盖 VideoTab/Single 不可用后进入 Dynamic 并在成功时短路旧 routes。
5. **FailureClassifier / budget — 自动化矩阵已覆盖（独立 review pending）**：Dynamic 复用 Core 既有 V5 signing、请求计数、预算和分类器边界，单 route attempt 为 1。当前 `playback_v103_test.go` 已对 Dynamic 覆盖 401/403/429/503 terminal status、empty HTTP 200、malformed group、shared budget、caller cancel 与 timeout 的 route-specific fake-transport tests；这只证明 Core 本地分类与协调行为，不证明线上服务响应分类正确。
6. **DRM 不变量 — representation 归属自动化已覆盖（完整解密仍 pending）**：Dynamic E2E fake transport 返回两条受保护 representation，测试确认两条 KeyMaterial 分别保留，并验证选择 1080p 后 `PlaybackSelection.KeyMaterial()` 只暴露该选中流对应的 wrapped key。该测试不证明 Spade 解包/密钥推导覆盖所有版本或授权媒体实际解密。
7. **诊断与绑定 — DONE（API 边界）**：Dynamic route 标识为包内私有值，不增加公开 Go/mobile API；继续由 Core 统一负责诊断/脱敏与移动绑定，不增加 Dynamic 专用 platform API。尚需在真实 Dynamic client 集成测试中一并断言诊断 route/failure。
8. **CI — DONE（自动化层）**：精确代码 SHA `8b7088364daacafe953ed425dd615e77881c0337` 的 Go run #47267711837（Go 1.26/1.27）与 Mobile run #47267711996（Android AAR、iOS XCFramework、artifact re-verification）全部 success。中间 SHA 的 gofmt/旧 fixture 失败已经在后续 commit 修复，不能引用旧 SHA 作为通过证据。

本轮代码提交链：`60fdb9e4a8e6d51a38b8ebdc73d4b85b4b1a1b59` → `2ee7b9e54bcb0c62433d74f0dd948e4fe0e92490` → `84990b7090a095816d69d669dfc4c495962095db` → `8b7088364daacafe953ed425dd615e77881c0337`。未在本地执行 Go 测试；自动化通过证据来自精确 SHA GitHub Actions。不存在本轮线上服务、真实匿名身份、授权媒体、DRM 实际解密或 Android/iOS/TV 实机验证的结论。

后续应先补真实 V103 Dynamic fake-transport client 链路和 route-specific error/DRM fixture，再开展 Legacy Multi body 差异、playback identity lifecycle 的独立审计；不要将这些后续范围混入已通过的首轮 Dynamic builder/parser/route 结论。

## 5. 建议的 Core 测试矩阵

- Body: exact endpoint, gzip JSON semantics, no top-level single-request fields, correct `"1"` map.
- Signing: actual path + compressed bytes; request gets fresh ticket/signature; no signature leakage to logs.
- Parsing: `1`, `1004`, direct episode key, malformed map, missing episode, string/object model, protected model.
- Routing: VideoTab success short-circuits; Single failure reaches Dynamic; Dynamic success stops; Dynamic fallback reaches prior Multi/Legacy; non-fallback errors stop.
- Boundaries: cancellation at each route, empty 200, 404/405, 5xx/transient, 401/403, 429/business rate limit, request budget exhaustion.
- DRM: per-stream KeyMaterial remains paired after route selection; no cross-route key merge.
- Compatibility: existing single, old Multi and Legacy fixtures remain green.

## 6. 来源与许可证边界

- 参考源代码仓库声明 GPL-3.0。该文档只记录可观察的协议契约与迁移提示，不授权复制其源代码。
- OpenHongguo 与 Core 均应独立实现 wire-equivalent behavior；不得把 lvguo-core 作为运行时依赖或直接照搬 Rust 内部架构。
- 本文是 source-informed compatibility guidance，不证明红果当前线上服务一定接受请求，也不证明真实媒体/DRM/设备播放成功。

## 7. 双向文档入口

- OpenHongguo 当前实现与长期吸收记录：<https://github.com/xiaobei206/openhongguo/blob/main/docs/lvguo-core-absorption-2026-12-04.md>
- OpenHongguo 当前 Dynamic request builder：<https://github.com/xiaobei206/openhongguo/blob/main/internal/protocol/playback_v5.go>
- OpenHongguo 当前 route coordinator/parser：<https://github.com/xiaobei206/openhongguo/blob/main/sdk/media.go>、<https://github.com/xiaobei206/openhongguo/blob/main/internal/protocol/parse.go>
- 本 Core 兼容目录：[COMPATIBILITY.md](../COMPATIBILITY.md)；当前交接：[HANDOFF.md](../HANDOFF.md)；持续开发规程：[GPT_HANDOFF_PROMPT.md](../GPT_HANDOFF_PROMPT.md)
