package core

import "testing"

func TestContentUnavailableErrorCodeIsStable(t *testing.T) {
	if got := string(CodeContentUnavailable); got != "content_unavailable" {
		t.Fatalf("content-unavailable error code = %q, want content_unavailable", got)
	}
	err := newCoreError(CodeContentUnavailable, "catalog", nil)
	if got := ErrorCodeOf(err); got != CodeContentUnavailable {
		t.Fatalf("ErrorCodeOf(content-unavailable) = %q, want %q", got, CodeContentUnavailable)
	}
}
