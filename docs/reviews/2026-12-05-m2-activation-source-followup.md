# M2-Q1 activation response source-evidence follow-up

**Status:** Developer investigation and implementation follow-up; **not** an independent re-review.  
**Date:** 2026-12-05  
**Core source/test SHA:** `296d0c3a13312f11c234faf355dbad5cdf31b93f`  
**Upstream reference:** OpenHongguo v1.0.7, `d4080728a1ee077ac776314e3a33b9d9b39b1146`

## Origin

The M2 third re-review recorded historical carry-forward `M2-Q1`: whether a successful HTTP 2xx activation response could carry a business-level failure code in its body. It remained an Open Question because the then-current synthetic HTTP 204 fixture could not establish a real server response contract.

Source: `docs/reviews/2026-12-03-m2-rereview-third.md`, section 5, row `M2-Q1`.

## Pinned reference evidence

Inspected the exact OpenHongguo v1.0.7 tag commit `d4080728a1ee077ac776314e3a33b9d9b39b1146`, file `sdk/client.go`, Git blob `69f3b2a422183d0282d0cf80f3c6f83180e44b02`.

The activation code logs response status and response byte length. It assigns `activatedDeviceID` only inside the branch `resp.StatusCode == 200`. The response body is not decoded and no body-level business code is checked. Therefore the source-backed compatibility rule is: **HTTP 200 only; response body opaque**. Accepting generic 2xx in Core was broader than the pinned client behavior.

This is evidence of the pinned client implementation, not proof of the live service's current response semantics or acceptance.

## Core correction

Commit `854c2893c4e796f0dd23bac8c8e953ccdafadb3e` (`fix: match v1.0.7 activation success semantics`) changed:
- `device.go`: added a private optional `deviceActivationResponseValidator` hook. The generic `DeviceProtocol` public interface remains unchanged. `ensureActiveDevice` runs the validator after bounded body read and generic HTTP error checks, before caching the activated device ID.
- `v103_device.go`: the built-in V103 adapter implements the validator, accepting exactly HTTP 200 and deliberately not parsing the response body. The stale adapter comment was corrected.
- `v103_device_test.go`: changed the successful delete/recreate fixture from synthetic 204 to 200 and added regressions for 204 rejection/retry, 200 caching, and opaque non-JSON response bodies.

The follow-up formatting commit `296d0c3a13312f11c234faf355dbad5cdf31b93f` removes one extra blank line identified by the first exact-SHA Go formatting check. Final compare from `52b517b0c34881faa9eabbc3f4b74b87daf22cc6` to `296d0c3a13312f11c234faf355dbad5cdf31b93f` is two commits / three files; no public API or dependency change.

## Verification

- Exact-SHA Go CI [#47554678971](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47554678971): completed/success. Go 1.26 #145782075460 and Go 1.27 #145782075767 passed formatting, vet, tests, race tests, build, five-sample parser benchmark and heap-profile evidence upload. Go 1.27 public API baseline passed; Go 1.26 API-baseline step was skipped by matrix policy.
- Exact-SHA Mobile bindings CI [#47554678924](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47554678924): completed/success. Android #145782142418, iOS device+simulator #145782142777 and paired checksum/source-SHA/API-snapshot verifier #145782641681 passed.
- The intermediate code SHA `854c2893c4e796f0dd23bac8c8e953ccdafadb3e` failed only the Go formatting step because of the extra blank line; the exact log was inspected and the issue corrected at final SHA `296d0c3a13312f11c234faf355dbad5cdf31b93f`. The intermediate mobile run was cancelled by the subsequent push.
- No local Go command was run because no repository worktree/toolchain was mounted.

## Carry-forward disposition

- **M2-Q1 source-contract question:** Resolved at the code-reference level. The pinned reference sets activation only on HTTP 200 and does not inspect the body; Core now matches it and has exact-SHA regression/CI evidence.
- **Live upstream / Protocol-Verified:** Open / Not verified. No production app-alert call or real redacted response capture was obtained.
- **Device-Verified:** Not verified. No physical device acceptance test was performed.
- **Independent M2/M3/M4 review:** Still pending. This report is a developer source-evidence note, not a reviewer sign-off.

No stable tag or Release was created or authorized.
