# 会话交接档案（Handoff）

> 新会话请先读本文件、根目录 AGENTS.md、ROADMAP、REVIEW_PROCESS 和相关审核报告。开始新工作前核对 main HEAD；下面的 CI 证据明确绑定到已验证的源码 commit。

## 1. 项目与当前状态

- 仓库：https://github.com/xiaobei206/beixiaoguo-core
- 主分支：main
- Go Module：github.com/xiaobei206/beixiaoguo-core，go.mod 最低 Go 1.26.0。
- 稳定行为参考：xiaobei206/openhongguo v1.0.3；M2 没有修改该仓库。
- M1/M1.1 已完成；M1.1 独立审核结论为 PASS WITH CARRY-FORWARD。
- M2 第一版设备档案、注册/激活生命周期、Transport/Signer 安全边界和 fixture-backed SearchCatalog 最小垂直切片已实现。
- M2 源码 SHA `233201d5ea2e19e1fed7187740bca55822997ce5` 通过 Go 1.26.x / 1.27.x GitHub Actions CI（run #22）。
- 2026-12-03 M2 独立审核结论为 **CHANGES REQUIRED**：存在 M2-P1-01 重定向策略缺口及四项 P2；完整 M2 的真实上游、实机和更广目录能力门禁仍未完成。报告：`[2026-12-03-m2-review.md](reviews/2026-12-03-m2-review.md)`。

## 2. M1 / M1.1 审核和 CI 历史

M1 源码：
- M1 工程骨架：commit 4aa2ba2bf34651ff763eeec2b975bf2276fa8d61。
- CI 修正：commit 0e40d7343e5bd94e28c00d54bd50754c8736bd8d。
- Actions [run #2](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47017239015)：Go 1.26.x、1.27.x 均通过。

M1.1 源码：
- 功能实现：98add5dc558ef1fccf37cd089b252c6acc043fec。
- 格式修正：a5cc1ef4ceb52009c564de58273472c085e0e4e4。
- 测试文件最后一处格式修正：8265ae20083fd8c5dcf89112d474312139395b80。
- Actions [run #3](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47019082402)：Go 1.26.x、1.27.x 的 go mod verify、gofmt、vet、test、race、build 均通过。
- 独立审核报告：[2026-12-03-m1.1-review.md](reviews/2026-12-03-m1.1-review.md)，结论 PASS WITH CARRY-FORWARD。

## 3. M2 源码提交和正式 CI 证据

M2 实现按小步直接提交到 main。主要源码提交：
- transport 重定向与 RoundTripper boundary：45b66b7119ea61f308518a1533721e53b826c0a6。
- 稳定错误码：3bd2215e3b4d6807403b2630abfe6668f0ced1c9。
- ProfileStore.Load ownership contract：2eef41c2c209eb086bd84d938e9e453f8cef7943。
- DeviceProfile、注册/激活生命周期：da22c564cb1b1e125f83fcad7c7457eff98c5717。
- Signer DTO：1e878574b96e492ccfb339e409c3417eb0f461f5。
- SearchCatalog 最小垂直切片：42c6e81466a0044db987c1c16f9bc96e7aff57ff。
- Client 的请求预算、签名执行、并发和响应体上限：0921e2c3b104b079abdd56e3191023e2d835e7c0；随后格式同步。
- M2 fixture 测试：1af695977c5783b6370aa695335c565cf6a53751；随后格式同步。
- 控制字符校验修正：a2fb25ee7c79ac0e8eb867a83c8d6ea832e2e2f0。
- catalog query 校验修正：b7fb7e66ed227119e6c9f238662406b0d059feed。
- 错误码 gofmt 修正：5d3517467c59835e9fc9d6a98fa27ab968ff72af。
- Response Body timeout cleanup race 修复：61f252f9f5c2043ff1562b2f35bf9188bd1eb7d2。
- **最终通过 CI 的源码 commit：233201d5ea2e19e1fed7187740bca55822997ce5。**

正式 GitHub Actions：
- [Go CI run #22](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47023785952)
- head SHA：233201d5ea2e19e1fed7187740bca55822997ce5
- 状态：completed / success。
- Go 1.26.x 与 Go 1.27.x 两个 job 均通过：go mod verify、make fmt-check、make vet、make test-go、make test-race、make build。
- 最后一次代码变更之后的 README、ROADMAP、ARCHITECTURE、TESTING、DECISIONS、M2_PROTOCOL_BOUNDARIES 和 HANDOFF 更新均为文档改动；CI 工作流对 Markdown 路径设置 paths-ignore，未改变上述已验证源码。

### M2 CI 中间失败记录（透明保留）

- run #15 / #17：gofmt 阶段发现 device.go、catalog.go 的控制字符字符串被写成实际 NUL/换行；更换为 Unicode control-character 校验 helper 后修正。
- run #19：gofmt 发现 errors.go 的常量列对齐；修正。
- run #20：普通测试通过，race 测试发现 context.AfterFunc 回调句柄与 Body 创建流程之间的数据竞争；已移除共享句柄写入，保留 sync.Once 的关闭/释放保护。
- run #21：移除回调句柄后，boundedResponseBody 结构字段对齐未同步，gofmt 再次拦截；随后修正。
- run #22：最终 Go 1.26.x / 1.27.x 全部门禁通过。
- 以上失败均是真实 Actions 结果；不能只引用最后成功记录而抹去修正过程。

## 4. M2 已实现的代码边界

### 设备档案与注册/激活
- device.go 定义 DeviceDescriptor、schema v1 DeviceProfile 和版本化 JSON 编解码。
- CDID、OpenUDID、ClientUDID、OAID、ReqID 使用 crypto/rand 本地生成；测试可注入 entropy/clock。
- 设备档案默认最多 64 KiB；设备字段、标识格式、注册 ID 成对关系均校验。
- DeviceProtocol 只构造注册请求、解析注册响应和构造激活请求；adapter 不允许隐藏 I/O。
- RegisterDevice / ActivateDevice / EnsureActiveDevice 串行化设备生命周期，避免同一个 Client 并发重复注册。
- 注册完成必须获得合法 DeviceID 和 InstallID；无效响应不持久化成已注册状态。
- 激活状态目前只在 Client 内存中记忆；进程重启后允许重新激活。
- 当前没有自动换设备/轮换策略；也没有持久化 access token、Cookie 或 attestation。

### Transport 与重定向
- 保留原有高层 Transport.Do 作为兼容边界；其实现若内部自建 http.Client 并跟随重定向，Core 无法拦截隐藏的每一跳，因此该 Transport 实现者必须遵循 GoDoc 中的 redirect 责任。
- 新代码推荐 Options.RoundTripper。Core 包装为受控 http.Client，执行统一 CheckRedirect 和 operation budget。
- 未签名、只读 GET/HEAD 仅允许 same-origin redirect；跨 Origin 及带副作用的 method 均拒绝。
- signed、注册 POST、激活请求一律禁用自动重定向。
- 自定义 *http.Client 走特殊识别路径：Clone 后保留原配置并在原 CheckRedirect 前叠加 Core 策略。

### 签名
- signer.go 定义 SigningInput、Signature、Signer。
- DoSigned 和 SearchCatalog 均由 Client 控制签名前后的请求。
- Signer 不得改变 HTTP method、origin、path 或 body；只允许签名所需的 query 和合法签名 headers。
- 拒绝 Cookie、Authorization、Host、Content-Length、Transfer-Encoding、Connection 等敏感/消息 framing header，以及空签名材料、非法 header 名和 CR/LF。
- 缺失 Signer、签名失败或越权修改均返回稳定错误；不静默 fallback。
- 所有签名请求的 301/302/303/307/308 均不自动跟随，same-origin 也不例外。

### 响应体、并发和请求预算
默认值均可由 Options 覆盖，且不是 Android 实机性能承诺：
- RequestTimeout：15 秒，包含 Response Body 读取阶段。
- MaxResponseBodyBytes：8 MiB，超限 CodeResponseTooLarge。
- MaxProfileBytes：64 KiB。
- 签名请求 body：1 MiB，需 GetBody 才可快照给 signer。
- MaxConcurrentRequests：每 Client 4 个 in-flight 请求；直到 Body EOF/Close 才释放槽位，超限 fail-fast 返回 CodeConcurrencyLimit。
- RequestBudget：每次高层 operation 默认 4 次网络交换；注册、激活、目录搜索共享同一预算；超限 CodeRequestBudgetExceeded。
- HTTP/2 MaxConnsPerHost 只控制连接池，不代替 Core semaphore。
- context cancel/deadline 会自动结束 response body 并释放槽位；sync.Once 保证清理仅发生一次。

### 目录最小垂直切片
- catalog.go 提供 CatalogSearchOptions、CatalogItem、CatalogPage、CatalogProtocol。
- SearchCatalog 完整编排：读取/创建档案 → 注册 → 激活 → 构造 GET → 签名 → 受控请求 → 有界读取 → 分页解析/校验。
- 校验 query/cursor/page size、item 数、必填 id/title 和 hasMore cursor。
- testdata/m2/registration_response.json 与 catalog_search.json 是合成 fixture；本地 httptest 测试验证 POST register → GET activate → signed GET catalog 的顺序和幂等性。
- 目录当前仅 SearchCatalog；详情、分集、发现、分类、榜单等未实现。

详细 API/adapter/资源约束见 [M2_PROTOCOL_BOUNDARIES.md](M2_PROTOCOL_BOUNDARIES.md)。架构、测试与决策同步在 ARCHITECTURE.md、TESTING.md、DECISIONS.md 和 ROADMAP.md。

## 5. 未完成事项与明确限制

1. **真实上游协议 adapter 尚未接入。** 当前 DeviceProtocol/CatalogProtocol 测试实现是 fixture adapter；真实注册加密 envelope、endpoint 字段、签名算法/向量和实际响应 schema 尚未由脱敏抓包验证。
2. 真实协议样本必须记录来源/日期/版本并脱敏；仓库 License 仍待维护者决定。没有批量复制 openhongguo 或其它上游代码。
3. 至少一轮真实设备联网注册、激活与目录搜索尚未完成；本地 fixture 成功不能冒充线上兼容。
4. M2 设备 CPU/内存/请求成本实测尚未完成。当前 Go CI 和 fixture 测试不是低端 Android 性能数据。
5. 目录只做 search 最小切片；其它目录接口待后续证据和开发。
6. gomobile bindings、Android AAR、iOS XCFramework、Android UI 未实现。
7. Playback/DRM 属于 M3，本轮没有创建/改动相关功能。
8. 稳定仓库 openhongguo 未修改，亦未增加对 beixiaoguo-core 的依赖。

## 6. 当前审核结论与下一步

2026-12-03 对 M2 第一版 fixture-backed vertical slice 的独立审核已完成：
- 报告：[2026-12-03-m2-review.md](reviews/2026-12-03-m2-review.md)。
- 结论：**CHANGES REQUIRED**。
- 核心阻塞项：`M2-P1-01`，`transport.go:103-124` 的普通 `Client.Do` redirect 策略按常见方法黑名单而不是 GET/HEAD 安全白名单；某些自定义有副作用的方法仍可能自动跟随同源重定向。
- 另外记录 `M2-P2-01` 至 `M2-P2-04`：DoSigned 原始请求 Body 生命周期、MaxInt64 响应上限整数溢出、零值 DeviceDescriptor 延迟失败、1 MiB 签名请求体限制与可配置性文档不一致。
- Developer 下一步应先修复 P1，并尽量一并解决 P2；在修复 commit 上重跑完整 Go 1.26.x / 1.27.x CI，再请求针对新 SHA 的独立复审。
- 这次只审核 M2 第一版切片。真实注册加密 envelope、线上请求字段和签名算法/向量、真实服务联调、实际设备联调、低端 Android 性能数据以及其他目录接口仍未完成；这些不得因 M2 fixture CI 通过而标记完成。
- 是否完成完整 M2，仍须按 `docs/ROADMAP.md` 中的真实上游/设备门禁验收，或由维护者明确记录阶段范围调整。未经用户明确要求，不开始 M3，不做 Playback/DRM。

## 7. 历史性能与移动边界

- M1 benchmark 见 docs/benchmarks/2026-12-03-m1.md，仅是开发机数据。
- M1 只建立低端 Android 测量方法/设备清单；M2 测 Go Core 请求成本；M4 测 AAR/XCFramework；M5 测完整应用。
- 根包是 Go 原生 API；未来 gomobile 目标仍为 M4 单独建立的 bindings/mobile。没有为 M2 提前生成移动绑定。
- 当前容器仅有 Go 1.23.2；M2 正式源码验证以 Actions Go 1.26.x / 1.27.x 为准。不要把临时兼容测试环境当成目标工具链证明。

## 8. 审核接力流程

- 开发按 ROADMAP 完成可验收切片，更新 Handoff 与 CI 证据。
- 独立审核 GPT 按 REVIEW_PROCESS 审核精确源码 SHA，并将报告存入 docs/reviews/。
- 修复者按报告逐项改动；审核者对修复后的新 SHA 定向复核。
- AGENTS.md、HANDOFF、ROADMAP 与 review archive 是跨会话交接依据，不要求某个单一对话一直持续。

最后更新日期：2026-12-03（M2 第一版 CI 双版本通过；独立审核 CHANGES REQUIRED，完整 M2 门禁未完成）。
