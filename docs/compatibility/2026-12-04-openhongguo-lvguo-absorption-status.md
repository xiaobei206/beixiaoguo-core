# OpenHongguo / lvguo 技术吸收状态与后续观察清单

- 更新时间：2026-12-04
- 本文性质：暂停期接力档案；只同步参考状态，不授权恢复 Core 功能开发。
- Core 代码基线：`98b2f49276686d6ace2a00eaea645fda9e2844af`；当前 main 文档 HEAD 曾核对为 `d372ed931340d7c7f77f41637b804f0dd6c53fb3`。
- OpenHongguo：<https://github.com/xiaobei206/openhongguo>
- OpenHongguo 吸收档案：<https://github.com/xiaobei206/openhongguo/blob/main/docs/lvguo-core-absorption-2026-12-04.md>
- lvguo-core 参考：<https://github.com/Amor5207/lvguo-core>，本文前次核对源码 commit `faa878c3c781b830c0781114751e5bb0f8dbbcdc`。

## 1. 当前接手规则：Core 已按维护者要求暂停

Core 维护者已明确暂停 Core 的持续开发。新 GPT 接手后应：

1. 读取 `AGENTS.md`、`docs/GPT_HANDOFF_PROMPT.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md` 和本档案。
2. 重新查询两仓 main、最新 commit 与精确 SHA 的 CI；本文 SHA 是历史检查点，不可当作永久最新状态。
3. 在维护者明确恢复开发前，**不要继续 Core 功能实现、不要推进里程碑、不要创建 Release/tag**。只在用户要求时维护交接/兼容文档或做只读分析。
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

## 3. MiniReelDevice：OpenHongguo 最新实现进展（尚未通过 CI）

lvguo 的关键设计不是“遇到 110001 就随便换一个 device id”，而是独立于普通设备档案的播放身份：
- 字段包括 `device_id`、`install_id`、`cdid`、`openudid`、`egdi`。
- 单独请求 `log5-applog-lq.fqnovel.com/service/2/device_register/`，Passport TT envelope 加密/解密与 Passport Gorgon headers。
- 注册成功后 best-effort 调用 `log5-applog-lf.fqnovel.com/service/2/app_alert_check/`。
- 播放 query 使用播放身份的 `iid/device_id/cdid/klink_egdi`，普通 catalog `DeviceStore` 不因此换身份。
- Green 缓存约 2 小时；空响应可在 route 内强制刷新并重试一次。其当前 110001 行为不是专门把 110001 映射为 force-refresh；因此不能宣称 MiniReel 本身已被证明是 110001 的解药。

OpenHongguo 正在主线引入独立的 Go 协议和 Client 级播放身份缓存/注册/激活，计划在 empty response 或播放业务码 110001 后尝试一次新播放身份，再保留现有 bounded shared-profile reset 作为最终回退。当前观察到的 OpenHongguo 最新提交链包含 `internal/protocol/mini_reel.go`、`sdk/mini_reel.go` 与 `sdk/media.go` 的接入；截至本文更新时最新对应 Actions 仍需按 OpenHongguo main 精确 SHA 检查，Go CI 尚未形成成功证据。**在最新 Go + Node CI 成功前，不得标记 MiniReel 已通过自动化；在真实授权环境验证前，不得称服务端兼容已证实。**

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
| MiniReel 独立播放身份 | 正在实现，CI/线上证据待核实 | 仅有审计与既有身份生命周期基础 | 等 Open 实现稳定并重新审计后再迁移 |
| Passport TT 加密/解密与 Gorgon | Open 正在独立实现 | 当前注册协议为普通匿名设备注册 | 先验证测试向量、许可边界与请求契约 |
| VideoTab 特殊 host 顺序及终止错误边界 | 已实现 B→A 和认证/限流终止行为 | 已有 endpoint-specific adapter 与终止错误矩阵 | 继续保留 per-route 策略，不强行抽成同一 host 顺序 |
| Legacy Multi body 与 route | Open 保留历史 Multi compatibility route | 已审计 body 与路线差异，Core 保留自己的 Legacy | 只有真实差异被 fixture 证实后才加独立 route |
| Device heartbeat / EGDI 生命周期 | 普通设备与 MiniReel 播放身份分离；普通设备约 6h heartbeat | 已有普通设备 heartbeat；播放身份尚未稳定 | 明确身份作用域，避免共用 heartbeat 语义 |
| 结构化安全诊断 | Open 记录静态错误分类/状态/route，避免打印敏感消息 | Core 有统一诊断与脱敏规则 | 持续核对错误分类、route 标签和无敏感数据日志 |
| DRM 与 per-stream KeyMaterial | 需要保持 Stream 与密钥材料配对 | Dynamic 已有多 representation KeyMaterial 隔离测试 | 任何新 route 都要补 DRM/key pairing fixture |
| 资源/请求预算与并发刷新 | Green 有 bounded route attempts，但强制刷新存在并发重复注册风险 | Core 有共享 playback budget；MiniReel 未迁移 | 采用 generation-aware 单次刷新，所有预检和重试计入总预算 |
| Search/Person/filters/recommendation parity | 持续观察上游 API 变化 | 多数已迁移，详见 HANDOFF/ROADMAP | 按 pinned SDK contract 与真实差异逐项核实，不做盲目“全量同步” |

## 5. 证据与许可证边界

- lvguo-core 源仓声明 GPL-3.0。默认只学习公开行为、请求契约与测试思路，在本项目自有模块中独立实现；不复制整段实现、不引入运行时依赖。
- 记录 source commit、文件/函数、Observed / Hypothesis / Verified 等级。外部修复不是根因证明。
- fixture 测试验证本地实现契约，不证明线上服务接受；GitHub CI 通过也不证明实机播放。
- 每次 OpenHongguo 主线有新的 lvguo 吸收，Core 接手 GPT 都要先读其最新 [吸收档案](https://github.com/xiaobei206/openhongguo/blob/main/docs/lvguo-core-absorption-2026-12-04.md)，再对照 Open 当前 main 和 CI 更新本表；Core 暂停期间只记录，不自行启动迁移。
