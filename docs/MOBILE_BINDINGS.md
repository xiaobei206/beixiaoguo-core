# 移动端绑定 API 边界

## 目标

Go Core 的原生 API 与 Android/iOS 的跨语言 API 是两个不同契约。根包 `core` 服务 Go 调用方和内部实现；Android/iOS 只能依赖未来单独设计的移动 façade，不能把根包当前所有导出类型直接视作绑定 API。

## 绑定包位置

M4 才创建并构建：

```text
beixiaoguo-core
├── core（当前根包：Go 原生 API）
│   ├── Client
│   ├── Transport
│   └── ProfileStore
└── bindings/mobile（未来唯一 gomobile bind 目标）
    ├── 简化的跨平台 Client façade
    ├── 跨平台 DTO / enum / error code
    └── 对 core.Client 的内部适配
```

当前不创建空的 `bindings/mobile` 包，不添加 Android UI，不执行 AAR/XCFramework 构建。

## 边界约束

1. `gomobile bind` 的目标是 `bindings/mobile`，不是仓库根包；不要直接对 `.` 生成绑定。
2. Go Mobile 当前只支持 Go 类型的一个子集；被绑定包内所有导出符号都必须满足生成器支持的签名。因此 façade 中不暴露 `context.Context`、`*http.Request`、`*http.Response`、`Transport`、`ProfileStore` 等 Go 原生类型或带不兼容方法的接口。
3. façade 只暴露经绑定验证的基础类型与本包定义的简单 DTO。优先使用字符串、布尔值、有符号整数、浮点数、错误返回和字段受限的结构体；复杂请求/响应模型可用有版本的 JSON 字符串承载，只有确有需要时才使用 `[]byte`。
4. `[]byte` 在语言边界存在引用/可变性语义，不能假设绑定后自动获得深拷贝。敏感 Profile、签名和 KeyMaterial 的所有权、复制和生命周期必须在 façade 中显式定义。
5. Go 内部继续使用 `context.Context`、`Transport` 和 `ProfileStore`。移动包装层将平台调用转换为 core 调用，不把平台生命周期对象或平台 UI 类型带入核心。
6. Go、Kotlin、Swift 的错误码、空值、分页、字段语义和取消语义应保持一致。具体方法名、同步/异步调用形式和取消句柄在 M4 通过真实生成与平台集成测试确定；M1.1 不提前冻结它们。

## 验收门槛

M4 必须在真正的 Go 工具链、Android SDK/NDK 与 macOS/Xcode 环境中验证生成器限制。对 façade 执行 Android 与 iOS 绑定构建；证明 root Go API 的原生类型没有泄漏；测试字节切片所有权、错误映射、取消和资源释放。不能以此文档或工具安装成功代替 AAR/XCFramework 构建成功。

## 官方依据

- [Go Mobile gobind type restrictions](https://github.com/golang/mobile/blob/master/cmd/gobind/doc.go)：绑定包的导出符号构成跨语言接口，并列明受支持类型子集。
- [Go Wiki: Mobile](https://tip.golang.org/wiki/Mobile)：说明移动绑定限制和语言边界开销。
- [Go Mobile package documentation](https://pkg.go.dev/golang.org/x/mobile/cmd/gobind)：当前包文档入口。

本文件是边界设计，不表示已经生成移动绑定或已验证某个具体 façade 签名。
