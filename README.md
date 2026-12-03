# Beixiaoguo Core

> A lightweight, cross-platform media protocol and playback core.

**Repository:** `xiaobei206/beixiaoguo-core`  
**Go Module:** `github.com/xiaobei206/beixiaoguo-core`  
**Status:** M2/M3 Core adapters are implemented as fixture-backed slices; V5 host/ROM and fallback parse recovery fixes are committed to `main` (latest CI Run #99 passed both Go versions); independent review, real-upstream, physical-device, mobile-binding and release gates remain open. See [HANDOFF](docs/HANDOFF.md)  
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

M1/M1.1 已完成，M1.1 独立审核通过。M2 的 Core 实现已进入主线，包含 v1.0.3 搜索与作品详情、请求签名、匿名设备注册/激活、guest state 持久化与 heartbeat。相关自动化测试已有双 Go 版本 CI 记录；但没有真实红果线上请求/响应与当前设备验收证据，因此不能标记为 Protocol-Verified 或 Device-Verified。

M3 已实现通用播放协调器和 v1.0.3 适配：single/multi V5、video_tab、独立 Argus/Ladon Legacy 请求、原始播放模型解析、key_seed URL 解码及逐 Stream 的 Spade 内容密钥派生。2026-12-03 的协议复核又修正了 single/multi 主机必须使用 A、B→A 仅用于 video_tab，并补齐签名查询中的 `rom_version`；对应代码提交为 `e54b3c0`，格式修正为 `da341db`。此前基础适配 SHA `3bc093e` 已由 Actions Run #90 双版本全项通过；最新修复的 CI 状态与真实协议/设备验证状态以 [HANDOFF](docs/HANDOFF.md) 为准。补充的 fallback 端到端测试还通过 Core signer、Transport 和 `fallback_api` 回放了主响应解析失败后的完整备用请求链。测试仍使用本地合成 fixture 或固定向量，不访问真实服务，也不等于真实播放器完成解码。

当前不要求开发过程依赖人工操作或设备测试；自动化测试、race、静态检查与双版本 CI 仍是每次代码切片的基本门槛。真实设备验证集中安排在开发阶段完成后一次性进行，期间所有未验证的协议/播放边界均明确标记。

本项目不修改稳定仓库 openhongguo，也不依赖 GPL-3.0 的 lvguo-core 运行。Android UI、AAR/XCFramework 绑定仍属于后续阶段，不在当前 M3 Core 适配范围内。
## Quick start

```sh
go test ./...
make lint
make test
make test-race
make build
make bench
```

默认 HTTP Transport 使用 Go 标准库，连接池、响应体大小、并发、单次操作请求数和请求/响应体 deadline 均有明确上限。签名、注册与激活请求不自动跟随重定向。Client 构造时不执行网络/存储 I/O，不启动后台 goroutine。M2 设备档案和协议边界见 [M2 协议与请求边界](docs/M2_PROTOCOL_BOUNDARIES.md)。Go 原生 API 与未来 gomobile 绑定 API 分离；边界见 [移动绑定设计](docs/MOBILE_BINDINGS.md)。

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
| [Project charter](docs/PROJECT_CHARTER.md) | Goals, scope, non-goals and constraints |
| [Architecture](docs/ARCHITECTURE.md) | Intended package boundaries and dependency rules |
| [Roadmap](docs/ROADMAP.md) | Milestones and acceptance gates |
| [Compatibility workflow](docs/COMPATIBILITY.md) | How to study and incorporate `lvguo-core` and other external fixes |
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
