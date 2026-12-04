# Series batch, recommendations and album detail compatibility

**Date:** 2026-12-04  
**Read-only protocol reference:** `xiaobei206/openhongguo@f64f149b4a8dbd46f74a6879d52d14c3ebf207ba` (source snapshot reviewed for the v1.0.6-era protocol; repository LICENSE is Apache-2.0). No upstream files were modified.

## Upstream wire observations

The pinned reference implements batch detail with POST `/novel/player/multi_video_detail/player/v1`. Its JSON body includes comma-separated `series_id`, `dr_scene=player`, and the observed `biz_param` fields (`detail_page_version=0`, `need_all_video_definition=false`, `need_mp4_align=false`, `source=7`, `use_os_player=false`, `use_server_dns=false`). The response data is keyed by series ID and each value carries a `video_data` object. Missing requested IDs are omitted.

Series recommendations use GET `/reading/bookapi/plan/v1/` with `book_id`, `from=select_panel_recommend`, `scene=10`, a per-request UUIDv4 `session_uuid`, and `user_is_login=0`. The parser prefers the `show_type=160` related-video cell and falls back to the first non-empty cell for anonymous-device variants.

Album details use POST `/novel/player/album_detail/v1/` with `album_id`, `biz_param.video_platform=3`, `need_video_detail_info=true`, and empty `series_ids`. The nested `data.album_data` may be an object or JSON string; `series_list` is preferred over `video_list`.

## Core implementation

- `GetSeriesBatch` accepts at most ten IDs, removes duplicate input IDs, returns only available rows in input order, and uses the ID-keyed batch endpoint. `GetSeriesSeasons` is implemented through a separate bounded series-season capability. Batch and single-detail operations share the same V1.0.3 series parser; main commit `9a0da65342119d544f23885697180c9216a1a6f7` exposes `is_multi_season`, `season_index`, `related_album_id`, and `related_novel_book_id` for both result shapes. Numeric/string ID and season-index encodings are accepted, zero relationship sentinels normalize to empty, and invalid IDs/out-of-range indexes are rejected. The new batch operation does not broaden the exported `SeriesProtocol` interface.

- `GetSeriesBatch` accepts at most ten IDs, removes duplicate input IDs, returns only available rows in input order, and uses the ID-keyed batch endpoint.
- `GetSeriesRecommendations` and `GetCatalogAlbum` expose related-work and multi-season catalog data.
- All three operations pass through Core device activation, request budgets, bounded response reads, signing and strict route allowlisting. New adapter abilities use unexported optional capability interfaces; the exported `SeriesProtocol` and `CatalogExtrasProtocol` interfaces are unchanged.
- Mobile JSON-only methods are `SeriesBatch`, `SeriesRecommendations`, and `CatalogAlbum`.
- Batch/parser tests cover string/numeric IDs, nested video detail objects, missing response IDs, input de-duplication/order, invalid payloads, response caps, and signed lifecycle transport.

## Verification and limits

All test fixtures are synthetic. For the series relationship metadata change, exact code SHA `9a0da65342119d544f23885697180c9216a1a6f7` passed Go CI [#47288606387](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47288606387) and Mobile bindings CI [#47288606261](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47288606261), including Android/iOS artifacts and re-verification; detailed job/artifact IDs are in `docs/HANDOFF.md`. CI proves parser tests/static checks and packaging, not live service availability, anonymous-account acceptance, response stability or physical-device behavior. No real response capture has been used in this change. Keep protocol verification and device acceptance pending until sanitized live evidence is available.

## Remaining work

- Continue series-detail parity review for the nested `video_relate_book` / Novel object (book title, short title, creation status, tags, reads, cover and show-at-episode) and secondary detail metadata; these are not yet exposed in Core.
- Add sanitized live success/error captures for anonymous and ordinary account paths.
- Complete independent security review, root License decision, M5 consumer integration, physical Android/iOS/TV gates and release acceptance before any stable tag.
