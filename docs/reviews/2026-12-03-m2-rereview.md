# M2 修复后独立复审报告

- 审核日期：2026-12-03
- 仓库 / 分支：`xiaobei206/beixiaoguo-core` / `main`
- base SHA（上一轮审核目标）：`7502017c4b103eb500b24418faaec54cb5ea046c`
- target SHA（本轮固定快照）：`b0bf0305e3fabd8326693fe748d79b022be084ac`
- 上一轮 M2 代码 SHA：`233201d5ea2e19e1fed7187740bca55822997ce5`
- 修复后受 CI 验证的源码与测试 SHA：`17810e6ef0a7acc57790593123e4db8ba5ee5999`
- commit range：`7502017c4b103eb500b24418faaec54cb5ea046c...b0bf0305e3fabd8326693fe748d79b022be084ac`（26 commits）
- 修复代码/测试区间：`7502017c4b103eb500b24418faaec54cb5ea046c...17810e6ef0a7acc57790593123e4db8ba5ee5999`（17 commits）
- 后续区间：`17810e6ef0a7acc57790593123e4db8ba5ee5999...b0bf0305e3fabd8326693fe748d79b022be084ac`（9 commits；差异仅为 Markdown 文档）
- 审核类型：M2 独立定向复审；核验原 Finding、调用路径、测试质量、CI、M1.1 Carry-forward 及当前 M2 阶段门禁
- 总结论：**CHANGES REQUIRED**

## 1. 范围与排除项

### 已审核
- 当前目标快照的 `client.go`、`transport.go`、`device.go`、`catalog.go`、`profile_store.go`、`errors.go`、`signer.go`、`m2_test.go` 与 M2 fixtures；
- `AGENTS.md`、`docs/PROJECT_CHARTER.md`、`README.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md`、`docs/REVIEW_PROCESS.md`、`docs/INDEPENDENT_REVIEW_PROMPT.md`、`docs/M2_PROTOCOL_BOUNDARIES.md`、`docs/ARCHITECTURE.md`、`docs/DECISIONS.md`、`docs/TESTING.md`；
- 上一轮 `docs/reviews/2026-12-03-m2-review.md` 和 M1.1 历史报告；
- 当前 main、历史修复提交、PR 状态、Actions run 与 jobs。

### 未执行 / 不在本轮证据范围
- 本会话未在本地重新运行 Go 测试；依照仓库证据规则，核对了 GitHub Actions 对修复后源码/测试 SHA 的实际 job 和各步骤结果。
- 未对真实红果上游执行注册、激活或目录查询；未取得可核对的真实请求/响应签名向量。
- 未做 Android/iOS 模拟器、真实设备或旧设备性能实测。
- 未执行 gomobile、AAR、XCFramework、应用集成或播放/DRM 测试。

上述项目均为 **Not verified**，不能解释成失败，也不能解释成通过。

## 2. 审核时 GitHub 状态与固定 SHA

- 默认分支为 `main`。本轮开始与写报告前重新查询到的 HEAD 均为 `b0bf0305e3fabd8326693fe748d79b022be084ac`，最新提交时间为 2026-12-03 05:03:41 UTC，提交说明为 `docs(m2): distinguish initial and remediated code SHAs`。
- 对比 `17810e6...b0bf030` 得到 9 个后续提交；文件差异只有 `README.md`、`docs/DECISIONS.md`、`docs/HANDOFF.md`、`docs/M2_PROTOCOL_BOUNDARIES.md`、`docs/ROADMAP.md`、`docs/TESTING.md`，全部为 Markdown 文档。该区间没有改动 Go 源文件、测试文件、Makefile 或 workflow。
- `/.github/workflows/go.yml` 的 push/PR 触发规则忽略 `docs/**`、`**/*.md`、`README.md` 和 `AGENTS.md`。因此没有精确 head SHA `b0bf030` 的新 push CI run；这是文档变更路径规则的结果，不是当前 HEAD 具有精确 SHA 的 CI 记录。
- 最近且实际覆盖修复后源码及测试的正式 CI 是 [Go CI run #38](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47039337557)，head SHA 为 `17810e6ef0a7acc57790593123e4db8ba5ee5999`。当前目标与该 SHA 之间经 GitHub compare 确认仅有上述文档差异，故可以引用 run #38 证明相同源码/测试快照在所列工具链下通过，但**不能声称 run #38 的 head SHA 就是本轮目标 SHA**。
- Run #38 的 Go 1.26.x 和 Go 1.27.x jobs 均为 `success`；两个 job 的 `go mod verify`、格式检查、`go vet`、普通测试、race 测试与构建步骤均实际完成并成功。
- 历史 [Go CI run #22](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47023785952) 的 head SHA 是 `233201d5ea2e19e1fed7187740bca55822997ce5`。它证明的是初审前源码，不作为任何整改项已修复的证据。
- 审核时没有开放中的 PR；PR #2「docs: consolidate review process and archive M2 audit」已合并，属于审核流程/文档整理，并非产品代码修复 PR。[PR #2](https://github.com/xiaobei206/beixiaoguo-core/pull/2)

证据链接：
- [上一轮目标到当前目标的比较](https://github.com/xiaobei206/beixiaoguo-core/compare/7502017c4b103eb500b24418faaec54cb5ea046c...b0bf0305e3fabd8326693fe748d79b022be084ac)
- [整改源码/测试 SHA 到当前目标的比较](https://github.com/xiaobei206/beixiaoguo-core/compare/17810e6ef0a7acc57790593123e4db8ba5ee5999...b0bf0305e3fabd8326693fe748d79b022be084ac)
- [修复后 CI run #38](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47039337557)

## 3. 项目背景、当前阶段与历史 Carry-forward

维护者确认的 `openhongguo v1.0.3` Android/iOS 实机播放成功记录是行为对照基线；它不等于新 Core 已验证。当前 M2 仍是包含设备生命周期、Transport、Signer 边界和 `SearchCatalog` 的 fixture-backed 第一版垂直切片。

当前 `DeviceProtocol` / `CatalogProtocol` 是适配器接口；M2 端到端测试使用 `httptest`、fixture adapter 和合成 JSON。当前证据能支持本地编排、错误分类和资源边界测试，不支持“真实注册/激活/签名/目录线上协议已经打通”。

本轮重新检查源码和测试后，上一轮五项 M2 Finding 的核心代码缺陷均已解决。另发现下文三项新的 P2（其中一项为请求 Body 早退清理、两项为 redirect 契约/回归覆盖缺口）。即使旧五项关闭，M2 完整门禁仍因真实协议、真实设备及 Roadmap 中的其他目录范围未完成而没有满足。

## 4. 证据矩阵

| 声明 | 证据类型 / SHA | 结果 | 支持的结论 | 仍不能证明 |
|---|---|---|---|---|
| 安全重定向方法白名单 | Code-inspected：`transport.go:104+`；测试位于 `m2_test.go` | 默认 Core HTTP 路径只允许同源 GET/HEAD 自动跟随；其他方法统一映射 `CodeRedirectRejected` | 原 P1 指向的黑名单缺口在默认/受 Core 管理的 HTTP 路径已修复 | 自定义高层 Transport 内部隐藏的跳转不能被 Core 观察；其 GoDoc 精确性另有新 Finding |
| 请求 Body 所有权（DoSigned / SearchCatalog） | Code-inspected + Unit-tested：`client.go:175-260`、`catalog.go:76-80`、`m2_test.go:397+` | 原始 signed Body 在成功、Signer 失败、超限路径均有关闭责任；签名快照 reader 明确调用 Close | 原 M2-P2-01 的直接缺陷已修复 | DeviceProtocol 注册/激活请求在发送前早退时仍有独立清理缺口，见新 Finding |
| Response Body 极大限额 | Code-inspected + Unit-tested：`client.go:517+`、`m2_test.go:459+` | 不再无条件计算可能溢出的 `remaining+1`；测试读取 MaxInt64 和 MaxInt64-1 配置 | 原 P2-02 的 panic 路径已修复 | 不代表所有不合理业务配置都已建立硬上限 |
| DeviceDescriptor 构造校验 | Code-inspected + Unit-tested：`NewClient`、`DeviceDescriptor.Validate`、`TestM2DeviceDescriptorIsValidatedDuringClientConstruction` | 配置 DeviceProtocol/CatalogProtocol 时构造阶段立即校验；不合成虚假型号 | 原 P2-03 已修复 | 没有经维护者批准的默认设备策略，也不应自行生成 |
| 请求 Body 上限可配置 | Code-inspected + Unit-tested：`Options.MaxRequestBodyBytes`、`TestM2RequestBodyLimitCanBeRaisedAboveDefault` | 默认 1 MiB、最多可配置 8 MiB；测试用 2 MiB 配置发送超过默认值的 Body；负值/超硬上限被拒绝 | 原 P2-04 已修复，API 与协议边界文档已一致 | 不代表真实上游当前需要或接受大请求体 |
| GitHub Actions | CI-verified：run #38，head `17810e6` | Go 1.26.x / 1.27.x 的所有步骤成功 | 与当前目标具有相同源码/测试文件的快照通过所列 CI 检查 | 不能把 run head SHA 写成 `b0bf030`；不能证明真实上游、移动绑定或设备 |
| fixture 端到端注册/激活/搜索 | Unit-tested / fixture-verified：合成测试服务器与 `testdata/m2/` | 本地顺序与分页检查有测试 | 本地调用编排和给定 fixture 的行为 | 真实协议签名、加密 envelope、服务端 schema、真实服务可用性 |
| 真实上游交互 | Not verified | 没有真实请求/响应及脱敏协议证据 | 无 | 不能宣称真实红果注册/激活/搜索通过 |
| 模拟器 / 实机 / 旧设备性能 | Not verified | 本轮没有 Android/iOS 模拟器、物理设备或旧设备测量记录 | 无 | 不能宣称跨平台、物理设备或老设备性能通过 |

## 5. 原 Finding 与 M1.1 Carry-forward 状态

### 5.1 上一轮五项 M2 Finding

| 原 Finding | 状态 | 复审证据与说明 |
|---|---|---|
| `M2-P1-01` — 未签名 Do 的不完整重定向黑名单 | **Resolved**（核心实现） | `transport.go:104+` 采用 GET/HEAD 白名单，其他方法被拒绝；`TestM2CustomMethodsNeverFollowRedirects` 覆盖 OPTIONS、TRACE、PROPFIND、LOCK、PURGE、未知自定义方法及 POST/PUT/PATCH/DELETE × 301/302/303/307/308，并断言目标端未收到第二跳、错误码为 `CodeRedirectRejected`。自定义高层 Transport 的策略合同另见新 Finding。 |
| `M2-P2-01` — DoSigned 原始请求 Body 未关闭 | **Resolved**（原问题范围） | `DoSigned` 在入口明确取得原始 Body 所有权并 defer 关闭；`signRequest` 对 `GetBody` 返回的签名快照 reader 显式 Close；`SearchCatalog` 对 adapter 构造的原始请求 Body 设有全返回路径清理。计数测试覆盖 DoSigned 成功、Signer 失败及超限路径，原始 Body Close 次数必须等于 1。另发现设备注册/激活不同路径的早退清理缺口，见 `M2-RR-P2-01`。 |
| `M2-P2-02` — Response Body 上限的整数溢出 | **Resolved** | `boundedResponseBody.Read` 仅在 `remaining < len(p)` 时裁切，避免对极大 remaining 计算溢出的 `remaining+1`；MaxInt64 与 MaxInt64-1 的读取测试通过断言无 panic、正文完整。 |
| `M2-P2-03` — DeviceDescriptor 延迟校验 | **Resolved** | `NewClient` 在配置 DeviceProtocol 或 CatalogProtocol 时调用 `DeviceDescriptor.Validate`；零值设备在构造阶段返回 `CodeInvalidArgument`，有效设备正常构造。 |
| `M2-P2-04` — 1 MiB 请求体上限不可配置但文档称可配置 | **Resolved** | Options 公开 `MaxRequestBodyBytes`；零值为默认 1 MiB，正值最大 8 MiB，负值或超过上限在 NewClient 阶段失败。测试证明 2 MiB 配置实际接受超过 1 MiB 默认限制的请求体；GoDoc 与 `M2_PROTOCOL_BOUNDARIES.md` 一致。 |

### 5.2 M1.1 历史 Carry-forward

| 历史事项 | 状态 | 当前核查 |
|---|---|---|
| M1.1-P2-1：自定义 Transport 的重定向责任写进 GoDoc | **Resolved（原要求）；有新的精确性缺口** | `Transport` 与 `Options.Transport` 已明确自定义高层 Transport 的跳转不会由 Core 自动防护，并建议使用 RoundTripper；但当前 GoDoc 对“仅 GET/HEAD 可同源跳转、所有其他方法均拒绝”表达不完整，新增 `M2-RR-P2-03`。 |
| M1.1-P2-2：ProfileStore.Load 必须返回独立快照 | **Resolved at Client boundary / Store implementation remains contractual** | 接口已将独立快照提升为 MUST；`Client.LoadProfile` 通过 `cloneProfile` 再复制，且 `TestM2ProfileStoreLoadMustReturnOwnedSnapshot` 覆盖别名 Store。此仓库没有具体生产 Store 实现，因此未来 Store 的原子保存、并发与快照行为仍须由其实现者验证。 |
| M1.1-P2-3：同源重定向也可能重放签名请求 | **Resolved** | ADR-0012 与代码对所有 signed 请求禁用自动 redirect；301/302/303/307/308 测试覆盖签名 GET/POST，并断言目标未收到请求。 |
| M1.1-Note-1：HTTP/2 连接数不等于请求并发上限 | **Resolved in implementation** | Core 有独立 request-slot semaphore 与 operation request budget；测试覆盖并发槽位和请求预算。 |
| M1.1-Note-2：响应体没有字节上限 | **Resolved** | 默认 Response Body 硬上限 8 MiB，超限映射 `CodeResponseTooLarge`，并有极大配置边界测试。 |
| M1.1-Note-3：许可证需维护者确认 | **Open / Maintainer decision** | 仓库树没有 LICENSE 文件，档案仍把许可证列为待决事项；未发现本轮批量复制旧 SDK/外部项目源码。真实 adapter、样本或代码迁移前仍必须解决。 |

另有初审提出的 `M2-Q1`（激活 HTTP 2xx Body 是否含业务失败码）仍为 **Open Question / Investigation**：当前只依 HTTP 状态判激活成功，合成 fixture 无法证明真实服务契约。自动设备身份轮换在档案中明确标为 **Deferred**，条件是先取得真实设备失效/拒绝触发证据；本轮没有把该有条件延期误判为已实现。

## 6. Findings

### [M2-RR-P2-01] DeviceProtocol 注册/激活请求 Body 在发送前早退时没有明确的清理责任

- **级别：** P2
- **信心程度：** High（早退路径的关闭缺口由当前源码直接支持；资源影响取决于 adapter 返回的 Body 类型）
- **文件 / 符号 / 行号：** `device.go:297-304`（激活），`device.go:337-346`（注册）；对照 `catalog.go:76-80` 的 SearchCatalog 清理，以及 `client.go:420+` 的 `doWithPolicy`。
- **事实与触发场景：** `BuildActivationRequest` / `BuildRegistrationRequest` 返回 request 后，调用链会做 request 校验并调用 `doWithPolicy`，但这两个 DeviceProtocol 路径没有像 SearchCatalog 一样为构造出的原始 Body 明确登记清理责任。若 request 校验失败，或 `doWithPolicy` 在实际调用 Transport 前因 context 已取消、request budget 用尽或并发槽位已满而返回，HTTP Client/底层 Transport 尚未接管 Body，调用路径也没有关闭它。若 adapter 同时返回非 nil request 和 error，当前错误分支同样直接返回。
- **实际影响：** 当前 fixture 使用的内存型 Reader 一般不会显现资源泄漏；但 DeviceProtocol 是适配器扩展边界，未来 Body 可以包装文件、管道或其他需要 Close 的资源。这些早退路径会遗留资源，且现有测试没有验证注册/激活请求在“尚未发送”时的 Body 关闭。
- **证据：** [device.go#L297-L344](https://github.com/xiaobei206/beixiaoguo-core/blob/b0bf0305e3fabd8326693fe748d79b022be084ac/device.go#L297-L344)；[doWithPolicy](https://github.com/xiaobei206/beixiaoguo-core/blob/b0bf0305e3fabd8326693fe748d79b022be084ac/client.go#L420-L490)；[SearchCatalog 的已有清理](https://github.com/xiaobei206/beixiaoguo-core/blob/b0bf0305e3fabd8326693fe748d79b022be084ac/catalog.go#L76-L80)。
- **与 v1.0.3 / 已接受决策的关系：** 与 M2 的资源生命周期、取消和 adapter 边界契约直接相关；不是对未来播放/DRM 的要求。
- **最小修复建议：** 为 DeviceProtocol 构造的 request 明确规定 Body 所有权，并保证校验失败/发送前早退会关闭 Body。正常 dispatch 路径还需避免与 `http.Client` 或自定义 Transport 双重 Close；不要仅机械添加一个可能造成双重关闭的无条件 defer。
- **修复验收条件：** 使用可计数 Body，为注册与激活分别覆盖 Build/校验错误、调用前取消、并发槽位拒绝、请求预算拒绝、正常发送及底层发送失败；断言每个路径都按明确契约关闭一次，且不双重关闭。应同时覆盖 RoundTripper 和 legacy 高层 Transport 路径，或者把后者的 Body 生命周期要求明确写入接口契约。
- **是否阻塞：** P2；应在完整 M2 通过前解决或由维护者明确接受其适用边界。

### [M2-RR-P2-02] GET/HEAD 同源重定向兼容测试仅覆盖 302，没有覆盖完整状态矩阵

- **级别：** P2
- **信心程度：** High（覆盖缺口可直接确认；没有证据表明当前实现对其他状态存在功能错误）
- **文件 / 符号 / 行号：** `m2_test.go:567+`，`TestM2SafeGetAndHeadCanFollowSameOriginRedirect`。
- **事实与触发场景：** 该测试验证 GET、HEAD 能跟随同源 `302 Found`，但没有在安全方法测试中覆盖 301、303、307、308。其他方法的拒绝矩阵确实覆盖所有五种状态，signed 请求也有五状态测试；它们不能证明普通 GET/HEAD 的兼容行为被保留。
- **实际影响：** 当前 `checkRedirect` 的 GET/HEAD 白名单逻辑本身看起来符合预期，但若后续修改导致某个状态的安全 GET/HEAD 被意外拒绝，或 HEAD 在 307/308 下行为改变，现有正向回归测试仍会通过。
- **证据：** [m2_test.go#L517-L602](https://github.com/xiaobei206/beixiaoguo-core/blob/b0bf0305e3fabd8326693fe748d79b022be084ac/m2_test.go#L517-L602)；[transport.go#L104-L133](https://github.com/xiaobei206/beixiaoguo-core/blob/b0bf0305e3fabd8326693fe748d79b022be084ac/transport.go#L104-L133)。
- **与 v1.0.3 / 已接受决策的关系：** 属于本轮 redirect 修复后的既定行为回归，不要求改变当前 GET/HEAD 行为。
- **最小修复建议：** 将安全方法正向测试改成 `GET/HEAD × 301/302/303/307/308` 表驱动测试。
- **修复验收条件：** 每一组合都断言同源目标实际收到且只收到预期请求、请求方法符合 Go HTTP 客户端既定语义；另保留跨 Origin 拒绝和所有非 GET/HEAD 不发送第二跳的断言。
- **是否阻塞：** P2；不表示当前代码已证实错误，但安全策略回归门禁还不完整。

### [M2-RR-P2-03] legacy 高层 Transport 的公开 GoDoc 未完整表达 GET/HEAD 安全方法白名单

- **级别：** P2
- **信心程度：** Medium
- **文件 / 符号 / 行号：** `transport.go:12-19` 的 `Transport` 注释；`client.go:Options.Transport`；`client.go` 中 `c.transport.Do(request)` 调用路径。
- **事实与触发场景：** 对自定义、非 `*http.Client` 的高层 `Transport`，Core 无法观察其 `Do` 实现内部隐藏的每一跳。公开 GoDoc 明确要求它拒绝 signed 请求的重定向、state-changing POST 与跨 Origin 跳转，但没有准确说明新策略要求**仅 GET/HEAD 可考虑同源自动跳转，其他一切方法（包括 OPTIONS、TRACE、PROPFIND、LOCK、PURGE、PUT/PATCH/DELETE 和自定义方法）均拒绝**。`docs/M2_PROTOCOL_BOUNDARIES.md` 已写得更完整，但接口注释仍留下较窄的字面要求。
- **实际影响：** 自定义高层 Transport 的作者可能只拦截 POST 和跨 Origin，而让同源 LOCK/PURGE/PATCH 等跟随重定向；Core 不能从外部修正隐藏行为。当前 `TestM2CustomMethodsNeverFollowRedirects` 通过 RoundTripper 路径验证 Core 策略，并不验证任意自定义高层 Transport 的内部实现。
- **证据：** [transport.go#L12-L19](https://github.com/xiaobei206/beixiaoguo-core/blob/b0bf0305e3fabd8326693fe748d79b022be084ac/transport.go#L12-L19)；[M2_PROTOCOL_BOUNDARIES.md#L65-L72](https://github.com/xiaobei206/beixiaoguo-core/blob/b0bf0305e3fabd8326693fe748d79b022be084ac/docs/M2_PROTOCOL_BOUNDARIES.md#L65-L72)；[Options.Transport 与 dispatch 路径](https://github.com/xiaobei206/beixiaoguo-core/blob/b0bf0305e3fabd8326693fe748d79b022be084ac/client.go#L15-L25)。
- **与 v1.0.3 / 已接受决策的关系：** 延续 M1.1-P2-1 的自定义 Transport 责任划分；不是要求 Core 追踪任意外部 Transport 的内部网络实现。
- **最小修复建议：** 将 `Transport` 与 `Options.Transport` 的 GoDoc 同步为明确 allowlist，并说明自定义实现必须独立执行该策略；推荐由 Core 包装的 `RoundTripper` 作为默认注入方案。
- **修复验收条件：** 对外 GoDoc 与 `M2_PROTOCOL_BOUNDARIES.md` 使用一致的安全方法表述，明确 signed 一律禁止自动跳转、跨 Origin 一律拒绝、其余非 GET/HEAD 同源跳转也拒绝；审核对应差异并保留 RoundTripper 路径的完整测试矩阵。
- **是否阻塞：** P2；在依赖 legacy 高层 Transport 的调用方实现前应消除这项合同歧义。

## 7. 正确性、安全、兼容、性能、跨平台、测试/CI、文档/许可专项结论

- **重定向与签名：** Core 管理的 HTTP 路径采用 GET/HEAD 白名单；signed/register/activate 的策略禁止自动跟随。错误映射 `classifyTransportError` 将策略错误映射为 `CodeRedirectRejected`。自定义高层 Transport 仍需明确接受并执行合同，见新 Finding。
- **Body 所有权：** DoSigned 原始 Body、签名时 GetBody reader 和 SearchCatalog 原始请求 Body 的关闭路径已审查；额外发现 DeviceProtocol 请求在发送前早退路径的生命周期缺口。
- **资源限制：** Response Body 限制及 MaxInt64 边界通过源码检查和回归测试；请求 Body 配置有 8 MiB 可配置硬上限；并发 slot 与 operation request budget 独立于 HTTP/2 连接数。
- **设备契约：** DeviceDescriptor 在配置协议 adapter 时构造阶段校验；身份字段未获授权不得合成默认型号。激活业务结果只按当前状态码判定仍待真实协议证据确认。
- **fixture / 测试有效性：** 本地测试覆盖了注册→激活→搜索流程、关键重定向拒绝矩阵、Body 原始关闭、极大响应限额、可配置请求体、设备描述校验等。GET/HEAD 正向跳转的状态矩阵不足，已作为 P2 记录。当前 fixture 是合成数据。
- **CI：** run #38 在两种 Go 工具链下所有配置步骤真实成功；run #38 的 head 是 `17810e6`，不是 `b0bf030`。由于后续差异仅为被 paths-ignore 排除的 Markdown，源码/测试覆盖具有可核对依据，但本报告不声称存在目标 SHA 的精确 Actions run。
- **真实上游 / 兼容：** 没有真实注册加密 envelope、注册/激活适配器证据、签名输入向量、线上目录请求字段与真实响应 schema；不能宣称与真实服务兼容。
- **跨平台 / 设备：** 本轮没有 Android/iOS 模拟器、真实设备或旧设备验证。新 Core 的 Go CI 不等于 gomobile/AAR/XCFramework 或应用设备验收。
- **老设备性能：** 没有当前 Core 的旧 Android CPU、内存、启动、请求耗时或资源测量；不得将 M1 开发机 benchmark 当成 M2 实机证据。
- **许可证：** License 仍未由维护者确认，真实上游样本、旧 SDK 源码迁移或外部代码移植前必须先解决授权与来源记录。

## 8. Carry-forward 登记

| ID | 级别 | 要求 | 责任阶段 / 解除条件 | 状态 |
|---|---|---|---|---|
| M2-P1-01 | P1 | 普通 Do 使用 GET/HEAD 重定向 allowlist | 已在修复后源码中解决；本轮复核 | Resolved |
| M2-P2-01 | P2 | DoSigned / SearchCatalog Body 所有权与关闭 | 已在修复后源码中解决；新发现的设备协议请求早退关闭问题另行跟踪 | Resolved |
| M2-P2-02 | P2 | 修复 Response Body 整数溢出边界 | MaxInt64 / MaxInt64-1 测试及 CI #38 | Resolved |
| M2-P2-03 | P2 | DeviceDescriptor 在构造阶段校验 | 构造测试及 CI #38 | Resolved |
| M2-P2-04 | P2 | 请求 Body 上限 API / GoDoc / 文档一致 | 配置、超硬上限和实际超默认值测试及 CI #38 | Resolved |
| M2-RR-P2-01 | P2 | DeviceProtocol 请求 Body 发送前早退的明确清理责任 | 修复后增加计数 Body 失败路径测试并复审 | Open |
| M2-RR-P2-02 | P2 | GET/HEAD 的 301/302/303/307/308 正向重定向测试 | 完成表驱动状态矩阵并复审 | Open |
| M2-RR-P2-03 | P2 | legacy 高层 Transport GoDoc 与 allowlist 策略一致 | 更新公开 GoDoc 并核对边界文档 | Open |
| M2-Q1 | Note / Question | 激活 2xx Response Body 是否含业务级失败码 | 接入真实 DeviceProtocol 前检查脱敏上游响应 | Open Question |
| M1.1-Note-3 | Note | LICENSE 与可迁移代码/样本许可 | 任何真实协议样本或源码迁移前，由维护者决策 | Open / Maintainer decision |
| Device rotation | Deferred | 未确认失效/拒绝触发条件前不自动轮换身份 | 获取真实协议证据后重新评估设计与验收 | Deferred |
| M2 full-gate | P1 stage gate | 满足 ROADMAP 的真实设备联网联调与当前 M2 范围内的其余验收 | 真实协议、真实设备及剩余目录范围完成后重审；或由维护者明确批准范围调整 | Open / blocking |

## 9. 总结结论、阶段门禁与下一步

**总评：CHANGES REQUIRED。**

本轮确认原有 M2 的一个 P1 与四个 P2 的核心代码缺陷均已解决；修复后源码/测试 SHA `17810e6` 对应的 Go CI run #38 在 Go 1.26.x 和 Go 1.27.x 下成功。当前 `main` 的目标 SHA 是 `b0bf030`，它相对该 CI SHA 只增加 Markdown 文档修改，因此可以说明测试覆盖的源码/测试树相同，但不能把 run #38 描述为精确覆盖 `b0bf030`。

本轮新增三项 P2：DeviceProtocol 请求在发送前早退时缺少明确 Body 清理、GET/HEAD 正向重定向测试未覆盖完整状态矩阵、legacy 高层 Transport GoDoc 对全体非 GET/HEAD 方法的拒绝策略不够精确。它们应由开发者修复或按项目流程取得维护者明确接受；Reviewer 未修改产品代码。

更关键的是，当前 M2 的完整 ROADMAP 门禁仍未满足。Roadmap 当前要求至少一轮真实设备联网联调，并包含详情/分集等其他核心目录接口；实际实现仍只有合成 fixture-backed 的 `SearchCatalog` 垂直切片。真实注册 envelope、endpoint 参数、签名向量、真实响应 schema、激活业务成功语义、真实设备闭环和旧 Android 资源测量均没有证据。因此本轮**不批准将完整 M2 标记完成，也不批准据此进入 M3**。可在修复上述 P2 的同时继续准备真实 adapter 与证据，但不能将其称为验收通过。

建议下一步：
1. 修复三项新 P2，并针对新的源码 SHA 重新运行正式双版本 CI。
2. 先确认 License 和真实协议样本的来源/脱敏策略，再补齐可复现的注册/激活/搜索 adapter 与真实签名/响应证据。
3. 完成 Roadmap 要求的真实设备联网注册、激活和目录搜索；分别记录设备/OS/Core SHA/步骤/结果。
4. 补齐当前 M2 范围中的其他目录接口及旧设备 CPU/内存/请求成本数据，或由维护者在 Roadmap 中正式调整阶段范围与验收要求。
5. 对激活 2xx Body 的业务成功判据和设备轮换条件保留 Open Question / Deferred，不猜测真实服务行为。

## 10. 文档状态及并行开发冲突说明

- 本报告只新增到 `docs/reviews/2026-12-03-m2-rereview.md`；没有修改产品实现、旧审核报告、HANDOFF、ROADMAP、README、AGENTS、License、Release、Secrets、仓库设置或其他产品仓库。
- 审核开始与报告写入前确认 main HEAD 均为 `b0bf0305e3fabd8326693fe748d79b022be084ac`，当时没有开放 PR；报告先放在独立审核分支/PR，未直接写入 main。若主分支随后前进，应重新核对差异，不把本报告结论自动套用到新 SHA。

## 11. Re-review 记录

| 日期 | 修复 SHA / 目标 SHA | 复核范围 | 证据 | 结果 | 剩余事项 |
|---|---|---|---|---|---|
| 2026-12-03 | 上一轮目标 `7502017`；原 M2 代码 `233201d` | M2 第一版 fixture-backed 垂直切片 | 初审报告与 run #22 | CHANGES REQUIRED | 原 P1 + 四项 P2 |
| 2026-12-03 | 修复源码/测试 `17810e6`；本轮目标 `b0bf030` | 对原 P1/P2 逐项复核，并审查回归、M1.1 Carry-forward 和完整 M2 门禁 | Code-inspected、测试源代码检查、run #38 双版本 CI；后续 9 commits 仅文档 | **CHANGES REQUIRED** | 三项新 P2；真实上游、真实设备、目录范围、性能和许可证门禁未完成 |
