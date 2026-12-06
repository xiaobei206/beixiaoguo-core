# M2 协议与请求边界

**状态：** 本文最初记录 M2 第一版边界；后续 v1.0.3 搜索/详情、签名和设备注册/激活/heartbeat 已由主线提交吸收。当前代码实现不代表线上 Protocol-Verified 或 Device-Verified。  
**范围：** 设备档案、匿名注册/激活/heartbeat、Transport、Signer、搜索、发现/榜单、上新日历、Person profile/works、小说分类、单作品详情与 episode list。  
**阶段边界：** Playback/DRM 属于 M3；gomobile/Android/iOS 绑定属于 M4；Android UI 属于 M5。

## 1. 分层规则

根包采用轻量模块化单体。Core 管理状态和 I/O；协议 adapter 只构造和解析数据，不得隐藏网络请求。

- DeviceProtocol：构造匿名注册 POST、解析注册响应、构造激活 GET。
- CatalogProtocol：构造目录搜索 GET、解析分页响应；`SeriesProtocol` 扩展负责单作品详情 POST 与 episode list 解析。
- Signer：输入不可变的请求快照，返回签名后的 query URL 和 signature headers。
- Transport：历史兼容的高层 Do 接口；自定义实现必须自行遵守重定向规则。
- RoundTripper：首选注入面；Core 包装为 http.Client，可统一执行重定向和请求策略。
- ProfileStore：应用侧存储；必须返回独立快照，Save 必须原子化。

Adapter 的 Build*/Parse* 方法不得执行网络 I/O、读写 Store、写日志或修改传入 profile。所有网络交换必须经过 Client 的 timeout、body limit、concurrency 与 request budget。若配置 DeviceProtocol 或 CatalogProtocol，NewClient 会即时校验 DeviceDescriptor；不会静默合成一个未经批准的设备型号。

## 2. 设备档案

当前 schema v1 只包含：
- 本地生成的 CDID、OpenUDID、ClientUDID、OAID、ReqID；
- 创建档案时固定的 DeviceDescriptor（包含可选 `ROMVersion`，供后续 v1.0.3 V5 播放签名查询使用）；
- 注册服务返回的 DeviceID、InstallID；
- 创建/注册时间戳。

当前刻意不持久化 access token、device token、Cookie、播放 attestation 等字段；这些字段的真实生命周期、保护方式和必要性尚未完成审查。

每个身份字段由 crypto/rand 生成；测试可注入确定性 entropy。Pending Profile 的 DeviceID/InstallID 必须同时为空；Registered Profile 必须同时为非空规范值，禁止仅空白、首尾空格、精确值 `0`、超长值或控制字符。档案编码/解码均执行此校验，损坏数据返回 CodeProfileInvalid，不会静默修补或误判为已注册。设备注册成功后必须同时获得有效 DeviceID 与 InstallID，随后才持久化成功档案。注册失败不轮换身份。当前实现没有自动轮换策略。

ProfileStore.Load 的 MUST 契约：
1. 返回给调用方的 Profile.Data 必须是 Store 内部数据的独立副本；
2. 调用方修改返回切片不得修改 Store 内部状态；
3. Load/Save/Delete 均支持 context 并发安全；
4. Save 必须原子保存完整 profile，不允许半写入；
5. 不存在档案使用 ErrProfileNotFound 表示。

Client 再做一次防御性复制，但这不豁免 Store 实现契约。档案序列化上限默认 64 KiB。

## 3. 注册与激活状态

单个 Client 的设备生命周期串行化，避免两个并发目录调用同时创建身份。注册和激活可独立调用，也由 SearchCatalog 作为前置条件自动执行。

- 首次调用：本地生成档案并先保存 Pending Identity；
- 发送注册 POST，解析 DeviceID/InstallID；
- 两个 ID 都有效后再保存 Registered Profile；
- 目录调用前激活一次；激活结果只在当前 Client 内存记忆，重启后可再次激活；
- 取消、超时、注册失败与激活失败均返回稳定错误，不自动清空或轮换已有身份。

注册与激活请求都禁止自动重定向。协议需要跟随重定向时，adapter 必须返回 3xx 给上层流程，再由其验证目标 origin、重建请求；签名请求必须重新签名。当前最小切片选择不跟随且返回可识别错误。

## 4. 签名边界

DeviceProtocol 的 BuildRegistrationRequest / BuildActivationRequest 和 CatalogProtocol 的 BuildSearchRequest 返回非空 request 后（即使同时返回 error），该 request 的原始 Body 所有权即转交 Client/Core。注册、激活、目录方法均会在校验失败、取消、预算/并发拒绝和网络调用返回等路径清理适配器构造的 Body；设备请求通过 close-once guard 保证 HTTP 层与 Core 收尾都调用 Close 时，底层资源仍只关闭一次。适配器不得在返回后复用 request 或 Body。DoSigned 同样接管调用方输入请求的 Body，并在所有返回路径关闭原始 Body 恰好一次；调用方不得在调用后复用或另行关闭它。SearchCatalog 也会在所有返回路径关闭 CatalogProtocol 构造的原始请求 Body。GetBody 提供给签名器的读取快照会被独立关闭。

当前边界要求：
- SigningInput.Method 必须是有效 HTTP 方法；客户端 Request.Method 为空时按 net/http 语义规范化为 GET，签名副本实际发送 GET，原始 Request 不被修改；
- nil Request.Header 合法；Core 只在签名请求副本的 Header 为 nil 时初始化 map，不修改调用方原始 Request；
- Request.Host 若非空且与 Request.URL.Host 不同，签名请求在调用 Signer 前以 CodeSignatureInvalid 拒绝；未确认真实签名 authority 契约前不支持 Host override，不能把不同 Host 静默发送而不纳入签名输入；
- 不得改变 HTTP method、origin、path 或 body；
- 允许调整 query（签名常见输入的一部分）及附加合法签名头；
- 拒绝 Cookie、Authorization、Host、Content-Length、Transfer-Encoding、Connection 等凭据/消息 framing header；
- 拒绝 CR/LF、空签名材料和非法 header 名；
- 不得在 Signer 内执行隐藏网络 I/O；远程 signer 如未来需要，必须有单独的明确 Transport、超时、预算和信任配置；
- Signer 缺失或失败必须返回明确错误，不能静默回退到未经验证的签名器。

签名请求一律禁用 HTTP 自动重定向：301、302、303、307、308 均不得透明跟随，哪怕 same-origin。这样避免 query/path/method/body 与签名不一致，特别避免 POST 被改写或重放。若协议证据要求 redirect，必须重新构造并重新签名。

## 5. Transport 与资源限制

优先使用 Options.RoundTripper。Core 将其包装为 http.Client，集中执行：
- 未签名请求只有 GET/HEAD 允许 same-origin redirect；所有其他方法（包括 OPTIONS、TRACE、PROPFIND、LOCK 和未知自定义方法）默认拒绝自动重定向，并映射为 CodeRedirectRejected；
- signed、register、activate 与其它有副作用的请求禁用自动 redirect；
- 自定义高层 Transport.Do 若内部自行创建 http.Client 并跟随 redirect，Core 无法观察隐藏的每一跳，因此实现者必须自行满足重定向合同：signed 请求拒绝全部跳转；跨 Origin 和所有非 GET/HEAD 方法拒绝跳转；仅未签名 GET/HEAD 可跟随同源跳转。实现者还必须遵循同步请求体生命周期，不得在 Do 返回后保留或继续使用 request/Body。GoDoc 已明确此责任；新代码应优先传入 RoundTripper。

以下是默认值和硬上限，不代表实机性能承诺。Options 可覆盖对应默认值；签名请求体另有 8 MiB 的最大可配置硬上限：

| 限制 | 默认值 | 说明 |
|---|---:|---|
| 单请求/响应体 deadline | 15 秒 | 包括 Response Body 读取阶段 |
| 最大 Response Body | 8 MiB | 在 Client 读取时硬限制，超限 CodeResponseTooLarge |
| 最大 Device Profile | 64 KiB | JSON 序列化/反序列化前后限制 |
| 最大签名请求 body | 默认 1 MiB；Options.MaxRequestBodyBytes 可设为 1 byte 至 8 MiB | 通过 GetBody 读取快照；负值或超过 8 MiB 在 NewClient 阶段拒绝 |
| 同时 in-flight 请求 | 4 | 按 Client 计数，持有到 Body EOF/Close |
| 单次 operation 请求预算 | 4 次 | 初始请求与每次自动 redirect 都计数 |

MaxResponseBodyBytes 在 NewClient 中拒绝负值；Read 不计算可能溢出的 `remaining+1`，包括 MaxInt64 与接近 MaxInt64 的配置也不会因此 panic。MaxConnsPerHost 只是连接池约束，不能代表 HTTP/2 stream 并发上限。Core 另外用有界 semaphore 控制请求数。当前策略为达到并发上限立即返回 CodeConcurrencyLimit，不会无限排队。

请求预算通过 context 在单次调用内共享。普通 operation 默认最多 4 次交换；PersonWorks 首屏有独立 5 次预算，以容纳新身份注册、best-effort heartbeat、激活、tab 发现和作品列表；播放有独立 14 次预算。超限返回 CodeRequestBudgetExceeded。请求的重试/fallback 尚未实现，不允许在 adapter 内自行重试。

## 6. 目录搜索与作品详情垂直切片

Client.SearchCatalog 的调用顺序：

1. 校验 query/cursor/page size；
2. 加载或创建设备档案；
3. 注册匿名设备（仅在无服务端 ID 时）；
4. 激活已注册设备（当前 Client 未激活时）；
5. 由 CatalogProtocol 构造 GET；
6. 由 Signer 生成签名 query/headers；
7. Core 发送 signed request（禁止 redirect）；
8. bounded response body 读取并释放并发槽位；
9. CatalogProtocol 解析 CatalogPage；
10. 校验分页 cursor、item 数与 ID/title 必填字段。

默认 page size 20，允许 1..50；query 最长 256 字节；cursor 最长 1024 字节。HasMore=true 必须返回非空 Cursor。

`Client.Person` 通过 `GET /reading/user/profile/get/v1/` 读取公开主页；`Client.PersonWorks` 首屏先 POST `/novel/commentapi/user/profile/{userID}/v1` 发现设备专属“剧作”tab，再 POST 同一路径读取 count=18 的作品页。Core 的 `pw1.` cursor 绑定 person 与发现的 tab，续页不重复发现 tab。两者复用相同 profile/register/heartbeat/activate、Signer 和 bounded Transport 生命周期；PersonWorks 默认 5 次 operation budget，普通操作仍为 4 次。`Client.GetSeriesDetail` 同样复用该生命周期，通过 `V103CatalogProtocol` 构造 `video_detail` POST 并校验 series ID 与每个 episode 的归属。`disable_play` 缺失时用 `PlayabilityKnown=false` 表达未知，不猜测成 true。

当前仓库已包含 source-informed `V103DeviceProtocol`、`V103Signer`、`V103CatalogProtocol` 和本地 fixture/httptest 回放；这些测试不代表真实上游 endpoint、签名接受、注册 envelope 或 JSON schema 已在红果线上得到验证。

## 7. 真实上游接入前置门禁

在实现真实适配器前，必须：
- 确认仓库 License 及可迁移代码/参考数据的许可边界；
- 为每个 endpoint 保留脱敏的 method、path、query 字段、headers allowlist、body schema 和响应样本；
- 签名输入/输出与请求内容必须能由测试复现；禁止提交签名密钥、Cookie、Token、设备标识或未经脱敏的抓包；
- 记录样本采集时间、应用版本、设备类型、协议路径和来源；
- 至少完成一轮真实设备联调；本地 fixture 通过不能代替线上通过。

在此之前，项目只宣称具备 adapter contract 和 fixture-backed vertical slice，不宣称真实红果匿名注册、激活、搜索已经打通。

## 8. 阶段边界

M2 不实现播放地址解析、播放路线 fallback、DRM/key material、弹幕、播放器能力选择、gomobile bindings 或 Android UI。上述能力仍属于后续阶段，不能通过增加“预留接口”提前混入当前提交。


## 9. Source-informed Search and Series Detail Adapter (2026-12-03)

The development PR [#7](https://github.com/xiaobei206/beixiaoguo-core/pull/7) adds `V103CatalogProtocol` plus `Client.GetSeriesDetail`. It uses fields and shapes observed in [`openhongguo` v1.0.3](https://github.com/xiaobei206/openhongguo/tree/v1.0.3), including the short-play search route `GET /reading/bookapi/search/tab/v`, single-series detail `POST /novel/player/video_detail/v1/`, ordered device query fields, the known `biz_param` fields, nested `search_tabs` results and `data.video_data.video_list` episode fields.

The two fixtures used by Core are synthetic test-only structures and do not contain captured user/device traffic. They must not be cited as live protocol evidence. A deterministic fixture signer and fixture registration/activation protocol test Core's request orchestration only.

For code/test SHA `616364f19cc2cb8d2ad07068b322334a891d31e7`, [Actions run #58](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47085848223) passed go mod verify, gofmt, vet, tests, race tests and builds on Go 1.26.11 and 1.27.4. The real request chain remains incomplete because at that historical point Core still lacked the built-in v1.0.3 signing algorithms, encrypted device registration and verified guest-state lifecycle; live Protocol-Verified and Device-Verified remain Open/Not verified.


## 10. Implemented v1.0.3 signer and anonymous device chain (2026-12-03)

The current PR #7 branch now includes a source-derived signer for the implemented catalog routes and the anonymous device lifecycle:
- Registration: `POST https://log5-applog-lq.fqnovel.com/service/2/device_register/`; ordered `ss_app_log` bootstrap plaintext, gzip, tt-data envelope and server identity/EGDI parse.
- Activation: `GET https://log5-applog-lf.fqnovel.com/service/2/app_alert_check/`; the endpoint and query family were confirmed in `openhongguo` v1.0.3 `sdk/client.go`.
- Heartbeat: the same `device_register` endpoint with existing device/install IDs in the encrypted body. Only a response whose identity pair exactly matches the stored pair may refresh EGDI/cookies. It never rotates identity.
- Guest state is allowlisted to `klink_egdi`, `ttreq`, `store-region`, and `store-region-src`. Cookie attachment to search is conditional on `ttreq`.
- Signer source provenance and the upstream Apache 2.0 license are recorded under `internal/v103sign/`.

Local tests and CI do not establish live acceptance. Exact code/test SHA `304c5e5302cff955c5d6a64cdee2f3e9da6726cb` passed Actions [run #70](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47098088220) on Go 1.26.11 and 1.27.4, including vet, tests, race and build. The live service's acceptance, returned guest state, current response shape, and actual device operation remain **Protocol-Verified = Open / Device-Verified = Not verified**. Synthetic fixture files remain synthetic.



### v1.0.7 activation response semantics follow-up (2026-12-05)

The previous Core implementation treated any HTTP 2xx response from `/service/2/app_alert_check/` as successful activation and cached the device ID. This was broader than the pinned reference behavior.

The pinned OpenHongguo v1.0.7 source is commit `d4080728a1ee077ac776314e3a33b9d9b39b1146`. In `sdk/client.go` (blob `69f3b2a422183d0282d0cf80f3c6f83180e44b02`), the activation path records the response status and body length for logging, but only stores `activatedDeviceID` when `resp.StatusCode == 200`. It does not decode the response body or inspect a business-level response code.

Core now mirrors that contract:
- `V103DeviceProtocol` accepts only HTTP 200 as activation success and intentionally leaves the response body opaque.
- A private optional `deviceActivationResponseValidator` hook lets the built-in adapter apply that endpoint-specific rule without changing the public `DeviceProtocol` interface or breaking custom protocol implementations.
- HTTP 201/202/204 are rejected as `CodeHTTPStatus`; because validation runs before setting `activatedDeviceID`, they are not cached as activated.
- `TestV103ActivationRequiresHTTP200AndDoesNotCacheOther2xx` proves that 204 is rejected, activation is retried, 200 succeeds, and the successful identity is then cached. `TestV103ActivationHTTP200DoesNotParseResponseBody` verifies an opaque non-JSON body is not parsed.

This resolves the source-contract portion of historical carry-forward `M2-Q1` from `docs/reviews/2026-12-03-m2-rereview-third.md`. It does **not** establish that the live app-alert endpoint currently returns or accepts the same response; no production request or redacted real response capture was obtained. Protocol-Verified and Device-Verified therefore remain Open / Not verified. The correction and tests are at Core source/test SHA `296d0c3a13312f11c234faf355dbad5cdf31b93f`; exact-SHA Go CI run [#47554678971](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47554678971) and Mobile bindings CI run [#47554678924](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47554678924) both completed successfully.


## 11. Heartbeat implementation (exact SHA 86593b11eae29c4f72ce04bdd721ba9e14cf7c6b)

The latest Core code has a real heartbeat implementation, not only a protocol sketch:
- Initial registration builds `device_id=0` and `install_id=0`.
- Heartbeat uses the same `/service/2/device_register/` TTEncrypt envelope but writes the already stored `device_id` and `install_id`.
- `Client.ensureActiveDevice` invokes the optional `DeviceHeartbeatProtocol` extension before activation when EGDI is absent, no successful heartbeat has been recorded, or six hours have elapsed. Failed attempts cool down for 30 minutes.
- A heartbeat response only refreshes EGDI and allowlisted guest cookies if both identity values exactly match the stored profile. Mismatches do not rotate identity or replace guest state.
- The attempt/success timestamps are serialized in the versioned device profile.
- Tests cover request sequence, decrypted heartbeat body IDs, returned state persistence, mismatch rejection and retry cooldown.

This is source-informed and locally tested; the service has not yet been contacted with this production protocol implementation. Exact SHA `86593b11eae29c4f72ce04bdd721ba9e14cf7c6b` passed [Actions run #76](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47099641668) on Go 1.26.11/1.27.4. Protocol-Verified and Device-Verified remain Open / Not verified.

## 附：DeviceDescriptor 的 v1.0.3 ROM 查询兼容字段（2026-12-03）

`DeviceDescriptor` 增加可选 `ROMVersion`（JSON `rom_version`）字段。它属于客户端显式配置的设备档案，不通过运行时探测猜测 ROM。播放 query builder 调用 `PlaybackROMVersion()`：非空显式 `ROMVersion` 优先；缺省时按旧版 `openhongguo v1.0.3` 规则从必填 `Build` 生成 `Build + "+release-keys"`，若 Build 已含后缀则不重复追加。字段有长度、控制字符、分号和括号校验。

该 JSON 字段为 `omitempty` 可选字段，既有 schema v1 档案没有此键时仍可解码；不会因为增加字段而提升 profile schema 版本。若设备 ROM 不符合通用 release-keys 规则，调用方应提供真实 `ROMVersion` 覆盖值，不能依赖 Core 硬编码某个厂商或设备默认值。

## 12. Current main-line implementation status (2026-12-03)

`PR #7` was closed without merge, but its search/detail/catalog and signer/device implementation was subsequently migrated into `main` by commit `bc83bf1ca8bfaba0ae95e1759c7d91c9292347ef` and later commits. Do not treat the old PR state as the current implementation status.

Implemented in main: `SearchCatalog`, `GetSeriesDetail` (including episode list parsing), `V103CatalogProtocol`, `V103Signer`, `V103DeviceProtocol`, guest-state allowlist, and heartbeat. Unit tests and local fake-server/transport replay cover request construction and orchestration. Not verified: live registration/heartbeat/activation acceptance, real search/detail schema and signing acceptance, current service business-code behaviour, handset/TV operation, and low-end-device performance.


## 13. Generic sign_v3 headers and branch selection (2026-12-04)

The generic v1.0.3 catalog GET and series-detail POST path now uses `internal/v103sign.SignRequestV3` through `V103Signer`:

- Keeps `ts = floor(now_ms/1000)` fixed while probing `_rticket = now_ms + offset` for offsets 0..127; accepts only branch 0.
- Emits complete locally generated `x-argus` and `x-ladon` envelopes with odd nonces, rather than historical short timestamp placeholders.
- Emits zero Gorgon flags and shares the Gorgon random field with Helios.
- Medusa takes the absolute request URL as input but, according to the referenced sign_v3 source, hashes query and body data only. The actual request authority/path remain unchanged in the signed URL and are checked by Core integration tests; they are not inputs to the Medusa digest.
- Propagates signer errors to Core instead of allowing a failed branch search to masquerade as an empty signature.
- Does not alter the independent playback V5 signer/query profile.

This change is implemented and its Go CI matrix passes at exact SHA `7d214ffba6985b33f39041a9a9dbaaa4557e1cb4`. It remains source-informed. Live server acceptance and physical-device behaviour have not been verified. Older sections above describe historical SHA-specific checkpoints and must not be read as the current signing implementation.


## 11. 上新日历（source-informed v1.0.3）

- Core 提供 `NewReleases`，查询 `/reading/user/subscribe/list/v1/` 的公开上新日历；请求沿用设备查询参数、v1.0.3 GET 签名、统一超时/响应体上限/并发槽位/request budget。
- 业务字段按旧 SDK v1.0.3 `SignedNewReleasePairs` 的顺序和取值迁移：`order_experiment=descend`、`offset`、可选 `target_date`、`active_panel=5`、`session_id`、`version=0`、`gender_type=2`、`tab_type=5`、`filter_type=gender`、`subscribe_list_opt=0`、`tab_style=2`、`need_calendar_schema=true`、`user_is_login=0`。
- 解析器兼容数字/字符串 ID、`subscribe_data` 已上线作品和外层预约作品、日历日期、热度文案及预计发布时间。Core 采用有界 `nr1.` cursor，并将分页日期与 session 固定在 cursor 内。
- Fixture/CI 仅证明本地适配器、签名入口和分页状态机的结构行为；没有声称线上服务接受、真实日历数据完整或物理设备验收通过。协议基线来源：`xiaobei206/openhongguo` v1.0.3 对应提交 `c38e6e063173845b3f65f8f294981a38d41321ba` 的 `sdk/catalog.go`、`internal/protocol/request.go`、`internal/protocol/parse.go` 与 `internal/protocol/app.go`。


## 14. 小说分类 front 与 landing（source-informed v1.0.3）

- Core 提供 `GetCatalogCategories` 读取分类页 audience tabs，并由 `GetCatalogCategoryLanding` 加载分类小说列表、分类元信息和筛选面板。
- 两个 GET 路径分别为 `/reading/bookapi/new_category/front/v1/` 与 `/reading/bookapi/new_category/landing/v1/`；均由现有设备生命周期、v1.0.3 GET signer、超时、并发槽位、响应体上限和 operation request budget 执行。
- Landing tab 只允许旧协议观察到的 `8`（全部）、`1`（男生）、`0`（女生）；筛选组限 `book_status`、`sort_by`、`sub_category`、`word_type`，wire 参数依次映射到 `book_status`、`sort_by`、`sub_category_id`、`word_number`。
- Core 用 `cat1.` bounded cursor 绑定 category ID、tab、filters 和 offset，避免翻页时切换过滤条件；解析书籍作者、字数、评分、封面、分类与短描述，且将其与可播放短剧的 `CatalogItem` 分开建模。
- 参考基线为 `xiaobei206/openhongguo` commit `c38e6e063173845b3f65f8f294981a38d41321ba` 的 `sdk/books.go`、`internal/protocol/request.go`、`internal/protocol/parse.go`、`internal/protocol/app.go`。Fixture/CI 不证明线上分类 ID 或筛选值仍未变化，也不证明真实服务接受与设备验收通过。


## 15. Series seasons discovery (pinned v1.0.7)

Core exposes `GetSeriesSeasons` and the equivalent mobile `SeriesSeasons` facade. The pinned OpenHongguo v1.0.7 `Seasons()` flow is now represented as a bounded Core operation:

1. Load the current series detail through the existing V5 `video_detail` capability so Core has the canonical title, season index/status, multi-season flag and related album ID.
2. Read the signed detail-page plan endpoint `/reading/bookapi/plan/v1/`; a non-empty `show_type=547` cell remains authoritative.
3. If that cell is absent/empty or fails non-terminally, fetch the related album and return its season list when present.
4. If album metadata does not provide seasons, and the item is marked multi-season or has a related album, derive a base title by stripping the season suffix, search one bounded page of up to 20 short-play results using at most the first six title runes, retain equal/prefix base-title matches, and load at most 10 candidate series through the existing V5 multi-detail batch endpoint. When the current detail has a related album ID, only candidates from that same album are retained.

The outer operation applies a 24-exchange budget when the caller has not already supplied a request budget; all nested detail/plan/album/search/batch calls share that budget and the caller's cancellation/client lifetime. Existing `CatalogAlbumSeason` validation, ID de-duplication and season-index/ID sorting are applied to fallback results. A one-off series without a related album returns just its current season rather than searching unrelated same-title works.

Compatibility is preserved for clients configured without a `SeriesProtocol`: they continue to use the former explicit-plan-only path. The public Go/mobile method signatures are unchanged; no generated binding or public API baseline update was required.

Regression coverage includes the signed detail + plan lifecycle, current-detail status overriding stale plan status, title suffix/matching rules, related-album short-circuit, album-failure → search → multi-detail fallback, same-album filtering, single-season no-search behavior, shared nested request budget, and plan-only compatibility when `SeriesProtocol` is not configured. The mobile façade test now supplies the detail response required by this end-to-end flow.

Reference: `xiaobei206/openhongguo` v1.0.7, immutable source commit `d4080728a1ee077ac776314e3a33b9d9b39b1146`, `sdk/series.go` (`Seasons`, `seriesSeasons`, `seasonBaseTitle`, `sortSeasons`) and the existing catalog/series protocol builders. The upstream repository remains read-only.

Evidence: source/test SHA `1e0b9d8b0767e8c3f58798206c4544d8ad13e76a`; exact-SHA Go CI [#47590473158](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47590473158) and Mobile bindings CI [#47590473131](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47590473131) completed/success. This proves synthetic fixtures, Go toolchain verification and mobile packaging/provenance only. Live upstream acceptance, real account behavior and physical-device playback remain unverified.
