# Beixiaoguo Core

**同步前 main HEAD：** [22c90aa702f3ebf5e555c88defa954568fafb56f](https://github.com/xiaobei206/beixiaoguo-core/commit/22c90aa702f3ebf5e555c88defa954568fafb56f)（后续为本轮文档-only 同步提交；代码/测试 SHA 不变）。
**当前代码/测试 SHA：** [177c297d91612a8ba4180a486f9fef4556ad866d](https://github.com/xiaobei206/beixiaoguo-core/commit/177c297d91612a8ba4180a486f9fef4556ad866d)，仅新增 Dynamic 响应体超限终止性测试。
- Go CI [47483479238](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47483479238) and Mobile bindings CI [47483479326](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47483479326) are not yet fully successful (Go CI #47483479238: in_progress; Mobile bindings CI #47483479326: in_progress).
**最近完整双平台产物复验 SHA：** [39a4764dc02c2df18df0cf48375560b2aa14603e](https://github.com/xiaobei206/beixiaoguo-core/commit/39a4764dc02c2df18df0cf48375560b2aa14603e)；Go CI #47483079737、Mobile CI #47483079727 与 verifier job #145558983800 success。Android artifact #15917187346（13,046,678 bytes），iOS artifact #15917485953（20,213,019 bytes）；这些产物不覆盖新的 `177c297`。
**验证边界：** 本轮未运行本地 Go 工具链；fixture/CI 不证明真实上游、获授权 DRM/媒体、持续播放或实体设备兼容。根 LICENSE、独立审核、API freeze、M5、真实上游与实机验收仍 PENDING；禁止创建 stable Release。

> A lightweight, cross-platform media protocol and playback core.

**Repository:** `xiaobei206/beixiaoguo-core`  
**Go Module:** `github.com/xiaobei206/beixiaoguo-core`  
**Status:** See [HANDOFF](docs/HANDOFF.md) for exact-SHA CI, artifact and gate evidence.

## Why this project exists

The previous `openhongguo` SDK reached a verified stable point at **v1.0.3**. The owner has confirmed successful real-device playback on both Android and iOS. That release is the behavioral reference for the first generation of Beixiaoguo Core; it is not a codebase that should be casually destabilized.

The new project exists to:

- make protocol, signing, device lifecycle, playback resolution, DRM and diagnostics easier to understand and repair independently;
- keep the runtime lightweight enough for older Android devices;
- support Android and iOS from one platform-neutral core;
- incorporate externally observed compatibility fixes (including work studied from `lvguo-core`) through evidence, adapters and regression tests;
- let the new Android application evolve without affecting the existing stable applications.

## Current status

- **M1/M1.1:** Core engineering skeleton, boundaries and baseline workflow are established; M1.1 has a historical independent-review pass for its reviewed SHA.
- **M2:** Device lifecycle, signing/Transport boundaries and multiple catalog APIs (search, detail/episodes, series metadata, discovery/ranking and related novel data) are implemented with bounded fixture tests. Real upstream request/response acceptance, full protocol evidence, current-SHA independent review and older-device measurement remain open.
- **M3:** Playback routing, Dynamic/DASH parsing, bounded fallback/request budgets, MiniReel Passport registration/activation, isolated playback identity refresh, diagnostics and per-stream KeyMaterial ownership have substantial synthetic regression coverage. Real upstream acceptance, authorized DRM decryption, sustained media playback and current-SHA independent M3 review are not verified.
- **M4:** The latest complete Android+iOS build and artifact re-verification checkpoint is code/test SHA 39a4764 (Android artifact #15917187346; iOS artifact #15917485953; verifier job #145558983800). It is not the newer 177c297 test SHA and does not count as physical-device acceptance.
- **M5/M6:** Consumer-app integration, Android/iOS/TV device acceptance, release/legal review and maintainer sign-off remain pending. No stable release is approved.

Use [HANDOFF](docs/HANDOFF.md) as the single current status source, [ROADMAP](docs/ROADMAP.md) for milestone scope, and [M6 Release Readiness](docs/M6_RELEASE_READINESS.md) for release gates. Historical CI successes apply only to the exact SHA recorded for them.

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
