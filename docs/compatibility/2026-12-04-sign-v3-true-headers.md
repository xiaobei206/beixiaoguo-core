# sign_v3 generic catalog/detail compatibility report

**Date:** 2026-12-04  
**Core source SHA:** `7d214ffba6985b33f39041a9a9dbaaa4557e1cb4`  
**Status:** Implemented / local tests passed / Go CI passed; live protocol and device verification remain open.

## 1. External reference

- Repository: [Amor5207/lvguo-core](https://github.com/Amor5207/lvguo-core)
- Release checked: [`core-v1.1.10`](https://github.com/Amor5207/lvguo-core/releases/tag/core-v1.1.10), published 2026-12-03.
- Relevant source commit: [`870e8f7bd479dec711bc9fe689fc00b3e03398af`](https://github.com/Amor5207/lvguo-core/commit/870e8f7bd479dec711bc9fe689fc00b3e03398af).
- Source inspected: [`core/src/sign/mod.rs`](https://github.com/Amor5207/lvguo-core/blob/870e8f7bd479dec711bc9fe689fc00b3e03398af/core/src/sign/mod.rs) and [`core/src/sign/argus.rs`](https://github.com/Amor5207/lvguo-core/blob/870e8f7bd479dec711bc9fe689fc00b3e03398af/core/src/sign/argus.rs).
- License boundary: lvguo-core is GPL-3.0. This review used public source as a behavioural reference only. No lvguo-core source was copied, vendored or added as a build/runtime dependency. The Core implementation uses signing primitives that were already present in this repository.

## 2. Observed sign_v3 behaviour

The inspected sign_v3 implementation:

1. Computes `ts` once as whole seconds and keeps it fixed during request-ticket probing.
2. Probes up to 128 millisecond `_rticket` candidates and accepts the candidate whose branch calculation returns branch 0.
3. Emits complete Argus and Ladon headers with odd nonces, not short timestamp-only placeholders.
4. Uses zero Gorgon flags and the same random field for Gorgon and Helios.
5. Calls Medusa with an absolute request URL, but the Medusa routine extracts only the query portion and combines it with the body MD5. The URL origin/path are not included in that digest.
6. Keeps request URL origin/path as routing/signing context; those values must not be changed by Core's signer.

The release also contains a fixed app/device compatibility preset. Core does not blindly force that device model or ROM onto every consumer: caller-provided `DeviceDescriptor` remains the source of device identity/profile fields.

## 3. Previous Core gap

Before this change, the generic catalog/detail signing helper used the legacy short Argus/Ladon placeholders. The project already had a separate locally implemented full-signature path for playback, but that did not make generic search/detail requests equivalent to the newer sign_v3 profile.

This finding was source-level evidence about our implementation gap, not proof that a live service had rejected those generic headers.

## 4. Core implementation

- Added `internal/v103sign.SignRequestV3` with strict HTTPS base URL validation and explicit errors.
- Changed `V103Signer` catalog GET and series-detail POST to use the actual request origin/path and the new sign_v3 profile.
- Kept playback V5 on its own signer path.
- Held `ts` constant across the 0..127ms ticket window; accepted only branch 0.
- Added full local Argus/Ladon envelope construction with odd nonces.
- Set Gorgon flags to zero and used the same injected random field for Gorgon and Helios.
- Retained the exact request host/path in Core's final signed URL. Medusa follows the inspected query/body-only digest semantics.

No GPL dependency, source copy or external runtime call was introduced.

## 5. Regression coverage

- Fixed entropy and deterministic output.
- Constant `ts`, bounded `_rticket` and branch-0 selection.
- Argus/Ladon Base64 envelope structure.
- Zero Gorgon flags and shared Gorgon/Helios random.
- Exact POST body changes Argus and `x-ss-stub`.
- Medusa digest remains unchanged when only the origin changes, consistent with the inspected implementation.
- Invalid base URL, userinfo, pre-existing query/fragment and invalid timestamp are rejected.
- Core signer integration asserts complete Argus/Ladon headers and preserves the original host/path.

## 6. CI evidence and known intermediate failures

For exact source SHA `7d214ffba6985b33f39041a9a9dbaaa4557e1cb4`:

- [Go CI run #47191051962](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47191051962): Go 1.26.x and 1.27.x both passed dependency verification, formatting, vet, tests, race tests and builds.
- [Mobile bindings run #47191051491](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47191051491): Android AAR job passed (artifact #15768442236); iOS job #144556562364 was queued when recorded.

Earlier attempts are retained rather than hidden:
- `2f82c28` and `47576c8` failed gofmt checks on the new test file.
- `16da3f7` and `9a86c32` reached tests but failed an incorrect expectation that Medusa must vary with origin.
- Upstream source inspection corrected the misunderstanding; the test now locks the query/body-only digest contract.
- `7d214ff` is the first source SHA in this sequence with a successful full Go CI matrix.

## 7. Verification boundary

This report does **not** claim live server acceptance, successful anonymous registration/activation/heartbeat on a real device, current search/detail response compatibility against live traffic, Android/iOS app integration, protected-media decryption or sustained playback.

Protocol-Verified and Device-Verified remain **Open / Not verified**. A fresh independent review must inspect the exact SHA before the corresponding milestone can be closed.


## 8. Follow-up: v1.0.7 mobile query-encoding parity (2026-12-05)

- **Pinned reference:** OpenHongguo v1.0.7 commit `d4080728a1ee077ac776314e3a33b9d9b39b1146`; `internal/protocol/sign/request_v3.go` uses a dedicated mobile encoder that leaves ASCII alphanumeric characters and `_.-~*` literal, percent-encoding other UTF-8 bytes with uppercase hex. The accompanying `TestEncodeV3QueryMatchesMobileEncoderEscaping` covers `A! B('c')~*_` and `中文/100%`.
- **Core gap:** on its sign_v3 path Core previously called the legacy `encodeQuery` helper, which leaves `!`, apostrophe and parentheses unescaped. The correction in source/test SHA `d068f9df347699f66b070761e28681827bf69c6a` introduces `encodeV3Query` / `encodeV3Component` and routes only sign_v3 through them. Legacy signing encoding remains unchanged.
- **Regression coverage:** `TestEncodeV3QueryUsesCurrentMobileEscaping` locks the upstream example's expected encoded string. `TestSignRequestV3EmptyBodyAndSpecialQuery` also asserts the encoded reserved characters through the signing entry point. This is source-derived behavioral parity, not an independent captured cryptographic golden vector.
- **Exact-SHA CI:** [Go CI #47582815131](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47582815131) and [Mobile bindings CI #47582815129](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47582815129) completed/success on the exact source/test SHA. Go 1.26/1.27 tests, race tests and builds passed; Android AAR, iOS device+simulator XCFramework and paired checksum/source/API verifier passed.
- **Remaining verification:** independent SignRequestV3 golden vector, live upstream acceptance, authorized media/DRM, consumer-app and physical-device acceptance remain open. No release authorization is implied.

## 9. Follow-up: v1.0.7 Argus/Ladon/Medusa header parity (2026-12-05)

- **Pinned reference:** OpenHongguo v1.0.7 source SHA `d4080728a1ee077ac776314e3a33b9d9b39b1146`, paths `internal/protocol/sign/request_v3.go` and `internal/protocol/sign/medusa.go`. The V3 request builder resolves query `aid` or defaults it to `8662`, uses that value for both Argus and Ladon, passes the method's `deviceID` argument into Argus, and selects `assembleMedusaV3`. The V3 Medusa builder uses an all-zero 8-byte device-risk marker; the generic/legacy builder retains `{0x40,0x01}`.
- **Core gap:** before this correction, Core's sign_v3 Argus default flowed through the playback-specific AID fallback, Argus took its device ID from the query instead of the registered ID argument, and sign_v3 reused the legacy Medusa marker. These are source-derived implementation differences, not evidence of a live request being rejected.
- **Core correction:** source commit [`e9dc0707f878b96dfd1dd30111fe7957c92f4724`](https://github.com/xiaobei206/beixiaoguo-core/commit/e9dc0707f878b96dfd1dd30111fe7957c92f4724) adds the shared sign_v3 AID resolver, passes the caller-provided device ID to Argus, and splits the Medusa assembly into legacy and V3 marker variants. Formatting correction/test SHA [`084be76f2819bf6090b1ab4355e4b6f1a1c00505`](https://github.com/xiaobei206/beixiaoguo-core/commit/084be76f2819bf6090b1ab4355e4b6f1a1c00505) changes only Go formatting for the new test table.
- **Regression coverage:** `TestSignRequestV3UsesPinnedAIDAndDeviceArgument` covers missing/default and explicit AID, plus a deliberately different query device ID vs. method argument. `TestSignRequestV3UsesZeroedMedusaRiskMarker` ensures sign_v3 takes a distinct V3 path rather than reusing the legacy marker. The tests are source parity regressions, not a separately captured cryptographic golden vector.
- **Exact-SHA CI:** Go run [#47585552486](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47585552486) and Mobile bindings run [#47585552415](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47585552415) both completed/success on exact source/test SHA `084be76f2819bf6090b1ab4355e4b6f1a1c00505`. Go 1.26/1.27 jobs passed formatting, vet, tests, race tests, builds, five-sample SeriesBatch benchmark and heap evidence; the Go 1.27 API baseline passed, with Go 1.26 baseline skipped by matrix policy. Android AAR, iOS device+simulator XCFramework and paired checksum/source-SHA/API-snapshot verifier passed.
- **Intermediate CI truth:** Go run #47585469500 for implementation/test SHA `e9dc0707f878b96dfd1dd30111fe7957c92f4724` failed only at formatting; both matrix jobs skipped subsequent checks. Mobile run #47585469572 was cancelled by the following formatting correction. Neither is treated as a successful run.
- **Remaining verification:** independent SignRequestV3 golden vector, live upstream acceptance, authorized media/DRM, consumer-app and physical-device acceptance remain open. No release authorization is implied.
