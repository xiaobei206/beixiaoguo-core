# 测试与验证策略

## 1. 测试金字塔

### 单元测试
- 纯数据模型、错误分类、播放结果验证、缓存和预算逻辑。
- 不访问真实网络，不依赖设备 ID 或外部服务。
- 关键分支应可由表驱动测试穷尽。

### 协议 fixture 测试
- 使用 `testdata/protocol/` 中的脱敏 JSON 样本。
- 使用 fake Transport 捕获方法、URL、Query、Header、Body 与调用顺序。
- fixture 记录样本来源、采集日期、协议路径和脱敏状态。
- 同一个响应应有正常、缺字段、字段类型变化、空结果和异常数据场景。

### 契约测试
- 验证请求构造、签名输入、签名家族、关键 Header 和 body。
- 比较 Android/iOS 绑定暴露的类型与错误语义。
- 不把密钥、Cookie、token 或完整设备 ID 写入测试断言输出。

### 集成测试
- 本地 fixture server 覆盖完整 Client 调用流程。
- 测试取消、超时、重复调用、并发安全、设备恢复、请求预算和日志脱敏。
- CI 不依赖线上接口可用。

### 真实设备测试
- 在维护者可用的低端 Android、主力 Android 上验证。
- iOS 在绑定阶段加入真实设备检查。
- 记录设备型号、系统版本、Core commit、应用版本、动作步骤、结果与资源数据。
- 模拟器通过不代替实机通过；旗舰设备通过不代替低端设备通过。

## 2. 播放专项覆盖矩阵

| 场景 | 预期 |
|---|---|
| single 成功 | 不发起后续路线 |
| single 空/无效模型 | 按策略进入 multi |
| multi 成功 | 不发起 video_tab/legacy |
| video_tab 成功 | 不发起 legacy |
| 前路线明确 404/405 | 按路线能力策略降级 |
| 401/403/签名失败 | 按终止类策略处理，不做无意义 codec 扇出 |
| 429 | 有界退避或返回；不触发请求风暴 |
| 5xx/Transport 错误 | 有界 retry，遵守总 deadline |
| 设备拒绝 | 只按明确策略刷新设备并有限重试 |
| context cancel | 立即停止后续请求 |
| fallback_api 多变体 | 成功即停；终止错误不继续 |
| 主/备用流 DRM 冲突 | 不产生密钥不一致的合并模型 |
| 混合加密与明文流 | Protected 语义明确且密钥关系安全 |
| 编码差异 | 设备能力选择可解释、可测试 |

## 3. DRM 专项测试

至少包含：
- primary / alternate 相同 KeyMaterial；
- primary / alternate 不同 KeyMaterial；
- 一侧加密、一侧明文；
- 同清晰度但不同 URL/codec/encryption；
- stream 被替换、追加和去重；
- KeyMaterial 缺失、格式异常或无法解包；
- 未选中的 protected stream 不影响当前选中 stream 的语义，且不能误报为全模型安全；
- 日志、错误和序列化结果不泄露 KeyMaterial。

若模型无法安全表示多个 key context，应拒绝合并或返回独立候选结果，不允许静默覆盖密钥。

## 4. 测试命令基线

M1 已提供并实际执行 Go Core 命令：
- `make fmt-check` / `make lint`
- `make test` / `make test-go`
- `make test-race`
- `make build`
- `make bench`

Android AAR 与 iOS XCFramework 的构建命令留到 M4，在具备 Android SDK/NDK 或 macOS/Xcode 的环境实际验证后再加入。

## 5. CI 要求

- Pull Request/主分支对 Go 测试、vet、格式与生成代码执行检查。
- Android AAR 与 Kotlin 测试纳入 CI。
- iOS XCFramework/Swift 测试使用合适的 macOS runner。
- CI fixture server 仅监听本地，不调用真实第三方 API。
- 对构建产物上传 artifact，记录校验和及来源 commit。
- 只有实际 GitHub Actions run 为成功才标记 CI passed。

## 6. 测试数据安全

- fixture 中删除或替换设备标识、账号信息、Cookie、token、签名、密钥及个人数据。
- 对 URL 查询参数做白名单保留，非必要字段全部脱敏。
- 不把完整原始抓包直接提交到公开仓库。
- 若某个协议样本无法安全公开，保留可复现的结构化脱敏样本和本地测试说明。

## 7. M1 实际命令与覆盖

当前 Makefile 提供并在开发容器上实际执行过：

- `make fmt-check` / `make lint`：gofmt 与 go vet。
- `make test` / `make test-go`：普通单元和本地集成测试。
- `make test-race`：race detector。
- `make build`：Go packages build。
- `make bench`：Client 初始化及 fake Transport 基准。
- `go mod verify`：模块校验（M1 无第三方模块依赖）。

测试覆盖本地 fixture server 的 HTTP method/path/header 与响应解析、fake Transport 注入、ProfileStore fake 的 save/load/delete、请求超时、调用方取消、Transport 返回 response+error 时的响应体清理、输入校验和错误消息脱敏。

本地执行环境只有 Go 1.23.2；为执行源码 smoke test，测试期间临时将 go.mod 版本改为 1.23.0，测试完成后恢复提交值 1.26.0。因此这不是 Go 1.26/1.27 工具链通过证明。最终 CI 必须查对应 push commit 的 GitHub Actions 实际 run。

本阶段 CI 只覆盖平台无关 Go Core，不覆盖 gomobile、Android AAR 或 iOS XCFramework。

## 8. M1.1 网络安全与所有权回归

- 默认 Transport 跨 Origin 重定向必须被拒绝，并验证目的服务器没有收到自定义签名 Header；同 Origin 重定向保留兼容测试。
- 使用确定性的网络错误 stub，对 `net.DNSError` DNS 超时、`net.OpError` 拨号超时及 `net.Error.Timeout()` 验证 `CodeTimeout`；此测试不发起真实 DNS 请求。
- 本地服务器先 flush 响应头，再延迟响应体；验证 Body.Read 返回的超时被稳定分类为 `CodeTimeout`。
- 使用保留输入切片的 ProfileStore fake，验证调用方在 `SaveProfile` 后修改原始 `[]byte` 不会改变 Store 接收到的数据。
- 以上均为本地 fake/httptest，不访问真实 DNS、第三方 API 或用户设备。


## 9. M2 设备、签名、目录与资源边界测试

当前 M2 本地 fixture 覆盖：
- DeviceDescriptor 校验、随机匿名身份生成、schema v1 编码/解码和非法数据拒绝。
- ProfileStore.Load 返回内部切片别名时，Client 的防御性拷贝不会向外暴露；Store 自身仍必须遵守独立快照 MUST 契约。
- 注册 POST → 激活 GET → signed catalog GET 的完整本地服务器调用顺序、注册/激活幂等性和目录分页解析。
- 已签名 GET/POST 对 301、302、303、307、308 的自动重定向全部拒绝，目的服务器没有收到第二跳请求。
- 签名器不得改变 origin/path，不得注入 Cookie 等凭据/framing headers；缺少 Signer/DeviceProtocol 时必须明确失败。
- DoSigned 接受 nil Request.Header；签名头只写入副本，原始请求仍保持 nil Header。
- Request.Method 为空时，SigningInput.Method 与实际发送方法都规范化为 GET；显式 GET/HEAD 路径维持原行为。
- Request.Host 与 URL.Host 不同的签名请求在调用 Signer/Transport 前返回 CodeSignatureInvalid；没有把 Host 覆盖值静默纳入未验证的签名输入。
- 普通 Do 仅允许未签名 GET/HEAD 同源跳转；OPTIONS、TRACE、PROPFIND、LOCK、PURGE、未知自定义方法和 POST/PUT/PATCH/DELETE 对 301/302/303/307/308 均拒绝第二跳，返回 CodeRedirectRejected。
- 普通未签名 GET/HEAD 同源重定向对 301、302、303、307、308 分别做正向回归，断言目标只收到一次请求且方法保持 GET/HEAD。
- DoSigned 的原始请求 Body 在成功、签名器失败和请求体超限路径均关闭恰好一次；目录 adapter 构造的请求 Body 也由 SearchCatalog 在所有返回路径关闭。
- DeviceProtocol 的注册/激活请求 Body 在 Build 返回“非空 request + error”、请求校验失败、构造后取消、并发槽位拒绝、请求预算拒绝、RoundTripper/legacy Transport 成功和发送失败时均由 Core 清理；底层 Body 关闭计数始终恰好为 1。
- Response Body 超过配置上限时返回 CodeResponseTooLarge；MaxInt64 与 MaxInt64-1 上限读取测试不会 panic。
- MaxRequestBodyBytes 默认 1 MiB；测试确认配置为 2 MiB 后可实际签名并发送超过默认 1 MiB 的请求体，负数或超过 8 MiB 直接被 NewClient 拒绝。
- 若配置 DeviceProtocol 或 CatalogProtocol，缺失/零值 DeviceDescriptor 在 NewClient 阶段返回 CodeInvalidArgument，不推迟到首次注册/搜索。 
- 注册身份 DeviceID/InstallID 必须同时为空（待注册）或同时为非空规范值；仅空白、首尾空格、单边缺失和精确值 `0` 均在 Profile 编码/解码时返回 CodeProfileInvalid。
- 已存储的空白注册身份档案返回 CodeProfileInvalid，不会被当成已注册身份跳过注册步骤。
- request budget 在一次 operation 内跨注册/激活/目录交换共享；超过上限返回 CodeRequestBudgetExceeded。
- 达到 Client 并发槽位上限时快速返回 CodeConcurrencyLimit，响应体关闭后释放槽位。
- 响应体 deadline/cancel 在 Body.Read 阶段仍能分类；race detector 检查 timeout cleanup 的并发安全。

上述 M2 端到端 server 使用的是仓库内合成 fixture，不访问真实服务，不能作为真实上游协议或实机兼容证据。最终提交 SHA `ae5d9b4a46da915f5496afcc488437194a652574` 的 [Go CI run #45](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47059854637) 在 Go 1.26.x 与 Go 1.27.x 的 go mod verify、gofmt、vet、test、race、build 全部通过。此前 run #41/#42 的 vet 失败及 run #43 的测试失败已按实际日志修正，run #44 通过了修复后的源码/测试；run #45 又验证了最终 GoDoc commit。失败记录不计为通过。本地 Go 1.23.2 临时环境只可作补充，不代替 Go 1.26/1.27 Actions。


## 10. M3 第一版播放编排与 DRM 边界测试

本节测试由 fixture protocol + 本地 fake RoundTripper 执行，不访问真实红果服务：
- 四条路线固定顺序；任一路线首次成功并选出流后不再访问后续路线。
- single/multi 仅 2xx 空响应重试一次；video_tab bodyless GET 使用非 nil 空 signing body，可对明确的空结果/404/405尝试第二 host；Legacy 仅一次。
- 401/403、429、5xx、签名/设备拒绝、请求取消、deadline、budget exhausted 均不会盲目推进后续路线。
- 404/405 无 route-level 证据不降级；fallback_api 404/405 需要独立的 variant-level 证据。
- 主结果有效可选时不调用 fallback_api；fallback 选择成功即停止后续变体；一次 ResolvePlayback 的 fallback 变体全局最多 5 次；fallback 429 只发一条备用请求。
- fallback URL allowlist（HTTPS fqnovel.com/snssdk.com）、只替换 codec 查询参数并保留签名查询片段；fallback 结果替换原候选而不是合并跨响应 streams。
- 默认播放总预算 14，可配置上限 64；预算跨设备注册/激活、全部路线和 fallback 共享一个 requestBudget；并发槽位和 Body 上限仍由 M2 Client 管理。
- 明文/加密混合流、所有流受保护语义、缺失/非法 KeyMaterial、过期媒体 URL、同清晰度不同 codec/Encryption/KeyMaterial 独立关联。
- codec 能力由调用方输入；支持 codec 被筛选，能力未知与支持已确认分开表达。
- KeyMaterial 不进入 JSON、默认格式化文本和诊断；FallbackAPI、媒体 URL、签名参数不进入诊断。
- synthetic `testdata/m3/playback-candidate-clear.json` 只覆盖归一化 DTO，不是服务端原始响应。

本次新增 27 项 `TestPlayback*` 测试由 fixture protocol + fake RoundTripper 执行。GitHub Actions [run #54](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47074891215) 在精确 SHA `2bd43050cbe0a4a04d7553b353b6e7ea7abf33fb` 上，Go 1.26.x 与 Go 1.27.x 均通过 go mod verify、gofmt、vet、普通测试、race、build。早期 run #46–#53 的失败未计为通过，最终修正后由 #54 完整验证。该测试集不覆盖真实 V5/Legacy parser、Spade Derive、真实设备播放和解密，均为 Not Verified。


## 11. M3 独立审核 P1/P2 回归（2026-12-03）

- P1-01：预签名请求在共享 signed-policy 边界拒绝非空且与 URL authority 不同的 `Request.Host`，错误码为 `CodeSignatureInvalid`。分别覆盖 Legacy route 和 `fallback_api`，断言请求未到达 RoundTripper/Transport，且签名类终止错误不会使状态机继续降级。
- P2-01：播放预检错误包装保留原始 Core ErrorCode。测试分别验证注册请求构造失败、ProfileStore Load/Save 失败、ProfileStore 未配置、档案解码无效、激活请求构造失败；另验证 ProfileNotFound 代表未注册档案并按生命周期进行注册，不会被误当成已失败的 ProfileNotFound。
- 该代码/测试 SHA `c7f1c3cd6f82d3bcd535a35297ce5c2bd4ebeafa` 的 GitHub Actions [run #56](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47081407322)：Go 1.26.x / Go 1.27.x 的 go mod verify、gofmt、vet、test、race、build 均成功。
- 独立审核原报告结论仍为 CHANGES REQUIRED；修复后的新 SHA 尚待独立 Reviewer targeted re-review。代码测试通过不是审核结论，也不替代真实服务/设备验收。


## 10. v1.0.3 Search / Series Detail adapter

- `catalog_v103_test.go` checks ordered search query construction, the `video_detail` POST body, baseline request headers, numeric/string IDs, object/array `video_data`, cursor handling, episode numbering, missing playability tri-state, malformed/service-error responses and Core lifecycle wiring.
- `testdata/m2/v103-search-response-shape.json` and `testdata/m2/v103-series-detail-shape.json` are **synthetic shape fixtures**, not raw live captures; IDs/names are test values and image links use `media.invalid`.
- On code/test SHA `616364f19cc2cb8d2ad07068b322334a891d31e7`, Actions [run #58](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47085848223) passed dependency verification, formatting, vet, standard tests, race tests and builds on Go 1.26.11 and 1.27.4. Run #57 failed only the format gate on the pre-format SHA; the current SHA includes the format fix.
- These tests do not verify the service's signature acceptance, device registration, guest cookies, real response schema or physical-device behaviour. `Protocol-Verified` remains Open; `Device-Verified` remains Not verified.


## 11. v1.0.3 signer / registration / activation / heartbeat

- `internal/v103sign` retains the v1.0.3 request signer and upstream signature test vectors; `V103Signer` is scoped to the currently implemented search GET and single-series detail POST. It must preserve request origin and path and omits empty optional headers.
- `V103DeviceProtocol` tests decrypt its local tt-data envelope and inspect the gzip plaintext, digest, bootstrap device fields, numeric/string registration IDs, EGDI parsing, and required headers.
- Local `httptest` lifecycle test checks initial `device_register` → heartbeat `device_register` → `app_alert_check`, verifies heartbeat keeps the original device/install identity, and persists server-issued EGDI and guest cookies.
- Heartbeat tests are local contract tests only. They do not prove the service accepts the request or returns the exact same cookies/EGDI in production.
- `catalog_v103_test.go` checks persisted guest Cookie is included on search only when `ttreq` is present.
- Exact code/test SHA `304c5e5302cff955c5d6a64cdee2f3e9da6726cb`: Actions [run #70](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47098088220) passed Go 1.26.11 and 1.27.4 on go mod verify, gofmt, vet, standard tests, race tests and build.
- `Protocol-Verified` and `Device-Verified` remain Open / Not verified until sanitized live traffic and actual handset/TV operation validate the chain.


## 12. Heartbeat success / rejection / cooldown

- `TestV103ActivateDeviceRunsRegisterThenHeartbeatAndActivation` verifies first registration uses the unregistered profile, heartbeat is a second POST to the same registration endpoint, its decrypted tt-data plaintext contains the exact existing device/install IDs, and activation follows it. It also verifies returned EGDI and allowlisted cookies persist.
- `TestV103HeartbeatMismatchDoesNotRotateIdentityOrRefreshGuestState` returns a different identity pair and malicious replacement EGDI/cookies; Core must retain the original IDs and guest state, still complete activation with the original IDs, record the attempt time, and suppress another heartbeat inside the 30-minute cooldown.
- The implementation stores both heartbeat timestamps in `DeviceProfile`; the initial register body sends zero IDs, whereas heartbeat serializes the existing registered IDs.
- Exact code/test SHA `86593b11eae29c4f72ce04bdd721ba9e14cf7c6b`: [Actions run #76](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47099641668) passed Go 1.26.11 and 1.27.4 including gofmt, vet, tests, race and build.
- Local test-server success still does not prove production service acceptance or handset/TV behaviour.

## 13. v1.0.3 Playback adapter 与媒体密钥回归

新增 `playback_v103_test.go` 覆盖：
- single/multi V5 的 endpoint、查询参数、Content-Encoding、gzip JSON body、匿名 Cookie/region headers 与默认 content_type；并把完整请求交给 `V103Signer` 进行本地签名适配回归。
- video_tab GET 的 bodyless request + non-nil empty signing input、固定参数及默认备用 host 顺序；自定义 origin 不启用未经确认的备用 host。
- single/multi V5 必须使用主机 A；只有 video_tab 使用 B → A 的双主机 failover。回归测试分别断言 single/multi 指向 A、video_tab 第一次 B 第二次 A。
- single/multi/video_tab 共用有序 V5 查询构造，必须携带 `rom_version` 并位于 `iid` 之前；`DeviceDescriptor.ROMVersion` 显式值优先，否则按 v1.0.3 规则从 Build 追加 `+release-keys`，不硬编码具体设备 ROM。
- Legacy POST 使用独立 Argus/Ladon/Gorgon/Helios/Khronos 预签名，不生成 V5 Medusa，也不经过 V5 signer 重签。
- 播放响应中 `video_model` 字符串模型、`video_model_data[episodeID]`、video_list map/array、主备 URL、媒体时长/URL expiry、mixed clear/protected streams、fallback_api 及 nested fallback envelope。
- 非零业务码保持终止、protected metadata 缺失 wrapped key 时 fail closed、错误 Origin scheme 拒绝、Base64 URL 解码和 selected-stream key isolation。

新增 `internal/v103media`：
- AES-CBC/key_seed URL envelope 测试包含明文、Base64 与固定加密向量；错误 seed、padding 和格式必须失败。
- Spade 派生以公开 v1.0.3 episode/series 回归向量校验 AES key 与 scheme version，并拒绝空/损坏数据。
- `PlaybackSelection.DeriveContentKey` 只派生当前选中 Stream 的包装密钥；clear stream 必须返回错误，派生值默认 String/GoString 脱敏。

以上全为本地纯函数与合成响应测试。即使 Go CI 全绿，也只证明实现与固定兼容向量一致；不证明红果服务当前接受请求，也不证明 MediaCodec、ExoPlayer 或电视硬件可以完成真实 CENC 解密和持续播放。当前代码提交的 Actions 结果会在 HANDOFF 最新记录中补充。
### 当前 M3 adapter 精确 CI 证据

- Code/test SHA `3bc093e326e47e05665a998112ea44b0159e2a5d`。
- Actions [Run #90](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47123073431)：Go 1.26.11 / Go 1.27.4 均通过 `go mod verify`、gofmt、vet、test、race、build。
- 早期的同切片提交曾在格式检查和 vet 阶段失败；已通过逐条修正后重新提交。最终 SHA 的两个 job 全部成功，不能把早期失败 run 算成最终通过。
- 该 CI 不会请求外网播放 endpoint，测试继续只使用本地 fake transport、合成 JSON 与固定回归向量。
### 当前 M3 协议修复 CI 证据（2026-12-03）

- 请求主机与 `rom_version` 修复代码：`e54b3c0cfe5be3d490c8aa77b921e747b5d88e79`。
- 首轮 Actions [Run #93](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47128549036) 在两个 Go 版本的 `make fmt-check` 阶段失败；日志只指出 `device.go` 字段对齐和 `playback_v103_test.go` map 字面量对齐。此结果不计为测试通过。
- 纯格式修正提交：`da341dbb67687af85fc2c8894dcace5bea2b1003`；精确 SHA 的 Run [#94](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47129205221) 状态与 job 结果由 HANDOFF 最新记录维护。
- 测试仍为本地协议构造与固定源码契约回归，不发起真实上游请求；Protocol-Verified 和 Device-Verified 不随 CI 自动关闭。

### M3 partial fallback candidate 与端到端回归（2026-12-03）

- `TestV103PlaybackAdapterPreservesFallbackAPIWhenPrimaryModelFails` 覆盖 entry fallback 在空 `video_list` 时保留，以及嵌套 model fallback 在 invalid expiry 时保留。
- `TestV103PlaybackClientUsesFallbackAPIAfterPrimaryModelParseFailure` 通过真实 `V103PlaybackProtocol`、`V103Signer`、Core client 和 fake RoundTripper 模拟注册后调用 single V5：主响应无可用流但带 fallback_api，确认备用 GET 的 host、原签名 query、codec variant、结果 streams 与精确请求顺序。
- 实现提交 `33da77f`，端到端测试 `c6f0566`，格式提交 `533c269`。Actions [Run #99](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47131319132) 对精确 SHA `533c2699d02e5a789d9256bafa60b02218a2ba4e` 的 Go 1.26.11 / 1.27.4 均通过 verify / format / vet / test / race / build。
- Run #95 的 nested JSON 转义问题、Run #96 的 map gofmt、Run #98 的额外空行 gofmt 已修复并在更后面的精确 SHA 重新验证；历史失败如实保留，不与最终 CI 结果混为一谈。
- 测试仅本地 fake transport。真实上游 fallback 返回 shape、请求签名接受、最终媒体可下载、CENC 解密及电视/iOS/Android 播放仍未验证。

## 14. ByteVC2/VVC 过滤与真实 Core fallback 回归

- `TestV103PlaybackAdapterFiltersByteVC2WhenCompatibleStreamsExist` 验证混合流只移除 ByteVC2/VVC，并保留 H.264、HEVC、ByteVC1。
- `TestV103PlaybackAdapterRejectsOnlyByteVC2AndVVCStreams` 覆盖 `bytevc2`、`bvc2`、`vvc`、`h266` only；错误类型为 `PlaybackFailureNoCompatibleStream`，Stream 列表清空但 `fallback_api` 不丢失，且该失败可被既有有限状态机降级。
- `TestV103PlaybackClientUsesFallbackAPIAfterOnlyByteVC2PrimaryModel` 经 Core signer、V103 adapter、请求预算与 fake Transport 回放：首个 single V5 只返回 ByteVC2，随后 fallback GET 返回 H.264；验证 fallback 诊断、最终 H.264 选择和请求顺序。
- 对照源为固定 `openhongguo v1.0.3` 的 `internal/protocol/parse.go`；它会将 bytevc2/bvc2/vvc/h266 过滤，ByteVC1 和 HEVC 保留。
- 实现提交 `659417ff81ec2e608901ede30e5c2ae152e36426` / Actions [Run #100](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47132450378)；端到端测试提交 `099099882190ac7d4934ab80a664822d4bede87e` / Actions [Run #101](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47132740388)。两者 Go 1.26.11 / 1.27.4 双矩阵 verify、gofmt、vet、test、race、build 全部通过。
- 测试用本地 synthetic responses/fake Transport，不是线上抓包，不证明真实设备硬解或持续播放；这些事项仍需最终人工验收。

## 15. Mobile façade 与 M4 绑定产物验证

### Go 单测与 API 边界

- `TestNewClientRequiresValidDeviceWhenProfileIsAbsent`、`TestNewClientRestoresDeviceFromSavedProfile` 和 `TestNewClientRejectsInvalidRestoredProfileContents` 验证新档案、恢复路径及整个 `DeviceProfile` 的语义校验；不要只以 `json.Valid` 证明档案有效。
- `TestDecodePlaybackOptionsIsStrictAndBounded` 验证 options JSON 的字段白名单、输入大小与 codec 限制。
- `TestMobileFacadeExportedSignaturesUseOnlySupportedTypes` 检查导出的移动 façade 签名仅使用 gomobile 可表达的基本类型。
- `TestMobileFacadeDoesNotExportProtectedContentKeys` 防止移动 API 意外添加派生内容密钥/KeyMaterial 导出方法。播放结果只提供常规元数据、受保护状态与诊断。
- `TestResetProfileCancelsActiveOperationAndCreatesNewAnonymousIdentity`、`TestCancelStopsAnInFlightMobileOperation` 覆盖取消、等待、显式重置和操作后的档案生命周期。
- `TestOperationTimeoutStopsAnInFlightMobileOperation` 使用阻塞的本地 HTTP handler 验证单次 operation timeout 会真正取消在途请求，并将结果映射为稳定 `timeout`，而不是 `canceled`。在 SHA `b4b9d49` 的 Go CI run #133 中通过两个 Go 版本及 race。

### 干净 checkout 的绑定构建

- 绑定目标固定为 `./bindings/mobile`，不把根包绑定为 Java/Objective-C API。
- `go.mod` 显式登记固定版本的 `gomobile`/`gobind` 工具和 `x/mod`、`x/sync`、`x/tools` 间接依赖；`go.sum` 已纳入仓库。`make install-gomobile` 只执行 `go mod download`、`go mod verify`、`go list golang.org/x/mobile/bind` 和两个固定工具的安装，不在构建时隐式修改依赖图。干净 checkout 的 Android 与 iOS job 已实跑通过。
- Mobile bindings CI 需分别成功执行 Android AAR（ARMv7 + ARM64）和 iOS device/simulator XCFramework；同时检查 AAR ZIP 与 XCFramework `Info.plist`。
- 新 workflow 会在构建后生成 `BUILD-INFO.txt` 和 `SHA256SUMS`，内容记录源码 commit、workflow run、Go/gomobile 版本及目标平台。上传前在 runner 上校验 manifest；下载后应再次用 `sha256sum -c SHA256SUMS`（Linux artifact）或 `shasum -a 256 -c SHA256SUMS`（macOS artifact）复验。
- AAR 与 XCFramework 必须对应相同的 `core_commit`。SHA `b4b9d49` 的 [Mobile bindings run #17](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47153810356) 已生成 [Android AAR](https://api.github.com/repos/xiaobei206/beixiaoguo-core/actions/artifacts/15750226710/zip) 与 [iOS XCFramework](https://api.github.com/repos/xiaobei206/beixiaoguo-core/actions/artifacts/15749369850/zip)。我下载后再次执行 manifest 校验，全部通过；两份 artifact 的 `GO-SUMS.txt` 均与 main 的 `go.sum` 逐字节一致。不要将不同 SHA 的平台产物打包成同一个 SDK release；不要将旧 run 的 artifact 当作当前 main 构建结果。

### 仍然独立的验收

CI 产物结构和 hash 验证不替代 Java/Objective-C 实际 API inspection、真实 App 集成、Android/iOS 设备生命周期、长时间播放、旧设备资源测量或线上服务兼容检查。上述内容按 M4/M5 与最终人工验收记录分开维护。

### SHA `b4b9d49` 双平台绑定验收记录

- Go CI [run #133](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47153810325)：Go 1.26.x/1.27.x 完整通过。
- Mobile bindings CI [run #17](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47153810356)：Android AAR 与 iOS XCFramework 两个 job success。
- Android API 用 `javap -public` 读取 `classes.jar`；iOS API 从 `Mobile.objc.h` 读取。两个 ABI 均未暴露派生内容密钥或 KeyMaterial 方法。完整签名见 [MOBILE_BINDINGS.md](MOBILE_BINDINGS.md)。
- 两个 artifact 下载后使用 `sha256sum -c SHA256SUMS` 复验成功，且 manifest 的 `core_commit`、`workflow_run_id` 完全一致。Android 包内含 ARMv7/ARM64；iOS 包含 device ARM64 与 simulator ARM64/x86_64。
- 绑定产物和 CI 仍不能代表真实 app、服务端授权响应、硬件解码/播放或低端设备资源已通过。
## 16. 动态 DASH 视频与音轨解析

- `TestV103PlaybackAdapterParsesDynamicDASHVideoAndAudio` 覆盖 `dynamic_video.dynamic_video_list` 的 DASH 视频表示和独立 `dynamic_audio_list` 音轨解析；同时将 candidate 交给 `buildPlayback`，确认最终 `Playback` 保留 `AudioURL` 和 DASH stream，防止解析层成功但模型构建阶段丢失音轨。
- `TestV103PlaybackAdapterRejectsTooManyDynamicRepresentations` 与 `TestV103PlaybackAdapterRejectsTooManyDynamicAudioTracks` 分别验证视频表示与动态音轨超过 32 条时明确拒绝，避免异常响应放大内存/处理成本。
- 精确 SHA `d0aa79490a940cd95f6b29212a90bc33c7250a6c` 的 Go CI [run #139](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47156742725) 在 Go 1.26.x / 1.27.x 两个矩阵均成功。Mobile run #23 的 Android binding 已成功；iOS job attempt 2 仍待完成，不能把 Go CI 结果代替 iOS 构建结果。

## 2026-12-04 catalog and binding CI checkpoint

Source SHA: `dfec7ff11d29202cdba32b60d6fdd8166a2f5563`

| Workflow | Run | Result | Scope |
|---|---:|---|---|
| Go CI | [47184536217](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47184536217) | PASS | Go 1.26 and 1.27; formatting, vet, unit tests, race tests and package build |
| Mobile bindings CI | [47184536037](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47184536037) | PASS | Android AAR; iOS XCFramework for device/simulator; archive verification |

The tests added for the catalog surfaces use local synthetic HTTP fixtures and exercise request construction, signing integration, device registration/activation reuse, response parsing, bounds and cursor continuation. They do **not** call the live upstream service and must not be interpreted as live-account compatibility evidence.

### Catalog regression areas added

- Suggestions: structured result array, plain-string fallback, numeric/string response code, invalid prefix rejection.
- Search cues: prompt list parsing and service-error handling.
- Hot search: Lynx inline/string forms, work/topic boards, numeric/string IDs, output bounds and unsafe URL/text rejection.
- Short rank: selector/sub-selector decoding, work and actor rows, mixed numeric/string fields, first/next-page request shape, session/filter IDs, actor filter omission, cursor round-trip and content/board binding.
- Shared policy: signed GET uses Core transport and activated device lifecycle; bounded response parsing and redirect policy remain in Core.

The final user verification remains a separate step: connect consuming apps, exercise live service behaviour, and test on target Android/iOS devices.


## 7. Generic v1.0.3 sign_v3 regression gate (2026-12-04)

`internal/v103sign/sign_v3_test.go` and `v103_signer_test.go` cover:

- Fixed `ts` with bounded 128-millisecond `_rticket` search and branch-0 selection.
- Full Argus/Ladon envelopes (not short timestamp-only placeholders), zero Gorgon flags, and shared Gorgon/Helios randomness.
- Deterministic signatures under injected entropy; exact POST-body binding and `x-ss-stub`.
- Medusa's observed digest scope: query plus body MD5; changing only the absolute request origin does not change Medusa. Separate Core integration assertions ensure the signed URL retains the actual host/path.
- Invalid HTTPS base URL, userinfo, query/fragment and timestamp rejection.

For source SHA `7d214ffba6985b33f39041a9a9dbaaa4557e1cb4`, GitHub Actions [Go CI run #47191051962](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47191051962) passed verify, format, vet, tests, race and build on Go 1.26.x and Go 1.27.x.

This is deterministic/local compatibility testing only. No real account registration, catalog request or live playback endpoint is called by these tests. Protocol-Verified and Device-Verified remain Open.
