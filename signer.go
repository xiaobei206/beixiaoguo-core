package core

import (
	"context"
	"net/http"
)

// SigningInput is an immutable request snapshot. Method is the effective HTTP
// method (an empty Request.Method is normalized to GET). Body and Profile are
// copied; signers must not log complete values because they may contain identifiers.
type SigningInput struct {
	Method  string
	URL     string
	Body    []byte
	Profile DeviceProfile
}

// Signature carries a final query-bearing URL and signature headers. Origin
// and path must remain unchanged; credentials and framing headers are blocked.
// Signed input requests with a Request.Host that differs from URL.Host are rejected.
type Signature struct {
	URL     string
	Headers http.Header
}

// Signer is a local signing boundary. Implementations must be deterministic
// for given input, honor context, and must not perform hidden network I/O.
type Signer interface {
	Sign(ctx context.Context, input SigningInput) (Signature, error)
}
