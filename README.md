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

M1 的最小 Go Core 工程骨架已建立：公开 `Client`/`Options`/错误类型、可注入 `Transport` 与 `ProfileStore`、本地 fixture/fake 测试、Makefile、基准入口和 GitHub Actions 工作流。当前 M2 第一版已实现设备档案与注册/激活生命周期编排、Transport/Signer 安全边界和 fixture-backed 目录搜索垂直切片。真实上游注册加密、签名家族及目录 endpoint adapter 仍待脱敏证据与真实设备联调；不能将本地 fixture 通过宣称为线上协议已打通。

本阶段暂不包含 Android UI、AAR/XCFramework 绑定，也不迁移旧 SDK 的整套源码。M2 初审的 1 项 P1/4 项 P2、第一轮复审的 3 项 P2、第二轮继续复审的 3 项 P2 均已完成开发整改。最新源码/测试 SHA `1e0bb19c847a6612a37b91c40e22d518a9df6864` 的 Go CI [run #44](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47059295472) 在 Go 1.26.x 和 1.27.x 的 go mod verify、gofmt、vet、test、race、build 全部通过。签名请求现在支持 nil Header、将空 Method 规范化为 GET、拒绝与 URL.Host 不同的 Request.Host 覆盖；设备档案注册 ID 必须是规范的非空成对值。该结果仍不代表真实上游协议或实机联调通过；真实服务联调、老设备性能测量、设备轮换策略确认和更广目录接口仍未完成。详见 [交接档案](docs/HANDOFF.md)、[第二轮复审报告](https://github.com/xiaobei206/beixiaoguo-core/blob/review/m2-rereview-2026-12-03/docs/reviews/2026-12-03-m2-rereview-followup.md) 与 [复审 PR #3](https://github.com/xiaobei206/beixiaoguo-core/pull/3)。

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
