# 兼容记录：短剧筛选面板与结果分页

- 日期：2026-12-04
- Core 参考基线：本记录对应的开发提交见 `docs/HANDOFF.md` 顶部 current-session 项
- 外部仓库：`xiaobei206/openhongguo`（只读参考）
- 外部 revision：`c38e6e063173845b3f65f8f294981a38d41321ba`
- 参考位置：`sdk/rank.go`、`internal/protocol/request.go`、`internal/protocol/parse.go`、`internal/protocol/cursor.go`
- 状态：Core 与移动 façade 已实现并有本地 fixture/httptest 回归；当前线上服务与 Android/iOS 实机仍未验证。

## 1. 旧版可观察契约

固定 revision 的旧 SDK 将筛选拆成两个 POST 请求，均发往：

`/reading/distribution/category/landpage/v1/`

面板请求使用 `req_type=only_panel`，其 `req_scene` 为：
- 空 genre 或 `short_play`：`default`
- `comic_series`：`comic_series`
- `ai_series`：`ai_series`

旧版将 `/reading/distribution/` 配置为独立的 `DistributionOrigin`。固定 v1.0.3 revision 的默认值 `DistributionHost` 恰好等于 `APIHost`，但两者仍保持独立配置，以便普通片库 API 切换区域主机时不改变 distribution 路由。内容请求使用 `req_type=only_content`，在 JSON body 中发送八个筛选维度的 `select_items`，以及 `filter_ids`、`req_scene`、`offset`、`limit=18`、`session_id` 和 `need_selector_panel=false`。旧 parser 将面板数据映射为 selector rows，将内容数据映射为作品行。旧 cursor 保存 offset、已展示 series IDs、服务端 session 和 selections；续页时旧 SDK 会把已展示 IDs 放入 `filter_ids`，并拒绝把 cursor 用到另一组筛选条件。旧 SDK 文档注明其跨页去重行为曾于 2026-10-24 实测；该历史说明不是本轮重新执行的线上验证。

## 2. Core 实现边界

Core 使用独立 `ShortFilterProtocol`，由 `V103CatalogProtocol` 构造请求和解析响应；`V103CatalogProtocol.DistributionOrigin` 与 `APIOrigin` 分开配置，空值时各自使用对应的 v1.0.3 默认 origin（当前默认 host 相同）。Client 统一拥有匿名设备生命周期、签名、Transport、请求预算、超时/取消与响应体上限；protocol adapter 不执行 I/O。移动层只暴露 JSON 字符串和不透明 cursor，不把 Go 的 map/自定义复杂类型直接作为 gomobile ABI。

Core cursor 使用自己的 `sf1.` 前缀，不与旧 SDK `s1.` token 互通；它绑定筛选集合、offset、服务端 session 与已显示的 series IDs。首屏空结果遵循旧 SDK 的内容不可用语义。若响应声称 `has_more=true` 却没有作品，Core 返回 protocol error，而不是暴露一个无法安全续接的页面；旧 SDK 的 `nextShortCursor` 在无作品时只返回空 cursor、但保留服务端 `HasMore`，Core 在此处采用更严格的 fail-closed 行为。所有 selection key、值数量、值长度、行数、选项数、单页作品数、series ID、session 与 cursor 长度均设有上限。

本轮补强了 panel 选项空白规范化、单页重复 series ID 拒绝、cursor 历史重复 ID 拒绝，以及 Mobile façade 对多段 JSON / null 输入的拒绝；移动 façade 的 httptest 覆盖了面板、首屏、cursor 续页和 profile JSON 连续性。

## 3. 验证边界

- Go 单测与 httptest 使用合成响应，不是线上抓包，也不证明服务端当前仍接受相同 schema。
- Mobile façade 测试验证 Go ABI 包装、JSON envelope、首屏/续页参数和 profile 持续性，不替代 Android/iOS 实机或电视端验收。
- 精确提交的 Go/Mobile CI 状态以 HANDOFF 记录的 GitHub Actions run 和 job 为准。
- 该迁移未修改 `openhongguo`、未引入运行依赖、未新增第三方代码复制。
- 当前 SHA 的独立 M2 review、线上协议验证和实机验收仍然开放；该兼容记录不构成阶段通过。
