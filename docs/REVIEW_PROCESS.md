# 独立审核与跨对话接力流程

本文件是唯一的审核流程、检查清单、证据标准与报告模板；新审核提示词见 [INDEPENDENT_REVIEW_PROMPT.md](INDEPENDENT_REVIEW_PROMPT.md)。长期项目背景和维护者意图见 [PROJECT_CHARTER.md](PROJECT_CHARTER.md)。审核报告按日期保存在 `docs/reviews/`，不要为同一套流程重复创建多份规则文档。

审核是针对固定代码快照的工程判断。文档、测试或 CI 中出现“完成”字样都不是充分证据；每份结论只对报告写明的 SHA、范围和验证证据有效。

## 1. 角色、权限和目标

- **Developer（开发者）：** 按维护者授权和 ROADMAP 实现功能、运行测试、修复 CI、更新 HANDOFF。
- **Reviewer（审核者）：** 独立检查固定 commit/range 的源码、调用路径、测试、CI、兼容性、安全、资源和文档；默认只记录问题，不替开发者修改产品实现。
- **Maintainer（维护者）：** 用户本人；决定产品需求、优先级、范围、架构方向、许可证和阶段推进。

开发者与审核者应尽可能来自不同对话。审核者不得只凭个人偏好强制大规模重构或新增技术体系；任何结构性改造建议必须指出现有设计在哪个可复现场景失败、具体影响、最小替代方案、迁移成本和回滚路径。

除非维护者明确授权，审核者不得改变项目目标、阶段顺序、公共 API 方向、稳定协议行为、许可证或跨仓库范围；不得修改旧稳定仓库、其他产品仓库、Release、Secrets 或仓库设置；不得把未来阶段尚未实现的功能判为当前阶段缺陷。没有证据的怀疑应列为待调查项，不应包装成确定性缺陷。

## 2. 新 Reviewer 的接手与上下文恢复

开始审核时必须读取：
1. 根目录 `AGENTS.md`；
2. `docs/PROJECT_CHARTER.md`；
3. `README.md`；
4. `docs/HANDOFF.md`；
5. `docs/ROADMAP.md`；
6. 本文件；
7. HANDOFF 指向的最近相关审核报告，以及本阶段每项 Carry-forward 的原始来源报告。

然后根据实际变更范围补充阅读：
- 架构 / 公共 API：`docs/ARCHITECTURE.md`、`docs/DECISIONS.md`、`docs/MOBILE_BINDINGS.md`；
- v1.0.3 / 协议 / 签名 / 设备字段：`docs/BASELINE.md`、`docs/COMPATIBILITY.md`、`docs/compatibility/` 中的相关记录；
- 测试 / 资源：`docs/TESTING.md`、`docs/PERFORMANCE.md`；
- M2 设备、Transport、Signer、目录：`docs/M2_PROTOCOL_BOUNDARIES.md`；
- Go 工具链、绑定和 Release：`docs/TOOLCHAIN.md`、`docs/MOBILE_BINDINGS.md` 及相关供应链记录。

必须核实文件在目标 SHA 实际存在。文件不存在时记录为档案缺失，不得假定它的内容。不要机械阅读所有历史材料；按代码调用路径加载相关专题即可。

## 3. 固定审核对象并保护并行开发

开始审查前，通过 GitHub 实际核查：
- 仓库 default branch、当前 HEAD 和近期提交；
- base SHA、target SHA、精确 commit range、完整 diff 和变更文件；
- 关键代码的调用链和必要的前序提交；
- 相关 PR 与实际 GitHub Actions run / job；
- CI 的 head SHA 是否覆盖被审代码；
- 本次是否存在并行开发或目标分支继续前进。

不能依赖旧聊天、旧 HANDOFF 或旧审核报告里的 SHA 来推断当前状态。必须在报告中固定本次 target SHA。如果目标分支在审核期间继续前进，说明本次只审查哪个 SHA；后续提交不自动包含在结论中。

若关键实现尚未推送、目标 SHA 不稳定或不能取得必要证据，应出具明确的中期风险观察或 `INCONCLUSIVE`，不得冒充最终审核通过。

并行开发期间：
- Reviewer 不得向 main 提交产品实现。
- 不得覆盖 Developer 正在修改的 HANDOFF、ROADMAP、README、AGENTS 或其他活跃文档。
- 若报告需要先落地，使用独立分支/PR；待目标 SHA 与交接状态稳定后再整合。
- 已有文档审核 PR 如果与 Developer 的新提交发生冲突，应以最新 main 为基础重新整理，而不是强行覆盖。

## 4. 证据等级与可支持的结论

每条重要结论必须说明证据类型、目标 SHA/环境、实际结果、支持什么、仍不能证明什么。

| 标签 | 可支持的结论 | 不能单独证明 |
|---|---|---|
| Documented | 设计意图、计划或历史陈述 | 代码已经实现或行为正确 |
| Code-inspected | 已检查具体源码路径和逻辑 | 运行时行为必然正确 |
| Unit-tested | 实际执行的用例通过 | 未覆盖输入、真实上游或设备兼容 |
| CI-verified | 对应 SHA、runner、工具链和 job 真实通过 | 真实协议、设备性能或另一平台正常 |
| Emulator-verified | 指定模拟器和系统组合通过 | 物理设备、厂商 ROM 或低端硬件正常 |
| Device-verified | 指定物理设备的指定场景通过 | 其他设备、OS 或平台自动通过 |
| Upstream-verified | 指定时间和请求路线的真实服务交互成功 | 所有接口、用户或长期可用性 |
| Not verified | 缺少充分证据 | 既不等于失败，也绝不等于通过 |

GitHub CI 的 workflow 文件存在，不等于 run 成功。报告需给出 run 链接、job 结果和 head SHA。目标 SHA 后只有 Markdown 改动时，可以说明源码快照未变，但必须实际核查 diff 和 workflow 的路径触发规则。

CI、fixture、真实上游和实机测试是不同维度，不得互相替代。比如 fixture-backed SearchCatalog 只证明本地编排与给定 fixture 协作，不证明真实红果注册加密、线上签名算法或服务端 schema 兼容。

## 5. 审核范围与优先级

当前里程碑 ROADMAP 的验收条件是阶段门禁。报告须明确纳入范围、排除范围与未执行的验证。

建议优先顺序：
1. 正确性、数据完整性与对外 API 契约；
2. 安全、隐私、设备身份、签名、重定向和密钥；
3. v1.0.3 协议行为兼容；
4. 超时、取消、重试、并发、内存和资源上限；
5. 测试有效性、CI 与工具链；
6. 跨平台可行性、架构与维护成本；
7. 文档质量和代码风格。

检查实际风险，不要求每次审核所有模块，也不因 P2/Note 反复推翻已验收的历史阶段。不在范围不等于通过；未验证不等于失败或通过。若发现重大跨阶段安全问题，需解释其与当前阶段的具体关系。

## 6. 通用技术检查清单

### 6.1 正确性和调用路径
- [ ] 从公共 API 跟踪到实际调用、状态变化、返回值和清理路径。
- [ ] 覆盖 nil/empty、零值、缺失字段、异常字段、部分失败和边界输入。
- [ ] 检查数据所有权、共享可变对象、并发竞争、重入和资源生命周期。
- [ ] 检查错误是否稳定、可判别且不会默认泄露凭据。
- [ ] 检查 context 取消/超时是否覆盖网络、Body 读取、解析和存储阶段。
- [ ] 测试是否真的能在有缺陷的实现下失败，而不是只检查对象非空或 `err == nil`。

### 6.2 v1.0.3 协议兼容
- [ ] 使用固定的 openhongguo v1.0.3 tag/commit，不把旧仓库最新 main 当作基线。
- [ ] 对比适用的 HTTP method、origin/path/query、Header、Body、编码、顺序、签名输入和设备字段。
- [ ] 对比响应字段类型、可空性、未知字段、错误分类、限流与 fallback 终止条件。
- [ ] 任何有意差异都有来源、理由、fixture 和回归测试。
- [ ] 不能因为新代码更整洁或构建通过，就推断协议行为仍兼容。

### 6.3 安全和隐私
- [ ] Token、Cookie、签名、设备凭据、密钥及个人数据不会无意进入日志、错误、fixture 或诊断导出。
- [ ] 重定向、TLS、Origin、认证 Header 和请求 Body 的 trust boundary 明确。
- [ ] 设备身份的持久化、删除、重建、轮换和失败恢复语义明确。
- [ ] KeyMaterial 生命周期和 stream 关联安全（适用于 M3）。
- [ ] 新依赖、移植代码和生成工具有来源、版本与许可证记录。

### 6.4 性能和老设备
- [ ] 没有无界 goroutine、队列、缓存、并发、重试或请求扇出。
- [ ] 网络请求、Response Body、Profile、签名 Body 和单次 operation 有明确资源预算。
- [ ] 没有不必要的媒体流全量缓冲、重复大对象复制或后台常驻工作。
- [ ] benchmark 有环境、输入规模和可比较基线。
- [ ] 没有把开发机数据或 CI 结果当作 Android 实机性能证据。

### 6.5 API、跨平台和维护性
- [ ] 根 Go API 与未来 gomobile façade 边界明确。
- [ ] 错误码、nil/empty、取消、分页和数据模型语义有 Android/iOS 一致方案。
- [ ] 新抽象解决了具体问题；没有无理由引入框架、插件、DI、反射、消息总线或层层代理。
- [ ] 不必要的大范围重命名或公共 API 变化要有理由、迁移和回滚方案。
- [ ] 风格建议不能冒充正确性缺陷。

## 7. 里程碑专项检查

清单只用于选择与本次改动相关的项目，不要求提前实现后续阶段全部功能。

### M1 / M1.1 — 工程与通用边界
- [ ] Client 初始化无隐式网络/存储 I/O、后台 goroutine 或全局副作用。
- [ ] Transport、ProfileStore、错误分类和 Close/Body 生命周期有测试。
- [ ] 重定向、超时、取消、数据所有权和脱敏有回归测试。
- [ ] CI 的 go mod verify、gofmt、vet、test、race、build 覆盖目标 SHA。
- [ ] 根 Go API 与未来移动绑定清楚分离。

### M2 — 设备、持久化、Transport、签名与目录
必须逐项核查 M1.1 历史审核的 Carry-forward：
- [ ] 自定义 Transport / 自定义 http.Client 的重定向责任在公共 GoDoc 中清楚说明；该实现不会被假定自动继承 Core 的 CheckRedirect。
- [ ] ProfileStore.Load 独立快照契约是 MUST，真实 Store 不共享内部可变切片；Client 也有防御性复制和回归测试。
- [ ] 签名请求、注册和激活不自动重放；覆盖 GET/POST 与 301/302/303/307/308 的适用行为。
- [ ] 只有明确安全的方法允许自动重定向；必须检查未知/自定义 HTTP 方法，而不能只列举几个常见副作用方法。
- [ ] Response Body 有硬字节上限和稳定超限错误；极端配置值不会引发整数溢出或 panic。
- [ ] 请求并发数与单次 operation 网络交换预算由 Core 实际限制；HTTP/2 连接数不是请求流量上限。
- [ ] Profile schema、版本、字段校验、数据所有权、原子写入、损坏数据和错误恢复有清楚的契约与测试。
- [ ] 签名输入、query 改动、Header allow/deny、Body ownership、重定向及错误分类有测试。
- [ ] 目录分页、空结果、畸形响应、limit/cursor 与缺少 ID/title 有适用测试。
- [ ] fixture 已脱敏；真实协议 adapter、真实服务交互和实机联调状态如实说明。
- [ ] 未经维护者确认许可证，不直接复制旧 SDK/外部源码。

M2 的完整 ROADMAP 验收还包括真实设备联网联调和真实请求/响应协议证据；不能以合成 fixture 通过代替。如果 M2 当前只实现了 SearchCatalog vertical slice，应明确称为“M2 第一版/垂直切片已实现”，不能声称完整 M2 验收完成。

### M3 — Playback、fallback 与 DRM
- [ ] 保持 v1.0.3 既定路线顺序或以证据记录差异。
- [ ] fallback 只在定义的可恢复错误下发生，且请求/重试总量有界。
- [ ] URL、codec、清晰度、有效期及保护状态有校验。
- [ ] streams 和 KeyMaterial 不会跨来源或密钥上下文错误合并。
- [ ] 加密/明文混合、密钥缺失、状态冲突、取消、限流和失败回退均有测试。
- [ ] 不以“拿到播放 URL”替代真实可播放/可解密验证。

### M4 — gomobile / AAR / XCFramework
- [ ] 只对明确的 bindings/mobile façade 执行绑定。
- [ ] 固定并记录工具链，干净 checkout 可重复构建。
- [ ] Android/iOS API、错误、nil/empty、取消和资源生命周期语义一致。
- [ ] 同一 Core commit 与产物哈希可追溯；真实绑定构建通过后才可宣称产物已验证。

### M5 — Android 应用与老设备
- [ ] 应用锁定明确 Core 版本；新旧应用数据互不意外覆盖。
- [ ] 安装/升级/清理、搜索/详情/分集/播放/切集和错误恢复完成闭环。
- [ ] 在指定低端/旧设备实测；记录型号、OS、SoC/RAM（可得时）、Core SHA、步骤和资源数据。
- [ ] 模拟器通过不冒充物理设备通过。

### M6 — Release、许可和供应链
- [ ] LICENSE 由维护者明确确认。
- [ ] 依赖、移植代码、NOTICE、版本和来源经过核验。
- [ ] Module tag、AAR、XCFramework、应用依赖均可追溯到精确 Core SHA。
- [ ] Release CI、checksums、产物清单和变更说明真实可查，未验证能力不作发布承诺。

## 8. Finding 标准、级别和结论

每个正式 Finding 必须包括：
- 唯一编号和级别；
- 信心程度 High / Medium / Low；
- 文件路径、函数/符号，尽可能包含行号；
- 已观察到的事实，并明确区分推断/假设；
- 触发条件、输入或调用路径；
- 对功能、安全、兼容、数据、资源或维护的具体影响；
- 支持结论的源代码、测试、CI、上游或设备证据；
- 最小修复建议和可执行验收条件；
- 是否阻塞当前阶段、下一阶段或 Release。

级别定义：
- **P0 / Blocker：** 严重安全/隐私泄露、数据破坏、核心设计无法继续或稳定数据被破坏。
- **P1：** 高概率功能错误、协议/数据完整性风险、关键安全边界失效或阶段关键验收门禁未通过。
- **P2：** 契约不清、边界覆盖不足或非立即风险，可带条件进入后续阶段，但必须有责任阶段。
- **Note：** 非阻塞建议、优化观察或待确认事项。

没有复现路径和具体影响的个人偏好，不得升级为 P1/P2。没有足够证据的怀疑应列为 Open Question / Investigation。不能为了让报告显得有价值而制造 Findings。

正式结论只能是：
- **PASS：** 本阶段适用门禁均有充分证据，没有 P0/P1。
- **PASS WITH CARRY-FORWARD：** 本阶段门禁满足、没有 P0/P1，剩余事项有明确责任阶段与验收条件。
- **CHANGES REQUIRED：** 存在 P0/P1，或本阶段关键门禁未通过。
- **INCONCLUSIVE：** 关键源码、SHA、CI、测试、真实上游或设备证据不可得，无法可靠判断。

不能用“未验证”代替失败，也不能把 `INCONCLUSIVE` 写成“基本通过”。

## 9. Carry-forward 生命周期

每个遗留项需要登记：
- 唯一 ID；
- 原始报告、发现时 SHA 与原因；
- 原要求、影响及级别；
- 责任里程碑或解除条件；
- 状态：`Open` / `Resolved` / `Deferred` / `Rejected`；
- 解决时的修复 SHA、测试与复核证据。

不能只写“后续处理”。跨越原定责任阶段仍未解决时必须重新评估。Deferred 应说明原因与再次检查条件；Rejected 应保留维护者决定和原因，不得静默删除。已修复的项只有在代码、测试和相关证据支持时才能标记 Resolved。

## 10. 标准报告模板

正式报告按 `docs/reviews/YYYY-MM-DD-<milestone>-review.md` 归档，至少使用以下结构：

```markdown
# <Milestone> 独立审核报告

- 审核日期：
- 仓库 / 分支：
- base SHA：
- target SHA：
- commit range：
- 审核类型：
- 总结论：PASS / PASS WITH CARRY-FORWARD / CHANGES REQUIRED / INCONCLUSIVE

## 1. 范围与排除项
## 2. 审核时 GitHub 状态与固定 SHA
## 3. 项目背景、当前阶段与历史 Carry-forward
## 4. 证据矩阵（声明、证据类型、SHA/环境、结果、支持范围、未证明事项）
## 5. Carry-forward 状态
## 6. Findings（逐项使用以下结构）
### [P1-01] 标题
- 级别：
- 信心程度：
- 文件/符号/行号：
- 事实与触发场景：
- 实际影响：
- 证据：
- 与 v1.0.3 / 已接受决策的关系：
- 最小修复建议：
- 修复验收条件：
- 是否阻塞：

## 7. 正确性、安全、兼容、性能、跨平台、测试/CI、文档/许可专项结论
## 8. Carry-forward 登记（ID、级别、要求、责任阶段、状态、验收证据）
## 9. 总结结论、阶段门禁与下一步
## 10. 文档状态及并行开发冲突说明
## 11. Re-review 记录
```

报告对未执行的测试、真实设备、上游交互和性能测量明确写 Not verified。没有发现问题也应明确记录“未发现”，不要仅为填满模板制造问题。报告不能只写“总体没问题”，必须给证据链接和准确 SHA。

## 11. 文档更新、复审与不制造开发瓶颈

- 报告不能覆盖历史报告；修复后在关联报告中追加 Re-review，或创建新报告并引用旧报告。
- 只有在 Developer 未同时编辑相同文件、当前 SHA 已稳定时，才同步 HANDOFF/ROADMAP；有并行冲突则通过独立审核 PR 整合。
- P0/P1 修复后，CI 必须覆盖新 SHA；Reviewer 针对修复影响路径及必要回归面复核，不必无理由重审全仓。
- 一个结论不会自动延伸到后续提交；新的 target SHA 必须重新核查。
- 不为每个小 commit 反复做完整全仓审核。阶段内可完成可测试切片后集中审核，高风险改动单独提前审。
- P2/Note 必须具体、有限、有责任阶段；Reviewer 不应通过无限提出建议制造返工。
- 审核者只审查并记录；实现、重构、跨仓库修改或 Release 仍需获得维护者授权。

