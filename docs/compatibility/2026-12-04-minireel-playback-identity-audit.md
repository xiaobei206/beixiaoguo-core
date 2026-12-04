# MiniReel 播放身份生命周期审计（2026-12-04）

## 范围与结论

本审计只对照公开仓库中的协议结构与行为，不修改参考仓库，不复制其源代码，也不引入其运行时依赖。

结论：**值得吸收 MiniReel 的“独立播放身份 + 生命周期管理”架构，但不应该把 lvguo 的实现直接搬进 Core。** 当前 Core 使用同一个 catalog `DeviceProfile` 驱动设备注册/heartbeat/activation 和 V103 播放请求；lvguo 为播放单独维护短时身份，并在特定空响应后主动刷新。这个架构差异可能有助于隔离身份状态，但目前没有证据证明它就是 Core 曾出现 `110001` 的原因，也不能据此宣称引入后必然解决该错误。

## 证据范围

- lvguo 只读参考：`Amor5207/lvguo-core` main SHA `faa878c3c781b830c0781114751e5bb0f8dbbcdc`。其根 `LICENSE` 明确为 **GNU GPL v3**。
- 相关参考文件：
  - [content.rs：MiniReelDevice、playback identity cache、route handlers](https://github.com/Amor5207/lvguo-core/blob/faa878c3c781b830c0781114751e5bb0f8dbbcdc/core/src/upstream/content.rs)
  - [device.rs：Passport TT registration encryption](https://github.com/Amor5207/lvguo-core/blob/faa878c3c781b830c0781114751e5bb0f8dbbcdc/core/src/upstream/device.rs)
  - [passport.rs：Passport signing implementation](https://github.com/Amor5207/lvguo-core/blob/faa878c3c781b830c0781114751e5bb0f8dbbcdc/core/src/sign/passport.rs)
  - [config.rs：默认 playback route order](https://github.com/Amor5207/lvguo-core/blob/faa878c3c781b830c0781114751e5bb0f8dbbcdc/core/src/config.rs)
- Core 检查范围：`device.go`、`v103_device.go`、`playback.go`、`playback_v103.go`、`v103_signer.go`。

## 观察到的差异

| 维度 | lvguo MiniReel 行为 | Core 当前行为 |
|---|---|---|
| 身份边界 | 单独的 `MiniReelDevice`（device_id、install_id、cdid、openudid、egdi），不直接把 catalog 的设备身份当作唯一播放身份 | 已迁移为独立 Passport playback identity；只在默认 V103 phone + ContentType=1 + 内建 HTTP transport 时自动启用，其他/custom 配置不自动启用 |
| 缓存 | playback identity 由 mutex 串行获取，缓存约 7200 秒 | Client-owned、process-local 2h cache；generation-aware single-flight refresh，并通过共享 request budget/slot 发送注册与激活请求 |
| 失败刷新 | 多个 V5 playback handler 在第一次 HTTP 200 空 body 后 force-refresh playback identity，并对同一路线重试一次 | Resolver 在 EmptyResponse 或精确业务码 110001（DeviceRejected）时最多 refresh 一次，并只重试当前 route；其他失败不轮换 |
| 注册协议 | 单独 MiniReel 注册请求，生成新的 CDID/ClientUDID/OpenUDID，并使用 Passport TT 加密与 Passport 签名头 | 新增 `internal/passport` TT-data envelope + endpoint-specific Gorgon，注册/响应使用 Passport 加/解密；播放 route 本身仍使用 Core V5 signer |
| 激活语义 | 参考实现对 playback identity activation 做 best-effort 处理 | Passport playback identity 的 app_alert_check 为 best-effort，并在 Client 的 bounded exchange 内；catalog device activation 仍维持原有强制 preflight 语义 |
| 路线策略 | 默认 videotab → single → dynamic → legacy，并缓存最近成功 route 一段时间以调整顺序 | Core 固定 VideoTab → SingleV5 → Dynamic → MultiV5 → no-scene MultiV5 → Legacy；保留独立 no-scene body fallback，不采用未经验证的动态排序 |

补充：lvguo 与 Core 的 MiniReel 注册 endpoint 都落在 `log5-applog-lq.fqnovel.com/service/2/device_register/`；activation 使用 `log5-applog-lf.fqnovel.com/service/2/app_alert_check/`。关键差异不只是 host，而是注册 payload、加密、签名和身份缓存生命周期。Core 的 heartbeat 是另一条既有机制，不能把 heartbeat 当作 MiniReel identity refresh。

## 为什么可能有价值，以及不能推断什么

分离身份可以让 catalog 查询与播放的设备生命周期独立：播放身份可过期、单独刷新、受限重试，而 catalog profile 不会被播放失败反复改写。尤其当服务端的媒体授权状态与普通 catalog 注册状态不同步时，这种隔离能够降低互相污染的风险。

但这只是架构上的合理性，不是已证实的根因分析。空 HTTP 200 也可能来自签名、接口路由、业务端状态或响应结构问题；`110001` 目前没有足够脱敏上游证据将它唯一映射为身份失效。不能把所有错误都当成身份过期，也不能在 401/403、429、5xx、取消、超时或格式错误时无条件重新注册。

## 推荐的 Core 实施方式（审计时的前置设计建议）

> 以下是 Passport provider 落地前的设计建议，属于历史记录。哪些已完成、哪些仍开放，以后面的「Core 实施进展」为准。

1. 在 Core 内建立私有 `PlaybackIdentity` / provider 生命周期，不复用或覆盖 catalog `DeviceProfile`；初期可在 Client 进程内缓存，明确 TTL 和失效状态。
2. 以 single-flight 锁保证并发播放只触发一次身份注册；等待者共享结果，失败不得留下半写入身份。
3. 只对明确可恢复的 empty-200 响应 force-refresh，并对同一路线最多重试一次；不把 malformed JSON、业务错误码或 terminal HTTP status 当作身份失效。
4. 注册、激活、播放、fallback 都共用同一 request budget、并发槽位、响应体上限与脱敏诊断。身份刷新不能绕过现有限流。
5. 在 V103 playback request 构造前将独立身份作为短生命周期输入；不得把播放身份写回共享 catalog ProfileStore，也不得覆盖 catalog CDID/UDID/Cookie。
6. 在实现 Passport registration/signing 前先完成可审计的协议说明与确定性测试向量；采用独立实现，不复制 GPL-3.0 的具体代码、常量表或源码结构。激活是否 best-effort 必须独立验证，当前默认保留 Core 严格语义。

## 需要补齐的自动化验收（原始验收清单；当前覆盖见实施进展）

- TTL 未过期复用、过期后重注册；强制刷新不受旧 TTL 阻碍。
- 并发请求 single-flight；失败/取消时不泄漏锁、不发布半成品身份。
- empty 200 只触发一次 refresh + 同路线 retry；第二次空响应终止。
- 401/403、429、5xx、malformed response、业务错误码、cancel 和 timeout 不触发身份轮换。
- catalog ProfileStore 前后字节一致；播放身份过期/刷新不修改 catalog identity。
- 注册、播放、retry 与 fallback 的 request count 始终落在单一总预算中。
- 每个 Stream 的 DRM KeyMaterial 仍与其 representation 绑定，不因身份刷新丢失或串用。


## Core 实施进展（2026-12-04，独立实现；线上仍待验证）

Core 已把上述架构从“待实现”推进到自动化实现。以下是代码状态，不把 CI 或 fixture 误当作真实服务验收：

- `internal/passport` 独立实现 Passport TT-data envelope 与 endpoint-specific Gorgon。TT-data 测试固定 envelope 向量、确定性 gzip header、往返解密、seed/篡改拒绝、解压膨胀上限；Gorgon 固定向量跟随 OpenHongguo 已审计的 legacy permutation（参考修正 commit `fdbb9e31a9a53d92d26276d9a43c9731c6955d57`），不是常见 KSA swap 版本。
- `passportMiniReelIdentityProvider` 只在默认 V103 phone / ContentType=1 / 内建 transport 配置自动启用；使用独立匿名身份生成，POST 注册、解密并校验响应，随后 best-effort GET activation。自定义 transport/round-tripper 不会触发自动 Passport 网络请求。
- 注册/激活通过 Core 内部 bounded exchange 发送，要求 HTTPS，阻止 redirect，计入单一 playback request budget、并发槽、request/response body 限制和 Client operation 生命周期。
- Client-owned 2h generation-aware cache 承载 playback identity，不写回 catalog `ProfileStore`。Resolver 对 `PlaybackFailureEmptyResponse` 与明确的 `110001` / `PlaybackFailureDeviceRejected` 最多 refresh 一次，并以新身份重试相同 route；401/403、429、5xx、malformed response 和其他业务码不会触发身份轮换。
- 自动化验证包含注册/激活 request contract、Passport response parsing、仅默认配置启用条件、RoundTripper/Transport fail-closed、2h TTL/single-flight/失败回滚/Close、body/redirect/budget/cancellation、catalog ProfileStore 隔离，以及 VideoTab(110001)、Single(empty-200) 和 Dynamic(110001) route refresh 的 fake-transport 测试。全部是合成请求与响应，不是线上抓包或服务端 acceptance。
- 最新生产实现/修复的 code-bearing checkpoint 为 `2ecf296192badc1a4b20f32a8af1483d3736c00e`；该 SHA 的 Go CI [#47346316191](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47346316191) 与 Mobile CI [#47346316195](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47346316195) 均 completed/success。后续 Dynamic route refresh 测试 `cdd991f...` 有一次仅 gofmt 失败 (#47347014288)；格式修复 `a80c952...` 的 Go CI #47347203372 通过，但 Mobile #47347203418 被下一次测试 push 取消。最新测试 SHA `2ea5a87d0276a142d55366021466cf6b47d38b02` 增加 custom `Transport` / `*http.Client` 不自动启用 Passport provider 的回归保护；其精确 Go CI [#47347970216](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47347970216) 与 Mobile CI [#47347970141](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47347970141) 均 completed/success，包含 Android AAR、iOS XCFramework 和上传产物复验。
- 仍未验证真实 MiniReel registration/activation 被服务端接受、线上 playback continuity、Spade/DRM 授权解密或 Android/iOS/TV 实机播放。协议字段需在获得可合法使用的脱敏线上证据后继续核对；不得以模拟 fixture 代替。


**当前状态（2026-12-04）：** 当前代码/测试 SHA `25254860883047de857ba8caf0dc8d39aff1aa9e` 的 Go CI #47361021814 completed/success；Mobile CI #47361021907 只完成 Android AAR，iOS XCFramework 与 exact-SHA artifact re-verification pending。此前完整双端 artifact checkpoint 为 15f236958613f9ab8b9c20924a085110e5418b0f，不可混用为 252 SHA 的产物证明。Live service acceptance、授权 DRM/媒体、持续播放、实机验收和独立 M3 review 仍开放。

## 8. 2026-12-04 持续复核增量（current code/test SHA `25254860883047de857ba8caf0dc8d39aff1aa9e`）

### 8.1 Passport registration wire-contract 检查

新增 deterministic test `TestPassportMiniReelRegistrationPreservesCompleteWireContract`，解密注册请求中的 TT-data body，并固定检查 endpoint、完整 query 字段、HTTP header 集合、envelope 元数据、header 数字/字符串/布尔字段、OAID/custom 子对象、空数组和签名相关字段。与当前 builder 对照，已检查的 query/header/body 项没有发现本轮疑问所指的缺项。

这是 Code-inspected + Unit-tested：test fixture 由本地时钟、固定 seed 与 nonce 构造；它不来自服务端抓包，也不证明真实 MiniReel 服务接受注册请求。Gorgon 算法还由 `internal/passport` 固定向量测试提供独立算法回归，但 wire-contract test 中的期望签名值使用 builder 同一算法函数计算。

### 8.2 Origin 与 ROM 字段事实

- `V103PlaybackProtocol.apiOrigins()` 默认返回 host B、host A；Single/Multi/no-scene Multi/Dynamic 选择配置主 host A；仅 VideoTab 使用 B → A fallback。
- V5 query 的 `rom_version` 取自 `DeviceDescriptor.PlaybackROMVersion()`：显式 `ROMVersion` 优先，否则从 `Build` 按兼容 convention 推导。该字段不是当前待修缺项。
- 当前检查的路由 host 顺序和 ROM 字段均为源码事实，不替代真实线上 host 可用性或服务端验收。

### 8.3 只读参考源与许可证边界

- `xiaobei206/openhongguo` main SHA `d4080728a1ee077ac776314e3a33b9d9b39b1146` 的仓库 LICENSE 为 Apache-2.0。
- `Amor5207/lvguo-core` main SHA `faa878c3c781b830c0781114751e5bb0f8dbbcdc` 的仓库 LICENSE 为 GPL-3.0。
- 本轮只比较协议行为和字段，不复制 GPL 源码、不加入运行时依赖、不修改上述参考仓库。Core root LICENSE 仍由维护者决定。

### 8.4 自动化新增与精确 SHA CI

当前 `25254860883047de857ba8caf0dc8d39aff1aa9e` 的测试增量包括：

- `TestV103ConcurrentResolvePlaybackSharesMiniReelIdentityRefresh`
- `TestV103PlaybackKeepsRejectedIdentityFailureWhenRefreshFails`
- `TestV103PlaybackIdentityRefreshStopsAtRequestBudget`
- `TestV103MultiRoutesDoNotRefreshIdentityTwiceWhenRetryIsRejected`
- `TestPassportMiniReelRegistrationPreservesCompleteWireContract`

Go CI [#47361021814](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47361021814) 精确 SHA completed/success；Go 1.26.x 和 1.27.x 的 normal test、race test、vet、format、module verify 和 build 均成功。

Mobile CI [#47361021907](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47361021907) 精确 SHA 尚 partial：Android AAR 成功，iOS XCFramework queued，artifact re-verification pending。不得使用此前 15f SHA 的双端 artifacts 代替当前 252 的 provenance。

**边界：** 全部新增注册和播放响应均为 synthetic fixture。真实服务端 acceptance、真实原始响应、Spade unwrap、授权 DRM/ContentKey 解密、持续媒体播放和 Android/iOS/TV 实机仍 Not verified。
