// Adapted from xiaobei206/openhongguo v1.0.3 internal/protocol/sign.
// Changes for Beixiaoguo Core: package renamed to v103sign. See the
// package README.md and LICENSE for source provenance and license terms.
package v103sign

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// SignGET builds one legacy GET query and its timestamp-only signature headers.
// pairs are encoded in the given order. ts and _rticket are appended.
// A nil entropy draws fresh random fields. Header values are not logged here.
func SignGET(pairs [][2]string, nowMillis int64, deviceID, versionName string, entropy *Entropy) (string, map[string]string) {
	return signRequest("/reading/bookapi/search/tab/v", pairs, nowMillis, deviceID, versionName, nil, entropy)
}

// SignPOST builds one legacy POST signature. The returned headers include the body stub.
// The caller must send the same body bytes that were signed.
func SignPOST(path string, pairs [][2]string, nowMillis int64, deviceID, versionName string, body []byte, entropy *Entropy) (string, map[string]string) {
	return signRequest(path, pairs, nowMillis, deviceID, versionName, body, entropy)
}

func signRequest(path string, pairs [][2]string, nowMillis int64, deviceID, versionName string, body []byte, entropy *Entropy) (string, map[string]string) {
	query, headers, err := signLegacyRequest(path, pairs, nowMillis, deviceID, versionName, body, entropy)
	if err != nil {
		return "", nil
	}
	return query, headers
}

// signLegacyRequest implements the legacy catalog GET/POST signature family.
// It is deliberately separate from signRequestV3: legacy requests select a
// ticket whose F13 branch is not 1 and use timestamp-only Argus/Ladon headers.
func signLegacyRequest(path string, pairs [][2]string, nowMillis int64, deviceID, versionName string, body []byte, entropy *Entropy) (string, map[string]string, error) {
	const maxInt64 = int64(^uint64(0) >> 1)
	if nowMillis <= 0 || nowMillis > maxInt64-32 {
		return "", nil, fmt.Errorf("legacy signing timestamp is out of range")
	}
	if path == "" || !strings.HasPrefix(path, "/") || strings.ContainsAny(path, "?#") || strings.Contains(path, "\\") {
		return "", nil, fmt.Errorf("legacy signing path must be an absolute path without query or fragment")
	}
	if deviceID == "" || versionName == "" || strings.ContainsAny(deviceID, "\r\n") || strings.ContainsAny(versionName, "\r\n") {
		return "", nil, fmt.Errorf("legacy signing device and version are required")
	}
	for _, pair := range pairs {
		if pair[0] == "ts" || pair[0] == "_rticket" {
			return "", nil, fmt.Errorf("legacy signing input already contains timestamp fields")
		}
	}

	ent := Entropy{}
	if entropy != nil {
		ent = *entropy
	} else {
		ent = drawEntropy(nowMillis)
	}
	hasBody := body != nil
	bodyMD5 := [16]byte{}
	if hasBody {
		bodyMD5 = md5Raw(body)
	}

	var query string
	var ticket uint64
	var khronos uint32
	for offset := uint64(0); offset < 32; offset++ {
		ticket = uint64(nowMillis) + offset
		khronos = uint32(ticket / 1000)
		withTicket := append([][2]string(nil), pairs...)
		withTicket = append(withTicket,
			[2]string{"ts", strconv.FormatUint(uint64(khronos), 10)},
			[2]string{"_rticket", strconv.FormatUint(ticket, 10)},
		)
		candidate := encodeQuery(withTicket)
		queryHash := sm3Sum([]byte(candidate))
		if branchOf(queryHash[:], bodyMD5[:], le32(khronos)) != 1 {
			query = candidate
			break
		}
	}
	if query == "" {
		return "", nil, fmt.Errorf("legacy signing ticket branch unavailable within 32 candidates")
	}
	if ent.NowSecs == 0 {
		ent.NowSecs = int64(khronos)
	}

	rawURL := "https://reading.snssdk.com" + path + "?" + query
	headers := map[string]string{
		"Accept":                    "application/json; charset=utf-8,application/x-protobuf",
		"x-xs-from-web":             "0",
		"x-ss-req-ticket":           strconv.FormatUint(ticket, 10),
		"x-tt-request-tag":          "t=0;n=0",
		"sdk-version":               "2",
		"passport-sdk-version":      "50561",
		"x-vc-bdturing-sdk-version": "3.7.2.cn",
		"x-khronos":                 strconv.FormatUint(uint64(khronos), 10),
		"x-ladon":                   base64.StdEncoding.EncodeToString(be32(khronos)),
		"x-argus":                   base64.StdEncoding.EncodeToString(le32(khronos)),
		"x-gorgon":                  xGorgon(query, body, hasBody, khronos, ent.GorgonRandom),
		"x-helios":                  assembleHelios(khronos, ent.HeliosRandom),
		"x-medusa":                  assembleMedusa(rawURL, body, hasBody, khronos, deviceID, versionName, ent),
	}
	if hasBody {
		headers["Content-Type"] = "application/json; charset=UTF-8"
		headers["x-ss-stub"] = strings.ToUpper(hex.EncodeToString(bodyMD5[:]))
	}
	return query, headers, nil
}

func signRequestV3(baseURL string, pairs [][2]string, nowMillis int64, deviceID, versionName string, body []byte, entropy *Entropy) (string, map[string]string, error) {
	if nowMillis <= 0 {
		return "", nil, fmt.Errorf("signing timestamp must be positive")
	}
	base, err := url.Parse(baseURL)
	if err != nil || base.Scheme != "https" || base.Host == "" || base.User != nil || base.Opaque != "" ||
		base.RawQuery != "" || base.Fragment != "" || base.Path == "" {
		return "", nil, fmt.Errorf("signing base URL must be an absolute HTTPS URL without query or fragment")
	}

	ent := Entropy{}
	if entropy != nil {
		ent = *entropy
	} else {
		ent = drawEntropy(nowMillis)
	}
	hasBody := body != nil
	bodyMD5 := make([]byte, 16)
	if hasBody {
		sum := md5Raw(body)
		bodyMD5 = sum[:]
	}

	// sign_v3 holds ts constant while probing the request-ticket milliseconds.
	// The current profile accepts branch 0 and allows 128 candidates.
	khronos := uint32(nowMillis / 1000)
	var query string
	var ticket uint64
	for offset := uint64(0); offset < 128; offset++ {
		ticket = uint64(nowMillis) + offset
		withTicket := append([][2]string(nil), pairs...)
		setV3QueryParam(&withTicket, "ts", strconv.FormatUint(uint64(khronos), 10))
		setV3QueryParam(&withTicket, "_rticket", strconv.FormatUint(ticket, 10))
		query = encodeV3Query(withTicket)
		sum := sm3Sum([]byte(query))
		if branchOf(sum[:], bodyMD5, le32(khronos)) == 0 {
			break
		}
		query = ""
	}
	if query == "" {
		return "", nil, fmt.Errorf("sign_v3 branch selection unavailable within 128 ticket candidates")
	}
	if ent.NowSecs == 0 {
		ent.NowSecs = int64(khronos)
	}

	// Medusa consumes this exact URL but hashes its query and body fields only;
	// the origin/path are not part of the Medusa digest in the current profile.
	rawURL := base.String() + "?" + query
	aid := signV3AID(query)
	argusNonce := ent.ArgusNonce | 1
	ladonNonce := ent.LadonNonce | 1
	argusBodyMD5 := [16]byte{}
	if hasBody {
		copy(argusBodyMD5[:], bodyMD5)
	}
	headers := map[string]string{
		"Accept":                    "application/json; charset=utf-8,application/x-protobuf",
		"x-xs-from-web":             "0",
		"x-ss-req-ticket":           strconv.FormatUint(ticket, 10),
		"x-tt-request-tag":          "t=0;n=0",
		"sdk-version":               "2",
		"passport-sdk-version":      "50561",
		"x-vc-bdturing-sdk-version": "3.7.2.cn",
		"x-khronos":                 strconv.FormatUint(uint64(khronos), 10),
		"x-ladon":                   ladonHeader(khronos, ladonNonce, aid),
		"x-argus":                   argusHeader(query, argusBodyMD5, khronos, argusNonce, aid, deviceID, queryValue(query, "iid")),
		"x-gorgon":                  xGorgonWithFlags(query, body, hasBody, khronos, ent.GorgonRandom, [2]byte{}, gorgonSDKVersion),
		"x-helios":                  assembleHelios(khronos, ent.GorgonRandom),
		"x-medusa":                  assembleMedusaV3(rawURL, body, hasBody, khronos, deviceID, versionName, ent),
		"x-tt-dt":                   "",
	}
	if hasBody {
		headers["Content-Type"] = "application/json; charset=UTF-8"
		sum := md5Raw(body)
		headers["x-ss-stub"] = strings.ToUpper(hex.EncodeToString(sum[:]))
	}
	return query, headers, nil
}

// signV3AID returns the mobile sign_v3 app ID, including the pinned
// v1.0.7 default used by both Argus and Ladon when aid is absent.
func signV3AID(query string) string {
	if aid := queryValue(query, "aid"); aid != "" {
		return aid
	}
	return "8662"
}

// setV3QueryParam updates the first existing value in place, or appends the
// key if absent. This mirrors the pinned v1.0.7 mobile sign_v3 parameter flow.
func setV3QueryParam(pairs *[][2]string, key, value string) {
	for i := range *pairs {
		if (*pairs)[i][0] == key {
			(*pairs)[i][1] = value
			return
		}
	}
	*pairs = append(*pairs, [2]string{key, value})
}

// encodeV3Query follows the current mobile sign_v3 URL-encoding contract.
// Keep this separate from encodeQuery: legacy signatures retain their own
// historical escaping rules.
func encodeV3Query(pairs [][2]string) string {
	parts := make([]string, len(pairs))
	for i, pair := range pairs {
		parts[i] = encodeV3Component(pair[0]) + "=" + encodeV3Component(pair[1])
	}
	return strings.Join(parts, "&")
}

func encodeV3Component(value string) string {
	const safe = "_.-~*"
	var b strings.Builder
	for _, c := range []byte(value) {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || strings.ContainsRune(safe, rune(c)) {
			b.WriteByte(c)
			continue
		}
		fmt.Fprintf(&b, "%%%02X", c)
	}
	return b.String()
}

func encodeQuery(pairs [][2]string) string {
	parts := make([]string, len(pairs))
	for i, pair := range pairs {
		parts[i] = encodeComponent(pair[0]) + "=" + encodeComponent(pair[1])
	}
	return strings.Join(parts, "&")
}

func encodeComponent(s string) string {
	const unreserved = "-_.!~*'()"
	var b strings.Builder
	for _, c := range []byte(s) {
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || strings.ContainsRune(unreserved, rune(c)) {
			b.WriteByte(c)
			continue
		}
		fmt.Fprintf(&b, "%%%02X", c)
	}
	return b.String()
}

func drawEntropy(nowMillis int64) Entropy {
	var buf [24]byte
	_, _ = rand.Read(buf[:])
	n := binary.LittleEndian.Uint64(buf[:8])
	return Entropy{
		EnvLaunch:     100 + int64(n%21),
		EnvPID:        10001 + int64(binary.LittleEndian.Uint16(buf[8:10])%2000),
		NowSecs:       nowMillis / 1000,
		MessageRandom: binary.LittleEndian.Uint32(buf[0:4]),
		Random:        binary.LittleEndian.Uint32(buf[4:8]),
		PackedRandom:  binary.LittleEndian.Uint32(buf[8:12]),
		GorgonRandom:  uint32(binary.LittleEndian.Uint16(buf[12:14])),
		HeliosRandom:  binary.LittleEndian.Uint32(buf[12:16]),
		ArgusNonce:    binary.LittleEndian.Uint32(buf[16:20]),
		LadonNonce:    binary.LittleEndian.Uint32(buf[20:24]),
	}
}
