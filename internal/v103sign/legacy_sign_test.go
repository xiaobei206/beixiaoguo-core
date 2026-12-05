package v103sign

import (
	"encoding/base64"
	"encoding/hex"
	"net/url"
	"strconv"
	"strings"
	"testing"
)

func TestLegacySigningUsesHistoricalTicketBranchAndTimestampHeaders(t *testing.T) {
	nowMillis := int64(1_700_000_000_123)
	body := []byte("{\"series_id\":\"7100000000000101\"}")
	entropy := &Entropy{
		NowSecs: nowMillis / 1000, GorgonRandom: 0x1234, HeliosRandom: 0x5678,
		MessageRandom: 0x10203040, Random: 0x50607080, PackedRandom: 0x90a0b0c0,
		EnvLaunch: 100, EnvPID: 10001,
	}
	query, headers, err := SignLegacyRequest(
		"/novel/player/album_detail/v1/",
		[][2]string{{"aid", "8662"}, {"device_id", "7100000000000101"}, {"iid", "7100000000000102"}},
		nowMillis, "7100000000000101", "7.3.9.32", body, entropy,
	)
	if err != nil {
		t.Fatal(err)
	}
	values, err := url.ParseQuery(query)
	if err != nil {
		t.Fatal(err)
	}
	ticket, err := strconv.ParseInt(values.Get("_rticket"), 10, 64)
	if err != nil || ticket < nowMillis || ticket >= nowMillis+32 {
		t.Fatalf("legacy request ticket = %q err=%v", values.Get("_rticket"), err)
	}
	ts, err := strconv.ParseUint(values.Get("ts"), 10, 32)
	if err != nil || ticket/1000 != int64(ts) {
		t.Fatalf("legacy ts/ticket mismatch: ts=%q ticket=%d err=%v", values.Get("ts"), ticket, err)
	}
	bodyMD5 := md5Raw(body)
	queryHash := sm3Sum([]byte(query))
	if branchOf(queryHash[:], bodyMD5[:], le32(uint32(ts))) == 1 {
		t.Fatal("legacy signer selected the forbidden sign_v3 branch")
	}
	argus, err := base64.StdEncoding.DecodeString(headers["x-argus"])
	if err != nil || string(argus) != string(le32(uint32(ts))) {
		t.Fatalf("legacy Argus timestamp stub mismatch: %x err=%v", argus, err)
	}
	ladon, err := base64.StdEncoding.DecodeString(headers["x-ladon"])
	if err != nil || string(ladon) != string(be32(uint32(ts))) {
		t.Fatalf("legacy Ladon timestamp stub mismatch: %x err=%v", ladon, err)
	}
	if headers["x-ss-stub"] != strings.ToUpper(hex.EncodeToString(bodyMD5[:])) ||
		headers["Content-Type"] == "" || headers["x-medusa"] == "" ||
		headers["x-helios"] == "" || headers["x-gorgon"] == "" {
		t.Fatalf("legacy body/signature headers are incomplete: %#v", headers)
	}
}

func TestLegacySigningRejectsTimestampAndPathInjection(t *testing.T) {
	_, _, err := SignLegacyRequest("/v1/path", [][2]string{{"ts", "1"}}, 1_700_000_000_000, "1", "7.3.9.32", nil, nil)
	if err == nil {
		t.Fatal("legacy signer accepted caller-supplied timestamp fields")
	}
	_, _, err = SignLegacyRequest("/v1/path?aid=1", nil, 1_700_000_000_000, "1", "7.3.9.32", nil, nil)
	if err == nil {
		t.Fatal("legacy signer accepted a query in the path")
	}
}
