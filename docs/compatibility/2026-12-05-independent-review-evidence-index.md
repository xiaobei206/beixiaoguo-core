# Core 独立审核证据索引（开发者准备材料）

- 编制日期：2026-12-05
- 目标代码/测试 SHA：`3d0352d21ca58c444113554d37e921ced9e19bb4`
- 最近核验 main HEAD：`8b6a5c1dbf93cec020a13a0aa2723fc6aff63299`
- 性质：**Developer-prepared evidence index；不是独立审核报告，不作 PASS / PASS WITH CARRY-FORWARD 结论。**
- 用途：减少下一位独立 Reviewer 的资料定位成本；Reviewer 必须自行读取源码、测试、完整 diff 和 GitHub Actions，并独立判断每项 Carry-forward。

## 1. 目标快照与 CI

代码/测试 SHA `3d0352d21ca58c444113554d37e921ced9e19bb4` 是当前已知最后一个源码/测试变更 SHA。它的提交说明为 `style: format sign_v3 edge tests`，父提交为 `5e7e95872a8054ca57d98c64ac5e338e7730ce24`。从该 SHA 到最近核验 main HEAD `8b6a5c1dbf93cec020a13a0aa2723fc6aff63299` 的 GitHub compare 为 88 个后续提交；完整文件清单为 `README.md`、`docs/HANDOFF.md`、`docs/M6_RELEASE_READINESS.md`、`docs/ROADMAP.md`、`docs/compatibility/2026-12-05-independent-review-evidence-index.md`，均为文档，无源码、测试、依赖或 workflow 变更。

| Workflow | Run | Head SHA | 结果 | 必需 job |
|---|---:|---|---|---|
| Go CI | [47485048094](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485048094) | `3d0352d21ca58c444113554d37e921ced9e19bb4` | completed / success | Go 1.26.x #145564641254、Go 1.27.x #145564641377 |
| Mobile bindings CI | [47485047994](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485047994) | `3d0352d21ca58c444113554d37e921ced9e19bb4` | completed / success | Android AAR #145564641026、iOS XCFramework #145564641268、paired artifact verifier #145565151975 |

逐 job 读取结果：Go 1.26/1.27 的依赖验证、格式、vet、普通测试、race、build 均成功；Go 1.26 的 public API baseline step 按 workflow policy skipped，Go 1.27 对应 step success。Android AAR、iOS XCFramework 的绑定、NOTICE、归档校验、provenance/checksum，以及 paired verifier 的 checksum/source SHA/API snapshot 校验均成功。

**证据边界：** 这些是 CI-verified，不代表真实上游协议、独立签名 oracle、DRM 解包、真实授权媒体、持续播放、低资源设备性能或 Android/iOS/TV 实机验证。

## 2. M2 历史 Finding 与 carry-forward

来源报告：
- [2026-12-03-m2-review.md](../reviews/2026-12-03-m2-review.md)
- [2026-12-03-m2-rereview.md](../reviews/2026-12-03-m2-rereview.md)
- [2026-12-03-m2-rereview-third.md](../reviews/2026-12-03-m2-rereview-third.md)

原始 M2 Finding：
- `M2-P1-01`：普通 `Do` 的重定向策略由方法黑名单改为 GET/HEAD 白名单。当前 `transport.go` 的 `checkRedirect` 明确拒绝除 GET/HEAD 外的方法；独立历史复审确认原范围修复。
- `M2-P2-01`：`DoSigned` 原始 Body 所有权/关闭。当前 `DoSigned` GoDoc 声明接管并恰好关闭原 Body；需 Reviewer 继续检查实现与成功、失败、超限测试。
- `M2-P2-02`：Response Body 上限整数溢出。历史报告记录修复；当前 `client.go` / bounded body 实现需独立复核极值边界。
- `M2-P2-03`：缺少 DeviceDescriptor 时的构造时验证。当前 `NewClient` 在配置注册/目录/播放协议时执行 `options.Device.Validate()`。
- `M2-P2-04`：请求 Body 上限 API 与文档不一致。当前 `Options.MaxRequestBodyBytes` 存在，默认 1 MiB、最大 8 MiB。
- 后续 `M2-RR2-P2-01..03`：nil Header、空 Method、非规范 DeviceID/InstallID。第三轮复审报告记为原范围 Resolved；Reviewer 应按目标 SHA 重新抽查对应实现和回归。

M2 仍未解除的阶段门禁/问题：
- `M2-CF-01`：真实匿名注册、激活、目录协议及真实设备闭环；需要可脱敏请求/响应证据及真实设备联网注册、激活、搜索。
- `M2-Q1`：激活 HTTP 2xx Body 是否可能携带业务级失败码；目前合成 204 fixture 不能回答。
- `M1.1-P2-2`：ProfileStore.Load 独立快照；Client 边界防御性复制已解决 Core 边界问题，但未来生产 Store 仍须履行快照/原子保存契约。
- `M2-CF-02`：旧 Android 设备资源测量及维护者许可证/迁移许可决定。
- 目录接口完整度应按当前 ROADMAP 核对，不能只凭 SearchCatalog fixture 宣称 M2 全部完成。

## 3. M3 历史 Finding 与 carry-forward

来源报告：
- [2026-12-03-m3-review.md](../reviews/2026-12-03-m3-review.md)
- [2026-12-03-m3-rereview.md](../reviews/2026-12-03-m3-rereview.md)

历史 Finding：
- `M3-RR-P1-01`：Legacy/fallback 预签名请求 Host override。历史定向复审记录在公共 signed-policy 边界拒绝非空且不等于 URL.Host 的 Request.Host，并由 Legacy/fallback 两项测试覆盖；原范围在旧 SHA 的独立复审中 Resolved。
- `M3-RR-P2-01`：播放预检错误不应把注册、激活、ProfileStore/档案问题统一包装成激活错误。历史复审记录保留具体 Core ErrorCode，并有细分测试；原范围 Resolved。

M3 阶段 carry-forward：
- `M3-CF-01`：真实播放 adapter/parser 与脱敏原始响应 fixture（V5、video_tab、Legacy、fallback）。
- `M3-CF-02`：Spade KeyMaterial unwrap / ContentKey 与 stream 关联；需要独立测试向量及隔离/失败覆盖。
- `M3-CF-03`：真实授权媒体持续解码/解密与 iOS 共享模型验证。
- 最新目标 SHA 的独立 M3 复核尚未由本索引执行；历史修复集 PASS WITH CARRY-FORWARD 不能扩展成完整 M3 PASS。

## 4. 当前代码导航（以目标 SHA 为准）

- Transport 重定向策略：`transport.go` → `checkRedirect`、`sameOrigin`。
- Client 配置与资源限制：`client.go` → `Options`、`NewClient`、`Do`、`DoSigned`、`doWithPolicy`。
- 设备模型与 ROM 兼容：`device.go` → `DeviceDescriptor.Validate`、`PlaybackROMVersion`。
- 播放请求/路线/错误映射：`playback.go` → `ResolvePlayback`、预签名请求发送边界、预检错误包装。
- 对应回归：`m2_test.go`、`playback_test.go` 及其专项测试文件；Reviewer 应通过符号搜索定位当前测试，不依赖本索引代替源码检查。

## 5. 独立 Reviewer 的明确待办

1. 重新核实 default branch（main）、当前 main HEAD、代码/测试 SHA、完整 compare 文件列表及所有必要前序提交；本次已核实 HEAD 为 `8b6a5c1dbf93cec020a13a0aa2723fc6aff63299`，compare 为 88 commits / 上述五份文档。
2. 按 `docs/REVIEW_PROCESS.md` 逐项检查 M2/M3 原始报告和所有 re-review，核对 Carry-forward 是否被后续代码实际解决。
3. 对当前目标 SHA 的关键路径重新读源码和测试；特别检查 Body 生命周期、MaxInt64 response limit、DeviceDescriptor 构造校验、请求预算、Host authority 与错误码保持。
4. 对当前目标 SHA 精确核查 Go CI、Mobile CI 的 run head SHA、job 和 artifact verifier；不得把历史 SHA 的结果移植到新代码 SHA。
5. 明确列出真实上游、授权媒体/DRM、独立签名 oracle、性能测量、实体设备与 LICENSE/legal 的 Not verified / Maintainer decision 项。
6. 给出正式结论及新的 carry-forward 生命周期状态；本索引本身不关闭任何 Finding。

## 6. 不可越过的边界

本文件不是独立审核报告，不替代独立 Reviewer，不改变 M2/M3/M4 状态，不批准 API freeze、许可证、依赖再分发、稳定版 tag/Release，也不宣称真实上游、DRM、媒体或设备验收通过。
