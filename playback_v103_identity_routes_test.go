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
	"strings"
	"testing"
	"time"
)

func v103IdentityRouteSuccessResponse(t *testing.T, episodeID string) []byte {
	t.Helper()
	model, err := json.Marshal(map[string]any{
		"video_id":       "video-" + episodeID,
		"media_type":     "video",
		"video_duration": 45,
		"video_list": []any{
			map[string]any{
				"main_url": "https://media.invalid/" + episodeID + ".mp4",
				"video_meta": map[string]any{
					"definition": "720p",
					"quality":    "normal",
					"codec_type": "h264",
					"vwidth":     720,
					"vheight":    1280,
					"bitrate":    800000,
				},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	response, err := json.Marshal(map[string]any{
		"code": 0,
		"data": map[string]any{"video_model": string(model)},
	})
	if err != nil {
		t.Fatal(err)
	}
	return response
}

func v103ReadPlaybackPayload(t *testing.T, request *http.Request) map[string]json.RawMessage {
	t.Helper()
	if request.Body == nil {
		t.Fatal("playback POST request has no body")
	}
	compressed, err := io.ReadAll(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	reader, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		t.Fatalf("playback request body is not gzip: %v", err)
	}
	plain, err := io.ReadAll(reader)
	_ = reader.Close()
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]json.RawMessage
	if err := json.Unmarshal(plain, &payload); err != nil {
		t.Fatalf("playback request body is not JSON: %v", err)
	}
	return payload
}

func TestV103MultiRoutesRefreshMiniReelIdentityOnce(t *testing.T) {
	const episodeID = "episode-multi-identity-refresh"
	triggerResponses := []struct {
		name string
		body []byte
	}{
		{name: "110001", body: []byte(`{"code":110001,"data":{}}`)},
		{name: "empty-200", body: nil},
	}
	routes := []struct {
		name  string
		route PlaybackRoute
	}{
		{name: "multi-v5", route: PlaybackRouteMultiV5},
		{name: "no-scene-multi-v5", route: playbackRouteNoSceneMultiV5},
	}

	for _, routeCase := range routes {
		for _, trigger := range triggerResponses {
			t.Run(routeCase.name+"/"+trigger.name, func(t *testing.T) {
				profile := v103TestRegisteredProfile(t)
				stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
				if err != nil {
					t.Fatal(err)
				}
				store := &playbackMemoryStore{profile: cloneProfile(stored)}
				now := time.Date(2026, 12, 4, 17, 0, 0, 0, time.UTC)
				identities := []playbackIdentity{
					{
						DeviceID: "623456789", InstallID: "623456780",
						CDID: "multi-first-cdid", OpenUDID: "multi-first-open",
						ClientUDID: "multi-first-client",
					},
					{
						DeviceID: "723456789", InstallID: "723456780",
						CDID: "multi-second-cdid", OpenUDID: "multi-second-open",
						ClientUDID: "multi-second-client",
					},
				}
				providerCalls := 0
				var calls []string
				var standardMultiIDs []string
				var noSceneMultiIDs []string
				var standardMultiCount int

				successBody := v103IdentityRouteSuccessResponse(t, episodeID)
				roundTrip := m2TestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
					calls = append(calls, request.Method+" "+request.URL.Path)
					status := http.StatusNoContent
					var responseBody []byte

					switch request.URL.Path {
					case "/activate":
						if request.Method != http.MethodGet {
							t.Errorf("device activation method = %s, want GET", request.Method)
						}
					case v103PlaybackVideoTabPath, v103PlaybackSinglePath, v103PlaybackDynamicPath:
						status = http.StatusNotFound
						responseBody = []byte("route unavailable")
					case v103PlaybackMultiPath:
						if request.Method != http.MethodPost {
							t.Errorf("Multi request method = %s, want POST", request.Method)
						}
						status = http.StatusOK
						payload := v103ReadPlaybackPayload(t, request)
						_, isStandardMulti := payload["dr_scene"]
						deviceID := request.URL.Query().Get("device_id")
						if isStandardMulti {
							standardMultiIDs = append(standardMultiIDs, deviceID)
							standardMultiCount++
							if routeCase.route == PlaybackRouteMultiV5 {
								if standardMultiCount == 1 {
									responseBody = trigger.body
								} else {
									responseBody = successBody
								}
							} else {
								// The normal Multi body is deliberately rejected as malformed;
								// only the distinct no-scene body is eligible for its route.
								responseBody = []byte("not-json")
							}
						} else {
							noSceneMultiIDs = append(noSceneMultiIDs, deviceID)
							if routeCase.route != playbackRouteNoSceneMultiV5 {
								t.Errorf("unexpected no-scene Multi body on route %q", routeCase.route)
							}
							if len(noSceneMultiIDs) == 1 {
								responseBody = trigger.body
							} else {
								responseBody = successBody
							}
						}
					default:
						t.Errorf("unexpected request: %s %s", request.Method, request.URL)
						status = http.StatusNotFound
						responseBody = []byte("unexpected request")
					}

					return &http.Response{
						StatusCode: status,
						Header:     http.Header{"Content-Type": []string{"application/json"}},
						Body:       io.NopCloser(bytes.NewReader(responseBody)),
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
						t.Fatalf("identity provider called %d times; route refresh must remain operation-bounded", providerCalls+1)
					}
					value := identities[providerCalls]
					providerCalls++
					return value, nil
				})

				resolution, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
				if err != nil {
					t.Fatalf("ResolvePlayback failed: %v; requests=%v", err, calls)
				}
				if resolution.Diagnostics.SelectedRoute != routeCase.route {
					t.Fatalf("selected route = %q, want %q", resolution.Diagnostics.SelectedRoute, routeCase.route)
				}
				if resolution.Selection.Stream.URL != "https://media.invalid/"+episodeID+".mp4" {
					t.Fatalf("selected stream URL = %q", resolution.Selection.Stream.URL)
				}
				if providerCalls != 2 {
					t.Fatalf("identity provider calls = %d, want initial identity + exactly one refresh", providerCalls)
				}
				usedIDs := standardMultiIDs
				if routeCase.route == playbackRouteNoSceneMultiV5 {
					usedIDs = noSceneMultiIDs
					if standardMultiCount != 1 {
						t.Fatalf("normal Multi requests = %d, want one failed parse before no-scene route", standardMultiCount)
					}
				}
				if got, want := fmt.Sprint(usedIDs), fmt.Sprint([]string{identities[0].DeviceID, identities[1].DeviceID}); got != want {
					t.Fatalf("route identity sequence = %s, want %s", got, want)
				}
				expectedCalls := []string{
					"GET /activate",
					"GET " + v103PlaybackVideoTabPath,
					"POST " + v103PlaybackSinglePath,
					"POST " + v103PlaybackDynamicPath,
					"POST " + v103PlaybackMultiPath,
					"POST " + v103PlaybackMultiPath,
				}
				if routeCase.route == playbackRouteNoSceneMultiV5 {
					expectedCalls = append(expectedCalls, "POST "+v103PlaybackMultiPath)
				}
				if got := fmt.Sprint(calls); got != fmt.Sprint(expectedCalls) {
					t.Fatalf("request sequence = %s, want %s", got, expectedCalls)
				}
				if resolution.Diagnostics.Requests != len(expectedCalls) {
					t.Fatalf("diagnostic request count = %d, want %d", resolution.Diagnostics.Requests, len(expectedCalls))
				}
				if resolution.Diagnostics.RequestBudget != 12 {
					t.Fatalf("diagnostic request budget = %d, want 12", resolution.Diagnostics.RequestBudget)
				}
				if !bytes.Equal(store.profile.Data, stored.Data) {
					t.Fatal("playback identity refresh mutated the catalog ProfileStore bytes")
				}
				refreshCount := 0
				for _, attempt := range resolution.Diagnostics.Attempts {
					if attempt.Stage == "identity_refresh" && attempt.Failure == PlaybackFailureNone {
						refreshCount++
					}
				}
				if refreshCount != 1 {
					t.Fatalf("successful identity refresh diagnostics = %d, want one; attempts=%+v", refreshCount, resolution.Diagnostics.Attempts)
				}
			})
		}
	}
}


func TestV103DynamicProtectedStreamsKeepDistinctKeyMaterialAfterIdentityRefresh(t *testing.T) {
	const episodeID = "episode-dynamic-protected-identity-refresh"
	now := time.Date(2026, 12, 4, 18, 0, 0, 0, time.UTC)
	profile := v103TestRegisteredProfile(t)
	stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
	if err != nil {
		t.Fatal(err)
	}
	store := &playbackMemoryStore{profile: cloneProfile(stored)}

	wrappedKeys := map[string]string{
		"1080p": base64.StdEncoding.EncodeToString([]byte("opaque-spade-envelope-1080p")),
		"720p":  base64.StdEncoding.EncodeToString([]byte("opaque-spade-envelope-720p")),
	}
	dynamicModel, err := json.Marshal(map[string]any{
		"video_id":       "video-" + episodeID,
		"media_type":     "video",
		"video_duration": 58,
		"dynamic_video": map[string]any{
			"dynamic_video_list": []any{
				map[string]any{
					"main_url": "https://media.invalid/dynamic-1080p.mpd",
					"video_meta": map[string]any{
						"definition": "1080p",
						"quality":    "high",
						"codec_type": "h264",
						"vwidth":     1080,
						"vheight":    1920,
						"bitrate":    2_000_000,
					},
					"encryption_method": "spade",
					"spade_a":           wrappedKeys["1080p"],
				},
				map[string]any{
					"main_url": "https://media.invalid/dynamic-720p.mpd",
					"video_meta": map[string]any{
						"definition": "720p",
						"quality":    "normal",
						"codec_type": "h264",
						"vwidth":     720,
						"vheight":    1280,
						"bitrate":    900_000,
					},
					"encryption_method": "spade",
					"spade_a":           wrappedKeys["720p"],
				},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	successBody, err := json.Marshal(map[string]any{
		"code": 0,
		"data": map[string]any{"video_model": string(dynamicModel)},
	})
	if err != nil {
		t.Fatal(err)
	}

	identities := []playbackIdentity{
		{
			DeviceID: "823456789", InstallID: "823456780",
			CDID: "dynamic-protected-first-cdid", OpenUDID: "dynamic-protected-first-open",
			ClientUDID: "dynamic-protected-first-client",
		},
		{
			DeviceID: "923456789", InstallID: "923456780",
			CDID: "dynamic-protected-second-cdid", OpenUDID: "dynamic-protected-second-open",
			ClientUDID: "dynamic-protected-second-client",
		},
	}
	providerCalls := 0
	var dynamicDeviceIDs []string
	var calls []string
	roundTrip := m2TestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		calls = append(calls, request.Method+" "+request.URL.Path)
		status := http.StatusNoContent
		var responseBody []byte
		switch request.URL.Path {
		case "/activate":
			if request.Method != http.MethodGet {
				t.Errorf("device activation method = %s, want GET", request.Method)
			}
		case v103PlaybackVideoTabPath, v103PlaybackSinglePath:
			status = http.StatusNotFound
			responseBody = []byte("route unavailable")
		case v103PlaybackDynamicPath:
			if request.Method != http.MethodPost {
				t.Errorf("Dynamic request method = %s, want POST", request.Method)
			}
			status = http.StatusOK
			deviceID := request.URL.Query().Get("device_id")
			dynamicDeviceIDs = append(dynamicDeviceIDs, deviceID)
			switch deviceID {
			case identities[0].DeviceID:
				responseBody = []byte(`{"code":110001,"data":{}}`)
			case identities[1].DeviceID:
				responseBody = successBody
			default:
				t.Errorf("Dynamic route used unexpected device_id %q", deviceID)
				responseBody = []byte(`{"code":110001,"data":{}}`)
			}
		default:
			t.Errorf("unexpected request: %s %s", request.Method, request.URL)
			status = http.StatusNotFound
			responseBody = []byte("unexpected request")
		}
		return &http.Response{
			StatusCode: status,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(bytes.NewReader(responseBody)),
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
			t.Fatalf("identity provider called %d times; Dynamic refresh must remain operation-bounded", providerCalls+1)
		}
		identity := identities[providerCalls]
		providerCalls++
		return identity, nil
	})

	resolution, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
	if err != nil {
		t.Fatalf("ResolvePlayback failed: %v; requests=%v", err, calls)
	}
	if resolution.Diagnostics.SelectedRoute != playbackRouteDynamicV5 {
		t.Fatalf("selected route = %q, want Dynamic", resolution.Diagnostics.SelectedRoute)
	}
	if providerCalls != 2 {
		t.Fatalf("identity provider calls = %d, want initial registration + one refresh", providerCalls)
	}
	if got, want := fmt.Sprint(dynamicDeviceIDs), fmt.Sprint([]string{
		identities[0].DeviceID, identities[1].DeviceID,
	}); got != want {
		t.Fatalf("Dynamic identity sequence = %s, want %s", got, want)
	}
	wantCalls := []string{
		"GET /activate",
		"GET " + v103PlaybackVideoTabPath,
		"POST " + v103PlaybackSinglePath,
		"POST " + v103PlaybackDynamicPath,
		"POST " + v103PlaybackDynamicPath,
	}
	if got := fmt.Sprint(calls); got != fmt.Sprint(wantCalls) {
		t.Fatalf("request sequence = %s, want %s", got, wantCalls)
	}
	if resolution.Diagnostics.Requests != len(wantCalls) || resolution.Diagnostics.RequestBudget != 12 {
		t.Fatalf("request diagnostics = %d/%d, want %d/12", resolution.Diagnostics.Requests, resolution.Diagnostics.RequestBudget, len(wantCalls))
	}
	if len(resolution.Playback.Streams) != len(wrappedKeys) ||
		!resolution.Playback.ContainsProtectedStreams() || !resolution.Playback.AllStreamsProtected() {
		t.Fatalf("Dynamic protected playback model = %+v", resolution.Playback)
	}
	seenDefinitions := make(map[string]bool, len(wrappedKeys))
	for _, stream := range resolution.Playback.Streams {
		expectedKey, ok := wrappedKeys[stream.Definition]
		if !ok || seenDefinitions[stream.Definition] {
			t.Fatalf("unexpected or duplicate Dynamic representation: %+v", stream)
		}
		seenDefinitions[stream.Definition] = true
		if !stream.Protected || !stream.DASH {
			t.Fatalf("Dynamic representation %q lost protected DASH metadata: %+v", stream.Definition, stream)
		}
		if stream.keyMaterial.IsZero() || stream.keyMaterial.Encoded() != expectedKey {
			t.Fatalf("Dynamic representation %q was associated with the wrong KeyMaterial", stream.Definition)
		}
		if stream.URL == "" || !strings.HasSuffix(stream.URL, ".mpd") {
			t.Fatalf("Dynamic representation %q URL = %q", stream.Definition, stream.URL)
		}
	}
	if len(seenDefinitions) != len(wrappedKeys) {
		t.Fatalf("Dynamic representations = %v, want definitions %v", seenDefinitions, wrappedKeys)
	}
	selectedMaterial, ok := resolution.Selection.KeyMaterial()
	if !ok || selectedMaterial.IsZero() {
		t.Fatal("selected protected DASH representation lost its KeyMaterial")
	}
	if selectedMaterial.Encoded() != resolution.Selection.Stream.keyMaterial.Encoded() {
		t.Fatal("PlaybackSelection KeyMaterial does not belong to its selected representation")
	}
	encodedPlayback, err := json.Marshal(resolution.Playback)
	if err != nil {
		t.Fatal(err)
	}
	for _, wrapped := range wrappedKeys {
		if bytes.Contains(encodedPlayback, []byte(wrapped)) {
			t.Fatal("wrapped KeyMaterial leaked through Playback JSON")
		}
	}
	if !bytes.Equal(store.profile.Data, stored.Data) {
		t.Fatal("playback identity refresh mutated the catalog ProfileStore bytes")
	}
	refreshCount := 0
	for _, attempt := range resolution.Diagnostics.Attempts {
		if attempt.Stage == "identity_refresh" && attempt.Failure == PlaybackFailureNone {
			refreshCount++
		}
	}
	if refreshCount != 1 {
		t.Fatalf("successful identity refresh diagnostics = %d, want one; attempts=%+v", refreshCount, resolution.Diagnostics.Attempts)
	}
}
