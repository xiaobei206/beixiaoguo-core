package core

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/xiaobei206/beixiaoguo-core/internal/passport"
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

func v103IdentityRouteHTTPResponse(request *http.Request, status int, body []byte) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(bytes.NewReader(body)),
		Request:    request,
	}
}

func TestV103ConcurrentResolvePlaybackSharesMiniReelIdentityRefresh(t *testing.T) {
	const episodeID = "episode-concurrent-identity-refresh"
	profile := v103TestRegisteredProfile(t)
	stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
	if err != nil {
		t.Fatal(err)
	}
	store := &playbackMemoryStore{profile: cloneProfile(stored)}
	now := time.Date(2026, 12, 4, 19, 0, 0, 0, time.UTC)

	identities := []playbackIdentity{
		{
			DeviceID: "923456789", InstallID: "923456780",
			CDID: "concurrent-first-cdid", OpenUDID: "concurrent-first-open",
			ClientUDID: "concurrent-first-client",
		},
		{
			DeviceID: "103456789", InstallID: "103456780",
			CDID: "concurrent-second-cdid", OpenUDID: "concurrent-second-open",
			ClientUDID: "concurrent-second-client",
		},
	}
	var providerCalls atomic.Int32
	var oldIdentityRequests atomic.Int32
	var newIdentityRequests atomic.Int32
	bothOldRequestsReady := make(chan struct{})
	successBody := v103IdentityRouteSuccessResponse(t, episodeID)

	roundTrip := m2TestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		switch request.URL.Path {
		case "/activate":
			return v103IdentityRouteHTTPResponse(request, http.StatusNoContent, nil), nil
		case v103PlaybackVideoTabPath:
			deviceID := request.URL.Query().Get("device_id")
			switch deviceID {
			case identities[0].DeviceID:
				// Hold both stale-generation requests until they are in flight.
				// This makes the generation race deterministic: neither resolver
				// can refresh before the other has submitted its rejected request.
				if oldIdentityRequests.Add(1) == 2 {
					close(bothOldRequestsReady)
				}
				select {
				case <-bothOldRequestsReady:
				case <-request.Context().Done():
					return nil, request.Context().Err()
				}
				return v103IdentityRouteHTTPResponse(
					request, http.StatusOK, []byte(`{"code":110001,"data":{}}`),
				), nil
			case identities[1].DeviceID:
				newIdentityRequests.Add(1)
				return v103IdentityRouteHTTPResponse(request, http.StatusOK, successBody), nil
			default:
				t.Errorf("VideoTab used unexpected device_id %q", deviceID)
				return v103IdentityRouteHTTPResponse(
					request, http.StatusOK, []byte(`{"code":110001,"data":{}}`),
				), nil
			}
		default:
			t.Errorf("unexpected request: %s %s", request.Method, request.URL)
			return v103IdentityRouteHTTPResponse(request, http.StatusNotFound, nil), nil
		}
	})

	client, err := NewClient(Options{
		RoundTripper:          roundTrip,
		ProfileStore:          store,
		Device:                testDevice(),
		DeviceProtocol:        &fixtureDeviceProtocol{origin: "https://device.invalid"},
		PlaybackProtocol:      V103PlaybackProtocol{APIOrigin: "https://fixture.invalid"},
		Signer:                NewV103Signer(),
		RequestTimeout:        3 * time.Second,
		PlaybackRequestBudget: 8,
		Clock:                 func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	client.playbackIdentityProvider = playbackIdentityProviderFunc(func(_ time.Time, _ DeviceDescriptor, _ playbackIdentityExchange) (playbackIdentity, error) {
		call := providerCalls.Add(1)
		if call < 1 || call > int32(len(identities)) {
			return playbackIdentity{}, fmt.Errorf("unexpected identity provider call %d", call)
		}
		return identities[call-1], nil
	})

	type resolveResult struct {
		resolution PlaybackResolution
		err        error
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	results := make(chan resolveResult, 2)
	for range 2 {
		go func() {
			resolution, resolveErr := client.ResolvePlayback(ctx, episodeID, PlaybackOptions{})
			results <- resolveResult{resolution: resolution, err: resolveErr}
		}()
	}

	for index := 0; index < 2; index++ {
		select {
		case result := <-results:
			if result.err != nil {
				t.Fatalf("concurrent ResolvePlayback %d failed: %v; attempts=%+v",
					index+1, result.err, result.resolution.Diagnostics.Attempts)
			}
			if result.resolution.Diagnostics.SelectedRoute != PlaybackRouteVideoTab ||
				result.resolution.Selection.Stream.URL != "https://media.invalid/"+episodeID+".mp4" {
				t.Fatalf("concurrent ResolvePlayback %d selected unexpected result: %+v",
					index+1, result.resolution)
			}
			if result.resolution.Diagnostics.Requests > result.resolution.Diagnostics.RequestBudget {
				t.Fatalf("concurrent ResolvePlayback %d exceeded its request budget: %+v",
					index+1, result.resolution.Diagnostics)
			}
		case <-ctx.Done():
			t.Fatalf("concurrent ResolvePlayback did not finish: %v", ctx.Err())
		}
	}

	if got := providerCalls.Load(); got != 2 {
		t.Fatalf("identity provider calls = %d, want one initial identity plus one shared refresh", got)
	}
	if got := oldIdentityRequests.Load(); got != 2 {
		t.Fatalf("stale-generation VideoTab requests = %d, want two", got)
	}
	if got := newIdentityRequests.Load(); got != 2 {
		t.Fatalf("refreshed-generation VideoTab requests = %d, want two same-route retries", got)
	}
	if !bytes.Equal(store.profile.Data, stored.Data) {
		t.Fatal("concurrent playback identity refresh mutated catalog ProfileStore bytes")
	}
}

func TestV103PlaybackKeepsRejectedIdentityFailureWhenRefreshFails(t *testing.T) {
	const episodeID = "episode-identity-refresh-failure"
	profile := v103TestRegisteredProfile(t)
	stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
	if err != nil {
		t.Fatal(err)
	}
	store := &playbackMemoryStore{profile: cloneProfile(stored)}
	identity := playbackIdentity{
		DeviceID: "113456789", InstallID: "113456780",
		CDID: "refresh-failure-cdid", OpenUDID: "refresh-failure-open",
		ClientUDID: "refresh-failure-client",
	}
	var providerCalls atomic.Int32
	var videoTabCalls atomic.Int32

	roundTrip := m2TestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		switch request.URL.Path {
		case "/activate":
			return v103IdentityRouteHTTPResponse(request, http.StatusNoContent, nil), nil
		case v103PlaybackVideoTabPath:
			videoTabCalls.Add(1)
			return v103IdentityRouteHTTPResponse(
				request, http.StatusOK, []byte(`{"code":110001,"data":{}}`),
			), nil
		default:
			t.Errorf("unexpected request after rejected VideoTab identity: %s %s", request.Method, request.URL)
			return v103IdentityRouteHTTPResponse(request, http.StatusNotFound, nil), nil
		}
	})

	client, err := NewClient(Options{
		RoundTripper:          roundTrip,
		ProfileStore:          store,
		Device:                testDevice(),
		DeviceProtocol:        &fixtureDeviceProtocol{origin: "https://device.invalid"},
		PlaybackProtocol:      V103PlaybackProtocol{APIOrigin: "https://fixture.invalid"},
		Signer:                NewV103Signer(),
		RequestTimeout:        2 * time.Second,
		PlaybackRequestBudget: 8,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	client.playbackIdentityProvider = playbackIdentityProviderFunc(func(_ time.Time, _ DeviceDescriptor, _ playbackIdentityExchange) (playbackIdentity, error) {
		if providerCalls.Add(1) == 1 {
			return identity, nil
		}
		return playbackIdentity{}, errors.New("synthetic Passport refresh failure")
	})

	resolution, resolveErr := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
	if resolveErr == nil {
		t.Fatal("ResolvePlayback unexpectedly succeeded after refresh failure")
	}
	if got := ErrorCodeOf(resolveErr); got != CodeDeviceRejected {
		t.Fatalf("final error code = %q, want original rejected-identity error %q: %v",
			got, CodeDeviceRejected, resolveErr)
	}
	if got := providerCalls.Load(); got != 2 {
		t.Fatalf("identity provider calls = %d, want initial attempt plus one failed refresh", got)
	}
	if got := videoTabCalls.Load(); got != 1 {
		t.Fatalf("VideoTab calls = %d, want one (failed refresh must not retry with stale identity)", got)
	}
	refreshFailureRecorded := false
	for _, attempt := range resolution.Diagnostics.Attempts {
		if attempt.Stage == "identity_refresh" && attempt.Failure == PlaybackFailureTransport {
			refreshFailureRecorded = true
		}
	}
	if !refreshFailureRecorded {
		t.Fatalf("failed identity refresh is missing from diagnostics: %+v", resolution.Diagnostics.Attempts)
	}
	if !bytes.Equal(store.profile.Data, stored.Data) {
		t.Fatal("failed playback identity refresh mutated catalog ProfileStore bytes")
	}
}

func TestV103PlaybackIdentityRefreshStopsAtRequestBudget(t *testing.T) {
	const episodeID = "episode-identity-refresh-budget"
	profile := v103TestRegisteredProfile(t)
	stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
	if err != nil {
		t.Fatal(err)
	}
	store := &playbackMemoryStore{profile: cloneProfile(stored)}
	identities := []playbackIdentity{
		{
			DeviceID: "123456789", InstallID: "123456780",
			CDID: "budget-first-cdid", OpenUDID: "budget-first-open",
			ClientUDID: "budget-first-client",
		},
		{
			DeviceID: "133456789", InstallID: "133456780",
			CDID: "budget-second-cdid", OpenUDID: "budget-second-open",
			ClientUDID: "budget-second-client",
		},
	}
	var providerCalls atomic.Int32
	var transportCalls atomic.Int32
	var identityExchanges atomic.Int32

	roundTrip := m2TestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		transportCalls.Add(1)
		switch request.URL.Path {
		case "/activate":
			return v103IdentityRouteHTTPResponse(request, http.StatusNoContent, nil), nil
		case "/register":
			identityExchanges.Add(1)
			return v103IdentityRouteHTTPResponse(request, http.StatusOK, []byte("registered")), nil
		case v103PlaybackVideoTabPath:
			return v103IdentityRouteHTTPResponse(
				request, http.StatusOK, []byte(`{"code":110001,"data":{}}`),
			), nil
		default:
			t.Errorf("unexpected request after request budget exhaustion: %s %s", request.Method, request.URL)
			return v103IdentityRouteHTTPResponse(request, http.StatusNotFound, nil), nil
		}
	})

	client, err := NewClient(Options{
		RoundTripper:          roundTrip,
		ProfileStore:          store,
		Device:                testDevice(),
		DeviceProtocol:        &fixtureDeviceProtocol{origin: "https://device.invalid"},
		PlaybackProtocol:      V103PlaybackProtocol{APIOrigin: "https://fixture.invalid"},
		Signer:                NewV103Signer(),
		RequestTimeout:        2 * time.Second,
		PlaybackRequestBudget: 3,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	client.playbackIdentityProvider = playbackIdentityProviderFunc(func(_ time.Time, _ DeviceDescriptor, exchange playbackIdentityExchange) (playbackIdentity, error) {
		call := providerCalls.Add(1)
		if call < 1 || call > int32(len(identities)) {
			return playbackIdentity{}, fmt.Errorf("unexpected identity provider call %d", call)
		}
		request, requestErr := http.NewRequest(http.MethodPost, "https://identity.fixture.invalid/register", strings.NewReader("registration"))
		if requestErr != nil {
			return playbackIdentity{}, requestErr
		}
		if _, _, exchangeErr := exchange(request); exchangeErr != nil {
			return playbackIdentity{}, exchangeErr
		}
		return identities[call-1], nil
	})

	resolution, resolveErr := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
	if resolveErr == nil || ErrorCodeOf(resolveErr) != CodeRequestBudgetExceeded {
		t.Fatalf("ResolvePlayback error = %v, want CodeRequestBudgetExceeded; attempts=%+v",
			resolveErr, resolution.Diagnostics.Attempts)
	}
	if got := providerCalls.Load(); got != 2 {
		t.Fatalf("identity provider calls = %d, want initial registration plus one budget-rejected refresh", got)
	}
	if got := identityExchanges.Load(); got != 1 {
		t.Fatalf("completed Passport registration exchanges = %d, want one", got)
	}
	if got := transportCalls.Load(); got != 3 {
		t.Fatalf("RoundTripper calls = %d, want activation + registration + rejected VideoTab", got)
	}
	if resolution.Diagnostics.Requests != 3 || resolution.Diagnostics.RequestBudget != 3 {
		t.Fatalf("request diagnostics = %d/%d, want 3/3", resolution.Diagnostics.Requests, resolution.Diagnostics.RequestBudget)
	}
	refreshBudgetFailureRecorded := false
	for _, attempt := range resolution.Diagnostics.Attempts {
		if attempt.Stage == "identity_refresh" && attempt.Failure == PlaybackFailureRequestBudget {
			refreshBudgetFailureRecorded = true
		}
	}
	if !refreshBudgetFailureRecorded {
		t.Fatalf("request-budget identity refresh failure is missing from diagnostics: %+v",
			resolution.Diagnostics.Attempts)
	}
	if !bytes.Equal(store.profile.Data, stored.Data) {
		t.Fatal("request-budget exhaustion mutated catalog ProfileStore bytes")
	}
}

func TestV103MultiRoutesDoNotRefreshIdentityTwiceWhenRetryIsRejected(t *testing.T) {
	const episodeID = "episode-multi-identity-rejected-after-refresh"
	routes := []struct {
		name  string
		route PlaybackRoute
	}{
		{name: "multi-v5", route: PlaybackRouteMultiV5},
		{name: "no-scene-multi-v5", route: playbackRouteNoSceneMultiV5},
	}

	for _, routeCase := range routes {
		t.Run(routeCase.name, func(t *testing.T) {
			profile := v103TestRegisteredProfile(t)
			stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
			if err != nil {
				t.Fatal(err)
			}
			store := &playbackMemoryStore{profile: cloneProfile(stored)}
			now := time.Date(2026, 12, 4, 20, 0, 0, 0, time.UTC)
			identities := []playbackIdentity{
				{
					DeviceID: "143456789", InstallID: "143456780",
					CDID: "multi-rejected-first-cdid", OpenUDID: "multi-rejected-first-open",
					ClientUDID: "multi-rejected-first-client",
				},
				{
					DeviceID: "153456789", InstallID: "153456780",
					CDID: "multi-rejected-second-cdid", OpenUDID: "multi-rejected-second-open",
					ClientUDID: "multi-rejected-second-client",
				},
			}
			providerCalls := 0
			var calls []string
			var standardMultiIDs []string
			var noSceneMultiIDs []string

			roundTrip := m2TestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
				calls = append(calls, request.Method+" "+request.URL.Path)
				switch request.URL.Path {
				case "/activate":
					return v103IdentityRouteHTTPResponse(request, http.StatusNoContent, nil), nil
				case v103PlaybackVideoTabPath, v103PlaybackSinglePath, v103PlaybackDynamicPath:
					return v103IdentityRouteHTTPResponse(request, http.StatusNotFound, []byte("route unavailable")), nil
				case v103PlaybackMultiPath:
					if request.Method != http.MethodPost {
						t.Errorf("Multi request method = %s, want POST", request.Method)
					}
					payload := v103ReadPlaybackPayload(t, request)
					_, hasScene := payload["dr_scene"]
					deviceID := request.URL.Query().Get("device_id")

					if hasScene {
						standardMultiIDs = append(standardMultiIDs, deviceID)
						if routeCase.route == PlaybackRouteMultiV5 {
							if deviceID != identities[0].DeviceID && deviceID != identities[1].DeviceID {
								t.Errorf("standard Multi used unexpected device_id %q", deviceID)
							}
							return v103IdentityRouteHTTPResponse(
								request, http.StatusOK, []byte(`{"code":110001,"data":{}}`),
							), nil
						}
						// The distinct no-scene route is reached only after the
						// normal Multi response cannot be parsed.
						return v103IdentityRouteHTTPResponse(request, http.StatusOK, []byte("not-json")), nil
					}

					noSceneMultiIDs = append(noSceneMultiIDs, deviceID)
					if routeCase.route != playbackRouteNoSceneMultiV5 {
						t.Errorf("unexpected no-scene Multi body on route %q", routeCase.route)
					}
					if deviceID != identities[0].DeviceID && deviceID != identities[1].DeviceID {
						t.Errorf("no-scene Multi used unexpected device_id %q", deviceID)
					}
					return v103IdentityRouteHTTPResponse(
						request, http.StatusOK, []byte(`{"code":110001,"data":{}}`),
					), nil
				default:
					t.Errorf("unexpected request after the refreshed Multi identity was rejected: %s %s",
						request.Method, request.URL)
					return v103IdentityRouteHTTPResponse(request, http.StatusNotFound, nil), nil
				}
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
				identity := identities[providerCalls]
				providerCalls++
				return identity, nil
			})

			resolution, resolveErr := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
			if resolveErr == nil {
				t.Fatal("second 110001 response unexpectedly produced a playback result")
			}
			if got := ErrorCodeOf(resolveErr); got != CodeDeviceRejected {
				t.Fatalf("final error code = %q, want %q: %v", got, CodeDeviceRejected, resolveErr)
			}
			if providerCalls != 2 {
				t.Fatalf("identity provider calls = %d, want exactly 2 (initial registration plus one refresh)", providerCalls)
			}

			wantStandardIDs := []string{identities[0].DeviceID, identities[1].DeviceID}
			wantNoSceneIDs := []string(nil)
			wantCalls := []string{
				"GET /activate",
				"GET " + v103PlaybackVideoTabPath,
				"POST " + v103PlaybackSinglePath,
				"POST " + v103PlaybackDynamicPath,
			}
			if routeCase.route == playbackRouteNoSceneMultiV5 {
				wantStandardIDs = []string{identities[0].DeviceID}
				wantNoSceneIDs = []string{identities[0].DeviceID, identities[1].DeviceID}
				wantCalls = append(wantCalls,
					"POST "+v103PlaybackMultiPath,
					"POST "+v103PlaybackMultiPath,
					"POST "+v103PlaybackMultiPath,
				)
			} else {
				wantCalls = append(wantCalls,
					"POST "+v103PlaybackMultiPath,
					"POST "+v103PlaybackMultiPath,
				)
			}
			if got := fmt.Sprint(standardMultiIDs); got != fmt.Sprint(wantStandardIDs) {
				t.Fatalf("standard Multi identity sequence = %s, want %s", got, wantStandardIDs)
			}
			if got := fmt.Sprint(noSceneMultiIDs); got != fmt.Sprint(wantNoSceneIDs) {
				t.Fatalf("no-scene Multi identity sequence = %s, want %s", got, wantNoSceneIDs)
			}
			if got := fmt.Sprint(calls); got != fmt.Sprint(wantCalls) {
				t.Fatalf("request sequence = %s, want %s", got, wantCalls)
			}
			if resolution.Diagnostics.Requests != len(wantCalls) ||
				resolution.Diagnostics.RequestBudget != 12 {
				t.Fatalf("request diagnostics = %d/%d, want %d/12",
					resolution.Diagnostics.Requests, resolution.Diagnostics.RequestBudget, len(wantCalls))
			}
			if !bytes.Equal(store.profile.Data, stored.Data) {
				t.Fatal("rejected playback identity refresh mutated catalog ProfileStore bytes")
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
		})
	}
}

// TestV103DynamicRouteUsesPassportProviderEndToEndAfter110001 exercises the
// real Passport registration/activation provider, Core identity cache, V103
// signer and Dynamic route retry together. The transport is entirely synthetic.
func TestV103DynamicRouteUsesPassportProviderEndToEndAfter110001(t *testing.T) {
	const episodeID = "episode-dynamic-passport-e2e"
	now := time.Date(2026, 12, 4, 20, 0, 0, 0, time.UTC)
	profile := v103TestRegisteredProfile(t)
	stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
	if err != nil {
		t.Fatal(err)
	}
	store := &playbackMemoryStore{profile: cloneProfile(stored)}

	// The provider consumes 72 bytes for a local profile, 32 for the
	// TT-data seed and two for its nonce on each registration.
	entropy := append(bytes.Repeat([]byte{0x2a}, 106), bytes.Repeat([]byte{0x5b}, 106)...)
	registered := [][2]string{
		{"12345678901", "98765432101"},
		{"12345678902", "98765432102"},
	}
	registrationCalls := 0
	activationCalls := 0
	var dynamicDeviceIDs []string
	var dynamicInstallIDs []string
	var dynamicCDIDs []string
	var dynamicEGDIs []string
	var routeCalls []string
	successBody := v103IdentityRouteSuccessResponse(t, episodeID)

	roundTrip := m2TestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		routeCalls = append(routeCalls, request.Method+" "+request.URL.Host+request.URL.Path)
		status := http.StatusOK
		var body []byte

		switch {
		case request.URL.Host == "device.invalid" && request.URL.Path == "/activate":
			if request.Method != http.MethodGet {
				t.Errorf("catalog activation method = %s, want GET", request.Method)
			}
			status = http.StatusNoContent

		case request.URL.Host == "log5-applog-lq.fqnovel.com" && request.URL.Path == miniReelRegisterPath:
			if request.Method != http.MethodPost ||
				request.Header.Get("Content-Type") != "application/octet-stream;tt-data=a" ||
				request.Header.Get("Content-Encoding") != "gzip" ||
				request.Header.Get("X-Gorgon") == "" || request.Header.Get("X-Argus") == "" {
				t.Errorf("Passport registration request contract is incomplete: %s %v", request.Method, request.Header)
			}
			encoded, readErr := io.ReadAll(request.Body)
			if readErr != nil {
				t.Fatalf("read Passport registration body: %v", readErr)
			}
			if len(encoded) < 38 || !bytes.Equal(encoded[:6], []byte{0x74, 0x63, 0x05, 0x10, 0x00, 0x00}) {
				t.Fatal("Passport provider did not send a TT-data registration envelope")
			}
			if registrationCalls >= len(registered) {
				t.Fatalf("Passport registered %d times, want exactly %d", registrationCalls+1, len(registered))
			}
			pair := registered[registrationCalls]
			registrationCalls++
			plainResponse := []byte(fmt.Sprintf(
				`{"code":0,"device_id_str":"%s","install_id_str":"%s","klink_egdi":"egdi-%d"}`,
				pair[0], pair[1], registrationCalls,
			))
			encryptedResponse, encryptErr := passport.EncryptTTData(plainResponse, encoded[6:38])
			if encryptErr != nil {
				t.Fatalf("encrypt synthetic Passport registration response: %v", encryptErr)
			}
			body = encryptedResponse

		case request.URL.Host == "log5-applog-lf.fqnovel.com" && request.URL.Path == miniReelActivationPath:
			if request.Method != http.MethodGet || (request.Body != nil && request.Body != http.NoBody) || request.ContentLength != 0 {
				t.Errorf("Passport activation request = %s body=%v length=%d, want bodyless GET", request.Method, request.Body, request.ContentLength)
			}
			activationCalls++
			query := request.URL.Query()
			if activationCalls > len(registered) ||
				query.Get("device_id") != registered[activationCalls-1][0] ||
				query.Get("iid") != registered[activationCalls-1][1] {
				t.Errorf("Passport activation identity mismatch: %v", query)
			}
			status = http.StatusNoContent

		case request.URL.Path == v103PlaybackVideoTabPath:
			if request.Method != http.MethodGet {
				t.Errorf("VideoTab method = %s, want GET", request.Method)
			}
			if request.URL.Query().Get("device_id") != registered[0][0] {
				t.Errorf("VideoTab used catalog or unexpected identity: %s", request.URL.Query().Get("device_id"))
			}
			status = http.StatusNotFound
			body = []byte("route unavailable")

		case request.URL.Path == v103PlaybackSinglePath:
			if request.Method != http.MethodPost {
				t.Errorf("Single method = %s, want POST", request.Method)
			}
			if request.URL.Query().Get("device_id") != registered[0][0] {
				t.Errorf("Single used catalog or unexpected identity: %s", request.URL.Query().Get("device_id"))
			}
			status = http.StatusNotFound
			body = []byte("route unavailable")

		case request.URL.Path == v103PlaybackDynamicPath:
			if request.Method != http.MethodPost || request.URL.Host != "api5-normal-sinfonlinea.fqnovel.com" {
				t.Errorf("Dynamic request target = %s %s, want POST to primary API host", request.Method, request.URL)
			}
			query := request.URL.Query()
			deviceID := query.Get("device_id")
			dynamicDeviceIDs = append(dynamicDeviceIDs, deviceID)
			dynamicInstallIDs = append(dynamicInstallIDs, query.Get("iid"))
			dynamicCDIDs = append(dynamicCDIDs, query.Get("cdid"))
			dynamicEGDIs = append(dynamicEGDIs, query.Get("klink_egdi"))
			for _, header := range []string{"X-Khronos", "X-Gorgon", "X-Helios", "X-Medusa", "X-Argus", "X-Ladon"} {
				if request.Header.Get(header) == "" {
					t.Errorf("Dynamic request is missing signed header %s", header)
				}
			}
			if query.Get("rom_version") != testDevice().PlaybackROMVersion() {
				t.Errorf("Dynamic ROM version = %q, want %q", query.Get("rom_version"), testDevice().PlaybackROMVersion())
			}
			switch deviceID {
			case registered[0][0]:
				status = http.StatusOK
				body = []byte(`{"code":110001,"data":{}}`)
			case registered[1][0]:
				status = http.StatusOK
				body = successBody
			default:
				t.Errorf("Dynamic route used an unknown playback identity %q", deviceID)
				status = http.StatusForbidden
				body = []byte(`{"code":0,"data":{}}`)
			}

		default:
			t.Errorf("unexpected request: %s %s", request.Method, request.URL)
			status = http.StatusNotFound
			body = []byte("unexpected request")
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
	// Custom RoundTrippers intentionally opt out of automatic Passport
	// registration. Explicit injection here keeps all network I/O in this test.
	client.playbackIdentityProvider = passportMiniReelIdentityProvider{
		random: bytes.NewReader(entropy),
	}

	resolution, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
	if err != nil {
		t.Fatalf("ResolvePlayback failed: %v; calls=%v", err, routeCalls)
	}
	if resolution.Diagnostics.SelectedRoute != playbackRouteDynamicV5 || resolution.Diagnostics.FallbackUsed {
		t.Fatalf("selected route/fallback = %q/%t, want Dynamic/no fallback; diagnostics=%+v",
			resolution.Diagnostics.SelectedRoute, resolution.Diagnostics.FallbackUsed, resolution.Diagnostics)
	}
	if registrationCalls != 2 || activationCalls != 2 {
		t.Fatalf("Passport registration/activation calls = %d/%d, want 2/2",
			registrationCalls, activationCalls)
	}
	if got, want := fmt.Sprint(dynamicDeviceIDs), fmt.Sprint([]string{registered[0][0], registered[1][0]}); got != want {
		t.Fatalf("Dynamic device identity sequence = %s, want %s", got, want)
	}
	if len(dynamicDeviceIDs) != 2 || len(dynamicInstallIDs) != 2 ||
		len(dynamicCDIDs) != 2 || len(dynamicEGDIs) != 2 {
		t.Fatalf("expected two Dynamic attempts with complete identity query fields: device=%v install=%v cdid=%v egdi=%v",
			dynamicDeviceIDs, dynamicInstallIDs, dynamicCDIDs, dynamicEGDIs)
	}
	if got, want := fmt.Sprint(dynamicInstallIDs), fmt.Sprint([]string{registered[0][1], registered[1][1]}); got != want {
		t.Fatalf("Dynamic install identity sequence = %s, want %s", got, want)
	}
	if got, want := fmt.Sprint(dynamicEGDIs), fmt.Sprint([]string{"egdi-1", "egdi-2"}); got != want {
		t.Fatalf("Dynamic EGDI sequence = %s, want %s", got, want)
	}
	if dynamicCDIDs[0] == "" || dynamicCDIDs[1] == "" || dynamicCDIDs[0] == dynamicCDIDs[1] {
		t.Fatalf("Passport CDID was not independently regenerated: %v", dynamicCDIDs)
	}
	wantCalls := []string{
		"GET device.invalid/activate",
		"POST log5-applog-lq.fqnovel.com" + miniReelRegisterPath,
		"GET log5-applog-lf.fqnovel.com" + miniReelActivationPath,
		"GET api5-normal-sinfonlineb.fqnovel.com" + v103PlaybackVideoTabPath,
		"GET api5-normal-sinfonlinea.fqnovel.com" + v103PlaybackVideoTabPath,
		"POST api5-normal-sinfonlinea.fqnovel.com" + v103PlaybackSinglePath,
		"POST api5-normal-sinfonlinea.fqnovel.com" + v103PlaybackDynamicPath,
		"POST log5-applog-lq.fqnovel.com" + miniReelRegisterPath,
		"GET log5-applog-lf.fqnovel.com" + miniReelActivationPath,
		"POST api5-normal-sinfonlinea.fqnovel.com" + v103PlaybackDynamicPath,
	}
	if got := fmt.Sprint(routeCalls); got != fmt.Sprint(wantCalls) {
		t.Fatalf("end-to-end request sequence = %s, want %s", got, wantCalls)
	}
	if resolution.Diagnostics.Requests != len(wantCalls) || resolution.Diagnostics.RequestBudget != 12 {
		t.Fatalf("request diagnostics = %d/%d, want %d/12",
			resolution.Diagnostics.Requests, resolution.Diagnostics.RequestBudget, len(wantCalls))
	}
	if len(resolution.Playback.Streams) != 1 ||
		resolution.Selection.Stream.URL != "https://media.invalid/"+episodeID+".mp4" {
		t.Fatalf("Dynamic playback selection = %+v", resolution.Selection)
	}
	if !bytes.Equal(store.profile.Data, stored.Data) {
		t.Fatal("Passport playback identity mutated the catalog ProfileStore bytes")
	}
	refreshes := 0
	for _, attempt := range resolution.Diagnostics.Attempts {
		if attempt.Route == playbackRouteDynamicV5 &&
			attempt.Stage == "identity_refresh" &&
			attempt.Failure == PlaybackFailureNone {
			refreshes++
		}
	}
	if refreshes != 1 {
		t.Fatalf("Dynamic identity-refresh diagnostics = %d, want one; attempts=%+v",
			refreshes, resolution.Diagnostics.Attempts)
	}
}

func TestV103DynamicRouteDoesNotReregisterAfterRefreshedIdentityIsRejected(t *testing.T) {
	const episodeID = "episode-dynamic-passport-e2e"
	now := time.Date(2026, 12, 4, 20, 0, 0, 0, time.UTC)
	profile := v103TestRegisteredProfile(t)
	stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
	if err != nil {
		t.Fatal(err)
	}
	store := &playbackMemoryStore{profile: cloneProfile(stored)}

	// The provider consumes 72 bytes for a local profile, 32 for the
	// TT-data seed and two for its nonce on each registration.
	entropy := append(bytes.Repeat([]byte{0x2a}, 106), bytes.Repeat([]byte{0x5b}, 106)...)
	registered := [][2]string{
		{"12345678901", "98765432101"},
		{"12345678902", "98765432102"},
	}
	registrationCalls := 0
	activationCalls := 0
	var dynamicDeviceIDs []string
	var dynamicInstallIDs []string
	var dynamicCDIDs []string
	var dynamicEGDIs []string
	var routeCalls []string

	roundTrip := m2TestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		routeCalls = append(routeCalls, request.Method+" "+request.URL.Host+request.URL.Path)
		status := http.StatusOK
		var body []byte

		switch {
		case request.URL.Host == "device.invalid" && request.URL.Path == "/activate":
			if request.Method != http.MethodGet {
				t.Errorf("catalog activation method = %s, want GET", request.Method)
			}
			status = http.StatusNoContent

		case request.URL.Host == "log5-applog-lq.fqnovel.com" && request.URL.Path == miniReelRegisterPath:
			if request.Method != http.MethodPost ||
				request.Header.Get("Content-Type") != "application/octet-stream;tt-data=a" ||
				request.Header.Get("Content-Encoding") != "gzip" ||
				request.Header.Get("X-Gorgon") == "" || request.Header.Get("X-Argus") == "" {
				t.Errorf("Passport registration request contract is incomplete: %s %v", request.Method, request.Header)
			}
			encoded, readErr := io.ReadAll(request.Body)
			if readErr != nil {
				t.Fatalf("read Passport registration body: %v", readErr)
			}
			if len(encoded) < 38 || !bytes.Equal(encoded[:6], []byte{0x74, 0x63, 0x05, 0x10, 0x00, 0x00}) {
				t.Fatal("Passport provider did not send a TT-data registration envelope")
			}
			if registrationCalls >= len(registered) {
				t.Fatalf("Passport registered %d times, want exactly %d", registrationCalls+1, len(registered))
			}
			pair := registered[registrationCalls]
			registrationCalls++
			plainResponse := []byte(fmt.Sprintf(
				`{"code":0,"device_id_str":"%s","install_id_str":"%s","klink_egdi":"egdi-%d"}`,
				pair[0], pair[1], registrationCalls,
			))
			encryptedResponse, encryptErr := passport.EncryptTTData(plainResponse, encoded[6:38])
			if encryptErr != nil {
				t.Fatalf("encrypt synthetic Passport registration response: %v", encryptErr)
			}
			body = encryptedResponse

		case request.URL.Host == "log5-applog-lf.fqnovel.com" && request.URL.Path == miniReelActivationPath:
			if request.Method != http.MethodGet || (request.Body != nil && request.Body != http.NoBody) || request.ContentLength != 0 {
				t.Errorf("Passport activation request = %s body=%v length=%d, want bodyless GET", request.Method, request.Body, request.ContentLength)
			}
			activationCalls++
			query := request.URL.Query()
			if activationCalls > len(registered) ||
				query.Get("device_id") != registered[activationCalls-1][0] ||
				query.Get("iid") != registered[activationCalls-1][1] {
				t.Errorf("Passport activation identity mismatch: %v", query)
			}
			status = http.StatusNoContent

		case request.URL.Path == v103PlaybackVideoTabPath:
			if request.Method != http.MethodGet {
				t.Errorf("VideoTab method = %s, want GET", request.Method)
			}
			if request.URL.Query().Get("device_id") != registered[0][0] {
				t.Errorf("VideoTab used catalog or unexpected identity: %s", request.URL.Query().Get("device_id"))
			}
			status = http.StatusNotFound
			body = []byte("route unavailable")

		case request.URL.Path == v103PlaybackSinglePath:
			if request.Method != http.MethodPost {
				t.Errorf("Single method = %s, want POST", request.Method)
			}
			if request.URL.Query().Get("device_id") != registered[0][0] {
				t.Errorf("Single used catalog or unexpected identity: %s", request.URL.Query().Get("device_id"))
			}
			status = http.StatusNotFound
			body = []byte("route unavailable")

		case request.URL.Path == v103PlaybackDynamicPath:
			if request.Method != http.MethodPost || request.URL.Host != "api5-normal-sinfonlinea.fqnovel.com" {
				t.Errorf("Dynamic request target = %s %s, want POST to primary API host", request.Method, request.URL)
			}
			query := request.URL.Query()
			deviceID := query.Get("device_id")
			dynamicDeviceIDs = append(dynamicDeviceIDs, deviceID)
			dynamicInstallIDs = append(dynamicInstallIDs, query.Get("iid"))
			dynamicCDIDs = append(dynamicCDIDs, query.Get("cdid"))
			dynamicEGDIs = append(dynamicEGDIs, query.Get("klink_egdi"))
			for _, header := range []string{"X-Khronos", "X-Gorgon", "X-Helios", "X-Medusa", "X-Argus", "X-Ladon"} {
				if request.Header.Get(header) == "" {
					t.Errorf("Dynamic request is missing signed header %s", header)
				}
			}
			if query.Get("rom_version") != testDevice().PlaybackROMVersion() {
				t.Errorf("Dynamic ROM version = %q, want %q", query.Get("rom_version"), testDevice().PlaybackROMVersion())
			}
			switch deviceID {
			case registered[0][0]:
				status = http.StatusOK
				body = []byte(`{"code":110001,"data":{}}`)
			case registered[1][0]:
				status = http.StatusOK
				body = []byte(`{"code":110001,"data":{}}`)
			default:
				t.Errorf("Dynamic route used an unknown playback identity %q", deviceID)
				status = http.StatusForbidden
				body = []byte(`{"code":0,"data":{}}`)
			}

		default:
			t.Errorf("unexpected request: %s %s", request.Method, request.URL)
			status = http.StatusNotFound
			body = []byte("unexpected request")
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
	// Custom RoundTrippers intentionally opt out of automatic Passport
	// registration. Explicit injection here keeps all network I/O in this test.
	client.playbackIdentityProvider = passportMiniReelIdentityProvider{
		random: bytes.NewReader(entropy),
	}

	_, err = client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
	if err == nil {
		t.Fatal("ResolvePlayback succeeded after the refreshed identity was also rejected")
	}
	if got := ErrorCodeOf(err); got != CodeDeviceRejected {
		t.Fatalf("ResolvePlayback error code = %q, want %q; error=%v; calls=%v",
			got, CodeDeviceRejected, err, routeCalls)
	}
	if registrationCalls != 2 || activationCalls != 2 {
		t.Fatalf("Passport registration/activation calls = %d/%d, want exactly 2/2 (initial + one refresh)",
			registrationCalls, activationCalls)
	}
	if got, want := fmt.Sprint(dynamicDeviceIDs), fmt.Sprint([]string{registered[0][0], registered[1][0]}); got != want {
		t.Fatalf("Dynamic device identity sequence = %s, want exactly one refreshed retry %s", got, want)
	}
	if len(dynamicDeviceIDs) != 2 {
		t.Fatalf("Dynamic attempts = %d, want initial + one retry only", len(dynamicDeviceIDs))
	}
	if !bytes.Equal(store.profile.Data, stored.Data) {
		t.Fatal("rejected Passport playback identity mutated the catalog ProfileStore bytes")
	}
	if len(routeCalls) != 10 || routeCalls[len(routeCalls)-1] != "POST api5-normal-sinfonlinea.fqnovel.com"+v103PlaybackDynamicPath {
		t.Fatalf("unexpected request sequence after second rejection: %v", routeCalls)
	}
}

func TestPassportRegistrationFailureDiagnosticsPreserveHTTPAndResponseKinds(t *testing.T) {
	tests := []struct {
		name           string
		status         int
		body           []byte
		want           PlaybackFailureKind
		wantHTTPStatus int
	}{
		{name: "401 authentication", status: http.StatusUnauthorized, body: []byte("unauthorized"), want: PlaybackFailureAuthentication, wantHTTPStatus: http.StatusUnauthorized},
		{name: "403 authentication", status: http.StatusForbidden, body: []byte("forbidden"), want: PlaybackFailureAuthentication, wantHTTPStatus: http.StatusForbidden},
		{name: "404 is HTTP status, not playback route unavailability", status: http.StatusNotFound, body: []byte("not found"), want: PlaybackFailureHTTPStatus, wantHTTPStatus: http.StatusNotFound},
		{name: "429 rate limited", status: http.StatusTooManyRequests, body: []byte("rate limited"), want: PlaybackFailureRateLimited, wantHTTPStatus: http.StatusTooManyRequests},
		{name: "500 server", status: http.StatusInternalServerError, body: []byte("server error"), want: PlaybackFailureServer, wantHTTPStatus: http.StatusInternalServerError},
		{name: "503 server", status: http.StatusServiceUnavailable, body: []byte("server error"), want: PlaybackFailureServer, wantHTTPStatus: http.StatusServiceUnavailable},
		{name: "empty successful response", status: http.StatusOK, want: PlaybackFailureEmptyResponse},
		{name: "malformed successful response", status: http.StatusOK, body: []byte("not-json"), want: PlaybackFailureInvalidResponse},
		{name: "business rejection", status: http.StatusOK, body: []byte(`{"code":110001}`), want: PlaybackFailureDeviceRejected},
		{name: "malformed business code", status: http.StatusOK, body: []byte(`{"code":[]}`), want: PlaybackFailureInvalidResponse},
		{name: "missing identity pair", status: http.StatusOK, body: []byte(`{"code":0,"device_id_str":"123456789"}`), want: PlaybackFailureInvalidResponse},
		{name: "non-numeric identity pair", status: http.StatusOK, body: []byte(`{"code":0,"device_id_str":"device","install_id_str":"987654321"}`), want: PlaybackFailureInvalidResponse},
		{name: "malformed primary device ID despite valid alias", status: http.StatusOK, body: []byte(`{"code":0,"device_id_str":[],"device_id":"123456789","install_id_str":"987654321"}`), want: PlaybackFailureInvalidResponse},
		{name: "malformed primary install ID despite valid alias", status: http.StatusOK, body: []byte(`{"code":0,"device_id_str":"123456789","install_id_str":[],"install_id":"987654321"}`), want: PlaybackFailureInvalidResponse},
		{name: "invalid EGDI field", status: http.StatusOK, body: []byte(`{"code":0,"device_id_str":"123456789","install_id_str":"987654321","klink_egdi":"bad\u0000egdi"}`), want: PlaybackFailureInvalidResponse},
		{name: "malformed EGDI type", status: http.StatusOK, body: []byte(`{"code":0,"device_id_str":"123456789","install_id_str":"987654321","klink_egdi":[]}`), want: PlaybackFailureInvalidResponse},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := parsePassportMiniReelRegistration(test.status, test.body)
			if err == nil {
				t.Fatal("invalid registration response unexpectedly accepted")
			}
			got := classifyPlaybackFailure(
				context.Background(), err, "identity_refresh", 0,
				NewV103PlaybackProtocol(), playbackRouteDynamicV5,
			)
			if got != test.want {
				t.Fatalf("registration diagnostic = %q, want %q (status=%d)", got, test.want, test.status)
			}
			if gotStatus := playbackFailureHTTPStatus(err); gotStatus != test.wantHTTPStatus {
				t.Fatalf("registration diagnostic HTTP status = %d, want %d", gotStatus, test.wantHTTPStatus)
			}
		})
	}
}

func TestV103DynamicPassportRefreshRegistrationHTTPFailureIsTerminal(t *testing.T) {
	const episodeID = "episode-dynamic-passport-refresh-http-failure"
	now := time.Date(2026, 12, 5, 0, 30, 0, 0, time.UTC)
	profile := v103TestRegisteredProfile(t)
	stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
	if err != nil {
		t.Fatal(err)
	}
	store := &playbackMemoryStore{profile: cloneProfile(stored)}

	// One successful initial registration, followed by a refresh registration
	// that receives an HTTP failure. The fake transport keeps this wire-level
	// provider test deterministic and entirely offline.
	entropy := bytes.Repeat([]byte{0x6c}, 212)
	registered := [2]string{"163456789", "163456780"}
	registrationCalls := 0
	activationCalls := 0
	dynamicCalls := 0
	var calls []string

	roundTrip := m2TestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		calls = append(calls, request.Method+" "+request.URL.Host+request.URL.Path)
		switch {
		case request.URL.Host == "device.invalid" && request.URL.Path == "/activate":
			return v103IdentityRouteHTTPResponse(request, http.StatusNoContent, nil), nil

		case request.URL.Host == "log5-applog-lq.fqnovel.com" && request.URL.Path == miniReelRegisterPath:
			registrationCalls++
			if request.Method != http.MethodPost {
				t.Errorf("Passport registration method = %s, want POST", request.Method)
			}
			encoded, readErr := io.ReadAll(request.Body)
			if readErr != nil {
				t.Fatalf("read Passport registration body: %v", readErr)
			}
			if len(encoded) < 38 || !bytes.Equal(encoded[:6], []byte{0x74, 0x63, 0x05, 0x10, 0x00, 0x00}) {
				t.Fatal("Passport provider did not send a TT-data registration envelope")
			}
			if registrationCalls == 1 {
				plainResponse := []byte(fmt.Sprintf(
					`{"code":0,"device_id_str":"%s","install_id_str":"%s","klink_egdi":"egdi-initial"}`,
					registered[0], registered[1],
				))
				encryptedResponse, encryptErr := passport.EncryptTTData(plainResponse, encoded[6:38])
				if encryptErr != nil {
					t.Fatalf("encrypt synthetic initial Passport response: %v", encryptErr)
				}
				return v103IdentityRouteHTTPResponse(request, http.StatusOK, encryptedResponse), nil
			}
			if registrationCalls == 2 {
				return v103IdentityRouteHTTPResponse(
					request, http.StatusServiceUnavailable, []byte("synthetic Passport registration outage"),
				), nil
			}
			t.Fatalf("Passport registration calls = %d, want at most two", registrationCalls)
			return nil, errors.New("unreachable")

		case request.URL.Host == "log5-applog-lf.fqnovel.com" && request.URL.Path == miniReelActivationPath:
			activationCalls++
			if request.Method != http.MethodGet {
				t.Errorf("Passport activation method = %s, want GET", request.Method)
			}
			query := request.URL.Query()
			if query.Get("device_id") != registered[0] || query.Get("iid") != registered[1] {
				t.Errorf("activation used unexpected identity: %v", query)
			}
			return v103IdentityRouteHTTPResponse(request, http.StatusNoContent, nil), nil

		case request.URL.Path == v103PlaybackVideoTabPath:
			return v103IdentityRouteHTTPResponse(request, http.StatusNotFound, []byte("route unavailable")), nil

		case request.URL.Path == v103PlaybackSinglePath:
			return v103IdentityRouteHTTPResponse(request, http.StatusNotFound, []byte("route unavailable")), nil

		case request.URL.Path == v103PlaybackDynamicPath:
			dynamicCalls++
			if got := request.URL.Query().Get("device_id"); got != registered[0] {
				t.Errorf("first Dynamic request device_id = %q, want initial identity %q", got, registered[0])
			}
			return v103IdentityRouteHTTPResponse(
				request, http.StatusOK, []byte(`{"code":110001,"data":{}}`),
			), nil

		default:
			t.Errorf("unexpected request after Passport refresh registration failed: %s %s", request.Method, request.URL)
			return v103IdentityRouteHTTPResponse(request, http.StatusNotFound, nil), nil
		}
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
	client.playbackIdentityProvider = passportMiniReelIdentityProvider{
		random: bytes.NewReader(entropy),
	}

	resolution, resolveErr := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
	if resolveErr == nil {
		t.Fatal("ResolvePlayback succeeded after Passport refresh registration returned HTTP 503")
	}
	if got := ErrorCodeOf(resolveErr); got != CodeDeviceRejected {
		t.Fatalf("final error code = %q, want original rejected-identity code %q: %v",
			got, CodeDeviceRejected, resolveErr)
	}
	if registrationCalls != 2 {
		t.Fatalf("Passport registration calls = %d, want initial registration plus one failed refresh", registrationCalls)
	}
	if activationCalls != 1 {
		t.Fatalf("Passport activation calls = %d, want only the initial identity activation", activationCalls)
	}
	if dynamicCalls != 1 {
		t.Fatalf("Dynamic calls = %d, want one (failed refresh must not retry with rejected identity)", dynamicCalls)
	}
	wantCalls := []string{
		"GET device.invalid/activate",
		"POST log5-applog-lq.fqnovel.com" + miniReelRegisterPath,
		"GET log5-applog-lf.fqnovel.com" + miniReelActivationPath,
		"GET api5-normal-sinfonlineb.fqnovel.com" + v103PlaybackVideoTabPath,
		"GET api5-normal-sinfonlinea.fqnovel.com" + v103PlaybackVideoTabPath,
		"POST api5-normal-sinfonlinea.fqnovel.com" + v103PlaybackSinglePath,
		"POST api5-normal-sinfonlinea.fqnovel.com" + v103PlaybackDynamicPath,
		"POST log5-applog-lq.fqnovel.com" + miniReelRegisterPath,
	}
	if got := fmt.Sprint(calls); got != fmt.Sprint(wantCalls) {
		t.Fatalf("request sequence = %s, want %s", got, wantCalls)
	}
	if resolution.Diagnostics.Requests != len(wantCalls) || resolution.Diagnostics.RequestBudget != 12 {
		t.Fatalf("request diagnostics = %d/%d, want %d/12",
			resolution.Diagnostics.Requests, resolution.Diagnostics.RequestBudget, len(wantCalls))
	}
	refreshFailureRecorded := false
	for _, attempt := range resolution.Diagnostics.Attempts {
		if attempt.Stage == "identity_refresh" {
			if attempt.HTTPStatus != http.StatusServiceUnavailable {
				t.Fatalf("identity-refresh HTTP status = %d, want %d: %+v",
					attempt.HTTPStatus, http.StatusServiceUnavailable, attempt)
			}
			if attempt.Failure == PlaybackFailureServer {
				refreshFailureRecorded = true
			}
		}
	}
	if !refreshFailureRecorded {
		t.Fatalf("Passport HTTP 503 refresh failure should be classified as a server response, not transport failure: %+v",
			resolution.Diagnostics.Attempts)
	}
	if !bytes.Equal(store.profile.Data, stored.Data) {
		t.Fatal("failed Passport identity refresh mutated catalog ProfileStore bytes")
	}
}

func TestV103MultiRoutesPassportRefreshRegistrationHTTPFailureIsTerminal(t *testing.T) {
	routes := []struct {
		name             string
		rejectNoScene    bool
		wantMultiVariant []string
	}{
		{name: "multi-v5", wantMultiVariant: []string{"multi"}},
		{name: "no-scene-multi-v5", rejectNoScene: true, wantMultiVariant: []string{"multi", "no_scene_multi"}},
	}

	for _, routeCase := range routes {
		t.Run(routeCase.name, func(t *testing.T) {
			const episodeID = "episode-multi-passport-refresh-http-failure"
			now := time.Date(2026, 12, 5, 1, 20, 0, 0, time.UTC)
			profile := v103TestRegisteredProfile(t)
			stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
			if err != nil {
				t.Fatal(err)
			}
			store := &playbackMemoryStore{profile: cloneProfile(stored)}

			entropy := bytes.Repeat([]byte{0x6d}, 212)
			registered := [2]string{"173456789", "173456780"}
			registrationCalls := 0
			activationCalls := 0
			var calls []string
			var multiVariants []string

			roundTrip := m2TestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
				calls = append(calls, request.Method+" "+request.URL.Host+request.URL.Path)
				switch {
				case request.URL.Host == "device.invalid" && request.URL.Path == "/activate":
					return v103IdentityRouteHTTPResponse(request, http.StatusNoContent, nil), nil

				case request.URL.Host == "log5-applog-lq.fqnovel.com" && request.URL.Path == miniReelRegisterPath:
					registrationCalls++
					if request.Method != http.MethodPost {
						t.Errorf("Passport registration method = %s, want POST", request.Method)
					}
					encoded, readErr := io.ReadAll(request.Body)
					if readErr != nil {
						t.Fatalf("read Passport registration body: %v", readErr)
					}
					if len(encoded) < 38 || !bytes.Equal(encoded[:6], []byte{0x74, 0x63, 0x05, 0x10, 0x00, 0x00}) {
						t.Fatal("Passport provider did not send a TT-data registration envelope")
					}
					if registrationCalls == 1 {
						plainResponse := []byte(fmt.Sprintf(
							`{"code":0,"device_id_str":"%s","install_id_str":"%s","klink_egdi":"egdi-multi-initial"}`,
							registered[0], registered[1],
						))
						encryptedResponse, encryptErr := passport.EncryptTTData(plainResponse, encoded[6:38])
						if encryptErr != nil {
							t.Fatalf("encrypt synthetic initial Passport response: %v", encryptErr)
						}
						return v103IdentityRouteHTTPResponse(request, http.StatusOK, encryptedResponse), nil
					}
					if registrationCalls == 2 {
						return v103IdentityRouteHTTPResponse(
							request, http.StatusServiceUnavailable, []byte("synthetic Passport registration outage"),
						), nil
					}
					t.Fatalf("Passport registration calls = %d, want at most two", registrationCalls)
					return nil, errors.New("unreachable")

				case request.URL.Host == "log5-applog-lf.fqnovel.com" && request.URL.Path == miniReelActivationPath:
					activationCalls++
					if request.Method != http.MethodGet {
						t.Errorf("Passport activation method = %s, want GET", request.Method)
					}
					query := request.URL.Query()
					if query.Get("device_id") != registered[0] || query.Get("iid") != registered[1] {
						t.Errorf("Passport activation used unexpected identity: %v", query)
					}
					return v103IdentityRouteHTTPResponse(request, http.StatusNoContent, nil), nil

				case request.URL.Path == v103PlaybackVideoTabPath ||
					request.URL.Path == v103PlaybackSinglePath ||
					request.URL.Path == v103PlaybackDynamicPath:
					if got := request.URL.Query().Get("device_id"); got != registered[0] {
						t.Errorf("playback route %s used device_id %q, want initial Passport identity %q",
							request.URL.Path, got, registered[0])
					}
					return v103IdentityRouteHTTPResponse(request, http.StatusNotFound, []byte("route unavailable")), nil

				case request.URL.Path == v103PlaybackMultiPath:
					if got := request.URL.Query().Get("device_id"); got != registered[0] {
						t.Errorf("Multi route used device_id %q, want initial Passport identity %q", got, registered[0])
					}
					payload := v103ReadPlaybackPayload(t, request)
					_, hasScene := payload["dr_scene"]
					variant := "no_scene_multi"
					if hasScene {
						variant = "multi"
					}
					multiVariants = append(multiVariants, variant)

					if routeCase.rejectNoScene {
						if hasScene {
							// The ordinary Multi model fails to parse, so the
							// resolver must advance to the no-scene body variant.
							return v103IdentityRouteHTTPResponse(request, http.StatusOK, []byte("not-json")), nil
						}
					} else if !hasScene {
						t.Errorf("unexpected no-scene Multi request in standard Multi test")
					}
					return v103IdentityRouteHTTPResponse(
						request, http.StatusOK, []byte(`{"code":110001,"data":{}}`),
					), nil

				default:
					t.Errorf("unexpected request after Passport refresh registration failed: %s %s", request.Method, request.URL)
					return v103IdentityRouteHTTPResponse(request, http.StatusNotFound, nil), nil
				}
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
			client.playbackIdentityProvider = passportMiniReelIdentityProvider{
				random: bytes.NewReader(entropy),
			}

			resolution, resolveErr := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
			if resolveErr == nil || ErrorCodeOf(resolveErr) != CodeDeviceRejected {
				t.Fatalf("ResolvePlayback error = %v, want original CodeDeviceRejected after failed Passport refresh",
					resolveErr)
			}
			if registrationCalls != 2 || activationCalls != 1 {
				t.Fatalf("Passport registration/activation calls = %d/%d, want exactly 2/1",
					registrationCalls, activationCalls)
			}
			if got, want := fmt.Sprint(multiVariants), fmt.Sprint(routeCase.wantMultiVariant); got != want {
				t.Fatalf("Multi body variants = %s, want %s", got, want)
			}

			wantCalls := []string{
				"GET device.invalid/activate",
				"POST log5-applog-lq.fqnovel.com" + miniReelRegisterPath,
				"GET log5-applog-lf.fqnovel.com" + miniReelActivationPath,
				"GET api5-normal-sinfonlineb.fqnovel.com" + v103PlaybackVideoTabPath,
				"GET api5-normal-sinfonlinea.fqnovel.com" + v103PlaybackVideoTabPath,
				"POST api5-normal-sinfonlinea.fqnovel.com" + v103PlaybackSinglePath,
				"POST api5-normal-sinfonlinea.fqnovel.com" + v103PlaybackDynamicPath,
			}
			for range routeCase.wantMultiVariant {
				wantCalls = append(wantCalls, "POST api5-normal-sinfonlinea.fqnovel.com"+v103PlaybackMultiPath)
			}
			wantCalls = append(wantCalls, "POST log5-applog-lq.fqnovel.com"+miniReelRegisterPath)
			if got := fmt.Sprint(calls); got != fmt.Sprint(wantCalls) {
				t.Fatalf("request sequence = %s, want %s", got, wantCalls)
			}
			if resolution.Diagnostics.Requests != len(wantCalls) || resolution.Diagnostics.RequestBudget != 12 {
				t.Fatalf("request diagnostics = %d/%d, want %d/12",
					resolution.Diagnostics.Requests, resolution.Diagnostics.RequestBudget, len(wantCalls))
			}

			refreshFailureRecorded := false
			for _, attempt := range resolution.Diagnostics.Attempts {
				if attempt.Stage != "identity_refresh" {
					continue
				}
				if attempt.HTTPStatus != http.StatusServiceUnavailable {
					t.Fatalf("identity-refresh HTTP status = %d, want %d: %+v",
						attempt.HTTPStatus, http.StatusServiceUnavailable, attempt)
				}
				if attempt.Failure == PlaybackFailureServer {
					refreshFailureRecorded = true
				}
			}
			if !refreshFailureRecorded {
				t.Fatalf("Passport refresh HTTP 503 should be classified as a server response: %+v",
					resolution.Diagnostics.Attempts)
			}
			if !bytes.Equal(store.profile.Data, stored.Data) {
				t.Fatal("failed Passport refresh mutated catalog ProfileStore bytes")
			}
		})
	}
}

// TestV103InitialPassportRegistrationHTTPFailureIsRedactedAndFallsBack covers
// the first Passport registration failing before a playback identity exists.
// A sensitive synthetic response body must stay out of errors and diagnostics,
// while the existing catalog-identity route fallback remains available.
func TestV103InitialPassportRegistrationHTTPFailureIsRedactedAndFallsBack(t *testing.T) {
	const episodeID = "episode-initial-passport-registration-http-failure"
	const sentinel = "SENSITIVE-PASSPORT-REGISTRATION-BODY-DO-NOT-LOG-8246"
	now := time.Date(2026, 12, 5, 1, 0, 0, 0, time.UTC)
	profile := v103TestRegisteredProfile(t)
	stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
	if err != nil {
		t.Fatal(err)
	}
	store := &playbackMemoryStore{profile: cloneProfile(stored)}

	var registrationCalls int
	var catalogActivationCalls int
	var passportActivationCalls int
	var calls []string
	var routeCalls []string
	roundTrip := m2TestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		calls = append(calls, request.Method+" "+request.URL.Host+request.URL.Path)
		switch {
		case request.URL.Host == "device.invalid" && request.URL.Path == "/activate":
			catalogActivationCalls++
			return v103IdentityRouteHTTPResponse(request, http.StatusNoContent, nil), nil

		case request.URL.Host == "log5-applog-lq.fqnovel.com" && request.URL.Path == miniReelRegisterPath:
			registrationCalls++
			if request.Method != http.MethodPost {
				t.Errorf("Passport registration method = %s, want POST", request.Method)
			}
			return v103IdentityRouteHTTPResponse(
				request, http.StatusServiceUnavailable, []byte(sentinel),
			), nil

		case request.URL.Host == "log5-applog-lf.fqnovel.com" && request.URL.Path == miniReelActivationPath:
			passportActivationCalls++
			t.Errorf("Passport activation should not run after registration failed")
			return v103IdentityRouteHTTPResponse(request, http.StatusNoContent, nil), nil

		case request.URL.Path == v103PlaybackVideoTabPath ||
			request.URL.Path == v103PlaybackSinglePath ||
			request.URL.Path == v103PlaybackDynamicPath ||
			request.URL.Path == v103PlaybackMultiPath ||
			request.URL.Path == v103PlaybackLegacyPath:
			routeCalls = append(routeCalls, request.Method+" "+request.URL.Host+request.URL.Path)
			if got := request.URL.Query().Get("device_id"); got != profile.DeviceID {
				t.Errorf("route %s used device_id %q after Passport registration failed; want catalog identity %q",
					request.URL.Path, got, profile.DeviceID)
			}
			return v103IdentityRouteHTTPResponse(
				request, http.StatusNotFound, []byte("route unavailable"),
			), nil

		default:
			t.Errorf("unexpected request: %s %s", request.Method, request.URL)
			return v103IdentityRouteHTTPResponse(request, http.StatusNotFound, nil), nil
		}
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
	client.playbackIdentityProvider = passportMiniReelIdentityProvider{
		random: bytes.NewReader(bytes.Repeat([]byte{0x7d}, 106)),
	}

	resolution, resolveErr := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
	if resolveErr == nil {
		t.Fatal("ResolvePlayback unexpectedly succeeded after initial Passport registration returned HTTP 503")
	}
	if got := ErrorCodeOf(resolveErr); got != CodeProtocol {
		t.Fatalf("final error code = %q, want route fallback to finish with %q: %v",
			got, CodeProtocol, resolveErr)
	}
	if registrationCalls != 1 {
		t.Fatalf("Passport registration calls = %d, want one failed initial registration", registrationCalls)
	}
	if passportActivationCalls != 0 {
		t.Fatalf("Passport activation calls = %d, want zero after failed registration", passportActivationCalls)
	}
	if catalogActivationCalls != 1 {
		t.Fatalf("catalog activation calls = %d, want one", catalogActivationCalls)
	}
	if len(routeCalls) == 0 {
		t.Fatal("route fallback did not run after a recoverable initial Passport HTTP 503")
	}
	identityFailureRecorded := false
	for _, attempt := range resolution.Diagnostics.Attempts {
		if attempt.Stage != "identity" {
			continue
		}
		if attempt.HTTPStatus != http.StatusServiceUnavailable {
			t.Fatalf("initial identity HTTP status = %d, want 503: %+v",
				attempt.HTTPStatus, attempt)
		}
		if attempt.Failure != PlaybackFailureServer {
			t.Fatalf("initial identity failure kind = %q, want %q: %+v",
				attempt.Failure, PlaybackFailureServer, attempt)
		}
		identityFailureRecorded = true
	}
	if !identityFailureRecorded {
		t.Fatalf("initial Passport identity failure is missing from diagnostics: %+v",
			resolution.Diagnostics.Attempts)
	}
	diagnosticsJSON, err := json.Marshal(resolution.Diagnostics)
	if err != nil {
		t.Fatalf("marshal diagnostics: %v", err)
	}
	if strings.Contains(resolveErr.Error(), sentinel) ||
		strings.Contains(string(diagnosticsJSON), sentinel) ||
		strings.Contains(fmt.Sprint(resolution.Diagnostics.Attempts), sentinel) {
		t.Fatal("sensitive Passport registration response body leaked into error or diagnostics")
	}
	if resolution.Diagnostics.Requests != len(calls) ||
		resolution.Diagnostics.RequestBudget != 12 {
		t.Fatalf("request diagnostics = %d/%d for %d observed requests; want shared budget of 12",
			resolution.Diagnostics.Requests, resolution.Diagnostics.RequestBudget, len(calls))
	}
	if !bytes.Equal(store.profile.Data, stored.Data) {
		t.Fatal("failed initial Passport registration mutated catalog ProfileStore bytes")
	}
}
