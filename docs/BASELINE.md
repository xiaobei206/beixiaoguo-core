# 历史起始行为基线：openhongguo v1.0.3

本文件只记录 Core 于 2026-12-03 启动时的历史行为基准，用于回归比较；它不是当前最新兼容目标。

## 当前兼容目标（2026-12-05）

- 当前正式 Release：[v1.0.7](https://github.com/xiaobei206/openhongguo/releases/tag/v1.0.7)，源码 commit `d4080728a1ee077ac776314e3a33b9d9b39b1146`。
- Core 当前必须以 v1.0.7 的 endpoint-specific 请求、签名、host fallback 和 API 行为作为迁移目标；v1.0.3 仅作为历史起点和真实设备回归参照。
- 差异和验收见 [v1.0.7 迁移矩阵](compatibility/2026-12-05-openhongguo-v1.0.7-migration.md)。

## 1. 来源与版本

- 稳定仓库：https://github.com/xiaobei206/openhongguo
- 稳定 Release：https://github.com/xiaobei206/openhongguo/releases/tag/v1.0.3
- Release 发布时间：2026-12-03 00:08:15 UTC
- 本次初始化核查的旧仓库 `main` HEAD：`c38e6e063173845b3f65f8f294981a38d41321ba`
- 用户实测结论：维护者明确确认 v1.0.3 在 Android 与 iOS 真实设备上播放正常、效果符合预期。
- Release 交付物包括 Android AAR、iOS XCFramework、CLI 多平台包、natives 与校验和文件。
- 本次没有据此声称 GitHub Actions 全部通过；CI 状态需按 commit 另行查询。

如果未来旧仓库 main 已前进，必须继续使用明确的 tag/commit 做比较，不得把最新 main 自动当成 v1.0.3 基线。

## 2. 播放行为必须保留的已知事实

旧版 `sdk/media.go` 的播放路线顺序为：

1. `single`：V5 单集接口；
2. `multi`：V5 多集接口；
3. `video_tab`：兼容读取路线；
4. `legacy`：旧播放 POST 接口。

新架构先保持这个顺序。若未来证据证明服务端行为发生变化，应通过兼容记录和回归测试改变，不要仅因代码重构就调整。

其他需要作为基线保留/验证的行为：

- 匿名设备档案、注册/激活与受限时的设备恢复。
- V5 请求的签名和请求参数构造。
- Legacy 请求使用其对应签名家族；不能简单假定所有请求都走同一远程 signer。
- 播放结果包含清晰度、codec、URL、有效期和必要的保护信息。
- ByteVC2/VVC 与传统 codec 的兼容筛选属于已有解析逻辑的一部分，迁移时需用 fixture 保护。
- Android/iOS 应消费同一核心播放语义，不得在各自平台偷偷实现不同的协议逻辑。

## 3. 旧项目中已经识别、迁移时必须重新验证的风险

以下是代码审阅识别出的关注点，不代表维护者已在真实设备遇到故障：

- `fallback_api` 在主播放模型解析成功时仍可能继续触发备用查询；需要测试是否应按模型状态条件化。
- fallback 变体请求对所有 request error 继续尝试的行为，需要区分终止错误、限流和可恢复错误。
- `mergePlaybackModels` 可能合并不同来源的 stream，而模型只保存一份 KeyMaterial；必须用测试先定义安全合并不变量。
- Playback.Protected 与单条 Stream.Protected 的汇总语义需要明确定义。
- Legacy 与 V5 签名路径不同；旧版远程 signer 仅拦截含 `x-medusa` 的请求，Legacy 的 Argus/Ladon 行为必须根据契约判断，不能直接把它记作 bug。
- route 诊断已有 HTTP 层日志；新架构应补充清晰、脱敏的整体路线摘要，而不是重复堆日志。
- HEVC level normalizer 在旧版主要用于 CLI 本地解密 MP4 文件，不属于 Android/iOS 在线播放路径；它不是 M3 的先决条件。

## 4. 旧版源码定位

以稳定仓库指定 commit 为准，重点文件：

| 文件 | 用途 |
|---|---|
| `sdk/client.go` | Client 状态、Transport、请求执行 |
| `sdk/options.go` | 配置项与默认行为 |
| `sdk/media.go` | 播放路线与 fallback |
| `sdk/model/media.go` | Playback/Stream/KeyMaterial 模型 |
| `sdk/reset.go` | 设备恢复策略 |
| `sdk/remote_signer.go` | 远程签名适配 |
| `internal/protocol/playback_v5.go` | V5 请求 |
| `internal/protocol/playback_fallback.go` | fallback URL 校验/构造 |
| `internal/protocol/parse.go` | 响应解析 |
| `internal/protocol/sign/` | 签名实现 |
| `internal/drm/` | DRM 辅助逻辑 |
| `testdata/protocol/` | 协议样本 |

旧 README 指出 Go Module 路径仍使用 `github.com/beilunyang/openhongguo`，与仓库 owner 不同。新项目必须统一使用自己的 module 路径，不得照抄旧路径。

## 5. 基线迁移规则

- 优先迁移行为和测试，不批量复制整个目录。
- 每一项能力先找旧实现、旧测试和 fixture，再决定最小新结构。
- 对签名/加密代码、设备参数和播放请求，逐字段比较。
- 迁移时把“已验证行为”“代码推断”“新设计”分开记录。
- 旧项目仍是稳定产品线；不要为新项目临时修补旧主线，除非维护者另行明确要求。
