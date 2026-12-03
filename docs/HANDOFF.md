# 会话交接档案（Handoff）

> 新对话请先阅读本文件及根目录 AGENTS.md。以下状态以 2026-12-03 本次 M1 提交和 GitHub Actions 实际结果为准；继续工作前仍须重新核查 main HEAD 与 CI。

## 1. 项目身份与当前状态

- 项目：Beixiaoguo Core
- 仓库：https://github.com/xiaobei206/beixiaoguo-core
- 主分支：main
- Go Module：github.com/xiaobei206/beixiaoguo-core
- 首个消费者：xiaobei206/beixiaoguo-android
- 稳定行为参考：xiaobei206/openhongguo Release v1.0.3
- **状态：M1 最小 Go Core 工程骨架与 CI 已实现并通过；低端 Android 实机性能基线仍未完成。当前暂停开发，等待独立架构审核，不要开始 M2。**

## 2. 本次 M1 Git 与 CI 证据

- M1 代码实现提交：[4aa2ba2bf34651ff763eeec2b975bf2276fa8d61](https://github.com/xiaobei206/beixiaoguo-core/commit/4aa2ba2bf34651ff763eeec2b975bf2276fa8d61)。
- CI 配置修正提交：[0e40d7343e5bd94e28c00d54bd50754c8736bd8d](https://github.com/xiaobei206/beixiaoguo-core/commit/0e40d7343e5bd94e28c00d54bd50754c8736bd8d)。此提交修正了最初工作流中的 jobs 键拼写与 permissions 缩进问题；后续审核以当前分支中的修正版为准。
- GitHub Actions：[Go CI run #2](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47017239015)，head SHA 为 0e40d7343e5bd94e28c00d54bd50754c8736bd8d，最终状态 completed / success。
- Go 1.26.x job：go mod verify、格式、vet、普通测试、race、build 全部成功。
- Go 1.27.x job：go mod verify、格式、vet、普通测试、race、build 全部成功。
- 工作流只覆盖平台无关 Go Core，不包含 Android AAR、iOS XCFramework 或移动端实机播放构建。
- 本次随后对 HANDOFF/README/ROADMAP 的 Markdown-only 更新被工作流 paths-ignore 有意忽略；没有改动上述 CI 已验证的 Go 源码或工作流。继续时可用 main 最新 SHA 核验这类文档提交。

## 3. 已实现的 M1 范围

### 工程与公开 API

- go.mod：模块路径正确，最低 Go 版本 1.26.0。
- 根包公开 Client、Options、Transport、ProfileStore、Profile 与稳定错误模型。
- Client.Do：请求 clone、context deadline、调用方取消、错误分类、response body 生命周期管理。
- Client.Close：释放默认 Transport 的 idle connections。
- LoadProfile / SaveProfile / DeleteProfile：调用注入的 ProfileStore。
- 默认 HTTP Transport 仅使用标准库 net/http；请求默认超时 15 秒，拨号与 TLS 握手 timeout 各 5 秒；连接池设置有界。
- CoreError 的错误字符串不直接输出底层 cause，底层原因仍可通过 Unwrap 用 errors.Is/As 检查。
- Profile 目前只是带 schema 版本及不透明载荷的最小边界；实际匿名设备字段、敏感数据白名单和持久化适配器留到 M2 设计。

### 测试与 CI

- 本地 fixture：testdata/transport/ok.json。
- client_test.go 覆盖本地 httptest server、fake Transport、ProfileStore fake CRUD、请求超时/取消、Transport 同时返回 response+error 时的 body 清理、输入校验及错误消息脱敏。
- Benchmark：Client 初始化与 fake Transport 请求。
- Makefile：test、test-go、test-race、lint、fmt-check、vet、build、bench、install-gomobile。
- 运行时没有第三方依赖；gomobile 仅固定为单独构建工具，不进入 Go Module 依赖。

## 4. 工具链与性能记录

- Go Module 最低版本：1.26.0。
- CI 矩阵：Go 1.26.x、1.27.x，ubuntu-latest。
- gomobile 工具固定版本：v0.0.0-20261202152028-1141fba19917；M1 没有生成移动绑定。
- 本地开发容器只有 Go 1.23.2。为执行本地 smoke test，临时将 go.mod 改为 1.23.0，测试后立即恢复为提交值 1.26.0；所以本地结果不能冒充 Go 1.26/1.27 测试。目标工具链测试已由前述真实 Actions run 成功证明。
- 本地实际通过：make lint、make test、make test-race、make build、make bench、go mod verify。
- 开发机 benchmark 数据：BenchmarkClientInitialization 963.0 ns/op、1,960 B/op、15 allocs/op；BenchmarkClientDoFakeTransport 801.8 ns/op、985 B/op、11 allocs/op。环境、限制见 [benchmark 记录](benchmarks/2026-12-03-m1.md)。
- 没有采集 RAM，也没有进行 Android ART/gomobile/AAR 或老设备实测；桌面数据不代表 Android 性能。

## 5. 本次文件变化

新增：
- .gitignore、.github/workflows/go.yml、Makefile、go.mod。
- client.go、client_test.go、errors.go、profile_store.go、transport.go。
- testdata/transport/ok.json。
- docs/TOOLCHAIN.md、docs/benchmarks/README.md、docs/benchmarks/2026-12-03-m1.md。

更新：
- README.md、docs/ARCHITECTURE.md、docs/DECISIONS.md、docs/PERFORMANCE.md、docs/ROADMAP.md、docs/TESTING.md。
- 本文件 docs/HANDOFF.md。

没有批量复制旧 SDK，没有更改 openhongguo、稳定开心果或新 Android 消费端仓库。

## 6. 未完成事项与风险

1. **低端 Android 性能基线未采集。** 尚无真实设备型号/API/SoC/RAM、启动/内存/CPU/请求资源数据；不得据此声称低端设备达标。
2. **License 仍待维护者确认。** 在确认前不批量迁移外部源码、不发布正式 Core SDK。
3. M1 没有设备档案具体 schema 和存储实现；这是有意留给 M2，需先设计密钥/隐私字段白名单。
4. 尚未实现真实上游 API、匿名设备注册/激活、签名、目录、播放路线、DRM 或诊断链路。
5. 没有 Android AAR、iOS XCFramework；没有 Android UI。
6. 需要独立架构审核确认公开 API、错误语义、Transport 生命周期、超时/取消行为、ProfileStore 契约、资源默认值和测试覆盖。

## 7. 下一项工作：等待独立架构审核

**当前不要进入 M2，也不要扩展业务功能。**

请独立审核者以当前 main 的实际代码为准，重点审查：
- M1 的模块边界是否足够小，是否有不必要抽象；
- Client API 是否适合将来 gomobile 映射，同时保持 Go 使用体验；
- Transport 的 context、redirect、response-body、timeout 与 Close 语义；
- ProfileStore 并发、原子写入、快照和敏感字段契约；
- 错误 code 稳定性与诊断信息脱敏；
- 老 Android 的默认连接池/超时设定是否需要设备实测后调整；
- CI 是否覆盖 M1 真正需要的最低门禁。

审核通过前只处理审核明确指出的 M1 缺陷。审核之后先补低端 Android 设备基线并关闭 M1 验收门禁，再由维护者明确授权开始 M2。

最后更新日期：2026-12-03（M1 实施、双版本 CI 通过；等待独立架构审核与老设备基线）。
