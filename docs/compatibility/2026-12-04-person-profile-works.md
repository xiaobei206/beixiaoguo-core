# 兼容记录：Person / PersonWorks 公共主页与剧作列表

- 日期：2026-12-04
- 本项目 commit：随本次功能提交；CI 结果在后续 HANDOFF 中更新
- 外部仓库：xiaobei206/openhongguo（只读参考）
- 外部 ref：c38e6e063173845b3f65f8f294981a38d41321ba
- 检查日期：2026-12-04
- 状态：已实现；线上协议与实机未验证

## 1. 范围与证据

演员/角色主页此前尚未迁入 Core。本次参考固定 revision 的 `sdk/person.go`、`internal/protocol/request.go`、`internal/protocol/parse.go` 与 `internal/protocol/cursor.go`，观察到 profile GET 路径 `/reading/user/profile/get/v1/`，以及 works tabs/list 共用 POST 路径 `/novel/commentapi/user/profile/{userID}/v1`。首屏先查询设备实际暴露的“剧作”tab，再以服务端 cursor 读取 count=18 的作品列表。参考代码仅用于行为研究，未修改参考仓库、未引入运行依赖、未复制其 client/parser 实现。

## 2. 实现决策

新增独立 `PersonProtocol`，避免扩展 `CatalogExtrasProtocol` 破坏现有自定义适配器。Core 负责 profile 生命周期、签名、受限 HTTP、分页游标及用户绑定。游标使用 Core 自有 `pw1.` 编码，绑定 user ID 与已发现 tab，并限制服务端 cursor 长度与控制字符。返回的仅是公开 profile 和作品元数据，不包含凭据、播放 URL 或 key material。

首屏预算：PersonWorks 使用独立默认 5 次请求预算，覆盖首次注册、best-effort heartbeat、激活、tab 发现与作品列表；普通 operation 默认仍为 4 次。这个上限保持有界，且允许调用方显式覆盖。

## 3. 自动化测试

新增 `catalog_person_v103_test.go` 覆盖 request shape、GET/POST signer allowlist、profile/works parser、tab 发现、边界输入、分页与完整注册/激活/请求编排；mobile regression 覆盖 JSON envelope 与 profile 持续性。Fixture/httptest 只证明本地代码路径，不证明真实服务端接受请求。精确 SHA 的 CI 结果以 HANDOFF 为准。

## 4. 未完成验证与风险

真实服务端 envelope/字段仍可能变化；设备间 tab layout 有差异；尚未执行 live upstream、Android/iOS 实机及目标设备测试。独立 M2/M4 review、API freeze 和 License 审查仍开放。无新密钥或第三方运行依赖。回滚本次 PersonProtocol 与 mobile façade 变更即可，不影响已有接口。
