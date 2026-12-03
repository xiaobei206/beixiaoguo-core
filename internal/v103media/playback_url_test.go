package v103media

import "testing"

func TestDecodePlaybackURLVariants(t *testing.T) {
	const clear = "https://media.invalid/clear.mp4"
	got, err := DecodePlaybackURL(clear, "")
	if err != nil || got != clear {
		t.Fatalf("clear URL = %q, err=%v", got, err)
	}
	const encoded = "aHR0cHM6Ly9tZWRpYS5pbnZhbGlkL2VuY29kZWQubXA0"
	got, err = DecodePlaybackURL(encoded, "")
	if err != nil || got != "https://media.invalid/encoded.mp4" {
		t.Fatalf("base64 URL = %q, err=%v", got, err)
	}
	const seed = "dGVzdC1zZWVkLXYxMDM"
	const wrapped = "qAABAC3Indh9FzIRFBFywbeOOkWa5TAtI2JZyqmTROxWtvLBvD5XugZSpUMsCBQTUceMrQ"
	got, err = DecodePlaybackURL(wrapped, seed)
	if err != nil || got != "https://media.invalid/encrypted.mp4" {
		t.Fatalf("key_seed URL = %q, err=%v", got, err)
	}
}

func TestDecodePlaybackURLRejectsMalformedEnvelope(t *testing.T) {
	for _, test := range []struct{ value, seed string }{
		{"", ""},
		{"not base64 !", ""},
		{"qAAB", "c2VlZA"},
		{"qAABAC3Indh9FzIRFBFywbeOOkWa5TAtI2JZyqmTROxWtvLBvD5XugZSpUMsCBQTUceMrQ", ""},
	} {
		if _, err := DecodePlaybackURL(test.value, test.seed); err == nil {
			t.Fatalf("DecodePlaybackURL(%q) accepted malformed input", test.value)
		}
	}
}
