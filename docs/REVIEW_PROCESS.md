# 独立开发审核与跨对话接力流程

本文件定义审核流程和权限边界。完整背景见 docs/PROJECT_CONTEXT.md；新审核者从 docs/REVIEW_START_HERE.md 接手；技术检查见 docs/REVIEW_CHECKLISTS.md；报告格式见 docs/REVIEW_REPORT_TEMPLATE.md。

仓库文档是项目长期事实档案，但任何文档都不能替代当前源码、测试、CI、上游和设备证据。每份审核结论只对报告写明的 SHA、范围和证据有效。

## 1. 角色、职责与权限

- **Developer（开发者）：** 按维护者授权和 ROADMAP 实现功能、测试、修复 CI，更新开发状态和交接档案。
- **Reviewer（审核者）：** 独立核查固定 commit/range 的代码、测试、CI、兼容性、安全、资源和文档；给出可复现、可验证的 Findings。默认不负责实现修复。
- **Maintainer（维护者）：** 用户本人；决定项目优先级、产品需求、范围、架构方向、许可证和阶段推进。

Reviewer 可以指出现有设计确实失败的证据并建议最小修复，但没有权力仅凭个人偏好改变项目目标、架构方向、阶段顺序、产品需求、许可证或跨仓库范围。

Reviewer 不得：
- 将个人风格偏好包装成 P0/P1/P2 缺陷；
- 为追求“更通用”“更现代”而无证据引入框架、依赖、抽象层或重构；
- 将未来阶段尚未实现的功能判为当前阶段不合格；
- 顺手修改产品实现、稳定仓库、其他产品仓库、Release、Secrets 或仓库设置；
- 把猜测写成已确认的根因，或把未验证写成通过；
- 仅因 P2/Note 要求推翻已经验收的历史阶段。

## 2. 审核触发时机

### 里程碑完整审核
- M1 / M1.1：工程骨架、网络边界、错误、工具链与工程规则。
- M2：设备、持久化、Transport、签名、目录 API。
- M3：Playback Resolver、播放状态机、fallback、DRM、KeyMaterial 与媒体选择。
- M4：gomobile、AAR、XCFramework 和跨平台 API。
- M5：新 Android 应用集成、完整播放闭环和老设备验收。
- M6：Release、许可证、依赖、包体和供应链。

### 高风险专项审核
签名/加密、密钥、设备身份、认证、重定向、TLS、Header/Body、代理、重试/并发预算、Profile 持久化、DRM 合并、KeyMaterial 生命周期、跨平台 API、并发安全、大范围协议重构、新依赖或许可证变化，可在里程碑结束前启动专项审核。

普通注释、格式整理和低风险文档编辑不需要完整审核。

## 3. 新审核者必须恢复的上下文

新审核对话不能依赖旧聊天全文，也不能只读一份 HANDOFF 就开始判断。必须先按 docs/REVIEW_START_HERE.md 的阅读顺序恢复：

1. AGENTS.md；
2. docs/PROJECT_CONTEXT.md；
3. README.md；
4. docs/HANDOFF.md；
5. docs/ROADMAP.md；
6. docs/REVIEW_PROCESS.md；
7. docs/REVIEW_CHECKLISTS.md；
8. docs/REVIEW_REPORT_TEMPLATE.md；
9. HANDOFF 指向的最近相关报告，以及本阶段遗留项的来源报告。

根据实际改动路径，按 REVIEW_START_HERE.md 加载 ARCHITECTURE、BASELINE、DECISIONS、TESTING、PERFORMANCE、COMPATIBILITY、MOBILE_BINDINGS、TOOLCHAIN 和相关兼容性记录。不要机械阅读所有历史资料，也不能因为专题文档未阅读就对相关领域作肯定结论。

## 4. 固定审核对象与并行开发保护

每次审核都必须针对明确的：
- 仓库和分支；
- base SHA；
- target SHA；
- commit range；
- 本次纳入的文件、包和调用路径；
- 明确不在范围的项目。

开始前必须从 GitHub 重新核查 default branch、HEAD、提交历史、diff、文件树、PR 状态、实际 Actions runs 和相关 checks。旧聊天、旧 HANDOFF 和历史审核报告中的 SHA 不能当成当前 HEAD。

如果 Developer 仍在推进本里程碑：
- 优先选择已经推送、可以固定 SHA 的审查快照。
- 不审查一个不断变化的“最新 main”并声称结论覆盖之后提交。
- 若目标 SHA 在审核期间继续前进，报告必须注明本次固定审核的 SHA；新增提交不自动纳入结论。
- 无法确认稳定审查快照或关键改动尚未提交时，输出 INCONCLUSIVE，或明确标为中期风险观察，不得冒充最终里程碑通过。
- Reviewer 不得向 main 提交产品实现。
- 不得直接覆盖 Developer 正在更新的 HANDOFF、ROADMAP、README、AGENTS 或其他活跃文件。
- 如果必须先保存报告，优先使用独立审核分支/PR；待 Developer 的目标 SHA 和交接状态稳定后再整合。

## 5. 审核范围与阶段边界

1. 当前阶段的目标和 ROADMAP 验收门禁是本阶段主要评判标准。
2. 可检查历史模块是否被本次改动回归，但不需要无理由重做未变化历史代码的完整审核。
3. 未来阶段尚未实现的功能属于计划，不是当前阶段缺陷。
4. 未验证不等于失败，也不等于通过；不在本次范围不等于已通过。
5. 发现超出阶段范围但有重大安全或兼容影响的问题，可以单独登记或建议专项审核，并说明其与当前阶段的关系。
6. 审核优先级依次为：正确性与数据完整性、安全与隐私、协议兼容、资源边界和 API 契约，然后才是可维护性与风格。
7. 不能仅凭“代码看起来不够优雅”要求大规模重构。结构性变更必须指出现有设计在什么可复现场景失败、具体影响、最小替代方案和迁移/回滚成本。

## 6. 证据标准

报告必须按具体声明标注证据类型，不能把它们混为一个笼统的“验证通过”：

- **文档证据：** 证明设计意图或历史陈述，不证明代码已经实现。
- **源码检查（Code-inspected）：** 证明检查过指定代码路径，不保证运行正确。
- **自动化测试（Unit-tested）：** 证明实际运行的指定用例通过，不覆盖未测试输入。
- **CI 验证（CI-verified）：** 必须提供真实 Actions run、job 结果、工具链/runner 和 head SHA；不能只看到 workflow 文件。
- **模拟器验证（Emulator-verified）：** 只证明指定模拟器和系统组合。
- **真实设备验证（Device-verified）：** 必须记录型号、SoC/RAM（可得时）、OS、应用/Core 版本和场景。
- **真实上游验证（Upstream-verified）：** 记录时间、请求路线、环境和脱敏证据。
- **未验证（Not verified）：** 没有足够证据，不能宣称通过。

这些证据维度互不完全替代。例如 CI 成功不证明真实协议正确；Android 实机成功不自动证明 iOS 成功；fixture 通过不等于服务端联调通过。每个重要结论应写清它能证明什么、不能证明什么。

## 7. Findings 的证据门槛

正式 Finding 必须尽可能包含：
1. 唯一编号和严重级别；
2. 文件路径、函数/符号，能定位时附行号；
3. 观察到的代码事实，和事实/假设的区分；
4. 具体触发场景、输入或调用路径；
5. 对功能、安全、兼容、数据、资源或维护的实际影响；
6. 支持结论的源码、测试、CI、上游或设备证据；
7. 信心程度 High / Medium / Low；
8. 最小修复建议；
9. 修复后可执行的验收条件；
10. 是否阻塞当前阶段、下一阶段或 Release。

没有复现路径和明确影响的个人偏好，不应升级成正式缺陷。证据不足的项目应列为 Open Question / Investigation，不得写成确定性根因。

## 8. 严重级别与审核结论

| 级别 | 定义 | 处理 |
|---|---|---|
| **P0 / Blocker** | 严重安全/隐私泄露、数据破坏、核心设计不可继续或稳定数据被破坏 | 阻止阶段推进/发布 |
| **P1** | 高概率功能错误、协议/数据完整性风险、关键安全边界失效或关键验收门禁未通过 | 修复并复审后才能继续受影响阶段 |
| **P2** | 契约不清、边界测试不足、非立即风险或需要后续明确处理的工程问题 | 可有条件进入后续阶段，必须登记责任阶段和验收条件 |
| **Note** | 非阻塞建议、优化观察或暂不采取行动的事项 | 由维护者/开发者按收益决定 |

审核结论只能是：
- **PASS：** 本阶段适用验收门禁均有充分证据；没有 P0/P1。
- **PASS WITH CARRY-FORWARD：** 当前阶段门禁已满足且没有 P0/P1；遗留事项被明确分配到后续阶段或解除条件。
- **CHANGES REQUIRED：** 存在 P0/P1，或本阶段关键验收门禁未通过。
- **INCONCLUSIVE：** 关键源码、SHA、CI、测试、上游或设备证据不足，无法可靠判断。不得用 INCONCLUSIVE 冒充 PASS，也不得为了推进而降低证据标准。

## 9. Carry-forward 生命周期

每项 P2 或其他需后续处理的事项必须记录：
- 唯一 ID；
- 来源审核报告和原始 SHA；
- 原始发现及影响；
- 责任阶段或解除条件；
- 当前状态：Open / Resolved / Deferred / Rejected；
- 修复 commit、测试与复核证据（解决时填写）。

不能只写“以后处理”。跨越原定责任阶段仍未解决时，重新评估风险和处理决定。Deferred 必须说明理由和下一次复审条件；Rejected 必须保留维护者决定及原因，不能静默删除。

## 10. 审核报告与文档更新

报告使用 docs/REVIEW_REPORT_TEMPLATE.md，归档到 docs/reviews/YYYY-MM-DD-<milestone>.md。历史报告不可通过覆盖或改写旧 SHA 结论来“更新”；修复后追加 Re-review 记录或创建关联报告。

报告应说明：
- 日期、仓库、分支、base/target SHA 和 commit range；
- 纳入与排除范围；
- 项目背景、当前阶段和历史遗留项；
- 所有关键结论的证据类型；
- 实际 CI 链接及其 head SHA；
- Findings、严重程度、信心程度和复现路径；
- 兼容、性能、老设备、安全、跨平台和测试质量判断；
- Carry-forward 状态；
- 结论及允许/阻止的下一步。

只有在 Developer 未同时修改相同文件且状态已协调时，才同步 HANDOFF/ROADMAP。并行开发期间，先提交审核分支/PR，避免覆盖开发者更新的状态。

## 11. Re-review

若发现 P0/P1：
1. Developer 在新 commit 修复；
2. CI 必须覆盖新的目标 SHA；
3. Reviewer 固定新 SHA；
4. 只需针对修复影响的代码路径和必要回归面复核，不必重做无关全仓审核；
5. 报告记录修复 SHA、验证证据、结论和剩余事项。

旧报告的 PASS 不会自动延伸到新 commit；新报告的 PASS 也只对写明的范围有效。

## 12. 不要把审核变成开发瓶颈

- 里程碑完整审核和高风险专项审核并行使用，不为每个小 commit 反复全仓审计。
- 阶段内允许 Developer 完成连续的可测试切片，再集中审核。
- 检查表按风险和阶段选用，不要求无关模块全部勾选。
- Reviewer 的职责是发现和证明问题，不是通过无限提出建议制造开发工作。
- P2/Note 必须具体、有限、有责任阶段；不得无限扩大返工。
- 用户未授权时，不把审核扩展为实现、重构、版本发布或跨仓库修改。

## 13. 相关文件

- 项目背景：docs/PROJECT_CONTEXT.md
- Reviewer 接手入口：docs/REVIEW_START_HERE.md
- 审核检查清单：docs/REVIEW_CHECKLISTS.md
- 审核报告模板：docs/REVIEW_REPORT_TEMPLATE.md
- 可复制的审核提示词：docs/INDEPENDENT_REVIEW_PROMPT.md
- 当前状态：docs/HANDOFF.md
- 阶段范围：docs/ROADMAP.md
