# M2 第三轮修复后独立定向复审报告

- 审核日期：2026-12-03
- 仓库 / 默认分支：`xiaobei206/beixiaoguo-core` / `main`
- 前一轮复审目标 SHA：`1bc587df51c946266581f497f0f95fd6d85ebd23`
- 本轮固定目标 SHA：`6ab86b8a08e1f43912d960c6cad5f010315129e3`
- 本轮提交范围：`1bc587df51c946266581f497f0f95fd6d85ebd23...6ab86b8a08e1f43912d960c6cad5f010315129e3`（6 commits）
- 本轮实际代码/测试 CI SHA：`ae5d9b4a46da915f5496afcc488437194a652574`
- 审核类型：M2 第二轮继续复审新增问题的定向复审；检查 Host authority 安全策略、对应回归测试、提交差异和 CI。
- **本轮修复集结论：PASS WITH CARRY-FORWARD。**
- **完整 M2 阶段结论：CHANGES REQUIRED。** 本轮修复集通过不等于完整 M2 验收完成。

## 1. 范围与排除项

### 已审核

- 从 GitHub 固定目标 SHA 读取并检查 `client.go`、`device.go`、`m2_test.go`、`signer.go` 的变更和关键调用路径；
- 核对 `1bc587d...6ab86b8` 六个提交的变更文件；
- 阅读目标分支的 `AGENTS.md`、`docs/PROJECT_CHARTER.md`、`README.md`、`docs/HANDOFF.md`、`docs/ROADMAP.md`、`docs/REVIEW_PROCESS.md`、`docs/INDEPENDENT_REVIEW_PROMPT.md`；
- 阅读相关专题 `docs/DECISIONS.md`、`docs/M2_PROTOCOL_BOUNDARIES.md`、`docs/TESTING.md`；
- 对照前两轮 M2 审核报告和 M1.1 历史 Carry-forward；
- 查询 GitHub Actions run、真实 jobs、各 step 状态及目标 SHA 后续差异。

### 未执行 / 不在本轮证据范围

- 没有在本地重新 checkout 并运行完整 Go 测试；自动化测试执行证据来自目标代码树对应的 GitHub Actions；
- 没有真实红果上游注册、激活、目录搜索或签名向量验证；
- 没有 Android/iOS 模拟器或物理设备联网验证；
- 没有低端 Android CPU、内存、请求耗时等实测；
- 没有 gomobile、AAR、XCFramework、Android 应用集成或播放/DRM 测试。

以上均为 **Not verified**，不能表述为失败，也不能表述为通过。

## 2. GitHub 快照与 CI 证据

### Git 快照

- 本轮开始和结束时查询到 `main` 最新提交均为 `6ab86b8a08e1f43912d960c6cad5f010315129e3`，提交时间 `2026-12-03T07:42:30Z`。
- 从前一轮目标 `1bc587d` 到本轮目标 `6ab86b8`，GitHub compare 显示 6 个前进提交、没有落后提交。
- 本轮有实质 Go 代码/测试改动：`client.go`、`device.go`、`m2_test.go`、`signer.go`。
- 后续 `ae5d9b4...6ab86b8` 的唯一提交只改动 README 和 Markdown 文档：`README.md`、`docs/HANDOFF.md`、`docs/M2_PROTOCOL_BOUNDARIES.md`、`docs/ROADMAP.md`、`docs/TESTING.md`；没有 Go 源码、测试、Makefile 或 CI workflow 变更。

### CI

- [Go CI run #45](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47059854637) 的实际代码/测试 head SHA 为 `ae5d9b4a46da915f5496afcc488437194a652574`，不是本报告 target SHA `6ab86b8`。
- run #45 的 Go 1.26.x 与 Go 1.27.x 两个 job 均为 completed / success。
- 两个 job 的以下步骤均实际成功：依赖校验（`go mod verify`）、格式检查、`go vet`、普通测试、race 测试、build。
- [Go CI run #44](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47059295472) 对较早的源码/测试 SHA `1e0bb19c847a6612a37b91c40e22d518a9df6864` 也成功。
- 目标 SHA `6ab86b8` 没有精确 head 的 CI run；仓库 workflow 对 `docs/**`、`**/*.md`、README 等路径设置了 paths-ignore。由于 `ae5d9b4...6ab86b8` 经 compare 确认为仅 Markdown/文档更改，run #45 验证的 Go 源码、测试和 workflow 树与本轮目标相同。因此可以把 run #45 作为**同一代码/测试树**的 CI 证据，但不能写成“run #45 的 head SHA 是 6ab86b8”或声称有精确目标 SHA 的 run。
- 首轮实现提交的 run #41 曾失败；该失败不计为通过。之后修正提交由 run #44/#45 成功验证。

## 3. 第二轮继续复审的 Findings 复核

### 3.1 `M2-RR2-P2-01`：nil Header 导致签名阶段 panic

**状态：Resolved。**

- `Client.signRequest` 在 `req.Clone(ctx)` 后、添加签名 Header 前检查 `clone.Header == nil`，并仅在签名副本上初始化 `make(http.Header)`。
- 调用方原始 Request 不会因这项初始化而被修改。
- `TestM2DoSignedHandlesNilHeaderWithoutMutatingOriginalRequest` 将原始 Request.Header 显式设为 nil，验证签名头能够抵达 httptest server、请求不 panic、服务端只收到一次请求，且原 Request.Header 仍为 nil。
- 证据等级：Code-inspected；回归测试已由 run #45 的普通测试和 race 测试执行通过；同一代码/测试树 CI-verified。
- 结论只覆盖已测试的 nil Header 签名路径，不代表所有签名器输入都已由真实协议验证。

### 3.2 `M2-RR2-P2-02`：空 Method 的签名输入与实际 HTTP 方法不一致

**状态：Resolved。**

- `signRequest` 在签名前将空 `Request.Method` 规范化为 `http.MethodGet`。
- 同一个规范化后的 `method` 同时用于 `SigningInput.Method`、最终 URL 请求构造和发送副本的 `clone.Method`。
- 原始 Request 不被修改，仍保留调用方传入的空 Method。
- `TestM2DoSignedNormalizesEmptyMethodToGet` 同时断言 Signer 收到 GET、httptest server 在线路侧收到 GET、原始 Request.Method 仍为空。
- 初版测试曾通过共享变量从 server handler goroutine 读取 Method；后续提交 `bc991d2` 改用 buffered channel 把 handler 观察值交回测试 goroutine，消除了该测试观察值的无同步读写。
- 证据等级：Code-inspected；回归测试已由 run #45 的普通测试和 race 测试执行通过；同一代码/测试树 CI-verified。

### 3.3 `M2-RR2-P2-03`：空白或非规范 DeviceID / InstallID 被误认为已注册身份

**状态：Resolved。**

- `validateDeviceProfile` 继续要求 DeviceID 和 InstallID 成对出现；并对非空值拒绝首尾空白、精确值 `0`、超长、控制字符和分号。
- Pending pair（两个字段同时为空）仍有效；Registered pair 必须是两个非空规范值。
- Profile 编码和解码共用同一校验逻辑。损坏存档经 `loadDeviceProfile` 解码时返回 `CodeProfileInvalid`；`registerDeviceLocked` 不会把该错误当成“未找到档案”吞掉，也不会因此把空白 ID 当作已注册而跳过注册。
- 服务端注册返回值在持久化前执行 `strings.TrimSpace`，然后仍须通过身份 pair 校验。
- `TestM2RegisteredIdentityIDsMustBeCanonical` 覆盖有效 pair、Pending pair、空白（含 NBSP）、首尾空白、`0`、单边缺失，并对 encode/decode 两条路径断言错误码。
- `TestM2CorruptRegisteredProfileDoesNotSkipRegistration` 验证已存储空白身份返回 `CodeProfileInvalid`，注册 adapter 没有被调用。
- 证据等级：Code-inspected；回归测试已由 run #45 的普通测试和 race 测试执行通过；同一代码/测试树 CI-verified。

### 3.4 `M2-RR2-Q1`：Request.Host override 没有进入 SigningInput

**状态：原 Open Question 已由明确的安全默认解决；真实协议语义仍未验证。**

- 当前 `signRequest` 在调用 Signer 前检查：若 `req.Host` 非空且与 `req.URL.Host` 不同，则返回 `CodeSignatureInvalid`。
- 若 `Request.Host` 与 `URL.Host` 相同，不构成 authority 不一致，不会因“非空”本身被拒绝。
- `TestM2DoSignedRejectsHostOverrideBeforeSigningOrSending` 设置不同 Host，断言返回 `CodeSignatureInvalid`，且 Signer 和 Transport 调用计数均为 0。
- `signer.go` GoDoc 和 ADR-0016 记录了该约束。
- 该策略避免在有效 authority 未进入签名输入时静默向不同 Host 发送签名请求；它**没有证明**真实上游的签名算法是否把 Host/authority 纳入签名。
- 若未来真实协议确实要求不同 Host override，必须取得真实签名向量，明确 authority 输入契约，再单独设计和测试；当前不应推断支持。

## 4. 本轮差异回归与新发现

- 在本轮变更范围内，未发现新的 P0、P1 或 P2。
- 本轮改动没有触及此前已修复的重定向 allowlist、请求 Body 所有权、响应体整数上限、设备构造时校验、请求体配置上限、设备 adapter Body 关闭路径或 legacy Transport GoDoc 的实现；前两轮的对应 Finding 仍按原报告范围保持 Resolved。
- 本报告不把未变化代码的历史审核结果扩大为对所有未来代码的保证。

## 5. 历史 Carry-forward 与仍未解决事项

| ID / 事项 | 当前状态 | 处理说明 |
|---|---|---|
| 初审 `M2-P1-01` + 四项 P2 | Resolved（原问题范围） | 前序复审已对修复代码与测试作过核查；本轮未发现回归。 |
| 第一轮复审 `M2-RR-P2-01..03` | Resolved（原问题范围） | Body 早退清理、GET/HEAD 五状态正向 redirect、Transport GoDoc 已在前序复审确认；本轮未发现回归。 |
| 第二轮复审 `M2-RR2-P2-01..03` | **Resolved** | 本报告第 3 节逐项核查。 |
| `M2-RR2-Q1` Host authority | 安全默认已解决；真实协议待验证 | 不同 Request.Host / URL.Host 的签名请求被拒绝；没有声称真实签名向量已验证。 |
| `M2-Q1` 激活 HTTP 2xx Body 是否有业务级失败码 | Open Question | 需要真实脱敏激活响应确认，不能从 204 合成 fixture 推断。 |
| `M1.1-P2-2` ProfileStore.Load 独立快照 | Client boundary Resolved；实际 Store 仍为契约责任 | 仓库尚无生产 ProfileStore 实现；未来消费端 Store 必须遵守独立快照和原子保存 MUST 契约。 |
| License | Open / Maintainer decision | 维护者仍需确认许可证；在真实协议样本或复制/迁移旧/外部代码前处理。 |
| Device rotation | Deferred | 等待真实设备拒绝/失效触发与协议证据后再设计，不基于猜测自动轮换身份。 |

## 6. 完整 M2 阶段门禁

即使本轮三项 P2 已修复，**完整 M2 仍未通过**。当前仍缺：

1. 真实注册加密 envelope、真实注册/激活字段、目录搜索 endpoint/query/response schema 和签名家族/真实签名向量；
2. 至少一轮真实设备联网注册、激活、目录查询闭环；
3. 当前 M2 范围内搜索以外的详情、分集、发现、分类、榜单等目录接口；
4. 旧 Android 设备上的 Core CPU、内存、请求耗时/数量等实际测量；
5. 激活 2xx Body 的业务成功契约确认；
6. License / 可迁移代码与协议样本的许可边界决策。

目前实现仍准确地属于**设备生命周期 + fixture-backed SearchCatalog 最小垂直切片**。本轮没有把它扩大描述为真实红果协议已打通或完整 M2 已完成。

M3 Playback/DRM、M4 gomobile/AAR/XCFramework、M5 Android UI/应用验收仍是后续里程碑，不作为本轮新增缺陷。

## 7. 结论

**本轮修复集：PASS WITH CARRY-FORWARD。**

此前第二轮继续复审新增的三项 P2 均已在目标代码中修复，并有对应回归测试；Host authority Open Question 已通过“拒绝不同 Host override”的安全默认得到明确处理。本轮变更范围内未发现新的确定性 P0/P1/P2。

**完整 M2：CHANGES REQUIRED。**

这不是因为本轮代码修复没有通过，而是因为 ROADMAP 中完整 M2 的真实上游、真实设备、更多目录接口和老设备资源门禁仍缺证据；另有激活业务码、License 和实际 Store 责任等 carry-forward 项。run #45 只证明对应 Go 源码/测试树在 Go 1.26.x/1.27.x 的 CI 检查通过，不能替代这些门禁。

## 8. 审核归档与快照边界

- 本报告固定目标 SHA：`6ab86b8a08e1f43912d960c6cad5f010315129e3`。
- 报告只新增于独立 review 分支；不修改产品 Go 源码，不覆盖原始审核报告，也不改动 README、HANDOFF、ROADMAP、AGENTS、Release、Secrets、License 或其他仓库。
- 如 `main` 后续前进，本文结论只适用于本报告 target SHA 与上述提交范围；新提交需按实际差异重新判断。
