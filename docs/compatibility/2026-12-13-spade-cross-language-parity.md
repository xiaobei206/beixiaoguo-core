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

- **Source/test SHA：** `912095716ce820cd3fe2c75c4c203aa230667b2e`.
- **Exact-SHA Go CI：** [run #49092838305](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/49092838305), completed/success. Go 1.26 job #151013043581 and Go 1.27 job #151013043821 passed formatting, vet, full tests, race tests, package builds, parser benchmark, heap-profile capture and evidence upload.
- **Exact-SHA Mobile bindings CI：** [run #49092838320](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/49092838320), completed/success. Android AAR job #151013043732 and iOS device+simulator XCFramework job #151013043906 passed; paired artifact verifier #151013669024 also passed checksum, source-SHA and matching API-snapshot checks. Android artifact #16667705517 (13,406,218 bytes), iOS artifact #16667396509 (20,766,567 bytes).
- **Validation boundary:** These results prove the deterministic source/tests and the exact-source mobile artifacts build and verify; they do not prove any live encrypted stream decrypts or plays. Physical Android/iOS playback was not run in this task.
- Keep the live-vector and CRLF/non-canonical-padding tests if the Base64 library is ever replaced.
