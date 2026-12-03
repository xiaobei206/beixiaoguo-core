# 独立开发审核与跨对话接力流程

本文件用于长期项目，不依赖某个 GPT、某条聊天或模型上下文。仓库文档是唯一权威状态。

## 1. 角色分离
- **Developer（开发者）：** 实现功能、运行测试、修复 CI、更新 HANDOFF。
- **Reviewer（审核者）：** 独立核查具体 commit/commit range、源码、测试和 CI；不默认替开发者完成实现。
- **Maintainer（维护者）：** 用户本人，决定优先级、范围和最终是否进入下一阶段。
尽量让 Developer 与 Reviewer 来自不同对话。审核者不应对自己刚刚编写的同一批改动直接给出“独立审核通过”。

## 2. 何时审核
不需要每个小 commit 都启动一次完整审核，采用里程碑和风险双轨。

### 里程碑完整审核
- M1 / M1.1：基础架构、网络、错误、工具链和工程规则。
- M2：设备、持久化、签名、Transport、目录 API。
- M3：播放状态机、fallback、DRM、密钥与媒体选择。
- M4：gomobile、AAR、XCFramework、跨平台 API。
- M5：Android 应用集成、老设备和完整播放闭环。
- M6：公开 Release、许可证、包体和供应链。

### 高风险专项审核
签名/加密、密钥、设备身份、认证、重定向、代理、TLS、Header/Body、重试/并发预算、DRM 合并、KeyMaterial 生命周期、跨平台 API、并发安全、大范围协议重构、新依赖或许可证变化，需在里程碑结束前单独审核。普通注释、格式整理和低风险文档编辑不必启动完整审核。

## 3. 每次审核的标准流程
1. 读取 `AGENTS.md`、`README.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md`、本文件和最近一份相关审核报告。
2. 核查 GitHub 当前 default branch、HEAD SHA、commit range、文件树、PR diff 和 Actions 实际 run；不能只看 HANDOFF 声称通过。
3. 明确审核边界：哪些 commit、哪些包、哪些功能不在范围。
4. 从正确性、安全性、兼容性、资源和 API 契约找问题，再评估代码风格；不以个人偏好代替缺陷。
5. 每个发现给出文件/函数、复现场景、影响、严重级别、建议和是否阻塞。
6. 检查开发文档是否与实际代码、CI 和未完成事项一致。
7. 将结果写入 `docs/reviews/YYYY-MM-DD-<milestone>.md`。
8. 更新 HANDOFF 和 ROADMAP 的审核状态及下一项任务。
9. 如有阻塞问题，让 Developer 修复并提交新 SHA；Reviewer 只针对新 SHA 复核受影响部分，记录 resolution。

## 4. 严重级别

| 级别 | 含义 | 处理 |
|---|---|---|
| **Blocker / P0** | 数据泄漏、严重安全问题、核心设计无法继续、会破坏稳定数据 | 不得进入下一阶段/发布 |
| **P1** | 高概率功能错误、协议/数据完整性风险、关键测试缺失 | 修复并复审后再继续相关开发 |
| **P2** | 契约不清、边界覆盖不足、可维护性或非立即风险 | 可带条件进入后续阶段，必须写入 carry-forward |
| **Note** | 优化建议、非阻塞观察 | 按收益安排，不强制改动 |

审核结论只能是：
- **PASS**：没有阻塞发现，允许进入下一阶段。
- **PASS WITH CARRY-FORWARD**：没有当前阶段阻塞项，但有明确写入下一阶段的必须事项。
- **CHANGES REQUIRED**：存在 Blocker/P1，修复前不得进入相关阶段。
- **INCONCLUSIVE**：缺少源码、CI、设备或关键证据，不能给通过结论。

## 5. 审核报告最少内容
审核日期；仓库、分支、审查 HEAD 与 commit range；具体范围与不覆盖内容；代码、测试、CI 的实际证据链接；Findings（级别、文件/函数、表现、影响、建议）；性能/老设备评估；兼容与稳定基线影响；未完成事项；结论及是否允许下一阶段；修复后的 Re-review 记录。

## 6. 跨对话交接
下一位 Reviewer 不需要读取旧聊天全文。用户只需给出仓库链接和“进行下一阶段独立审核”，Reviewer 应按以下顺序恢复：
1. AGENTS.md；
2. docs/HANDOFF.md；
3. docs/ROADMAP.md；
4. docs/REVIEW_PROCESS.md；
5. HANDOFF 指向的最近一份 review；
6. GitHub 当前 HEAD、实际差异和 CI。

Developer 每个实质里程碑完成后必须更新 HANDOFF。Reviewer 追加不可覆盖的审查记录。后续修复不应改写旧的结论，而应增加 Re-review 日期、SHA 和结果。

## 7. 不要把审核变成开发瓶颈
- 先定里程碑验收点，阶段内允许开发 GPT 连续完成一个完整可测试切片。
- 不要对每个小 commit 反复进行全仓审核。
- 高风险改动可以提前专项审核，普通改动集中到阶段末。
- Reviewer 可以在新对话重新启动；每次只需读取档案与最新差异。
- 只有 Blocker/P1 阻止进入下一阶段；P2/Note 必须有明确接收人和截止里程碑，不能无限扩大返工。
- 审核报告不是对未来代码的永久背书。每个结论只适用于报告写明的 commit 和范围。
