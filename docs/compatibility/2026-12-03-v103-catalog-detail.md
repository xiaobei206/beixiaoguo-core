# v1.0.3 Search and Series Detail Compatibility Note

**Date:** 2026-12-03  
**Reference source:** [openhongguo v1.0.3](https://github.com/xiaobei206/openhongguo/tree/v1.0.3), immutable commit [c38e6e063173845b3f65f8f294981a38d41321ba](https://github.com/xiaobei206/openhongguo/commit/c38e6e063173845b3f65f8f294981a38d41321ba).  
**Core PR:** [#7](https://github.com/xiaobei206/beixiaoguo-core/pull/7).  
**Code/test SHA with green CI:** `616364f19cc2cb8d2ad07068b322334a891d31e7`; [Actions run #58](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47085848223).  
**Evidence status:** source-inspected; synthetic local contract tests and CI passed; live verification not performed.

## Observed request contract

The v1.0.3 source identifies `api5-normal-sinfonlinea.fqnovel.com` as the API origin. Short-play search uses `GET /reading/bookapi/search/tab/v`; single-series detail uses `POST /novel/player/video_detail/v1/`.

Detail body fields observed in the old SDK are `series_id` and `biz_param` with `caller_scene=single_col`, `detail_page_version=0`, empty `from_video_id`, `need_all_video_definition=false`, `need_mp4_align=false`, `source=4`, and `video_id_type=1`.

The ordered search fields follow `internal/protocol/request.go`'s `SignedSearchPairsFor`: device identity/fingerprint pairs first; then `query`, `tab_type`, `count`, `offset`, `use_correct`, `bookshelf_search_plan`, `search_source`, `tab_name`, `bookstore_tab`, `user_is_login`; the old signing function appends `ts` and `_rticket`.

## Observed response contract

Search parsing reads `search_tabs`, short-play `tab_type=11`, `has_more`, `next_offset`, `data[].video_data`, and series IDs/titles/summaries. The detail parser reads `data.video_data`, series title/intro/cover/count/status/pay type/content type/create time, and `video_list`. Episode fields include `vid`, `vid_index`, `title`, `duration`, `series_id`, `disable_play`, `vertical`, `is_newly_update`, `cover` / `episode_cover`, and `content_type`.

## Deliberate boundaries

- Core fixtures use synthetic titles/IDs and `media.invalid`; they are not raw HTTP captures.
- The new adapter is a request-construction/parser slice. The Core still lacks the built-in v1.0.3 signature algorithms and encrypted `device_register` request plus any verified guest-cookie/profile state. It is not end-to-end live ready.
- The Core Signer remains injected; it must reproduce the path-sensitive URL hash, timestamp search, body stub and signature headers using the same body bytes that are transmitted. Tests with `fixtureSigner` do not prove service-side signature acceptance.
- `disable_play` is tri-state: a missing upstream field means `PlayabilityKnown=false`, not playable.
- Code/test SHA `616364f19cc2cb8d2ad07068b322334a891d31e7` passed Go CI run #58 on Go 1.26.11 and Go 1.27.4. This is CI-Verified, not Protocol-Verified or Device-Verified.
- Formal licence compatibility review remains part of the release gate; no whole-repository source copy was made.

## Required follow-up

1. Implement or independently re-create the exact v1.0.3 signer against immutable upstream test vectors and document the required source/licence attribution.
2. Implement encrypted anonymous device registration and establish the required activation/guest-state contract.
3. Compare sanitized real search/detail requests and responses with a currently working reference run before marking Protocol-Verified.


## Current implementation update — signer and anonymous device lifecycle

The Core PR #7 now includes the v1.0.3 signer, encrypted anonymous registration, app-alert activation and anonymous heartbeat in addition to search/series detail.

- Latest code/test SHA: `304c5e5302cff955c5d6a64cdee2f3e9da6726cb`.
- CI: [Actions run #70](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47098088220); Go 1.26.11 and 1.27.4 both passed dependency verification, gofmt, vet, standard tests, race tests and build.
- Registration: `POST /service/2/device_register/` on `log5-applog-lq.fqnovel.com`, with the ordered `ss_app_log` gzip + tt-data envelope.
- Activation: `GET /service/2/app_alert_check/` on `log5-applog-lf.fqnovel.com`.
- Heartbeat reuses registration with the existing IDs. A mismatched response does not change the stored identity pair. Guest EGDI and `ttreq/store-region/store-region-src` cookies are allowlisted and persisted.
- The signer source was adapted from `openhongguo` v1.0.3 and retains the upstream test vectors and Apache 2.0 license copy under `internal/v103sign/`.

These are implemented and locally tested request contracts, not proof of live service acceptance. No real captured response set or physical-device result has yet established Protocol-Verified or Device-Verified. The earlier follow-up items above describe the state before these later commits; use this update and current HANDOFF section as the latest status.


## Heartbeat implementation correction

Heartbeat is now actually implemented in Core at code/test SHA `86593b11eae29c4f72ce04bdd721ba9e14cf7c6b` and CI-verified by [run #76](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47099641668) on Go 1.26.11 and 1.27.4. It calls the same `device_register` endpoint using the existing identity pair in the encrypted body, uses a 6-hour due interval / 30-minute retry cooldown, and accepts response EGDI/Cookies only when the returned identity pair exactly matches the existing profile. Local tests cover both matched and mismatched responses.

Earlier text in this note that listed heartbeat as a follow-up predates this code commit. Real service acceptance and physical-device operation remain unverified.
