package core

import (
	"encoding/json"
	"testing"
)

func TestV103WireStringAcceptedValues(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{name: "quoted string", raw: `"2550万热度"`, want: "2550万热度"},
		{name: "escaped string", raw: `"title\\u0020with\\u0020spaces"`, want: "title with spaces"},
		{name: "integer", raw: "123", want: "123"},
		{name: "negative decimal", raw: "-1.25", want: "-1.25"},
		{name: "exponent", raw: "1e3", want: "1e3"},
		{name: "null represents an absent optional value", raw: "null", want: ""},
		{name: "empty raw message represents an absent optional value", raw: "", want: ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := v103WireString(json.RawMessage(test.raw))
			if err != nil {
				t.Fatalf("v103WireString(%q) returned error: %v", test.raw, err)
			}
			if got != test.want {
				t.Fatalf("v103WireString(%q) = %q, want %q", test.raw, got, test.want)
			}
		})
	}
}

func TestV103WireStringRejectsNonScalarValues(t *testing.T) {
	for _, raw := range []string{`true`, `false`, `{}`, `[]`, `[1]`, `{"value":"123"}`} {
		t.Run(raw, func(t *testing.T) {
			if got, err := v103WireString(json.RawMessage(raw)); err == nil {
				t.Fatalf("v103WireString(%q) = %q, want an error", raw, got)
			}
		})
	}
}
