## Current verification snapshot — 2026-12-05

- **Code/test SHA:** 9bf57a37daa209d46578e43069c25bb9c5cce14b (current source/test commit; this status-only sync does not alter code or tests).
- **Compatibility target:** OpenHongguo v1.0.7 at pinned source commit d4080728a1ee077ac776314e3a33b9d9b39b1146; v1.0.3 remains a historical regression baseline.
- **Implemented in Core:** endpoint-specific signer-family routing; bounded api5→api3 fallback for Series detail, Series batch, ShortRank and Danmaku; narrowly scoped legacy POST fallback for Series detail/Batch; Danmaku time-window pagination with an opaque episode-bound cursor and Android/iOS JSON façade; staged atomic anonymous-profile replacement; at most one budget-reserved whole-playback recovery after a route-local MiniReel identity refresh/retry is rejected.
- **Exact-SHA Go CI** [run #47547480117](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47547480117) completed/success on this SHA. Go 1.26 job #145759274432 and Go 1.27 job #145759274720 passed formatting, vet, tests, race tests, package build, five-sample near-limit series-batch benchmark, heap-profile capture and evidence upload. Go 1.27 API baseline passed; Go 1.26 API baseline was intentionally skipped by matrix policy.
- **Exact-SHA Mobile bindings CI** [run #47547480122](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47547480122) completed/success on the same SHA: Android AAR job #145759370936, iOS device+simulator XCFramework job #145759370646, and paired artifact verifier #145759920800 passed. Artifacts: Android #15943687899; iOS #15944452077. The verifier checked checksums, source SHA and matching API snapshots/provenance. This proves CI packaging and artifact consistency, not consumer-app or physical-device acceptance.
- Whole-profile recovery is deliberately bounded: default playback request budget is 43 exchanges (at most two 21-exchange passes plus one registration); if fewer than 22 budget units remain, Core keeps the existing profile and returns the original playback failure rather than starting an incomplete replacement. Registration/validation/save failure preserves the old stored profile. Runtime caches are not mutated after Client.Close().
- No local Go command was run because the repository worktree/toolchain is not mounted in this session. No live upstream service acceptance, independent SignRequestV3 oracle, authorized media/DRM, consumer-app, low-resource or physical-device validation is claimed. No stable tag or Release was created.
- **Next executable task:** perform one bounded M2 parser close-out on remaining catalog parsers (rank rows, discover and complete-tree/RawMessage entry points); change code only for a reproducible compatibility or resource-bound defect. Then schedule independent M2/M3/M4 review against a fixed SHA.
- **PENDING external/review gates:** independent M2 carry-forward/M3/M4 review; independent SignRequestV3 oracle; live upstream and authorized media/DRM validation; low-resource Android and physical Android/iOS/TV acceptance; M5 consumer integration; root LICENSE/legal sign-off; explicit stable-release authorization. No tag/Release is authorized.


# Beixiaoguo Core

**前一轮审计基线（2026-12-05，历史快照）：** 前一轮开始时 `main` HEAD 为 `da4d1c0e3fa94974280aef1a5e660c4904743dbe`（仅文档提交，未改变代码/测试）；当前代码/测试 SHA 仍为 `3d0352d21ca58c444113554d37e921ced9e19bb4`，其 Go 与 Mobile CI 证据见下方。后续状态文档提交不改变该代码/测试 SHA。

**当前代码/测试 SHA：** [3d0352d21ca58c444113554d37e921ced9e19bb4](https://github.com/xiaobei206/beixiaoguo-core/commit/3d0352d21ca58c444113554d37e921ced9e19bb4)；本轮只增加 V3 签名边界回归测试和 gofmt 修正。
**前一轮开始时 main HEAD：** [da4d1c0e3fa94974280aef1a5e660c4904743dbe](https://github.com/xiaobei206/beixiaoguo-core/commit/da4d1c0e3fa94974280aef1a5e660c4904743dbe)；后续提交仅同步状态文档。
**精确 SHA CI：** Go CI [#47485048094](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485048094) 与 Mobile bindings CI [#47485047994](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47485047994) completed/success。Go 1.26 #145564641254、Go 1.27 #145564641377、Android AAR #145564641026、iOS XCFramework #145564641268、paired artifact verifier #145565151975 全部成功。
**双平台产物：** Android artifact #15917752871（13,046,728 bytes，下载 ZIP SHA-256 `0989ae153d9c7883715696fecb5810dafb2081ae9dd7d9417093ff9fdeb6127d`）；iOS artifact #15917901896（20,213,046 bytes，下载 ZIP SHA-256 `4ea0c96a2257e8239bbef996d94c8ac2db66c3468d74d8340708a36599c67a8c`）。Verifier PASS：清单、源码 SHA、workflow run、module sums 与 public API snapshot 一致。
**验证边界：** 本轮未运行本地 Go 工具链。CI/fixture 不证明真实上游、授权 DRM/媒体、持续播放或实体设备表现。根 LICENSE/legal、独立 M2/M3/M4 review、API freeze、M5、真实服务/授权媒体与实机验收仍 PENDING；不得创建 stable Release。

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
- **M2:** Device lifecycle, signing/Transport boundaries and multiple catalog APIs (search, detail/episodes, series metadata, discovery/ranking and related novel data) are implemented with bounded fixture tests. Real upstream request/response acceptance, full protocol evidence, current-SHA independent review and older-device measurement remain open.
- **M3:** Playback routing, Dynamic/DASH parsing, bounded fallback/request budgets, MiniReel Passport registration/activation, isolated playback identity refresh, diagnostics and per-stream KeyMaterial ownership have substantial synthetic regression coverage. Real upstream acceptance, authorized DRM decryption, sustained media playback and current-SHA independent M3 review are not verified.
- **M4:** Code/test SHA 33644d11077a4fa6a25bd1b6e8591cc66779ee5b passed Go 1.26/1.27, Android AAR, iOS XCFramework and paired artifact verification. This is not physical-device acceptance.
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
