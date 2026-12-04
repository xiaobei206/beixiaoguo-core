# MiniReel Passport compatibility primitives

This package contains isolated Passport TT-data envelope and Passport Gorgon primitives used by Core's default-phone MiniReel playback identity provider. It is wired into registration/activation and playback identity lifecycle code, but live service acceptance and physical-device playback remain unverified.

## Behavioral reference and provenance

The wire behavior was independently reconstructed from the public Apache-2.0 OpenHongguo implementation and deterministic tests:

- Repository: https://github.com/xiaobei206/openhongguo
- Audited source main: `d4080728a1ee077ac776314e3a33b9d9b39b1146`
- Reference files: `internal/protocol/mini_reel.go` and `internal/protocol/mini_reel_test.go`
- Reference blob SHAs: `4e01bd1365ed27547ecec0597b75afe357d18497` and `660dea3f8d1be917d4f63260dfc4da728cf1c77b`
- The reference repository's root license is Apache-2.0. This Core package is a separate implementation; no lvguo-core (GPL-3.0) source is copied.

The deterministic envelope and Gorgon tests in this package are synthetic algorithm vectors assembled from the observed format. They are not captured server traffic and do not demonstrate that a live service accepts a registration request.

## Format boundary

- TT-data envelope begins with `74 63 05 10 00 00`, followed by a 32-byte seed and AES-CBC ciphertext.
- The compressed payload is SHA-512 authenticated, PKCS#7 padded, and encrypted with AES-128-CBC. Key/IV derivation is seed- and salt-dependent.
- Gorgon is a 26-byte endpoint-specific header over query/body digests, SDK marker, timestamp and a 16-bit nonce. Its permutation intentionally preserves the observed Passport legacy assignment variant (not a conventional RC4 KSA swap), matching OpenHongguo's audited change [`fdbb9e31a9a53d92d26276d9a43c9731c6955d57`](https://github.com/xiaobei206/openhongguo/commit/fdbb9e31a9a53d92d26276d9a43c9731c6955d57); the fixed vector is pinned by Core regression tests.
- Plaintext and decrypted expansion are capped at 8 MiB; the envelope is capped at 16 MiB.

These functions must not be applied to general V103/V5 or catalog endpoints. The current provider has a fixed MiniReel request contract and is enabled only for the default V103 phone configuration; injected/custom transports fail closed. Continue reviewing endpoint request parity, identity-generation details, error classification and budget accounting. Live service acceptance and separately authorized playback validation remain open.
