# Beixiaoguo Core

> A lightweight, cross-platform media protocol and playback core.

**Repository:** `xiaobei206/beixiaoguo-core`  
**Go Module:** `github.com/xiaobei206/beixiaoguo-core`  
**Status:** M2 first fixture-backed vertical slice; two rounds of code-review findings have developer fixes and dual-version CI evidence; awaiting targeted independent re-review; real-upstream/device/full-scope gates remain open  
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

M1/M1.1 已完成，M1.1 独立审核通过。M2 第一版实现了设备档案、注册/激活生命周期编排、Transport/Signer 安全边界和 fixture-backed SearchCatalog。M2 第三轮修复集的独立定向复审结论为 **PASS WITH CARRY-FORWARD**，报告归档 PR [#4](https://github.com/xiaobei206/beixiaoguo-core/pull/4) 目前仍开放、尚未进入 main；完整 M2 仍未验收，真实注册加密、目录协议、实机联调、老设备资源测量和许可证边界决策仍待完成。

M3 第一版已新增 fixture-backed 播放协调与平台无关模型：固定 v1.0.3 四路线顺序、有限重试/请求预算、按路由签名家族、fallback 早停、codec 能力筛选、按 Stream 绑定 DRM envelope 以及脱敏诊断。它仍是 **Core orchestration/model slice**，并没有真实红果 route adapter、V5/Legacy parser/签名向量或 Spade 解包；当前 normalized DTO fixture 不代表真实上游响应。M3 第一版经独立审核报告判定 CHANGES REQUIRED（报告 target 为 `e3c624cdf3262473446c782707bc964786dfa4e2`）。报告中的 P1 Host authority 与 P2 预检错误码问题已在 `c7f1c3cd6f82d3bcd535a35297ce5c2bd4ebeafa` 修复；[Actions run #56](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47081407322) 的 Go 1.26.x/1.27.x 双矩阵全项通过。修复后的独立 targeted re-review 尚待完成，真实 Android/iOS 设备播放和解密仍为 Not Verified。详见 [HANDOFF](docs/HANDOFF.md)、[ROADMAP](docs/ROADMAP.md) 与 [M3 兼容研究记录](docs/compatibility/2026-12-03-playback-m3-research.md)。

本项目不修改稳定仓库 `openhongguo`，也不依赖 `lvguo-core` 运行。Android UI、AAR/XCFramework 绑定仍属于后续阶段，不在 M3 第一版范围内。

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
