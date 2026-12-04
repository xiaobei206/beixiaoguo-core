# Beixiaoguo Core

> **Current implementation snapshot (2026-12-04):** Latest code/test SHA: [5bccc4a37f0c04c67d8cadc3f34cacb41ab1ae06](https://github.com/xiaobei206/beixiaoguo-core/commit/5bccc4a37f0c04c67d8cadc3f34cacb41ab1ae06). This test-only increment adds a fake-transport path through the real Passport identity provider and V103 Dynamic route: encrypted registration responses are decrypted by the provider, a synthetic 110001 triggers one identity refresh, and the same Dynamic route succeeds with the new identity. It asserts identity query fields, signer headers, ROM version, request budget and unchanged catalog ProfileStore. No production source, public Go/mobile API, dependency or binding code changed. Exact-SHA Go CI [#47364996655](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47364996655) passed on Go 1.26.x and 1.27.x; Mobile CI [#47364996705](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47364996705) passed Android AAR, iOS XCFramework and artifact re-verification.

> Exact-SHA artifacts: Android AAR #15854928885 (13,042,227 bytes; SHA-256 863389984ae2e2acd16a9d0f2d61f0b9d636bf4994dae56e5a97f1de96636253) and iOS XCFramework #15856980304 (20,206,593 bytes; SHA-256 404c64170381b84e996ecf63732472bb55918409dacb345b4e62d0cfbdd50042). Verifier job #145153364933 downloaded both artifacts and checked manifests, exact source SHA/workflow ID, module sums, public API snapshots and third-party notices.

> The route test uses synthetic responses and a fake transport. It does not prove live Passport acceptance, real upstream 110001 causality, authorized DRM decryption, sustained media playback or physical-device behavior. Series secondary metadata (right text, subtitles, secondary rows, platform, age gate and counters) is already implemented in the shared single/batch parser with bounded synthetic tests; no redundant model was added. Root LICENSE, dependency/legal sign-off, independent M2/M3/M4 review, M5 consumer integration and owner acceptance remain open; no stable/production-ready claim. See [handoff](docs/HANDOFF.md), [roadmap](docs/ROADMAP.md), [MiniReel audit](docs/compatibility/2026-12-04-minireel-playback-identity-audit.md) and [M6 release readiness](docs/M6_RELEASE_READINESS.md).

> A lightweight, cross-platform media protocol and playback core.

**Repository:** `xiaobei206/beixiaoguo-core`  
**Go Module:** `github.com/xiaobei206/beixiaoguo-core`  
**Status:** Latest code/test SHA is `5bccc4a37f0c04c67d8cadc3f34cacb41ab1ae06`. Exact-SHA Go CI #47364996655 and Mobile CI #47364996705 completed/success; Android AAR, iOS XCFramework and artifact re-verification all passed.
**Primary consumer:** `xiaobei206/beixiaoguo-android`

Beixiaoguo Core is a new, independently designed SDK project. It is not a rename of the previous SDK and is not intended to copy another project's architecture. It will preserve verified protocol behavior where needed while creating a smaller, easier-to-repair, resource-conscious internal design.

## Why this project exists

The previous `openhongguo` SDK reached a verified stable point at **v1.0.3**. The owner has confirmed successful real-device playback on both Android and iOS. That release is the behavioral reference for the first generation of Beixiaoguo Core; it is not a codebase that should be casually destabilized.

The new project exists to:

- make protocol, signing, device lifecycle, playback resolution, DRM and diagnostics easier to understand and repair independently;
- keep the runtime lightweight enough for older Android devices;
- support Android and iOS from one platform-neutral core;
- incorporate externally observed compatibility fixes (including work studied from `lvguo-core`) through evidence, adapters and regression tests;
- let the new Android application evolve without affecting the existing stable applications.

## Current status

M1/M1.1 已完成，M1.1 独立审核通过。M2 的 Core 实现持续推进，包含 v1.0.3 搜索、作品详情/分集、系列批量详情、推荐、专辑/多季元数据，以及 `video_relate_book` 对应的 `CatalogNovel` 公共只读模型；底层仍由设备注册/激活、guest state、签名和请求预算保护。`7172b3b5c4483b16e27e53967f505f5157cb8027` 的 Go 双版本与 Android/iOS bindings/artifact re-verification CI 均通过。测试使用合成 fixture；没有真实红果线上请求/响应与当前设备验收证据，因此不能标记为 Protocol-Verified 或 Device-Verified。

M3 已有通用播放协调器、v1.0.3 route adapter、parser、codec fallback 与逐 Stream 的受保护状态模型；新增动态 DASH 视频/独立音轨解析、动态表示数量上限和 `buildPlayback` 音轨元数据保留回归。single/multi host、`rom_version`、`fallback_api` 恢复以及 ByteVC2/VVC 过滤有合成 fixture 和双版本 Go CI 证据。首轮 M3 审核整改曾对旧 SHA 获得 targeted review PASS WITH CARRY-FORWARD；该结论不自动覆盖当前 `main` 后续源码。线上签名接受、真实响应结构、媒体授权/DRM 播放链路及 Android/iOS 实机仍未验证。移动 façade 不向普通应用 JSON 导出 `KeyMaterial` 或派生内容密钥。

当前不要求开发过程依赖人工操作或设备测试；自动化测试、race、静态检查与双版本 CI 仍是每次代码切片的基本门槛。真实设备验证集中安排在开发阶段完成后一次性进行，期间所有未验证的协议/播放边界均明确标记。

本项目不修改稳定仓库 openhongguo，也不依赖 GPL-3.0 的 lvguo-core 运行。M4 的 `bindings/mobile` façade 与 Android AAR/iOS XCFramework 构建工作流已进入 `main`；最新主线精确 SHA 的双平台移动绑定 CI 结果见顶部状态与 [HANDOFF](docs/HANDOFF.md)。Android UI 集成与旧设备验收属于 M5/最终阶段，不能由绑定 CI 代替。

## Quick start

```sh
go test ./...
make lint
make test
make test-race
make build
make bench
```

默认 HTTP Transport 使用 Go 标准库，连接池、响应体大小、并发、单次操作请求数和请求/响应体 deadline 均有明确上限。签名、注册与激活请求不自动跟随重定向。Client 构造时不执行网络/存储 I/O，不启动后台 goroutine。M2 设备档案和协议边界见 [M2 协议与请求边界](docs/M2_PROTOCOL_BOUNDARIES.md)。Go 原生 API 与 `bindings/mobile` façade 严格分离；移动入口、profile JSON 生命周期和 M4 验收边界见 [移动绑定契约](docs/MOBILE_BINDINGS.md)。当前模块将固定 gomobile 工具与其间接构建依赖记录在 `go.mod`，避免只依赖 CI 临时修改。

## Engineering principles

1. **Compatibility before cleverness.** Preserve verified wire behavior unless evidence justifies changing it.
2. **Lightweight modular monolith.** Clear package boundaries, direct calls, small interfaces only where they earn their cost.
3. **Measure on old hardware.** Bound memory, cache size, concurrency, retries and background work. Do not guess performance from desktop CI.
4. **Own the architecture.** Learn from external fixes; do not blindly import external architecture or code.
5. **One source of truth.** Android and iOS bindings expose the same core models, errors and playback semantics.
6. **Tests before risky changes.** Every protocol or playback fix needs a reproducible test and a regression fixture where appropriate.
7. **No production-line coupling.** Do not modify or make the stable `openhongguo` repository depend on this project.

## Read these files first

| File | Purpose |
|---|---|
| [AGENTS.md](AGENTS.md) | Mandatory working rules for every human or AI contributor |
| [GPT handoff development prompt](docs/GPT_HANDOFF_PROMPT.md) | Full persistent instructions for Rotator-driven GPT review, development, commits and session handoff |
| [Project charter](docs/PROJECT_CHARTER.md) | Goals, scope, non-goals and constraints |
| [Architecture](docs/ARCHITECTURE.md) | Intended package boundaries and dependency rules |
| [Roadmap](docs/ROADMAP.md) | Milestones and acceptance gates |
| [Compatibility workflow](docs/COMPATIBILITY.md) | How to study and incorporate `lvguo-core` and other external fixes |
| [Dynamic playback migration record](docs/compatibility/2026-12-04-lvguo-dynamic-playback.md) | Concrete lvguo Dynamic request/parser/route/DRM guidance, linked to the implemented OpenHongguo reference |
| [Performance policy](docs/PERFORMANCE.md) | Older-device resource and measurement rules |
| [v1.0.3 baseline](docs/BASELINE.md) | Verified behavior that must not be accidentally lost |
| [Test strategy](docs/TESTING.md) | Unit, fixture, binding, CI and real-device validation |
| [Go toolchain](docs/TOOLCHAIN.md) | Minimum Go version, CI matrix and pinned gomobile tool |
| [Mobile binding boundary](docs/MOBILE_BINDINGS.md) | Separate Go-native API from future gomobile façade |
| [Benchmark records](docs/benchmarks/) | Development and physical-device measurement records |
| [Decision log](docs/DECISIONS.md) | Architectural decisions and why they were made |
| [Review process](docs/REVIEW_PROCESS.md) | Independent review workflow, evidence standards, milestone checklists and report template |
| [Independent review prompt](docs/INDEPENDENT_REVIEW_PROMPT.md) | Copy-ready prompt for a fresh GPT to audit a milestone |
| [Review archive](docs/reviews/) | Auditable milestone review records |
| [M2 protocol boundaries](docs/M2_PROTOCOL_BOUNDARIES.md) | Device, registration, signing, transport, catalog and resource contracts |
| [Handoff](docs/HANDOFF.md) | Current state and the exact next task for a new conversation |

## Non-goals

At the start, this project is **not**:

- a UI framework or a video player implementation;
- a media proxy, streaming relay or server deployment;
- a microservice system;
- a general-purpose plugin platform;
- a wholesale fork of `lvguo-core`;
- a reason to rewrite the stable `openhongguo` release line.

The core resolves catalog and playback data and exposes a stable platform-neutral API. The consuming app remains responsible for UI and player integration.

## Repository links

- New core: https://github.com/xiaobei206/beixiaoguo-core
- New Android app: https://github.com/xiaobei206/beixiaoguo-android
- Stable reference SDK: https://github.com/xiaobei206/openhongguo
- Stable reference release: https://github.com/xiaobei206/openhongguo/releases/tag/v1.0.3

## Working language

Project documentation, issue summaries, handoffs and user-facing explanations should primarily be in **Chinese**. Keep code identifiers, public API names, protocol fields and conventional commit messages in English where appropriate.

## Stable release readiness

Stable release packaging is intentionally gated. Review [M6 release readiness](docs/M6_RELEASE_READINESS.md), the [human acceptance manifest](docs/release/ACCEPTANCE.md), and the [consumer integration handoff](docs/M5_CONSUMER_INTEGRATION.md). The fail-closed preflight is `scripts/release-preflight.sh`; it validates the exact `RELEASE_SHA`, license/acceptance gates and Go checks, but never creates a tag or release. The manifest remains PENDING until the maintainer, independent reviews and final device acceptance provide evidence.
