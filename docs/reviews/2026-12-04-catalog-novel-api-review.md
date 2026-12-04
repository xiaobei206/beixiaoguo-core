# CatalogNovel additive root API review

- Date: 2026-12-04
- Repository: `xiaobei206/beixiaoguo-core`
- Change under review: PR #10, `core/series-related-novel`
- Purpose: review the exported Go API diff required to update `docs/release/api-baselines/PUBLIC-API.txt`.
- Review classification: implementation-level compatibility/security review by the implementing development session; **not an independent review**.

## Public API diff

- Adds one exported root-package model: `CatalogNovel`.
- Adds one field to the existing `CatalogSeriesDetail`: `Novel *CatalogNovel`.
- No existing root method signature, interface method, mobile facade method signature, or mobile supported-type allowlist entry changes.
- `bindings/mobile.Client.GetSeriesDetail` and the batch facade still expose JSON strings; the new model is nested serialized output, not a newly exported gomobile method argument/result type.

## Contract review

The model contains book ID, title/short title, status, tags, read count, cover URL, parsed cover expiry, and show-at-episode metadata. It deliberately excludes account credentials, cookies, device identity, playback URLs, signing inputs and key material. Missing/zero book IDs map to no Novel object; missing creation status remains unknown (`-1`). String and numeric ID/status/count encodings are accepted where the upstream response uses both.

Input bounds cover decimal IDs, status, nonnegative read count, maximum display index/list length, tag count/length, title length, control characters and absolute HTTP(S) cover URLs. The cover expiry is derived locally from the URL `x-expires` query. Batch results use the existing single-detail parser, avoiding a second mapping contract.

## Regression evidence

Synthetic fixture tests cover:
- single-series nested Novel decoding (book identity, title/short title, status, read count, tags, image URL/expiry, display episode);
- missing/null/zero book ID behavior and missing status (`-1`);
- invalid book ID, status, read count, unsafe cover scheme and negative display episode;
- batch response decoding of Novel metadata.

Fixtures are synthetic and do not establish live upstream stability or physical-device behavior.

## Findings and disposition

No blocking compatibility or sensitive-data issue was identified in this narrow additive API diff. The `PUBLIC-API.txt` update adds only `type CatalogNovel struct{ ... }`; the existing Go/mobile API surfaces remain intact apart from the intended new model/field. This does not approve the broader release API freeze.

**Outstanding:** an independent reviewer must review the exact release-candidate SHA; `API_FREEZE=PENDING` and every field in `docs/release/ACCEPTANCE.md` remain unchanged and pending. Full M2 remains open for live protocol/device evidence and remaining catalog parity.
