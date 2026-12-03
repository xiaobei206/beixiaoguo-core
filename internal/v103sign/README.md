# v1.0.3 request-signing implementation

This internal package is adapted from:

- Repository: https://github.com/xiaobei206/openhongguo
- Tag: `v1.0.3`
- Immutable commit: `c38e6e063173845b3f65f8f294981a38d41321ba`
- Original source directory: `internal/protocol/sign/`
- Original license: Apache License 2.0 (see [LICENSE](LICENSE))

The Go source files in this directory were copied from that version and adapted by renaming the package from `sign` to `v103sign`, adding this public `SignRequest` wrapper, and adding provenance/license documentation. The original algorithm and upstream test vectors are retained. Further changes must be documented here and in the changed source file.

Beixiaoguo Core wraps this package with `V103Signer`, which restricts accepted methods and paths and ensures the signed URL preserves the configured request origin and path. This package itself does not register devices or perform HTTP requests.
