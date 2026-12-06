package v103sign

import (
	"crypto/md5"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"strconv"
	"strings"
	"testing"
)

func testV3Entropy() *Entropy {
	return &Entropy{
		EnvLaunch: 103, EnvPID: 11691, NowSecs: 1_800_000_000,
		MessageRandom: 0x12345678, Random: 0x87654321, PackedRandom: 0x11223344,
		GorgonRandom: 0x1234, HeliosRandom: 0x55667788,
		ArgusNonce: 0x10203040, LadonNonce: 0x50607080,
	}
}

func TestSignRequestV3UsesFullArgusLadonAndCurrentBranch(t *testing.T) {
	const now = int64(1_800_000_000_123)
	pairs := [][2]string{
		{"aid", "8662"}, {"device_id", "7100000000000011"}, {"iid", "7100000000000012"},
		{"device_type", "25053RT47C"}, {"version_name", "7.4.3.32"}, {"channel", "update_64"},
	}
	base := "https://api5-normal-sinfonlinea.fqnovel.com/reading/bookapi/search/tab/v"
	query, headers, err := SignRequestV3(base, pairs, now, "7100000000000011", "7.4.3.32", nil, testV3Entropy())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(query, "ts=1800000000") {
		t.Fatalf("ts must stay fixed across ticket probing: %s", query)
	}
	ticket, err := strconv.ParseInt(queryValue(query, "_rticket"), 10, 64)
	if err != nil || ticket < now || ticket >= now+128 {
		t.Fatalf("_rticket=%d err=%v, want a bounded ticket candidate", ticket, err)
	}
	qHash := sm3Sum([]byte(query))
	if got := branchOf(qHash[:], make([]byte, 16), le32(uint32(now/1000))); got != 0 {
		t.Fatalf("selected query branch = %d, want branch 0", got)
	}
	if headers["x-medusa"] == "" || headers["x-helios"] == "" {
		t.Fatal("Medusa or Helios missing")
	}
	helios, err := base64.StdEncoding.DecodeString(headers["x-helios"])
	if err != nil || len(helios) < 4 || binary.LittleEndian.Uint32(helios[:4]) != testV3Entropy().GorgonRandom {
		t.Fatalf("Gorgon and Helios must share sign_v3 random: prefix=%x err=%v", helios[:min(len(helios), 4)], err)
	}
	argus, err := base64.StdEncoding.DecodeString(headers["x-argus"])
	if err != nil {
		t.Fatalf("x-argus is not base64: %v", err)
	}
	if len(argus) < 34 || argus[0] != 0xf2 || argus[1] != 0x81 || (len(argus)-2)%16 != 0 {
		t.Fatalf("x-argus is not a complete envelope: len=%d prefix=%x", len(argus), argus[:min(len(argus), 4)])
	}
	ladon, err := base64.StdEncoding.DecodeString(headers["x-ladon"])
	if err != nil || len(ladon) < 36 {
		t.Fatalf("x-ladon is not a full envelope: len=%d err=%v", len(ladon), err)
	}
	gorgon, err := hex.DecodeString(headers["x-gorgon"])
	if err != nil || len(gorgon) < 6 || gorgon[4] != 0 || gorgon[5] != 0 {
		t.Fatalf("sign_v3 Gorgon risk flags not cleared: %x err=%v", gorgon, err)
	}
	if _, ok := headers["x-ss-stub"]; ok {
		t.Fatal("bodyless GET must not include x-ss-stub")
	}
}

// TestSignRequestV3MatchesIndependentStableVector pins the encoded query and
// stable Gorgon/Helios/Ladon outputs against a separate Python standard-library oracle.
// The reference contract is OpenHongguo v1.0.7 at d4080728a1ee077ac776314e3a33b9d9b39b1146;
// see testdata/sign_v3_golden.py. Argus and Medusa are not yet pinned by this partial vector.
func TestSignRequestV3MatchesIndependentStableVector(t *testing.T) {
	const now = int64(1_800_000_000_123)
	const base = "https://api5-normal-sinfonlinea.fqnovel.com/reading/bookapi/search/tab/v"
	pairs := [][2]string{
		{"aid", "8662"}, {"device_id", "7100000000000011"}, {"iid", "7100000000000012"},
		{"device_type", "25053RT47C"}, {"version_name", "7.4.3.32"}, {"channel", "update_64"},
	}
	const wantQuery = "aid=8662&device_id=7100000000000011&iid=7100000000000012&device_type=25053RT47C&version_name=7.4.3.32&channel=update_64&ts=1800000000&_rticket=1800000000124"
	const wantGorgon = "8404341200006054f1d3bfe2dd90abd52ffdaa16feece34d7db2"
	const wantHelios = "NBIAAOoj5BKaVw1SCQR0PFpCv0mAvv9JmCn+a0B0j+sA/7fW"
	const wantLadon = "gXBgUBkBaiNZvzaaX2KYEYijNaSZDPiiR8mfARpcw4Gb+gua"

	query, headers, err := SignRequestV3(base, pairs, now, "7100000000000011", "7.4.3.32", nil, testV3Entropy())
	if err != nil {
		t.Fatal(err)
	}
	if query != wantQuery {
		t.Errorf("query vector mismatch:\n got: %s\nwant: %s", query, wantQuery)
	}
	if got := headers["x-gorgon"]; got != wantGorgon {
		t.Errorf("x-gorgon vector = %q, want %q", got, wantGorgon)
	}
	if got := headers["x-helios"]; got != wantHelios {
		t.Errorf("x-helios vector = %q, want %q", got, wantHelios)
	}
	if got := headers["x-ladon"]; got != wantLadon {
		t.Errorf("x-ladon vector = %q, want %q", got, wantLadon)
	}
	if headers["x-khronos"] != "1800000000" || headers["x-ss-req-ticket"] != "1800000000124" {
		t.Errorf("header timestamps drifted from the pinned query: khronos=%q ticket=%q",
			headers["x-khronos"], headers["x-ss-req-ticket"])
	}
}

func TestSignRequestV3BindsExactPOSTBody(t *testing.T) {
	const now = int64(1_800_000_000_123)
	pairs := [][2]string{{"aid", "8662"}, {"device_id", "7100000000000011"}, {"iid", "7100000000000012"}, {"version_name", "7.4.3.32"}}
	base := "https://api5-normal-sinfonlineb.fqnovel.com/reading/bookapi/video_detail/v1/"
	bodyA := []byte(`{"series_id":"111","page":1}`)
	bodyB := []byte(`{"series_id":"222","page":1}`)
	qA, hA, err := SignRequestV3(base, pairs, now, "7100000000000011", "7.4.3.32", bodyA, testV3Entropy())
	if err != nil {
		t.Fatal(err)
	}
	qAgain, hAgain, err := SignRequestV3(base, pairs, now, "7100000000000011", "7.4.3.32", bodyA, testV3Entropy())
	if err != nil {
		t.Fatal(err)
	}
	_, hB, err := SignRequestV3(base, pairs, now, "7100000000000011", "7.4.3.32", bodyB, testV3Entropy())
	if err != nil {
		t.Fatal(err)
	}
	if qA != qAgain || hA["x-argus"] != hAgain["x-argus"] || hA["x-ladon"] != hAgain["x-ladon"] {
		t.Fatal("fixed entropy and identical inputs must produce deterministic signatures")
	}
	if hA["x-argus"] == hB["x-argus"] {
		t.Fatal("changing the body must change x-argus")
	}
	bodyHash := md5.Sum(bodyA)
	if got, want := hA["x-ss-stub"], strings.ToUpper(hex.EncodeToString(bodyHash[:])); got != want {
		t.Fatalf("x-ss-stub = %q, want %q", got, want)
	}
	if hA["Content-Type"] == "" || hA["x-medusa"] == "" {
		t.Fatal("POST headers missing")
	}
	otherOrigin := strings.Replace(base, "sinfonlineb", "sinfonlinea", 1)
	_, hOther, err := SignRequestV3(otherOrigin, pairs, now, "7100000000000011", "7.4.3.32", bodyA, testV3Entropy())
	if err != nil {
		t.Fatal(err)
	}
	if hA["x-medusa"] != hOther["x-medusa"] {
		t.Fatal("current Medusa profile must hash query/body, not the URL origin")
	}
}

func TestSignRequestV3RejectsInvalidBaseAndTimestamp(t *testing.T) {
	for _, base := range []string{
		"http://api5-normal-sinfonlinea.fqnovel.com/path",
		"https://user@api5-normal-sinfonlinea.fqnovel.com/path",
		"https://api5-normal-sinfonlinea.fqnovel.com/path?already=signed",
		"https://api5-normal-sinfonlinea.fqnovel.com/path#fragment",
	} {
		if _, _, err := SignRequestV3(base, nil, 1_800_000_000_123, "device", "7.4.3.32", nil, testV3Entropy()); err == nil {
			t.Errorf("invalid base URL accepted: %q", base)
		}
	}
	for _, timestamp := range []int64{0, -1, -1000} {
		if _, _, err := SignRequestV3("https://api5-normal-sinfonlinea.fqnovel.com/path", nil, timestamp, "device", "7.4.3.32", nil, testV3Entropy()); err == nil {
			t.Errorf("non-positive timestamp %d accepted", timestamp)
		}
	}
}

func TestEncodeQueryEscapesUTF8ReservedBytesAndPreservesOrder(t *testing.T) {
	pairs := [][2]string{
		{"关键词", "中文 空格&=+%/?"},
		{"dup", "first"},
		{"dup", "第二"},
	}
	const want = "%E5%85%B3%E9%94%AE%E8%AF%8D=%E4%B8%AD%E6%96%87%20%E7%A9%BA%E6%A0%BC%26%3D%2B%25%2F%3F&dup=first&dup=%E7%AC%AC%E4%BA%8C"
	if got := encodeQuery(pairs); got != want {
		t.Fatalf("encoded query = %q, want %q", got, want)
	}

	longValue := strings.Repeat("x", 8*1024) + "终&=+"
	longWant := "payload=" + strings.Repeat("x", 8*1024) + "%E7%BB%88%26%3D%2B"
	if got := encodeQuery([][2]string{{"payload", longValue}}); got != longWant {
		t.Fatalf("long payload encoding mismatch: got length %d, want %d", len(got), len(longWant))
	}
}

func TestEncodeV3QueryUsesCurrentMobileEscaping(t *testing.T) {
	pairs := [][2]string{
		{"q", "A! B('c')~*_"},
		{"value", "中文/100%"},
	}
	const want = "q=A%21%20B%28%27c%27%29~*_&value=%E4%B8%AD%E6%96%87%2F100%25"
	if got := encodeV3Query(pairs); got != want {
		t.Fatalf("encodeV3Query() = %q, want %q", got, want)
	}
}

func TestSignRequestV3EmptyBodyAndSpecialQuery(t *testing.T) {
	const now = int64(1_800_000_000_123)
	const base = "https://api5-normal-sinfonlinea.fqnovel.com/reading/bookapi/search/tab/v"
	pairs := [][2]string{
		{"aid", "8662"},
		{"device_id", "7100000000000011"},
		{"iid", "7100000000000012"},
		{"keyword", "中文 空格&=+%/?A!B('c')~*_"},
	}
	query, headers, err := SignRequestV3(base, pairs, now, "7100000000000011", "7.4.3.32", []byte{}, testV3Entropy())
	if err != nil {
		t.Fatal(err)
	}
	const encodedKeyword = "keyword=%E4%B8%AD%E6%96%87%20%E7%A9%BA%E6%A0%BC%26%3D%2B%25%2F%3FA%21B%28%27c%27%29~*_"
	if !strings.Contains(query, encodedKeyword) {
		t.Fatalf("special query value was not encoded correctly: %s", query)
	}
	emptyMD5 := md5.Sum([]byte{})
	if got, want := headers["x-ss-stub"], strings.ToUpper(hex.EncodeToString(emptyMD5[:])); got != want {
		t.Fatalf("empty-body x-ss-stub = %q, want %q", got, want)
	}
	if headers["Content-Type"] == "" {
		t.Fatal("non-nil empty body must retain body headers")
	}

	_, noBodyHeaders, err := SignRequestV3(base, pairs, now, "7100000000000011", "7.4.3.32", nil, testV3Entropy())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := noBodyHeaders["x-ss-stub"]; ok {
		t.Fatal("nil body must not emit x-ss-stub")
	}
	if _, ok := noBodyHeaders["Content-Type"]; ok {
		t.Fatal("nil body must not emit Content-Type")
	}
}

func TestSignRequestV3PreservesTicketAroundSecondBoundary(t *testing.T) {
	const base = "https://api5-normal-sinfonlinea.fqnovel.com/reading/bookapi/search/tab/v"
	pairs := [][2]string{{"aid", "8662"}, {"device_id", "7100000000000011"}, {"iid", "7100000000000012"}}
	cases := []struct {
		name      string
		nowMillis int64
		wantTS    string
	}{
		{name: "last millisecond of second", nowMillis: 1_800_000_000_999, wantTS: "1800000000"},
		{name: "first millisecond of next second", nowMillis: 1_800_000_001_000, wantTS: "1800000001"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entropy := testV3Entropy()
			entropy.NowSecs = 0
			query, headers, err := SignRequestV3(base, pairs, tc.nowMillis, "7100000000000011", "7.4.3.32", nil, entropy)
			if err != nil {
				t.Fatal(err)
			}
			if got := queryValue(query, "ts"); got != tc.wantTS {
				t.Fatalf("query ts = %q, want %q", got, tc.wantTS)
			}
			if got := headers["x-khronos"]; got != tc.wantTS {
				t.Fatalf("x-khronos = %q, want %q", got, tc.wantTS)
			}
			ticket, err := strconv.ParseInt(queryValue(query, "_rticket"), 10, 64)
			if err != nil {
				t.Fatalf("parse _rticket: %v", err)
			}
			if ticket < tc.nowMillis || ticket >= tc.nowMillis+128 {
				t.Fatalf("_rticket = %d, want [%d, %d)", ticket, tc.nowMillis, tc.nowMillis+128)
			}
		})
	}
}

func TestSignRequestV3UpdatesExistingTicketFieldsInPlace(t *testing.T) {
	const now = int64(1_800_000_000_123)
	const base = "https://api5-normal-sinfonlinea.fqnovel.com/reading/bookapi/search/tab/v"
	pairs := [][2]string{
		{"first", "one"},
		{"ts", "stale-ts"},
		{"middle", "two"},
		{"_rticket", "stale-ticket"},
		{"last", "three"},
	}
	query, headers, err := SignRequestV3(base, pairs, now, "7100000000000011", "7.4.3.32", nil, testV3Entropy())
	if err != nil {
		t.Fatal(err)
	}

	parts := strings.Split(query, "&")
	wantKeys := []string{"first=", "ts=", "middle=", "_rticket=", "last="}
	if len(parts) != len(wantKeys) {
		t.Fatalf("query has %d fields, want %d: %s", len(parts), len(wantKeys), query)
	}
	for i, prefix := range wantKeys {
		if !strings.HasPrefix(parts[i], prefix) {
			t.Fatalf("query field %d = %q, want prefix %q; query=%s", i, parts[i], prefix, query)
		}
	}
	if strings.Count(query, "ts=") != 1 || strings.Count(query, "_rticket=") != 1 {
		t.Fatalf("timestamp fields must not be duplicated: %s", query)
	}
	if got, want := queryValue(query, "ts"), strconv.FormatInt(now/1000, 10); got != want {
		t.Fatalf("ts = %q, want %q", got, want)
	}
	ticket, err := strconv.ParseInt(queryValue(query, "_rticket"), 10, 64)
	if err != nil || ticket < now || ticket >= now+128 {
		t.Fatalf("_rticket = %d, err=%v; want bounded ticket in [%d, %d)", ticket, err, now, now+128)
	}
	if got := headers["x-khronos"]; got != queryValue(query, "ts") {
		t.Fatalf("x-khronos = %q, want query ts %q", got, queryValue(query, "ts"))
	}
	if got := headers["x-ss-req-ticket"]; got != queryValue(query, "_rticket") {
		t.Fatalf("x-ss-req-ticket = %q, want query ticket %q", got, queryValue(query, "_rticket"))
	}
}

func TestSignRequestV3UsesPinnedAIDAndDeviceArgument(t *testing.T) {
	const now = int64(1_800_000_000_123)
	const base = "https://api5-normal-sinfonlinea.fqnovel.com/reading/bookapi/search/tab/v"
	const deviceID = "argus-device-argument"
	const queryDeviceID = "query-device-id"
	cases := []struct {
		name    string
		pairs   [][2]string
		wantAID string
	}{
		{
			name:    "default AID",
			pairs:   [][2]string{{"device_id", queryDeviceID}, {"iid", "7100000000000012"}},
			wantAID: "8662",
		},
		{
			name:    "explicit AID",
			pairs:   [][2]string{{"aid", "12345"}, {"device_id", queryDeviceID}, {"iid", "7100000000000012"}},
			wantAID: "12345",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entropy := testV3Entropy()
			query, headers, err := SignRequestV3(base, tc.pairs, now, deviceID, "7.4.3.32", nil, entropy)
			if err != nil {
				t.Fatal(err)
			}
			expectedArgus := argusHeader(query, [16]byte{}, uint32(now/1000), entropy.ArgusNonce|1, tc.wantAID, deviceID, "7100000000000012")
			if got := headers["x-argus"]; got != expectedArgus {
				t.Fatalf("x-argus does not use sign_v3 AID/device arguments")
			}
			expectedLadon := ladonHeader(uint32(now/1000), entropy.LadonNonce|1, tc.wantAID)
			if got := headers["x-ladon"]; got != expectedLadon {
				t.Fatalf("x-ladon does not use the same sign_v3 AID")
			}
		})
	}
}

func TestSignRequestV3UsesZeroedMedusaRiskMarker(t *testing.T) {
	const now = int64(1_800_000_000_123)
	const base = "https://api5-normal-sinfonlinea.fqnovel.com/reading/bookapi/search/tab/v"
	const deviceID = "7100000000000011"
	const versionName = "7.4.3.32"
	entropy := testV3Entropy()
	query, headers, err := SignRequestV3(base, [][2]string{{"aid", "8662"}}, now, deviceID, versionName, nil, entropy)
	if err != nil {
		t.Fatal(err)
	}
	want := assembleMedusaWithFlags(base+"?"+query, nil, false, uint32(now/1000), deviceID, versionName, *entropy, [8]byte{})
	if got := headers["x-medusa"]; got != want {
		t.Fatal("sign_v3 must use the zeroed Medusa device-risk marker")
	}
	legacy := assembleMedusa(base+"?"+query, nil, false, uint32(now/1000), deviceID, versionName, *entropy)
	if headers["x-medusa"] == legacy {
		t.Fatal("sign_v3 Medusa must not reuse the legacy device-risk marker")
	}
}


// TestSignRequestV3MatchesIndependentArgusAndMedusaVectors pins the two
// security headers that were not covered by the original partial Python oracle.
// Expected values come from the standalone standard-library Python implementation
// in testdata/sign_v3_golden.py, based on the pinned OpenHongguo v1.0.7 contract.
func TestSignRequestV3MatchesIndependentArgusAndMedusaVectors(t *testing.T) {
	const now = int64(1_800_000_000_123)
	const base = "https://api5-normal-sinfonlinea.fqnovel.com/reading/bookapi/search/tab/v"
	pairs := [][2]string{
		{"aid", "8662"}, {"device_id", "7100000000000011"}, {"iid", "7100000000000012"},
		{"device_type", "25053RT47C"}, {"version_name", "7.4.3.32"}, {"channel", "update_64"},
	}
	query, headers, err := SignRequestV3(base, pairs, now, "7100000000000011", "7.4.3.32", nil, testV3Entropy())
	if err != nil {
		t.Fatal(err)
	}
	const wantArgus = "8oHyrVYEy1xDCDlx64ko40qCRBT7y6Vm3AX5Xs2tZKMmCNm8AzF4ltbVVIXixOtUjPsEdEpAlsim6MyfPyOBUyQWZHb1uUC+GQiTaj+Fh2e8Bccl5y0vG5IlU6kzTU2YMOIDLI7MlYSnGu/yI7yyXg743C8AsuX1j34tSNSiPOEE/s1OKdbiH2lfVPwCd9JBzCSoOL6569Gb28zXFDrpw/tOZQ2Tm36ig9zGrtHdTs4SECgxJ67Xf0AhqcpzOmLZX4ZFuj/h4rriV1j45uJyTr4aBMEYA5moghhIvFBpvsagX/uQ24588rhHXNO8BkCMhCU="
	const wantMedusa = "A9JJa/c6FpHXBZVQ1viBG1cdKHMhQwAB8jVENyIZA3KNGK+EMBCB0361tJQR/3jEZFFxFJPxLxN4qxWX4vh1ykdPu5URgrsA2UDKPtQdARSJzjdd11NVQEF1h6srymcVaOZHKgMYjpvxqk9Fz2ZUy8SqOzzqNvY152+GvvsWcY8hEAwHaySxpCekFmDK01cAnFp9HPntP0zwijH3nRb9yQcuW68PsDgKYcIaprZcSNda3xwlAJhObE5jhvsq/Qaq9hqY6QiE8ACs19VAJaDCzBdd741aBxNYSBZvzguvbMG5ckedutB2Svacg8LbE40f6LSmuPaBOT59He2NJY87vv09fegCC/Kgx8cvnjG7YfpJV1SstoVdFtWLjGvr5NWdI45hqC3RWAj19m46Ta+Uy8wr/19FainodrMwJHHqWhLCvQDBcRaUr96tMZZDY31/U4EmEI3Yrl9gM3tQuKRQxEZv3AzCQllKBkED6V9s2d9yIXnNDJuiYQjQu9rukfUzUXYBuKHP3Rf9g5nSsNLU6lHxWUY2D108eX4BuOdYOgEGuTm1L5x6EG8ennQmkCu3VX4XFZmKHV9eglSLZ45nxkYCzwOieAlgOphCAV3F9kJt98KyGDxSubKiJsnpTVHqHsbZsz1S9Tv01/SVSNz7oXy7m3IkYlrur3g8hPimSCLD19R8gW3XixEmCWtnefUnU6g6HsOA6Heslnhgvqn8GC4VP0Fbj+hwhdS+Rh0/Lhfi2HUUuFNGxH6U/B+WW6L69XnehISb1LdYZ1+SvSh2K+I+S+MSszf5u9CF0WL1Wg3BY7r7x0RQrd+CsCsN6lhd2kWcjN3U4cYEG8OpS5BFMBGHKIAgFrS+5ARLiNrrfbit2kaDamf0/Q6ifas+IrrfyCwz5T4vbo8utsmw9lybpQ26hss0J3qpRnMCf/u6RwJXIoc+VLwWcTSl1Bf/cBtTnrNjHFQKk4xq99AUiutVU84JU6OpdvWo2CJdBCQe//zXHv/812WH"
	if got := headers["x-argus"]; got != wantArgus {
		t.Errorf("independent x-argus vector mismatch:\n got: %s\nwant: %s", got, wantArgus)
	}
	if got := headers["x-medusa"]; got != wantMedusa {
		t.Errorf("independent x-medusa vector mismatch:\n got: %s\nwant: %s", got, wantMedusa)
	}
	if query != "aid=8662&device_id=7100000000000011&iid=7100000000000012&device_type=25053RT47C&version_name=7.4.3.32&channel=update_64&ts=1800000000&_rticket=1800000000124" {
		t.Fatalf("signed query changed while asserting security header vectors: %s", query)
	}
}
