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
