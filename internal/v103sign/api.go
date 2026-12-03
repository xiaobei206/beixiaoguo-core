// Package v103sign implements the request-signature family used by the
// openhongguo v1.0.3 reference implementation. See README.md and LICENSE.
// This code is isolated from the Core HTTP client so callers can enforce
// origin/path invariants around the returned query and headers.
package v103sign

// SignRequest signs an ordered query and optional body for an absolute API path.
// The returned query contains the selected ts and _rticket values. Entropy may
// be nil to draw fresh random values. The signing code performs no network I/O.
func SignRequest(path string, pairs [][2]string, nowMillis int64, deviceID, versionName string, body []byte, entropy *Entropy) (string, map[string]string) {
	return signRequest(path, pairs, nowMillis, deviceID, versionName, body, entropy)
}
