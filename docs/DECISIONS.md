# 架构决策记录（ADR Index）

本文件记录影响长期架构、兼容与发布的决策。新决策追加，不覆盖历史原因；被取代时标记 Superseded 并链接新条目。

## ADR-0001：建立独立 Core 仓库

- **状态：** Accepted
- **日期：** 2026-12-03
- **决策：** 在 `xiaobei206/beixiaoguo-core` 独立建设下一代 SDK，不在 `openhongguo` 内用长期 dev 分支承载大规模重构。
- **原因：** 保护 v1.0.3 稳定交付线；允许新 SDK 重新定义内部模块与 API；新 Android 应用独立适配。
- **影响：** 不反向合并 Next 核心实现，不修改旧稳定仓库。旧版本只作为行为和测试参考。

## ADR-0002：采用轻量模块化单体

- **状态：** Accepted
- **日期：** 2026-12-03
- **决策：** 一个 Go Core，内部清晰分层，边界处使用小型接口；不采用微服务或复杂插件架构。
- **原因：** 个人维护、移动端资源有限、协议变化频繁；直接调用更容易排查、构建和测试。
- **影响：** 模块按职责隔离，但同进程、同版本和单一 Release 交付。

## ADR-0003：外部修复作为兼容情报，不作为架构模板

- **状态：** Accepted
- **日期：** 2026-12-03
- **决策：** 长期研究 `lvguo-core` 等公开修复，记录来源与证据，在本项目自有协议适配层内独立实现。
- **原因：** 在独立算法研究完成前，需要快速吸收外部兼容经验；同时保持本项目可维护性和架构自主权。
- **影响：** 每项吸收修复必须有兼容记录、回归测试和许可证审查；不自动同步代码或依赖。

## ADR-0004：Core 不承载播放器与 UI

- **状态：** Accepted
- **日期：** 2026-12-03
- **决策：** Core 负责目录、协议、设备、签名、播放资源、DRM 数据和诊断；应用负责播放器、解码、UI 和交互。
- **原因：** 平台差异由消费端处理，核心协议行为保持统一，避免 Core 体积和平台依赖膨胀。
- **影响：** Core 暴露平台无关模型与明确的播放器能力输入/结果，不直接依赖 Media3 或 AVFoundation。

## ADR-0005：性能目标先测量再固化

- **状态：** Accepted
- **日期：** 2026-12-03
- **决策：** M1 先建立低端 Android 设备矩阵与基线，之后设定可量化预算；所有缓存、并发和重试必须有界。
- **原因：** 不能凭开发机数据或猜测的内存指标设计优化。
- **影响：** 未经测量的数值不能写成达标承诺；性能敏感变更需要 benchmark 或实机记录。

## ADR-0006：v1.0.3 是行为参考，不是架构模板

- **状态：** Accepted
- **日期：** 2026-12-03
- **决策：** 保留 v1.0.3 已验证请求和播放行为作为回归基线，但不要求复制其内部目录、API 外观或历史耦合。
- **原因：** Android/iOS 播放已通过真实设备验证；协议行为有价值，旧架构不必原样延续。
- **影响：** 迁移采用行为优先、模块重新设计、测试保护的方式。

## ADR-0007：M1 Go 工具链与轻量网络边界

- **状态：** Accepted
- **日期：** 2026-12-03
- **决策：** Go Module 使用 `github.com/xiaobei206/beixiaoguo-core`，`go.mod` 最低版本为 `1.26.0`；CI 在 Ubuntu runner 覆盖 Go `1.26.x` 和 `1.27.x`。`gomobile` 固定为 `v0.0.0-20261202152028-1141fba19917`，仅作为构建工具版本，不加入 Core 运行时依赖。
- **原因：** `golang.org/x/mobile` 上游当前 go.mod 的 Go 下限为 1.26.0；保持与未来移动绑定工具链一致，同时让 Core 运行时仅依赖 Go 标准库。
- **网络默认值：** 每请求默认超时 15 秒；默认连接池限制为全局空闲 8、每主机空闲 2、每主机总连接 4；拨号/TLS 握手超时各 5 秒，空闲连接 30 秒后回收。
- **影响：** 这些是 M1 保守初始值，不代表实机性能预算或实测达标。后续按低端 Android 实测调整；协议重试策略、缓存和设备档案内容不属于 M1。

## ADR-0008：默认拒绝跨 Origin HTTP 重定向

- **状态：** Accepted
- **日期：** 2026-12-03
- **决策：** 默认 HTTP Client 只允许同 Origin 重定向；scheme、host 或有效端口变化时拒绝自动跟随，并返回稳定的 `redirect_rejected` 错误码。
- **原因：** 自定义签名 Header（如 X-Gorgon 等）不是 Go HTTP Client 默认识别的敏感 Header；自动转发到其他 Origin 可能泄漏签名材料，也可能使签名与实际请求 URL 不一致。
- **影响：** 未来确有跨 Origin 协议跳转时，必须由具体协议适配显式接管并重新构造/签名请求；不能全局放开默认策略。注入的自定义 Transport 自行负责其内部重定向策略。

## ADR-0009：Go 原生 API 与移动绑定 façade 分离

- **状态：** Accepted
- **日期：** 2026-12-03
- **决策：** 根包保留 Go 原生 API；M4 单独建立 `bindings/mobile` 作为 gomobile 目标，不直接绑定仓库根包。
- **原因：** gobind 只支持受限的 Go 类型子集，且被绑定包的导出符号都必须符合限制；`context.Context`、HTTP Request/Response 和 Core 注入接口不应泄漏到 Kotlin/Swift。
- **影响：** M1.1 只记录边界和约束；具体 façade 方法/DTO、取消和存储映射由 M4 在实际生成与平台测试中确认。

## ADR-0010：Profile 保存时转移数据快照

- **状态：** Accepted
- **日期：** 2026-12-03
- **决策：** `Client.SaveProfile` 在调用注入 Store 前复制 Profile.Data，避免 Store 保存的内容与调用方继续持有的底层数组别名。
- **原因：** Profile 未来可能包含设备身份或敏感材料；接口应具有明确的数据所有权，避免调用方后续修改造成隐式数据变化。
- **影响：** SaveProfile 增加一次与 Profile.Data 长度成正比的复制；Profile 当前载荷很小且不做频繁缓存。后续真实 schema 需明确上限及生命周期。


## ADR-0011：设备与目录协议由纯适配器提供，Core 统一管理生命周期

- **状态：** Accepted
- **日期：** 2026-12-03
- **决策：** DeviceProtocol 与 CatalogProtocol 只构造请求、解析响应，不执行网络 I/O；Core 负责档案所有权、注册/激活状态、签名、Transport、超时、响应体上限、并发和请求预算。
- **原因：** 注册和目录的线上报文变化频繁，测试必须能用本地 fixture 完整回放；把 HTTP 与协议构造分开，避免协议适配器绕过安全/资源限制。
- **影响：** 当前 M2 提供可运行的本地端到端 adapter fixture。真实上游注册/目录字段、签名算法与设备联调在脱敏请求/响应证据和 License 决策前，不得宣称已完成。

## ADR-0012：签名请求不自动跟随任何重定向

- **状态：** Accepted
- **日期：** 2026-12-03
- **决策：** 签名请求一律禁用自动重定向；注册 POST 与设备激活请求同样不跟随 redirect。只有未签名、只读安全请求可在同 Origin 下由默认 HTTP Client 跟随。
- **原因：** 同 Origin 也不保证签名对重写后的 method、path、query、body 仍有效；POST 的 301/302/303/307/308 语义不一致，盲目重放会产生协议错误或副作用。
- **影响：** 需重定向的协议必须在收到 3xx 后由适配层判断、重新构造并重新签名，且每次交换都消耗同一 operation budget。

## ADR-0013：为请求、响应和并发建立 Core 级硬上限

- **状态：** Accepted
- **日期：** 2026-12-03
- **决策：** 默认响应体上限 8 MiB、设备档案上限 64 KiB、已签名请求体上限 1 MiB（由 Options.MaxRequestBodyBytes 配置，最高 8 MiB）、每 Client 同时进行中的请求默认 4 个、单次操作请求预算默认 4 次。响应体读取期间也持有并发槽位；所有重定向跳数都消耗请求预算。
- **原因：** MaxConnsPerHost 是连接池限制，不能用来限制 HTTP/2 streams；移动端必须在 Core 层直接约束并发、内存与一次调用的网络扇出。
- **影响：** 每个限制均可经 Options 覆盖并由测试验证；这些初始默认值不是老设备实测结论，M2 性能测量和后续设备验收可用证据调整。


## ADR-0014：普通请求只对白名单安全方法启用重定向

- **状态：** Accepted
- **日期：** 2026-12-03
- **决策：** 普通未签名请求只有 GET/HEAD 可在 same-origin 下自动跟随重定向；OPTIONS、TRACE、PROPFIND、LOCK、PURGE、未知自定义方法和状态变更方法一律禁止自动重放。签名、注册和激活请求始终禁止自动重定向。
- **原因：** 方法黑名单无法穷举扩展方法；未列出的扩展方法可能有副作用，307/308 尤其可能原样重放请求方法与 Body。
- **影响：** 禁止跳转映射为稳定错误 CodeRedirectRejected。未来协议若确实需要跳转，必须显式检查响应、重新构造请求，并对签名请求重新签名。

## ADR-0015：签名请求 Body 所有权与设备配置即时校验

- **状态：** Accepted
- **日期：** 2026-12-03
- **决策：** DoSigned 接管调用方原始 Request.Body，并确保每条返回路径关闭一次；SearchCatalog 同样负责关闭协议 adapter 构造的请求 Body。配置 DeviceProtocol 或 CatalogProtocol 时，NewClient 必须即时验证 DeviceDescriptor；没有默认合成设备型号。
- **原因：** 原始 Body 会被签名快照替代，若不关闭会泄漏调用方持有的文件/管道等资源；延迟到首次业务调用才发现缺失设备配置会使构造阶段的错误契约不清。
- **影响：** 调用方不能在 DoSigned 返回后复用或自行再次关闭原始 Body。设备 descriptor 错误在 NewClient 以 CodeInvalidArgument 返回；不影响未配置设备协议的通用 HTTP Client。


## ADR-0016：规范化签名请求方法并拒绝 Host authority 覆盖

- **状态：** Accepted
- **日期：** 2026-12-03
- **决策：** DoSigned 按 net/http 客户端语义把空 Request.Method 规范化为 GET，并确保 SigningInput.Method 与发送副本一致。nil Request.Header 合法；Core 仅初始化签名副本的 Header map。若 Request.Host 非空且与 Request.URL.Host 不同，则在调用 Signer 前以 CodeSignatureInvalid 拒绝。
- **原因：** 签名输入的 method 必须与线上实际方法一致；nil Header 不应使公开 API panic；不同 Host authority 在没有真实签名向量时不能假定与 URL authority 等价。
- **影响：** 调用方可省略 Method（按 GET 处理），也可使用 nil Header；但不得通过 Request.Host 覆盖签名请求的 URL authority。未来若真实协议要求 Host override，必须先取得签名输入向量并单独设计显式 authority 字段及回归测试。该安全默认不声称已验证真实上游 Host 签名语义。

## ADR-0017：注册设备身份字段必须是规范成对值

- **状态：** Accepted
- **日期：** 2026-12-03
- **决策：** DeviceID 与 InstallID 必须同时为空（Pending）或同时为非空规范值（Registered）；Registered 值不得仅含空白、不得有首尾空白、精确值不得为 `0`，并继续执行长度、控制字符和分号校验。Profile 编码和解码采用相同规则。
- **原因：** 设备身份状态只应由经过验证、可持久化的 ID pair 表示；损坏档案不应被误判为已注册并跳过注册。
- **影响：** 不规范的历史档案以 CodeProfileInvalid 明确失败，不做静默 Trim 或身份轮换。真实服务返回值在保存前仍由 adapter 调用链统一 TrimSpace 后再校验。


## ADR-0018：Playback 使用固定路线与独立有界 operation budget

- **状态：** Accepted（M3 第一版实现；真实协议 adapter 待验证）
- **日期：** 2026-12-03
- **决策：** Core 严格按 v1.0.3 的 `single V5 → multi V5 → video_tab → legacy` 顺序执行；single/multi 各 2 次（仅 2xx 空 Body 重试一次），video_tab 允许 1/2 次、仅空结果或 adapter 明确确认的 404/405 才可 host failover，Legacy 1 次。播放 operation 默认 budget 14、最大可配置 64；fallback_api 五种 codec 变体在一次 ResolvePlayback 内全局最多 5 次，成功即停止。新预算通过 context 传给现有 requestBudget，并继续使用 Client 并发槽位、超时与响应体上限；M2 普通 operation 默认 4 次预算不变。
- **原因：** 还原 v1.0.3 已验证路线/重试语义，同时避免无界 codec 扇出和并行路线请求；播放最多 14 次来自注册/激活 2 + 路线 2+2+2+1 + fallback 5 的最坏情况分析。
- **影响：** 新增 `Options.PlaybackRequestBudget`。adapter 不得在内部执行 I/O；V5 使用 M2 Signer，Legacy 必须保留其独立签名家族并提供预签名 Request。HTTP 404/405 仅在 adapter 对当前 route/variant 有协议证据时降级。真实 endpoint 与签名尚未接入，不声称线上兼容。

## ADR-0019：Playback DRM KeyMaterial 归属每条 Stream，禁止跨上下文合并

- **状态：** Accepted（M3 第一版数据不变量；实际 Spade 解包待实现）
- **日期：** 2026-12-03
- **决策：** KeyMaterial 作为不透明、不可 JSON 序列化的包装 envelope 与单条候选 Stream 绑定；最终 PlaybackStream 内部保存私有材料。不同 response、URL、codec、加密方案或 key context 的流不做自动合并。没有密钥上下文证据时保留独立候选，不把单个 KeyMaterial 提升为 Playback 全局密钥。分别表达是否存在受保护流、是否全部受保护和当前选择流的 Protected。
- **原因：** 旧模型有一个 Playback.KeyMaterial，而旧 fallback 合并可将不同响应流合并到单个模型；这不能证明密钥兼容。错误密钥关联会产生“有 URL 但不能解密”的假成功。
- **影响：** 明文流不能带 key；受保护流必须带有效包装材料与 Encryption 元数据；缺失/异常时 fail closed。普通 JSON、String/GoString 和诊断摘要均不输出密钥。当前只验证 Base64 包装 envelope 形状，不表示 Spade 解包或真实解密已完成。

## ADR-0020：v1.0.3 播放协议由纯 adapter 构造，V5 与 Legacy 签名家族分离

- **状态：** Accepted（代码实现/自动化验证进行中；线上与设备验证仍未完成）
- **日期：** 2026-12-03
- **决策：** 新增 `V103PlaybackProtocol` 实现 single V5、multi V5、video_tab 和 Legacy 四种请求构造。V5 single/multi 使用 7.4.3.32 profile、gzip JSON body 与 Core `V103Signer`；video_tab 为无 HTTP Body 的 GET，但向 V5 signer 传递非 nil 空切片；Legacy 使用 7.3.9.32 设备查询与独立 `SignPlaybackPOST` Argus/Ladon 预签名请求。默认 video_tab host 回退按参考实现顺序 sinfonlineb → sinfonlinea，只有默认 origin 启用第二 host。
- **原因：** 四种 route 对 method/body/query/signature 的要求不同；尤其 Legacy 与 V5 的安全头家族不可互换，video_tab 的 nil/empty signing body 语义也不同。
- **影响：** adapter 不执行 I/O；Client 继续拥有请求预算、签名、安全重定向、body 限制和错误分类。fallback_api 的 404/405 不被自动视为变体缺失，因为目前没有足够 variant-level 证据。

## ADR-0021：Playback URL 与 Spade 派生封装在独立 v1.0.3 media 内包

- **状态：** Accepted（本地回归向量已加入；真实媒体解密仍未验证）
- **日期：** 2026-12-03
- **决策：** 将 key_seed URL AES-CBC 解码与 Spade `spade_a` 派生封装在 `internal/v103media`，不放入请求 signer 或通用播放状态机。保留参考仓库 Apache-2.0 License 副本和 provenance README。包装 key 继续按单条 Stream 持有；只有显式选定流后才允许 `PlaybackSelection.DeriveContentKey` 产生私有派生结果，默认格式化不输出 key。
- **原因：** URL 编码、DRM 包装密钥派生与 HTTP request signing 是不同职责；独立包与许可说明能限制协议耦合，并可用公开向量单独回归。
- **影响：** 解码 URL、派生 key 不代表设备端解密成功；真实 CENC/播放器/硬件验证仍需后续一次性设备验收。

## ADR-0020：移动 façade 不导出原始受保护媒体内容密钥

- **状态：** Accepted（M4 API 边界）
- **日期：** 2026-12-04
- **决策：** `bindings/mobile` 的播放结果允许携带普通流元数据、受保护状态和诊断，但不得通过 JSON/字符串 API 暴露 `KeyMaterial`、派生密钥或其十六进制内容。不要在移动 API 中提供可直接导出原始播放内容密钥的方法。
- **原因：** 跨语言桥接与普通应用 JSON 不是密钥管理边界；当前仓库没有获得可独立验证的授权 DRM 播放器集成契约，公开导出原始密钥会把敏感材料扩散到日志、内存快照和应用层。只把“不透明的受保护状态/播放元数据”交给应用，可避免将密钥暴露误当成完成播放集成。
- **影响：** M4 façade 暴露 `ResolvePlayback` 的元数据和诊断，但不暴露派生密钥。需要受保护媒体播放的应用必须遵循内容提供方授权的播放器/DRM 方案；不得通过本移动 façade 把原始密钥当普通 JSON 数据取得。后续有正式授权的 DRM 接口需求时，应单独审查权限、密钥生命周期与平台 API，而不是重新加入裸密钥导出。



## ADR-0022：目录/详情请求采用完整 sign_v3 兼容档案，播放 V5 保持独立

- **状态：** Accepted（本地实现与 Go CI 通过；线上服务与真实设备未验证）
- **日期：** 2026-12-04
- **决策：** v1.0.3 catalog GET 与 series-detail POST 由 `V103Signer` 调用新的 `v103sign.SignRequestV3`；完整生成 Argus/Ladon、Gorgon、Helios、Medusa。ticket 选择保持秒级 `ts` 不变，在 0..127ms 窗口寻找 branch 0。Gorgon flags 为零，Helios 与 Gorgon 共用随机字段。single/multi/video_tab 播放请求继续走独立 Playback V5 signer，不混用两种 query/body 契约。
- **原因：** 上游 `lvguo-core core-v1.1.10` 的 sign_v3 更新明确将真实 Argus/Ladon 引入普通请求，并收紧 ticket branch 选择。Core 原通用路径的短 Argus/Ladon 占位头与播放 V5 代码不能被视为同一签名版本。逐项核对源码后发现 Medusa 虽然接收绝对 URL，但只摘要 query 与 body；origin/path 不参与 Medusa hash。
- **实现边界：** 行为研究来源为 [release](https://github.com/Amor5207/lvguo-core/releases/tag/core-v1.1.10)、[source commit](https://github.com/Amor5207/lvguo-core/commit/870e8f7bd479dec711bc9fe689fc00b3e03398af)。该上游为 GPL-3.0；本项目未复制其源码，也未增加依赖。实现复用本仓库既有签名 primitive，并保留真实请求 host/path。不得把 source review 或本地 CI 结果表述为线上协议已验证。
- **影响：** 新测试覆盖 branch/ticket、签名包络、POST body 和 nonce 共享；变更仅影响 V103 catalog/detail 签名路径。若将来确认真实请求特定端点使用不同 sign profile，应新增显式 profile 和 fixture，而不是把播放 V5 行为改写成通用规则。


## ADR-0023：Client.Close 统一取消已接纳 operation 与未关闭响应体

- **状态：** Accepted（实现与自动化验证以对应 commit/CI 为准；真实设备行为不适用）。
- **日期：** 2026-12-04
- **决策：** Client 使用 lifecycle mutex、closed 状态和活跃 operation registry。每个公开 operation 在同一锁下完成 admission 并注册可取消的 operation context；Close 在锁内将 Client 置为 closed，并同步取消 registry 中所有 operation。新 operation 返回稳定 CodeCanceled；已接纳 operation、ProfileStore callback 与仍由调用方持有的 response body 均共享该 operation context。ProfileStore callback 即使忽略取消并迟到返回成功，Core 也会在发布 Load 结果、报告 Save/Delete 成功或清理 activation cache 前再次检查 operation context，拒绝迟到成功。Client 的同步 operation callback 返回时也会再次检查 operation context；即使同步 protocol/parser 忽略 context 并在 Close 后迟到返回成功，Core 仍拒绝发布迟到结果。对那些在 HTTP helper 返回后仍需同步解析/验证的辅助目录 API，完整调用同样包在一个 Client operation 内。operation 生命周期使用引用计数：operation callback 返回后，若 response body 尚未关闭，则 body 保留 operation 引用；EOF、显式 Close、请求 deadline 或 Client.Close 都通过 boundedResponseBody.finish() 一次性关闭 body、取消 request context 并释放 request slot/operation 引用。
- **原因：** 仅调用 CloseIdleConnections() 不会终止正在执行的 HTTP exchange 或尚未读取完的 response body，也不会阻止 Close 后继续调用。把 body 的占用时间纳入 operation 生命周期，可在不提前取消刚返回给调用方的响应体的前提下实现 Client.Close 取消，并避免 requestSlots 重复释放。
- **影响：** Close 幂等且不等待忽略 context 的自定义 Transport/ProfileStore/protocol callback 返回；注入实现必须遵守接口契约并及时响应 context cancellation。Close 不创建后台 worker，也不增加依赖。已运行 operation 在 Close 后以 CodeCanceled 结束；新 operation 同样以 CodeCanceled 被拒绝。当前目录辅助解析覆盖 SearchSuggestions、HotSearch、SearchCues、NewReleases、GetSeriesSeasons、GetCatalogCategories、GetCatalogCategoryLanding、GetSeriesRecommendations、ShortFilterPanel 和 ShortFilter，且由阻塞 parser/fake Transport 回归验证。此为生命周期取消，不代表物理连接或第三方 callback 在违反 context 契约时可被强制中止。

## ADR-0024：MiniReel Passport playback identity 与 catalog identity 隔离

**日期：** 2026-12-04  
**状态：** Accepted（实现已进入 main；线上服务与设备验收仍未通过）

### 决策

- 对默认 V103 phone / ContentType=1 且使用 Core 内建 HTTP transport 的配置，启用独立 Passport playback identity provider；对自定义 Transport、RoundTripper、*http.Client、非默认 origin、tablet 或非短剧 content type 不自动启用。
- Passport TT-data 与 MiniReel legacy Gorgon 放在私有 internal/passport，不扩展公开 Go/mobile API；registration/response decode、activation 与 identity cache 由 Client 生命周期管理。
- Playback identity 使用 Client-owned、process-local 2h generation-aware cache；播放请求仅对 device identity 做 request-local overlay，不将 device_id/install_id/CDID/UDID/EGDI 写回 catalog ProfileStore。
- Registration 与 best-effort activation 经同一 bounded HTTPS exchange，计入共享 request budget/并发限制/请求响应体限制；禁止 redirect。activation 的 best-effort 仅针对非取消、非预算耗尽故障。
- 对 empty-2xx 和明确业务码 110001 最多触发一次 generation-aware refresh，并重试当前失败 route 一次。401/403、429、5xx、malformed response、其他业务码、cancel/timeout 不应引发身份轮换。
- 参考实现仅用于公开行为/协议结构比较：OpenHongguo main SHA d4080728a1ee077ac776314e3a33b9d9b39b1146（Apache-2.0）；其 Gorgon permutation 修复参考 commit fdbb9e31a9a53d92d26276d9a43c9731c6955d57。不复制 lvguo-core GPL-3.0 源码，不引入该项目运行时依赖。

### 后果与边界

- 默认播放请求会多出 Passport registration 与 best-effort activation，故 playback default budget 从 17 调整为 21，覆盖初次获取与一次 identity rotation 的额外 exchanges。
- 所有 wire fixtures 均为 synthetic/fake transport；固定向量和 Actions 只证明本地实现的确定性与 CI/build/test，不证明 live server acceptance、授权 DRM、持续播放或 Android/iOS/TV 实机行为。
- 当前主线的 Single/Multi 使用 API Host A，VideoTab 独有 B→A host fallback；V5 query 的 rom_version 通过 PlaybackROMVersion() 生成。这两项已在当前实现，不作为开放缺口。
- 后续补齐 Multi/no-scene refresh matrix、第二次 110001 时 no-third-refresh，以及 identity refresh 后 protected representations 的 KeyMaterial 绑定验证；当前 SHA 独立 review、root LICENSE 与 M5/设备/线上验收仍 open。

**最新完整验证 checkpoint：** 2ea5a87d0276a142d55366021466cf6b47d38b02。

## ADR-0025：MiniReel identity refresh 的路由与受保护流回归边界

**日期：** 2026-12-04  
**状态：** Accepted（回归测试已入主线；CI 状态按精确 SHA 单独确认）

- identity refresh 不得因 Multi→no-scene Multi route fallback 再次触发身份注册；单次播放操作的 refresh 上限为一次。
- Dynamic/DASH 多表示和独立音轨在身份刷新后必须保留各自的 Stream KeyMaterial，禁止跨表示共享或覆盖。
- 上述规则由 fake-transport/synthetic encrypted fixture 验证；不构成真实 DRM 授权、线上服务接受或设备播放证明。

**测试代码 checkpoint：** `9484e202892ea432d559636f0fb0a61d54cfe761`。
