# 架构蓝图（Architecture Blueprint）

**状态：** 目标架构，不是已实现代码结构。  
**核心风格：** 轻量模块化单体（Modular Monolith）。

## 1. 架构目标

让协议变化能够在一个边界内修复，而不让设备管理、签名、播放、DRM、UI 和平台绑定相互缠绕。结构必须服务于可维护性和低资源运行，不追求抽象层数量。

## 2. 建议的第一版目录

实际目录在 M1 可根据代码验证做小幅调整；调整必须更新本文件或 ADR。

```text
beixiaoguo-core/
├── README.md
├── AGENTS.md
├── go.mod
├── client.go                 # 小而稳定的公开 façade
├── options.go
├── errors.go
├── model/                    # 可跨平台序列化的公共模型
├── internal/
│   ├── application/          # 搜索、详情、分集、播放等用例编排
│   ├── device/               # 匿名设备档案、注册、激活、轮换
│   ├── transport/            # HTTP 传输、超时、重试、预算
│   ├── signing/              # 签名家族、内置签名、远程签名适配
│   ├── protocol/
│   │   ├── v5/               # V5 请求与响应
│   │   ├── legacy/           # 旧协议路线
│   │   └── parser/           # 响应归一化
│   ├── playback/             # 路线规划、执行、降级和结果验证
│   ├── drm/                  # 加密状态、KeyMaterial 和内容密钥
│   └── diagnostics/          # 错误分类、脱敏日志、调用摘要
├── adapters/
│   ├── http/                 # 默认网络 Transport
│   └── store/                # 设备档案持久化适配器
├── bindings/
│   └── mobile/               # gomobile 公共门面及生成代码
├── testdata/
│   └── protocol/             # 去敏后的协议 fixture
├── docs/
└── .github/workflows/
```

避免提前创建空的层、包和接口。M1 的实际实现应以能通过测试的最小切片为准，不要求一次性铺满目录。

## 3. 依赖方向

- 公开 `client.go` 提供统一入口，不包含协议细节。
- application 组织用例，可调用 device、playback、catalog 等内部能力。
- protocol 只关心请求/响应结构与解析，不直接持有全局 Client 或应用 UI。
- transport 提供最小请求能力；不负责业务路线决策。
- signing 负责签名输入/输出，不决定是否切换播放路线。
- playback 编排多个协议适配器，调用 DRM/result validator 检查结果。
- adapters 实现 Transport 和持久化边界，不反向依赖上层用例。
- model 尽可能是轻量数据类型，不携带平台对象和隐式 IO。
- bindings 只暴露稳定、跨平台一致的有限 API。

禁止循环依赖。遇到需要互相调用的情况，先重新划分职责，而不是添加全局注册表或事件总线。

## 4. 公共 API 设计

- 单个 Client 管理生命周期，适合在应用进程内复用。
- 所有可能执行 IO 的 API 都接受 context/cancellation（绑定层映射为平台取消语义）。
- Options 明确区分超时、重试、设备存储、签名、日志等配置；默认值保守。
- 错误既可被机器识别（稳定 code/kind），又保留安全的诊断上下文。
- 对外模型不暴露签名秘密、Cookie、设备凭据或原始 KeyMaterial。
- Android / iOS 的字段语义、空值语义、分页、错误和播放模型必须一致。
- 不为每一个内部 helper 创建公共 API；只有真实消费者需要的能力才公开。

## 5. 播放协调器

采用数据驱动的路线表/明确状态机，而不是四层嵌套的 if。路线的次序与终止条件由兼容策略定义。

首版必须保持 v1.0.3 的顺序基线：

`single V5 → multi V5 → video_tab → legacy`

2026-12-04 新增的 Dynamic 兼容证据与 OpenHongguo 的独立实现见 [Dynamic 播放迁移报告](compatibility/2026-12-04-lvguo-dynamic-playback.md) 和 [OpenHongguo 吸收记录](https://github.com/xiaobei206/openhongguo/blob/main/docs/lvguo-core-absorption-2026-12-04.md)。Core 当前已实现并测试的顺序为 `video_tab → single → dynamic → compatibility multi → no-scene multi → true Argus/Ladon legacy`。no-scene Multi 是同 Multi endpoint 的独立 V5 gzip body，仅适用于 ContentType=1、最多一次；若前置 Multi 已按 404/405 判定 endpoint 不可用，则跳过此同 endpoint 变体。当前默认播放 request budget 为 17（设备 preflight + 各 route attempt + fallback variants）。上述实现来自协议行为审计和 Core 自己的 deterministic/fake-transport tests，不等同于真实 upstream 或设备验证；详见 [Legacy Multi contract audit](compatibility/2026-12-04-legacy-multi-contract-audit.md)。

路线协调器应拆分以下职责：

- RoutePlan：本次调用允许尝试的路线和顺序。
- RouteExecutor：发送一条路线请求并解析候选结果。
- FailureClassifier：区分可降级、必须终止、需要刷新设备和调用取消。
- RetryBudget：限制单请求重试、协议 fallback 和整次调用的总请求预算。
- Recovery：仅对确认可恢复的设备错误采取设备刷新。
- ResultValidator：验证 URL、编码、清晰度、保护状态和密钥材料一致性。
- Diagnostics：输出路线结果、阶段、耗时和脱敏错误原因。

不要一开始引入通用策略语言、插件接口或复杂工作流引擎。一个清晰的状态机和小型路线结构即可。

### 错误分类原则

- 用户取消/上下文超时：立即终止。
- 鉴权失败、设备被明确拒绝、签名失败：按协议语义处理；不得盲目换 codec 重试。
- 限流/服务端暂时错误：由有限的 retry/backoff 策略处理；不得重复触发多条路线制造请求风暴。
- 404/405 或接口不支持：只有在证据表明该路线不可用时才降级。
- 空响应、结构不完整、不可用媒体：记录明确原因后考虑下一路线。
- 解析器遇到未知字段时尽量保留可识别数据；不能将无效或不安全的结果伪装成成功。

以上是分类规则，具体 HTTP 状态、错误码和重试行为必须以真实协议证据和测试为准。

## 6. DRM 数据不变量

这是新 Core 的高优先级设计要求：

- 每个受保护 stream 必须能明确关联可用的密钥材料。
- 不允许把来自不同密钥上下文的 streams 随意合并到只含一份 KeyMaterial 的 Playback。
- 明确区分“模型全部受保护”“存在受保护 stream”和“当前选中 stream 受保护”这几种语义；不要用一个 bool 混合表达。
- 密钥材料不得写日志、缓存到不受控持久化介质、序列化到普通 UI 模型或输出诊断。
- 若无法证明合并安全，宁可返回独立候选模型/放弃合并，也不能返回表面成功但无法解密的数据。

## 7. 签名设计

- 将签名家族作为明确能力，而不是只看“请求是否有签名头”。
- V5 与 Legacy 签名流程分别定义输入、输出和远程签名支持范围。
- 远程 signer 失败不得静默回退到未经验证的内置 signer。
- 远程签名是可选边界；无配置时 Core 不需要启动额外服务。
- 不在日志中输出完整签名头、设备 ID、token 或敏感查询参数。

## 8. 兼容性扩展点

外部协议修复通过本项目自有的协议适配/解析层吸收。可以用小型、显式的能力/版本 profile 表达确实存在的差异，但禁止建立泛化到无法测试的动态插件系统。

兼容逻辑必须附来源记录、fixture 和回归测试。详见 [COMPATIBILITY.md](COMPATIBILITY.md)。

## 9. 平台与播放器边界

- Core 返回可播放资源、编码/清晰度、有效期、必要的受保护状态和安全的密钥交付结果。
- Core 不集成 UI、不创建播放器、不解码视频，也不代理媒体字节流。
- Android 应用选择自己的播放器实现与设备能力适配；iOS 同理。
- 播放器的 codec 支持检查可以由平台能力适配层提供给 Core 的选择 API，但不能让 Go Core 依赖 Android Media3 或 iOS AVFoundation 类型。

## 10. 明确禁止的过度设计

除非 ADR 证明必要，不引入：微服务、数据库服务器、消息总线、泛型事件系统、复杂 DI 容器、运行时插件市场、自动代码发现、无边界缓存、并行尝试全部播放路线、后台高频轮询、媒体代理和自建转码管线。

## 11. M1 实现快照

M1 只实现根包的可运行最小切片，没有预先创建尚未使用的空业务包：

- `client.go`：公开 `Client`、`Options`、HTTP 请求入口、档案存取入口和连接清理。
- `transport.go`：可注入 `Transport` 接口及基于标准库的默认 HTTP 客户端；默认连接池有界。
- `profile_store.go`：最小 `ProfileStore` 端口和不透明、带 schema 版本的档案载荷；真实设备字段/序列化推迟到 M2。
- `errors.go`：稳定 `ErrorCode`/`CoreError`，默认错误字符串不格式化底层原因，减少 URL/token 等意外泄漏。
- `client_test.go` 与 `testdata/transport/`：fake Transport、本地 `httptest`、ProfileStore fake、超时/取消、错误清理和基准。

依赖方向仍然是 `Client → Transport/ProfileStore`；适配器由消费端注入。默认 Transport 使用 `net/http`，不引入第三方运行时依赖。没有实现上游协议、设备注册、签名、播放或 UI。

## 12. Go 原生 API 与移动绑定 API 分离

根包当前 `Client.Do(context.Context, *http.Request)`、`Transport`、`ProfileStore` 是 Go 原生接口，不是 Kotlin/Swift API，也不得为了迎合绑定生成器而削弱 Go 接口。

M4 的唯一 gomobile 目标计划为独立的 `bindings/mobile` façade。该包只暴露经过 gobind 类型约束验证的基础类型和本包 DTO；根包依赖保持单向，移动 façade 内部适配 `core.Client`。具体映射、取消句柄和 DTO 形状须在 M4 通过真实绑定构建及测试后确定。

详见 [MOBILE_BINDINGS.md](MOBILE_BINDINGS.md)。


## 13. M2 实现快照

M2 第一版仍保持根包的轻量模块化单体，没有按蓝图提前铺设空目录或服务层：

- device.go：DeviceDescriptor、schema v1 DeviceProfile、随机本地身份、Profile 编解码、注册/激活生命周期与串行化。
- transport.go：RoundTripper 管理路径、默认连接池、重定向策略和请求上下文标记；历史高层 Transport 保留并明确责任。
- signer.go：Signer 输入/输出 DTO，不允许签名器改变 method/origin/path/body。
- catalog.go：SearchCatalog 用例编排和最小分页模型。
- client.go：统一超时、响应体上限、并发槽位、operation request budget、ProfileStore 所有权和错误映射。
- m2_test.go 与 testdata/m2/：本地注册/激活/目录 fixture 端到端测试和安全边界回归。

设备与目录协议由纯 adapter 构造/解析，不能在 adapter 中隐藏 I/O。当前 fixture adapter 是合成数据，只证明 Core lifecycle + signer + bounded I/O 的端到端执行。真实上游请求参数、注册加密 envelope、签名算法和线上 schema 仍未接入；不得把此 fixture 切片标记为真实上游兼容。详细约束见 [M2_PROTOCOL_BOUNDARIES.md](M2_PROTOCOL_BOUNDARIES.md)。

当前 M2 不包含 Playback、DRM、gomobile bindings 或 Android UI，也不修改稳定 openhongguo。


## 14. M3 第一版播放边界快照

M3 第一版继续保持根包轻量模块化单体，没有增加空业务包：
- `playback.go` 定义固定路线顺序、请求/解析协议端口、错误分类、请求预算、候选与最终播放模型、流选择和安全诊断。
- `PlaybackProtocol` 只构造/解析，不做 I/O。每个 route request 由 Core 统一校验、签名/预签名策略、并发、总请求预算、超时和响应体读取。
- V5 路由使用 M2 `Signer`；Legacy 必须由 adapter 提供其协议签名后的请求，通过预签名受限路径发送，不把 Legacy Argus/Ladon 当成 V5 signer。
- video_tab 保持 bodyless GET，但其 V5 签名输入必须是非 nil 的空字节切片（MD5(empty) 语义）；Core 将 signing body override 限制为该 route，线上 adapter 仍待实现。
- 每条 Stream 私有持有对应的 wrapped KeyMaterial；不同响应/密钥上下文不合并。Playback 分开提供含受保护流（any）与所有流均受保护（all）的语义；所选 Stream 的材料需显式访问，普通 JSON 与 String/GoString 格式不输出 KeyMaterial。
- `PlaybackCapabilities` 只承载调用方确认支持的 codec 名称，不引入 Android/iOS 类型；未提供能力时只代表未知，不声称设备一定能解码。
- `PlaybackDiagnostics` 只记录 route、stage、failure kind、HTTP status、请求计数和最终选择，不包含完整 URL、签名或设备凭据。

这只是 Core orchestration 与规范化模型快照；真实红果 endpoint builder/parser、Spade unwrap、AAR/XCFramework 与实际播放验证尚未完成。详见 ADR-0018/0019 与 M3 compatibility research。