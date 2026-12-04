package passport

import (
	"bytes"
	"compress/gzip"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha512"
	"encoding/hex"
	"testing"
)

func TestEncryptCompressedTTDataMatchesDeterministicEnvelopeVector(t *testing.T) {
	seed := bytes.Repeat([]byte{0x31}, seedSize)
	compressed := mustDecodeHex(t, "1f8b0800000000000200ab562a4b4d2ec92f52b2522a482c2e2ec82f2ad12d29d14d492c4954aa05003f2ac8ba1d000000")
	want := mustDecodeHex(t, "7463051000003131313131313131313131313131313131313131313131313131313131313131656d882a011060a6aae05479ab60078f7e7051ad88669f205662c4684b1c9a181a31f5573c471c95b8ccaf648dfd36bb4422c391076653b97d632a8e4b5aa2169e80d5186c3a379899bc385c9c05e84b4f6bd98955c44b198363dfaee70b18c7c8081ebdde724b4a25f7a4554841cd34ffb2077de8821df8400eae7c8038c4f3")
	got, err := encryptCompressedTTData(compressed, seed)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("Passport TT-data envelope = %x, want %x", got, want)
	}
}

func TestDecryptTTDataKnownEnvelopeVector(t *testing.T) {
	envelope := mustDecodeHex(t, "7463051000003131313131313131313131313131313131313131313131313131313131313131656d882a011060a6aae05479ab60078f7e7051ad88669f205662c4684b1c9a181a31f5573c471c95b8ccaf648dfd36bb4422c391076653b97d632a8e4b5aa2169e80d5186c3a379899bc385c9c05e84b4f6bd98955c44b198363dfaee70b18c7c8081ebdde724b4a25f7a4554841cd34ffb2077de8821df8400eae7c8038c4f3")
	got, err := DecryptTTData(envelope)
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"vector":"passport-tt-data"}`
	if string(got) != want {
		t.Fatalf("decrypted body = %q, want %q", got, want)
	}
}

func TestEncryptDecryptTTDataIsDeterministicAndRoundTrips(t *testing.T) {
	seed := bytes.Repeat([]byte{0x5a}, seedSize)
	plain := []byte(`{"magic_tag":"ss_app_log","header":{"cdid":"fixture"},"_gen_time":1800000000123}`)
	first, err := EncryptTTData(plain, seed)
	if err != nil {
		t.Fatal(err)
	}
	second, err := EncryptTTData(plain, seed)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("identical Passport TT-data inputs produced different envelopes")
	}
	got, err := DecryptTTData(first)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, plain) {
		t.Fatalf("round-trip plaintext = %q, want %q", got, plain)
	}
}

func TestTTDataRejectsInvalidSeedsAndTampering(t *testing.T) {
	plain := []byte("registration fixture")
	if _, err := EncryptTTData(bytes.Repeat([]byte("x"), maxPlaintextBytes+1), bytes.Repeat([]byte{0x11}, seedSize)); err == nil {
		t.Fatal("EncryptTTData accepted oversized plaintext")
	}
	if _, err := EncryptTTData(plain, make([]byte, seedSize-1)); err == nil {
		t.Fatal("EncryptTTData accepted a non-32-byte seed")
	}
	if _, err := encryptCompressedTTData([]byte("compressed"), make([]byte, seedSize+1)); err == nil {
		t.Fatal("encryptCompressedTTData accepted a non-32-byte seed")
	}
	envelope, err := EncryptTTData(plain, bytes.Repeat([]byte{0x21}, seedSize))
	if err != nil {
		t.Fatal(err)
	}
	for name, mutate := range map[string]func([]byte){
		"magic":      func(value []byte) { value[0] ^= 1 },
		"ciphertext": func(value []byte) { value[len(value)-1] ^= 1 },
		"truncated":  func(value []byte) { value = value[:len(value)-1] },
	} {
		t.Run(name, func(t *testing.T) {
			candidate := append([]byte(nil), envelope...)
			if name == "truncated" {
				candidate = candidate[:len(candidate)-1]
			} else {
				mutate(candidate)
			}
			if _, err := DecryptTTData(candidate); err == nil {
				t.Fatal("tampered Passport TT-data envelope was accepted")
			}
		})
	}
	if _, err := DecryptTTData(nil); err == nil {
		t.Fatal("DecryptTTData accepted an empty envelope")
	}
}

func TestTTDataRejectsExpansionBeyondPlaintextLimit(t *testing.T) {
	plain := bytes.Repeat([]byte("x"), maxPlaintextBytes+1)
	var compressed bytes.Buffer
	writer, err := gzip.NewWriterLevel(&compressed, gzip.BestCompression)
	if err != nil {
		t.Fatal(err)
	}
	writer.Header.ModTime = writer.Header.ModTime.UTC()
	writer.Header.OS = 0
	if _, err := writer.Write(plain); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	envelope, err := encryptCompressedTTData(compressed.Bytes(), bytes.Repeat([]byte{0x44}, seedSize))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := DecryptTTData(envelope); err == nil {
		t.Fatal("DecryptTTData accepted an oversized decompressed payload")
	}
}

func TestEncryptTTDataUsesCanonicalMiniReelGzipHeader(t *testing.T) {
	seed := bytes.Repeat([]byte{0x3c}, seedSize)
	envelope, err := EncryptTTData([]byte(`{"header":"fixture"}`), seed)
	if err != nil {
		t.Fatal(err)
	}
	if len(envelope) < 38+aes.BlockSize {
		t.Fatalf("Passport envelope unexpectedly short: %d", len(envelope))
	}
	key, iv, err := deriveTTKey(envelope[6:38])
	if err != nil {
		t.Fatal(err)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	ciphertext := envelope[38:]
	decrypted := make([]byte, len(ciphertext))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(decrypted, ciphertext)
	padding := int(decrypted[len(decrypted)-1])
	if padding < 1 || padding > aes.BlockSize || padding > len(decrypted) {
		t.Fatalf("invalid padding in locally generated envelope: %d", padding)
	}
	decrypted = decrypted[:len(decrypted)-padding]
	if len(decrypted) <= sha512.Size {
		t.Fatal("generated envelope omitted its digest or gzip body")
	}
	compressed := decrypted[sha512.Size:]
	want := []byte{0x1f, 0x8b, 8, 0, 0, 0, 0, 0, 0, 0}
	if !bytes.Equal(compressed[:10], want) {
		t.Fatalf("canonical MiniReel gzip header = %x, want %x", compressed[:10], want)
	}
}

func TestPassportGorgonMatchesDeterministicVector(t *testing.T) {
	got := Gorgon("aid=8662&device_id=0&ts=1800000000", []byte("passport registration test body"), 1800000000, 0x1234)
	const want = "84043412000036401e0f2cd05c97abd52ffdaa16feece34d7df6"
	if got != want {
		t.Fatalf("Passport Gorgon = %q, want %q", got, want)
	}
	if len(got) != 52 {
		t.Fatalf("Passport Gorgon length = %d, want 52 hex characters", len(got))
	}
}

func mustDecodeHex(t *testing.T, value string) []byte {
	t.Helper()
	decoded, err := hex.DecodeString(value)
	if err != nil {
		t.Fatal(err)
	}
	return decoded
}
