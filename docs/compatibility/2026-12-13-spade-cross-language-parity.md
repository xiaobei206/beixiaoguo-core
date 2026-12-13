# Spade 跨语言算术顺序与 Base64 兼容性

**日期：** 2026-12-13  
**范围：** `xiaobei206/beixiaoguo-core` 的 `internal/v103media/spade.go` 与对应回归测试。  
**参考源码：** [OpenHongguo `internal/drm/spade.go`](https://github.com/xiaobei206/openhongguo/blob/a2f0299e02a2a7a83d2a70de2ba3cff377d3c9a9/internal/drm/spade.go)，[对应测试](https://github.com/xiaobei206/openhongguo/blob/a2f0299e02a2a7a83d2a70de2ba3cff377d3c9a9/internal/drm/spade_test.go)，source SHA `a2f0299e02a2a7a83d2a70de2ba3cff377d3c9a9`.

## 观察结果与证据边界

- OpenHongguo 的参考向量来自 episode `7690261304497458201` / series `7690184933037329432`，输入 `nLwSxG6JI85zhT//c7AK4HauO+lzrg7TdZwO0XWrP+J0pDypqQ==`，预期小写密钥 hex 为 `1be760855c48a8c86000eeb8c5bb1010`、版本为 `1`。
- Go Core 原式 `len(raw) - marker + 0x2f` 在 Go 的有符号 `int` 中会先得到可表示的负中间值，再加偏移得到正确结果；现存参考向量测试也验证了 Go 路径。这不是声称 Go 已复现 Rust 的 `checked_sub` 运行时失败。
- Rust 端把同一个公式实现成先执行 checked subtraction，导致该向量 `len(raw)=37`、`marker=50` 时在加回 `0x2f` 之前提前下溢失败。因此需要避免同源移植问题再出现在其他语言实现里。

## 本次 Go 改动

- 将长度计算顺序明确为 `len(raw) + 0x2f - marker`，先加偏移、再减 marker，使表达式的操作顺序与修复后的 Rust 一致，并减少跨语言移植时对中间下溢行为的误读。
- 对公开参考向量显式断言输出为 32 个 hex 字符（AES-128 的 16 字节）及版本 `1`。
- 增加 CRLF 换行和非规范 Base64 padding-unused-bits 两组变体测试，确保 Go `StdEncoding` 的现有解码行为与参考兼容实现一致。
- 没有修改稳定参考仓库、公共 API、依赖或 DRM 解密/播放策略。

## 验证状态

- 自动化 Go CI、移动绑定 CI：本记录创建时尚待新提交的 GitHub Actions 实际结果；通过后在 HANDOFF 中按确切 SHA 与 run ID 更新。
- 真实上游播放与 Android/iOS 实机：本次没有执行，不能从参考向量或 CI 推断为已通过。
- 该修复范围可以通过同一公开向量和本地确定性测试复现；如后续更换 Base64 库，新增的变体测试应保留。
