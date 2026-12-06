# Beixiaoguo Core

**Current verification status:** exact code/test SHA, CI run IDs and conclusions, benchmark evidence, next tasks and pending acceptance gates are maintained in [docs/HANDOFF.md](docs/HANDOFF.md). The pinned compatibility target is OpenHongguo v1.0.7 at upstream source SHA `d4080728a1ee077ac776314e3a33b9d9b39b1146`. GitHub CI demonstrates source/build correctness for the recorded SHA; it is not live upstream, DRM/media, consumer-app or physical-device acceptance.

> A lightweight, cross-platform media protocol and playback core.

**Repository:** `xiaobei206/beixiaoguo-core`  
**Go Module:** `github.com/xiaobei206/beixiaoguo-core`  
**Status:** See [HANDOFF](docs/HANDOFF.md) for exact-SHA CI, artifact and gate evidence.

## Why this project exists

Beixiaoguo Core initially started from the verified **v1.0.3** baseline, confirmed by the owner on real Android and iOS devices. The current upstream compatibility target is **OpenHongguo v1.0.7** (released 2026-12-04). Core has absorbed parts of that progression but is not yet at full v1.0.7 parity; see the [v1.0.7 migration matrix](docs/compatibility/2026-12-05-openhongguo-v1.0.7-migration.md). OpenHongguo remains read-only.

The new project exists to:

- make protocol, signing, device lifecycle, playback resolution, DRM and diagnostics easier to understand and repair independently;
- keep the runtime lightweight enough for older Android devices;
- support Android and iOS from one platform-neutral core;
- incorporate externally observed compatibility fixes (including work studied from `lvguo-core`) through evidence, adapters and regression tests;
- let the new Android application evolve without affecting the existing stable applications.

## Current status

- **M1/M1.1:** Core engineering skeleton, boundaries and baseline workflow are established; M1.1 has a historical independent-review pass for its reviewed SHA.
- **M2:** Device lifecycle, signing/Transport boundaries and catalog APIs are implemented with bounded fixture tests. Series-season discovery now follows the pinned v1.0.7 plan → album → title-search/multi-detail fallback. Real upstream request/response acceptance, current-SHA independent review and older-device measurement remain open.
- **M3:** Playback routing, Dynamic/DASH parsing, bounded fallback/request budgets, MiniReel Passport registration/activation, isolated playback identity refresh, diagnostics and per-stream KeyMaterial ownership have substantial synthetic regression coverage. Real upstream acceptance, authorized DRM decryption, sustained media playback and current-SHA independent M3 review are not verified.
- **M4:** Mobile façade lifecycle/API parity was checked on baseline SHA `54db6f932325e565d480287be68e49768dba94d8`: 29 Android Client methods and 29 iOS MobileClient selectors match the identical public API snapshots. The activation compatibility correction and regression tests are at `296d0c3a13312f11c234faf355dbad5cdf31b93f`; exact-SHA Go CI [#47554678971](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47554678971) and Android+iOS bindings CI / paired verifier [#47554678924](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47554678924) passed. This is CI/API evidence, not live upstream or physical-device acceptance.
- **Earlier v1.0.7 search compatibility update:** source/test SHA `db31fed6ec88cf96be67dd55b45e11aa89251309` adds a bounded `selected_items` filter set to short-play catalog search and the additive mobile `SearchCatalogWithOptions(optionsJSON)` entry point without changing the existing `SearchCatalog` signature. Exact-SHA Go CI [#47574661534](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47574661534) and Android+iOS bindings CI / paired verifier [#47574661460](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47574661460) passed. This is fixture/build/provenance evidence, not live endpoint acceptance, generated-selector manual inspection or consumer-device acceptance.
- **Current Core source/test snapshot:** `c53e6d26a74bfe256f33e7f4e68ed7d7549d2404` fixes a pinned v1.0.7 `video_tab` parity gap: the V5 signer still receives a non-nil empty signing input (MD5(empty)), while signer-generated POST-only `Content-Type`, `Content-Encoding` and `x-ss-stub` are removed before the bodyless GET is sent. The RoundTripper regression verifies that V5 security headers remain and no request body or POST entity headers are transmitted. Existing Series Seasons fallback, signer AID/device/Medusa alignment, timestamp-pair replacement, mobile percent encoding, bounded search filters and series batching remain in this snapshot. Exact-SHA [Go CI #47610572601](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47610572601) and [Android+iOS bindings CI #47610572598](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47610572598), including paired artifact re-verification, completed successfully. This is CI/package evidence, not live-service or physical-device acceptance.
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
| [Historical v1.0.3 baseline](docs/BASELINE.md) | Initial real-device baseline; current target is v1.0.7 |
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
- Current stable reference release: https://github.com/xiaobei206/openhongguo/releases/tag/v1.0.7
- Historical initial baseline: https://github.com/xiaobei206/openhongguo/releases/tag/v1.0.3

## Working language

Project documentation, issue summaries, handoffs and user-facing explanations should primarily be in **Chinese**. Keep code identifiers, public API names, protocol fields and conventional commit messages in English where appropriate.

## Stable release readiness

Stable release packaging is intentionally gated. Review [M6 release readiness](docs/M6_RELEASE_READINESS.md), the [human acceptance manifest](docs/release/ACCEPTANCE.md), and the [consumer integration handoff](docs/M5_CONSUMER_INTEGRATION.md). The fail-closed preflight is `scripts/release-preflight.sh`; it validates the exact `RELEASE_SHA`, license/acceptance gates and Go checks, but never creates a tag or release. The manifest remains PENDING until the maintainer, independent reviews and final device acceptance provide evidence.
