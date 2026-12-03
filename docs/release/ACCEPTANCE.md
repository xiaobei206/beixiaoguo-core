# Release acceptance manifest

This file is a deliberate human sign-off gate. Replace a value with `PASS` only
when the referenced evidence has been reviewed for the exact `RELEASE_SHA`.
Do not mark a gate PASS because a different commit had green CI.

```ini
ROOT_LICENSE=PENDING
DEPENDENCY_LICENSES=PENDING
API_FREEZE=PENDING
M2_REVIEW=PENDING
M3_REVIEW=PENDING
M4_REVIEW=PENDING
M5_APP_INTEGRATION=PENDING
LIVE_PROTOCOL=PENDING
ANDROID_DEVICE=PENDING
IOS_DEVICE=PENDING
TV_DEVICE=PENDING
OWNER_SIGNOFF=PENDING
```

## Evidence to record before sign-off

- Root repository license selected by the maintainer, with required notices and
  copyright attribution.
- Complete dependency, generated-code, and build-tool license inventory.
- Frozen public Go and gomobile API diff, with compatibility review.
- Independent M2, M3 and M4 review reports for the exact release candidate SHA.
- Consumer app integration commit pinned to the exact Core SHA and both platform
  artifacts.
- Live protocol acceptance evidence, with secrets and personal identifiers removed.
- Android, iOS and target TV manual verification reports, including sustained playback.
- Owner approval to publish the named version.

The release preflight script only validates these declarations and then runs
local Go checks. It does not verify the truth of a sign-off, publish a tag, or
create a GitHub Release.
