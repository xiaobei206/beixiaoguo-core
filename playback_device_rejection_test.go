package core

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"testing"
	"time"
)

type deviceRejectionPlaybackIdentityProvider struct {
	calls *int
}

func (p deviceRejectionPlaybackIdentityProvider) RefreshPlaybackIdentity(_ time.Time, _ DeviceDescriptor, _ playbackIdentityExchange) (playbackIdentity, error) {
	*p.calls = *p.calls + 1
	return playbackIdentity{
		DeviceID:   "passport-device",
		InstallID:  "passport-install",
		CDID:       "passport-cdid",
		OpenUDID:   "passport-openudid",
		ClientUDID: "passport-client",
	}, nil
}

func TestPlaybackReplacesDirectlyRejectedDeviceWithoutMiniReelRefresh(t *testing.T) {
	const episodeID = "episode-direct-device-rejection"
	profile := v103TestRegisteredProfile(t)
	stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
	if err != nil {
		t.Fatal(err)
	}
	store := &playbackMemoryStore{profile: cloneProfile(stored)}
	protocol := &playbackFixtureProtocol{
		candidates: map[PlaybackRoute]PlaybackCandidate{
			PlaybackRouteLegacy: playbackCandidate(episodeID, playbackClearStream("720p", "h264", "recovered")),
		},
		parseErrors: make(map[PlaybackRoute]error),
		unavailable: make(map[PlaybackRoute]bool),
		routeAttempts: map[PlaybackRoute]int{
			PlaybackRouteSingleV5:       0,
			PlaybackRouteMultiV5:        0,
			PlaybackRouteVideoTab:       0,
			playbackRouteDynamicV5:      0,
			playbackRouteNoSceneMultiV5: 0,
			PlaybackRouteLegacy:         1,
		},
	}
	registrations, activations, playbackCalls := 0, 0, 0
	roundTrip := m2TestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		status := http.StatusOK
		var body []byte
		switch request.URL.Path {
		case "/register":
			registrations++
			body = []byte(`{"device_id_str":"7100000000000999","install_id_str":"7200000000000999"}`)
		case "/activate":
			activations++
			status = http.StatusNoContent
		case "/legacy":
			playbackCalls++
			if playbackCalls == 1 {
				body = []byte(`{"BaseResp":{"StatusCode":263175}}`)
			} else {
				body = []byte("valid playback fixture")
			}
		default:
			status = http.StatusNotFound
		}
		return &http.Response{
			StatusCode: status,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(bytes.NewReader(body)),
			Request:    request,
		}, nil
	})

	identityCalls := 0
	client, err := NewClient(Options{
		RoundTripper:          roundTrip,
		ProfileStore:          store,
		Device:                testDevice(),
		DeviceProtocol:        playbackProfileResetDeviceProtocol{origin: "https://device.invalid"},
		PlaybackProtocol:      protocol,
		PlaybackRequestBudget: defaultPlaybackRequestBudget,
		Clock:                 func() time.Time { return time.Date(2026, 12, 5, 18, 45, 0, 0, time.UTC) },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	client.playbackIdentityProvider = deviceRejectionPlaybackIdentityProvider{calls: &identityCalls}

	resolution, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
	if err != nil {
		t.Fatalf("ResolvePlayback after direct device rejection: %v; diagnostics=%+v", err, resolution.Diagnostics)
	}
	if resolution.Selection.Stream.URL != "https://media.invalid/recovered.mp4" {
		t.Fatalf("selected stream = %#v", resolution.Selection.Stream)
	}
	if identityCalls != 2 {
		t.Fatalf("MiniReel identity provider calls=%d, want initial identity and post-profile-replacement identity only", identityCalls)
	}
	if registrations != 1 || activations != 2 || playbackCalls != 2 {
		t.Fatalf("direct recovery calls: registrations=%d activations=%d playback=%d",
			registrations, activations, playbackCalls)
	}
	if resolution.Diagnostics.Requests != registrations+activations+playbackCalls {
		t.Fatalf("diagnostic requests=%d, observed requests=%d", resolution.Diagnostics.Requests, registrations+activations+playbackCalls)
	}
	persisted, err := store.Load(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	reloaded, err := decodeDeviceProfile(persisted, defaultMaxProfileBytes)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.DeviceID != "7100000000000999" || reloaded.InstallID != "7200000000000999" {
		t.Fatalf("persisted identity was not replaced: %s/%s", reloaded.DeviceID, reloaded.InstallID)
	}
}
