# M5 Consumer Integration Handoff

**Status:** Core-side API contract is available on `main`; the consuming Android application has not been modified or device-validated by this Core-only work.

## 1. Scope boundary

The Core repository owns anonymous device lifecycle, protocol request construction, sign_v3 signing, transport policy, parsing, pagination and stable data models. UI navigation, caching policy, user controls, diagnostics presentation and TV remote interaction belong to the consumer app.

Do not make the app depend on an unpinned floating `latest` Core build. The app should pin a semantic version or exact commit until a stable Core release is approved.

## 2. Discovery and classic ranking APIs

| Surface | Core API | Mobile-friendly API | Continuation |
|---|---|---|---|
| Bookmall discovery | `Client.DiscoverCatalog(ctx, CatalogDiscoverOptions)` | `DiscoverCatalog(channel, cursor) (string, error)` | Treat the returned cursor as opaque; pass it unchanged with the same channel |
| Classic ranking groups | `Client.GetCatalogRankGroups(ctx)` | `CatalogRankGroups() (string, error)` | The returned group ID is the upstream ranking algorithm identifier |
| Classic ranking rows | `Client.GetCatalogRankRows(ctx, CatalogRankRowsOptions)` | `CatalogRankRows(cellID, offset) (string, error)` | Use the returned `next_offset` with the same cell ID |

The mobile façade returns a JSON operation envelope rather than exposing custom Go structs through gomobile. Decode the `data` value using the expected response schema and persist the returned `profile_json` as the latest anonymous profile snapshot.

### Discovery behaviour

- An initial page may internally issue a signed bookmall tab request followed by a signed cell/change request.
- Both requests share one Core operation budget and one active device profile.
- The cursor is versioned, size-limited, channel-bound and validated before it can reach the protocol adapter. It is Base64URL-encoded JSON, not encrypted or tamper-proof; clients must treat it as opaque, avoid logging it, and never use it as an authorization credential.
- A cursor from one channel must not be reused for another channel.
- Client code must not parse, construct or edit the cursor payload.

### Ranking behaviour

- Ranking groups and ranking rows are separate endpoints and data types. Do not substitute the short-drama work ranking API for classic book rankings.
- Empty `cellID` selects the observed default classic ranking cell. A caller can explicitly pass another validated cell ID when it has one.
- Offsets must be non-negative and bounded. When the service omits `next_offset` while indicating more rows, Core derives the next offset from the current offset and returned row count.
- The Core layer does not assume that a ranking algorithm ID and a cell ID are interchangeable.

## 3. Consumer integration sequence

1. Pin the Core version/commit and confirm the generated Android artifact was built from that same SHA.
2. Construct one long-lived mobile Core client and retain the latest returned `profile_json`; do not create a new anonymous profile for every page request.
3. Use `DiscoverCatalog("", "")` for the default recommendation channel. Store the opaque cursor alongside that channel's UI state.
4. Use `CatalogRankGroups()` to populate the classic ranking category selector. Pass the selected ranking cell ID to `CatalogRankRows(cellID, 0)` and continue with each returned `next_offset`.
5. Keep discovery and ranking UI state separate from the short-drama ranking state.
6. Surface Core error codes and the sanitized diagnostic snapshot in the app's diagnostic UI. Never log raw signing secrets or treat a local parser success as live protocol verification.
7. Perform the final consumer integration and TV/phone device tests in the consuming app repository, then record its exact app commit and Core SHA here.

## 4. ABI and packaging constraints

- Mobile methods use strings and fixed-width integer parameters/results at the public façade boundary. The data payloads are JSON strings to avoid exporting nested Go slices/structs as platform ABI types.
- Regenerate and verify both Android AAR and iOS XCFramework after any public mobile method change.
- Never ship AAR and XCFramework packages produced from different Core commits under one version.
- Retain `BUILD-INFO.txt`, `GO-SUMS.txt` and `SHA256SUMS` with each release artifact and verify downloaded checksums before app integration.

## 5. Not yet accepted

This handoff is an integration contract, not M5 sign-off. The following remain open until independently evidenced:

- Fresh M2/M3/M4 review against the release-candidate SHA.
- Live upstream acceptance for anonymous lifecycle, discovery, classic ranking, search and detail.
- Actual app integration in the separate consumer repository.
- Android/iOS/TV physical-device validation, especially the target older TV hardware and sustained playback.
- Maintainer-selected root repository license and complete dependency/toolchain license inventory.

Do not mark M5 or M6 complete based on Core fixtures or CI alone.
