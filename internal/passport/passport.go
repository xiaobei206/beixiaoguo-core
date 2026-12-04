// Package passport implements the bounded tt-data envelope and Passport
// registration Gorgon profile used by the isolated MiniReel playback identity.
package passport

import (
	"bytes"
	"compress/gzip"
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"io"
	"math/bits"
	"time"
)

var ttMagic = []byte{0x74, 0x63, 0x05, 0x10, 0x00, 0x00}

const (
	maxPayloadBytes  = 8 << 20
	maxEnvelopeBytes = 9 << 20
	saltHex          = "4dd4c2e6b83162090e52b3c7a6733ba41cb2462b829ab58a196b39db57177524f49baf7f08e8d68d26a72e37c1a95a2f1f05a51892aef2949732b62a38aadd58"
)

// Encrypt builds a Passport tt-data envelope. The seed must be 32 bytes and is
// carried in the envelope so the receiver can derive the AES key and IV.
func Encrypt(payload, seed []byte) ([]byte, error) {
	if len(seed) != 32 {
		return nil, errors.New("Passport seed must be 32 bytes")
	}
	if len(payload) > maxPayloadBytes {
		return nil, errors.New("Passport payload exceeds the 8 MiB limit")
	}

	var compressed bytes.Buffer
	writer, err := gzip.NewWriterLevel(&compressed, gzip.BestCompression)
	if err != nil {
		return nil, err
	}
	writer.Header.ModTime = time.Unix(0, 0).UTC()
	writer.Header.OS = 0
	if _, err := writer.Write(payload); err != nil {
		_ = writer.Close()
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	zipBody := compressed.Bytes()
	if len(zipBody) < 10 {
		return nil, errors.New("Passport gzip header is incomplete")
	}
	copy(zipBody[:10], []byte{0x1f, 0x8b, 8, 0, 0, 0, 0, 0, 0, 0})

	digest := sha512.Sum512(zipBody)
	authenticated := make([]byte, 0, sha512.Size+len(zipBody)+aes.BlockSize)
	authenticated = append(authenticated, digest[:]...)
	authenticated = append(authenticated, zipBody...)
	padding := aes.BlockSize - len(authenticated)%aes.BlockSize
	for i := 0; i < padding; i++ {
		authenticated = append(authenticated, byte(padding))
	}

	key, iv := deriveKey(seed)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	ciphertext := make([]byte, len(authenticated))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(ciphertext, authenticated)

	envelope := make([]byte, 0, len(ttMagic)+len(seed)+len(ciphertext))
	envelope = append(envelope, ttMagic...)
	envelope = append(envelope, seed...)
	envelope = append(envelope, ciphertext...)
	return envelope, nil
}

// Decrypt validates a Passport tt-data envelope and returns its bounded gzip
// payload. It checks the SHA-512 digest before exposing any plaintext.
func Decrypt(envelope []byte) ([]byte, error) {
	if len(envelope) < 6+32+80 || len(envelope) > maxEnvelopeBytes ||
		!bytes.Equal(envelope[:6], ttMagic) || (len(envelope)-38)%aes.BlockSize != 0 {
		return nil, errors.New("invalid Passport tt-data envelope")
	}
	key, iv := deriveKey(envelope[6:38])
	ciphertext := envelope[38:]
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	authenticated := make([]byte, len(ciphertext))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(authenticated, ciphertext)
	if len(authenticated) == 0 {
		return nil, errors.New("empty Passport tt-data payload")
	}
	padding := int(authenticated[len(authenticated)-1])
	if padding < 1 || padding > aes.BlockSize || padding > len(authenticated) {
		return nil, errors.New("invalid Passport tt-data padding")
	}
	for _, value := range authenticated[len(authenticated)-padding:] {
		if int(value) != padding {
			return nil, errors.New("invalid Passport tt-data padding")
		}
	}
	authenticated = authenticated[:len(authenticated)-padding]
	if len(authenticated) <= sha512.Size {
		return nil, errors.New("Passport tt-data digest is missing")
	}
	compressed := authenticated[sha512.Size:]
	digest := sha512.Sum512(compressed)
	if !bytes.Equal(authenticated[:sha512.Size], digest[:]) {
		return nil, errors.New("Passport tt-data digest mismatch")
	}
	reader, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return nil, errors.New("invalid Passport gzip payload")
	}
	defer reader.Close()
	plain, err := io.ReadAll(io.LimitReader(reader, maxPayloadBytes+1))
	if err != nil {
		return nil, errors.New("unable to read Passport gzip payload")
	}
	if len(plain) > maxPayloadBytes {
		return nil, errors.New("Passport payload exceeds the 8 MiB limit")
	}
	return plain, nil
}

func deriveKey(seed []byte) ([]byte, []byte) {
	first := sha512.Sum512(seed)
	salt, _ := hex.DecodeString(saltHex)
	material := make([]byte, 0, len(first)+len(salt))
	material = append(material, first[:]...)
	material = append(material, salt...)
	derived := sha512.Sum512(material)
	return derived[:16], derived[16:32]
}

// Gorgon builds the Passport registration endpoint's Gorgon header. It has a
// separate input and flag profile from the playback V5/catalog signers.
func Gorgon(query string, body []byte, timestamp uint32, nonce uint16) string {
	queryDigest := md5.Sum([]byte(query))
	bodyDigest := [16]byte{}
	if len(body) != 0 {
		bodyDigest = md5.Sum(body)
	}
	var input [20]byte
	copy(input[0:4], queryDigest[:4])
	copy(input[4:8], bodyDigest[:4])
	input[12] = byte(67503104)
	input[13] = byte(67503104 >> 8)
	input[14] = byte(67503104 >> 16)
	input[15] = byte(67503104 >> 24)
	input[16] = byte(timestamp >> 24)
	input[17] = byte(timestamp >> 16)
	input[18] = byte(timestamp >> 8)
	input[19] = byte(timestamp)

	key := [8]byte{0x4a, 0, 0x16, byte(nonce >> 8), 0x47, 0x6c, 0, byte(nonce)}
	var state [256]byte
	for i := range state {
		state[i] = byte(i)
	}
	j := 0
	for i := 0; i < len(state); i++ {
		j = (j + int(state[i]) + int(key[i%len(key)])) & 255
		state[i] = state[j]
	}
	j = 0
	for i := range input {
		j = (j + int(state[i+1])) & 255
		value := state[j]
		state[i+1] = value
		input[i] ^= state[(int(value)*2)&255]
	}

	mixed := input
	for i := range input {
		rotated := bits.RotateLeft8(mixed[i], 4)
		next := mixed[(i+1)%len(mixed)]
		input[i] = ^(bits.Reverse8(rotated^next) ^ 20)
	}
	out := []byte{0x84, 0x04, byte(nonce), byte(nonce >> 8), 0, 0}
	out = append(out, input[:]...)
	return hex.EncodeToString(out)
}
