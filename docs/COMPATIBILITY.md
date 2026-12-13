# 协议兼容与外部修复吸收流程

**核心原则：** 借鉴修复结果和可验证的行为，不复制别人的项目架构。Beixiaoguo Core 必须有自己的协议边界、数据模型、测试和发布节奏。

## 1. 为什么要建立这套机制

在尚未完成独立、系统的协议算法研究前，项目会继续观察外部公开实现与修复，尤其是维护者提到的 `lvguo-core`。这是一种长期的兼容情报来源，不是临时一次性工作。

外部项目可能比我们更早发现接口变化，但不能假设它的实现方式适合本项目，更不能直接把它的内部架构变成本项目架构。

## 2. 参考优先级

1. 自己可复现的真实设备现象与脱敏请求/响应证据。
2. 自己的历史稳定基线、测试夹具和已验证行为。
3. 外部项目公开的 Issue、PR、commit、Release、修复说明和代码差异。
4. 论坛讨论或未经验证的推测。

外部项目的“修复已发布”是一个线索，不是根因证据。必须记录它修复了什么现象、在哪个版本/commit、是否有真实测试支持。

## 3. 每次参考修复的工作流

### A. 发现
- 记录外部仓库准确 URL、分支、commit SHA/tag、检查日期。
- 定位其 Issue/PR/commit 和改动文件。
- 比较发布/提交时间与问题实际发生时间，避免把旧修复误当最新方案。
- 标记修复涉及的层：请求参数、签名、设备、服务端响应、解析、DRM、codec、播放器或 UI。

### B. 复现
- 在本项目已有基线或本地 fixture 上确认问题是否存在。
- 如需抓包，脱敏设备 ID、Cookie、token、签名、密钥和个人信息。
- 分别标记：Observed（观察事实）、Hypothesis（根因假设）、Verified（测试/实机验证）。
- 若问题无法复现，不要为了“跟上游一致”而盲目改代码。

### C. 解释与设计
- 写清外部修复为什么可能有效，以及适用协议版本/设备/响应类型。
- 判断这是协议行为变化、服务端灰度、设备差异，还是外部项目自身 workaround。
- 找到本项目最小的职责边界，通常在 protocol adapter、parser、signing profile、playback route policy 或 device capability。
- 先考虑添加版本/能力 profile 或解析兼容分支，不要把分支散落在所有业务代码中。

### D. 实现
- 用本项目自己的模型和接口重写所需行为。
- 不直接采用外部目录结构、抽象系统、命名或依赖。
- 限定改动范围；不顺便做无关架构大改。
- 若确有必要直接移植代码，先审查源许可证与归属义务，在 PR/commit 中留下来源和 NOTICE；不清楚时不得移植。

### E. 验证
- 添加最小 fixture 或 fake transport 测试。
- 添加回归用例，证明旧正常场景仍然工作。
- 覆盖错误/空值/限流/鉴权/取消/多设备或不同编码等相关边界。
- 在适用时进行真实设备复测，并记录设备、OS、应用/Core 版本。
- 更新兼容修复索引和 HANDOFF。

### F. 交付
每项修复交付必须说明：
- 来源和精确版本；
- 本项目观察到的故障；
- 根因结论及证据强度；
- 本项目采用的独立实现；
- 新增测试和 fixture；
- CI 实际结果；
- 真实设备结果；
- 剩余限制和回滚方式。

## 4. 外部修复分类

| 类别 | 典型内容 | 本项目优先归属 |
|---|---|---|
| 请求契约 | URL、Query、Header、Body、请求顺序 | protocol adapter |
| 签名/加密 | 签名头、参数规范化、时间戳、加密材料 | signing |
| 设备状态 | 注册、激活、设备拒绝、设备轮换 | device |
| 响应变化 | JSON 字段、类型、嵌套、空值 | parser |
| 播放路线 | V5/Legacy 切换、fallback、错误分类 | playback |
| 媒体兼容 | codec、容器、流选择、DRM | playback / drm |
| 应用行为 | 播放器状态、UI、厂商系统限制 | 消费端应用，不强塞进 Core |

## 5. 长期兼容策略

- 用少量显式 profile 描述确实存在的协议差异；不要用单一“上游版本号”假设所有接口同时变化。
- 解析器尽量向前兼容未知字段，但必须严格校验安全关键字段。
- 请求构造与解析分离，便于只替换一侧。
- 保留最近的已知可用协议路径和 fixture，以便快速回滚。
- 每次协议变化记录兼容矩阵：协议路线 × 响应类型 × 设备/能力 × 是否验证。
- 外部依赖不能运行时下载或调用；Core 必须独立构建运行。
- 不把未验证的签名、密钥或私有数据写入测试文件。

## 6. 修复记录索引

新记录放在 `docs/compatibility/`，文件名建议 `YYYY-MM-DD-short-topic.md`。所有记录从 [TEMPLATE.md](compatibility/TEMPLATE.md) 复制。

| 日期 | 主题 | 外部来源/版本 | 本项目状态 |
|---|---|---|---|
| 2026-12-03 | M3 播放路线 / fallback / DRM 安全边界研究 | openhongguo v1.0.3 + Amor5207/lvguo-core commits `59c02cc`, `1b02b38`, `98e13a6` | 自主 Core fixture slice；真实 adapter/DRM/设备未验证；未复制外部代码 |
| 2026-12-04 | 通用目录/详情 sign_v3 完整签名头族 | lvguo-core `core-v1.1.10` / commit `870e8f7bd479dec711bc9fe689fc00b3e03398af` | 本地实现与双版本 Go CI 通过；真实上游/设备未验证；未复制 GPL 代码；见 [报告](compatibility/2026-12-04-sign-v3-true-headers.md) |
| 2026-12-04 | lvguo Dynamic 播放路线与 OpenHongguo 跨仓迁移 | lvguo-core main `faa878c3c781b830c0781114751e5bb0f8dbbcdc`；OpenHongguo Dynamic commits `b978dad`–`baf1f95` | OpenHongguo 独立 Dynamic 请求/解析/route-order fake-server tests 已通过 Go/Node CI [#47266548019](https://github.com/xiaobei206/openhongguo/actions/runs/47266548019)；Core 迁移尚未实现；见 [Core 迁移说明](compatibility/2026-12-04-lvguo-dynamic-playback.md) 和 [OpenHongguo 吸收记录](https://github.com/xiaobei206/openhongguo/blob/main/docs/lvguo-core-absorption-2026-12-04.md) |
| 2026-12-05 | OpenHongguo v1.0.7 parity migration | Release `v1.0.7`, source SHA `d4080728a1ee077ac776314e3a33b9d9b39b1146`; v1.0.3…v1.0.7 compare: 199 commits / 55 files | Current target updated; gaps and acceptance in [migration matrix](compatibility/2026-12-05-openhongguo-v1.0.7-migration.md) |
| 2026-12-04 | OpenHongguo 当前 lvguo 吸收状态与未来观察清单（Dynamic / MiniReel / Passport / route policy） | lvguo-core `faa878c3c781b830c0781114751e5bb0f8dbbcdc`；OpenHongguo main `d4080728a1ee077ac776314e3a33b9d9b39b1146` | Dynamic 已吸收；MiniReel/Passport 的真实服务证据仍需复核；Core 持续推进可由源码契约和本地 fixtures 证明的独立实现，线上验收单独保留；见 [吸收状态档案](compatibility/2026-12-04-openhongguo-lvguo-absorption-status.md) |
| 2026-12-04 | lvguo no-scene Multi V5 请求体与 Core 同 endpoint fallback | lvguo-core main `faa878c3c781b830c0781114751e5bb0f8dbbcdc`；Core code SHA `478ddc072b0882325fd4a1af3c17de158e984c00` | Core 私有 route/build/route policy 已实现，确定性测试及 Go 1.26/1.27 + Android/iOS bindings/artifact CI 通过；真实 upstream/授权 wire 尚未验证；未复制 GPL-3.0 代码；见 [Legacy Multi contract audit](compatibility/2026-12-04-legacy-multi-contract-audit.md) |
| 2026-12-13 | Spade 跨语言算术顺序与 Base64 兼容性 | OpenHongguo `main` source SHA `a2f0299e02a2a7a83d2a70de2ba3cff377d3c9a9`, `internal/drm/spade.go` / `spade_test.go` | Go CI [#49092838305](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/49092838305) 双 Go 版本通过；Mobile CI [#49092838320](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/49092838320) 的 Android AAR、iOS XCFramework 与配对产物复核均通过；Go 变更是同源移植风险加固，真实流播放/实机仍未验证；见 [记录](compatibility/2026-12-13-spade-cross-language-parity.md) |

## 7. OpenHongguo 与 Core 的跨仓库协议档案

OpenHongguo 是只读稳定参考仓库，不是 Core 的运行时依赖，也不允许 Core 开发任务顺手修改它。Core 进行 M3 播放路线、签名或响应解析工作时，必须先读本目录的专项目标报告，并同步对照 OpenHongguo 的当前吸收档案和实际源码：

- [OpenHongguo lvguo 吸收与 Core 交接档案](https://github.com/xiaobei206/openhongguo/blob/main/docs/lvguo-core-absorption-2026-12-04.md)
- [Dynamic 播放路线迁移说明](compatibility/2026-12-04-lvguo-dynamic-playback.md)
- [OpenHongguo / lvguo 吸收状态与后续观察清单](compatibility/2026-12-04-openhongguo-lvguo-absorption-status.md)

OpenHongguo 保存“已落地的兼容行为与实现证据”；Core 本目录保存“Core 自己的实现决策、测试矩阵与未完成迁移项”。两边互相链接，但不自动同步源码。若 OpenHongguo 或 lvguo-core 后续变化，接手者必须重新核对 main 和精确 commit，不能把本报告当作永久不变的协议事实。

## 8. 主动全域技术盘点（不以单个故障为入口）

维护者要求把 `lvguo-core` 作为持续技术参考源，目标不是只在用户报出某个问题时才找一个补丁，而是主动盘点对本项目有价值的协议和工程能力。每次较大的 M2/M3 开发切片、每次准备新里程碑或发布前，按当前 lvguo main 与最近 Release 系统性检查至少以下领域：

- 设备画像、匿名身份注册/缓存/心跳/轮换及 playback identity；
- V5、sign_v3、Passport 等签名家族和 endpoint-specific header/query/body；
- 搜索、目录、详情、Person、筛选、榜单、推荐及分页；
- VideoTab、Single、Dynamic、Multi、Legacy 路线与错误分类/fallback；
- 响应解析、动态 DASH/独立音轨、codec 兼容和 URL/缓存生命周期；
- DRM/KeyMaterial 的解包、关联和安全边界；
- 诊断可观测性、资源限制、重试预算、缓存/并发与老设备性能；
- 移动绑定、跨平台 API、构建/Release provenance 与自动化回归。

盘点应形成可追溯清单，每项标记为 **已吸收 / 部分吸收 / 待实现 / 待证据 / 不适用**，并记录 lvguo 精确 commit、文件/调用点、Core/OpenHongguo 对照、改造收益、风险、测试和状态。不要因为当前没有实体设备或线上服务就拒绝可从源码契约与本地 fixture 明确实现的技术；应先落地有界、可回滚的独立实现，CI 通过后把线上与设备验收保留为更高证据级别。反过来，也不得把源码阅读或 CI 结果伪称为真实服务/实机验证。

对 GPL-3.0 源仓库的默认方式仍然是分析可观察协议行为和技术思路，并在 Core 自己的模块边界中独立实现等效行为；不得整仓照搬、直接引入运行时依赖或复制代码。若许可证不允许，技术能力可以独立重写，不要求复制原始源码。

## 9. 重要区分：学习、兼容与复制

- **学习：** 阅读公开差异、理解请求行为、观察修复前后现象。
- **兼容：** 在自己的抽象和数据模型内实现等效行为，并用测试证明。
- **复制：** 搬运代码或结构。只有许可证允许、来源保留且维护者明确决定时才考虑。

本项目默认做前两项，不默认做第三项。
