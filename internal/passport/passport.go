// Package passport contains endpoint-specific Passport TT-data and Gorgon
// compatibility primitives. These primitives are not a general-purpose signer.
package passport

import (
	"bytes"
	"compress/gzip"
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math/bits"
	"time"
)

const (
	seedSize                  = 32
	maxPlaintextBytes         = 8 << 20
	maxCompressedPayloadBytes = 15 << 20
	maxEnvelopeBytes          = 16 << 20
	passportTTSaltHex         = "4dd4c2e6b83162090e52b3c7a6733ba41cb2462b829ab58a196b39db57177524f49baf7f08e8d68d26a72e37c1a95a2f1f05a51892aef2949732b62a38aadd58"
)

var (
	passportTTMagic    = [6]byte{0x74, 0x63, 0x05, 0x10, 0x00, 0x00}
	errInvalidEnvelope = errors.New("invalid Passport TT-data envelope")
)

// EncryptTTData wraps plaintext in the MiniReel Passport tt-data envelope.
//
// The payload is gzip-compressed, authenticated with SHA-512, padded with
// PKCS#7, and encrypted using AES-128-CBC. The supplied 32-byte seed is
// embedded in the envelope and is also used to derive the encryption key and
// IV. This is a legacy compatibility format, not a recommendation for new
// cryptographic designs.
func EncryptTTData(plaintext, seed []byte) ([]byte, error) {
	if len(seed) != seedSize {
		return nil, errors.New("Passport TT-data seed must be 32 bytes")
	}
	if len(plaintext) > maxPlaintextBytes {
		return nil, errors.New("Passport TT-data plaintext exceeds size limit")
	}

	var compressed bytes.Buffer
	writer, err := gzip.NewWriterLevel(&compressed, gzip.BestCompression)
	if err != nil {
		return nil, fmt.Errorf("create Passport gzip writer: %w", err)
	}
	writer.Header.ModTime = time.Unix(0, 0).UTC()
	writer.Header.OS = 0
	if _, err := writer.Write(plaintext); err != nil {
		_ = writer.Close()
		return nil, fmt.Errorf("compress Passport TT-data: %w", err)
	}
	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("finish Passport TT-data compression: %w", err)
	}
	compressedBytes := compressed.Bytes()
	if len(compressedBytes) >= 10 {
		copy(compressedBytes[:10], []byte{0x1f, 0x8b, 8, 0, 0, 0, 0, 0, 0, 0})
	}
	return encryptCompressedTTData(compressedBytes, seed)
}

// DecryptTTData validates and opens a MiniReel Passport tt-data envelope.
// Decompression is bounded to 8 MiB to prevent compressed payload expansion
// from escaping the Core response-size policy.
func DecryptTTData(envelope []byte) ([]byte, error) {
	if len(envelope) > maxEnvelopeBytes ||
		len(envelope) < len(passportTTMagic)+seedSize+sha512.Size+aes.BlockSize ||
		!bytes.Equal(envelope[:len(passportTTMagic)], passportTTMagic[:]) {
		return nil, errInvalidEnvelope
	}

	const headerSize = 6 + seedSize
	ciphertext := envelope[headerSize:]
	if len(ciphertext)%aes.BlockSize != 0 {
		return nil, errInvalidEnvelope
	}

	key, iv, err := deriveTTKey(envelope[len(passportTTMagic):headerSize])
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("create Passport AES cipher: %w", err)
	}
	decrypted := make([]byte, len(ciphertext))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(decrypted, ciphertext)
	if len(decrypted) == 0 {
		return nil, errInvalidEnvelope
	}

	padding := int(decrypted[len(decrypted)-1])
	if padding < 1 || padding > aes.BlockSize || padding > len(decrypted) {
		return nil, errInvalidEnvelope
	}
	paddingOK := 1
	for i := 0; i < padding; i++ {
		paddingOK &= subtle.ConstantTimeByteEq(decrypted[len(decrypted)-1-i], byte(padding))
	}
	if paddingOK != 1 {
		return nil, errInvalidEnvelope
	}
	decrypted = decrypted[:len(decrypted)-padding]
	if len(decrypted) < sha512.Size {
		return nil, errInvalidEnvelope
	}

	compressed := decrypted[sha512.Size:]
	digest := sha512.Sum512(compressed)
	if subtle.ConstantTimeCompare(decrypted[:sha512.Size], digest[:]) != 1 {
		return nil, errors.New("Passport TT-data digest mismatch")
	}

	reader, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return nil, fmt.Errorf("open Passport TT-data gzip payload: %w", err)
	}
	defer reader.Close()

	plaintext, err := io.ReadAll(io.LimitReader(reader, maxPlaintextBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read Passport TT-data gzip payload: %w", err)
	}
	if len(plaintext) > maxPlaintextBytes {
		return nil, errors.New("Passport TT-data plaintext exceeds size limit")
	}
	return plaintext, nil
}

func encryptCompressedTTData(compressed, seed []byte) ([]byte, error) {
	if len(seed) != seedSize {
		return nil, errors.New("Passport TT-data seed must be 32 bytes")
	}
	if len(compressed) == 0 || len(compressed) > maxCompressedPayloadBytes {
		return nil, errors.New("Passport TT-data compressed payload is empty or exceeds size limit")
	}

	digest := sha512.Sum512(compressed)
	payload := make([]byte, 0, sha512.Size+len(compressed)+aes.BlockSize)
	payload = append(payload, digest[:]...)
	payload = append(payload, compressed...)
	padding := aes.BlockSize - len(payload)%aes.BlockSize
	for i := 0; i < padding; i++ {
		payload = append(payload, byte(padding))
	}

	key, iv, err := deriveTTKey(seed)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("create Passport AES cipher: %w", err)
	}
	encrypted := make([]byte, len(payload))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(encrypted, payload)

	envelope := make([]byte, 0, len(passportTTMagic)+seedSize+len(encrypted))
	envelope = append(envelope, passportTTMagic[:]...)
	envelope = append(envelope, seed...)
	envelope = append(envelope, encrypted...)
	if len(envelope) > maxEnvelopeBytes {
		return nil, errors.New("Passport TT-data envelope exceeds size limit")
	}
	return envelope, nil
}

func deriveTTKey(seed []byte) ([]byte, []byte, error) {
	if len(seed) != seedSize {
		return nil, nil, errors.New("Passport TT-data seed must be 32 bytes")
	}
	salt, err := hex.DecodeString(passportTTSaltHex)
	if err != nil {
		return nil, nil, fmt.Errorf("decode Passport TT-data salt: %w", err)
	}
	first := sha512.Sum512(seed)
	material := make([]byte, 0, len(first)+len(salt))
	material = append(material, first[:]...)
	material = append(material, salt...)
	derived := sha512.Sum512(material)
	return derived[:16], derived[16:32], nil
}

// Gorgon returns the 26-byte hexadecimal Passport Gorgon variant used by the
// MiniReel device-registration endpoint. It is deliberately separate from
// the V103/V5 request signers; do not apply it to other endpoint families.
func Gorgon(query string, body []byte, timestamp uint32, nonce uint16) string {
	queryDigest := md5.Sum([]byte(query))
	var bodyDigest [md5.Size]byte
	if len(body) > 0 {
		bodyDigest = md5.Sum(body)
	}

	var data [20]byte
	copy(data[0:4], queryDigest[:4])
	copy(data[4:8], bodyDigest[:4])
	copy(data[12:16], passportLE32(67503104))
	data[16] = byte(timestamp >> 24)
	data[17] = byte(timestamp >> 16)
	data[18] = byte(timestamp >> 8)
	data[19] = byte(timestamp)

	key := [8]byte{0x4a, 0, 0x16, byte(nonce >> 8), 0x47, 0x6c, 0, byte(nonce)}
	var state [256]byte
	for i := range state {
		state[i] = byte(i)
	}
	j := 0
	for i := 0; i < len(state); i++ {
		j = (j + int(state[i]) + int(key[i%len(key)])) & 0xff
		// Passport's endpoint-specific permutation uses this legacy assignment
		// variant rather than the usual RC4 KSA swap.
		state[i] = state[j]
	}
	j = 0
	for i := range data {
		j = (j + int(state[i+1])) & 0xff
		value := state[j]
		state[i+1] = value
		data[i] ^= state[(int(value)*2)&0xff]
	}

	snapshot := data
	for i := range data {
		rotated := bits.RotateLeft8(snapshot[i], 4)
		next := snapshot[(i+1)%len(snapshot)]
		data[i] = ^(bits.Reverse8(rotated^next) ^ 20)
	}

	signature := make([]byte, 0, 26)
	signature = append(signature, 0x84, 0x04, byte(nonce), byte(nonce>>8), 0, 0)
	signature = append(signature, data[:]...)
	return hex.EncodeToString(signature)
}

func passportLE32(value uint32) []byte {
	return []byte{byte(value), byte(value >> 8), byte(value >> 16), byte(value >> 24)}
}
