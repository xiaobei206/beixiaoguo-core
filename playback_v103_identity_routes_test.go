package core

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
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
				store := &playbackMemoryStore{profile: append([]byte(nil), stored...)}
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
				if !bytes.Equal(store.profile, stored) {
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
