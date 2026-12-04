# Series batch, recommendations and album detail compatibility

**Date:** 2026-12-04  
**Read-only protocol reference:** `xiaobei206/openhongguo@f64f149b4a8dbd46f74a6879d52d14c3ebf207ba` (source snapshot reviewed for the v1.0.6-era protocol; repository LICENSE is Apache-2.0). No upstream files were modified.

## Upstream wire observations

The pinned reference implements batch detail with POST `/novel/player/multi_video_detail/player/v1`. Its JSON body includes comma-separated `series_id`, `dr_scene=player`, and the observed `biz_param` fields (`detail_page_version=0`, `need_all_video_definition=false`, `need_mp4_align=false`, `source=7`, `use_os_player=false`, `use_server_dns=false`). The response data is keyed by series ID and each value carries a `video_data` object. Missing requested IDs are omitted.

Series recommendations use GET `/reading/bookapi/plan/v1/` with `book_id`, `from=select_panel_recommend`, `scene=10`, a per-request UUIDv4 `session_uuid`, and `user_is_login=0`. The parser prefers the `show_type=160` related-video cell and falls back to the first non-empty cell for anonymous-device variants.

Album details use POST `/novel/player/album_detail/v1/` with `album_id`, `biz_param.video_platform=3`, `need_video_detail_info=true`, and empty `series_ids`. The nested `data.album_data` may be an object or JSON string; `series_list` is preferred over `video_list`.

## Core implementation

- `GetSeriesBatch` accepts at most ten IDs, removes duplicate input IDs, returns only available rows in input order, and uses the ID-keyed batch endpoint. `GetSeriesSeasons` is implemented through a separate bounded series-season capability. Batch and single-detail operations share the same V1.0.3 series parser; main commit `9a0da65342119d544f23885697180c9216a1a6f7` exposes `is_multi_season`, `season_index`, `related_album_id`, and `related_novel_book_id` for both result shapes. The follow-up main commit `7172b3b5c4483b16e27e53967f505f5157cb8027` adds `CatalogNovel` from the top-level `video_relate_book` object (`book_info` plus `ShowInEpisodeIndex`), including title/short title, creation status, tags, reads, cover URL/expiry and display episode. Numeric/string encodings are accepted, absent/zero IDs normalize to no related Novel, absent status is `-1`, and malformed IDs/bounds/unsafe cover URLs are rejected. The new batch operation does not broaden the exported `SeriesProtocol` interface.

- `GetSeriesRecommendations` and `GetCatalogAlbum` expose related-work and multi-season catalog data.
- All three operations pass through Core device activation, request budgets, bounded response reads, signing and strict route allowlisting. New adapter abilities use unexported optional capability interfaces; the exported `SeriesProtocol` and `CatalogExtrasProtocol` interfaces are unchanged.
- Mobile JSON-only methods are `SeriesBatch`, `SeriesRecommendations`, and `CatalogAlbum`.
- Batch/parser tests cover string/numeric IDs, nested video detail objects, missing response IDs, input de-duplication/order, invalid payloads, response caps, and signed lifecycle transport.

## Verification and limits

All test fixtures are synthetic. The latest code SHA `7172b3b5c4483b16e27e53967f505f5157cb8027` passed main-push Go CI [#47290965500](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47290965500) and Mobile bindings CI [#47290965508](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47290965508), including Android/iOS artifacts and post-upload re-verification; detailed job/artifact IDs are in `docs/HANDOFF.md`. CI proves parser tests/static checks and packaging, not live service availability, anonymous-account acceptance, response stability or physical-device behavior. No real response capture has been used in this change. Keep protocol verification and device acceptance pending until sanitized live evidence is available.

## Remaining work

- Continue series-detail parity review for `secondary_infos`, subtitles/right-text and any other documented secondary detail metadata; the nested `video_relate_book` / `CatalogNovel` model is now implemented, but live schema stability remains unverified.
- Add sanitized live success/error captures for anonymous and ordinary account paths.
- Complete independent security review, root License decision, M5 consumer integration, physical Android/iOS/TV gates and release acceptance before any stable tag.

## 2026-12-04 follow-up: series secondary metadata

Core's shared V1.0.3 single/batch series parser now also maps `series_sub_title_list` to `Subtitles`, `episode_right_text` to `RightText`, and `secondary_infos` rows to `CatalogSecondaryInfo` (`Kind`, `Text`, `Schema`). Unknown `data_type` values are preserved. Public detail metadata also retains `video_platform`, `age_gate_info.age_gate`, `hot_score`, `series_play_cnt`, `followed_cnt`, and `digg_cnt`; string/numeric counter encodings are accepted. Bounded parser tests cover single and batch paths. Live service schema and physical-device verification remain pending.

## 2026-12-04 follow-up: series detail secondary metadata — merged

Code SHA `1cbe5c91ecbf091ee385a3d6c3755605701eb6b9` (PR #12) maps the remaining series-level fields found in the OpenHongguo `Series` model/parser: `series_sub_title_list` → `Subtitles`, `episode_right_text` → `RightText`, `secondary_infos` → `SecondaryInfos` (`CatalogSecondaryInfo.Kind/Text/Schema`), `video_platform` → `Platform`, `age_gate_info.age_gate` → `AgeGate`, `hot_score` → `Heat`, `series_play_cnt` → `PlayCount`, `followed_cnt` → `FollowCount`, and `digg_cnt` → `DiggCount`. Unknown secondary row kinds are preserved; invalid lengths, counts, control characters and negative metrics are rejected. Both single and batch detail paths use the same parser.

Exact merged-main CI: Go [#47293194375](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47293194375) and Mobile bindings [#47293194333](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47293194333) both success. Fixtures are synthetic; live service schema and physical-device verification remain pending.
