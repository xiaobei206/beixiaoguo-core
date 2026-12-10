// Package v103media contains the v1.0.3 media URL and wrapped-key
// compatibility routines. It performs no network I/O and returns explicit
// errors for malformed envelopes.
package v103media

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"strings"
)

// DecodePlaybackURL accepts a clear URL, a base64 URL, or an AES-CBC wrapped
// URL using the episode model's key_seed.
func DecodePlaybackURL(value, seed string) (string, error) {
	value = strings.TrimSpace(value)
	if strings.HasPrefix(value, "https://") || strings.HasPrefix(value, "http://") {
		return value, nil
	}
	raw, err := decodePlaybackBase64(value)
	if err != nil || len(raw) == 0 {
		return "", errors.New("playback URL is not encoded data")
	}
	if raw[0] == 0xa8 {
		if len(raw) < 20 || raw[2] != 1 || raw[3] != 0 || (len(raw)-4)%aes.BlockSize != 0 {
			return "", errors.New("playback URL envelope is invalid")
		}
		seedBytes, err := decodePlaybackBase64(seed)
		if err != nil || len(seedBytes) == 0 {
			return "", errors.New("playback URL seed is missing or invalid")
		}
		keyConstants := []byte{
			0x4d, 0xd4, 0xc2, 0xe6, 0xb8, 0x31, 0x62, 0x09, 0x0e, 0x52, 0xb3, 0xc7, 0xa6, 0x73, 0x3b, 0xa4,
			0x1c, 0xb2, 0x46, 0x2b, 0x82, 0x9a, 0xb5, 0x8a, 0x19, 0x6b, 0x39, 0xdb, 0x57, 0x17, 0x75, 0x24,
			0xf4, 0x9b, 0xaf, 0x7f, 0x08, 0xe8, 0xd6, 0x8d, 0x26, 0xa7, 0x2e, 0x37, 0xc1, 0xa9, 0x5a, 0x2f,
			0x1f, 0x05, 0xa5, 0x18, 0x92, 0xae, 0xf2, 0x94, 0x97, 0x32, 0xb6, 0x2a, 0x38, 0xaa, 0xdd, 0x58,
		}
		first := sha512.Sum512(seedBytes)
		material := append(append([]byte(nil), first[:]...), keyConstants...)
		key := sha512.Sum512(material)
		block, err := aes.NewCipher(key[:16])
		if err != nil {
			return "", err
		}
		plain := make([]byte, len(raw)-4)
		cipher.NewCBCDecrypter(block, key[16:32]).CryptBlocks(plain, raw[4:])
		padding := int(plain[len(plain)-1])
		paddingOK := subtle.ConstantTimeLessOrEq(1, padding)
		paddingOK &= subtle.ConstantTimeLessOrEq(padding, aes.BlockSize)
		paddingOK &= subtle.ConstantTimeLessOrEq(padding, len(plain))
		// Always inspect one complete block; do not let the decoded padding
		// value control the number of byte comparisons.
		for i := 1; i <= aes.BlockSize; i++ {
			equal := subtle.ConstantTimeByteEq(plain[len(plain)-i], byte(padding))
			withinPadding := subtle.ConstantTimeLessOrEq(i, padding)
			paddingOK &= subtle.ConstantTimeSelect(withinPadding, equal, 1)
		}
		if paddingOK != 1 {
			return "", errors.New("playback URL padding is invalid")
		}
		raw = plain[:len(plain)-padding]
	}
	decoded := strings.TrimSpace(strings.TrimRight(string(raw), "\x00"))
	if !strings.HasPrefix(decoded, "https://") && !strings.HasPrefix(decoded, "http://") {
		return "", errors.New("decoded playback URL is not HTTP(S)")
	}
	return decoded, nil
}

func decodePlaybackBase64(value string) ([]byte, error) {
	value = strings.NewReplacer("+", "-", "/", "_").Replace(strings.TrimSpace(value))
	return base64.RawURLEncoding.DecodeString(strings.TrimRight(value, "="))
}
