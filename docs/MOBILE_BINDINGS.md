# 移动端绑定 API 契约

## 当前状态

M4 的第一版 `bindings/mobile` façade 已进入 `main`。它是 Android/iOS 共用的窄 API，不直接绑定仓库根包。当前暴露的入口为：

- `NewClient(deviceJSON, profileJSON)`：从设备描述创建客户端，或从应用保存的 profile JSON 恢复。
- `SearchCatalog(query, cursor, pageSize)`、`GetSeriesDetail(seriesID)`：目录查询。
- `EnsureActiveDevice()`：显式执行设备生命周期预检。
- `ResolvePlayback(episodeID, optionsJSON)`：返回播放模型、所选流元数据和诊断。
- `ProfileJSON()`、`ResetProfile()`：保存快照和用户显式重置匿名档案。
- `SetOperationTimeoutMillis()`、`Cancel()`、`Close()`：管理操作期限、取消和资源释放。

当前 `ResolvePlayback` 的返回值包含选中流的普通元数据和 protected 状态，但不会序列化或返回 `KeyMaterial` 或原始内容密钥。移动 façade 不提供导出派生内容密钥的 JSON API。后续若要接入受保护媒体，必须遵守内容提供方授权的 DRM/播放器集成契约，不把原始密钥作为普通应用数据暴露。

## 类型与所有权边界

1. gomobile 的目标始终是 `./bindings/mobile`，不是根包 `.`。根包仍使用 Go 原生 API。
2. façade 的导出签名只使用跨语言边界可表达的基础类型、简单数值、字符串和 `error`。不得导出 `context.Context`、HTTP Request/Response、`ProfileStore`、`Transport` 或根包的复杂依赖注入接口。
3. 复杂请求和响应使用有版本/有界的 JSON 字符串；不把任意 Core 对象树直接当作 Kotlin/Swift ABI。
4. `ProfileJSON()` 可能包含匿名安装 ID 和服务端 guest state。应用应在原子写入的加密或私有存储中保存，并在每次相关操作后按需快照；不得写入普通偏好项、分析事件、日志或崩溃报告。
5. 同一客户端实例由 façade 管理 operation timeout、取消句柄、关闭过程和档案存储。调用方应在应用生命周期结束时调用 `Close()`；关闭后不得继续复用。
6. `ResetProfile()` 是显式用户操作：会取消并等待进行中的操作，再丢弃当前档案。SDK 不自行轮换身份。重置前如需保留档案，应用必须先读取并安全持久化 `ProfileJSON()`。
7. 所有 JSON 输入必须校验长度、拒绝未知字段并验证字段语义。错误字符串是稳定的低细节标识，不应附带 URL、签名、设备标识或敏感协议正文。

## 构建命令

工具版本固定在根目录 `Makefile`：

- `make install-gomobile`：安装固定版本的 gomobile/gobind 工具。
- `make mobile-bind-android`：构建 ARMv7/ARM64 Android AAR。
- `make mobile-bind-ios`：构建 iOS XCFramework。

## M4 验收门槛

- Android AAR 与 iOS XCFramework 在各自受支持的 CI runner 上实际生成；只安装工具或通过 Go Core CI 不算绑定构建通过。
- 对 AAR 执行 `unzip -t`，确认 iOS XCFramework 含 `Info.plist`。
- 对新建、恢复、损坏和超大 profile JSON 做测试；验证 profile 快照所有权、显式重置、取消、超时与关闭后的行为。
- 检查绑定导出表，不允许不兼容的 Go 原生类型泄漏，也不允许 façade 返回 `KeyMaterial` 或原始内容密钥。
- 移动库必须能映射回明确的 Core commit。构建产物尚未由真实应用/设备验收前，M4 与 M5 状态不得混写。

## 依据

- [Go Mobile gobind type restrictions](https://github.com/golang/mobile/blob/master/cmd/gobind/doc.go)
- [Go Wiki: Mobile](https://tip.golang.org/wiki/Mobile)
- [Go module tool dependencies](https://go.dev/doc/modules/managing-dependencies)

## Android 生成 API 检查（run #14）

已从 Actions artifact `beixiaoguo-core-android-aar` 解包 `classes.jar` 并用 `javap -public` 检查 Java 层公开签名。此次产物的 `BUILD-INFO.txt` 记录 `core_commit=ba3a3cd8bc33889446e8704c07bd4cb43005ad70`、workflow run `47152013279`、Go `1.27.4`、gomobile `v0.0.0-20261202152028-1141fba19917`，目标为 Android ARMv7/ARM64、API 21。AAR ZIP、`BUILD-INFO.txt` 的 SHA-256 在 runner 与下载后都校验通过。

生成的 Java API（省略 gomobile 运行时代理方法）为：

```java
public abstract class com.xiaobei206.beixiaoguo.mobile.Mobile {
  public static native Client newClient(String deviceJSON, String profileJSON) throws Exception;
}

public final class com.xiaobei206.beixiaoguo.mobile.Client {
  public native void cancel();
  public native void close();
  public native String ensureActiveDevice() throws Exception;
  public native String getSeriesDetail(String seriesID) throws Exception;
  public native String profileJSON();
  public native String resetProfile() throws Exception;
  public native String resolvePlayback(String episodeID, String optionsJSON) throws Exception;
  public native String searchCatalog(String query, String cursor, int pageSize) throws Exception;
  public native void setOperationTimeoutMillis(long milliseconds) throws Exception;
}
```

在已核对的 AAR 中，没有 `DeriveSelectedContentKey`、`DeriveContentKey` 或 `KeyMaterial` 导出方法。Java 层将 Go `error` 映射为 `Exception`；应用必须处理异常，不要把 profile JSON 写入普通日志。该检查只针对 Android 当前 artifact；同一 SHA 的 iOS Obj-C 头文件仍需在 iOS job 成功后检查。
