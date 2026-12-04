# Go 工具链与移动绑定工具

最后核查：2026-12-04。

## Go Core

- Go Module：`github.com/xiaobei206/beixiaoguo-core`。
- `go.mod` 最低版本：`go 1.26.0`。
- Core CI 覆盖 Go `1.26.x` 与 `1.27.x`，用于依赖校验、格式、vet、普通测试、race 与 build。
- 运行时核心逻辑尽量使用 Go 标准库；`golang.org/x/mobile` 是 M4 绑定生成工具链所需的模块依赖，不应在核心协议/业务包中引入对移动平台的运行时调用。
- Go Core 的 CI 成功不能代替 AAR/XCFramework 的生成检查，也不能证明真实服务或实机播放兼容。

## gomobile

- 固定工具版本：`v0.0.0-20261202152028-1141fba19917`。
- 安装命令：`make install-gomobile`。
- 绑定目标仅为 `./bindings/mobile`，不得对仓库根包执行 `gomobile bind`。
- 项目必须在当前模块依赖图中解析 `golang.org/x/mobile/bind`。固定工具已登记在 `go.mod` 的 `tool` 块中，`go.mod` 显式记录 `x/mod`、`x/sync`、`x/tools` 间接依赖，配套 `go.sum` 一并提交到仓库。`make install-gomobile` 只做下载、模块校验、`go list golang.org/x/mobile/bind` 前置检查和二进制安装，不在构建时隐式修改依赖图。Android/iOS workflow 都调用这一目标，因此干净 checkout 可复现。
- Android 构建使用 Linux runner、Java 17、Android SDK 平台 35、NDK 27.2.12479018；目标为 ARMv7 与 ARM64。
- iOS 构建使用 macOS 15 runner 与 Go 1.27.4，目标为 iOS device/simulator XCFramework；需要验证实际 Xcode 工具链参与构建。
- `gomobile` 上游仍标注为实验性工具。工具安装成功不等于 API 签名可绑定、AAR/XCFramework 构建成功或可以直接集成到应用。

## CI 门禁

- Go CI：运行 `go mod verify`、`make fmt-check`、`make vet`、`make test-go`、`make test-race`、`make build`，矩阵为 Go 1.26.x / 1.27.x。release preflight 同样会先检查完整依赖许可证清单和公开 API 基线；任一不匹配都会在 Go 发行检查之前失败。最新完整 CI 证据绑定到 SHA `181395ff05d34bbd84f5cf51cbd61f0a2cb26f5c`。
- Mobile bindings CI：先准备并验证 13 项 Go module graph/license manifest，再分别生成 Android AAR 与 iOS XCFramework；产物包含 `BUILD-INFO.txt`、`GO-SUMS.txt`、`PUBLIC-API.txt`、`SHA256SUMS`，并校验 AAR ZIP 与 XCFramework `Info.plist`。
- 汇总任务 `verify-artifacts` 会重新下载两个 Actions artifact、逐项重验哈希、核对源码 SHA/运行编号、比较两端 Go module sums 和公开 API 快照。只有该 job 与两个平台生成 job 在同一次 run 成功时，才可把该 SHA 记为双平台构建验证通过。
- 代码更改后的最终状态必须以最新 workflow run 的实际 SHA、job 与步骤结果为准，不根据 workflow 文件存在与否推断成功。
- 自动化 CI 不访问真实第三方服务。真实线上协议、授权边界、Android/iOS 实机、旧设备资源和持续播放仍需另外记录与验收。

## 参考链接

- [Go Release History / Release Policy](https://go.dev/doc/devel/release)
- [Go Mobile module source](https://github.com/golang/mobile/blob/master/go.mod)
- [Go module tool dependencies](https://go.dev/doc/modules/managing-dependencies)
- [Pinned gomobile module version](https://pkg.go.dev/golang.org/x/mobile@v0.0.0-20261202152028-1141fba19917/cmd/gomobile)
