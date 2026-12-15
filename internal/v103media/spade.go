// Package v103media contains the v1.0.3 media URL and wrapped-key
// compatibility routines. The Spade derivation is a behaviour-compatible
// reimplementation of the reference player's content-key transformation.
package v103media

import (
	"encoding/base64"
	"errors"
	"strings"
)

// ErrInvalidSpadeMaterial reports a wrapped content key this package cannot read.
var ErrInvalidSpadeMaterial = errors.New("v1.0.3 media: unrecognized spade material")

// SpadeKey is one recovered per-representation content key.
type SpadeKey struct {
	// Hex is the AES content key as lowercase hex.
	Hex string
	// Version is the scheme marker the player reads next to the key.
	Version string
}

// DeriveSpade recovers the content key from a base64 encrypt_info.spade_a value.
func DeriveSpade(spadeA string) (SpadeKey, error) {
	material := strings.TrimSpace(spadeA)
	raw, err := base64.StdEncoding.DecodeString(material)
	// Keep the unpadded fallback narrow: only use it when the input contains
	// no padding character, matching the upstream reference parser.
	if err != nil && !strings.Contains(material, "=") {
		raw, err = base64.RawStdEncoding.DecodeString(material)
	}
	if err != nil || len(raw) < 4 {
		return SpadeKey{}, ErrInvalidSpadeMaterial
	}
	marker := int(raw[0] ^ raw[1] ^ raw[2])
	prefixLen := marker - 0x30
	if prefixLen < 1 || prefixLen > len(raw) {
		return SpadeKey{}, ErrInvalidSpadeMaterial
	}
	// Add the positive offset before subtracting marker. Rust's checked subtraction
	// previously rejected the valid live vector when marker exceeded len(raw).
	outLen := len(raw) + 0x2f - marker
	if outLen < 2 || 1+outLen > len(raw) {
		return SpadeKey{}, ErrInvalidSpadeMaterial
	}
	buf := append([]byte(nil), raw[1:1+outLen]...)

	// The marker bytes are the two bytes before the tail window xored with
	// every byte of that window.
	tail := len(raw) - prefixLen
	if tail-2 < 0 || tail > len(raw) {
		return SpadeKey{}, ErrInvalidSpadeMaterial
	}
	b16, b14 := raw[tail-2], raw[tail-1]
	tag := make([]byte, prefixLen)
	for i := range tag {
		if i+tail >= len(raw) {
			return SpadeKey{}, ErrInvalidSpadeMaterial
		}
		tag[i] = b14 ^ b16 ^ raw[i+tail]
	}
	tagText := string(tag)
	scrambleSpade(buf, strings.HasPrefix(tagText, "app_v2") || strings.HasPrefix(tagText, "web_v2"))

	versionLen := hexDigit(buf[0])
	if versionLen < 1 || versionLen >= outLen {
		return SpadeKey{}, ErrInvalidSpadeMaterial
	}
	keyLen := outLen - versionLen
	hexKey := string(buf[1:keyLen])
	if hexKey == "" || len(hexKey)%2 != 0 {
		return SpadeKey{}, ErrInvalidSpadeMaterial
	}
	for i := 0; i < len(hexKey); i++ {
		if hexDigit(hexKey[i]) < 0 {
			return SpadeKey{}, ErrInvalidSpadeMaterial
		}
	}
	return SpadeKey{Hex: strings.ToLower(hexKey), Version: string(buf[keyLen:])}, nil
}

func scrambleSpade(buf []byte, v2 bool) {
	if v2 {
		last := len(buf) - 1
		for i := 0; i+1 < len(buf); i += 2 {
			buf[i], buf[i+1] = buf[i+1], buf[i]
			if i == last-2 {
				break
			}
		}
	}
	var prev, cur byte = 0x55, 0xfa
	for i := range buf {
		b := buf[i]
		term := -byte(0x15 + popcountSpade(uint32(i)))
		if i%2 == 0 {
			if v2 {
				buf[i] = (cur ^ b) - prev + term
			} else {
				buf[i] = term + (cur ^ b)
			}
			cur = b
		} else {
			if v2 {
				buf[i] = (prev ^ b) - prev + term
			} else {
				buf[i] = term + (prev ^ b)
			}
			prev = b
		}
	}
}

func popcountSpade(v uint32) int {
	return int(bits8Spade(byte(v)) + bits8Spade(byte(v>>8)) + bits8Spade(byte(v>>16)) + bits8Spade(byte(v>>24)))
}

func bits8Spade(v byte) byte {
	var n byte
	for v != 0 {
		v &= v - 1
		n++
	}
	return n
}

func hexDigit(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	}
	return -1
}
