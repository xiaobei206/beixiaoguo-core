# Final Manual Acceptance Runbook

**Purpose:** make the last human/device gate repeatable and evidence-based. This runbook does not grant release approval, mark any manifest value as PASS, or replace independent review.

## 0. Freeze one candidate

1. Choose one exact Core commit SHA; do not test from a moving `main` branch.
2. Confirm the Go CI and Mobile bindings CI correspond to that code-bearing SHA. Mobile CI must pass Android AAR, iOS XCFramework, and `Re-verify uploaded Android and iOS artifacts`.
3. Use only the AAR and XCFramework from the same mobile workflow run. Do not mix artifacts from different SHAs or substitute a historical green artifact.
4. Build/install the consuming app against that candidate. Record its own commit SHA in addition to the Core SHA. Core-only CI cannot prove app integration.

## 1. Download and verify the artifacts

Download both named artifacts from the exact successful Mobile bindings CI run: `beixiaoguo-core-android-aar` and `beixiaoguo-core-ios-xcframework`. Extract their ZIP archives into separate directories named `android` and `ios`. From a shell, run:

```bash
set -euo pipefail
export RELEASE_SHA='<exact 40-character Core SHA>'
export MOBILE_RUN_ID='<exact successful Mobile bindings workflow run ID>'

(cd android && sha256sum -c SHA256SUMS)
(cd ios && shasum -a 256 -c SHA256SUMS)

grep -Fqx "core_commit=$RELEASE_SHA" android/BUILD-INFO.txt
grep -Fqx "core_commit=$RELEASE_SHA" ios/BUILD-INFO.txt
grep -Fqx "workflow_run_id=$MOBILE_RUN_ID" android/BUILD-INFO.txt
grep -Fqx "workflow_run_id=$MOBILE_RUN_ID" ios/BUILD-INFO.txt

cmp android/GO-SUMS.txt ios/GO-SUMS.txt
cmp android/PUBLIC-API.txt ios/PUBLIC-API.txt
```

If a command fails, stop and record FAIL. Do not rename, replace, rebuild or re-hash an altered artifact to make the check appear green. Preserve the original downloaded ZIP files until the verification record is complete.

## 2. Android physical-device acceptance

Use the actual consumer app built against the candidate Core SHA on at least one physical Android device. For low-end/legacy coverage, include the target device from the project device matrix; an emulator is not a substitute.

- **Install/profile lifecycle:** clean install creates a valid anonymous profile; repeated operations reuse the same registered identity; process restart restores the saved profile; reset creates a new identity; failed/mismatched heartbeat responses do not silently rotate identity or accept untrusted guest-state replacement.
- **Catalog:** search, suggestions, cues, hot search, short-rank and catalog-rank groups/rows load; open a work detail; episode list, numbering and paging remain coherent. Record any endpoint or shape that cannot be tested against the live service.
- **Playback:** use only media that the tester owns or is authorized to test. Start, pause/resume, switch episode, navigate away, cancel, and start another episode. Where test media provides multiple compatible streams/audio tracks, verify selected-track metadata and playback behavior. Check DASH video/audio playback when the consuming app/player supports it.
- **Failure handling:** test offline/timeout, expired media, a rejected request, malformed/empty response and user cancellation. Operations must terminate with a useful stable error rather than hang, leak a loading state or retry indefinitely.
- **Stability/resource use:** exercise repeated episode switching and a sustained playback session (target 30 minutes unless the project device matrix specifies another duration). Record device model, Android/API version, app build, peak memory if available, crashes, ANRs, repeated requests and visible playback stalls.

## 3. iOS physical-device acceptance

Use a physical iPhone/iPad with the consuming app linked to the matching XCFramework. A simulator build is useful additional coverage, but does not close `IOS_DEVICE`.

Repeat the catalog/profile/playback/failure checks above. Also test background/foreground transitions, cancellation during an in-flight operation, repeated episode changes, and recovery after a network interruption. Record the exact OS version and device model.

## 4. TV and consuming-app acceptance

Run after the separate M5 consumer-app integration is pinned to the candidate Core SHA. Test on the target TV hardware listed in the project device matrix, not only an emulator.

Verify installation/startup, remote-control navigation/focus, catalog/detail/episode flows, playback start/stop, repeated episode switching, recovery from network errors and sustained playback. Record app/Core SHAs, device model, firmware/OS version, memory/crash observations, and any device-specific workaround. A successful AAR/XCFramework build alone does not close `M5_APP_INTEGRATION` or `TV_DEVICE`.

## 5. Evidence record template

Copy this template into a dated report under `docs/reviews/` or attach it to the relevant release candidate record:

```text
Candidate Core SHA:
Go CI run:
Mobile CI run:
Android artifact ID + SHA256SUMS result:
iOS artifact ID + SHA256SUMS result:
Consuming-app repository + commit:
Tester/date:
Android device / OS / result:
iOS device / OS / result:
TV model / firmware / result:
Catalog result:
Anonymous lifecycle result:
Playback / switching / sustained-session result:
Timeout / cancel / recovery result:
Observed defects and reproduction steps:
Sanitized log/report location:
```

For each section, record PASS, FAIL, or NOT TESTED and include the observed result, not merely “works”. Redact device/install IDs, cookies, authorization/signature headers, personal identifiers, full private media URLs, and key material. Never attach unredacted request captures or credentials to a public issue/release.

## 6. Map evidence to manifest gates

- `ANDROID_DEVICE`: Android physical-device report for the exact candidate.
- `IOS_DEVICE`: physical iOS report; simulator-only results are insufficient.
- `TV_DEVICE`: target-TV report on the consuming app integrated against the candidate.
- `M5_APP_INTEGRATION`: consuming-app commit pinning the exact Core SHA and both matching platform artifacts.
- `LIVE_PROTOCOL`: sanitized, authorized live-protocol evidence; local fixtures do not count.
- `API_FREEZE`: independent review of the committed and generated public API snapshots for the exact candidate.
- `DEPENDENCY_LICENSES`: independent confirmation of licenses and the required notices for the exact distributed artifacts.
- `ROOT_LICENSE` and `OWNER_SIGNOFF`: maintainer decisions; they cannot be inferred from CI.

Keep every value in `docs/release/ACCEPTANCE.md` at PENDING until its specific evidence has been reviewed for the exact release SHA. Do not create a stable tag or GitHub Release until all required gates are closed.
