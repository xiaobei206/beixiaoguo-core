package mobile

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	core "github.com/xiaobei206/beixiaoguo-core"
)

func TestStrictJSONRejectsCaseInsensitiveDuplicateMembers(t *testing.T) {
	var value struct {
		Query string `json:"query"`
	}
	for _, raw := range []string{`{"query":"one","QUERY":"two"}`, `{"query":"one","\u0071uery":"two"}`} {
		if err := decodeStrictJSON(raw, &value); err == nil {
			t.Errorf("case-folded duplicate JSON keys accepted: %s", raw)
		}
	}
}

func TestMobileRestoredProfileIsCanonicalized(t *testing.T) {
	profile, err := core.NewAnonymousDeviceProfile(testDevice(), nil, func() time.Time {
		return time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)
	})
	if err != nil {
		t.Fatal(err)
	}
	profile.DeviceID = "7100000000000011"
	profile.InstallID = "7200000000000022"
	canonical, err := json.Marshal(profile)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(canonical, &doc); err != nil {
		t.Fatal(err)
	}
	root := make(map[string]json.RawMessage, len(doc))
	for key, value := range doc {
		root[strings.ToUpper(key)] = value
	}
	alternate, err := json.Marshal(root)
	if err != nil {
		t.Fatal(err)
	}
	client, err := NewClient("", string(alternate))
	if err != nil {
		t.Fatalf("equivalent case-variant profile rejected: %v", err)
	}
	defer client.Close()
	if got := client.ProfileJSON(); got != string(canonical) {
		t.Fatalf("ProfileJSON not canonicalized:\n got %s\nwant %s", got, canonical)
	}
}
