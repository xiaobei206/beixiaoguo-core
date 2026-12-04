# Public API Freeze Notes

**Status: PRELIMINARY; `API_FREEZE` remains PENDING until independent review.**

## Committed compatibility baseline

`api-baselines/PUBLIC-API.txt` is the first public package listing captured from Android artifact #15790186125 produced at source SHA `86c0517f53cbee3f985d0f5379ea913d8b12e651` in Mobile CI run #47238916200. The same workflow re-downloaded both platform artifacts, verified their hashes, and proved their `PUBLIC-API.txt` files identical.

This snapshot is a regression tripwire, not an approval. A match means the package listing has not drifted from that captured build; it does not prove method-body compatibility or close the `API_FREEZE` gate. Independent review remains mandatory.

Go CI regenerates the snapshot with `GOOS=linux GOARCH=amd64 go doc` (on the Go 1.27.x job); Android and iOS packaging jobs compare their generated `build/PUBLIC-API.txt` against the same file before hashing/upload. The same checker is also invoked by `scripts/release-preflight.sh` after dependency inventory validation. A change fails Go CI and both mobile packaging jobs until a reviewer classifies the diff and intentionally updates the baseline with matching release notes and acceptance evidence. The release-preflight script also runs the same baseline checker before `go mod verify`, vet, tests, race tests or builds, so a changed API cannot pass the local release gate simply because ordinary Go tests still pass.

## Root catalog operations

The root `core.Client` exposes `GetSeriesBatch(ctx, seriesIDs)`, which accepts up to ten unique decimal series IDs, omits unavailable IDs, and returns available details in request order. It uses the dedicated signed multi-series endpoint and preserves the existing exported `SeriesProtocol` contract through an internal optional capability. Related catalog APIs include `GetSeriesRecommendations`, `GetSeriesSeasons`, and `GetCatalogAlbum`.

## Mobile binding facade

The Go CI test `TestMobileFacadePublicAPIBaseline` freezes all exported `mobile.Client` method names and exact Go signatures, plus the constructor signature.

| Export | Signature |
|---|---|
| `NewClient` | `func(string, string) (*Client, error)` |
| `Cancel` | `func(*Client)` |
| `CatalogAlbum` | `func(*Client, string) (string, error)` |
| `CatalogCategories` | `func(*Client, string) (string, error)` |
| `CatalogCategoryLanding` | `func(*Client, string, string, string, string) (string, error)` |
| `CatalogRankGroups` | `func(*Client) (string, error)` |
| `CatalogRankRows` | `func(*Client, string, int32) (string, error)` |
| `Close` | `func(*Client)` |
| `DiscoverCatalog` | `func(*Client, string, string) (string, error)` |
| `EnsureActiveDevice` | `func(*Client) (string, error)` |
| `GetSeriesDetail` | `func(*Client, string) (string, error)` |
| `HotSearch` | `func(*Client) (string, error)` |
| `NewReleases` | `func(*Client, string, string) (string, error)` |
| `Person` | `func(*Client, string) (string, error)` |
| `PersonWorks` | `func(*Client, string, string) (string, error)` |
| `ProfileJSON` | `func(*Client) string` |
| `ResetProfile` | `func(*Client) (string, error)` |
| `ResolvePlayback` | `func(*Client, string, string) (string, error)` |
| `SearchCatalog` | `func(*Client, string, string, int32) (string, error)` |
| `SearchCues` | `func(*Client) (string, error)` |
| `SearchSuggestions` | `func(*Client, string) (string, error)` |
| `SeriesBatch` | `func(*Client, string) (string, error)` |
| `SeriesRecommendations` | `func(*Client, string) (string, error)` |
| `SeriesSeasons` | `func(*Client, string) (string, error)` |
| `ShortFilter` | `func(*Client, string, string) (string, error)` |
| `ShortFilterPanel` | `func(*Client, string) (string, error)` |
| `SetOperationTimeoutMillis` | `func(*Client, int64) error` |
| `ShortRank` | `func(*Client, string, string, string) (string, error)` |

The existing `TestMobileFacadeExportedSignaturesUseOnlySupportedTypes` continues to reject gomobile-incompatible argument/result types and exported struct fields. The allowlist is deliberately strict: changing it must be a conscious compatibility decision accompanied by updating the consumer-app contract and release notes.

## Root Go API

The root package is a broader Go-native surface and is not fully frozen by the mobile allowlist. `V103CatalogProtocol` exposes separate `APIOrigin` and `DistributionOrigin` settings: the latter routes `/reading/distribution/` independently, although the pinned v1.0.3 production defaults currently share a host. Both Android and iOS binding artifacts contain `PUBLIC-API.txt`, generated from the exact build checkout with `GOOS=linux GOARCH=amd64 go doc` for the root package and mobile package, and included in `SHA256SUMS`. Pinning the documentation command's target platform avoids accidental export-list differences between the Linux and macOS builders.

For the first stable release, an independent reviewer must inspect this snapshot at the exact release-candidate SHA and record approval in `docs/release/ACCEPTANCE.md`. For later releases, compare the candidate snapshot with the last approved/released snapshot and explicitly classify each exported addition, removal, and signature change. An artifact existing, or the allowlist test passing, is not approval by itself.

## Release procedure

1. Download the Android and iOS artifacts generated from the same candidate SHA.
2. Verify every listed checksum and confirm `core_commit` and `workflow_run_id` in each `BUILD-INFO.txt`.
3. Compare the included `PUBLIC-API.txt` snapshots; the same API report should be produced by both workflows for the same SHA.
4. Review Go API documentation and consumer-app compatibility before changing `API_FREEZE=PENDING`.
5. Keep the gate pending if any exported changes or toolchain/API behavior remain unexplained.

## 2026-12-04 additive root API review: CatalogNovel

The series-detail compatibility change adds the exported root Go type `CatalogNovel` and the additive `CatalogSeriesDetail.Novel *CatalogNovel` field. The model contains only public related-book metadata: decimal book ID, title/short title, creation status, tags, read count, cover URL and its parsed expiry, and the first `ShowInEpisodeIndex` value. Missing status remains `-1` (unknown); absent/zero book IDs yield a nil pointer. Parsing accepts the source string/numeric encodings and enforces bounds on IDs, status, reads, tags, display index and HTTP(S) cover URL.

This is an additive root-package API change: no existing exported method, parameter, return type or interface method is removed or retyped. The mobile facade still serializes root results as JSON strings; no mobile method signature or gomobile allowlist entry changed. The public API baseline therefore adds only `type CatalogNovel struct{ ... }`.

The implementing review found no credential, cookie, playback URL, signing material or account-state field in this model. Cover expiry is derived from the public image URL `x-expires` query; no new network access or dependency is introduced. Both single-series and batch detail paths reuse the same parser, and synthetic fixtures cover numeric/string values, missing/zero IDs, default-unknown status, malformed IDs/status/read counts, negative display indices, and unsafe cover schemes.

**Review boundary:** this is an implementation-level compatibility review for the additive API baseline update, not an independent M2/M3/M4 review and not an API-freeze approval. `API_FREEZE` and all human acceptance declarations remain `PENDING` until an independent reviewer inspects the exact release candidate and the maintainer records sign-off in `docs/release/ACCEPTANCE.md`.

## 2026-12-04 additive root API review: series secondary metadata

The series-detail parity change adds the exported root Go model `CatalogSecondaryInfo` and additive fields on `CatalogSeriesDetail`: `RightText`, `Subtitles`, `SecondaryInfos`, `Platform`, `AgeGate`, `Heat`, `PlayCount`, `FollowCount`, and `DiggCount`. The secondary row keeps the raw upstream integer `data_type` as `Kind`, trimmed content as `Text`, and an opaque optional `Schema`; unknown future kinds are preserved instead of rejected or guessed. Empty subtitle/row text is filtered. Counter fields accept string/numeric wire encodings but must be nonnegative; platform/age gate, row/subtitle counts and text lengths are bounded.

No existing exported method, interface or mobile facade signature changes. The mobile façade still serializes series detail as JSON, so the new fields appear additively in its existing JSON output. No credential, cookie, device identity, playback URL, signature input or key material is exposed. This is an implementing-session compatibility review, not independent API freeze approval; `API_FREEZE` remains PENDING.
