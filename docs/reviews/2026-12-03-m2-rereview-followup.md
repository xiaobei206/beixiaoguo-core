# M2 修复后继续独立复审报告

- 审核日期：2026-12-03
- 仓库 / 默认分支：`xiaobei206/beixiaoguo-core` / `main`
- 上一份复审的目标 SHA：`b0bf0305e3fabd8326693fe748d79b022be084ac`
- 本轮固定目标 SHA：`1bc587df51c946266581f497f0f95fd6d85ebd23`
- 本轮实际源码/测试 SHA：`e8779831cb666ca942cf5bac2788bc57b2989d61`
- 本轮提交范围：`b0bf0305e3fabd8326693fe748d79b022be084ac...1bc587df51c946266581f497f0f95fd6d85ebd23`（4 commits）
- 修复源代码与测试范围：`b0bf0305e3fabd8326693fe748d79b022be084ac...e8779831cb666ca942cf5bac2788bc57b2989d61`
- 审核类型：M2 修复后继续定向复审；复核上一轮新增 Finding 的修复，并继续检查签名请求输入、设备档案验证、资源所有权和完整 M2 门禁
- 总结论：**CHANGES REQUIRED**

## 1. 范围与排除项

### 已审核
- 最新 main 下的 `client.go`、`device.go`、`transport.go`、`catalog.go`、`m2_test.go`、`profile_store.go`、`errors.go`、`signer.go`；
- `AGENTS.md`、`docs/PROJECT_CHARTER.md`、`README.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md`、`docs/REVIEW_PROCESS.md`、`docs/INDEPENDENT_REVIEW_PROMPT.md`、`docs/M2_PROTOCOL_BOUNDARIES.md`、`docs/ARCHITECTURE.md`、`docs/DECISIONS.md`、`docs/TESTING.md`；
- 初审报告、前一份复审报告与 M1.1 历史报告；
- 提交差异、最新 main HEAD、Actions run #39/#40 及 #40 的实际 jobs/steps；
- 公开 `net/http.Request` 语义对签名路径的影响。额外做了本地标准库行为探针（环境 Go 1.23.2）；该探针只验证标准库语义，不替代目标 Go 工具链 CI。

### 未执行 / 不在本轮证据范围
- 本轮没有在本地对完整仓库执行 `go test`；以 GitHub Actions 的实际 run/jobs 为正式 CI 证据。
- 没有真实红果上游注册、激活或目录查询；没有已核验的真实请求/响应签名向量。
- 没有 Android/iOS 模拟器、物理设备、旧设备 CPU/内存或性能验证。
- 没有 gomobile、AAR、XCFramework、应用集成或播放/DRM 验证。

以上均为 **Not verified**，不能表述为失败，也不能表述为通过。

## 2. GitHub 快照与 CI 证据

- 本轮重新查询到默认分支 `main` HEAD 为 `1bc587df51c946266581f497f0f95fd6d85ebd23`，提交时间 `2026-12-03T06:59:07Z`，提交说明 `docs(m2): clarify adapter request body ownership`。
- 从上一份复审快照 `b0bf030...` 到当前目标有 4 个提交，其中源码/测试修复最终 SHA 为 `e8779831cb666ca942cf5bac2788bc57b2989d61`；之后两个提交 `2ddf247...`、`1bc587d...` 的差异只涉及 README 和 Markdown 文档。
- 当前目标 `1bc587d` 没有精确 head SHA 的新 CI run。CI workflow 忽略文档路径；GitHub compare 确认 e877983 到 1bc587 的源码、测试、Makefile 与 workflow 没有变化，因此 run #40 可证明相同源码/测试树在所列工具链下通过，但不能将其 head SHA 写成当前目标。
- 正式 CI：[Go CI run #40](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47053874581)，实际 head SHA 为 `e8779831cb666ca942cf5bac2788bc57b2989d61`。Go 1.26.x 和 Go 1.27.x jobs 均成功，且 `go mod verify`、格式检查、`go vet`、测试、race 测试和 build 步骤均实际成功。
- [run #39](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47053797468) 在前一提交失败（格式检查未通过）；后续 `e877983` 格式修正后由 run #40 成功覆盖。该失败保留记录，不把它误写成成功。
- 上一轮修复代码的 [run #38](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47039337557) 已被 run #40 对更新后的源码/测试验证取代。
- [比较前一复审目标与当前 main](https://github.com/xiaobei206/beixiaoguo-core/compare/b0bf0305e3fabd8326693fe748d79b022be084ac...1bc587df51c946266581f497f0f95fd6d85ebd23)
- [比较 run #40 源码/测试 SHA 与当前 main](https://github.com/xiaobei206/beixiaoguo-core/compare/e8779831cb666ca942cf5bac2788bc57b2989d61...1bc587df51c946266581f497f0f95fd6d85ebd23)

## 3. 上一轮 Finding 的复核状态

### 3.1 初审五项：均在原问题范围内 Resolved

| Finding | 状态 | 复核证据 |
|---|---|---|
| `M2-P1-01`：重定向使用不完整方法黑名单 | **Resolved** | `checkRedirect` 只允许未签名 GET/HEAD 同源自动跟随；`TestM2CustomMethodsNeverFollowRedirects` 覆盖 10 种方法 × 301/302/303/307/308，断言目标无第二跳且错误码为 `CodeRedirectRejected`。 |
| `M2-P2-01`：DoSigned 原始 Body 生命周期 | **Resolved（原问题范围）** | `DoSigned` 入口接管原始 Body，并在所有返回路径关闭；计数型测试覆盖成功、Signer 失败、超限路径。SearchCatalog 的原始 adapter Body 与签名副本分别清理。 |
| `M2-P2-02`：Response Body 限额整数溢出 | **Resolved** | `boundedResponseBody.Read` 不再无条件执行易溢出的 `remaining+1`；测试覆盖 MaxInt64 与 MaxInt64-1。 |
| `M2-P2-03`：DeviceDescriptor 延迟校验 | **Resolved** | 在配置 DeviceProtocol 或 CatalogProtocol 时，`NewClient` 立即校验 DeviceDescriptor。 |
| `M2-P2-04`：签名请求 Body 上限文档/API 不一致 | **Resolved** | `MaxRequestBodyBytes` 默认 1 MiB，最多可配置 8 MiB；测试实际接受超过默认上限的 2 MiB 配置请求体，负数/超硬上限即时拒绝。 |

### 3.2 前一份复审新增三项：均在原问题范围内 Resolved

| Finding | 状态 | 复核证据 |
|---|---|---|
| `M2-RR-P2-01`：DeviceProtocol 请求 Body 早退清理 | **Resolved** | `device.go` 对注册/激活 adapter 请求调用 `guardRequestBodyClose` 并延迟关闭。新增 `TestM2DeviceProtocolRequestBodyClosedExactlyOnce`，注册、激活分别覆盖构造返回 request+error、请求校验失败、构造后取消、请求槽位拒绝、预算拒绝、RoundTripper 成功/失败和 legacy Transport 成功/失败；底层 Close 均断言恰好一次。 |
| `M2-RR-P2-02`：GET/HEAD 正向重定向状态矩阵不足 | **Resolved** | `TestM2SafeGetAndHeadCanFollowSameOriginRedirect` 已覆盖 GET/HEAD × 301/302/303/307/308，并断言目标只收到一次、最终状态成功、方法保持不变。 |
| `M2-RR-P2-03`：高层 Transport GoDoc 未说明安全方法 allowlist | **Resolved** | `transport.go` 的公开接口注释已明确 signed 请求拒绝所有跳转、跨 Origin 拒绝、所有非 GET/HEAD 方法拒绝，以及仅未签名 GET/HEAD 可考虑同源跳转；同时明确请求 Body 需同步消费/关闭且不可在 Do 返回后保留。 |

## 4. 本轮新增 Findings

### [M2-RR2-P2-01] DoSigned 在 Header 为 nil 的合法 Request 上可能 panic

- **级别：** P2
- **信心程度：** High
- **文件 / 符号 / 行号：** `client.go:282-302`，`Client.signRequest`
- **事实与触发条件：** `req.Clone(ctx)` 会保留 nil 的 Header map；代码随后对每个合法签名 Header 直接执行 `clone.Header.Add(name, value)`。标准库允许客户端 Request 的 Header 为 nil；当调用方传入 URL 有效、Header 为 nil 的请求，Signer 返回有效签名 Header 时，Add 会对 nil map 赋值并 panic，而不是返回 CoreError。
- **实际影响：** 外部请求输入能导致进程 panic；该路径发生在签名执行中，绕过了 Core 的稳定错误处理。当前测试均使用 `http.NewRequest` 创建的非 nil Header，没有覆盖 nil Header。
- **证据：** [当前 client.go](https://github.com/xiaobei206/beixiaoguo-core/blob/1bc587df51c946266581f497f0f95fd6d85ebd23/client.go#L282-L302)。本地 Go 1.23.2 标准库探针确认 `Request.Clone` 保留 nil Header，随后 Header.Add 触发 `assignment to entry in nil map`；这不是目标版本 CI 测试。
- **与既定契约的关系：** `DoSigned` 是公开的 Go 原生 API，接受 `*http.Request`。目前 API 校验没有规定 Header 必须非 nil；标准 net/http 客户端请求语义也不要求使用方必须提供非 nil Header。
- **最小修复建议：** 在向签名副本写入 Header 前，若 `clone.Header == nil`，初始化为 `make(http.Header)`；不要修改调用方原始 Request 的 Header map。
- **修复验收条件：** 增加一个将合法请求的 Header 显式设为 nil、Signer 返回正常签名 Header 的测试；断言不 panic、签名 Header 正常落在发送副本上、原始 Request 不被意外修改，并保留非法 Header 仍稳定返回 `CodeSignatureInvalid` 的测试。
- **是否阻塞：** P2；修复前不建议将公开签名入口的异常输入/空值处理视为完整。

### [M2-RR2-P2-02] 空 Method 按 net/http 语义会发送 GET，但 SigningInput 收到空字符串

- **级别：** P2
- **信心程度：** High
- **文件 / 符号 / 行号：** `client.go:250` 和 `client.go:274-288`，`Client.signRequest`
- **事实与触发条件：** Go 的 `http.Request` 文档明确规定，客户端请求的 `Method == ""` 表示 GET。当前 `SigningInput.Method` 直接使用 `req.Method`，因此 Signer 收到的是空字符串；签名后的 Clone 又保留原始空 Method，底层 HTTP 写出时会按标准库语义发送 GET。实际网络方法与交给 Signer 的方法字段不一致。
- **实际影响：** 任何依赖 method 的签名器都无法从当前 SigningInput 得知真实发送的方法；可能生成与线上请求不匹配的签名或使调用失败。此问题只在使用空 Method 的 Request 形状时触发，普通 `http.NewRequest(http.MethodGet,...)` 路径不受影响。
- **证据：** [当前 client.go](https://github.com/xiaobei206/beixiaoguo-core/blob/1bc587df51c946266581f497f0f95fd6d85ebd23/client.go#L250-L288)。本地标准库探针确认空 Method 的 Request 写出 `GET /... HTTP/1.1`；这不是目标版本 CI 测试。
- **与既定契约的关系：** M2 签名边界要求签名输入方法与实际请求一致；不是要求更改 GET/HEAD 的标准行为。
- **最小修复建议：** 在签名前将空 Method 规范化为 `http.MethodGet`，确保 SigningInput 与实际发送副本一致；或在公共 API 明确拒绝空 Method，但前者更符合 net/http 的已定义语义。
- **修复验收条件：** 构造 URL 有效、Method 为空的 Request，Signer 记录输入方法；断言输入值与网络端实际收到的方法都为 GET。保留显式 GET、HEAD 与签名请求重定向拒绝回归测试。
- **是否阻塞：** P2；签名输入和网络请求的基础语义需一致。

### [M2-RR2-P2-03] DeviceProfile 接受空白 DeviceID / InstallID，导致损坏档案被当成已注册

- **级别：** P2
- **信心程度：** High
- **文件 / 符号 / 行号：** `device.go:156-182` 的 `validateDeviceProfile`；`device.go:339-340` 的 `registerDeviceLocked`
- **事实与触发条件：** `validateDeviceProfile` 对注册身份字段只拒绝空字符串、精确值 `"0"`、超长、控制字符和分号；它没有拒绝 `strings.TrimSpace(value) == ""`，也没有要求存储值本身已被 TrimSpace。因而 `DeviceID: " "` 与 `InstallID: " "`（或带前后空格的 ID）可以通过校验。随后 `registerDeviceLocked` 仅用 `!= ""` 判断两个 ID 都存在，就跳过注册并把档案当作 Registered。
- **实际影响：** 损坏或不符合 schema 的持久化 Profile 可以跳过注册步骤，随后把空白/带外层空格的 ID 交给激活及目录适配器；故障会延迟到网络操作，且身份生命周期状态错误。真实线上会如何拒绝此类 ID 未经验证，本 Finding 不对此作猜测。
- **证据：** [validateDeviceProfile](https://github.com/xiaobei206/beixiaoguo-core/blob/1bc587df51c946266581f497f0f95fd6d85ebd23/device.go#L156-L182)；[注册状态分支](https://github.com/xiaobei206/beixiaoguo-core/blob/1bc587df51c946266581f497f0f95fd6d85/device.go#L325-L352)。同文件注册响应路径在后续将返回的 ID 先执行 `strings.TrimSpace`，说明存储的注册 ID 应是去掉首尾空白后的值。
- **与既定契约的关系：** M2 要求 Profile schema/字段校验、损坏数据和错误恢复可复现；服务端 ID 必须成对且有效才可将档案视为已注册。
- **最小修复建议：** 在 Profile 校验中拒绝仅含空白的注册 ID，并统一规定已持久化的 DeviceID/InstallID 为 TrimSpace 后的规范值；不要静默将坏 Profile 修补成未知身份。
- **修复验收条件：** 为 DeviceID/InstallID 加入空白字符串、前后空白、空值单边、`"0"` 和有效 ID 的表驱动编码/解码测试；对损坏的已存档案断言返回稳定 `CodeProfileInvalid`，不应跳过注册。
- **是否阻塞：** P2；涉及设备身份持久化与恢复语义。

## 5. Open Question / Investigation

### M2-RR2-Q1：Request.Host 覆盖值没有进入 SigningInput

- **状态：** Open Question / Investigation（尚不单独升级为确定性协议缺陷）
- **信心程度：** Medium
- **位置：** `client.go:250`、`client.go:282-303`
- **观察：** `SigningInput` 只接收 `req.URL.String()`，没有单独接收 `req.Host`。Go 的客户端 Request 支持用非空 `Request.Host` 覆盖线上 Host header；`req.Clone(ctx)` 会保留此覆盖值。因此调用方若将 URL 指向一个 host、同时设置另一个 Request.Host，Signer 可看到 URL authority，而网络端收到的 Host header 是覆盖值。当前项目没有文档明确这种 signed 请求是否支持。
- **影响边界：** 若实际签名家族把有效 Host/authority 纳入签名，该请求可能签名不一致或被路由到非预期虚拟主机；若协议明确忽略 Host 且有意支持覆盖，则影响不同。真实上游协议未实现，当前不能断言其服务端后果。
- **建议：** 在真实签名契约确认前，明确禁止 signed request 的 Host override（推荐安全默认），或扩展并测试明确的有效 authority 签名语义。至少增加针对 `req.Host != ""` 的测试与 GoDoc。
- **解除条件：** 维护者/协议负责人确认目标签名向量是否包含 Host，并由测试证明选定的 Host 行为与线上请求一致。

## 6. M1.1 历史 Carry-forward

| 历史事项 | 状态 | 复审说明 |
|---|---|---|
| M1.1-P2-1 自定义 Transport 重定向责任写入 GoDoc | **Resolved** | 最新注释已明确 GET/HEAD 白名单、跨 Origin 与签名重定向拒绝，以及自定义高层 Transport 自身责任。 |
| M1.1-P2-2 ProfileStore.Load 独立快照 MUST | **Resolved at Client boundary / Store implementation remains contractual** | 接口 MUST 和 Client `cloneProfile` 防御性复制及 alias 测试均存在；仓库尚无生产 Store 实现，未来 Store 仍需遵守原子写入/快照要求。 |
| M1.1-P2-3 signed request redirect 语义 | **Resolved** | signed/register/activate 禁止自动跟随；测试覆盖所有五种常见状态。 |
| M1.1-Note-1 HTTP/2 连接数不是请求并发上限 | **Resolved in implementation** | Core semaphore 与 operation budget 有各自实现及测试。 |
| M1.1-Note-2 Response Body 硬上限 | **Resolved** | 默认 8 MiB，有稳定超限错误和极大上限测试。 |
| M1.1-Note-3 License 待维护者确认 | **Open / Maintainer decision** | 尚未完成许可证决策；真实 adapter、协议样本、旧 SDK 或外部代码迁移前仍需处理。 |

设备轮换仍按档案标记为 **Deferred**：在获得真实失效/拒绝条件与协议契约之前不自动轮换身份。激活 HTTP 2xx Body 是否含业务级失败码（M2-Q1）依然为 **Open Question**，当前不从合成 fixture 推断真实业务结果。

## 7. 完整 M2 验收门禁与验证层级

| 类别 | 当前状态 | 能支持什么 / 不能支持什么 |
|---|---|---|
| 源码检查 | 本轮已执行到 `1bc587d` | 支持本文列明的实现判断；不能覆盖所有未来输入/线上行为 |
| 自动化测试 | 查看新增及现有测试；本会话未本地重新运行 | 测试源码对原 8 项整改有相应断言，但新 P2 尚缺回归测试 |
| CI | run #40 在源码/测试 SHA `e877983` 双版本通过；之后仅文档修改 | 证明相同源码/测试树在 Go 1.26.x/1.27.x 下通过；不是目标 SHA 的精确 run，也不是设备证据 |
| Fixture | 有本地合成 fixture 和 `httptest` 端到端流程 | 证明给定 fixture 下编排、签名边界与分页逻辑；不证明真实协议 |
| 真实上游 | **Not verified** | 无注册加密 envelope、签名向量、真实目录请求/响应 schema 证据 |
| 模拟器 | **Not verified** | 不可声称 Android/iOS 集成通过 |
| 物理设备 | **Not verified** | 无新 Core 的联网注册、激活、目录搜索闭环 |
| 老设备性能 | **Not verified** | 无当前 Core 的旧 Android CPU、内存、请求成本数据 |
| 跨平台绑定 | **Not verified / M4** | 无 gomobile/AAR/XCFramework 实际构建；不把 Go CI 当跨平台通过 |
| License / 样本来源 | **Open** | 真协议样本与迁移前必须明确许可与脱敏记录 |

ROADMAP 要求至少一轮真实设备联网联调，且当前 M2 工作范围还包括搜索以外的核心目录能力；当前交付仍只有 fixture-backed 的 `SearchCatalog` 垂直切片。即使本轮三个新 P2 修复、一个 Open Question 得到处理，完整 M2 门禁仍需要真实协议/设备/目录范围的后续证据或维护者正式批准的范围调整。

## 8. Carry-forward 登记

| ID | 级别 | 要求 | 状态 / 解除条件 |
|---|---|---|---|
| M2-P1-01 | P1 | 安全方法 GET/HEAD 重定向 allowlist | Resolved |
| M2-P2-01 | P2 | DoSigned 原始 Body 生命周期 | Resolved |
| M2-P2-02 | P2 | 极大 Response Body 限额避免溢出 | Resolved |
| M2-P2-03 | P2 | DeviceDescriptor 构造时校验 | Resolved |
| M2-P2-04 | P2 | 签名请求 Body 配置和文档一致 | Resolved |
| M2-RR-P2-01 | P2 | DeviceProtocol Body 早退关闭 | Resolved |
| M2-RR-P2-02 | P2 | GET/HEAD 五状态正向重定向覆盖 | Resolved |
| M2-RR-P2-03 | P2 | Transport allowlist GoDoc 一致 | Resolved |
| M2-RR2-P2-01 | P2 | nil Header 不得使 DoSigned panic | Open |
| M2-RR2-P2-02 | P2 | SigningInput Method 与实际 HTTP 方法一致 | Open |
| M2-RR2-P2-03 | P2 | 注册身份字段拒绝空白/非规范 ID | Open |
| M2-RR2-Q1 | Question | Request.Host override 与签名契约 | Open Question / Investigation |
| M2-Q1 | Question | 激活 2xx Body 是否含业务结果 | Open Question / Investigation |
| M1.1-Note-3 | Note | License 与外部样本/代码来源边界 | Open / Maintainer decision |
| Device rotation | Deferred | 真实失效契约确认后再设计轮换 | Deferred |
| M2 full-gate | P1 stage gate | 真实上游、真实设备联网闭环及 ROADMAP 的当前 M2 范围 | Open / Blocking |

## 9. 总结结论与下一步

**总结结论：CHANGES REQUIRED。**

上一轮复审提出的三项 P2 已被新提交实际修复，修复后的源码/测试 SHA `e877983` 由 Actions run #40 在 Go 1.26.x 与 Go 1.27.x 下成功验证。初审的 P1 和四项 P2 也仍可在其原始范围内关闭。

本轮继续审查最新代码后，新增 3 项具有可复现触发条件的 P2：
1. `DoSigned` 在合法的 nil Header 请求上可能 panic；
2. 空 Method 的标准 net/http GET 语义没有反映到 SigningInput；
3. 持久化 Profile 可接受空白注册 ID，并错误跳过注册。

另对 `Request.Host` 覆盖与签名 authority 的一致性提出 Open Question；没有真实协议证据前不把其服务端影响断言为确定缺陷。

当前不能批准完整 M2 或据此进入 M3。后续应先修复新增的 P2 并增加强断言回归测试，按新的源码 SHA 跑完整双版本 CI；再补齐真实注册/激活/搜索协议证据、真实设备联网闭环、当前 M2 范围内的目录能力，以及旧 Android 资源测量。License 决策和激活业务码问题按已有门禁分别处理。

## 10. 文档与并行开发说明

- 本报告作为独立 follow-up 文件新增，不修改或覆盖原始 M2 审核报告，也不覆盖上一份复审报告。
- 本报告只包含审查记录；没有修改产品实现、README、HANDOFF、ROADMAP、AGENTS、Release、Secrets、License 或其他仓库。
- 本报告基于固定 target SHA `1bc587df51c946266581f497f0f95fd6d85ebd23`。如 main 再前进，必须重新核对差异，结论不自动适用于新 SHA。

## 11. Re-review 记录

| 日期 | 目标 SHA | 代码/测试验证 SHA | 结果 | 剩余项 |
|---|---|---|---|---|
| 2026-12-03 | `7502017c4b103eb500b24418faaec54cb5ea046c`（初审目标） | `233201d5ea2e19e1fed7187740bca55822997ce5` | CHANGES REQUIRED | 原 P1 + 四项 P2 |
| 2026-12-03 | `b0bf0305e3fabd8326693fe748d79b022be084ac` | `17810e6ef0a7acc57790593123e4db8ba5ee5999` | CHANGES REQUIRED | 三项新 P2；完整 M2 门禁未完成 |
| 2026-12-03 | `1bc587df51c946266581f497f0f95fd6d85ebd23` | `e8779831cb666ca942cf5bac2788bc57b2989d61`（CI #40 通过；之后仅文档差异） | **CHANGES REQUIRED** | 新增 3 项 P2、1 项 Open Question；完整 M2 门禁未完成 |
