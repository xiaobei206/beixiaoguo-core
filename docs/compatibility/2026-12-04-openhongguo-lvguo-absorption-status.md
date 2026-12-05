# OpenHongguo / lvguo 技术吸收状态与后续观察清单

- 更新时间：2026-12-04
- 本文性质：历史暂停期接力档案；仅记录当时参考状态。维护者随后已明确恢复 Core 持续开发，当前工作以最新 docs/GPT_HANDOFF_PROMPT.md、AGENTS.md 和 docs/HANDOFF.md 为准。外部参考仓库仍保持只读。
- Core 代码基线：`98b2f49276686d6ace2a00eaea645fda9e2844af`；当前 main 文档 HEAD 曾核对为 `d372ed931340d7c7f77f41637b804f0dd6c53fb3`。
- OpenHongguo：<https://github.com/xiaobei206/openhongguo>
- OpenHongguo 吸收档案：<https://github.com/xiaobei206/openhongguo/blob/main/docs/lvguo-core-absorption-2026-12-04.md>
- lvguo-core 参考：<https://github.com/Amor5207/lvguo-core>，本文前次核对源码 commit `faa878c3c781b830c0781114751e5bb0f8dbbcdc`。

## 1. 历史暂停指令（已被后续维护者恢复指令覆盖）

以下只记录此前暂停期约束，不再作为当前 Core 开发指令。维护者已在后续明确要求恢复 Core 持续开发；新 GPT 接手应以最新 docs/GPT_HANDOFF_PROMPT.md 的明确指令为准：

1. 读取 `AGENTS.md`、`docs/GPT_HANDOFF_PROMPT.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md` 和本档案。
2. 重新查询两仓 main、最新 commit 与精确 SHA 的 CI；本文 SHA 是历史检查点，不可当作永久最新状态。
3. 此处原“暂停开发、不得推进里程碑”的约束属于历史指令，已由后续明确恢复开发的维护者命令取代；不能据此中止当前 Core 自动化开发。稳定 Release/tag 仍受 M6 门禁约束。
4. OpenHongguo 是只读兼容参考，不是 Core 的运行时依赖，也不允许 Core GPT 顺手修改 OpenHongguo。
5. 不把源码参考或 fixture CI 描述为真实服务接受、授权媒体播放、DRM 实际解密或实机验证。

## 2. 已吸收：Dynamic 播放路线

OpenHongguo 已独立实现并测试 Dynamic 路线：
- 路由顺序：`VideoTab → Single → Dynamic → 原有 Multi 兼容路线 → Legacy`。
- Dynamic 使用独立 endpoint/body builder：`/novel/player/multi_video_model/player/v1/`，请求体包含 `dr_scene=player`、`biz_param.caller_scene=player`、`mixed_video_id_map["1"]=[vid]`，不照搬 Single/Legacy 的顶层字段。
- 签名 digest 使用有序 query 与 gzip 后的 body bytes；endpoint path 选择路由但不进入 V5 digest。
- Parser 优先支持 `data["1"][vid]`，并保留旧响应结构。
- OpenHongguo 精确 SHA `baf1f9525033d1828c0c555cbb19cd6e6e446112` 的 Actions run [#47266548019](https://github.com/xiaobei206/openhongguo/actions/runs/47266548019) 曾通过 Go 和 Node。此结论仅适用于该代码 SHA；后续 OpenHongguo 的 MiniReel 工作另有独立状态。
- Core 当前已吸收 Dynamic 的基础 adapter/parser/route 和更完整的 fake-transport E2E。Core 精确代码 SHA `98b2f49276686d6ace2a00eaea645fda9e2844af` 的 Go CI [#47270217412](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47270217412) 通过双 Go 版本；Mobile CI [#47270217456](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47270217456) 当时仍需按 HANDOFF 继续核实最终 iOS/artifact re-verification，不能直接写成 M4 全绿。

完整 wire contract 与测试缺口见 [Dynamic 迁移说明](2026-12-04-lvguo-dynamic-playback.md) 及 [OpenHongguo 吸收档案](https://github.com/xiaobei206/openhongguo/blob/main/docs/lvguo-core-absorption-2026-12-04.md)。

## 3. MiniReelDevice：OpenHongguo 当前实现（route-local CI 已通过；线上未验证）

lvguo 的关键设计不是“遇到 110001 就随便换一个 device id”，而是独立于普通设备档案的播放身份：
- 字段包括 `device_id`、`install_id`、`cdid`、`openudid`、`egdi`。
- 单独请求 `log5-applog-lq.fqnovel.com/service/2/device_register/`，Passport TT envelope 加密/解密与 Passport Gorgon headers。
- 注册成功后 best-effort 调用 `log5-applog-lf.fqnovel.com/service/2/app_alert_check/`。
- 播放 query 使用播放身份的 `iid/device_id/cdid/klink_egdi`，普通 catalog `DeviceStore` 不因此换身份。
- Green 缓存约 2 小时；空响应可在 route 内强制刷新并重试一次。其当前 110001 行为不是专门把 110001 映射为 force-refresh；因此不能宣称 MiniReel 本身已被证明是 110001 的解药。

OpenHongguo 已在 main 完成独立的 Go 协议和 Client 级播放身份缓存/注册/激活，并将刷新行为前移到当前播放路线。最新源码 SHA `d229629f187f47d6e8160d664ee81b3d0b9d175a` 的 Actions [#47287183240](https://github.com/xiaobei206/openhongguo/actions/runs/47287183240) Go/Node 均成功；独立的跨路线 fake-server 测试覆盖空响应、`110001`、route-local retry、TTL/并发刷新、目录身份隔离，以及共享设备轮换后注册新 MiniReel 身份。文档提交后的精确 SHA `d3adf12673d5f933ffdfa5324174cd834a8de928` 的 Actions [#47287252060](https://github.com/xiaobei206/openhongguo/actions/runs/47287252060) 亦成功。

其语义是：MiniReel 作为独立播放身份，不写回持久化 catalog `DeviceProfile`；当前 route 遇到成功 HTTP 下的空响应或播放业务码 `110001` 时，刷新播放身份并重试该 route 一次；若仍失败，继续使用原有有限的 shared-profile reset 作为最终回退。成功进行共享设备 reset 后会清除 MiniReel cache，避免下一次循环继续复用已拒绝的身份。测试仅证明本地协议和客户端回退合同，不证明真实服务端已接受请求，也不证明每次 `110001` 都由身份导致。

实施完成后，应把 OpenHongguo 中通过 CI 的独立实现作为 Core 后续设计参考，而不是直接复制。Core 需要重新设计自己的接口和预算，至少覆盖：
- playback identity 与 catalog identity 的隔离；
- 2 小时 TTL、显式失效、失败时保留旧身份/共享身份回退；
- generation-aware refresh / single-flight，确保并发失败只注册一次；
- 空响应与 110001 分开分类，刷新次数与整条 route 的请求预算都有限；
- 注册/激活失败、取消/超时、401/403、429、5xx 不引发无意义身份轮换；
- Query/header/body、TT encrypt/decrypt、Gorgon 和激活请求的确定性 fixtures；
- DeviceProfile/Store 不被播放身份覆写，日志不暴露身份、seed、签名值或原始敏感响应。

专项审计历史：[MiniReel 播放身份审计](2026-12-04-minireel-playback-identity-audit.md)。

## 4. 后续值得持续研究的 lvguo 技术清单

| 技术方向 | OpenHongguo 参考现状 | Core 当前状态 | 后续策略 |
|---|---|---|---|
| Dynamic route 与响应分组 | 已实现并有精确 SHA Go/Node CI | 已实现；Core fake-transport E2E 覆盖增强 | 只在上游契约变化时更新 |
| MiniReel 独立播放身份 | 已实现 route-local retry、TTL/并发刷新与 reset invalidation；源 SHA `d229629` Go/Node CI success；真实服务/实机待验 | 已独立实现 Client-owned 2h generation-aware cache、Passport provider、bounded exchange 和同 route 一次 refresh；default V103 phone/ContentType=1 only | 保留 identity/catalog 隔离和统一预算；继续补自动化路线覆盖，真实服务接受与实机播放单独验收 |
| Passport TT 加密/解密与 Gorgon | Open main `d408072` 已实现 TT-data encrypt/decrypt 与 Passport Gorgon，Gorgon legacy assignment 在 `fdbb9e3` 修正 | `internal/passport` 已实现 TT-data gzip/SHA512/AES-CBC envelope 与 MiniReel legacy Gorgon permutation；固定向量和注册/响应解析测试通过 | 审查协议字段和 Apache-2.0 来源归属；不将固定向量视为 live server acceptance |
| VideoTab 特殊 host 顺序及终止错误边界 | 已实现 B→A 和认证/限流终止行为 | 已有 endpoint-specific adapter 与终止错误矩阵 | 继续保留 per-route 策略，不强行抽成同一 host 顺序 |
| Legacy Multi body 与 route | Open 保留历史 Multi compatibility route | 已审计 body 与路线差异，Core 保留自己的 Legacy | 只有真实差异被 fixture 证实后才加独立 route |
| Device heartbeat / EGDI 生命周期 | 普通设备与 MiniReel 播放身份分离；普通设备约 6h heartbeat | 已有普通设备 heartbeat；MiniReel playback identity 另有独立 2h generation-aware cache。真实 EGDI/heartbeat 服务端策略尚未验证 | 明确身份作用域，避免共用 heartbeat 语义；等待脱敏服务端证据验证 EGDI 生命周期 |
| 结构化安全诊断 | Open 记录静态错误分类/状态/route，避免打印敏感消息 | Core 有统一诊断与脱敏规则 | 持续核对错误分类、route 标签和无敏感数据日志 |
| DRM 与 per-stream KeyMaterial | 需要保持 Stream 与密钥材料配对 | Dynamic 已有多 representation KeyMaterial 隔离测试 | 任何新 route 都要补 DRM/key pairing fixture |
| 资源/请求预算与并发刷新 | Green 有 bounded route attempts；旧版本曾有并发刷新风险 | Core 已有共享 playback budget + Client-owned 2h generation-aware MiniReel identity cache；同 route 最多 refresh/retry 一次 | 保留有界预算和身份隔离；剩余差异是 MiniReel retry 后是否增加 shared-profile reset fallback |
| Search/Person/filters/recommendation parity | 持续观察上游 API 变化 | 多数已迁移，详见 HANDOFF/ROADMAP | 按 pinned SDK contract 与真实差异逐项核实，不做盲目“全量同步” |

## 4.1 Core MiniReel/Passport 独立实现状态（2026-12-05 更新；旧 checkpoint 保留）

- Core 最新生产实现 checkpoint：`2ecf296192badc1a4b20f32a8af1483d3736c00e`。OpenHongguo 行为参考 main `d4080728a1ee077ac776314e3a33b9d9b39b1146`；其 Gorgon legacy permutation 修正来自 `fdbb9e31a9a53d92d26276d9a43c9731c6955d57`。
- Core 独立实现 `internal/passport` TT-data 加/解密与 MiniReel legacy Gorgon，不引入 lvguo 运行时依赖、不复制 GPL 源码。实现用于默认 V103 phone/ContentType=1 的 Passport registration + best-effort activation；注入自定义 `Transport`、`*http.Client` 或 `RoundTripper` 不自动启用 provider。
- `playbackIdentityCache` 为独立 process-local 2h generation-aware cache；身份经共享 budget/bounded HTTPS exchange 获取，不覆写 catalog `ProfileStore`。V103 resolver 在 HTTP 2xx empty response 或精确业务码 `110001` 时最多刷新一次，并对当前失败 route 重试一次；其它错误不触发身份轮换。
- 自动化覆盖 deterministic TT envelope/Gorgon vectors、canonical gzip header、tamper/size bounds、Passport registration/response parsing/activation、default-config gate、custom transport fail-closed、cache concurrency/TTL/close、request budget/body/redirect/cancellation、identity/catalog isolation，以及 VideoTab 110001、Single empty-200、Dynamic 110001 route refresh。以上均为 fake transport/合成响应。
- 最新完整测试 SHA `2ea5a87d0276a142d55366021466cf6b47d38b02` 的 Go CI [#47347970216](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47347970216) 与 Mobile CI [#47347970141](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47347970141) 均 completed/success。Go job #145092559305/#145092559708 通过；Android AAR #145092565336、iOS XCFramework #145092564928、artifact re-verification #145093519755 全部通过。Android artifact #15847869874、iOS artifact #15847134377 的 checksums/source SHA/API snapshots 均复验成功。
- 不宣称 live MiniReel registration/activation 被服务端接受、真实 playback continuity、DRM 授权解密或设备播放成功。后续需要脱敏、合法且可审计的服务端证据；不得把固定向量或 CI 通过当作线上验证。
## 5. 证据与许可证边界

- lvguo-core 源仓声明 GPL-3.0。默认只学习公开行为、请求契约与测试思路，在本项目自有模块中独立实现；不复制整段实现、不引入运行时依赖。
- 记录 source commit、文件/函数、Observed / Hypothesis / Verified 等级。外部修复不是根因证明。
- fixture 测试验证本地实现契约，不证明线上服务接受；GitHub CI 通过也不证明实机播放。
- 每次 OpenHongguo 主线有新的 lvguo 吸收，Core 接手 GPT 都要先读其最新 [吸收档案](https://github.com/xiaobei206/openhongguo/blob/main/docs/lvguo-core-absorption-2026-12-04.md)，再对照 Open 当前 main 和 CI 更新本表；Core 持续推进独立实现，不能把本表或源码观察误作服务端/设备验收。


## 最新交接补充（2026-12-04，优先于本文件早期状态）

- Core 已恢复持续开发；本文第 1 节的“暂停”表述为历史记录，不是当前指令。当前代码/测试 SHA 与 CI 以 docs/HANDOFF.md 顶部交接为准。

- OpenHongguo 的 MiniReel 当前不是“未通过 CI”：精确源码 SHA `d229629f187f47d6e8160d664ee81b3d0b9d175a` 的 Go/Node CI [#47287183240](https://github.com/xiaobei206/openhongguo/actions/runs/47287183240) success；后续 docs-only SHA `d3adf12673d5f933ffdfa5324174cd834a8de928` 的 CI [#47287252060](https://github.com/xiaobei206/openhongguo/actions/runs/47287252060) success。
- Route-local empty/110001 refresh and retry, generation-aware single-flight, 2h TTL, independent catalog identity and invalidation after bounded shared-profile reset are implemented and covered by fake-server CI.
- This is still not live-service-verified. MiniReel registration acceptance, playback continuity, authorized-media behavior and physical Android/iOS/TV tests remain PENDING.
- Superseded by the maintainer's 2026-12-05 instruction to resume Core development and align its target to OpenHongguo v1.0.7. This file remains the historical lvguo/MiniReel record; current v1.0.7 gaps and priorities are in [the migration matrix](2026-12-05-openhongguo-v1.0.7-migration.md).
