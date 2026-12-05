# AGENTS — Beixiaoguo Core 工程规则

本文件是所有人工贡献者、ChatGPT/GPT、代码代理和自动化工具的强制规则。开始任何工作前必须阅读本文件、README、docs/PROJECT_CHARTER.md 和 docs/HANDOFF.md；执行独立审核时还必须阅读 docs/REVIEW_PROCESS.md 与 docs/INDEPENDENT_REVIEW_PROMPT.md；涉及架构、协议或性能时，还必须阅读对应专题文档。

## 1. 项目身份与安全边界

- 当前仓库唯一目标是 `xiaobei206/beixiaoguo-core`，Go Module 规划路径为 `github.com/xiaobei206/beixiaoguo-core`。
- Android 消费端是独立仓库 `xiaobei206/beixiaoguo-android`。Core 不依赖 Android UI、Activity、Context、播放器实例或应用私有类。
- 稳定参考项目 `xiaobei206/openhongguo` 不得被本项目修改、重命名、强制同步或作为本项目运行时依赖。
- 本项目不是 `lvguo-core` 的 fork。可以研究其公开修复和可观察行为，但必须形成自己的设计、实现与测试。
- 用户已确认旧 SDK v1.0.3 的 Android、iOS 实机播放成功。此事实优先于未经验证的推断。

## 2. 开工前流程

1. 阅读 README、HANDOFF、ROADMAP，以及任务对应的架构/兼容/性能/测试文档。
2. 通过 GitHub 检查目标仓库当前分支、最新提交、未完成工作和 CI 状态；不能依赖旧对话里的 SHA 或状态。
3. 明确本次变更的边界、验收条件和回归风险。任务较大时先更新相关档案，再动代码。
4. 只做用户授权范围内的仓库操作。不要把修改扩散到稳定仓库或另一个产品仓库。
5. 对外部资料、上游修复和协议猜测标注来源、日期与证据强度。


### 2.1 当前状态文档一致性（强制）

- docs/HANDOFF.md 顶部当前摘要是唯一权威状态；README、ROADMAP、M6 只保留精简且一致的镜像，不得各自写出相互冲突的当前 SHA。
- 必须分别记录 main HEAD、最后源码/测试 SHA、Actions 实际覆盖的 SHA，以及最近一次完整 Android+iOS 产物复验成功的 SHA。文档-only commit 不等于新的代码/测试验证；源码、测试、生成物、workflow 或依赖变更则必须重新核对 CI。
- 必须查询精确 SHA 的 Go CI、Mobile CI 和全部必需 jobs。只有所有适用的必需 job 均 completed/success 才能写“通过”；queued/in_progress 是待完成，cancelled/failure/timed_out/必需 job skipped 是未闭环。单端构建成功不能写成双平台成功。
- 更新时保留失败记录和历史 checkpoint，但要明确标成历史；不得把旧 SHA 的 CI、AAR、XCFramework 或 verifier 结果搬到新 SHA 名下。
- 每轮状态改动须同步 HANDOFF、ROADMAP、README、M6 release readiness。写入顺序为先修正 README/ROADMAP/M6，最后更新 HANDOFF 顶部权威摘要；HANDOFF 之后只能回读，不再改写其他状态文档。若回读发现问题，必须修补并再次刷新 HANDOFF，再完整回读核验。若主线前进或证据变化，重新审计，不可依赖旧快照。
- 详细执行流程以 docs/GPT_HANDOFF_PROMPT.md 的“当前状态文档同步规矩”为准。

## 3. 架构规则

- 默认采用**轻量模块化单体**：一个 Go Core、清晰包边界、直接调用、少量必要接口。
- 不引入微服务、消息总线、复杂 DI 容器、运行时插件市场、反射式框架、数据库或本地代理，除非有明确需求、测量数据和 ADR 证明其收益。
- 不为抽象而抽象。接口优先放在需要替换、隔离外部依赖或做测试注入的边界。
- 依赖方向必须单向：公开 API/用例可调用领域与端口；协议适配器、Transport、存储实现不得反向依赖应用层。
- Core 只负责目录数据、协议、设备、请求、播放资源解析、DRM 数据和诊断；UI、播放器解码和交互属于应用层。
- 公共 API 变更需同时考虑 Go、Android 和 iOS 的语义一致性；不能只为单个平台临时暴露不一致字段。
- 不因重构改变已经验证的请求路径、Header、Body、签名、设备参数、错误处理或播放路线顺序，除非有可复现证据、回归测试和明确记录。

## 4. 老设备性能规则

- 以低资源 Android 设备为一等目标，不以开发机、旗舰机或 CI 的速度代替实机结论。
- 所有缓存必须有容量/TTL/清理策略；所有并发、重试、fallback 和排队必须有上限、超时或总预算。
- 默认按需工作，不做无意义轮询、后台预热、持续扫描或常驻线程。
- 不把视频文件或媒体分片读入 SDK 内存；Core 处理必要的协议元数据和播放描述。
- 优先标准库和少量成熟依赖；添加依赖前记录体积、内存、初始化、维护及许可证成本。
- 不设未经测量的性能指标为“已达标”。先建立基线，再设预算；每次性能敏感变更记录设备、系统、构建、测量方法与结果。
- 禁止无界 goroutine、无界 map/cache、无限重试、无条件多路线并发请求和隐式大对象复制。

## 5. 协议与 lvguo-core 参考规则

- 将外部项目当作**修复情报和行为参考**，不是架构模板、运行依赖或自动同步源。
- 每个参考修复必须记录仓库 URL、commit/tag/版本、日期、Issue/PR 或代码位置、故障表现、证据、推断与验证结果，模板见 `docs/compatibility/TEMPLATE.md`。
- 分清事实、推断和待验证假设。不能因为外部项目“修好了”就声称知道其根因。
- 先建立可复现用例和最小 fixture，再在本项目的协议/兼容适配边界实现；避免把特定上游分支逻辑散落到 Client、UI 或模型中。
- 不盲目复制外部代码。若确实要移植代码，先检查源项目许可证、版权声明、依赖许可证和兼容性，并保留所需 NOTICE；许可证不清楚时只实现独立的等效行为。
- 外部修复不应自动升级整个架构或依赖。每次只吸收能解释问题、能测试、能回滚的最小变更。
- 任何线上抓包、日志或 fixture 都必须去除设备标识、账号标识、Cookie、token、密钥、签名敏感值和个人数据。

## 6. 测试与质量门禁

- 协议单元测试使用本地 fixture/假 Transport；常规 CI 不依赖真实第三方服务。
- 修改签名、请求参数、解析、播放路线、密钥和缓存时，必须新增或更新回归测试。
- 每条播放路线都要覆盖成功、空响应、解析失败、终止错误、可降级错误、超时/取消等相关场景。
- DRM 测试必须验证流与 KeyMaterial 的一致性，绝不只验证“能解析出一个 URL”。
- 生成代码、绑定类型或 API schema 改动后，必须运行生成器并检查仓库无漂移。
- 不得声称 CI 通过，除非查询到对应提交的实际 GitHub Actions 结果；构建配置存在不等于构建已成功。
- 真实设备验收与单元/模拟器测试分开记录。模拟器通过不等于老设备实机通过。

## 7. Git、提交和交付

- 默认在 `main` 上做小而可验证的连续提交，符合项目维护者的直接交付偏好；存在并行开发、风险较高或需要审查时使用短期分支/PR。
- 不建立长期复杂分支体系，不在没有明确理由时引入 develop/release/hotfix 多层分支。
- 提交信息使用简洁英文 Conventional Commits，例如 `feat:`、`fix:`、`test:`、`docs:`、`refactor:`。
- 不覆盖、重写或删除用户已有提交，不强推，不擅自修改仓库设置、Secrets、Release 或另一个仓库。
- 交付必须包含：改动摘要、具体 commit、测试命令与结果、未完成项、风险和下一步。
- 重要架构决策写入 `docs/DECISIONS.md`；路线变化同步 `docs/ROADMAP.md`；每次会话结束更新 `docs/HANDOFF.md`。

## 8. 版本、发布与许可证

- 未达到对应里程碑验收门槛前，不发布正式 SDK 版本，不使用“stable/production-ready”表述。
- Go Module、AAR、XCFramework 的版本应可追溯到同一 Core commit；应用端锁定明确版本，不依赖浮动的 latest。
- 新仓库的 LICENSE 当前待维护者确认。确认前不要批量复制外部项目源码，也不要发布声称有明确开源授权的版本。
- 每个新增依赖先检查许可证；外部代码移植必须另外记录来源与归属。

## 9. 对话交接要求

- 不要求下一次 GPT 依赖本次聊天记忆；仓库档案才是事实来源。
- 下一次会话先读 HANDOFF 和本文件，再核查 GitHub 最新状态。
- 不重复向用户询问档案中已有答案。若缺少非关键细节，先采用文档里的保守默认值并标为待确认。
- 不能声称后台继续工作；所有修改、测试和交付必须在当前执行中完成。


## 10. 独立审核与审核接力

- 开发 GPT 与审核 GPT 尽量分开；开发者不为自己的同一批变更签署独立通过结论。
- 审核不是每个小 commit 都要执行。按 M1/M2/M3/M4/M5/M6 里程碑进行完整审核；涉及签名、密钥、重定向、设备身份、DRM、存储或大范围架构变更时，额外进行专项审核。
- 每次审核必须针对明确的 commit SHA 或 commit range，不以聊天里“我已经看过”作为审核证据。
- 审核者必须读取本规则、HANDOFF、ROADMAP、最近一份 review report，并自行核查 GitHub 最新 HEAD、差异、实际 CI 与关键测试。
- 审核报告保存在 `docs/reviews/YYYY-MM-DD-<milestone>.md`，记录审查范围、证据、CI run、发现项严重级别、结论和下一步。
- 开发者按报告处理发现项，不应自行修改/删除审核历史；修复后更新 HANDOFF 并请求对新 SHA 进行 targeted re-review。
- 审核者复核后在原报告的 Re-review 区域追加结果，或新建关联报告；不能把旧 SHA 的通过结论自动套用到新代码。
- 每次新会话只需从仓库恢复上下文，不要求沿用某个 GPT 对话或模型实例。审核流程详见 `docs/REVIEW_PROCESS.md`。


- 项目背景、历史基线、维护者意图和冲突决策优先级统一以 `docs/PROJECT_CHARTER.md` 为准，当前阶段状态以 `docs/HANDOFF.md` / `docs/ROADMAP.md` 和实际 GitHub 状态为准。
- 审核流程、专项检查表、证据等级、Finding 门槛和报告模板统一维护在 `docs/REVIEW_PROCESS.md`。不要重复创建一组内容相同的背景/清单/模板文档；独立审核提示词单独保留在 `docs/INDEPENDENT_REVIEW_PROMPT.md`。
