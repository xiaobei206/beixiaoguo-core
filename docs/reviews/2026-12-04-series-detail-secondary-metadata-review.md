# Series detail secondary metadata API review

- Date: 2026-12-04
- Change: Core PR for `CatalogSeriesDetail` secondary metadata.
- Classification: implementing-session API compatibility/security review, not an independent review.

## Additive API surface

Adds root type `CatalogSecondaryInfo` and fields on `CatalogSeriesDetail`: right text, subtitles, secondary info rows, platform, age gate, heat, play/follow/digg counts. Existing methods/interfaces and mobile method signatures/allowlist are unchanged. The mobile façade exposes the new fields through its pre-existing JSON string response.

## Wire mapping

The V1.0.3 parser maps `episode_right_text`, `series_sub_title_list`, `secondary_infos`, `video_platform`, `age_gate_info.age_gate`, `hot_score`, `series_play_cnt`, `followed_cnt` and `digg_cnt`. Secondary-info `data_type` integers are preserved as raw `Kind`, including unknown future kinds. The parser trims text and filters empty subtitle/row entries.

## Bounds and sensitive-data review

The implementation bounds subtitle count/text, secondary row count/content/schema, platform/age gate, and nonnegative metrics. It introduces no new network request/dependency. No credentials, cookies, device identity, playback URLs, signing material or key material are exposed.

## Regression evidence

Synthetic fixtures cover all mapped metadata in single and batch response paths, string/numeric metric encodings, unknown row kinds, whitespace normalization, and rejection of negative counters, out-of-range age gate, excessive subtitle/row counts and control characters.

**Review boundary:** not independent M2/M3/M4 review and not API-freeze approval. Root LICENSE and all human acceptance gates remain pending.


## Parser hardening follow-up (2026-12-04; implementing-session only)

- Commit [8b39b3d](https://github.com/xiaobei206/beixiaoguo-core/commit/8b39b3d1a9fb2e3bc633c28c57f5e0fbbdfbc3ff) changes `secondary_infos[].data_type` decoding to accept either a JSON integer or a decimal integer string through the existing strict scalar parser. Non-empty rows with missing/null/fractional/boolean/object/negative/out-of-range kinds are rejected; kind 0 and unknown bounded future kinds remain valid.
- Added UTF-8 byte boundary cases for subtitle/right-text/secondary text and schema, plus a Mobile façade fixture sending `data_type: "17"` and asserting the normalized integer `Kind` in output JSON.
- Final Go CI for SHA `19212fafbc1e7647d6718f87f0f49b3ae6276271` (#47330416255) completed/success on Go 1.26.x and 1.27.x. Mobile bindings CI #47330416313 also completed/success: Android AAR job 145032377115, iOS XCFramework job 145032377729, and artifact re-verification job 145033677792 all passed.
- This remains an implementation-session compatibility note, not an independent M2 review or protocol freeze.
