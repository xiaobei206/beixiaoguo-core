# OpenHongguo v1.0.7 → Beixiaoguo Core compatibility matrix

- Review date: 2026-12-05
- Upstream target: OpenHongguo v1.0.7, source SHA `d4080728a1ee077ac776314e3a33b9d9b39b1146`
- Latest Core source/test SHA: `96c3e7b70f5493c4a1923e4f20a2903f9511fe6f`
- Exact-SHA Go CI: [run #47550815844](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47550815844), success; Go 1.26 #145769925068 and Go 1.27 #145769924674 passed.
- Exact-SHA Mobile bindings CI: [run #47550815806](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47550815806), success; Android #145769856211, iOS device+simulator #145769856320 and paired artifact verifier #145770857061 passed. Artifacts: Android #15944968717; iOS #15945254152.
- This matrix reflects source, fixtures and the recorded CI evidence only. It does not claim live service acceptance, protected-media/DRM acceptance, consumer-app integration or physical-device acceptance.

## 1. Current conclusion

Core has implemented the principal automatable v1.0.7 compatibility work reviewed so far: endpoint-specific signer-family routing; restricted V5 api5→api3 fallback for Series detail, Series batch, ShortRank and Danmaku; a narrow legacy POST fallback for Series detail/Batch; the Danmaku API and mobile JSON façade; safe atomic anonymous-profile replacement; and a one-shot, budget-bounded MiniReel whole-profile recovery. The mobile façade's exclusive ResetProfile/ReplaceDeviceProfile lifecycle now also participates in the common cancellation registry, so Cancel stops those operations and Close cancels and drains them.

The latest targeted M2 parser pass found and fixed an aggregate resource-bound gap in Search preflight: per-list series `video_detail.video_list` episode counts were capped, but aggregate fan-out across video entries/rows was not. Core now budgets this fan-out before typed decode, matching the regular parser's discriminator conditions. A 420-entry fixture is rejected at the aggregate limit before an unrelated typed-field error, while the exact 400-entry aggregate is accepted. The bounded close-out also inspected rank-groups/rank-rows, discover, hot-search, short-rank, series-batch, album, person/profile/works, recommendations, seasons, search extras, release-calendar and category preflight/parser paths. No further reproducible semantic or pre-allocation/aggregate-bound defect was found in this scoped inventory. Core-side M2 parser hardening is closed for these reviewed paths; independent M2 review remains pending.

This is not “fully accepted.” Independent SignRequestV3 oracle, real Passport/upstream acceptance, authorized media/DRM and continuous playback, independent M2/M3/M4 review, M5 consumer integration, low-resource and Android/iOS/TV device acceptance, and legal/release gates remain PENDING.

## 2. Feature matrix

| Area | v1.0.7 target behavior | Core current state (`96c3e7b`) | Remaining limit |
|---|---|---|---|
| Endpoint signer families | Per-endpoint legacy GET, legacy POST, Search Suggest mobile SignV3GET and Mobile V5 | Explicit endpoint/path-family dispatch; Series detail/Batch/ShortRank/Danmaku use Mobile V5; other endpoints retain their mapped legacy family | Source regression tests do not replace independent signing golden vectors or live-service acceptance |
| Series detail / Series batch | V5 query/header profile, restricted api5→api3 backup, eligible fallback to legacy POST | Bounded host fallback and narrow same-origin legacy POST fallback; each retry rebuilds/re-signs and shares operation context/budget | Custom origins must not jump to production backup; auth/rate-limit/cancel remain terminal |
| ShortRank | Mobile V5 with bounded api5→api3 backup | Implemented; no legacy POST fallback | Only mapped endpoint families use backup |
| Danmaku | V5, time-window paging, server cursor, duration fallback and host backup as appropriate | `Client.ListDanmaku`, bounded parser, episode-bound opaque cursor, duration cache/fallback, mobile JSON envelope and backup policy implemented | Authorized live data and consumer-side display remain unverified |
| Playback routes | Dynamic/Multi/VideoTab, VideoTab B→A, diagnostics and per-stream KeyMaterial | Implemented, preserving Core's no-scene Multi and VideoTab-first policy | Does not prove DRM decryption or player acceptance |
| MiniReel identity | Independent Passport identity, 2h cache, generation-aware refresh/same-route retry and limited shared-profile recovery | Independent identity/cache and route-local retry implemented; at most one staged shared-profile replacement then one bounded full resolve | Trigger requires a genuine route-local identity generation change followed by device rejection/final empty result; live 110001 causality unverified |
| Anonymous profile lifecycle | Retain old profile if replacement registration fails | `ReplaceDeviceProfile` registers/validates first and atomically saves; failures preserve old profile; success invalidates stale caches; mobile façade returns new `profile_json` | Consumer app must persist profile JSON in encrypted/private storage |
| Mobile exclusive-operation lifecycle | Cancel/Close must stop profile reset/replacement without leaving the client blocked | `ResetProfile` and `ReplaceDeviceProfile` now register their cancel handles with normal active calls; `Cancel` stops them and `Close` cancels then waits for cleanup. Blocking fake-store/server regressions cover cancellation and close | CI does not establish physical app lifecycle behaviour; consumer integration and device acceptance remain pending |
| Search parser resources | Bound nested result collections before typed object decode | Search preflight now separately caps rows, videos, nested cards and aggregate recognized-series episode fan-out; 420 rejected, 400 accepted; malformed typed fields cannot mask the aggregate-bound error | This was a scoped audit; it does not stand in for independent review of every parser |
| Rank / Discover parser resources | Bound nested rows/items and aggregate fan-out | Reviewed rank/discover preflight paths already apply per-collection/aggregate limits and depth/array checks; no new defect found in this pass | Do not infer that all parser entry points have exhaustive or independent sign-off |

## 3. Signer family and host policy

Signing is endpoint-specific; Core must not change every GET to SignV3 or every POST to one signing family.

| Endpoint family | Core signing behavior |
|---|---|
| Search / Discover / cell-change / SearchCue / HotSearch / NewReleases / classic rank / Person profile | Legacy GET |
| Search Suggest | Dedicated mobile SignV3GET allowlist |
| Series detail / Series batch / ShortRank / Danmaku | Mapped Mobile V5 builders and signer |
| Album detail / Person works / ShortFilter | Legacy POST |
| Playback Single / Dynamic / Multi / VideoTab | Endpoint-specific Mobile V5; Core retains its route order and VideoTab B→A policy |

V5 api5→api3 fallback only applies to explicitly mapped endpoints and the built-in production primary origin. Custom API origins and test hosts do not fall through to a production backup host. Host retries rebuild and re-sign requests using the same context and operation budget. Authentication, rate-limit, cancellation and non-eligible failures remain terminal. Series detail and Series batch have one additional narrow legacy POST fallback for empty 2xx, service code 101116, or HTTP 404/405, and that fallback stays on the configured origin.

## 4. Search aggregate preflight contract

Search preflight operates on bounded `json.RawMessage` collections before full typed decoding. In addition to row/video/nested-card bounds, it now accounts for nested `video_detail.video_list` fan-out when the series ID is valid/non-empty, a title exists in `video_detail.series_title` or outer `title`, and `episode_cnt` is zero or missing—the same conditions under which the typed parser decodes that list.

The aggregate episode counter shares the configured aggregate limit (400), while each nested list is independently capped at 20. A regression fixture spreads 21 recognized series entries across rows of 20 and 1, each with 20 episode entries: total fan-out 420 is rejected before unrelated typed fields are decoded. A 20×20 fixture verifies the exact 400-entry limit is accepted. The preflight reads discriminator-like string fields leniently so malformed typed values do not mask a resource-bound failure; the typed parser still reports those wire-type errors after preflight completes.

## 5. Safe shared-profile recovery

A playback resolve uses one shared request budget. Only after a route-local MiniReel identity refresh changes generation and the retry still fails with a device rejection (or final empty response) may Core attempt a shared-profile replacement. It registers a fresh anonymous identity first, validates required identifiers and profile size, then atomically saves the completed profile. Registration, validation, save failure or cancellation preserves the prior stored profile. After successful replacement, stale activation/MiniReel identity cache state is invalidated while the client is open; Core then makes at most one full bounded resolve retry.

The default budget is 43 exchanges: up to 21 in the first pass, one registration exchange and up to 21 in the next pass. If fewer than 22 budget units remain, Core does not start replacement. Concurrent failures compare profile generations to avoid duplicate registrations. Mobile `ReplaceDeviceProfile()` returns the committed snapshot for encrypted app-side persistence; `ResetProfile()` remains the explicit destructive reset.

## 6. Automated verification and external gates

For source/test SHA `96c3e7b70f5493c4a1923e4f20a2903f9511fe6f`:

- Go CI [#47550815844](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47550815844) completed/success. Go 1.26 job #145769925068 and Go 1.27 job #145769924674 passed module/license checks, formatting, vet, unit tests, race tests, package build, five-sample benchmarks, heap-profile capture and evidence upload. Go 1.27 public API baseline passed; Go 1.26 public API baseline was skipped by matrix policy. Benchmark/heap artifacts: Go 1.26 #15945308643; Go 1.27 #15945981796.
- Mobile bindings CI [#47550815806](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47550815806) completed/success: Android AAR #145769856211, iOS device+simulator XCFramework #145769856320 and paired artifact verifier #145770857061 all passed. Android artifact #15944968717 (SHA-256 `8de2b61d755c823384505f96011a5c53afe1fe3670d50e624750658145a00be9`); iOS artifact #15945254152 (SHA-256 `5e653f189595b35b41db55445c349673a94cc3cface13025eb5b7fdd4cdbf1ce`). The verifier checked SHA-256 manifests, the exact Core source SHA and workflow run, module sums, matching public API snapshots and third-party notices.
- A prior Go run #47550001501 for the intermediate source SHA `94935dd4bfee4c3b5f16487ed47936683a92ae55` was cancelled after the test-fixture cleanup commit; it is not counted as a pass. The final exact-SHA runs above cover `96c3e7b`.
- No local Go command was run because this session has no mounted repository worktree/toolchain. No live upstream acceptance, independent SignRequestV3 oracle, authorized DRM/media, consumer-app integration, low-resource measurements or physical-device tests are claimed.

Next executable work is another bounded source-to-upstream v1.0.7 parity audit, adding regression tests only for reproducible gaps, then hand off a fixed SHA for independent M2/M3/M4 review. M5 consumer integration, root LICENSE/legal sign-off, live authorized media/DRM, Android/iOS/TV acceptance and explicit release authorization remain PENDING. No stable tag or Release was created or authorized.
