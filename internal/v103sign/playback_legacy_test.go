package v103sign

import "testing"

func TestSignPlaybackPOSTReturnsErrorInsteadOfPanickingOnInvalidInputs(t *testing.T) {
	cases := []struct {
		name      string
		path      string
		pairs     [][2]string
		nowMillis int64
		deviceID  string
		version   string
	}{
		{name: "non-positive timestamp", path: "/novel/player/video_model/v1/", nowMillis: 0, deviceID: "1234", version: "7.3.9.32"},
		{name: "relative path", path: "novel/player/video_model/v1/", nowMillis: 1_800_000_000_000, deviceID: "1234", version: "7.3.9.32"},
		{name: "caller supplied ts", path: "/novel/player/video_model/v1/", pairs: [][2]string{{"ts", "1"}}, nowMillis: 1_800_000_000_000, deviceID: "1234", version: "7.3.9.32"},
		{name: "empty device id", path: "/novel/player/video_model/v1/", nowMillis: 1_800_000_000_000, deviceID: "", version: "7.3.9.32"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			query, headers, err := SignPlaybackPOST(tc.path, tc.pairs, tc.nowMillis, tc.deviceID, tc.version, []byte(`{}`), nil)
			if err == nil {
				t.Fatalf("expected error, got query=%q headers=%v", query, headers)
			}
			if query != "" || headers != nil {
				t.Fatalf("failed sign returned partial output: query=%q headers=%v", query, headers)
			}
		})
	}
}
