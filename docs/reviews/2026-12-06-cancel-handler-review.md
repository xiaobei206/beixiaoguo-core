# Replacement Cancellation Handler Cleanup — Targeted Independent Audit

- **Audit date:** 2026-12-06 (UTC)
- **Repository / branch:** `xiaobei206/beixiaoguo-core` / `main`
- **Role:** AUDITOR (read-only)
- **Base SHA:** `9fc9b61cb556479f18192b35ba6627795e1d9926`
- **Target / code SHA:** `b4e4685d1f41246b2d418c68322853c4b88a3541`
- **Commit range:** `9fc9b61cb556479f18192b35ba6627795e1d9926..b4e4685d1f41246b2d418c68322853c4b88a3541` (one commit)
- **Commit:** `test: ensure replacement cancellation handler shuts down`
- **Main HEAD observed during audit:** `bb8f23521f1a6d024dcc1255a3f6bdd6b4f16ec2`
- **Conclusion:** **PASS WITH CARRY-FORWARD — this targeted test-cleanup change only; no P0/P1 Finding.**

## Maintainer summary

The reviewed commit changes only `device_profile_replace_test.go`. The cancellation test's httptest handler now has an independent teardown exit path through `serverDone`, while still observing request-context cancellation. The deferred cleanup order closes that signal before closing client connections and the server, so `httptest.Server.Close` is not left waiting on a handler that can only exit through a request-context transition.

The target SHA's Go CI and Mobile bindings CI both completed successfully, with exact matching head SHAs. The Go 1.26 and 1.27 jobs passed their applicable checks; the Android AAR, iOS device+simulator XCFramework, and paired artifact verifier jobs also passed. No P0/P1 issue was identified in this narrowly defined change.

This is **not** a new full M2/M3/M4 milestone sign-off, a re-review of the earlier activation-body P2, or evidence of live upstream, DRM/media, consuming-app, or physical-device acceptance.

## 1. GitHub snapshot and exact-SHA verification

### Commit and code-SHA classification

The target commit's actual diff contains one changed path:

- `device_profile_replace_test.go` — eight added lines and two removed lines, confined to `TestReplaceDeviceProfileCancellationDuringRegistrationPreservesPreviousProfile`.

No production source, dependency, generated binding, workflow, Makefile, or build/validation file changed in the target commit.

GitHub Compare from target `b4e4685d1f41246b2d418c68322853c4b88a3541` to the observed main HEAD `bb8f23521f1a6d024dcc1255a3f6bdd6b4f16ec2` returned one commit ahead, zero behind, and exactly one changed file: `docs/ROTATOR_PROMPT.md`. This is an explicitly documentation-only path. Therefore the current code/test and fixed audit SHA remains `b4e4685d1f41246b2d418c68322853c4b88a3541`; the later prompt synchronization does not change it.

### Go CI

- Workflow: [Go CI run #47632506170](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47632506170)
- Run head SHA: `b4e4685d1f41246b2d418c68322853c4b88a3541` (exact match)
- Workflow conclusion: `completed / success`
- Go 1.26 job #146028053640: `completed / success`. Guards, module verification, formatting, vet, package tests, race tests, build, benchmark, heap-profile capture and evidence upload passed. The public API baseline step was skipped under the matrix policy.
- Go 1.27 job #146028054011: `completed / success`. The corresponding checks passed, including the public API baseline.

### Mobile bindings CI

- Workflow: [Mobile bindings CI run #47632506270](https://github.com/xiaobei206/beixiaoguo-core/actions/runs/47632506270)
- Run head SHA: `b4e4685d1f41246b2d418c68322853c4b88a3541` (exact match)
- Workflow conclusion: `completed / success`
- Android AAR job #146028054100: `completed / success`.
- iOS device+simulator XCFramework job #146028053806: `completed / success`.
- Paired uploaded-artifact verifier #146028622548: `completed / success`; it downloaded both platform artifacts and re-verified checksums, source SHA and matching API snapshots.

No SHA mismatch was found in these required workflows. The combined commit-status endpoint returned no separate status entries; the successful Actions workflow and job records above are the validation evidence used here.

## 2. Scope and source inspection

### Changed test and teardown ordering

In `device_profile_replace_test.go`:

- Lines 320–323 identify the targeted cancellation test and its scenario.
- Lines 326–335 create `started` and `serverDone`; the handler closes the start signal once, then selects between `r.Context().Done()` and `serverDone`.
- Lines 336–338 register cleanup in this order:
  1. `defer server.Close()`
  2. `defer server.CloseClientConnections()`
  3. `defer close(serverDone)`

Go's LIFO defer execution therefore closes `serverDone` first, closes client connections second, and calls `server.Close()` last. The handler always has an independent way to return before the server's final close waits for handlers. The one-shot close is owned by the test function; there is no second closer for `serverDone`.

The test still waits for the registration handler to start, cancels the operation while registration is in flight, requires the public operation to return `CodeCanceled`, and asserts the previously persisted profile bytes remain unchanged (lines 341–363). The cancellation assertion and persistence assertion were not removed or weakened.

### Related production lifetime and persistence path

The production replacement implementation was inspected for the path exercised by the test (`device.go:355-453`):

- The operation obtains the per-client device lock and defers its release (`device.go:360-363`).
- Registration and candidate-profile validation happen before persistence (`device.go:376-420`).
- The operation context is checked before the save (`device.go:421-423`).
- `ProfileStore.Save` is the documented atomic commit point; cancellation is classified before returning a storage error (`device.go:424-431`).
- Runtime activation/identity caches and the profile generation are changed only after a successful save and while the Client is open (`device.go:433-445`).

The `ProfileStore` contract in `profile_store.go` requires implementations to honor context cancellation, make Save atomic, support concurrent use, and return caller-owned Load snapshots. This contract is relevant to the test's unchanged-old-profile assertion; the fixture tests the Core boundary, not an arbitrary production application's concrete storage adapter.

The separate persistence-cancellation test in `device_profile_replace_test.go:366-402` blocks the fixture Save until cancellation, expects `CodeCanceled`, and checks that the old stored profile remains. The fault-store helper at lines 15–43 can inject a Save failure. These are supporting source/test observations; this audit did not execute a local test binary.

## 3. Findings

**No P0, P1, P2, or Note Finding was substantiated in the audited change.**

In particular, the changed handler teardown provides a deterministic test-cleanup path without changing the production cancellation contract, deleting cancellation assertions, relaxing timeouts, or skipping race coverage. The exact-SHA Go CI passing test and race steps supply automated execution evidence for the target commit.

## 4. Scope limitations and carry-forward

This audit is intentionally limited to the target cancellation-handler test change and its immediate replacement/persistence lifecycle. It does not repeat the full historical M2/M3/M4 audit.

The earlier report [`2026-12-06-m2-m3-m4-review.md`](2026-12-06-m2-m3-m4-review.md) contains P2 item `M2-M4-P2-01`, concerning shared response-body classification versus the pinned v1.0.7 opaque activation-body contract. That finding is **not re-audited or closed by this commit**. It remains a non-blocking P2 note in that report and is not a P0/P1 item; it must not be inserted into Rotator `open_findings` or used to route the workflow to PATCH.

Separate acceptance gates remain outside this code/CI evidence: live registration/activation and catalog acceptance, upstream Passport behaviour, authorized protected-media/DRM playback, sustained device playback, M5 consumer-app integration, low-resource Android measurements, physical Android/iOS/TV acceptance, root LICENSE/legal approval, API freeze and explicit release authorization. None is marked passed here. No tag or Release was created.

### Stale handoff snapshot note

At audit time, the top snapshot in `docs/HANDOFF.md` still described the earlier `ae546f...` code checkpoint and the previous work item's three-failure stop. The live Rotator state for this audit had instead assigned the distinct work item `AUDIT-CANCEL-HANDLER-b4e4685d` at `READY`, with `code_sha=audit_sha=b4e4685d...`; the target SHA's exact CI records above independently confirm the newer checkpoint. Per the Rotator procedure, this audit used the live `rotator-state` assignment and GitHub evidence as authority. This report does not rewrite the older HANDOFF history or claim that its former failure did not occur.

## 5. Final decision

**PASS WITH CARRY-FORWARD for the targeted cancellation-handler cleanup.** No P0/P1 Finding is open from this audit. The code/test SHA remains `b4e4685d1f41246b2d418c68322853c4b88a3541`, with exact-SHA Go and Mobile CI green.

This decision does not certify complete M2/M3/M4 acceptance and does not close the separate P2 or external acceptance gates. The next automated development choice should be made from the current source and ROADMAP, not by repeating the already-present cancellation, profile-store-failure, or Passport HTTP-503 regression coverage.
