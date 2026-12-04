package passport

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestGorgonMatchesPassportRegistrationVector(t *testing.T) {
	got := Gorgon("aid=8662&device_id=0&ts=1800000000", []byte("passport registration test body"), 1800000000, 0x1234)
	const want = "84043412000036401e0f2cd05c97abd52ffdaa16feece34d7df6"
	if got != want {
		t.Fatalf("Passport Gorgon = %s, want %s", got, want)
	}
}

func TestTTDataEncryptDecryptIsDeterministicAndAuthenticated(t *testing.T) {
	seed := bytes.Repeat([]byte{0x5a}, 32)
	plain := []byte(`{"magic_tag":"ss_app_log","header":{"aid":8662},"_gen_time":1800000000123}`)
	first, err := Encrypt(plain, seed)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Encrypt(plain, seed)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("same Passport input and seed did not produce deterministic envelope")
	}
	if got := hex.EncodeToString(first[:6]); got != "746305100000" {
		t.Fatalf("envelope magic = %s", got)
	}
	if !bytes.Equal(first[6:38], seed) {
		t.Fatal("envelope did not preserve its 32-byte seed")
	}
	decoded, err := Decrypt(first)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(decoded, plain) {
		t.Fatalf("decrypted payload = %s, want %s", decoded, plain)
	}

	tampered := append([]byte(nil), first...)
	tampered[len(tampered)-1] ^= 0x40
	if _, err := Decrypt(tampered); err == nil {
		t.Fatal("tampered envelope was accepted")
	}
}

func TestTTDataRejectsMalformedEnvelopesAndOversizedPayloads(t *testing.T) {
	if _, err := Encrypt([]byte("payload"), []byte("short")); err == nil {
		t.Fatal("short encryption seed was accepted")
	}
	if _, err := Decrypt([]byte("not a Passport envelope")); err == nil {
		t.Fatal("invalid envelope was accepted")
	}
	if _, err := Encrypt(bytes.Repeat([]byte("x"), maxPayloadBytes+1), bytes.Repeat([]byte{1}, 32)); err == nil {
		t.Fatal("oversized plaintext was accepted")
	}
}
