# M3 播放路线与 DRM 兼容研究（2026-12-03）

## 1. 范围、版本与证据来源

本记录用于 M3 第一版实现，不声称已经适配红果线上 endpoint。

### 稳定行为基线

仓库：https://github.com/xiaobei206/openhongguo  
Tag：`v1.0.3`

本次检查的关键文件与 Git blob SHA：

| 文件 | Blob SHA | 核查用途 |
|---|---|---|
| `sdk/media.go` | `a689928eb3ddf8288d9d047395d1778bc4bc09cd` | 路线、重试、fallback 调用及设备激活 |
| `sdk/model/media.go` | `8cf70284193dc12aabffb6b8c2a58a72628fdcba` | Playback/Stream/Protected/KeyMaterial 语义 |
| `internal/protocol/parse.go` | `16386a652a2a4ee53393010f28936535e6624f87` | 原始播放响应解析、spade_a 提取、stream 字段 |
| `internal/protocol/playback_v5.go` | `84f8ed34ab1b6ed814b03f89b81c264559cfdbb7` | V5 请求和 video_tab query |
| `internal/protocol/playback_fallback.go` | `a61ffec8464a30616e90d458b303677510437333` | fallback URL host/query 安全处理 |
| `internal/drm/spade.go` | `d7ba26ad26f18045296bf83d12ca1c3ec8faede5` | Base64 wrapped key 的本地派生算法 |

旧仓库测试亦检查了 `sdk/playback_fallback_test.go`、`internal/protocol/playback_v5_test.go`、`internal/protocol/playback_fallback_test.go` 和 `internal/drm/spade_test.go`。

### 外部兼容研究

仓库：https://github.com/Amor5207/lvguo-core  
当前检查的 main SHA：`98e13a601012d70a87ef0aaf409e4c25f727148d`  
仓库元数据标记 License 为 GPL-3.0；本项目未复制其源码，也未加入运行时依赖。

| 精确 commit | 提交时间（UTC） | 本次核查的改动线索 |
|---|---|---|
| `59c02cc19c07a6aa740c02cd7a64e213ef75e6c8` | 2026-12-02 05:56 | core v1.1.7：引入 single episode route，并调整播放路线实现及 Legacy 签名处理 |
| `1b02b38efa2c49045174a863134c60c0ec9d6dbf` | 2026-12-02 08:00 | core v1.1.8：将 videotab single playback 提到优先位置 |
| `98e13a601012d70a87ef0aaf409e4c25f727148d` | 2026-12-02 09:13 | core v1.1.9 / v3.1.10：签名/profile 修正及 Android TV 播放兼容方向的修复 |

上述外部提交是公开修复情报，不构成协议根因证据；它们的 route priority 不覆盖本项目已明确的 v1.0.3 行为约束。

## 2. 观察事实（Observed）

1. v1.0.3 的路线顺序是 `single V5 → multi V5 → video_tab → legacy`。
2. V5 single/multi 在 HTTP 成功但空 Body 时最多请求两次，中间 context-aware 等待 300ms。鉴权、签名、限流或其他非空错误不会仅因为“可能能恢复”而重试。
3. video_tab 是 bodyless GET，但 V5 signer 输入为非 nil 的 `[]byte{}`；nil 与空切片产生不同签名输入。若 apiOrigin 是默认地址，旧实现有特定备用 host；仅空响应或 404/405 走备用 host，其他错误立即停止。
4. Legacy 路线使用独立 Argus/Ladon 签名家族，不能默认通过 V5 `Signer` 重新签一遍。
5. fallback_api 变体顺序固定为：
   - `codec_type=1&force_codec=h264`
   - `codec_type=1`
   - `codec_type=3`
   - `codec_type=0&force_codec=h264`
   - 空变体
6. 旧 `parsePlaybackWithFallback` 在主模型有流时仍调用 fallback_api；如果备用模型也成功，`mergePlaybackModels` 会把 streams 合并回一个模型，而旧 Playback 只有一份 KeyMaterial。
7. 旧 Playback 的 Protected 汇总语义是“所有 streams 均受保护”；单条 Stream.Protected 独立表达该流。混合流时 Playback.Protected 为 false。
8. 旧 `spade.Derive` 对 `spade_a` 做 TrimSpace + Base64 解码后，还要执行专门 marker/tag/scramble/key-version 派生；Base64 可解码不等于密钥已还原。
9. 旧 fallback URL validator 限制 HTTPS 与 fqnovel.com/snssdk.com 域名体系，并只替换 codec_type/force_codec，保留其它 query 原始片段。

## 3. 差异判断（Fact / Inference / Not Verified）

### 已验证代码事实
- fallback 无条件调用、单个 Playback.KeyMaterial 与跨源 merge 风险存在于所检查的旧源码路径。
- v1.0.3 的重试条件和路线顺序如上。
- lvguo-core 在上述精确 commit 中调整过 single/videotab route priority 和签名/profile/TV 兼容相关代码。

### 代码推断（不是线上故障结论）
- 在主模型已有可播放流时继续 fallback 会产生不必要的网络请求、增加延迟与被限流概率。
- 跨来源 stream merge 只有在 URL、codec、加密方案、wrapped key/KID 和内容密钥语义一致时才可能安全；旧模型只有一份 KeyMaterial，不能从“同一集/同清晰度”推断这些上下文相同。
- V5 和 Legacy 的签名家族不同，统一 signer 可能改变已验证请求语义。

### 尚未验证
- 当前红果真实服务对 404/405、HTTP 2xx 业务失败码、fallback 变体错误的全部业务语义。
- 当前版本真实 single/multi/video_tab/Legacy 的请求字段、Header、签名向量、设备参数和返回 schema。
- 当前设备/分辨率下各 stream 是否使用同一 spade_a/KID。
- 本项目尚无实际 Spade unwrap 与真实媒体解密验证。
- lvguo-core 上述修复是否在维护者当前运行设备/协议灰度上适用。

## 4. Beixiaoguo Core 的自主实现

本阶段新 Core 只实现通用编排与数据安全边界：
- 固定保留 v1.0.3 route order，不采纳 lvguo-core 当前不同的 route priority。
- single/multi 空成功响应最多两次；video_tab 第二 host 尝试需 adapter 只在有证据的空/404/405 情况启动；Legacy 一次。
- 401/403、429、5xx、签名失败、取消、超时、budget 与设备拒绝保守终止；404/405 必须由 adapter 提供 route/variant-specific evidence 才能降级。
- 默认播放预算 16：全新身份最多包含设备注册 1 + 首次 heartbeat 1 + activation 1；播放路线 video_tab 2 + single 2 + Dynamic 1 + multi 2 + legacy 1；fallback 全局 5。路线最大尝试数从 V103 adapter 读取并由回归测试校验，防止新增路由后默认预算低于最坏情况。它使用现有 Client requestBudget 传递、并发槽位和响应体限制，不创建无界请求。
- fallback 仅在 primary 无兼容流或解析/校验失败时进入；备用成功后替换原 candidate，不合并不同响应的 streams。
- KeyMaterial 私有化并按 stream 绑定；不进入普通 JSON、默认格式化或诊断。明文/加密混合情况独立表达。当前只校验 Base64 包装 envelope 的边界，不声称已实现 Spade 派生。
- V5 使用既有 Core Signer；Legacy adapter 必须构造自己的预签名请求。video_tab signing body override 专用于 bodyless GET + non-nil empty signer input。
- URL fallback 只允许受信 host，并按白名单 variant 替换 codec selector，保留其它 raw query。

## 5. 测试与证据范围

新增 `playback_test.go` 使用本地 fake protocol/transport 覆盖路线顺序、早停、请求预算、fallback 变体全局上限、HTTP 分类、取消/超时、codec 过滤、混合 DRM 流、独立 KeyMaterial、脱敏和签名-body 约束。新增 `testdata/m3/playback-candidate-clear.json` 是**归一化 candidate DTO** fixture，并非红果原始响应。

在当前提交 SHA 的 GitHub Actions 成功前，不写 CI pass。没有真实服务、Android/iOS 设备或媒体解码/解密测试时，均标记 Not Verified。当前 adapter 只是接口，尚无线上协议实现。

## 6. 外部代码与许可边界

本项目没有复制 lvguo-core 源码、目录结构或依赖；GPL-3.0 仓库只被作为公开研究来源。没有把 lvguo 修复描述为已迁移的代码补丁。若未来拟移植任何实现，应先进行单独许可证/NOTICE 决策并取得维护者批准。
## 7. v1.0.3 playback adapter 与媒体密钥实现增量

当前 Core 新增 `V103PlaybackProtocol`：
- single V5 `POST /novel/player/video_model/v1/`、multi V5 `POST /novel/player/multi_video_model/v1/` 的 gzip JSON body 与 V5 query profile，使用 Core `V103Signer`。
- video_tab `GET /reading/bookapi/video_tab/video_model/v1/` 不发送 body，但 signer 输入为非 nil empty bytes；默认 host 次序为 `api5-normal-sinfonlineb` 后 `api5-normal-sinfonlinea`。
- Legacy 仍为 `POST /novel/player/video_model/v1/`，按 7.3.9.32 profile 使用独立 `SignPlaybackPOST` Argus/Ladon/Gorgon/Helios/Khronos 安全头，不使用 V5 Medusa。
- parser 读取 `video_model` 字符串/对象、`video_model_data[episodeID]`、video_list map/array、dynamic DASH/audio、主备 URL、过期字段、fallback_api 与 per-stream encryption metadata。
- `internal/v103media` 解码 key_seed URL AES-CBC envelope；Spade `spade_a` derivation 保留公开 v1.0.3 regression vector，按选中 Stream 显式派生，不把 key 提升为 Playback 级共享状态。

### 证据边界

上述实现以 source-inspected v1.0.3 contract 和合成 fixture/公开固定向量为依据。测试没有请求真实红果 endpoint，不会验证当前服务端的灰度字段、设备指纹、签名接受、限流行为、fallback 真实业务语义，也没有下载媒体并执行实际 CENC 解密。不得将本地签名构造成功、Spade key 向量通过或取得 media URL 标记为线上协议通过或设备播放通过。Apache-2.0 的移植代码隔离在 `internal/v103media`，并保留包级 License 和来源记录；未复制 GPL-3.0 `lvguo-core` 的实现。
## 8. V5 primary host 与 rom_version 的源码对照（2026-12-03）

对照固定基线 `openhongguo v1.0.3`：
- `sdk/media.go` 的 single/multi V5 通过配置的 `apiOrigin` 发送；B → A 的备用主机列表只在 `resolveVideoTab` 中构造和遍历。因此 Core 的 `apiOrigins()` 返回 `[B, A]` 是 `video_tab` failover 顺序，不能让 single/multi 直接取 `[0]`。
- `internal/protocol/playback_v5.go` 的 `PlaybackV5Pairs` 和 `VideoTabPairs` 都包含 `rom_version`，其值由 `Device.PlaybackROMVersion()` 提供，并放在 `iid` 前。`sdk/model/device.go` 的规则是显式 `ROMVersion` 优先，否则以 `Build` 追加 `+release-keys`（已有后缀不重复）。
- Core 在 `DeviceDescriptor` 增加可选 `ROMVersion`，实现相同派生规则，不填写具体机型/ROM 常量。`v103PlaybackQueryPairs` 将该字段放入所有 V5 路线的有序签名 query。

修复提交：`e54b3c0cfe5be3d490c8aa77b921e747b5d88e79`；格式修正：`da341dbb67687af85fc2c8894dcace5bea2b1003`。本地测试仅核验与公开固定 tag 源码行为一致，不代表线上服务当前必定接受该请求。

## 9. 主模型解析失败时的 fallback_api 保留

对照固定 `openhongguo v1.0.3` 的 `internal/protocol/playback_fallback.go`：旧实现通过独立 `PlaybackFallbackAPI` 函数先定位 episode entry，再分别检查内嵌 `video_model.fallback_api` 和 entry-level `fallback_api`。这意味着备用地址的提取不依赖主模型是否能形成有效播放流。

Core 初版 parser 则把 `FallbackAPI` 放在主视频模型、时长、expiry 和 streams 都解析通过后才构造的 candidate 中；因此主模型缺少可用 representation 或字段非法时，返回空 candidate + error，既有 `ResolvePlayback` 状态机虽支持 parse failure fallback，但看不到备用地址。

现已改为在主模型解析前初始化 partial candidate，优先保留 entry fallback；主模型解码成功后再补充 nested fallback，并在后续字段/流校验失败时返回该 partial candidate + error。这样可保留 Core 现有安全策略：仅对可降级的 invalid-response/no-compatible-stream 类错误尝试 fallback；非零业务码、429、签名错误、取消、预算耗尽等仍不进入 codec 扇出。

实现提交 `33da77f47aae8612c28496d46c123bcae7ce8880`；完整调用链测试 `c6f05665adc438399ad566cde6ee183f47ccc994`；格式提交 `533c2699d02e5a789d9256bafa60b02218a2ba4e`。Run #97 通过 parser 回归，Run #99 在精确 SHA 上通过 Go 1.26.11/1.27.4 全门禁。测试使用本地 fake transport 与 synthetic response，不是原始线上录包。

## 10. ByteVC2/VVC compatibility and fallback policy

Fixed baseline: `openhongguo v1.0.3` `internal/protocol/parse.go`. The reference parser treats `bytevc2`, `bvc2`, `vvc`, and `h266` as the ByteVC2/VVC family. If a playback response includes any conventional rendition, it filters those representations while retaining H.264, HEVC and ByteVC1; if only ByteVC2/VVC renditions remain, it returns a no-compatible-stream failure so normal route/fallback policy can continue.

Core now applies this policy inside `V103PlaybackProtocol.ParsePlaybackResponse`. Unsupported-only candidates retain `fallback_api` and return `PlaybackFailureNoCompatibleStream`, so the existing bounded resolver can attempt the observed fallback API. A dedicated Core integration test makes the primary single V5 response ByteVC2-only and the fallback response H.264, then verifies the final selected codec is H.264.

Implementation SHA `659417ff81ec2e608901ede30e5c2ae152e36426` passed Actions Run #100; the ByteVC2-only → H.264 end-to-end test SHA `099099882190ac7d4934ab80a664822d4bede87e` passed Run #101 on Go 1.26.11 and 1.27.4, including verify, formatting, vet, tests, race and build.

This matches the fixed v1.0.3 source policy but is not a live device diagnosis. Only a real media response and actual target TV decoder can establish whether this policy fixes the user's audio-only/static-cover symptom. The user has deferred all manual/physical-device verification until code work is complete.
