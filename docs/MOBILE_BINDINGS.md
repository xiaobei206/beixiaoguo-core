# 移动端绑定 API 契约

## 当前状态

M4 的 `bindings/mobile` 是 Android/iOS 共用的窄 API。以下是当前 `Client` 对外提供的业务入口（Go 签名以源代码及生成的 API snapshot 为准）。

### 客户端与匿名档案生命周期

- `NewClient(deviceJSON, profileJSON)`：从设备描述创建客户端，或从应用保存的 profile JSON 恢复。
- `EnsureActiveDevice()`：显式执行匿名设备注册/激活预检。
- `ProfileJSON()`：读取当前匿名档案快照；应用应在相关操作后按需持久化。
- `ReplaceDeviceProfile()`：先注册并验证新的匿名身份，再原子提交 profile；失败时保留旧档案，成功后返回新的 `profile_json`。
- `ResetProfile()`：用户显式执行的破坏性档案重置；它与失败安全的身份替换不同。
- `SetOperationTimeoutMillis(milliseconds)`：设置每次移动端操作的总期限，范围为 1,000–300,000 毫秒。
- `Cancel()`：取消该 Client 当前正在运行的所有操作，可从另一个平台线程调用；也包括独占运行的 `ResetProfile()` / `ReplaceDeviceProfile()`。
- `Close()`：取消进行中的操作，等待清理完成，关闭空闲连接并释放内存档案；需要保存状态时应先读取 `ProfileJSON()`。

### 搜索、发现、榜单与分类

- `SearchCatalog(query, cursor, pageSize)`：加载一页目录搜索结果。
- `SearchCatalogWithOptions(optionsJSON)`：用有界 JSON 配置短剧综合搜索页（`tab_type=11`），字段为 `query`、`cursor`、`page_size` 和可选 `filters`。过滤值支持 `content_type_short_play`、`content_type_dynamic_comic`、`content_type_ai_dynamic_comic`、`content_type_long_video`、`search_range_unread`；重复过滤值按首次出现顺序去重。
- `SearchSuggestions(prefix)`、`SearchCues()`：搜索联想与搜索框提示词。
- `HotSearch()`：加载公开搜索落地页数据。
- `DiscoverCatalog(channel, cursor)`：加载发现页；续页时原样传回 Core cursor。
- `CatalogRankGroups()`、`CatalogRankRows(cellID, offset)`：经典榜单分类与分页榜单条目。
- `ShortRank(content, board, cursor)`：短剧榜单分页。
- `NewReleases(date, cursor)`：指定日期的上新日历分页。
- `CatalogCategories(categoryID)`、`CatalogCategoryLanding(categoryID, tab, filtersJSON, cursor)`：小说分类标签、筛选项与分页列表。

### 作品、专辑、人物与短剧筛选

- `GetSeriesDetail(seriesID)`、`SeriesBatch(seriesIDsJSON)`：作品详情及有界批量详情。
- `CatalogAlbum(albumID)`：多季专辑元数据。
- `SeriesRecommendations(seriesID)`、`SeriesSeasons(seriesID)`：详情页相关推荐及系列剧分季。
- `Person(userID)`、`PersonWorks(userID, cursor)`：公开人物资料及作品分页。
- `ShortFilterPanel(genre)`、`ShortFilter(selectionsJSON, cursor)`：短剧筛选面板及结果分页。

### 弹幕与播放

- `ListDanmaku(seriesID, episodeID, cursor, startMS, pageSize)`：读取一段时间窗口的弹幕；续页时原样传回 cursor，新的 seek 才传非零 `startMS`。
- `ResolvePlayback(episodeID, optionsJSON)`：返回播放模型、所选流元数据和诊断，不暴露内容密钥。

需要跨语言边界的复杂请求/响应均使用有界 JSON 字符串。分页 cursor 是不透明 Core token，消费者不得自行解析或修改。返回值中的 `profile_json` 只应写入加密/私有应用存储；不要写入普通偏好项、日志、分析事件或崩溃报告。

**独占档案操作的取消语义：** `ResetProfile()` 和 `ReplaceDeviceProfile()` 启动时会取消并排空先前的普通操作，并在执行期间拒绝新的普通操作。它们自身也参与同一活动操作注册表，因此后续 `Cancel()` 可以中止其上下文，`Close()` 会取消并等待其完成清理；不应将 `Close()` 当作后台任务或无期限等待机制。

当前 `ResolvePlayback` 的返回值包含选中流的普通元数据和 protected 状态，但不会序列化或返回 `KeyMaterial` 或原始内容密钥。移动 façade 不提供导出派生内容密钥的 JSON API。后续若要接入受保护媒体，必须遵守内容提供方授权的 DRM/播放器集成契约，不把原始密钥作为普通应用数据暴露。

ReplaceDeviceProfile() 与 ResetProfile() 语义不同：前者是失败安全的 staged registration + atomic replacement，不能先删除旧档案再尝试注册。成功返回的 JSON envelope 含 data.replaced=true 和提交后的 profile_json；应用必须把 profile JSON 写入加密或私有存储。该 Core 功能不意味着上游已接受新身份，也不替代真实 app/device 验收。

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

## Android/iOS 生成 API 检查（Mobile bindings run #17）

Actions [Mobile bindings run #17](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47153810356) 在精确 SHA `b4b9d4907ff60a671a2a4f39120f232b61ffb6f0` 上成功完成 Android 和 iOS 两个 job。对应 [Android AAR artifact](https://api.github.com/repos/xiaobei206/beixiaoguo-core/actions/artifacts/15750226710/zip) 与 [iOS XCFramework artifact](https://api.github.com/repos/xiaobei206/beixiaoguo-core/actions/artifacts/15749369850/zip) 均未过期。两份 `BUILD-INFO.txt` 记录同一 core SHA 与 workflow run ID `47153810356`，绑定工具版本均为 `v0.0.0-20261202152028-1141fba19917`。Android runner Go 为 `go1.27.4 linux/amd64`，目标是 ARMv7/ARM64、Android API 21；iOS runner Go 为 `go1.27.4 darwin/arm64`，产物包含 iOS ARM64 device 与 ARM64/x86_64 simulator，iOS minimum version 13.0。

我下载了两个 Actions artifact，并分别在下载后重新执行 SHA-256 manifest 校验。AAR archive、XCFramework `Info.plist`、framework binary、headers、module map、`BUILD-INFO.txt` 与 `GO-SUMS.txt` 均通过对应 checksum；两端 artifact 的 `GO-SUMS.txt` 与仓库提交的 `go.sum` 内容逐字节一致。Android AAR 的 `classes.jar` 使用 `javap -public` 检查；iOS 使用 `Mobile.objc.h` 的公开头文件检查。

### Android 公开 Java API

省略 gomobile 运行时代理方法后，当前绑定暴露的业务接口为：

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

### iOS 公开 Objective-C API

从 `ios-arm64/BeixiaoguoCore.framework/Headers/Mobile.objc.h` 核实到的业务 selectors 为：

```objc
@interface MobileClient : NSObject
- (nullable instancetype)init:(NSString * _Nullable)deviceJSON
                  profileJSON:(NSString * _Nullable)profileJSON;
- (void)cancel;
- (void)close;
- (NSString * _Nonnull)ensureActiveDevice:(NSError * _Nullable * _Nullable)error;
- (NSString * _Nonnull)getSeriesDetail:(NSString * _Nullable)seriesID
                                  error:(NSError * _Nullable * _Nullable)error;
- (NSString * _Nonnull)profileJSON;
- (NSString * _Nonnull)resetProfile:(NSError * _Nullable * _Nullable)error;
- (NSString * _Nonnull)resolvePlayback:(NSString * _Nullable)episodeID
                           optionsJSON:(NSString * _Nullable)optionsJSON
                                 error:(NSError * _Nullable * _Nullable)error;
- (NSString * _Nonnull)searchCatalog:(NSString * _Nullable)query
                              cursor:(NSString * _Nullable)cursor
                            pageSize:(int32_t)pageSize
                               error:(NSError * _Nullable * _Nullable)error;
- (BOOL)setOperationTimeoutMillis:(int64_t)milliseconds
                            error:(NSError * _Nullable * _Nullable)error;
@end

FOUNDATION_EXPORT MobileClient * _Nullable MobileNewClient(
  NSString * _Nullable deviceJSON,
  NSString * _Nullable profileJSON,
  NSError * _Nullable * _Nullable error);
```

两端的公开接口均未出现 `DeriveSelectedContentKey`、`DeriveContentKey`、`SelectedContentKey` 或 `KeyMaterial` 导出方法。Go 的 `error` 在 Java 侧映射为 `Exception`，Objective-C 侧映射为 `NSError **`。这证明移动 ABI 形状和密钥边界符合当前 façade 契约，不证明真实上游服务或播放器能成功播放受保护媒体。

### 当前验收结论

- **绑定构建：** 当前 SHA `b4b9d49` 的 Android AAR 与 iOS XCFramework 生成、结构检查、构建来源与 SHA-256 校验均通过。
- **Go Core：** [Go CI run #133](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47153810325) 对相同 SHA 的 Go 1.26.x/1.27.x 测试、race、vet、build 均通过。
- **仍开放：** 独立 M4 targeted review、真实 Android/iOS app integration、实机生命周期、低端设备资源测量和最终授权播放验证。CI 构建成功不应把这些项目一起标为完成。
## 最新绑定状态（2026-12-04）

- SHA `d0aa79490a940cd95f6b29212a90bc33c7250a6c` 的 [Mobile bindings run #23](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47156742669)：Android AAR 成功生成并上传；下载后 `BUILD-INFO.txt`、`GO-SUMS.txt`、`SHA256SUMS` 全部复验通过，build info 对应同一 Core SHA/run。
- iOS attempt 1 被取消，已单独重跑，当前 job `144492824528` queued。只有该 job 成功、产物下载后校验通过，才可把最新 SHA 的 iOS 绑定标记为通过。
- 上文 run #17 的双平台 API 签名 inspection 与 hash 校验仍是此前 SHA `b4b9d49` 的有效证据，不自动覆盖 `d0aa794`；本次源代码增量集中在播放 parser 与其 Go tests，没有修改移动 façade API。

## 2026-12-04 binding checkpoint

Source SHA: `dfec7ff11d29202cdba32b60d6fdd8166a2f5563`

- Go CI: [run 47184536217](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47184536217) — PASS on the exact source SHA.
- Android/iOS bindings: [run 47184536037](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47184536037) — PASS on the exact source SHA.
- Exported catalog façade additions: `SearchSuggestions(prefix)`, `SearchCues()`, `HotSearch()`, and `ShortRank(content, board, cursor)`.
- The mobile methods preserve the existing JSON result plus updated `profile_json` envelope.

The workflow checks that Android AAR and iOS XCFramework artifacts can be generated and archived. It does not replace linking these artifacts into the consumer applications, runtime testing on Android/iOS devices, or validating real upstream responses. Do not mark app integration or manual device testing complete based on this CI alone.


## Current source SHA sign_v3 checkpoint (2026-12-04)

- Source/test SHA: `7d214ffba6985b33f39041a9a9dbaaa4557e1cb4`.
- Go CI [run #47191051962](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47191051962): Go 1.26.x / 1.27.x success.
- Mobile bindings run [#47191051491](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47191051491): Android AAR job success; artifact #15768442236. iOS job #144556562364 was queued at the time this was written.
- The generic signer implementation is internal Go code and does not change the mobile façade's exported method signatures. The prior SHA's dual-platform success does not automatically cover this source SHA.
