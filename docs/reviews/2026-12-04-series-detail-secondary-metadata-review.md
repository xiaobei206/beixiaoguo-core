# Series detail secondary metadata API review

- Date: 2026-12-04
- Change: Core PR for `CatalogSeriesDetail` secondary metadata.
- Classification: implementing-session API compatibility/security review, not an independent review.

## Additive API surface

Adds root type `CatalogSecondaryInfo` and fields on `CatalogSeriesDetail`: right text, subtitles, `Rows` metadata, platform, age gate, heat, play/follow/digg counts. Existing methods/interfaces and mobile method signatures/allowlist are unchanged. The mobile façade exposes the new fields through its pre-existing JSON string response.

## Wire mapping

The V1.0.3 parser maps `episode_right_text`, `series_sub_title_list`, `secondary_infos` into the public `Rows` field, `video_platform`, `age_gate_info.age_gate`, `hot_score`, `series_play_cnt`, `followed_cnt` and `digg_cnt`. Secondary-info `data_type` integers are preserved as raw `Kind`, including unknown future kinds. The parser trims text and filters empty subtitle/row entries.

## Bounds and sensitive-data review

The implementation bounds subtitle count/text, secondary row count/content/schema, platform/age gate, and nonnegative metrics. It introduces no new network request/dependency. No credentials, cookies, device identity, playback URLs, signing material or key material are exposed.

## Regression evidence

Synthetic fixtures cover all mapped metadata in single and batch response paths, string/numeric metric encodings, unknown row kinds, whitespace normalization, and rejection of negative counters, out-of-range age gate, excessive subtitle/row counts and control characters.

**Review boundary:** not independent M2/M3/M4 review and not API-freeze approval. Root LICENSE and all human acceptance gates remain pending.
