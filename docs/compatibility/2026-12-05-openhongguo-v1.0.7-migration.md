# OpenHongguo v1.0.7 → Beixiaoguo Core 兼容迁移矩阵

- 核对日期：2026-12-05
- 上游目标：OpenHongguo Release v1.0.7
- 上游源码 SHA：`d4080728a1ee077ac776314e3a33b9d9b39b1146`
- 上游发布时间：2026-12-04 07:27:39 UTC
- 上游 Go CI [#47289373380](https://github.com/xiaobei206/openhongguo/actions/runs/47289373380) 与 Release workflow [#47289377170](https://github.com/xiaobei206/openhongguo/actions/runs/47289377170) 均 completed/success
- v1.0.3 → v1.0.7 compare：199 commits、55 changed files
- Core 对照源码/测试 SHA：`a506af6e6d3bd3dc61c03689ad4272946abb2fb3`
- 本文是固定 tag/commit 的源码级行为对照，不代表线上验收、独立审核或实体设备验收。

## 1. 结论

**Core 仍未完整追平 v1.0.7。** 截至 source/test SHA `a506af6e6d3bd3dc61c03689ad4272946abb2fb3`，endpoint 签名家族映射已实现；Series detail、Series batch、ShortRank 的 bounded api5→api3 failover 已实现，Series/Batch 的限定失败 legacy POST fallback 也已实现并通过固定 SHA Go/Mobile CI。Danmaku API 仍缺失，MiniReel 最终回退与安全 profile replacement 仍需核对。

v1.0.3 保留为 Core 启动时的历史回归基线，以及维护者曾在 Android/iOS 实机验证的版本；当前开发对照目标更新为 v1.0.7。

## 2. 版本演进对照

| 上游版本 | OpenHongguo 行为变化 | Core 当前状态 | 结论 |
|---|---|---|---|
| v1.0.4 | 匿名设备/播放恢复行为与失败边界完善 | Core 已有注册/激活/heartbeat、device lock、播放身份隔离和 route-local refresh | 主体能力具备，按 endpoint 核对，不重复开发 |
| v1.0.5 | 串行化懒注册；设备替换失败时保留旧 profile | Core 注册/激活已串行化；DeleteProfile 是删除，不等价于安全替换/失败回滚 | 部分对齐，评估原子 Reset/Replace API |
| v1.0.6 | Series/Rank/Danmaku 等特定端点切换 Mobile V5；指定端点 api5 primary→api3 backup；增加 Danmaku | 签名家族映射已完成；Series/Batch/ShortRank 的 bounded api5→api3 fallback 已实现；Danmaku API 尚无 | Danmaku 是当前主要用户可见能力缺口 |
| v1.0.7 | MiniReel 独立 Passport 身份、2h cache、generation-aware refresh；空响应/110001 同 route refresh/retry，失败后有限回退 shared-profile reset | Core 已有独立 2h identity cache、Passport provider、generation-aware single-flight、同 route 一次 refresh/retry、catalog identity isolation；最终 shared-profile fallback 需核对 | 主体已迁移，剩余部分有界补齐 |

## 3. P0：Endpoint-specific signer family 对齐

OpenHongguo v1.0.7 的实际签名矩阵不是“所有目录 GET 都是 V3”或“所有 POST 都是 V3”：

| Endpoint family | OpenHongguo v1.0.7 | Core 当前（source/test SHA a506af6） | 动作 |
|---|---|---|---|
| Search / Discover / cell-change / SearchCue / HotSearch / NewReleases / classic rank / Person profile | legacy signGET | `V103Signer` 显式路由至独立 `SignLegacyRequest`；Search/SearchCue/classic-rank 代表性 dispatch 有测试 | family mapping 已实现；继续补充逐 path coverage |
| Search Suggest | mobile SignV3GET | 仅 Search Suggest path 路由到独立 `SignRequestV3`；与 legacy GET 明确区分 | family mapping 已实现；保持 Suggest-only allowlist |
| Series detail / Series batch | Mobile V5；api5→api3 bounded host fallback；限定失败类别可 legacy POST fallback | builder 使用 V5 7.4.3.32 profile/ROM；每个 host 重建并重签；随后仅在空 2xx、101116、404/405 时走同一 configured-origin legacy POST；测试覆盖 custom origin、预算和 auth/rate-limit terminal | 已实现并通过 source/test SHA a506af6 的 Go/Mobile CI；不代表 live 服务验收 |
| ShortRank | Mobile V5 + api5→api3 fallback | V5 query/ROM profile 与 signer dispatch 已有；仅 production-default origin 可触发一次 api5→api3，换 host 后重新构建/签名；无 legacy POST fallback | 已实现并通过 source/test SHA a506af6 的 Go/Mobile CI |
| Classic ranking rows | legacy signGET | 仍使用 legacy GET；通过普通 cell / `ts` 与共享 rank-cells path 上的 ShortRank V5 分流 | family mapping 已实现；保持路径分流回归 |
| Danmaku | Mobile V5 + api5→api3 fallback | Core 无对应 API/path | P1：新增 API/parser |
| Album detail / Person works / ShortFilter | legacy signPOST | `V103Signer` 显式路由至独立 legacy POST 签名家族 | family mapping 已实现；补充端点回归覆盖 |
| Playback Single / Dynamic / Multi / VideoTab | endpoint-specific Mobile V5 | Core 已有 V5 signer、VideoTab B→A、Dynamic、Multi/no-scene Multi | 主体已实现，保留 Core 额外路线 |

**2026-12-05 implementation update:** endpoint-to-signer-family dispatch, bounded api5→api3 fallback for Series detail/Batch/ShortRank, and narrow legacy POST fallback for Series detail/Batch are implemented on source/test SHA `a506af6e6d3bd3dc61c03689ad4272946abb2fb3`. Exact-SHA Go CI [#47541714823](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47541714823) passed both Go 1.26 and 1.27 jobs; exact-SHA Mobile CI [#47541714766](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47541714766) passed Android, iOS device+simulator and paired artifact verification. Danmaku remains open. These are source/test/build results only; no live upstream acceptance or DRM/device validation is claimed.


### P0 验收

1. 建立 endpoint→signer family allowlist：legacy GET、legacy POST、mobile SignV3GET、Mobile V5。
2. 每个 family 固定 query 顺序、timestamp/ticket、body bytes、nil/empty 语义和 signature headers 测试。
3. mobile SignV3GET 只用于 v1.0.7 明确确认的 Suggest 路线；其他路径需 pinned source 证据。
4. Series、SeriesBatch、ShortRank 使用 V5；Series/Batch fallback 仅允许明确可恢复失败。
5. Album、Person works、ShortFilter 使用 legacy POST；Search/Discover/Classic rank/Person profile 使用 legacy GET。
6. 401/403、429、签名/参数错误、取消和预算耗尽均终止；重试计入同一 operation budget。
7. 不用 Core 自身输出构造签名黄金向量；source-level mapping 与真实服务接受度分开报告。

## 4. P1：指定 V5 endpoint 的 api5→api3 bounded fallback

OpenHongguo v1.0.7 的 `v5RequestWithBackup` 仅用于明确映射的 V5 endpoint，api5 primary、api3 backup，切换 host 后重新签名；这不是通用 HTTP fallback。截至 source/test SHA `a506af6e6d3bd3dc61c03689ad4272946abb2fb3`，Core 已将此策略实现到 Series detail、Series batch、ShortRank，VideoTab B→A 仍是独立策略，Danmaku 尚未接入。

默认生产 origin 才启用内置 api3 backup，自定义 origin/fixture host 不得跳转生产域名。host retry 对 transport/timeout、HTTP 5xx、空 2xx 和明确 transient code 101116 最多尝试一次 api3；auth/rate-limit/其他错误和 caller cancellation 终止。每次 host attempt 都重建/重签，并复用单个 operation budget/context。Series/Batch 在 host policy 完成后，仅对空 2xx、101116、404/405 允许一次 legacy POST fallback；该 fallback 保持配置的 API origin，不把自定义 origin 改写为生产域名。所有重试类别均有 fixture transport regressions，但没有 live service acceptance 证据。

验收覆盖 primary success、eligible failure→backup success、both fail、每 host fresh signature、auth/rate-limit/cancel terminal、custom origin fail-closed、budget exhaustion 和脱敏诊断。

## 5. P1：Danmaku API

v1.0.7 已有 ListDanmaku：支持时间范围、分页 cursor、duration fallback、parser 和 V5 host fallback。Core 目前无 Danmaku API，是明确的用户可见能力缺口。

Core 应提供平台无关的 Client.ListDanmaku(ctx, seriesID, episodeID, options)，使用版本化/限长并绑定 episode 与 duration 的 opaque cursor；返回跨平台一致的基础弹幕模型；复用 operation budget、bounded response body、transport policy 和 diagnostics；Android/iOS façade 通过 JSON envelope 暴露同一语义。

验收覆盖首屏/续页/空页/结束、cursor episode mismatch、duration 缺失 fallback、畸形记录、超大响应、重复 cursor、取消/超时、V5 host fallback、日志脱敏和双端 façade 一致性。

## 6. P2：MiniReel 最终回退与安全 profile 替换

Core 已有独立 Client-owned 2h identity cache、Passport TT-data exchange、MiniReel Gorgon、generation-aware single-flight、route-local empty/110001 refresh/retry、shared request budget 和 catalog ProfileStore 隔离。不要重复开发这些主体。

待办：确认 v1.0.7 中同 route retry 失败后 bounded shared-profile reset 的实际边界；若实现，保证 profile 保存失败/注册失败时旧 profile 仍可用。Core DeleteProfile 不等价于安全设备替换；如消费者需要，增加原子 Reset/Replace：先取得并验证替代 profile，再保存新 profile，失败时旧 profile 可用。取消、并发失败和 budget exhausted 不可留下半空 profile。MiniReel identity 永不写回 catalog ProfileStore。

真实 Passport 服务接受、110001 实际触发因果、授权 DRM 解密、持续播放和实体设备测试是独立外部门禁。

## 7. 已经跟上的部分（不重复开发）

- Dynamic request/response adapter 和 route order 已实现；Core 还保留 no-scene Multi 兼容 route。
- VideoTab-first、B→A 专用 host policy、结构化脱敏诊断、共享播放 request budget 已实现并有 fake transport coverage。
- MiniReel 独立 identity 主体已实现：2h generation-aware cache、Passport provider/exchange、同 route 最多一次 refresh/retry。
- per-stream KeyMaterial ownership 与 Dynamic multi-representation selection tests 已覆盖。
- 普通设备注册/激活/heartbeat 与播放身份具有独立生命周期边界。

以上仅表示源码/自动化覆盖存在，不代表真实上游、授权媒体/DRM 或实机验收通过。

## 8. 开发顺序

1. P1 Danmaku API/parser/cursor-time pagination + Android/iOS JSON façade，按 pinned v1.0.7 源码做逐接口迁移。
2. P2 MiniReel final fallback / safe profile replacement。
3. P3 有边界关闭 M2 parser 收尾，并对固定 SHA 进行独立 M2/M3/M4 review。
4. Core API 稳定后再进入独立 Android 消费端 M5；未经授权不跨仓修改。

不复制 OpenHongguo 源码、不引入运行时依赖。本迁移计划不授权创建 stable tag/Release。