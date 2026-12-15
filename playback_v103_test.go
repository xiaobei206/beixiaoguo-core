package core

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

func v103TestRegisteredProfile(t *testing.T) DeviceProfile {
	t.Helper()
	profile, err := NewAnonymousDeviceProfile(testDevice(), bytes.NewReader(make([]byte, 72)), func() time.Time {
		return time.Unix(1_700_000_000, 0).UTC()
	})
	if err != nil {
		t.Fatal(err)
	}
	profile.DeviceID = "7000000000000000001"
	profile.InstallID = "7000000000000000002"
	profile.KlinkEGDI = "fixture-egdi"
	profile.TTReq = "fixture-ttreq"
	profile.StoreRegion = "CN"
	profile.StoreRegionSrc = "uid"
	return profile
}

func readV103RequestBody(t *testing.T, request *http.Request) []byte {
	t.Helper()
	if request.Body == nil {
		return nil
	}
	defer request.Body.Close()
	body, err := io.ReadAll(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func TestDeviceDescriptorPlaybackROMVersion(t *testing.T) {
	device := testDevice()
	wantDerived := device.Build + "+release-keys"
	if got := device.PlaybackROMVersion(); got != wantDerived {
		t.Fatalf("derived ROM version = %q, want %q", got, wantDerived)
	}

	device.ROMVersion = "custom-rom-release"
	if got := device.PlaybackROMVersion(); got != device.ROMVersion {
		t.Fatalf("explicit ROM version = %q, want %q", got, device.ROMVersion)
	}
	if err := device.Validate(); err != nil {
		t.Fatalf("valid explicit ROM version was rejected: %v", err)
	}

	device.ROMVersion = ""
	device.Build = "build-id+release-keys"
	if got := device.PlaybackROMVersion(); got != device.Build {
		t.Fatalf("release-keys suffix was duplicated: %q", got)
	}

	for _, invalid := range []string{" ", "bad;rom", "bad\nrom", strings.Repeat("x", 65)} {
		device.ROMVersion = invalid
		if err := device.Validate(); err == nil {
			t.Errorf("invalid ROMVersion %q was accepted", invalid)
		}
	}
}

func TestV103PlaybackAdapterBuildsSingleAndMultiV5Requests(t *testing.T) {
	protocol := NewV103PlaybackProtocol()
	profile := v103TestRegisteredProfile(t)
	now := time.UnixMilli(1_800_000_000_123).UTC()

	for _, test := range []struct {
		route PlaybackRoute
		path  string
	}{
		{PlaybackRouteSingleV5, v103PlaybackSinglePath},
		{PlaybackRouteMultiV5, v103PlaybackMultiPath},
	} {
		built, err := protocol.BuildPlaybackRequest(test.route, "episode-123", 1, profile, now)
		if err != nil {
			t.Fatalf("%s: %v", test.route, err)
		}
		if built.Signing != PlaybackSigningV5 || built.OverrideSigningBody {
			t.Fatalf("%s signing contract = %+v", test.route, built)
		}
		if built.Request.Method != http.MethodPost || built.Request.URL.Path != test.path {
			t.Fatalf("%s request = %s %s", test.route, built.Request.Method, built.Request.URL)
		}
		if built.Request.URL.Host != "api5-normal-sinfonlinea.fqnovel.com" {
			t.Fatalf("%s host = %q, want the primary host api5-normal-sinfonlinea.fqnovel.com", test.route, built.Request.URL.Host)
		}
		if built.Request.Header.Get("Content-Encoding") != "gzip" ||
			built.Request.Header.Get("Content-Type") != "application/json; charset=utf-8" {
			t.Fatalf("%s content headers = %v", test.route, built.Request.Header)
		}
		if built.Request.Header.Get("Cookie") == "" ||
			built.Request.Header.Get("x-tt-store-region") != "CN" ||
			built.Request.Header.Get("x-tt-store-region-src") != "uid" {
			t.Fatalf("%s guest headers were not applied", test.route)
		}
		query, err := url.ParseQuery(built.Request.URL.RawQuery)
		if err != nil {
			t.Fatal(err)
		}
		if query.Get("_rticket") != "1800000000123" || query.Get("version_code") != v103PlaybackVersionCode ||
			query.Get("version_name") != v103PlaybackVersionName || query.Get("klink_egdi") != "fixture-egdi" ||
			query.Get("rom_version") != profile.Device.PlaybackROMVersion() {
			t.Fatalf("%s query missing V5 values: %v", test.route, query)
		}
		compressed := readV103RequestBody(t, built.Request)
		reader, err := gzip.NewReader(bytes.NewReader(compressed))
		if err != nil {
			t.Fatalf("%s request body is not gzip: %v", test.route, err)
		}
		plain, err := io.ReadAll(reader)
		_ = reader.Close()
		if err != nil {
			t.Fatal(err)
		}
		var payload map[string]json.RawMessage
		if err := json.Unmarshal(plain, &payload); err != nil {
			t.Fatalf("%s body is not JSON: %v", test.route, err)
		}
		if test.route == PlaybackRouteSingleV5 {
			if string(payload["video_id"]) != `"episode-123"` || len(payload["content_type"]) == 0 {
				t.Fatalf("single payload = %s", plain)
			}
		} else {
			var mixed map[string][]string
			if err := json.Unmarshal(payload["mixed_video_id_map"], &mixed); err != nil ||
				len(mixed["1"]) != 1 || mixed["1"][0] != "episode-123" {
				t.Fatalf("multi payload = %s (err=%v)", plain, err)
			}
			var biz map[string]json.RawMessage
			if err := json.Unmarshal(payload["biz_param"], &biz); err != nil ||
				string(biz["caller_scene"]) != `"player"` {
				t.Fatalf("multi caller_scene = %s (err=%v)", biz["caller_scene"], err)
			}
		}
	}
}

func TestV103PlaybackAdapterBuildsBodylessVideoTabWithHostFailover(t *testing.T) {
	protocol := NewV103PlaybackProtocol()
	profile := v103TestRegisteredProfile(t)
	now := time.UnixMilli(1_800_000_000_123).UTC()
	first, err := protocol.BuildPlaybackRequest(PlaybackRouteVideoTab, "episode-123", 1, profile, now)
	if err != nil {
		t.Fatal(err)
	}
	second, err := protocol.BuildPlaybackRequest(PlaybackRouteVideoTab, "episode-123", 2, profile, now)
	if err != nil {
		t.Fatal(err)
	}
	if protocol.MaxRouteAttempts(PlaybackRouteVideoTab) != 2 {
		t.Fatal("default origin should expose the observed two-host video_tab path")
	}
	if first.Request.Method != http.MethodGet || first.Request.Body != nil ||
		!first.OverrideSigningBody || first.SigningBody == nil || len(first.SigningBody) != 0 {
		t.Fatalf("video_tab request has wrong body/signing shape: %+v", first)
	}
	if first.Request.URL.Host != "api5-normal-sinfonlineb.fqnovel.com" ||
		second.Request.URL.Host != "api5-normal-sinfonlinea.fqnovel.com" {
		t.Fatalf("video_tab failover order = %s then %s", first.Request.URL.Host, second.Request.URL.Host)
	}
	query, err := url.ParseQuery(first.Request.URL.RawQuery)
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{
		"video_id": "episode-123", "video_id_type": "0", "device_level": "1",
		"need_all_video_definition": "true", "video_platform": "1024",
		"from_video_id": "",
		"rom_version":   profile.Device.PlaybackROMVersion(),
	} {
		if query.Get(key) != want {
			t.Errorf("video_tab query %s=%q, want %q", key, query.Get(key), want)
		}
	}
	if _, exists := first.Request.Header["Content-Encoding"]; exists {
		t.Fatal("bodyless video_tab must not send Content-Encoding")
	}
}

func TestV103PlaybackAdapterBuildsNoSceneMultiV5Request(t *testing.T) {
	protocol := NewV103PlaybackProtocol()
	profile := v103TestRegisteredProfile(t)
	now := time.UnixMilli(1_800_000_000_123).UTC()

	if got := protocol.MaxRouteAttempts(playbackRouteNoSceneMultiV5); got != 1 {
		t.Fatalf("no-scene route attempts = %d, want 1", got)
	}
	built, err := protocol.BuildPlaybackRequest(playbackRouteNoSceneMultiV5, "episode-no-scene", 1, profile, now)
	if err != nil {
		t.Fatal(err)
	}
	if built.Signing != PlaybackSigningV5 || built.Request.Method != http.MethodPost ||
		built.Request.URL.Path != v103PlaybackMultiPath {
		t.Fatalf("no-scene request = %s %s signing=%d", built.Request.Method, built.Request.URL, built.Signing)
	}
	if built.Request.Header.Get("Content-Encoding") != "gzip" ||
		built.Request.Header.Get("Content-Type") != "application/json; charset=utf-8" {
		t.Fatalf("no-scene content headers = %v", built.Request.Header)
	}
	compressed := readV103RequestBody(t, built.Request)
	reader, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		t.Fatalf("no-scene body is not gzip: %v", err)
	}
	plain, err := io.ReadAll(reader)
	_ = reader.Close()
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]json.RawMessage
	if err := json.Unmarshal(plain, &payload); err != nil {
		t.Fatalf("no-scene body is not JSON: %v", err)
	}
	if string(payload["video_id"]) != `"episode-no-scene"` {
		t.Fatalf("no-scene video_id = %s", payload["video_id"])
	}
	var contentType int
	if err := json.Unmarshal(payload["content_type"], &contentType); err != nil || contentType != 1 {
		t.Fatalf("no-scene content_type = %s (err=%v), want 1", payload["content_type"], err)
	}
	if _, exists := payload["dr_scene"]; exists {
		t.Fatalf("no-scene body must omit dr_scene: %s", plain)
	}
	var mixed map[string][]string
	if err := json.Unmarshal(payload["mixed_video_id_map"], &mixed); err != nil ||
		len(mixed) != 1 || len(mixed["1"]) != 1 || mixed["1"][0] != "episode-no-scene" {
		t.Fatalf("no-scene mixed_video_id_map = %s (err=%v)", payload["mixed_video_id_map"], err)
	}
	var biz map[string]json.RawMessage
	if err := json.Unmarshal(payload["biz_param"], &biz); err != nil {
		t.Fatal(err)
	}
	if _, exists := biz["caller_scene"]; exists {
		t.Fatalf("no-scene biz_param must omit caller_scene: %s", payload["biz_param"])
	}
	for key, want := range map[string]string{
		"detail_page_version": "0", "device_level": "1",
		"disable_digg_stat": "false", "disable_video_relate_book": "false",
		"need_all_video_definition": "true", "need_mp4_align": "false",
		"use_os_player": "false", "use_server_dns": "false", "video_platform": "1024",
	} {
		if got := string(biz[key]); got != want {
			t.Errorf("no-scene biz_param[%s] = %s, want %s", key, got, want)
		}
	}

	otherContent := V103PlaybackProtocol{ContentType: 2}
	if got := otherContent.MaxRouteAttempts(playbackRouteNoSceneMultiV5); got != 0 {
		t.Fatalf("content_type=2 no-scene route attempts = %d, want 0", got)
	}
	if _, err := otherContent.BuildPlaybackRequest(playbackRouteNoSceneMultiV5, "episode-no-scene", 1, profile, now); err == nil {
		t.Fatal("no-scene route accepted unsupported content_type=2")
	}
}

func TestV103PlaybackAdapterBuildsIndependentPreSignedLegacyRequest(t *testing.T) {
	protocol := NewV103PlaybackProtocol()
	profile := v103TestRegisteredProfile(t)
	built, err := protocol.BuildPlaybackRequest(PlaybackRouteLegacy, "episode-legacy", 1, profile, time.UnixMilli(1_800_000_000_123))
	if err != nil {
		t.Fatal(err)
	}
	if built.Signing != PlaybackSigningPreSigned || built.Request.Method != http.MethodPost ||
		built.Request.URL.Path != v103PlaybackLegacyPath {
		t.Fatalf("Legacy request = %+v", built)
	}
	if built.Request.Header.Get("x-argus") == "" || !strings.HasPrefix(built.Request.Header.Get("x-argus"), "8o") ||
		built.Request.Header.Get("x-ladon") == "" || built.Request.Header.Get("x-gorgon") == "" ||
		built.Request.Header.Get("x-medusa") != "" {
		t.Fatalf("Legacy signature family mismatch: %v", built.Request.Header)
	}
	body := readV103RequestBody(t, built.Request)
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatal(err)
	}
	if payload["video_id"] != "episode-legacy" {
		t.Fatalf("Legacy body = %s", body)
	}
}

func TestV103PlaybackV5RequestCanPassThroughCoreSigner(t *testing.T) {
	protocol := NewV103PlaybackProtocol()
	profile := v103TestRegisteredProfile(t)
	built, err := protocol.BuildPlaybackRequest(PlaybackRouteSingleV5, "episode-sign", 1, profile, time.UnixMilli(1_800_000_000_123))
	if err != nil {
		t.Fatal(err)
	}
	body := readV103RequestBody(t, built.Request)
	signed, err := NewV103Signer().Sign(context.Background(), SigningInput{
		Method: built.Request.Method, URL: built.Request.URL.String(), Body: body, Profile: profile,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"x-khronos", "x-gorgon", "x-helios", "x-medusa", "x-argus", "x-ladon"} {
		if signed.Headers.Get(name) == "" {
			t.Errorf("V5 signer omitted %s", name)
		}
	}
	if strings.SplitN(signed.URL, "?", 2)[0] != strings.SplitN(built.Request.URL.String(), "?", 2)[0] {
		t.Fatal("V5 signer changed origin or path")
	}
}

func TestV103PlaybackAdapterBuildsDedicatedDynamicV5Request(t *testing.T) {
	protocol := NewV103PlaybackProtocol()
	profile := v103TestRegisteredProfile(t)
	now := time.UnixMilli(1_800_000_000_123).UTC()

	built, err := protocol.BuildPlaybackRequest(playbackRouteDynamicV5, "episode-dynamic", 1, profile, now)
	if err != nil {
		t.Fatal(err)
	}
	if built.Signing != PlaybackSigningV5 || built.Request.Method != http.MethodPost ||
		built.Request.URL.Path != v103PlaybackDynamicPath {
		t.Fatalf("Dynamic request = %s %s signing=%d", built.Request.Method, built.Request.URL, built.Signing)
	}
	if protocol.MaxRouteAttempts(playbackRouteDynamicV5) != 1 {
		t.Fatal("Dynamic route must have exactly one request attempt")
	}
	pairs, err := v103PlaybackQueryPairs(profile, protocol.DeviceType, now)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := built.Request.URL.RawQuery, v103EncodeQuery(pairs); got != want {
		t.Fatalf("Dynamic ordered query = %q, want %q", got, want)
	}
	if built.Request.Header.Get("Content-Encoding") != "gzip" ||
		built.Request.Header.Get("Content-Type") != "application/json; charset=utf-8" {
		t.Fatalf("Dynamic content headers = %v", built.Request.Header)
	}

	compressed := readV103RequestBody(t, built.Request)
	reader, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		t.Fatalf("Dynamic body is not gzip: %v", err)
	}
	plain, err := io.ReadAll(reader)
	_ = reader.Close()
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]json.RawMessage
	if err := json.Unmarshal(plain, &payload); err != nil {
		t.Fatalf("Dynamic body is not JSON: %v", err)
	}
	if _, exists := payload["video_id"]; exists {
		t.Fatalf("Dynamic body must omit top-level video_id: %s", plain)
	}
	if _, exists := payload["content_type"]; exists {
		t.Fatalf("Dynamic body must omit top-level content_type: %s", plain)
	}
	if string(payload["dr_scene"]) != `"player"` {
		t.Fatalf("Dynamic dr_scene = %s", payload["dr_scene"])
	}
	var mixed map[string][]string
	if err := json.Unmarshal(payload["mixed_video_id_map"], &mixed); err != nil ||
		len(mixed["1"]) != 1 || mixed["1"][0] != "episode-dynamic" || len(mixed) != 1 {
		t.Fatalf("Dynamic mixed_video_id_map = %s (err=%v)", payload["mixed_video_id_map"], err)
	}
	var biz map[string]json.RawMessage
	if err := json.Unmarshal(payload["biz_param"], &biz); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{
		"device_level": "1", "video_platform": "1024", "caller_scene": `"player"`,
		"need_all_video_definition": "true", "disable_digg_stat": "false",
		"disable_video_relate_book": "false", "need_mp4_align": "false",
		"use_os_player": "false", "use_server_dns": "false",
	} {
		if got := string(biz[key]); got != want {
			t.Errorf("Dynamic biz_param[%s] = %s, want %s", key, got, want)
		}
	}
}

func TestV103PlaybackAdapterPreservesFallbackAPIWhenPrimaryModelFails(t *testing.T) {
	protocol := NewV103PlaybackProtocol()
	const fallbackURL = "https://play.fqnovel.com/fallback?signature=fixture"
	marshalJSON := func(value any) json.RawMessage {
		t.Helper()
		raw, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}

	tests := []struct {
		name     string
		response any
	}{
		{
			name: "entry fallback survives empty video list",
			response: map[string]any{"code": 0, "data": map[string]any{
				"fallback_api": fallbackURL,
				"video_model":  string(marshalJSON(map[string]any{"video_id": "video-1", "video_list": []any{}})),
			}},
		},
		{
			name: "model fallback survives invalid expiry",
			response: map[string]any{"code": 0, "data": map[string]any{
				"video_model": string(marshalJSON(map[string]any{
					"video_id": "video-2", "url_expire": "not-a-timestamp", "fallback_api": fallbackURL,
					"video_list": []any{map[string]any{
						"main_url":   "https://media.invalid/video.mp4",
						"video_meta": map[string]any{"definition": "720p"},
					}},
				})),
			}},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			candidate, err := protocol.ParsePlaybackResponse(PlaybackRouteSingleV5, http.StatusOK, marshalJSON(test.response), "episode")
			if err == nil {
				t.Fatal("invalid primary model unexpectedly parsed")
			}
			if candidate.FallbackAPI != fallbackURL {
				t.Fatalf("fallback API lost on parse error: candidate=%+v err=%v", candidate, err)
			}
		})
	}
}

func v103PlaybackResponseForCodecs(t *testing.T, codecs ...string) []byte {
	t.Helper()
	rows := make([]map[string]any, 0, len(codecs))
	for index, codec := range codecs {
		rows = append(rows, map[string]any{
			"main_url": "https://media.invalid/" + strings.ToLower(codec) + ".mp4",
			"video_meta": map[string]any{
				"definition": []string{"2160p", "1080p", "720p", "540p"}[index%4],
				"codec_type": codec,
				"vwidth":     3840 / (index + 1),
				"vheight":    2160 / (index + 1),
				"bitrate":    int64(8_000_000 - index*1_000_000),
			},
		})
	}
	video, err := json.Marshal(map[string]any{
		"video_id": "video-codec-fixture", "video_duration": 42, "video_list": rows,
	})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(map[string]any{
		"code": 0,
		"data": map[string]any{
			"fallback_api": "https://play.fqnovel.com/fallback?sig=codec-fixture",
			"video_model":  string(video),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestV103PlaybackAdapterParsesDynamicEpisodeGroup(t *testing.T) {
	protocol := NewV103PlaybackProtocol()
	videoJSON, err := json.Marshal(map[string]any{
		"video_id": "dynamic-video",
		"video_list": []any{
			map[string]any{
				"main_url":   "https://media.invalid/dynamic.mp4",
				"video_meta": map[string]any{"definition": "1080p", "codec_type": "h264"},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	row, err := json.Marshal(map[string]any{"video_model": string(videoJSON)})
	if err != nil {
		t.Fatal(err)
	}
	legacyVideoJSON, err := json.Marshal(map[string]any{
		"video_id": "legacy-video",
		"video_list": []any{
			map[string]any{
				"main_url":   "https://media.invalid/legacy.mp4",
				"video_meta": map[string]any{"definition": "720p", "codec_type": "h264"},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	legacyRow, err := json.Marshal(map[string]any{"video_model": string(legacyVideoJSON)})
	if err != nil {
		t.Fatal(err)
	}
	// Ignore an unmatched Dynamic group and continue to the established group.
	raw, err := json.Marshal(map[string]any{
		"code": 0,
		"data": map[string]any{
			"1":    map[string]any{"some-other-episode": json.RawMessage(row)},
			"1004": map[string]any{"episode-dynamic": json.RawMessage(legacyRow)},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	candidate, err := protocol.ParsePlaybackResponse(playbackRouteDynamicV5, http.StatusOK, raw, "episode-dynamic")
	if err != nil {
		t.Fatal(err)
	}
	if candidate.VideoID != "legacy-video" || len(candidate.Streams) != 1 ||
		candidate.Streams[0].URL != "https://media.invalid/legacy.mp4" {
		t.Fatalf("parser failed to continue after unmatched group: %+v", candidate)
	}

	// When both are present, the matching Dynamic "1" group has priority.
	raw, err = json.Marshal(map[string]any{
		"code": 0,
		"data": map[string]any{
			"1":    map[string]any{"episode-dynamic": json.RawMessage(row)},
			"1004": map[string]any{"episode-dynamic": json.RawMessage(legacyRow)},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	candidate, err = protocol.ParsePlaybackResponse(playbackRouteDynamicV5, http.StatusOK, raw, "episode-dynamic")
	if err != nil {
		t.Fatal(err)
	}
	if candidate.VideoID != "dynamic-video" || len(candidate.Streams) != 1 ||
		candidate.Streams[0].URL != "https://media.invalid/dynamic.mp4" {
		t.Fatalf("Dynamic group was not selected: %+v", candidate)
	}
}

func TestV103PlaybackAdapterFiltersByteVC2WhenCompatibleStreamsExist(t *testing.T) {
	raw := v103PlaybackResponseForCodecs(t, "bytevc2", "hevc", "h264", "bytevc1")
	candidate, err := NewV103PlaybackProtocol().ParsePlaybackResponse(
		PlaybackRouteSingleV5, http.StatusOK, raw, "episode-codec",
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(candidate.Streams) != 3 {
		t.Fatalf("filtered streams = %+v, want HEVC/H264/ByteVC1", candidate.Streams)
	}
	got := make(map[string]bool, len(candidate.Streams))
	for _, stream := range candidate.Streams {
		got[canonicalPlaybackCodec(stream.Codec)] = true
		if isV103ByteVC2Codec(stream.Codec) {
			t.Fatalf("incompatible ByteVC2/VVC stream was retained: %+v", stream)
		}
	}
	for _, codec := range []string{"hevc", "h264", "bytevc1"} {
		if !got[codec] {
			t.Errorf("compatible codec %q was removed: %+v", codec, candidate.Streams)
		}
	}
}

func TestV103PlaybackAdapterRejectsOnlyByteVC2AndVVCStreams(t *testing.T) {
	for _, codec := range []string{"bytevc2", "bvc2", "vvc", "h266"} {
		t.Run(codec, func(t *testing.T) {
			candidate, err := NewV103PlaybackProtocol().ParsePlaybackResponse(
				PlaybackRouteSingleV5, http.StatusOK, v103PlaybackResponseForCodecs(t, codec), "episode-codec",
			)
			protocolErr, ok := err.(*PlaybackProtocolError)
			if !ok || protocolErr.kind != PlaybackFailureNoCompatibleStream {
				t.Fatalf("error = %v, want no-compatible-stream protocol error", err)
			}
			if len(candidate.Streams) != 0 {
				t.Fatalf("unsupported streams leaked from rejected candidate: %+v", candidate.Streams)
			}
			if candidate.FallbackAPI != "https://play.fqnovel.com/fallback?sig=codec-fixture" {
				t.Fatalf("fallback_api lost with incompatible-only model: %+v", candidate)
			}
			if !playbackMayAdvance(protocolErr.kind) {
				t.Fatalf("no-compatible-stream was not eligible for bounded route fallback")
			}
		})
	}
}

func TestV103PlaybackAdapterParsesMixedStreamsAndFallbackAPI(t *testing.T) {
	video := map[string]any{
		"status": 10, "video_id": "video-123", "media_type": "video", "video_duration": 42.5,
		"url_expire": 1_893_456_000,
		"video_list": []any{
			map[string]any{
				"main_url":   "https://media.invalid/clear.mp4",
				"backup_url": "https://media.invalid/clear-backup.mp4",
				"video_meta": map[string]any{
					"definition": "720p", "quality": "normal", "codec_type": "h264",
					"vwidth": 720, "vheight": 1280, "bitrate": 900000, "size": 1200000,
				},
			},
			map[string]any{
				"main_url": "https://media.invalid/protected.mp4",
				"encrypt_info": map[string]any{
					"encrypt": true, "encryption_method": "cenc-aes-ctr",
					"kid": "fixture-kid", "spade_a": "AQIDBA==",
				},
				"video_meta": map[string]any{
					"definition": "1080p", "codec_type": "hevc", "vwidth": 1080,
					"vheight": 1920, "bitrate": 1900000,
				},
			},
		},
		"fallback_api": "https://play.fqnovel.com/fallback?sig=fixture",
	}
	videoJSON, err := json.Marshal(video)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(map[string]any{
		"code": 0, "data": map[string]any{"video_model": string(videoJSON)},
	})
	if err != nil {
		t.Fatal(err)
	}
	candidate, err := NewV103PlaybackProtocol().ParsePlaybackResponse(PlaybackRouteSingleV5, http.StatusOK, raw, "episode-123")
	if err != nil {
		t.Fatal(err)
	}
	if candidate.EpisodeID != "episode-123" || candidate.VideoID != "video-123" ||
		candidate.DurationSeconds != 43 || candidate.ExpiresAt != 1_893_456_000 {
		t.Fatalf("candidate metadata = %+v", candidate)
	}
	if len(candidate.Streams) != 2 || candidate.Streams[0].Codec != "h264" ||
		candidate.Streams[0].BackupURL != "https://media.invalid/clear-backup.mp4" {
		t.Fatalf("clear streams = %+v", candidate.Streams)
	}
	protected := candidate.Streams[1]
	if !protected.Protected || protected.Encryption != "cenc-aes-ctr" || protected.KeyMaterial.IsZero() {
		t.Fatalf("protected stream lost its DRM context: %+v", protected)
	}
	if candidate.FallbackAPI != "https://play.fqnovel.com/fallback?sig=fixture" {
		t.Fatalf("fallback_api = %q", candidate.FallbackAPI)
	}
	playback, err := buildPlayback(candidate, "episode-123", time.Unix(1_700_000_000, 0))
	if err != nil || len(playback.Streams) != 2 {
		t.Fatalf("Core validation failed: playback=%+v err=%v", playback, err)
	}
}

func TestV103PlaybackAdapterParsesDynamicDASHVideoAndAudio(t *testing.T) {
	video := map[string]any{
		"video_id":       "dynamic-video",
		"video_duration": 31,
		"dynamic_video": map[string]any{
			"dynamic_video_list": []any{
				map[string]any{
					"main_url": "https://media.invalid/dynamic.mpd",
					"video_meta": map[string]any{
						"definition": "1080p", "quality": "high", "codec_type": "h264",
						"vwidth": 1080, "vheight": 1920,
					},
				},
			},
			"dynamic_audio_list": []any{
				map[string]any{
					"main_url":   "https://media.invalid/audio.m4a",
					"backup_url": "https://media.invalid/audio-backup.m4a",
				},
			},
		},
	}
	videoJSON, err := json.Marshal(video)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(map[string]any{
		"code": 0,
		"data": map[string]any{"video_model": string(videoJSON)},
	})
	if err != nil {
		t.Fatal(err)
	}
	candidate, err := NewV103PlaybackProtocol().ParsePlaybackResponse(
		PlaybackRouteSingleV5, http.StatusOK, raw, "episode-dynamic",
	)
	if err != nil {
		t.Fatal(err)
	}
	if candidate.VideoID != "dynamic-video" || candidate.DurationSeconds != 31 {
		t.Fatalf("dynamic metadata = %+v", candidate)
	}
	if len(candidate.Streams) != 1 {
		t.Fatalf("dynamic streams = %+v, want one DASH representation", candidate.Streams)
	}
	stream := candidate.Streams[0]
	if stream.URL != "https://media.invalid/dynamic.mpd" || !stream.DASH || stream.HLS || stream.Codec != "h264" {
		t.Fatalf("dynamic DASH stream = %+v", stream)
	}
	if candidate.AudioURL != "https://media.invalid/audio.m4a" {
		t.Fatalf("dynamic audio URL = %q", candidate.AudioURL)
	}
	playback, err := buildPlayback(candidate, "episode-dynamic", time.Unix(1, 0))
	if err != nil {
		t.Fatalf("build dynamic playback: %v", err)
	}
	if playback.AudioURL != candidate.AudioURL || len(playback.Streams) != 1 || !playback.Streams[0].DASH {
		t.Fatalf("built playback did not retain dynamic audio/video metadata: %+v", playback)
	}
}

func TestV103PlaybackAdapterRejectsTooManyDynamicRepresentations(t *testing.T) {
	items := make([]any, 33)
	for i := range items {
		items[i] = map[string]any{
			"main_url":   "https://media.invalid/video.mpd",
			"video_meta": map[string]any{"codec_type": "h264", "vtype": "dash"},
		}
	}
	videoJSON, err := json.Marshal(map[string]any{
		"video_id":      "dynamic-limit",
		"dynamic_video": map[string]any{"dynamic_video_list": items},
	})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(map[string]any{
		"code": 0,
		"data": map[string]any{"video_model": string(videoJSON)},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = NewV103PlaybackProtocol().ParsePlaybackResponse(
		PlaybackRouteSingleV5, http.StatusOK, raw, "episode-dynamic-limit",
	)
	if err == nil || !strings.Contains(err.Error(), "32-representation limit") {
		t.Fatalf("dynamic representation limit error = %v", err)
	}
}

func TestV103PlaybackAdapterRejectsTooManyDynamicAudioTracks(t *testing.T) {
	audioItems := make([]any, 33)
	for i := range audioItems {
		audioItems[i] = map[string]any{"main_url": "https://media.invalid/audio.m4a"}
	}
	videoJSON, err := json.Marshal(map[string]any{
		"video_id": "dynamic-audio-limit",
		"dynamic_video": map[string]any{
			"dynamic_video_list": []any{
				map[string]any{
					"main_url":   "https://media.invalid/video.mpd",
					"video_meta": map[string]any{"codec_type": "h264", "vtype": "dash"},
				},
			},
			"dynamic_audio_list": audioItems,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(map[string]any{
		"code": 0,
		"data": map[string]any{"video_model": string(videoJSON)},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = NewV103PlaybackProtocol().ParsePlaybackResponse(
		PlaybackRouteSingleV5, http.StatusOK, raw, "episode-dynamic-audio-limit",
	)
	if err == nil || !strings.Contains(err.Error(), "32-audio-representation limit") {
		t.Fatalf("dynamic audio representation limit error = %v", err)
	}
}

func TestV103PlaybackAdapterParsesVideoTabKeyedListAndFallbackEnvelope(t *testing.T) {
	video := map[string]any{
		"video_id": "video-tab", "video_duration": 30,
		"video_list": map[string]any{
			"0": map[string]any{
				"main_url":   "https://media.invalid/360.mp4",
				"video_meta": map[string]any{"codec_type": "h264", "vwidth": 640, "vheight": 360},
			},
		},
	}
	videoJSON, _ := json.Marshal(video)
	raw, _ := json.Marshal(map[string]any{
		"code": 0,
		"data": map[string]any{
			"video_model_data": map[string]any{
				"episode-tab": map[string]any{"video_model": string(videoJSON)},
			},
		},
	})
	candidate, err := NewV103PlaybackProtocol().ParsePlaybackResponse(PlaybackRouteVideoTab, http.StatusOK, raw, "episode-tab")
	if err != nil {
		t.Fatal(err)
	}
	if len(candidate.Streams) != 1 || candidate.Streams[0].Definition != "0" {
		t.Fatalf("keyed video list = %+v", candidate.Streams)
	}

	fallbackRaw, _ := json.Marshal(map[string]any{
		"code": 0,
		"video_info": map[string]any{
			"data": map[string]any{"video_model": string(videoJSON)},
		},
	})
	fallback, err := NewV103PlaybackProtocol().ParseFallbackResponse(PlaybackRouteSingleV5, http.StatusOK, fallbackRaw, "episode-tab")
	if err != nil || len(fallback.Streams) != 1 {
		t.Fatalf("fallback candidate=%+v err=%v", fallback, err)
	}
}

func TestV103PlaybackAdapterClassifiesAnonymousLimitAsDeviceRejected(t *testing.T) {
	_, err := NewV103PlaybackProtocol().ParsePlaybackResponse(
		PlaybackRouteVideoTab, http.StatusOK, []byte(`{"code":110001,"data":{}}`), "episode",
	)
	if err == nil {
		t.Fatal("anonymous-limit response was accepted")
	}
	protocolErr, ok := err.(*PlaybackProtocolError)
	if !ok || protocolErr.kind != PlaybackFailureDeviceRejected {
		t.Fatalf("110001 error = %v, want typed DeviceRejected", err)
	}
}

func TestV103PlaybackAdapterRejectsBadBusinessAndDRMMetadata(t *testing.T) {
	protocol := NewV103PlaybackProtocol()
	if _, err := protocol.ParsePlaybackResponse(PlaybackRouteSingleV5, http.StatusOK,
		[]byte(`{"code":1001,"message":"denied","data":{}}`), "episode"); err == nil {
		t.Fatal("non-zero business code was accepted")
	}
	videoJSON := `{"video_id":"v","video_list":[{"main_url":"https://media.invalid/v.mp4","encrypt_info":{"encrypt":true,"encryption_method":"cenc-aes-ctr"},"video_meta":{"definition":"720p","codec_type":"h264"}}]}`
	raw, _ := json.Marshal(map[string]any{"code": 0, "data": map[string]any{"video_model": videoJSON}})
	if _, err := protocol.ParsePlaybackResponse(PlaybackRouteSingleV5, http.StatusOK, raw, "episode"); err == nil {
		t.Fatal("protected stream without spade_a was accepted")
	}
}

func TestV103PlaybackAdapterDecodesBase64URLAndLimitsOrigin(t *testing.T) {
	const target = "https://media.invalid/encoded.mp4"
	encoded := base64.RawURLEncoding.EncodeToString([]byte(target))
	if got, err := decodeV103PlaybackMediaURL(encoded, ""); err != nil || got != target {
		t.Fatalf("base64 playback URL = %q, err=%v", got, err)
	}
	profile := v103TestRegisteredProfile(t)
	protocol := V103PlaybackProtocol{APIOrigin: "http://127.0.0.1"}
	if _, err := protocol.BuildPlaybackRequest(PlaybackRouteSingleV5, "episode", 1, profile, time.Now()); err == nil {
		t.Fatal("non-HTTPS playback origin was accepted")
	}
	protocol = V103PlaybackProtocol{APIOrigin: "https://example.invalid"}
	if protocol.MaxRouteAttempts(PlaybackRouteVideoTab) != 1 {
		t.Fatal("custom origin must not get an unverified alternate host")
	}
}

func TestPlaybackSelectionDerivesOnlyItsOwnSpadeKeyAndRedactsIt(t *testing.T) {
	const wrapped = "nLwSxG6JI85zhT//c7AK4HauO+lzrg7TdZwO0XWrP+J0pDypqQ=="
	material, err := NewPlaybackKeyMaterial(wrapped)
	if err != nil {
		t.Fatal(err)
	}
	selection := PlaybackSelection{Stream: PlaybackStream{Protected: true, keyMaterial: material}}
	derived, err := selection.DeriveContentKey()
	if err != nil {
		t.Fatal(err)
	}
	if derived.Hex() != "1be760855c48a8c86000eeb8c5bb1010" || derived.Version() != "1" {
		t.Fatalf("derived content key = %s/%s", derived.Hex(), derived.Version())
	}
	if got := fmt.Sprintf("%v %#v", derived, derived); strings.Contains(got, derived.Hex()) {
		t.Fatalf("derived key leaked through formatting: %s", got)
	}
	clear := PlaybackSelection{Stream: PlaybackStream{Protected: false}}
	if _, err := clear.DeriveContentKey(); err == nil {
		t.Fatal("clear stream unexpectedly produced a content key")
	}
}

// TestV103PlaybackClientUsesFallbackAPIAfterPrimaryModelParseFailure exercises
// the real V103 adapter, Core signer, bounded transport and fallback parser as
// one operation. The fallback URL is preserved from an unusable primary model.
func TestV103PlaybackClientUsesFallbackAPIAfterOnlyByteVC2PrimaryModel(t *testing.T) {
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	profile := v103TestRegisteredProfile(t)
	stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
	if err != nil {
		t.Fatal(err)
	}

	fallbackModel, err := json.Marshal(map[string]any{
		"video_id":       "video-fallback",
		"media_type":     "video",
		"video_duration": 61,
		"video_list": []any{map[string]any{
			"main_url": "https://media.invalid/fallback.mp4",
			"video_meta": map[string]any{
				"definition": "720p", "quality": "normal", "codec_type": "h264",
				"vwidth": 720, "vheight": 1280, "bitrate": 800000,
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	fallbackResponse, err := json.Marshal(map[string]any{
		"code": 0,
		"data": map[string]any{"video_model": string(fallbackModel)},
	})
	if err != nil {
		t.Fatal(err)
	}

	primaryModel, err := json.Marshal(map[string]any{
		"video_id": "video-primary-bytevc2-only",
		"video_list": []any{map[string]any{
			"main_url": "https://media.invalid/bytevc2-only.mp4",
			"video_meta": map[string]any{
				"definition": "2160p", "codec_type": "bytevc2",
				"vwidth": 2160, "vheight": 3840, "bitrate": 9_000_000,
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	const fallbackURL = "https://play.fqnovel.com/fallback?signature=fixture"
	primaryResponse, err := json.Marshal(map[string]any{
		"code": 0,
		"data": map[string]any{
			"fallback_api": fallbackURL,
			"video_model":  string(primaryModel),
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	calls := make([]string, 0, 3)
	roundTrip := m2TestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		calls = append(calls, request.Method+" "+request.URL.Host+request.URL.Path)
		status := http.StatusOK
		body := []byte(nil)
		switch request.URL.Path {
		case "/activate":
			if request.Method != http.MethodGet {
				t.Errorf("activation method = %s", request.Method)
			}
			status = http.StatusNoContent
		case v103PlaybackVideoTabPath:
			if request.Method != http.MethodGet ||
				(request.URL.Host != "api5-normal-sinfonlineb.fqnovel.com" && request.URL.Host != "api5-normal-sinfonlinea.fqnovel.com") {
				t.Errorf("VideoTab request target = %s %s; want GET on host B or A", request.Method, request.URL)
			}
			// The endpoint is explicitly absent in this fixture. Exercise the
			// bounded B→A failover before continuing to the Single route.
			status = http.StatusNotFound
		case v103PlaybackSinglePath:
			if request.Method != http.MethodPost || request.URL.Host != "api5-normal-sinfonlinea.fqnovel.com" {
				t.Errorf("primary request target = %s %s; want host A", request.Method, request.URL)
			}
			if request.URL.Query().Get("rom_version") != profile.Device.PlaybackROMVersion() {
				t.Errorf("primary rom_version = %q", request.URL.Query().Get("rom_version"))
			}
			for _, name := range []string{"x-khronos", "x-gorgon", "x-helios", "x-medusa", "x-argus", "x-ladon"} {
				if request.Header.Get(name) == "" {
					t.Errorf("Core did not attach %s", name)
				}
			}
			body = primaryResponse
		case "/fallback":
			if request.Method != http.MethodGet || request.URL.Host != "play.fqnovel.com" {
				t.Errorf("fallback request target = %s %s", request.Method, request.URL)
			}
			query := request.URL.Query()
			if query.Get("signature") != "fixture" || query.Get("codec_type") != "1" || query.Get("force_codec") != "h264" {
				t.Errorf("fallback query did not retain signature and apply first codec variant: %s", request.URL.RawQuery)
			}
			body = fallbackResponse
		default:
			t.Errorf("unexpected network request: %s %s", request.Method, request.URL)
			status = http.StatusNotFound
		}
		return &http.Response{
			StatusCode: status,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(bytes.NewReader(body)),
			Request:    request,
		}, nil
	})

	client, err := NewClient(Options{
		RoundTripper:     roundTrip,
		ProfileStore:     &playbackMemoryStore{profile: stored},
		Device:           testDevice(),
		DeviceProtocol:   &fixtureDeviceProtocol{origin: "https://device.invalid"},
		PlaybackProtocol: NewV103PlaybackProtocol(),
		Signer:           NewV103Signer(),
		RequestTimeout:   2 * time.Second,
		Clock:            func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	resolution, err := client.ResolvePlayback(context.Background(), "episode-fallback", PlaybackOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !resolution.Diagnostics.FallbackUsed || resolution.Diagnostics.SelectedRoute != PlaybackRouteSingleV5 {
		t.Fatalf("fallback diagnostics = %+v", resolution.Diagnostics)
	}
	foundNoCompatibleAttempt := false
	for _, attempt := range resolution.Diagnostics.Attempts {
		if attempt.Route == PlaybackRouteSingleV5 && attempt.Failure == PlaybackFailureNoCompatibleStream {
			foundNoCompatibleAttempt = true
			break
		}
	}
	if !foundNoCompatibleAttempt {
		t.Fatalf("primary ByteVC2-only response was not diagnosed as incompatible: %+v", resolution.Diagnostics)
	}
	if resolution.Selection.Stream.URL != "https://media.invalid/fallback.mp4" ||
		resolution.Selection.Stream.Codec != "h264" ||
		resolution.Selection.Stream.Definition != "720p" {
		t.Fatalf("fallback selected stream = %+v", resolution.Selection.Stream)
	}
	wantCalls := []string{
		http.MethodGet + " device.invalid/activate",
		http.MethodGet + " api5-normal-sinfonlineb.fqnovel.com" + v103PlaybackVideoTabPath,
		http.MethodGet + " api5-normal-sinfonlinea.fqnovel.com" + v103PlaybackVideoTabPath,
		http.MethodPost + " api5-normal-sinfonlinea.fqnovel.com" + v103PlaybackSinglePath,
		http.MethodGet + " play.fqnovel.com/fallback",
	}
	if got := fmt.Sprint(calls); got != fmt.Sprint(wantCalls) {
		t.Fatalf("Core request sequence = %s, want %s", got, wantCalls)
	}
	if resolution.Diagnostics.Requests != 5 {
		t.Fatalf("Core counted %d requests, want activation + two VideoTab hosts + primary + fallback = 5", resolution.Diagnostics.Requests)
	}
}

func TestV103PlaybackRefreshesMiniReelIdentityOnceOn110001WithoutMutatingCatalogProfile(t *testing.T) {
	const episodeID = "episode-minireel-refresh"
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	profile := v103TestRegisteredProfile(t)
	stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
	if err != nil {
		t.Fatal(err)
	}
	store := &playbackMemoryStore{profile: stored}

	videoModel, err := json.Marshal(map[string]any{
		"video_id":       "video-minireel-refresh",
		"media_type":     "video",
		"video_duration": 45,
		"video_list": map[string]any{
			"0": map[string]any{
				"main_url": "https://media.invalid/minireel-refresh.mp4",
				"video_meta": map[string]any{
					"definition": "720p", "quality": "normal", "codec_type": "h264",
					"vwidth": 720, "vheight": 1280, "bitrate": 800000,
				},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	videoResponse, err := json.Marshal(map[string]any{
		"code": 0,
		"data": map[string]any{
			"video_model_data": map[string]any{
				episodeID: map[string]any{"video_model": string(videoModel)},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	identities := []playbackIdentity{
		{DeviceID: "123456789", InstallID: "123456780", CDID: "cdid-first", OpenUDID: "open-first", ClientUDID: "client-first"},
		{DeviceID: "223456789", InstallID: "223456780", CDID: "cdid-second", OpenUDID: "open-second", ClientUDID: "client-second"},
	}
	providerCalls := 0
	var videoTabIDs []string
	var calls []string
	roundTrip := m2TestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		calls = append(calls, request.Method+" "+request.URL.Path)
		status := http.StatusNoContent
		body := []byte(nil)
		switch request.URL.Path {
		case "/activate":
			if request.Method != http.MethodGet {
				t.Errorf("device activation method = %s, want GET", request.Method)
			}
		case v103PlaybackVideoTabPath:
			if request.Method != http.MethodGet {
				t.Errorf("VideoTab method = %s, want GET", request.Method)
			}
			deviceID := request.URL.Query().Get("device_id")
			videoTabIDs = append(videoTabIDs, deviceID)
			status = http.StatusOK
			if deviceID == identities[0].DeviceID {
				body = []byte(`{"code":110001,"data":{}}`)
			} else if deviceID == identities[1].DeviceID {
				body = videoResponse
			} else {
				t.Errorf("VideoTab used unexpected device_id %q", deviceID)
				body = []byte(`{"code":110001,"data":{}}`)
			}
		default:
			t.Errorf("unexpected request: %s %s", request.Method, request.URL)
			status = http.StatusNotFound
		}
		return &http.Response{
			StatusCode: status,
			Header:     make(http.Header),
			Body:       io.NopCloser(bytes.NewReader(body)),
			Request:    request,
		}, nil
	})

	client, err := NewClient(Options{
		RoundTripper:          roundTrip,
		ProfileStore:          store,
		Device:                testDevice(),
		DeviceProtocol:        &fixtureDeviceProtocol{origin: "https://device.invalid"},
		PlaybackProtocol:      V103PlaybackProtocol{APIOrigin: "https://fixture.invalid"},
		Signer:                NewV103Signer(),
		RequestTimeout:        2 * time.Second,
		PlaybackRequestBudget: 12,
		Clock:                 func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	client.playbackIdentityProvider = playbackIdentityProviderFunc(func(_ time.Time, _ DeviceDescriptor, _ playbackIdentityExchange) (playbackIdentity, error) {
		if providerCalls >= len(identities) {
			t.Fatalf("identity provider called %d times; refresh must be operation-bounded", providerCalls+1)
		}
		value := identities[providerCalls]
		providerCalls++
		return value, nil
	})

	resolution, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if resolution.Diagnostics.SelectedRoute != PlaybackRouteVideoTab ||
		resolution.Selection.Stream.URL != "https://media.invalid/minireel-refresh.mp4" {
		t.Fatalf("resolution = route %q stream %+v", resolution.Diagnostics.SelectedRoute, resolution.Selection.Stream)
	}
	if providerCalls != 2 {
		t.Fatalf("identity provider calls = %d, want initial registration + one refresh", providerCalls)
	}
	if got, want := fmt.Sprint(videoTabIDs), fmt.Sprint([]string{identities[0].DeviceID, identities[1].DeviceID}); got != want {
		t.Fatalf("VideoTab identity sequence = %s, want %s", got, want)
	}
	if got, want := fmt.Sprint(calls), fmt.Sprint([]string{"GET /activate", "GET " + v103PlaybackVideoTabPath, "GET " + v103PlaybackVideoTabPath}); got != want {
		t.Fatalf("network sequence = %s, want %s", got, want)
	}
	foundRefresh := false
	for _, attempt := range resolution.Diagnostics.Attempts {
		if attempt.Stage == "identity_refresh" && attempt.Failure == PlaybackFailureNone {
			foundRefresh = true
		}
	}
	if !foundRefresh {
		t.Fatalf("successful identity refresh missing from diagnostics: %+v", resolution.Diagnostics.Attempts)
	}

	persisted, err := decodeDeviceProfile(store.profile, defaultMaxProfileBytes)
	if err != nil {
		t.Fatal(err)
	}
	if persisted.DeviceID != profile.DeviceID || persisted.InstallID != profile.InstallID ||
		persisted.CDID != profile.CDID || persisted.OpenUDID != profile.OpenUDID ||
		persisted.ClientUDID != profile.ClientUDID {
		t.Fatalf("catalog ProfileStore was mutated by playback identity overlay: %+v", persisted)
	}
}

func TestV103PlaybackRefreshesMiniReelIdentityOnEmptySingleResponse(t *testing.T) {
	const episodeID = "episode-minireel-empty-refresh"
	now := time.Date(2026, 12, 4, 13, 0, 0, 0, time.UTC)
	profile := v103TestRegisteredProfile(t)
	stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
	if err != nil {
		t.Fatal(err)
	}
	store := &playbackMemoryStore{profile: stored}

	videoModel, err := json.Marshal(map[string]any{
		"video_id": "video-minireel-empty-refresh", "media_type": "video", "video_duration": 30,
		"video_list": []any{map[string]any{
			"main_url":   "https://media.invalid/minireel-empty-refresh.mp4",
			"video_meta": map[string]any{"definition": "720p", "quality": "normal", "codec_type": "h264"},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	responseBody, err := json.Marshal(map[string]any{
		"code": 0, "data": map[string]any{"video_model": string(videoModel)},
	})
	if err != nil {
		t.Fatal(err)
	}
	identities := []playbackIdentity{
		{DeviceID: "323456789", InstallID: "323456780", CDID: "empty-first", OpenUDID: "empty-open-first", ClientUDID: "empty-client-first"},
		{DeviceID: "423456789", InstallID: "423456780", CDID: "empty-second", OpenUDID: "empty-open-second", ClientUDID: "empty-client-second"},
	}
	providerCalls := 0
	var singleIDs []string
	var calls []string
	roundTrip := m2TestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		calls = append(calls, request.Method+" "+request.URL.Path)
		status := http.StatusNoContent
		var body []byte
		switch request.URL.Path {
		case "/activate":
		case v103PlaybackVideoTabPath:
			status = http.StatusNotFound
			body = []byte("route unavailable")
		case v103PlaybackSinglePath:
			status = http.StatusOK
			deviceID := request.URL.Query().Get("device_id")
			singleIDs = append(singleIDs, deviceID)
			if deviceID == identities[1].DeviceID {
				body = responseBody
			}
			// The first identity deliberately receives an empty 2xx response.
		default:
			t.Errorf("unexpected request: %s %s", request.Method, request.URL)
			status = http.StatusNotFound
		}
		return &http.Response{
			StatusCode: status,
			Header:     make(http.Header),
			Body:       io.NopCloser(bytes.NewReader(body)),
			Request:    request,
		}, nil
	})
	client, err := NewClient(Options{
		RoundTripper: roundTrip, ProfileStore: store, Device: testDevice(),
		DeviceProtocol:   &fixtureDeviceProtocol{origin: "https://device.invalid"},
		PlaybackProtocol: V103PlaybackProtocol{APIOrigin: "https://fixture.invalid"},
		Signer:           NewV103Signer(), RequestTimeout: 2 * time.Second,
		PlaybackRequestBudget: 12, Clock: func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	client.playbackIdentityProvider = playbackIdentityProviderFunc(func(_ time.Time, _ DeviceDescriptor, _ playbackIdentityExchange) (playbackIdentity, error) {
		if providerCalls >= len(identities) {
			t.Fatalf("identity provider called more than once for a rejected generation")
		}
		value := identities[providerCalls]
		providerCalls++
		return value, nil
	})

	resolution, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if resolution.Diagnostics.SelectedRoute != PlaybackRouteSingleV5 ||
		resolution.Selection.Stream.URL != "https://media.invalid/minireel-empty-refresh.mp4" {
		t.Fatalf("resolution = route %q stream %+v", resolution.Diagnostics.SelectedRoute, resolution.Selection.Stream)
	}
	if providerCalls != 2 {
		t.Fatalf("identity provider calls = %d, want exactly one refresh", providerCalls)
	}
	if got, want := fmt.Sprint(singleIDs), fmt.Sprint([]string{identities[0].DeviceID, identities[1].DeviceID}); got != want {
		t.Fatalf("Single V5 identity sequence = %s, want %s", got, want)
	}
	if got, want := fmt.Sprint(calls), fmt.Sprint([]string{"GET /activate", "GET " + v103PlaybackVideoTabPath, "POST " + v103PlaybackSinglePath, "POST " + v103PlaybackSinglePath}); got != want {
		t.Fatalf("network sequence = %s, want %s", got, want)
	}
}

func TestV103PlaybackDoesNotRefreshMiniReelIdentityTwiceWhenNewIdentityIsRejected(t *testing.T) {
	profile := v103TestRegisteredProfile(t)
	stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
	if err != nil {
		t.Fatal(err)
	}
	store := &playbackMemoryStore{profile: stored}
	now := time.Date(2026, 12, 4, 16, 0, 0, 0, time.UTC)
	identities := []playbackIdentity{
		{
			DeviceID: "823456789", InstallID: "823456780",
			CDID: "one-refresh-cdid-first", OpenUDID: "one-refresh-open-first",
			ClientUDID: "one-refresh-client-first",
		},
		{
			DeviceID: "923456789", InstallID: "923456780",
			CDID: "one-refresh-cdid-second", OpenUDID: "one-refresh-open-second",
			ClientUDID: "one-refresh-client-second",
		},
	}
	providerCalls := 0
	var videoTabDeviceIDs []string
	var calls []string
	roundTrip := m2TestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		calls = append(calls, request.Method+" "+request.URL.Path)
		status := http.StatusNoContent
		body := []byte(nil)
		switch request.URL.Path {
		case "/activate":
			if request.Method != http.MethodGet {
				t.Errorf("device activation method = %s, want GET", request.Method)
			}
		case v103PlaybackVideoTabPath:
			if request.Method != http.MethodGet {
				t.Errorf("VideoTab method = %s, want GET", request.Method)
			}
			status = http.StatusOK
			deviceID := request.URL.Query().Get("device_id")
			videoTabDeviceIDs = append(videoTabDeviceIDs, deviceID)
			body = []byte(`{"code":110001,"data":{}}`)
		default:
			t.Errorf("unexpected request: %s %s", request.Method, request.URL)
			status = http.StatusNotFound
		}
		return &http.Response{
			StatusCode: status,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(bytes.NewReader(body)),
			Request:    request,
		}, nil
	})

	client, err := NewClient(Options{
		RoundTripper:          roundTrip,
		ProfileStore:          store,
		Device:                testDevice(),
		DeviceProtocol:        &fixtureDeviceProtocol{origin: "https://device.invalid"},
		PlaybackProtocol:      V103PlaybackProtocol{APIOrigin: "https://fixture.invalid"},
		Signer:                NewV103Signer(),
		RequestTimeout:        2 * time.Second,
		PlaybackRequestBudget: 12,
		Clock:                 func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	client.playbackIdentityProvider = playbackIdentityProviderFunc(func(_ time.Time, _ DeviceDescriptor, _ playbackIdentityExchange) (playbackIdentity, error) {
		if providerCalls >= len(identities) {
			t.Fatalf("identity provider called %d times; a ResolvePlayback operation must never perform a third registration", providerCalls+1)
		}
		value := identities[providerCalls]
		providerCalls++
		return value, nil
	})

	resolution, err := client.ResolvePlayback(context.Background(), "episode-identity-rejected-after-refresh", PlaybackOptions{})
	if err == nil {
		t.Fatal("second 110001 response unexpectedly produced a playback result")
	}
	if got := ErrorCodeOf(err); got != CodeDeviceRejected {
		t.Fatalf("final error code = %q, want %q (err=%v)", got, CodeDeviceRejected, err)
	}
	if providerCalls != 2 {
		t.Fatalf("identity provider calls = %d, want exactly 2 (initial registration plus one refresh)", providerCalls)
	}
	if got, want := fmt.Sprint(videoTabDeviceIDs), fmt.Sprint([]string{
		identities[0].DeviceID, identities[1].DeviceID,
	}); got != want {
		t.Fatalf("VideoTab device_id sequence = %s, want %s", got, want)
	}
	if got, want := fmt.Sprint(calls), fmt.Sprint([]string{
		"GET /activate",
		"GET " + v103PlaybackVideoTabPath,
		"GET " + v103PlaybackVideoTabPath,
	}); got != want {
		t.Fatalf("request sequence = %s, want %s", got, want)
	}
	refreshSuccesses := 0
	for _, attempt := range resolution.Diagnostics.Attempts {
		if attempt.Stage == "identity_refresh" && attempt.Failure == PlaybackFailureNone {
			refreshSuccesses++
		}
	}
	if refreshSuccesses != 1 {
		t.Fatalf("successful identity refresh diagnostics = %d, want exactly one; attempts=%+v",
			refreshSuccesses, resolution.Diagnostics.Attempts)
	}
}

func TestV103NoSceneMultiUsesRefreshedIdentityAfterMultiEmptyResponse(t *testing.T) {
	const episodeID = "episode-no-scene-refreshed-identity"
	profile := v103TestRegisteredProfile(t)
	stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
	if err != nil {
		t.Fatal(err)
	}
	store := &playbackMemoryStore{profile: stored}
	now := time.Date(2026, 12, 4, 17, 0, 0, 0, time.UTC)

	videoModel, err := json.Marshal(map[string]any{
		"video_id":       episodeID,
		"media_type":     "video",
		"video_duration": 40,
		"video_list": []any{map[string]any{
			"main_url": "https://media.invalid/no-scene-identity-refresh.mp4",
			"video_meta": map[string]any{
				"definition": "720p", "quality": "normal", "codec_type": "h264",
				"vwidth": 720, "vheight": 1280, "bitrate": 800000,
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	successBody, err := json.Marshal(map[string]any{
		"code": 0,
		"data": map[string]any{
			"video_model_data": map[string]any{
				episodeID: map[string]any{"video_model": string(videoModel)},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	identities := []playbackIdentity{
		{
			DeviceID: "623456789", InstallID: "623456780",
			CDID: "no-scene-cdid-first", OpenUDID: "no-scene-open-first",
			ClientUDID: "no-scene-client-first",
		},
		{
			DeviceID: "723456789", InstallID: "723456780",
			CDID: "no-scene-cdid-second", OpenUDID: "no-scene-open-second",
			ClientUDID: "no-scene-client-second",
		},
	}
	providerCalls := 0
	var routeNames []string
	var routeDeviceIDs []string
	var calls []string
	multiAttempts := 0
	roundTrip := m2TestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		calls = append(calls, request.Method+" "+request.URL.Path)
		status := http.StatusNotFound
		var body []byte
		switch request.URL.Path {
		case "/activate":
			status = http.StatusNoContent
		case v103PlaybackVideoTabPath, v103PlaybackSinglePath, v103PlaybackDynamicPath:
			// Skip unrelated V103 routes so this test reaches MultiV5.
			status = http.StatusNotFound
			body = []byte("route unavailable")
		case v103PlaybackMultiPath:
			status = http.StatusOK
			deviceID := request.URL.Query().Get("device_id")
			routeDeviceIDs = append(routeDeviceIDs, deviceID)

			compressed := readV103RequestBody(t, request)
			reader, readErr := gzip.NewReader(bytes.NewReader(compressed))
			if readErr != nil {
				t.Fatalf("Multi request is not gzip: %v", readErr)
			}
			plain, readErr := io.ReadAll(reader)
			_ = reader.Close()
			if readErr != nil {
				t.Fatal(readErr)
			}
			var payload map[string]json.RawMessage
			if readErr := json.Unmarshal(plain, &payload); readErr != nil {
				t.Fatalf("Multi request is not JSON: %v", readErr)
			}
			route := "no_scene_multi"
			if _, hasScene := payload["dr_scene"]; hasScene {
				route = "multi"
			}
			routeNames = append(routeNames, route)

			switch multiAttempts {
			case 0:
				if deviceID != identities[0].DeviceID {
					t.Errorf("initial Multi request device_id = %q", deviceID)
				}
				// The first identity receives an empty 2xx; this must rotate once.
			case 1:
				if deviceID != identities[1].DeviceID {
					t.Errorf("retried Multi request device_id = %q, want refreshed identity", deviceID)
				}
				// The refreshed identity also receives an empty 2xx. The resolver
				// should advance to no-scene Multi without another registration.
			case 2:
				if route != "no_scene_multi" || deviceID != identities[1].DeviceID {
					t.Errorf("no-scene Multi route=%q device_id=%q, want refreshed identity", route, deviceID)
				}
				body = successBody
			default:
				t.Fatalf("unexpected additional shared Multi endpoint request #%d", multiAttempts+1)
			}
			multiAttempts++
		default:
			t.Errorf("unexpected request: %s %s", request.Method, request.URL)
		}
		return &http.Response{
			StatusCode: status,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(bytes.NewReader(body)),
			Request:    request,
		}, nil
	})

	client, err := NewClient(Options{
		RoundTripper:          roundTrip,
		ProfileStore:          store,
		Device:                testDevice(),
		DeviceProtocol:        &fixtureDeviceProtocol{origin: "https://device.invalid"},
		PlaybackProtocol:      V103PlaybackProtocol{APIOrigin: "https://fixture.invalid"},
		Signer:                NewV103Signer(),
		RequestTimeout:        2 * time.Second,
		PlaybackRequestBudget: 12,
		Clock:                 func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	client.playbackIdentityProvider = playbackIdentityProviderFunc(func(_ time.Time, _ DeviceDescriptor, _ playbackIdentityExchange) (playbackIdentity, error) {
		if providerCalls >= len(identities) {
			t.Fatalf("identity provider called %d times; no-scene Multi must reuse the one refreshed identity", providerCalls+1)
		}
		value := identities[providerCalls]
		providerCalls++
		return value, nil
	})

	resolution, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if resolution.Diagnostics.SelectedRoute != playbackRouteNoSceneMultiV5 ||
		resolution.Selection.Stream.URL != "https://media.invalid/no-scene-identity-refresh.mp4" {
		t.Fatalf("resolution = route %q stream %+v", resolution.Diagnostics.SelectedRoute, resolution.Selection.Stream)
	}
	if providerCalls != 2 {
		t.Fatalf("identity provider calls = %d, want initial registration plus one refresh", providerCalls)
	}
	if got, want := fmt.Sprint(routeNames), fmt.Sprint([]string{"multi", "multi", "no_scene_multi"}); got != want {
		t.Fatalf("Multi request body variants = %s, want %s", got, want)
	}
	if got, want := fmt.Sprint(routeDeviceIDs), fmt.Sprint([]string{
		identities[0].DeviceID, identities[1].DeviceID, identities[1].DeviceID,
	}); got != want {
		t.Fatalf("Multi device_id sequence = %s, want %s", got, want)
	}
	if got, want := fmt.Sprint(calls), fmt.Sprint([]string{
		"GET /activate",
		"GET " + v103PlaybackVideoTabPath,
		"POST " + v103PlaybackSinglePath,
		"POST " + v103PlaybackDynamicPath,
		"POST " + v103PlaybackMultiPath,
		"POST " + v103PlaybackMultiPath,
		"POST " + v103PlaybackMultiPath,
	}); got != want {
		t.Fatalf("request sequence = %s, want %s", got, want)
	}
}

func TestV103PlaybackDoesNotRefreshMiniReelIdentityForUnrelatedFailures(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
	}{
		{name: "unauthorized", status: http.StatusUnauthorized, body: `{}`},
		{name: "forbidden", status: http.StatusForbidden, body: `{}`},
		{name: "rate limited", status: http.StatusTooManyRequests, body: `{}`},
		{name: "server error", status: http.StatusServiceUnavailable, body: `{}`},
		{name: "malformed response", status: http.StatusOK, body: `not-json`},
		{name: "other business error", status: http.StatusOK, body: `{"code":12345,"data":{}}`},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			profile := v103TestRegisteredProfile(t)
			stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
			if err != nil {
				t.Fatal(err)
			}
			store := &playbackMemoryStore{profile: stored}
			now := time.Date(2026, 12, 4, 14, 0, 0, 0, time.UTC)
			identity := playbackIdentity{
				DeviceID: "523456789", InstallID: "523456780",
				CDID: "no-refresh-cdid", OpenUDID: "no-refresh-openudid",
				ClientUDID: "no-refresh-clientudid",
			}
			providerCalls := 0
			var playbackDeviceIDs []string
			var calls []string
			roundTrip := m2TestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
				calls = append(calls, request.Method+" "+request.URL.Path)
				status := http.StatusNotFound
				body := []byte("route unavailable")
				switch request.URL.Path {
				case "/activate":
					status = http.StatusNoContent
					body = nil
				case v103PlaybackVideoTabPath:
					status = testCase.status
					body = []byte(testCase.body)
				default:
					// Every later route is deliberately unavailable. For malformed
					// responses this proves fallback can advance without rotating
					// the MiniReel identity.
				}
				if request.URL.Path != "/activate" {
					deviceID := request.URL.Query().Get("device_id")
					if deviceID != "" {
						playbackDeviceIDs = append(playbackDeviceIDs, deviceID)
						if deviceID != identity.DeviceID {
							t.Errorf("route %s used unexpected device_id %q", request.URL.Path, deviceID)
						}
					}
				}
				return &http.Response{
					StatusCode: status,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(bytes.NewReader(body)),
					Request:    request,
				}, nil
			})

			client, err := NewClient(Options{
				RoundTripper:          roundTrip,
				ProfileStore:          store,
				Device:                testDevice(),
				DeviceProtocol:        &fixtureDeviceProtocol{origin: "https://device.invalid"},
				PlaybackProtocol:      V103PlaybackProtocol{APIOrigin: "https://fixture.invalid"},
				Signer:                NewV103Signer(),
				RequestTimeout:        2 * time.Second,
				PlaybackRequestBudget: 12,
				Clock:                 func() time.Time { return now },
			})
			if err != nil {
				t.Fatal(err)
			}
			defer client.Close()
			client.playbackIdentityProvider = playbackIdentityProviderFunc(func(_ time.Time, _ DeviceDescriptor, _ playbackIdentityExchange) (playbackIdentity, error) {
				providerCalls++
				return identity, nil
			})

			_, err = client.ResolvePlayback(context.Background(), "episode-no-identity-refresh", PlaybackOptions{})
			if err == nil {
				t.Fatal("unrelated failure unexpectedly produced a playback result")
			}
			if providerCalls != 1 {
				t.Fatalf("identity provider called %d times; unrelated failure must not rotate identity", providerCalls)
			}
			if len(playbackDeviceIDs) == 0 {
				t.Fatalf("no playback request observed; calls=%v", calls)
			}
			for _, deviceID := range playbackDeviceIDs {
				if deviceID != identity.DeviceID {
					t.Fatalf("playback identity changed during %q case: %v", testCase.name, playbackDeviceIDs)
				}
			}
			if calls[0] != "GET /activate" {
				t.Fatalf("unexpected first request: %v", calls)
			}
		})
	}
}

func TestV103PlaybackClientResolvesThroughCoreSignerAndTransport(t *testing.T) {
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	profile := v103TestRegisteredProfile(t)
	stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
	if err != nil {
		t.Fatal(err)
	}
	model, err := json.Marshal(map[string]any{
		"video_id":       "video-end-to-end",
		"media_type":     "video",
		"video_duration": 42,
		"video_list": []any{
			map[string]any{
				"main_url": "https://media.invalid/e2e.mp4",
				"video_meta": map[string]any{
					"definition": "720p", "quality": "normal", "codec_type": "h264",
					"vwidth": 720, "vheight": 1280, "bitrate": 900000,
				},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	responseBody, err := json.Marshal(map[string]any{
		"code": 0,
		"data": map[string]any{"video_model": string(model)},
	})
	if err != nil {
		t.Fatal(err)
	}
	calls := make([]string, 0, 2)
	roundTrip := m2TestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		calls = append(calls, request.Method+" "+request.URL.Path)
		status := http.StatusOK
		body := []byte(nil)
		switch request.URL.Path {
		case "/activate":
			if request.Method != http.MethodGet {
				t.Errorf("activation method = %s", request.Method)
			}
			status = http.StatusNoContent
		case v103PlaybackVideoTabPath:
			if request.Method != http.MethodGet || request.URL.Scheme != "https" {
				t.Errorf("VideoTab request target = %s %s", request.Method, request.URL)
			}
			if request.Body != nil {
				t.Errorf("VideoTab transmitted a body: %#v", request.Body)
			}
			for _, name := range []string{"Content-Type", "Content-Encoding", "x-ss-stub"} {
				if request.Header.Get(name) != "" {
					t.Errorf("bodyless VideoTab unexpectedly sent %s: %q", name, request.Header.Get(name))
				}
			}
			for _, name := range []string{"x-khronos", "x-gorgon", "x-helios", "x-medusa", "x-argus", "x-ladon"} {
				if request.Header.Get(name) == "" {
					t.Errorf("VideoTab missing V5 security header %s", name)
				}
			}
			// This fixture is scoped to the Single response; VideoTab is an
			// explicit unsupported-route response so the resolver may advance.
			status = http.StatusNotFound
		case v103PlaybackSinglePath:
			if request.Method != http.MethodPost || request.URL.Scheme != "https" {
				t.Errorf("playback request target = %s %s", request.Method, request.URL)
			}
			if request.URL.Query().Get("device_id") != profile.DeviceID {
				t.Errorf("playback device_id = %q", request.URL.Query().Get("device_id"))
			}
			for _, name := range []string{"x-khronos", "x-gorgon", "x-helios", "x-medusa", "x-argus", "x-ladon"} {
				if request.Header.Get(name) == "" {
					t.Errorf("Core did not attach %s", name)
				}
			}
			if request.Header.Get("Content-Encoding") != "gzip" || request.Header.Get("Content-Type") != "application/json; charset=utf-8" {
				t.Errorf("playback content headers = %v", request.Header)
			}
			compressed, readErr := io.ReadAll(request.Body)
			if readErr != nil {
				t.Fatal(readErr)
			}
			reader, gzipErr := gzip.NewReader(bytes.NewReader(compressed))
			if gzipErr != nil {
				t.Fatalf("Core sent a non-gzip body: %v", gzipErr)
			}
			plain, readErr := io.ReadAll(reader)
			_ = reader.Close()
			if readErr != nil {
				t.Fatal(readErr)
			}
			var payload map[string]json.RawMessage
			if err := json.Unmarshal(plain, &payload); err != nil {
				t.Fatalf("signed playback body is invalid: %v", err)
			}
			if string(payload["video_id"]) != `"episode-e2e"` {
				t.Fatalf("signed playback body = %s", plain)
			}
			body = responseBody
		default:
			t.Errorf("unexpected network request: %s %s", request.Method, request.URL)
			status = http.StatusNotFound
		}
		return &http.Response{
			StatusCode: status,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(bytes.NewReader(body)),
			Request:    request,
		}, nil
	})
	client, err := NewClient(Options{
		RoundTripper:     roundTrip,
		ProfileStore:     &playbackMemoryStore{profile: stored},
		Device:           testDevice(),
		DeviceProtocol:   &fixtureDeviceProtocol{origin: "https://device.invalid"},
		PlaybackProtocol: NewV103PlaybackProtocol(),
		Signer:           NewV103Signer(),
		RequestTimeout:   2 * time.Second,
		Clock:            func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	resolution, err := client.ResolvePlayback(context.Background(), "episode-e2e", PlaybackOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if resolution.Diagnostics.SelectedRoute != PlaybackRouteSingleV5 {
		t.Fatalf("selected route = %s", resolution.Diagnostics.SelectedRoute)
	}
	if resolution.Selection.Stream.URL != "https://media.invalid/e2e.mp4" ||
		resolution.Selection.Stream.Codec != "h264" ||
		resolution.Selection.Stream.Definition != "720p" {
		t.Fatalf("selected stream = %+v", resolution.Selection.Stream)
	}
	wantCalls := []string{
		http.MethodGet + " /activate",
		http.MethodGet + " " + v103PlaybackVideoTabPath,
		http.MethodGet + " " + v103PlaybackVideoTabPath,
		http.MethodPost + " " + v103PlaybackSinglePath,
	}
	if got, want := fmt.Sprint(calls), fmt.Sprint(wantCalls); got != want {
		t.Fatalf("Core request sequence = %s, want %s", got, want)
	}
	if resolution.Diagnostics.Requests != 4 {
		t.Fatalf("Core counted %d requests, want activation + two VideoTab hosts + playback = 4", resolution.Diagnostics.Requests)
	}
}

// TestV103PlaybackClientResolvesDynamicAfterVideoTabAndSingleUnavailable exercises
// the Dynamic route through the real V103 adapter, Mobile V5 signer, Core
// request budget/transport and per-stream DRM model.
func TestV103PlaybackClientResolvesDynamicAfterVideoTabAndSingleUnavailable(t *testing.T) {
	const episodeID = "episode-dynamic-e2e"
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	profile := v103TestRegisteredProfile(t)
	stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
	if err != nil {
		t.Fatal(err)
	}

	videoModel, err := json.Marshal(map[string]any{
		"video_id":       "video-dynamic-e2e",
		"media_type":     "video",
		"video_duration": 73,
		"video_list": []any{
			map[string]any{
				"main_url": "https://media.invalid/dynamic-720.mp4",
				"encrypt_info": map[string]any{
					"encrypt": true, "encryption_method": "cenc-aes-ctr",
					"kid": "dynamic-kid-720", "spade_a": "AQIDBA==",
				},
				"video_meta": map[string]any{
					"definition": "720p", "codec_type": "h264", "vwidth": 720, "vheight": 1280,
				},
			},
			map[string]any{
				"main_url": "https://media.invalid/dynamic-1080.mp4",
				"encrypt_info": map[string]any{
					"encrypt": true, "encryption_method": "cenc-aes-ctr",
					"kid": "dynamic-kid-1080", "spade_a": "BQYHCA==",
				},
				"video_meta": map[string]any{
					"definition": "1080p", "codec_type": "h264", "vwidth": 1080, "vheight": 1920,
				},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	row, err := json.Marshal(map[string]any{"video_model": string(videoModel)})
	if err != nil {
		t.Fatal(err)
	}
	dynamicResponse, err := json.Marshal(map[string]any{
		"code": 0,
		"data": map[string]any{
			"1": map[string]json.RawMessage{episodeID: row},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	calls := make([]string, 0, 5)
	roundTrip := m2TestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		calls = append(calls, request.Method+" "+request.URL.Host+request.URL.Path)
		status := http.StatusOK
		body := []byte(nil)
		switch request.URL.Path {
		case "/activate":
			if request.Method != http.MethodGet {
				t.Errorf("activation method = %s, want GET", request.Method)
			}
			status = http.StatusNoContent
		case v103PlaybackVideoTabPath:
			if request.Method != http.MethodGet {
				t.Errorf("VideoTab method = %s, want GET", request.Method)
			}
			status = http.StatusNotFound
		case v103PlaybackSinglePath:
			if request.Method != http.MethodPost {
				t.Errorf("Single method = %s, want POST", request.Method)
			}
			status = http.StatusNotFound
		case v103PlaybackDynamicPath:
			if request.Method != http.MethodPost || request.URL.Scheme != "https" ||
				request.URL.Host != "api5-normal-sinfonlinea.fqnovel.com" {
				t.Errorf("Dynamic request target = %s %s", request.Method, request.URL)
			}
			if request.URL.Query().Get("device_id") != profile.DeviceID ||
				request.URL.Query().Get("iid") != profile.InstallID ||
				request.URL.Query().Get("rom_version") != profile.Device.PlaybackROMVersion() {
				t.Errorf("Dynamic signed device query is incomplete: %s", request.URL.RawQuery)
			}
			for _, name := range []string{"x-khronos", "x-gorgon", "x-helios", "x-medusa", "x-argus", "x-ladon"} {
				if request.Header.Get(name) == "" {
					t.Errorf("Core did not attach Dynamic %s", name)
				}
			}
			if request.Header.Get("Content-Encoding") != "gzip" ||
				request.Header.Get("Content-Type") != "application/json; charset=utf-8" {
				t.Errorf("Dynamic content headers = %v", request.Header)
			}
			compressed, readErr := io.ReadAll(request.Body)
			if readErr != nil {
				t.Fatal(readErr)
			}
			reader, gzipErr := gzip.NewReader(bytes.NewReader(compressed))
			if gzipErr != nil {
				t.Fatalf("Dynamic request body is not gzip: %v", gzipErr)
			}
			plain, readErr := io.ReadAll(reader)
			_ = reader.Close()
			if readErr != nil {
				t.Fatal(readErr)
			}
			var payload map[string]json.RawMessage
			if err := json.Unmarshal(plain, &payload); err != nil {
				t.Fatalf("Dynamic signed body is invalid JSON: %v", err)
			}
			if _, exists := payload["video_id"]; exists {
				t.Errorf("Dynamic body must omit top-level video_id: %s", plain)
			}
			if _, exists := payload["content_type"]; exists {
				t.Errorf("Dynamic body must omit top-level content_type: %s", plain)
			}
			if string(payload["dr_scene"]) != `"player"` {
				t.Errorf("Dynamic dr_scene = %s", payload["dr_scene"])
			}
			var ids map[string][]string
			if err := json.Unmarshal(payload["mixed_video_id_map"], &ids); err != nil ||
				len(ids) != 1 || len(ids["1"]) != 1 || ids["1"][0] != episodeID {
				t.Errorf("Dynamic mixed_video_id_map = %s (err=%v)", payload["mixed_video_id_map"], err)
			}
			var biz map[string]json.RawMessage
			if err := json.Unmarshal(payload["biz_param"], &biz); err != nil {
				t.Errorf("Dynamic biz_param is invalid: %v", err)
			} else if string(biz["caller_scene"]) != `"player"` || string(biz["video_platform"]) != "1024" {
				t.Errorf("Dynamic biz_param = %s", payload["biz_param"])
			}
			body = dynamicResponse
		default:
			t.Errorf("unexpected request after route fallback: %s %s", request.Method, request.URL)
			status = http.StatusNotFound
		}
		return &http.Response{
			StatusCode: status,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(bytes.NewReader(body)),
			Request:    request,
		}, nil
	})

	client, err := NewClient(Options{
		RoundTripper:     roundTrip,
		ProfileStore:     &playbackMemoryStore{profile: stored},
		Device:           testDevice(),
		DeviceProtocol:   &fixtureDeviceProtocol{origin: "https://device.invalid"},
		PlaybackProtocol: NewV103PlaybackProtocol(),
		Signer:           NewV103Signer(),
		RequestTimeout:   2 * time.Second,
		Clock:            func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	resolution, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if resolution.Diagnostics.SelectedRoute != playbackRouteDynamicV5 {
		t.Fatalf("selected route = %q, want Dynamic", resolution.Diagnostics.SelectedRoute)
	}
	if resolution.Diagnostics.FallbackUsed || resolution.Diagnostics.Requests != 5 {
		t.Fatalf("Dynamic diagnostics = %+v", resolution.Diagnostics)
	}
	if len(resolution.Playback.Streams) != 2 || resolution.Playback.Streams[0].keyMaterial.Encoded() != "AQIDBA==" ||
		resolution.Playback.Streams[1].keyMaterial.Encoded() != "BQYHCA==" {
		t.Fatalf("Dynamic stream key contexts were not preserved independently: %+v", resolution.Playback)
	}
	if resolution.Selection.Stream.Definition != "1080p" ||
		resolution.Selection.Stream.keyMaterial.Encoded() != "BQYHCA==" {
		t.Fatalf("selected Dynamic representation lost its own DRM context: %+v", resolution.Selection.Stream)
	}
	if material, ok := resolution.Selection.KeyMaterial(); !ok || material.Encoded() != "BQYHCA==" {
		t.Fatal("selected protected Dynamic stream did not expose only its own wrapped key")
	}
	wantCalls := []string{
		"GET device.invalid/activate",
		"GET api5-normal-sinfonlineb.fqnovel.com" + v103PlaybackVideoTabPath,
		"GET api5-normal-sinfonlinea.fqnovel.com" + v103PlaybackVideoTabPath,
		"POST api5-normal-sinfonlinea.fqnovel.com" + v103PlaybackSinglePath,
		"POST api5-normal-sinfonlinea.fqnovel.com" + v103PlaybackDynamicPath,
	}
	if got := fmt.Sprint(calls); got != fmt.Sprint(wantCalls) {
		t.Fatalf("Core request sequence = %s, want %s", got, wantCalls)
	}
}

// TestV103DynamicPlaybackRefreshesMiniReelIdentityOnceOn110001 verifies the
// shared identity-refresh policy also wraps the Dynamic route and retries only
// that route with the new playback identity.
func TestV103DynamicPlaybackRefreshesMiniReelIdentityOnceOn110001(t *testing.T) {
	const episodeID = "episode-dynamic-identity-refresh"
	now := time.Date(2026, 12, 4, 15, 0, 0, 0, time.UTC)
	profile := v103TestRegisteredProfile(t)
	stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
	if err != nil {
		t.Fatal(err)
	}
	store := &playbackMemoryStore{profile: stored}

	videoModel, err := json.Marshal(map[string]any{
		"video_id":       "video-dynamic-identity-refresh",
		"media_type":     "video",
		"video_duration": 54,
		"video_list": []any{map[string]any{
			"main_url": "https://media.invalid/dynamic-identity-refresh.mp4",
			"video_meta": map[string]any{
				"definition": "720p", "quality": "normal", "codec_type": "h264",
				"vwidth": 720, "vheight": 1280, "bitrate": 800000,
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	row, err := json.Marshal(map[string]any{"video_model": string(videoModel)})
	if err != nil {
		t.Fatal(err)
	}
	dynamicResponse, err := json.Marshal(map[string]any{
		"code": 0,
		"data": map[string]any{
			"1": map[string]json.RawMessage{episodeID: row},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	identities := []playbackIdentity{
		{DeviceID: "623456789", InstallID: "623456780", CDID: "dynamic-first", OpenUDID: "dynamic-open-first", ClientUDID: "dynamic-client-first"},
		{DeviceID: "723456789", InstallID: "723456780", CDID: "dynamic-second", OpenUDID: "dynamic-open-second", ClientUDID: "dynamic-client-second"},
	}
	providerCalls := 0
	var dynamicDeviceIDs []string
	var calls []string
	roundTrip := m2TestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		calls = append(calls, request.Method+" "+request.URL.Host+request.URL.Path)
		status := http.StatusOK
		body := []byte(nil)
		switch request.URL.Path {
		case "/activate":
			if request.Method != http.MethodGet {
				t.Errorf("device activation method = %s, want GET", request.Method)
			}
			status = http.StatusNoContent
		case v103PlaybackVideoTabPath:
			if request.Method != http.MethodGet {
				t.Errorf("VideoTab method = %s, want GET", request.Method)
			}
			status = http.StatusNotFound
		case v103PlaybackSinglePath:
			if request.Method != http.MethodPost {
				t.Errorf("Single method = %s, want POST", request.Method)
			}
			status = http.StatusNotFound
		case v103PlaybackDynamicPath:
			if request.Method != http.MethodPost || request.URL.Scheme != "https" {
				t.Errorf("Dynamic request = %s %s", request.Method, request.URL)
			}
			deviceID := request.URL.Query().Get("device_id")
			dynamicDeviceIDs = append(dynamicDeviceIDs, deviceID)
			switch deviceID {
			case identities[0].DeviceID:
				body = []byte(`{"code":110001,"data":{}}`)
			case identities[1].DeviceID:
				body = dynamicResponse
			default:
				t.Errorf("Dynamic used unexpected device_id %q", deviceID)
				body = []byte(`{"code":110001,"data":{}}`)
			}
		default:
			t.Errorf("unexpected request: %s %s", request.Method, request.URL)
			status = http.StatusNotFound
		}
		return &http.Response{
			StatusCode: status,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(bytes.NewReader(body)),
			Request:    request,
		}, nil
	})

	client, err := NewClient(Options{
		RoundTripper:          roundTrip,
		ProfileStore:          store,
		Device:                testDevice(),
		DeviceProtocol:        &fixtureDeviceProtocol{origin: "https://device.invalid"},
		PlaybackProtocol:      NewV103PlaybackProtocol(),
		Signer:                NewV103Signer(),
		RequestTimeout:        2 * time.Second,
		PlaybackRequestBudget: 12,
		Clock:                 func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	client.playbackIdentityProvider = playbackIdentityProviderFunc(func(_ time.Time, _ DeviceDescriptor, _ playbackIdentityExchange) (playbackIdentity, error) {
		if providerCalls >= len(identities) {
			t.Fatalf("identity provider called more than once for a rejected generation")
		}
		value := identities[providerCalls]
		providerCalls++
		return value, nil
	})

	resolution, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if resolution.Diagnostics.SelectedRoute != playbackRouteDynamicV5 ||
		resolution.Selection.Stream.URL != "https://media.invalid/dynamic-identity-refresh.mp4" {
		t.Fatalf("resolution = route %q stream %+v", resolution.Diagnostics.SelectedRoute, resolution.Selection.Stream)
	}
	if providerCalls != 2 {
		t.Fatalf("identity provider calls = %d, want initial registration + one refresh", providerCalls)
	}
	if got, want := fmt.Sprint(dynamicDeviceIDs), fmt.Sprint([]string{identities[0].DeviceID, identities[1].DeviceID}); got != want {
		t.Fatalf("Dynamic identity sequence = %s, want %s", got, want)
	}
	if got, want := fmt.Sprint(calls), fmt.Sprint([]string{
		"GET device.invalid/activate",
		"GET api5-normal-sinfonlineb.fqnovel.com" + v103PlaybackVideoTabPath,
		"GET api5-normal-sinfonlinea.fqnovel.com" + v103PlaybackVideoTabPath,
		"POST api5-normal-sinfonlinea.fqnovel.com" + v103PlaybackSinglePath,
		"POST api5-normal-sinfonlinea.fqnovel.com" + v103PlaybackDynamicPath,
		"POST api5-normal-sinfonlinea.fqnovel.com" + v103PlaybackDynamicPath,
	}); got != want {
		t.Fatalf("request sequence = %s, want %s", got, want)
	}
	if resolution.Diagnostics.Requests != 6 {
		t.Fatalf("playback requests = %d, want 6 including the same-route retry", resolution.Diagnostics.Requests)
	}
	persisted, err := decodeDeviceProfile(store.profile, defaultMaxProfileBytes)
	if err != nil {
		t.Fatal(err)
	}
	if persisted.DeviceID != profile.DeviceID || persisted.InstallID != profile.InstallID ||
		persisted.CDID != profile.CDID || persisted.OpenUDID != profile.OpenUDID ||
		persisted.ClientUDID != profile.ClientUDID {
		t.Fatalf("catalog ProfileStore was mutated by Dynamic playback identity refresh: %+v", persisted)
	}
}

func TestV103DynamicRouteTerminalHTTPFailuresDoNotAdvance(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		failure PlaybackFailureKind
	}{
		{name: "401 authentication", status: http.StatusUnauthorized, failure: PlaybackFailureAuthentication},
		{name: "403 authentication", status: http.StatusForbidden, failure: PlaybackFailureAuthentication},
		{name: "429 rate limited", status: http.StatusTooManyRequests, failure: PlaybackFailureRateLimited},
		{name: "500 internal server error", status: http.StatusInternalServerError, failure: PlaybackFailureServer},
		{name: "502 bad gateway", status: http.StatusBadGateway, failure: PlaybackFailureServer},
		{name: "503 service unavailable", status: http.StatusServiceUnavailable, failure: PlaybackFailureServer},
		{name: "504 gateway timeout", status: http.StatusGatewayTimeout, failure: PlaybackFailureServer},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
			profile := v103TestRegisteredProfile(t)
			stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
			if err != nil {
				t.Fatal(err)
			}
			calls := make([]string, 0, 5)
			roundTrip := m2TestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
				calls = append(calls, request.Method+" "+request.URL.Host+request.URL.Path)
				status := test.status
				if request.URL.Path == "/activate" {
					status = http.StatusNoContent
				} else if request.URL.Path == v103PlaybackVideoTabPath || request.URL.Path == v103PlaybackSinglePath {
					status = http.StatusNotFound
				} else if request.URL.Path != v103PlaybackDynamicPath {
					t.Errorf("terminal Dynamic error unexpectedly reached %s", request.URL.Path)
					status = http.StatusNotFound
				}
				return &http.Response{
					StatusCode: status,
					Header:     make(http.Header),
					Body:       io.NopCloser(bytes.NewReader(nil)),
					Request:    request,
				}, nil
			})
			client, err := NewClient(Options{
				RoundTripper:     roundTrip,
				ProfileStore:     &playbackMemoryStore{profile: stored},
				Device:           testDevice(),
				DeviceProtocol:   &fixtureDeviceProtocol{origin: "https://device.invalid"},
				PlaybackProtocol: NewV103PlaybackProtocol(),
				Signer:           NewV103Signer(),
				RequestTimeout:   2 * time.Second,
				Clock:            func() time.Time { return now },
			})
			if err != nil {
				t.Fatal(err)
			}
			defer client.Close()

			resolution, err := client.ResolvePlayback(context.Background(), "episode-dynamic-terminal", PlaybackOptions{})
			if err == nil || ErrorCodeOf(err) != CodeHTTPStatus {
				t.Fatalf("terminal HTTP %d error = %v, want CodeHTTPStatus", test.status, err)
			}
			var dynamicFailure PlaybackFailureKind
			for _, attempt := range resolution.Diagnostics.Attempts {
				if attempt.Route == playbackRouteDynamicV5 && attempt.Stage == "response" {
					dynamicFailure = attempt.Failure
				}
			}
			if dynamicFailure != test.failure {
				t.Fatalf("Dynamic failure = %q, want %q; attempts=%+v", dynamicFailure, test.failure, resolution.Diagnostics.Attempts)
			}
			if len(calls) != 5 || !strings.HasSuffix(calls[len(calls)-1], v103PlaybackDynamicPath) {
				t.Fatalf("terminal Dynamic request sequence = %v", calls)
			}
		})
	}
}

func TestV103DynamicRouteUnavailableHTTPAdvancesToMulti(t *testing.T) {
	videoModel, err := json.Marshal(map[string]any{
		"video_id":       "video-after-dynamic-route-unavailable",
		"media_type":     "video",
		"video_duration": 60,
		"video_list": []any{map[string]any{
			"main_url": "https://media.invalid/multi-after-dynamic-unavailable.mp4",
			"video_meta": map[string]any{
				"definition": "720p", "codec_type": "h264", "vwidth": 720, "vheight": 1280,
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	multiResponse, err := json.Marshal(map[string]any{
		"code": 0, "data": map[string]any{"video_model": string(videoModel)},
	})
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		status int
	}{
		{name: "404 endpoint not found", status: http.StatusNotFound},
		{name: "405 method not allowed", status: http.StatusMethodNotAllowed},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			now := time.Date(2026, 12, 5, 1, 10, 0, 0, time.UTC)
			profile := v103TestRegisteredProfile(t)
			stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
			if err != nil {
				t.Fatal(err)
			}

			calls := make([]string, 0, 6)
			roundTrip := m2TestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
				calls = append(calls, request.Method+" "+request.URL.Host+request.URL.Path)
				status := http.StatusOK
				var body []byte
				switch request.URL.Path {
				case "/activate":
					status = http.StatusNoContent
				case v103PlaybackVideoTabPath, v103PlaybackSinglePath:
					status = http.StatusNotFound
				case v103PlaybackDynamicPath:
					status = test.status
				case v103PlaybackMultiPath:
					body = multiResponse
				default:
					t.Errorf("unexpected route after Dynamic endpoint failure: %s %s", request.Method, request.URL)
					status = http.StatusNotFound
				}
				return &http.Response{
					StatusCode: status, Header: make(http.Header),
					Body: io.NopCloser(bytes.NewReader(body)), Request: request,
				}, nil
			})

			client, err := NewClient(Options{
				RoundTripper: roundTrip, ProfileStore: &playbackMemoryStore{profile: stored},
				Device: testDevice(), DeviceProtocol: &fixtureDeviceProtocol{origin: "https://device.invalid"},
				PlaybackProtocol: NewV103PlaybackProtocol(), Signer: NewV103Signer(),
				RequestTimeout: 2 * time.Second, Clock: func() time.Time { return now },
			})
			if err != nil {
				t.Fatal(err)
			}
			defer client.Close()

			resolution, err := client.ResolvePlayback(context.Background(), "episode-dynamic-route-unavailable", PlaybackOptions{})
			if err != nil {
				t.Fatal(err)
			}
			if resolution.Diagnostics.SelectedRoute != PlaybackRouteMultiV5 ||
				resolution.Selection.Stream.URL != "https://media.invalid/multi-after-dynamic-unavailable.mp4" {
				t.Fatalf("Multi fallback after Dynamic HTTP %d = %+v", test.status, resolution)
			}
			if resolution.Diagnostics.Requests != 6 || resolution.Diagnostics.FallbackUsed {
				t.Fatalf("unexpected route diagnostics after Dynamic HTTP %d: %+v", test.status, resolution.Diagnostics)
			}

			var dynamicFailure PlaybackAttempt
			foundDynamicFailure := false
			for _, attempt := range resolution.Diagnostics.Attempts {
				if attempt.Route == playbackRouteDynamicV5 && attempt.Stage == "response" {
					dynamicFailure = attempt
					foundDynamicFailure = true
					break
				}
			}
			if !foundDynamicFailure || dynamicFailure.Failure != PlaybackFailureRouteUnavailable ||
				dynamicFailure.HTTPStatus != test.status {
				t.Fatalf("Dynamic HTTP %d was not classified as evidenced route unavailability: found=%t attempt=%+v",
					test.status, foundDynamicFailure, dynamicFailure)
			}

			wantCalls := []string{
				"GET device.invalid/activate",
				"GET api5-normal-sinfonlineb.fqnovel.com" + v103PlaybackVideoTabPath,
				"GET api5-normal-sinfonlinea.fqnovel.com" + v103PlaybackVideoTabPath,
				"POST api5-normal-sinfonlinea.fqnovel.com" + v103PlaybackSinglePath,
				"POST api5-normal-sinfonlinea.fqnovel.com" + v103PlaybackDynamicPath,
				"POST api5-normal-sinfonlinea.fqnovel.com" + v103PlaybackMultiPath,
			}
			if got := fmt.Sprint(calls); got != fmt.Sprint(wantCalls) {
				t.Fatalf("route request sequence = %s, want %s", got, wantCalls)
			}
		})
	}
}

// TestV103DynamicInvalidResponsesFallThroughToLegacyMulti ensures empty and
// malformed Dynamic responses remain recoverable without bypassing route order.
func TestV103DynamicInvalidResponsesFallThroughToLegacyMulti(t *testing.T) {
	model, err := json.Marshal(map[string]any{
		"video_id":       "video-multi-after-dynamic",
		"media_type":     "video",
		"video_duration": 48,
		"video_list": []any{map[string]any{
			"main_url": "https://media.invalid/multi-after-dynamic.mp4",
			"video_meta": map[string]any{
				"definition": "720p", "codec_type": "h264", "vwidth": 720, "vheight": 1280,
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	multiResponse, err := json.Marshal(map[string]any{
		"code": 0, "data": map[string]any{"video_model": string(model)},
	})
	if err != nil {
		t.Fatal(err)
	}

	nestedModel, err := json.Marshal(map[string]any{
		"video_id":      "video-malformed-dynamic",
		"dynamic_video": []any{},
	})
	if err != nil {
		t.Fatal(err)
	}
	nestedResponse, err := json.Marshal(map[string]any{
		"code": 0,
		"data": map[string]any{"video_model": string(nestedModel)},
	})
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name        string
		dynamicBody []byte
		wantFailure PlaybackFailureKind
	}{
		{name: "empty HTTP 200", dynamicBody: nil, wantFailure: PlaybackFailureEmptyResponse},
		{name: "malformed Dynamic group", dynamicBody: []byte(`{"code":0,"data":{"1":[]}}`), wantFailure: PlaybackFailureInvalidResponse},
		{name: "malformed nested Dynamic model", dynamicBody: nestedResponse, wantFailure: PlaybackFailureInvalidResponse},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
			profile := v103TestRegisteredProfile(t)
			stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
			if err != nil {
				t.Fatal(err)
			}
			calls := make([]string, 0, 6)
			roundTrip := m2TestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
				calls = append(calls, request.Method+" "+request.URL.Host+request.URL.Path)
				status := http.StatusOK
				var body []byte
				switch request.URL.Path {
				case "/activate":
					status = http.StatusNoContent
				case v103PlaybackVideoTabPath, v103PlaybackSinglePath:
					status = http.StatusNotFound
				case v103PlaybackDynamicPath:
					body = test.dynamicBody
				case v103PlaybackMultiPath:
					body = multiResponse
				default:
					t.Errorf("unexpected request after Dynamic fallback: %s %s", request.Method, request.URL)
					status = http.StatusNotFound
				}
				return &http.Response{
					StatusCode: status, Header: make(http.Header),
					Body: io.NopCloser(bytes.NewReader(body)), Request: request,
				}, nil
			})
			client, err := NewClient(Options{
				RoundTripper: roundTrip, ProfileStore: &playbackMemoryStore{profile: stored},
				Device: testDevice(), DeviceProtocol: &fixtureDeviceProtocol{origin: "https://device.invalid"},
				PlaybackProtocol: NewV103PlaybackProtocol(), Signer: NewV103Signer(),
				RequestTimeout: 2 * time.Second, Clock: func() time.Time { return now },
			})
			if err != nil {
				t.Fatal(err)
			}
			defer client.Close()

			resolution, err := client.ResolvePlayback(context.Background(), "episode-multi-after-dynamic", PlaybackOptions{})
			if err != nil {
				t.Fatal(err)
			}
			if resolution.Diagnostics.SelectedRoute != PlaybackRouteMultiV5 ||
				resolution.Selection.Stream.URL != "https://media.invalid/multi-after-dynamic.mp4" {
				t.Fatalf("Multi fallback resolution = %+v", resolution)
			}
			if resolution.Diagnostics.Requests != 6 || resolution.Diagnostics.FallbackUsed {
				t.Fatalf("unexpected route diagnostics = %+v", resolution.Diagnostics)
			}
			foundDynamicFailure := false
			for _, attempt := range resolution.Diagnostics.Attempts {
				if attempt.Route == playbackRouteDynamicV5 && attempt.Failure == test.wantFailure {
					foundDynamicFailure = true
				}
			}
			if !foundDynamicFailure {
				t.Fatalf("Dynamic failure %q was not recorded: %+v", test.wantFailure, resolution.Diagnostics.Attempts)
			}
			wantCalls := []string{
				"GET device.invalid/activate",
				"GET api5-normal-sinfonlineb.fqnovel.com" + v103PlaybackVideoTabPath,
				"GET api5-normal-sinfonlinea.fqnovel.com" + v103PlaybackVideoTabPath,
				"POST api5-normal-sinfonlinea.fqnovel.com" + v103PlaybackSinglePath,
				"POST api5-normal-sinfonlinea.fqnovel.com" + v103PlaybackDynamicPath,
				"POST api5-normal-sinfonlinea.fqnovel.com" + v103PlaybackMultiPath,
			}
			if got := fmt.Sprint(calls); got != fmt.Sprint(wantCalls) {
				t.Fatalf("route request sequence = %s, want %s", got, wantCalls)
			}
		})
	}
}

func TestV103DynamicRouteRespectsSharedPlaybackRequestBudget(t *testing.T) {
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	profile := v103TestRegisteredProfile(t)
	stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
	if err != nil {
		t.Fatal(err)
	}
	calls := make([]string, 0, 4)
	roundTrip := m2TestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		calls = append(calls, request.Method+" "+request.URL.Host+request.URL.Path)
		status := http.StatusNotFound
		if request.URL.Path == "/activate" {
			status = http.StatusNoContent
		}
		return &http.Response{
			StatusCode: status, Header: make(http.Header),
			Body: io.NopCloser(bytes.NewReader(nil)), Request: request,
		}, nil
	})
	client, err := NewClient(Options{
		RoundTripper: roundTrip, ProfileStore: &playbackMemoryStore{profile: stored},
		Device: testDevice(), DeviceProtocol: &fixtureDeviceProtocol{origin: "https://device.invalid"},
		PlaybackProtocol: NewV103PlaybackProtocol(), Signer: NewV103Signer(),
		PlaybackRequestBudget: 4, RequestTimeout: 2 * time.Second,
		Clock: func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	resolution, err := client.ResolvePlayback(context.Background(), "episode-budget-dynamic", PlaybackOptions{})
	if err == nil || ErrorCodeOf(err) != CodeRequestBudgetExceeded {
		t.Fatalf("Dynamic request beyond shared budget = %v, want CodeRequestBudgetExceeded", err)
	}
	foundBudgetFailure := false
	for _, attempt := range resolution.Diagnostics.Attempts {
		if attempt.Route == playbackRouteDynamicV5 && attempt.Failure == PlaybackFailureRequestBudget {
			foundBudgetFailure = true
		}
	}
	if !foundBudgetFailure {
		t.Fatalf("Dynamic budget failure missing from diagnostics: %+v", resolution.Diagnostics.Attempts)
	}
	if resolution.Diagnostics.Requests != 4 || len(calls) != 4 ||
		strings.HasSuffix(calls[len(calls)-1], v103PlaybackDynamicPath) {
		t.Fatalf("shared request budget was not enforced before Dynamic transport: requests=%d calls=%v", resolution.Diagnostics.Requests, calls)
	}
}

func TestV103DynamicOversizedResponseIsTerminal(t *testing.T) {
	now := time.Date(2026, 12, 5, 13, 0, 0, 0, time.UTC)
	profile := v103TestRegisteredProfile(t)
	stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
	if err != nil {
		t.Fatal(err)
	}

	calls := make([]string, 0, 5)
	roundTrip := m2TestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		calls = append(calls, request.Method+" "+request.URL.Host+request.URL.Path)
		status := http.StatusOK
		var body []byte
		switch request.URL.Path {
		case "/activate":
			status = http.StatusNoContent
		case v103PlaybackVideoTabPath, v103PlaybackSinglePath:
			status = http.StatusNotFound
		case v103PlaybackDynamicPath:
			body = bytes.Repeat([]byte("x"), 65)
		default:
			t.Errorf("oversized Dynamic response advanced to %s %s", request.Method, request.URL)
			status = http.StatusNotFound
		}
		return &http.Response{
			StatusCode: status,
			Header:     make(http.Header),
			Body:       io.NopCloser(bytes.NewReader(body)),
			Request:    request,
		}, nil
	})

	client, err := NewClient(Options{
		RoundTripper:         roundTrip,
		ProfileStore:         &playbackMemoryStore{profile: stored},
		Device:               testDevice(),
		DeviceProtocol:       &fixtureDeviceProtocol{origin: "https://device.invalid"},
		PlaybackProtocol:     NewV103PlaybackProtocol(),
		Signer:               NewV103Signer(),
		MaxResponseBodyBytes: 64,
		RequestTimeout:       2 * time.Second,
		Clock:                func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	resolution, err := client.ResolvePlayback(context.Background(), "episode-dynamic-response-limit", PlaybackOptions{})
	if err == nil || ErrorCodeOf(err) != CodeResponseTooLarge {
		t.Fatalf("oversized Dynamic response error = %v (%q), want CodeResponseTooLarge", err, ErrorCodeOf(err))
	}

	var found bool
	for _, attempt := range resolution.Diagnostics.Attempts {
		if attempt.Route == playbackRouteDynamicV5 && attempt.Stage == "response_body" {
			found = true
			if attempt.Failure != PlaybackFailureResponseTooLarge {
				t.Fatalf("oversized Dynamic response diagnostic = %q, want %q", attempt.Failure, PlaybackFailureResponseTooLarge)
			}
		}
	}
	if !found {
		t.Fatalf("oversized Dynamic response missing from diagnostics: %+v", resolution.Diagnostics.Attempts)
	}
	if len(calls) != 5 || !strings.HasSuffix(calls[len(calls)-1], v103PlaybackDynamicPath) {
		t.Fatalf("oversized Dynamic response was not terminal: calls=%v attempts=%+v", calls, resolution.Diagnostics.Attempts)
	}
}

func TestV103DynamicTransportErrorIsTerminal(t *testing.T) {
	now := time.Date(2026, 12, 5, 13, 30, 0, 0, time.UTC)
	profile := v103TestRegisteredProfile(t)
	stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
	if err != nil {
		t.Fatal(err)
	}

	calls := make([]string, 0, 5)
	roundTrip := m2TestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		calls = append(calls, request.Method+" "+request.URL.Host+request.URL.Path)
		if request.URL.Path == v103PlaybackDynamicPath {
			return nil, fmt.Errorf("synthetic Dynamic transport disconnect")
		}
		status := http.StatusNotFound
		if request.URL.Path == "/activate" {
			status = http.StatusNoContent
		}
		return &http.Response{
			StatusCode: status,
			Header:     make(http.Header),
			Body:       io.NopCloser(bytes.NewReader(nil)),
			Request:    request,
		}, nil
	})

	client, err := NewClient(Options{
		RoundTripper:     roundTrip,
		ProfileStore:     &playbackMemoryStore{profile: stored},
		Device:           testDevice(),
		DeviceProtocol:   &fixtureDeviceProtocol{origin: "https://device.invalid"},
		PlaybackProtocol: NewV103PlaybackProtocol(),
		Signer:           NewV103Signer(),
		RequestTimeout:   2 * time.Second,
		Clock:            func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	resolution, err := client.ResolvePlayback(context.Background(), "episode-dynamic-transport-error", PlaybackOptions{})
	if err == nil || ErrorCodeOf(err) != CodeTransport {
		t.Fatalf("Dynamic transport error = %v (%q), want CodeTransport", err, ErrorCodeOf(err))
	}
	found := false
	for _, attempt := range resolution.Diagnostics.Attempts {
		if attempt.Route == playbackRouteDynamicV5 && attempt.Stage == "request" {
			found = true
			if attempt.Failure != PlaybackFailureTransport {
				t.Fatalf("Dynamic transport diagnostic = %q, want %q", attempt.Failure, PlaybackFailureTransport)
			}
		}
	}
	if !found {
		t.Fatalf("Dynamic transport failure missing from diagnostics: %+v", resolution.Diagnostics.Attempts)
	}
	if len(calls) != 5 || !strings.HasSuffix(calls[len(calls)-1], v103PlaybackDynamicPath) {
		t.Fatalf("Dynamic transport failure was not terminal: calls=%v attempts=%+v", calls, resolution.Diagnostics.Attempts)
	}
}

func TestV103DynamicRouteCancellationAndTimeoutAreTerminal(t *testing.T) {
	tests := []struct {
		name       string
		timeout    time.Duration
		cancelCall bool
		wantCode   ErrorCode
		wantKind   PlaybackFailureKind
	}{
		{name: "caller cancellation", timeout: 2 * time.Second, cancelCall: true, wantCode: CodeCanceled, wantKind: PlaybackFailureCanceled},
		{name: "request timeout", timeout: 40 * time.Millisecond, wantCode: CodeTimeout, wantKind: PlaybackFailureTimeout},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
			profile := v103TestRegisteredProfile(t)
			stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			calls := make([]string, 0, 5)
			roundTrip := m2TestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
				calls = append(calls, request.Method+" "+request.URL.Host+request.URL.Path)
				switch request.URL.Path {
				case "/activate":
					return &http.Response{
						StatusCode: http.StatusNoContent, Header: make(http.Header),
						Body: http.NoBody, Request: request,
					}, nil
				case v103PlaybackVideoTabPath, v103PlaybackSinglePath:
					return &http.Response{
						StatusCode: http.StatusNotFound, Header: make(http.Header),
						Body: http.NoBody, Request: request,
					}, nil
				case v103PlaybackDynamicPath:
					if test.cancelCall {
						cancel()
						return nil, context.Canceled
					}
					<-request.Context().Done()
					return nil, request.Context().Err()
				default:
					t.Errorf("canceled Dynamic request advanced to %s %s", request.Method, request.URL)
					return nil, fmt.Errorf("unexpected route after Dynamic cancellation")
				}
			})

			client, err := NewClient(Options{
				RoundTripper: roundTrip, ProfileStore: &playbackMemoryStore{profile: stored},
				Device: testDevice(), DeviceProtocol: &fixtureDeviceProtocol{origin: "https://device.invalid"},
				PlaybackProtocol: NewV103PlaybackProtocol(), Signer: NewV103Signer(),
				RequestTimeout: test.timeout, Clock: func() time.Time { return now },
			})
			if err != nil {
				t.Fatal(err)
			}
			defer client.Close()

			resolution, err := client.ResolvePlayback(ctx, "episode-dynamic-cancel-timeout", PlaybackOptions{})
			if err == nil || ErrorCodeOf(err) != test.wantCode {
				t.Fatalf("Dynamic %s error = %v (%q), want %q", test.name, err, ErrorCodeOf(err), test.wantCode)
			}
			var gotKind PlaybackFailureKind
			for _, attempt := range resolution.Diagnostics.Attempts {
				if attempt.Route == playbackRouteDynamicV5 && attempt.Stage == "request" {
					gotKind = attempt.Failure
				}
			}
			if gotKind != test.wantKind {
				t.Fatalf("Dynamic %s diagnostic = %q, want %q; attempts=%+v",
					test.name, gotKind, test.wantKind, resolution.Diagnostics.Attempts)
			}
			if len(calls) != 5 || !strings.HasSuffix(calls[len(calls)-1], v103PlaybackDynamicPath) {
				t.Fatalf("Dynamic %s did not terminate after its own request: %v", test.name, calls)
			}
		})
	}
}

// TestV103PlaybackAdapterDoesNotInferDRMFromLegacyMetadata covers clear
// video_tab rows that carry gear_des_key/check_info without explicit DRM fields.
func TestV103PlaybackAdapterDoesNotInferDRMFromLegacyMetadata(t *testing.T) {
	video := map[string]any{
		"video_id":       "clear-video-tab-episode31",
		"media_type":     "video",
		"video_duration": 64.12,
		"video_list": []any{map[string]any{
			"main_url":     "https://media.invalid/clear-episode31.mp4",
			"gear_des_key": "legacy-metadata-not-a-content-key",
			"check_info":   map[string]any{"check_info": "segment metadata"},
			"video_meta": map[string]any{
				"definition": "720p", "codec_type": "bytevc1",
				"vwidth": 1280, "vheight": 720, "bitrate": 1800000,
			},
		}},
	}
	videoJSON, err := json.Marshal(video)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(map[string]any{
		"code": 0, "data": map[string]any{"video_model": string(videoJSON)},
	})
	if err != nil {
		t.Fatal(err)
	}
	candidate, err := NewV103PlaybackProtocol().ParsePlaybackResponse(
		PlaybackRouteVideoTab, http.StatusOK, raw, "episode31",
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(candidate.Streams) != 1 {
		t.Fatalf("streams = %+v", candidate.Streams)
	}
	stream := candidate.Streams[0]
	if stream.Protected || !stream.KeyMaterial.IsZero() {
		t.Fatalf("clear stream was incorrectly marked protected: %+v", stream)
	}
	if stream.URL != "https://media.invalid/clear-episode31.mp4" || stream.Codec != "bytevc1" {
		t.Fatalf("clear stream was not preserved: %+v", stream)
	}
	playback, err := buildPlayback(candidate, "episode31", time.Unix(1, 0))
	if err != nil {
		t.Fatalf("clear playback failed validation: %v", err)
	}
	if playback.ContainsProtectedStreams() {
		t.Fatalf("clear playback contains protected streams: %+v", playback)
	}
}

func TestNewPlaybackKeyMaterialAcceptsUnpaddedStandardBase64(t *testing.T) {
	const wrapped = "nLwSxG6JI85zhT//c7AK4HauO+lzrg7TdZwO0XWrP+J0pDypqQ"
	material, err := NewPlaybackKeyMaterial(wrapped)
	if err != nil {
		t.Fatalf("unpadded key material rejected: %v", err)
	}
	if material.IsZero() || material.Encoded() != wrapped {
		t.Fatalf("key material was not preserved")
	}
	if _, err := NewPlaybackKeyMaterial(wrapped + "="); err == nil {
		t.Fatal("malformed padded key material unexpectedly accepted")
	}
}

func TestV103PlaybackAdapterParsesDirectStringCollectionsAndFlexibleMetadata(t *testing.T) {
	meta := map[string]any{
		"definition": 720, "quality": "720P", "codec_type": "h264",
		"width": "1280", "height": 720, "bitrate": "1800000", "size": "12345",
	}
	metaJSON, err := json.Marshal(meta)
	if err != nil {
		t.Fatal(err)
	}
	videoListJSON, err := json.Marshal([]any{map[string]any{
		"main_url": []any{
			"https://media.invalid/flexible-main.mp4",
			map[string]any{"url": "https://media.invalid/flexible-backup.mp4"},
		},
		"video_meta": string(metaJSON),
	}})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(map[string]any{
		"code": 0,
		"data": map[string]any{
			"video_id": 987654, "media_type": "video", "video_duration": 33.4,
			"video_list": string(videoListJSON),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	candidate, err := NewV103PlaybackProtocol().ParsePlaybackResponse(
		PlaybackRouteVideoTab, http.StatusOK, raw, "episode-flexible",
	)
	if err != nil {
		t.Fatal(err)
	}
	if candidate.VideoID != "987654" || candidate.DurationSeconds != 33 || len(candidate.Streams) != 1 {
		t.Fatalf("candidate = %+v", candidate)
	}
	stream := candidate.Streams[0]
	if stream.URL != "https://media.invalid/flexible-main.mp4" ||
		stream.BackupURL != "https://media.invalid/flexible-backup.mp4" ||
		stream.Definition != "720" || stream.Quality != "720P" ||
		stream.Codec != "h264" || stream.Width != 1280 || stream.Height != 720 ||
		stream.Bitrate != 1800000 || stream.Size != 12345 || stream.Protected {
		t.Fatalf("flexible stream = %+v", stream)
	}
}

func TestV103PlaybackAdapterParsesEncodedDynamicCollectionsAndAudioURLWrappers(t *testing.T) {
	metaJSON, err := json.Marshal(map[string]any{
		"definition": "1080p", "codec_type": "h264", "vwidth": "1920", "vheight": "1080",
	})
	if err != nil {
		t.Fatal(err)
	}
	videoListJSON, err := json.Marshal([]any{map[string]any{
		"main_url":   map[string]any{"url_list": []string{"https://media.invalid/encoded-dash.mpd"}},
		"video_meta": string(metaJSON),
	}})
	if err != nil {
		t.Fatal(err)
	}
	audioListJSON, err := json.Marshal([]any{map[string]any{
		"main_url": map[string]any{"url": "https://media.invalid/encoded-audio.m4a"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	dynamicJSON, err := json.Marshal(map[string]any{
		"dynamic_video_list": string(videoListJSON), "dynamic_audio_list": string(audioListJSON),
	})
	if err != nil {
		t.Fatal(err)
	}
	videoJSON, err := json.Marshal(map[string]any{
		"video_id": "encoded-dynamic", "video_duration": 12,
		"video_list": "[]", "dynamic_video": string(dynamicJSON),
	})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(map[string]any{
		"code": 0, "data": map[string]any{"video_model": string(videoJSON)},
	})
	if err != nil {
		t.Fatal(err)
	}
	candidate, err := NewV103PlaybackProtocol().ParsePlaybackResponse(
		PlaybackRouteSingleV5, http.StatusOK, raw, "episode-dynamic-encoded",
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(candidate.Streams) != 1 || candidate.Streams[0].URL != "https://media.invalid/encoded-dash.mpd" ||
		!candidate.Streams[0].DASH || candidate.AudioURL != "https://media.invalid/encoded-audio.m4a" {
		t.Fatalf("encoded dynamic playback = %+v", candidate)
	}
}
