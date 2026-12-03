// Adapted from xiaobei206/openhongguo v1.0.3 internal/protocol/sign.
// Changes for Beixiaoguo Core: package renamed to v103sign. See the
// package README.md and LICENSE for source provenance and license terms.
package v103sign

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// SignGET builds the query string and portable signature headers for one GET.
// pairs are encoded in the given order. ts and _rticket are appended.
// A nil entropy draws fresh random fields. Header values are not logged here.
func SignGET(pairs [][2]string, nowMillis int64, deviceID, versionName string, entropy *Entropy) (string, map[string]string) {
	return signRequest("/reading/bookapi/search/tab/v", pairs, nowMillis, deviceID, versionName, nil, entropy)
}

// SignPOST signs one JSON body. The returned headers include the body stub.
// The caller must send the same body bytes that were signed.
func SignPOST(path string, pairs [][2]string, nowMillis int64, deviceID, versionName string, body []byte, entropy *Entropy) (string, map[string]string) {
	return signRequest(path, pairs, nowMillis, deviceID, versionName, body, entropy)
}

func signRequest(path string, pairs [][2]string, nowMillis int64, deviceID, versionName string, body []byte, entropy *Entropy) (string, map[string]string) {
	query, headers, err := signRequestV3("https://reading.snssdk.com"+path, pairs, nowMillis, deviceID, versionName, body, entropy)
	if err != nil {
		return "", nil
	}
	return query, headers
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
		withTicket := append([][2]string{}, pairs...)
		withTicket = append(withTicket,
			[2]string{"ts", strconv.FormatUint(uint64(khronos), 10)},
			[2]string{"_rticket", strconv.FormatUint(ticket, 10)},
		)
		query = encodeQuery(withTicket)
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
	argusAid := playbackAID(query)
	ladonAid := queryValue(query, "aid")
	if ladonAid == "" {
		ladonAid = "8662"
	}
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
		"x-ladon":                   ladonHeader(khronos, ladonNonce, ladonAid),
		"x-argus":                   argusHeader(query, argusBodyMD5, khronos, argusNonce, argusAid, queryValue(query, "device_id"), queryValue(query, "iid")),
		"x-gorgon":                  xGorgonWithFlags(query, body, hasBody, khronos, ent.GorgonRandom, [2]byte{}, gorgonSDKVersion),
		"x-helios":                  assembleHelios(khronos, ent.HeliosRandom),
		"x-medusa":                  assembleMedusa(rawURL, body, hasBody, khronos, deviceID, versionName, ent),
		"x-tt-dt":                   "",
	}
	if hasBody {
		headers["Content-Type"] = "application/json; charset=UTF-8"
		sum := md5Raw(body)
		headers["x-ss-stub"] = strings.ToUpper(hex.EncodeToString(sum[:]))
	}
	return query, headers, nil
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
