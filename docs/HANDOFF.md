# 会话交接档案（Handoff）

> 新对话开始时先读本文件与根目录 `AGENTS.md`。本文件是当前进度快照；如与 GitHub 实际状态冲突，以最新仓库状态为准，并在核实后更新本文件。

## 1. 项目身份

- 项目：Beixiaoguo Core
- 仓库：https://github.com/xiaobei206/beixiaoguo-core
- Android 消费端：https://github.com/xiaobei206/beixiaoguo-android
- 稳定参考 SDK：https://github.com/xiaobei206/openhongguo
- 规划 Go Module：`github.com/xiaobei206/beixiaoguo-core`
- 主分支：`main`
- 项目定位：轻量跨平台媒体协议与播放核心；第一消费端为新 Android 应用。

## 2. 本次初始化确认的事实

- `beixiaoguo-core` 已创建，初始化前为空仓库；`beixiaoguo-android` 也已创建且初始化前为空仓库。
- 旧 `openhongguo` 的 v1.0.3 已于 2026-12-03 发布。
- 初始化检查时旧仓库 main HEAD：`c38e6e063173845b3f65f8f294981a38d41321ba`。
- 维护者明确反馈 v1.0.3 Android 与 iOS 实机播放正常。
- 旧 v1.0.3 release 包含 Android AAR、iOS XCFramework、CLI 和 natives 等资产。
- 本项目应独立开发，不影响旧稳定产品线。
- 维护者要求重点考虑老设备性能，并长期参考 `lvguo-core` 的协议兼容修复；但不能照抄它的架构。

## 3. 本次完成内容

- 建立根 README。
- 建立 AI/人工开发规则 `AGENTS.md`。
- 建立项目章程、架构蓝图、路线规划、兼容修复工作流、性能策略、稳定基线、测试策略和 ADR。
- 建立兼容修复记录模板。
- 建立本交接文档，明确下一阶段任务。
- 当前档案状态是 M0 初始化；文档不是代码实现或构建成功证明。

## 4. 当前技术状态

- Go 源码：尚未建立。
- Go Module：尚未建立。
- CI：尚未建立或执行。
- Android AAR：尚未构建。
- iOS XCFramework：尚未构建。
- 协议 fixture：尚未迁入。
- 真实设备验证：新 Core 尚未开始。
- License：待维护者确认；在确认前不得批量移植外部项目源码或发布带有未确认授权声明的版本。

## 5. 已确定的长期方向

1. 独立新仓库，不修改旧 `openhongguo`。
2. Go 作为 Core 首选实现语言。
3. 轻量模块化单体，明确模块边界，但不引入微服务、重型 DI、消息总线或动态插件系统。
4. 先保护 v1.0.3 的已验证协议行为，再重构内部实现。
5. 播放路线基线：single V5 → multi V5 → video_tab → legacy。
6. DRM 必须保证 stream 与 KeyMaterial 一致，不能不安全合并。
7. 老设备资源有界；先测量，再设明确预算。
8. 对 `lvguo-core` 的修复做证据化研究，在自己的架构内独立实现，逐项增加测试。
9. Android 为第一消费端；iOS 在 Core 架构与绑定设计中保留兼容能力。

## 6. 下一次 GPT 的第一项具体工作

**开始 M1：搭建可测试的 Go Core 骨架，不要重新讨论整个项目方向。**

建议执行顺序：

1. 重新读取本文件、`AGENTS.md`、`README.md`、`docs/ARCHITECTURE.md`、`docs/BASELINE.md` 和 `docs/ROADMAP.md`。
2. 在线核查两个新仓库当前的默认分支、最新 commit、现有文件及 Actions 状态；不要假设初始化 commit SHA 仍是最新。
3. 确认新仓库 LICENSE（候选 Apache-2.0，需维护者明确决定）。
4. 创建 `go.mod`，Module 必须是 `github.com/xiaobei206/beixiaoguo-core`，并确定当时可维护且兼容 gomobile 的 Go 工具链。
5. 实现最小 Client、Options、错误、Transport 和 ProfileStore 边界；先用本地 fake transport/server 做一个端到端样例。
6. 设定最小 Makefile 与 CI：格式、vet、test、race（适用）、生成检查；不要立即迁移全部旧功能。
7. 只迁移一个垂直切片验证架构：建议先选匿名设备/请求基础能力，或一个最小 catalog 查询，具体以测试可控性决定。
8. 收集至少一台维护者可用旧 Android 设备的数据；没有设备数据就标记待测，不得编造性能指标。
9. 完成后更新 ROADMAP、HANDOFF 和实际 CI/commit 证据。

## 7. 不要做的事

- 不要把整个旧 `openhongguo` 目录一次性复制过来并改包名。
- 不要在 M1 就实现全部协议、全部平台绑定或 Android UI。
- 不要为了与 `lvguo-core` 的架构一致而重写本项目架构。
- 不要引入 Rust、数据库、微服务、媒体代理或重型框架，除非后续有可验证的需求并通过 ADR。
- 不要声称 CI 绿、Android/iOS 构建成功或老设备性能良好，除非实际执行并核验。
- 不要修改稳定 `openhongguo` 或稳定开心果仓库。
- 不要重新问用户已经记录在本档案中的项目名称、目标仓库、稳定基线或参考原则。

## 8. 会话结束时必须更新

每个实质开发会话结束前更新：
- 已完成的里程碑/子任务；
- 当前 main HEAD commit；
- 具体文件和行为变化；
- 实际测试命令及真实结果；
- 尚未完成项与已知风险；
- 下一项明确可执行任务；
- 需要用户决定的事项（只列真正阻塞项）。

最后更新日期：2026-12-03（M0 初始化会话）。
