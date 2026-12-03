# Go 工具链与移动绑定工具

最后核查：2026-12-03。

## Go Core

- Go Module：`github.com/xiaobei206/beixiaoguo-core`。
- `go.mod` 最低版本：`go 1.26.0`。
- CI 覆盖：Go `1.26.x` 与 `1.27.x`，均使用 `ubuntu-latest`。
- 选择依据：截至 2026-12-03，Go 最新稳定补丁为 1.27.4；Go 官方支持当前及前一个 major/minor 发布系列。移动工具 `golang.org/x/mobile` 当前上游 `go.mod` 的最低版本为 1.26.0，因此 Core 以 1.26.0 为兼容下限，避免在 M4 到来时被绑定工具链反向抬高版本。
- Core 只依赖 Go 标准库；`golang.org/x/mobile` 不加入 `go.mod`，避免把构建工具变成运行时依赖。

## gomobile

- 安装工具：`golang.org/x/mobile/cmd/gomobile`。
- 固定版本：`v0.0.0-20261202152028-1141fba19917`（2026-12-02 上游快照）。
- 安装命令：`make install-gomobile`。
- 上游项目仍标注为 experimental；不能将 gomobile 工具可安装等同于 AAR/XCFramework 构建已经通过。
- M1 只固定工具版本，不执行 Android/iOS 绑定。M4 必须分别在 Android SDK/NDK 与 macOS/Xcode 环境中验证，再将实际成功的绑定构建加入 CI。

## CI 说明

- Linux CI 只验证平台无关 Go Core：格式、`go mod verify`、`go vet`、单元/本地集成测试、race 和 build。
- macOS、Android SDK/NDK、Xcode 不属于 M1 的 CI 依赖；不能将本工作流描述为移动产物 CI。
- M1 工作流不访问真实第三方服务，HTTP 集成测试只监听本地 `httptest` server。

## 参考链接

- Go Release History / Release Policy: https://go.dev/doc/devel/release
- Go Mobile module source (`go.mod`): https://github.com/golang/mobile/blob/master/go.mod
- Pinned gomobile module version: https://pkg.go.dev/golang.org/x/mobile@v0.0.0-20261202152028-1141fba19917/cmd/gomobile
