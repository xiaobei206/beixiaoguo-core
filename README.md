# Beixiaoguo Core

> A lightweight, cross-platform media protocol and playback core.

**Repository:** `xiaobei206/beixiaoguo-core`  
**Go Module:** `github.com/xiaobei206/beixiaoguo-core`  
**Status:** M1.1 independently reviewed and approved; M2 may begin with documented carry-forward items  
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

M1 的最小 Go Core 工程骨架已建立：公开 `Client`/`Options`/错误类型、可注入 `Transport` 与 `ProfileStore`、本地 fixture/fake 测试、Makefile、基准入口和 GitHub Actions 工作流。当前只交付工程边界，不代表已经实现匿名设备注册、真实上游协议、目录 API、播放解析或 DRM。

本阶段暂不包含 Android UI、AAR/XCFramework 绑定，也不迁移旧 SDK 的整套源码。GitHub Actions 已在 Go 1.26.x 与 1.27.x 上完成 M1.1 全部检查；低端 Android 实机性能基线按 M2/M4/M5 分阶段采集。详见 [M1.1 CI run](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47019082402) 与 [交接档案](docs/HANDOFF.md)。

## Quick start

```sh
go test ./...
make lint
make test
make test-race
make build
make bench
```

默认 HTTP Transport 使用 Go 标准库，连接池和请求超时有明确上限，并拒绝跨 Origin 自动重定向。Client 构造时不执行网络/存储 I/O，不启动后台 goroutine。Go 原生 API 与未来 gomobile 绑定 API 分离；边界见 [移动绑定设计](docs/MOBILE_BINDINGS.md)。ProfileStore 只定义持久化端口；真实设备档案字段和安全持久化策略留到 M2。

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
| [Project context](docs/PROJECT_CONTEXT.md) | Project history, maintainer intent, repository roles and decision boundaries |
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
| [Review start here](docs/REVIEW_START_HERE.md) | Mandatory context-recovery entry point for a new independent reviewer |
| [Review process](docs/REVIEW_PROCESS.md) | Review roles, authority, scope, evidence, severity and handoff rules |
| [Review checklists](docs/REVIEW_CHECKLISTS.md) | Risk-based and milestone-specific technical audit checklists |
| [Review report template](docs/REVIEW_REPORT_TEMPLATE.md) | Standard evidence-based review report structure |
| [Independent review prompt](docs/INDEPENDENT_REVIEW_PROMPT.md) | Copy-ready prompt for a new GPT to perform an independent milestone audit |
| [Review archive](docs/reviews/) | Auditable milestone review records |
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
