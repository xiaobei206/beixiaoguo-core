# Dynamic 播放路线：lvguo 行为吸收与 Core 迁移说明

- 日期：2026-12-04
- 参考仓库：<https://github.com/Amor5207/lvguo-core>
- 参考分支/commit：`main` / `faa878c3c781b830c0781114751e5bb0f8dbbcdc`
- 参考代码：`core/src/upstream/content.rs`、`core/src/config.rs`
- OpenHongguo 实现：<https://github.com/xiaobei206/openhongguo>
- OpenHongguo 吸收记录：<https://github.com/xiaobei206/openhongguo/blob/main/docs/lvguo-core-absorption-2026-12-04.md>
- OpenHongguo Dynamic route 源码提交：`b978dad`、`8a2d0f8`、`a71e69f`；请求/解析/签名测试：`310bc46`、`7f4db3e`、`2fe1e19`，gofmt 修正：`b77982b`
- Core 状态：**已建立迁移说明，Core 自身 Dynamic endpoint adapter 尚未实现**。不得把 OpenHongguo 的实现误记为 Core 已完成。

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

## 4. Beixiaoguo Core 迁移实施顺序

Core 已有 M3 播放协调器、Route/Failure 分类、每次操作请求预算、诊断和逐 Stream KeyMaterial 隔离约束。迁移时要复用这些设计，不要照搬 Green Rust 的缓存、架构或全局状态。

1. **协议 builder**：增加独立 Dynamic endpoint 路由和 request builder。对真实 endpoint path 与最终 gzip body 调用现有 V5 signer；禁止签错 path、签压缩前 JSON 或复用其它 route 的签名结果。
2. **请求契约 fixture**：解压测试检查 Dynamic 必须包含 `dr_scene`、`caller_scene` 与 `mixed_video_id_map["1"])，不得包含顶层 `video_id` / `content_type`；请求发送测试分别检查 POST 的准确 URL path、query 参数顺序、Content-Encoding 和 gzip body 字节；V5 签名输入检查 query/body（不要错误地把 URL path 当作 digest 输入），并检查共享匿名设备字段和敏感值脱敏。
3. **响应 adapter**：支持 `data["1"][vid]`，并保留已有 `1004`、直接 key 与 Legacy envelope；fixture 覆盖 object/string `video_model`、缺失 episode、畸形 group、空 data、错误 code。
4. **路线协调**：在 Core 已确定的 video_tab 与 single 后插入 Dynamic，再尝试兼容 Multi/Legacy。不要为了与 Green 顺序相同删除已有可用 route，任何路线移位都要写回归测试。
5. **FailureClassifier / budget**：只在明确可降级的错误上进入下一路由；auth、rate-limit、签名失败、取消和超时要符合 Core 已有语义。每条 route 与重试都必须计入总请求预算，不允许无界重试或并发跑全路线。
6. **DRM 不变量**：Dynamic 与其它 route 返回的受保护 streams 仍须将各自 KeyMaterial 绑定到对应 Stream。不能因 envelope 相同就把不同响应/身份的 KeyMaterial 混入一个 Playback；遵循 Core 当前 per-stream protected material 设计。
7. **诊断与绑定**：诊断可记录 route、stage、failure kind、HTTP status、请求计数，不得输出完整 URL query、签名、token、设备 ID 或 KeyMaterial。Go、Android、iOS 公共行为保持一致，不为 Dynamic 单独暴露平台 API。
8. **验证层级**：本地 fixture/fake transport、双 Go CI、AAR/XCFramework CI、线上授权服务验证、消费端集成和真实 Android/iOS/TV 实机必须分别记录。前几项通过不得写成实机播放通过。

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
