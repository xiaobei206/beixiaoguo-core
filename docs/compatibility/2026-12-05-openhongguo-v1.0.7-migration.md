# OpenHongguo v1.0.7 → Beixiaoguo Core 兼容迁移矩阵

- 核对日期：2026-12-05
- 上游目标：OpenHongguo Release v1.0.7
- 上游源码 SHA：d4080728a1ee077ac776314e3a33b9d9b39b1146
- 本文对照的 Core source/test SHA：9bf57a37daa209d46578e43069c25bb9c5cce14b
- 精确 SHA Go CI：[run #47547480117](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47547480117) completed/success
- 精确 SHA Mobile CI：[run #47547480122](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47547480122) completed/success，Android、iOS 与 paired artifact verifier 均通过
- 此矩阵只记录源码、fixture、CI 与绑定构建事实，不代表真实上游服务、受保护媒体/DRM、消费者应用或实体设备验收。

## 1. 当前结论

Core 已补齐主要 v1.0.7 可自动化兼容功能：endpoint-specific signer-family routing、Series/Batch/ShortRank/Danmaku 的限定 V5 主备 host fallback、Series/Batch 的限定 legacy POST fallback、Danmaku API 与双端 JSON façade、原子设备 profile replacement，以及有界的 MiniReel shared-profile recovery。当前 source/test SHA 上 Go 与双平台 bindings CI 全部通过。

仍不能标记为“完全验收”：独立 SignRequestV3 oracle、真实 Passport/上游服务接受、授权媒体/DRM 与持续播放、独立 M2/M3/M4 review、M5 消费端集成、低资源设备和 Android/iOS/TV 实机验收及 release/legal gates 均保持 PENDING。

## 2. 功能矩阵

| 区域 | OpenHongguo v1.0.7 目标行为 | Core 当前状态（9bf57a3） | 尚存限制 |
|---|---|---|---|
| Endpoint signer families | 按 endpoint family 区分 legacy GET、legacy POST、Search Suggest mobile SignV3GET、Mobile V5 | 显式路径/家族 dispatch；Series detail/Batch/ShortRank/Danmaku 使用 Mobile V5；其它端点保持对应 legacy family | source-level tests 不等价于独立签名黄金向量或真实服务接受 |
| Series detail / Series batch | V5 query/header profile；限定 api5→api3 backup；适用失败时可退到 legacy POST | host fallback 与 legacy POST fallback 有范围限制，重试 request 每次重建/重签并共用操作 budget/context | 自定义 origin 不得跳到内置生产 api3；auth/rate-limit/取消等终止 |
| ShortRank | Mobile V5 + 有界 api5→api3 fallback | 已实现；无 legacy POST fallback | 仅允许映射的端点使用 backup |
| Danmaku | V5、时间窗口分页、服务端 cursor、duration fallback、必要时 api5→api3 backup | Client.ListDanmaku、bounded parser、episode-bound opaque cursor、duration cache/fallback、移动端 JSON envelope 与主备 host policy 已实现 | 线上数据语义和持续播放/显示仍需获授权环境验收 |
| Playback routes | Dynamic/Multi/VideoTab、VideoTab B→A、诊断和 per-stream KeyMaterial | 已实现并保留 Core 特有的 no-scene Multi 与 VideoTab-first 策略 | 不表示 DRM 已解密或播放器已接受 KeyMaterial |
| MiniReel identity | 独立 Passport identity、2h cache、generation-aware refresh，同 route refresh/retry；失败后有限 shared-profile reset | 独立 identity 与 route-local retry 已实现；新加最多一次的 shared-profile recovery；成功注册后原子保存，再跑一次完整 bounded resolve | 只在 route-local identity refresh 确实换代后仍被拒绝/空响应且预算充足时触发；线上 110001 因果尚未验证 |
| Anonymous profile lifecycle | 注册/替换失败时保留旧 profile | ReplaceDeviceProfile staged register→validate→atomic Save；失败保留旧档案；清除 activation 与 MiniReel cache；Mobile façade 返回新 profile_json | façade 应用层须把 profile JSON 保存在加密/私有的原子存储中 |
| Resource limits | 所有请求、缓存、body 和重试都有边界 | 每 resolve 最多 1 次 shared-profile replacement；默认请求预算 43；不足 22 个剩余额度时不启动恢复 | 真实低内存/旧设备开销仍待实测 |

## 3. Signer family 与 host policy

签名策略是 endpoint-specific，不能把所有 GET 统一改成 SignV3 或把所有 POST 统一改成同一族。Core 当前的映射如下：

| Endpoint family | Core signing behavior |
|---|---|
| Search / Discover / cell-change / SearchCue / HotSearch / NewReleases / classic rank / Person profile | Legacy GET |
| Search Suggest | Dedicated mobile SignV3GET allowlist |
| Series detail / Series batch / ShortRank / Danmaku | Mapped Mobile V5 builders and signer |
| Album detail / Person works / ShortFilter | Legacy POST |
| Playback Single / Dynamic / Multi / VideoTab | Endpoint-specific Mobile V5; Core retains its own route order and VideoTab B→A policy |

V5 api5→api3 fallback only applies to explicitly mapped endpoints and the built-in production primary origin. Custom API origins and test hosts do not fall through to a production backup host. Host retries rebuild and re-sign requests and use the same caller context and operation budget. Authentication/rate-limit/cancellation and non-eligible failures remain terminal. Series detail and Series batch have one additional, narrow legacy POST fallback for empty 2xx, service code 101116, or HTTP 404/405, and that fallback stays on the configured origin.

## 4. Danmaku façade contract

The Go API exposes ListDanmaku(ctx, seriesID, episodeID, DanmakuOptions). Options include an opaque continuation cursor, start time and page size. Pages return a normalized timed-comment model, next cursor/has-more state and the window bounds. Cursor encoding is versioned, bounded and tied to series/episode/duration so a cursor cannot silently continue a different episode. The parser limits response body and item/text/identifier sizes; duration resolution uses known series metadata where available and a bounded fallback otherwise. The mobile façade exposes the same semantics through JSON and does not expose account identity fields.

## 5. Safe shared-profile recovery

A playback resolve uses a single shared request budget. Only after an actual route-local MiniReel identity refresh changes the identity generation and the retry still fails as a device rejection (or final empty result) may Core attempt a shared-profile reset. It registers a fresh anonymous identity first, validates required identifiers, and atomically saves only the finished profile. A failed registration, invalid response, save failure or canceled operation leaves the previously stored profile untouched. After successful replacement, stale activation and MiniReel identity caches are invalidated while the client is open, and Core makes at most one full bounded retry.

The default budget is 43 exchanges: at most 21 in the first pass, one registration exchange, then at most 21 in the next pass. If the remaining budget is below 22 before replacement, Core skips the reset and preserves the original playback error. Concurrent playback failures compare a profile generation so they do not independently register multiple replacement profiles. The mobile API ReplaceDeviceProfile() returns the committed snapshot for encrypted app-side persistence; ResetProfile() remains the explicit destructive user reset.

## 6. Automated verification and external gates

On source/test SHA 9bf57a37daa209d46578e43069c25bb9c5cce14b:

- Go CI [#47547480117](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47547480117): Go 1.26 job #145759274432 and Go 1.27 job #145759274720 passed formatting, vet, tests, race tests, package build, near-limit parser benchmark, heap-profile capture and evidence upload. Go 1.27 API baseline passed; Go 1.26 API-baseline step was skipped by matrix policy.
- Mobile bindings CI [#47547480122](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47547480122): Android AAR #145759370936, iOS device+simulator XCFramework #145759370646 and paired artifact verifier #145759920800 passed. Artifact IDs: Android #15943687899; iOS #15944452077.
- No local Go command was run because this session has no mounted repository worktree/toolchain. No live upstream acceptance, independent SignRequestV3 oracle, authorized DRM/media, consumer-app integration, low-resource measurements or physical-device tests are claimed.

Next executable task is one finite M2 parser close-out on remaining rank-row/discover/full-tree or RawMessage parsers, followed by independent M2/M3/M4 review against a fixed SHA. M5, root LICENSE/legal sign-off, live authorized media/DRM, Android/iOS/TV acceptance and explicit release authorization remain PENDING. No stable tag or Release was created or authorized.
