# 会话交接档案（Handoff）

> 新会话请先读本文件、根目录 AGENTS.md 和本次审核相关文档。以下记录以 2026-12-03 的 main 提交与真实 GitHub Actions 结果为准；继续工作前仍需核对最新 HEAD。

## 1. 项目身份与当前状态

- 仓库：https://github.com/xiaobei206/beixiaoguo-core
- 主分支：main
- Go Module：github.com/xiaobei206/beixiaoguo-core（最低 Go 1.26.0）
- 稳定行为参考：xiaobei206/openhongguo v1.0.3；本次未修改旧仓库。
- **M1 与 M1.1 已完成并通过独立审核；Go 1.26.x / 1.27.x CI 通过。M2 可以开始，但必须先处理本审核记录列出的兼容与资源边界事项。**

## 2. Git 提交与 CI 证据

- M1 初始代码：[4aa2ba2](https://github.com/xiaobei206/beixiaoguo-core/commit/4aa2ba2bf34651ff763eeec2b975bf2276fa8d61)。
- M1 CI 修正：[0e40d73](https://github.com/xiaobei206/beixiaoguo-core/commit/0e40d7343e5bd94e28c00d54bd50754c8736bd8d)。
- M1.1 功能实现：[98add5d](https://github.com/xiaobei206/beixiaoguo-core/commit/98add5dc558ef1fccf37cd089b252c6acc043fec)。
- gofmt 修正：[a5cc1ef](https://github.com/xiaobei206/beixiaoguo-core/commit/a5cc1ef4ceb52009c564de58273472c085e0e4e4)。
- 测试文件格式修正：[8265ae2](https://github.com/xiaobei206/beixiaoguo-core/commit/8265ae20083fd8c5dcf89112d474312139395b80)。
- 本次最终 HANDOFF 同步前 `main` HEAD：`97a866c5a7793dd158c797d8c192d1dbe93ee882`；此前 `2ffc25b` 也仅更新 README、ROADMAP、HANDOFF。两笔均为文档提交，CI 验证的源码 HEAD 仍为 `8265ae20083fd8c5dcf89112d474312139395b80`。
- M1 原始 CI：[run #2](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47017239015)，Go 1.26.x 与 1.27.x 均通过。
- M1.1 最终 CI：[run #3](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47019082402)，head SHA 为 8265ae20083fd8c5dcf89112d474312139395b80，状态 completed / success。
- Go 1.26.x 和 Go 1.27.x 两个 job 均实际通过：go mod verify、gofmt、go vet、go test、go test -race、go build。
- 两次 M1.1 格式失败均有真实 run 记录：run 47018775127 首轮发现四个 Go 文件未 gofmt；run 47018921437 修复后仍发现 client_test.go 中顶层声明缺空行。随后提交修正，run 47019082402 双版本全绿。
- CI 只覆盖平台无关 Go Core；没有生成 Android AAR 或 iOS XCFramework，也没有移动设备实测。

## 3. M1.1 代码改动

### 默认 HTTP 重定向安全

- 默认 HTTP Client 设置 CheckRedirect，只允许 same-origin 重定向；scheme、hostname 或有效端口任一变化都会拒绝。
- 跨 Origin 拒绝映射为新的稳定错误码 CodeRedirectRejected（redirect_rejected）。
- 同 Origin redirect 继续可用，并保留同域请求 Header；标准库默认最多 10 次 redirect 的限制由自定义 CheckRedirect 明确保留。
- 自定义注入 Transport 自己负责内部 redirect policy；默认安全策略只由内置 HTTP Client 保证。
- 测试：TestDefaultTransportBlocksCrossOriginRedirect 与 TestDefaultTransportAllowsSameOriginRedirect。目标服务器测试确认未收到带 X-Gorgon 的跳转请求。

### 网络超时分类与响应体生命周期

- 新增 classifyTransportError：context deadline/cancel 仍优先处理；随后识别 net.Error.Timeout()；未分类网络错误仍为 CodeTransport。
- 新增 DNS 与拨号超时的确定性 fake 错误测试（net.DNSError、net.OpError）；这不是对真实 DNS 服务发起的测试。
- cancelOnCloseBody.Read 现在会把 Body 读取阶段的 context deadline/cancel 和 net.Error timeout 转为 CoreError，避免只有 Client.Do 阶段能分类超时。
- 测试：TestClientClassifiesDNSAndDialTimeouts、TestClientClassifiesResponseBodyTimeout。

### Profile 数据所有权

- Client.SaveProfile 在调用 ProfileStore.Save 前通过 cloneProfile 深拷贝 Profile.Data，保留 nil 与非 nil empty slice 的区别。
- ProfileStore 文档明确 Load 返回调用方拥有的快照；Save 收到 Client 的独立副本，可由 Store 持有。
- TestSaveProfileCopiesCallerData 使用保留输入切片的 Store fake，确认调用方后续修改不会改变 Store 收到的数据。

### 移动绑定边界

- 新增 docs/MOBILE_BINDINGS.md，并在架构文档中引用。
- 根包保留 Go 原生 Client.Do(context.Context, *http.Request)、Transport、ProfileStore；这些不是 Kotlin/Swift API。
- M4 才创建 bindings/mobile 作为唯一 gomobile bind 目标。当前未创建空包，未生成 AAR/XCFramework，未开发 Android UI。
- façade 未来仅暴露经 gobind 验证的基础类型和包内 DTO；具体 API、取消句柄、存储映射留 M4 真实构建后确定。

### 性能阶段安排

- M1：建立测量方法和设备清单，不要求尚无移动产物时做 Android 实测。
- M2：测 Go Core 请求数、分配量、响应体大小和解析成本。
- M4：测 AAR/XCFramework 的初始化、桥接开销、内存增量和产物体积。
- M5：测完整应用启动、CPU、内存、切集和长时间播放。

## 4. 当前测试与执行限制

- 最终 Actions run #3 双版本通过所有门禁。工作流实际执行：go mod verify、make fmt-check、make vet、make test-go、make test-race、make build。
- 新增测试使用本地 httptest/fake Transport，不访问第三方上游；DNS/拨号 timeout 使用 net.Error stub 进行确定性分类测试。
- 本会话容器 Go 只有 1.23.2，低于 go.mod 的最低版本，且无法直接 clone GitHub 仓库，因此没有在容器内重新跑 M1.1 源码；最终验证以 Actions 真实的 Go 1.26.x 和 1.27.x job 结果为准。
- 开发机 M1 benchmark 仍见 docs/benchmarks/2026-12-03-m1.md；不是 Android 性能数据。

## 5. 未完成事项与风险

1. 仓库 License 仍待维护者明确决定；没有擅自选 Apache-2.0，也没有迁移外部源码。
2. 低端 Android 实机性能尚未测量，设备矩阵型号/API/SoC/RAM 仍待登记；按 M2/M4/M5 分阶段采集。
3. gomobile 仅固定工具版本，没有真正生成/验证移动绑定。
4. Profile 仍为不透明 schema 版本 + []byte；匿名设备字段、持久化 allowlist、密钥保护留 M2 设计。
5. 尚无真实上游 API、匿名设备注册/激活、签名、目录、播放路线、DRM 或诊断链路。
6. 没有 AAR、XCFramework 或 Android UI。

## 6. 下一项工作：开始 M2（先读独立审核报告）

M1.1 已通过独立审核，详细结论见 [2026-12-03 M1.1 独立审核](reviews/2026-12-03-m1.1-review.md)。M2 可以开始，不需要再次从头审核 M1；新开发会话应先读取 [审核接力规则](REVIEW_PROCESS.md)。

M2 开工前必须纳入以下事项：
- 在 Transport 的 GoDoc 明确说明：默认 Client 的跨 Origin 重定向保护只适用于默认 Transport；注入的自定义 `*http.Client`/Transport 必须自行配置或承担重定向策略。
- `ProfileStore.Load` 的“调用方独立快照”契约改为 MUST；真实 Store 实现必须证明不会向调用方暴露内部可变切片。
- 对签名请求明确重定向策略。same-origin 并不等于签名仍然有效；尤其需要覆盖 POST 的 301/302/303/307/308 行为，不能在未重新签名时自动重放已签名请求。
- 在读取真实上游响应前设计最大响应体字节数，超限必须有稳定错误，不允许无界读入内存。
- 不把 `MaxConnsPerHost` 当作 HTTP/2 请求并发上限；如业务流程会并发发起多个请求，应在 Core 层设置有界 request concurrency / request budget。

建议 M2 先完成设备档案 schema 与 Store 安全契约，再实现设备注册/激活及一个最小 catalog 垂直切片；签名与目录接口按可验证小步迁移。不要提前实现 Playback/DRM（属于 M3）。

License 仍需维护者确认后，才能批量移植旧 SDK 或外部源码。


## 7. 独立审核归档与接力

- M1.1 独立审核记录：[docs/reviews/2026-12-03-m1.1-review.md](reviews/2026-12-03-m1.1-review.md)。
- 审核流程：[docs/REVIEW_PROCESS.md](REVIEW_PROCESS.md)。
- 审核结论：**PASS WITH CARRY-FORWARD**。未发现阻止 M1.1 通过的 P1/P0 缺陷；自定义 Transport 重定向责任、ProfileStore.Load 快照契约、签名请求同源跳转语义、HTTP/2 并发上限与响应体限额要在 M2 具体实现前明确。
- 被审核的代码版本：M1.1 功能/测试 commit `8265ae20083fd8c5dcf89112d474312139395b80`；审核开始时 main HEAD 为 `9f53e0919fe2c5e185ee73efa76e1b5cb01b1eff`。后续审核档案提交属于文档记录。
- CI 证据：[Go CI run #3](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47019082402)，对应代码 HEAD `8265ae2`，Go 1.26.x / 1.27.x 全部通过。

## 8. 开发与审核的接力方式

- 开发 GPT 按 ROADMAP 完成一个可验收里程碑，更新 HANDOFF 和证据。
- 独立审核 GPT 根据 REVIEW_PROCESS 检查具体 SHA，并保存审计报告。
- 修复者按报告逐项处理；审核者对修复后的新 SHA 定向复核。
- 不要求任何单一对话持续到项目完工；仓库中的 AGENTS、HANDOFF、ROADMAP 和 review archive 是跨对话唯一交接依据。

最后更新日期：2026-12-03（M1.1 独立审核通过；M2 获准开始，带后续落实事项）。
