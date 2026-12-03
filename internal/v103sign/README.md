# v1.0.3 signing compatibility code

Source: [xiaobei206/openhongguo](https://github.com/xiaobei206/openhongguo), tag `v1.0.3`, immutable commit `c38e6e063173845b3f65f8f294981a38d41321ba`.

The request-signing files in this package are adapted from `internal/protocol/sign/` in that release. The package rename from `sign` to `v103sign` and wrappers used by Beixiaoguo Core are the local integration changes. Upstream golden tests are kept alongside the implementation. The original Apache License 2.0 is copied into [LICENSE](LICENSE).

The V5 signer maintains a stable signer instance for one Core client lifecycle. Do not instantiate it for each request: its stable nonce/start timestamp are part of the signing envelope.
