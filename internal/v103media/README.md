# v1.0.3 media compatibility routines

This package isolates the v1.0.3 playback URL decoder and Spade wrapped-key derivation from the Core orchestration layer.

**Reference:** [xiaobei206/openhongguo](https://github.com/xiaobei206/openhongguo), tag `v1.0.3`, immutable commit [`c38e6e063173845b3f65f8f294981a38d41321ba`](https://github.com/xiaobei206/openhongguo/commit/c38e6e063173845b3f65f8f294981a38d41321ba). The URL decoder is adapted from `internal/protocol/playback_url.go`; Spade derivation is adapted from `internal/drm/spade.go`.

The local changes rename package/API symbols, keep the operations in a dependency-free internal package, reject malformed AES padding, and add deterministic URL-decoding and public Spade regression vectors. The original Apache License 2.0 is included in [LICENSE](LICENSE).

These routines recover protocol data only. A derived AES content key or decoded URL is not proof that a specific device/player can decrypt or play a media stream.
