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
| 身份边界 | 单独的 `MiniReelDevice`（device_id、install_id、cdid、openudid、egdi），不直接把 catalog 的设备身份当作唯一播放身份 | 播放通过 `ensureActiveDevice` 取得 catalog `DeviceProfile`，再将该 profile 传给所有 V103 playback routes |
| 缓存 | playback identity 由 mutex 串行获取，缓存约 7200 秒 | 已有 Client-owned、process-local 2h playback identity cache 与私有 bounded exchange seam；无 Passport provider，默认未接入 routes |
| 失败刷新 | 多个 V5 playback handler 在第一次 HTTP 200 空 body 后 force-refresh playback identity，并对同一路线重试一次 | Single/Multi 的空响应重试沿用同一 profile；Dynamic 当前单次尝试，不做身份刷新 |
| 注册协议 | 单独 MiniReel 注册请求，生成新的 CDID/ClientUDID/OpenUDID，并使用 Passport TT 加密与 Passport 签名头 | 现有 `V103DeviceProtocol` 使用 Core 自己的 v1.0.3 注册 envelope；播放签名走 Core V5 signer，二者协议目的和 wire format 不能视为等价 |
| 激活语义 | 参考实现对 playback identity activation 做 best-effort 处理 | Core 设备 activation 是 preflight 的强制 2xx 门禁；没有线上证据前不应弱化 |
| 路线策略 | 默认 videotab → single → dynamic → legacy，并缓存最近成功 route 一段时间以调整顺序 | Core 固定 VideoTab → SingleV5 → Dynamic → MultiV5 → Legacy；额外保留既有 MultiV5 兼容路由，不采用未经验证的动态排序 |

补充：lvguo 与 Core 的 MiniReel 注册 endpoint 都落在 `log5-applog-lq.fqnovel.com/service/2/device_register/`；activation 使用 `log5-applog-lf.fqnovel.com/service/2/app_alert_check/`。关键差异不只是 host，而是注册 payload、加密、签名和身份缓存生命周期。Core 的 heartbeat 是另一条既有机制，不能把 heartbeat 当作 MiniReel identity refresh。

## 为什么可能有价值，以及不能推断什么

分离身份可以让 catalog 查询与播放的设备生命周期独立：播放身份可过期、单独刷新、受限重试，而 catalog profile 不会被播放失败反复改写。尤其当服务端的媒体授权状态与普通 catalog 注册状态不同步时，这种隔离能够降低互相污染的风险。

但这只是架构上的合理性，不是已证实的根因分析。空 HTTP 200 也可能来自签名、接口路由、业务端状态或响应结构问题；`110001` 目前没有足够脱敏上游证据将它唯一映射为身份失效。不能把所有错误都当成身份过期，也不能在 401/403、429、5xx、取消、超时或格式错误时无条件重新注册。

## 推荐的 Core 实施方式

1. 在 Core 内建立私有 `PlaybackIdentity` / provider 生命周期，不复用或覆盖 catalog `DeviceProfile`；初期可在 Client 进程内缓存，明确 TTL 和失效状态。
2. 以 single-flight 锁保证并发播放只触发一次身份注册；等待者共享结果，失败不得留下半写入身份。
3. 只对明确可恢复的 empty-200 响应 force-refresh，并对同一路线最多重试一次；不把 malformed JSON、业务错误码或 terminal HTTP status 当作身份失效。
4. 注册、激活、播放、fallback 都共用同一 request budget、并发槽位、响应体上限与脱敏诊断。身份刷新不能绕过现有限流。
5. 在 V103 playback request 构造前将独立身份作为短生命周期输入；不得把播放身份写回共享 catalog ProfileStore，也不得覆盖 catalog CDID/UDID/Cookie。
6. 在实现 Passport registration/signing 前先完成可审计的协议说明与确定性测试向量；采用独立实现，不复制 GPL-3.0 的具体代码、常量表或源码结构。激活是否 best-effort 必须独立验证，当前默认保留 Core 严格语义。

## 需要补齐的自动化验收

- TTL 未过期复用、过期后重注册；强制刷新不受旧 TTL 阻碍。
- 并发请求 single-flight；失败/取消时不泄漏锁、不发布半成品身份。
- empty 200 只触发一次 refresh + 同路线 retry；第二次空响应终止。
- 401/403、429、5xx、malformed response、业务错误码、cancel 和 timeout 不触发身份轮换。
- catalog ProfileStore 前后字节一致；播放身份过期/刷新不修改 catalog identity。
- 注册、播放、retry 与 fallback 的 request count 始终落在单一总预算中。
- 每个 Stream 的 DRM KeyMaterial 仍与其 representation 绑定，不因身份刷新丢失或串用。

**状态更新（2026-12-04）：** 研究审计完成；Core 已实现 Client-owned、process-local 2h identity cache 与受限 exchange seam，并通过 fake provider/transport 的预算、并发槽、body size、redirect、取消、Close、single-flight 和 catalog ProfileStore 隔离测试。生产 Passport TT/Gorgon provider、注册/激活 wire contract、V103 route 集成与 empty-200/110001 精确刷新策略仍未实现；没有可审计 deterministic request/response vectors 前不得猜测协议。最终实机测试不是继续开发的前置条件，但生产 wire 实现的协议证据是。
