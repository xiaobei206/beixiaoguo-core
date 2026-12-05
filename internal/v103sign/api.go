// Package v103sign implements the request-signature family used by the
// openhongguo v1.0.3 reference implementation. See README.md and LICENSE.
// This code is isolated from the Core HTTP client so callers can enforce
// origin/path invariants around the returned query and headers.
package v103sign

// SignRequest signs an ordered query and optional body using the legacy
// timestamp-only request family. New Core paths should use the error-returning
// SignLegacyRequest or the distinct SignRequestV3 entry point.
func SignRequest(path string, pairs [][2]string, nowMillis int64, deviceID, versionName string, body []byte, entropy *Entropy) (string, map[string]string) {
	return signRequest(path, pairs, nowMillis, deviceID, versionName, body, entropy)
}

// SignRequestV3 signs an ordered query and optional body for an absolute HTTPS
// request URL without query or fragment. It emits full Argus/Ladon envelopes
// and uses branch-0 ticket selection. The Medusa wire format hashes query/body
// data; it intentionally does not include the URL origin.
func SignRequestV3(baseURL string, pairs [][2]string, nowMillis int64, deviceID, versionName string, body []byte, entropy *Entropy) (string, map[string]string, error) {
	return signRequestV3(baseURL, pairs, nowMillis, deviceID, versionName, body, entropy)
}

// SignLegacyRequest signs the older GET/POST request family. It intentionally
// emits timestamp-only Argus/Ladon values and selects the historical non-branch-1
// ticket, unlike SignRequestV3 and the playback V5 signer.
func SignLegacyRequest(path string, pairs [][2]string, nowMillis int64, deviceID, versionName string, body []byte, entropy *Entropy) (string, map[string]string, error) {
	return signLegacyRequest(path, pairs, nowMillis, deviceID, versionName, body, entropy)
}

