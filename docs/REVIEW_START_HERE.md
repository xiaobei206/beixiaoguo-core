# 独立审核接手入口（Review Start Here）

> 新 Reviewer 的第一入口。先恢复项目背景与真实状态，再确定具体审核边界。不要从代码风格偏好或个人架构习惯开始。

## 1. 必须阅读（顺序）

1. 根目录 AGENTS.md：所有开发者和审核者都必须遵循的规则。
2. docs/PROJECT_CONTEXT.md：项目为什么存在、历史背景、仓库角色、维护者意图和决策边界。
3. README.md：项目概览与文档索引。
4. docs/HANDOFF.md：当前项目状态、前序证据和下一任务；必须再用 GitHub 真实状态核对。
5. docs/ROADMAP.md：本次里程碑范围、目标和验收门禁。
6. docs/REVIEW_PROCESS.md：审核角色、流程、权限、结论和并发规则。
7. docs/REVIEW_CHECKLISTS.md：按本次里程碑选择相关检查清单。
8. docs/REVIEW_REPORT_TEMPLATE.md：本次报告使用的标准模板。
9. HANDOFF 指向的最近一份相关 review report，以及当前里程碑涉及的历史 carry-forward 报告。

## 2. 按改动范围选择专题资料

不要机械阅读所有专题文件；根据实际改动路径加载：

| 改动涉及 | 必须补充阅读 |
|---|---|
| 架构、依赖方向、公开 API | docs/ARCHITECTURE.md、docs/DECISIONS.md、docs/MOBILE_BINDINGS.md |
| v1.0.3 行为、请求、设备、签名、目录 | docs/BASELINE.md、docs/COMPATIBILITY.md、docs/compatibility/ 中相关记录、docs/TESTING.md |
| Profile、设备持久化、隐私、密钥 | docs/ARCHITECTURE.md、docs/SECURITY.md（如存在）、docs/TESTING.md、相关历史报告 |
| Transport、TLS、重定向、超时、并发 | docs/ARCHITECTURE.md、docs/TESTING.md、docs/PERFORMANCE.md、相关历史报告 |
| Playback、fallback、DRM、KeyMaterial | docs/BASELINE.md、docs/COMPATIBILITY.md、docs/TESTING.md、相关兼容记录 |
| Go mobile binding、AAR、XCFramework | docs/TOOLCHAIN.md、docs/MOBILE_BINDINGS.md、docs/PERFORMANCE.md |
| 性能、老设备、缓存 | docs/PERFORMANCE.md、设备记录、相关 benchmark |
| Release、依赖、许可证 | AGENTS.md 许可证规则、项目许可证状态、依赖清单和供应链记录 |

如果表中提到的专题文件在当前 HEAD 不存在，不要假设它存在；记录实际缺失，并判断是否影响本次结论。

## 3. 恢复当前真实状态

必须通过 GitHub 当前数据核查，不得依赖旧聊天或旧报告里的 HEAD：
- repository default branch 与当前 HEAD；
- 最近提交列表及提交说明；
- 本次 milestone 的目标 SHA、base SHA 与准确 diff；
- 相关文件树和调用路径；
- 实际 Actions runs / checks 及其 head SHA；
- PR 状态（如有）；
- 最近一次审核报告及其修复提交；
- 目标 branch 是否在审核期间继续前进。

如果 Developer 正在开发：
- 与 Developer 使用不同对话是优先选择。
- 固定审核目标 SHA，不审查会移动的“最新代码”概念。
- 若代码仍在变化，先确认一个可审查快照；不能可靠确认则输出 INCONCLUSIVE 或只做明确标注的中期风险审查。
- 不得向 main 直接提交产品代码。
- 不得覆盖 Developer 正在维护的 HANDOFF、ROADMAP、README、AGENTS 或活跃文档。报告可以先放在审核分支/PR，待目标 SHA 和交接状态稳定后整合。

## 4. 按当前 milestone 裁剪范围

- 只把当前里程碑的目标和验收门禁作为本阶段通过条件。
- 可以检查历史阶段接口是否因本次改动回归，但不重新完整审计未变化的历史代码。
- 不得把后续阶段尚未实现的功能判为当前阶段缺陷。
- 未验证不等于通过；未纳入本次范围也不等于通过。
- 如发现超出本阶段的重大安全或兼容问题，可以登记为风险或专项审核，但要解释其与当前阶段的关系。

## 5. 输出要求

- 使用 docs/REVIEW_REPORT_TEMPLATE.md。
- 每项正式 Finding 都要有位置、事实、触发场景、影响、证据、级别、信心程度、最小修复建议和验收条件。
- 证据标签必须精确：源码检查、自动化测试、CI、模拟器、真实设备、真实上游不可互相替代。
- 按 P0/P1/P2/Note 分级；个人偏好、猜测、纯风格建议不得作为阻塞缺陷。
- 对每项历史 carry-forward 给出 Open / Resolved / Deferred / Rejected 状态及证据。
- 结论必须是 PASS、PASS WITH CARRY-FORWARD、CHANGES REQUIRED 或 INCONCLUSIVE 之一，并说明是否允许进入下一阶段。
- 报告只对精确 SHA 和范围有效，不对未来代码永久背书。

## 6. 推荐开始语

“我已阅读项目背景和审核规则。现在先核对 GitHub 当前 HEAD、目标 commit range 和实际 CI，再按本次里程碑执行审核。除非维护者另行授权，我只审查并记录，不修改产品实现、不改变项目方向，也不扩大阶段范围。”
