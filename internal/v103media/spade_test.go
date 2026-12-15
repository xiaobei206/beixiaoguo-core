package v103media

import (
	"strings"
	"testing"
)

// Public v1.0.3 regression vector: episode 7690261304497458201,
// series 7690184933037329432.
const liveSpade = "nLwSxG6JI85zhT//c7AK4HauO+lzrg7TdZwO0XWrP+J0pDypqQ=="

func TestDeriveSpadeMatchesReferenceVector(t *testing.T) {
	key, err := DeriveSpade(liveSpade)
	if err != nil {
		t.Fatal(err)
	}
	if key.Hex != "1be760855c48a8c86000eeb8c5bb1010" || key.Version != "1" {
		t.Fatalf("derived key = %+v", key)
	}
	if len(key.Hex) != 32 {
		t.Fatalf("AES-128 key hex length = %d, want 32", len(key.Hex))
	}
}

func TestDeriveSpadeMatchesBase64CompatibilityVariants(t *testing.T) {
	cases := []struct {
		name  string
		value string
	}{
		{name: "CRLF line break", value: strings.Replace(liveSpade, "zhT", "zhT\r\n", 1)},
		{name: "non-canonical unused padding bits", value: strings.TrimSuffix(liveSpade, "Q==") + "R=="},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			key, err := DeriveSpade(tc.value)
			if err != nil {
				t.Fatalf("DeriveSpade() error = %v", err)
			}
			if key.Hex != "1be760855c48a8c86000eeb8c5bb1010" || key.Version != "1" {
				t.Fatalf("derived key = %+v", key)
			}
		})
	}
}

func TestDeriveSpadeAcceptsUnpaddedStandardBase64(t *testing.T) {
	key, err := DeriveSpade(strings.TrimRight(liveSpade, "="))
	if err != nil {
		t.Fatal(err)
	}
	if key.Hex != "1be760855c48a8c86000eeb8c5bb1010" || key.Version != "1" {
		t.Fatalf("derived key = %+v", key)
	}
}

func TestDeriveSpadeRejectsMalformedMaterial(t *testing.T) {
	for _, value := range []string{"", "not base64 !!", "AAAA", "MTIzNDU2Nzg5MDEyMzQ1Ng=="} {
		if _, err := DeriveSpade(value); err == nil {
			t.Fatalf("DeriveSpade(%q) accepted invalid material", value)
		}
	}
}
