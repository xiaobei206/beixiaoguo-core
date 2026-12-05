package core

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type playbackProfileResetDeviceProtocol struct {
	origin string
}

func (p playbackProfileResetDeviceProtocol) BuildRegistrationRequest(_ DeviceProfile, _ time.Time) (*http.Request, error) {
	return http.NewRequest(http.MethodPost, p.origin+"/register", strings.NewReader("{}"))
}

func (p playbackProfileResetDeviceProtocol) ParseRegistrationResponse(status int, body []byte) (RegistrationResult, error) {
	if status < 200 || status >= 300 {
		return RegistrationResult{}, errors.New("unexpected registration status")
	}
	var response struct {
		DeviceID  string `json:"device_id_str"`
		InstallID string `json:"install_id_str"`
		KlinkEGDI string `json:"klink_egdi"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return RegistrationResult{}, err
	}
	return RegistrationResult{DeviceID: response.DeviceID, InstallID: response.InstallID, KlinkEGDI: response.KlinkEGDI}, nil
}

func (p playbackProfileResetDeviceProtocol) BuildActivationRequest(_ DeviceProfile, _ time.Time) (*http.Request, error) {
	return http.NewRequest(http.MethodGet, p.origin+"/activate", nil)
}

func TestPlaybackRetriesOnceAfterAtomicSharedProfileReplacement(t *testing.T) {
	const episodeID = "episode-profile-reset-success"
	profile, err := v103TestRegisteredProfile(t)
	if err != nil {
		t.Fatal(err)
	}
	stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
	if err != nil {
		t.Fatal(err)
	}
	store := &playbackMemoryStore{profile: cloneProfile(stored)}
	now := time.Date(2026, 12, 5, 18, 0, 0, 0, time.UTC)
	var registrations, activations, playbackCalls int
	successBody := v103IdentityRouteSuccessResponse(t, episodeID)

	roundTrip := m2TestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		status := http.StatusOK
		var body []byte
		switch request.URL.Path {
		case "/register":
			registrations++
			body = []byte(`{"device_id_str":"7100000000000099","install_id_str":"7200000000000088","klink_egdi":"fresh-egdi"}`)
		case "/activate":
			activations++
			status = http.StatusNoContent
		case v103PlaybackVideoTabPath:
			playbackCalls++
			if playbackCalls <= 2 {
				body = []byte(`{"code":110001,"data":{}}`)
			} else {
				body = successBody
			}
		default:
			status = http.StatusNotFound
			body = []byte("unexpected path")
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
		ProfileStore:     store,
		Device:           testDevice(),
		DeviceProtocol:   playbackProfileResetDeviceProtocol{origin: "https://device.invalid"},
		PlaybackProtocol: V103PlaybackProtocol{APIOrigin: "https://fixture.invalid"},
		Signer:           NewV103Signer(),
		RequestTimeout:   2 * time.Second,
		Clock:            func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	identities := []playbackIdentity{
		{DeviceID: "identity-old", InstallID: "install-old", CDID: "cdid-old", OpenUDID: "open-old", ClientUDID: "client-old"},
		{DeviceID: "identity-refreshed", InstallID: "install-refreshed", CDID: "cdid-refreshed", OpenUDID: "open-refreshed", ClientUDID: "client-refreshed"},
		{DeviceID: "identity-after-profile-reset", InstallID: "install-after-profile-reset", CDID: "cdid-after-profile-reset", OpenUDID: "open-after-profile-reset", ClientUDID: "client-after-profile-reset"},
	}
	providerCalls := 0
	client.playbackIdentityProvider = playbackIdentityProviderFunc(func(_ time.Time, _ DeviceDescriptor, _ playbackIdentityExchange) (playbackIdentity, error) {
		if providerCalls >= len(identities) {
			t.Fatalf("playback identity provider called too often: %d", providerCalls+1)
		}
		identity := identities[providerCalls]
		providerCalls++
		return identity, nil
	})

	resolution, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
	if err != nil {
		t.Fatalf("ResolvePlayback after profile recovery: %v; diagnostics=%+v", err, resolution.Diagnostics)
	}
	if resolution.Selection.Stream.URL != "https://media.invalid/"+episodeID+".mp4" {
		t.Fatalf("selected stream URL = %q", resolution.Selection.Stream.URL)
	}
	if resolution.Diagnostics.SelectedRoute != PlaybackRouteVideoTab {
		t.Fatalf("selected route = %q, want video_tab", resolution.Diagnostics.SelectedRoute)
	}
	if registrations != 1 {
		t.Fatalf("replacement registration calls=%d, want one", registrations)
	}
	if activations != 2 {
		t.Fatalf("activation calls=%d, want old + replacement identity activation", activations)
	}
	if playbackCalls != 3 {
		t.Fatalf("playback requests=%d, want two failures followed by success", playbackCalls)
	}
	if providerCalls != 3 {
		t.Fatalf("playback identity refresh calls=%d, want initial + route refresh + post-reset identity", providerCalls)
	}
	profileAfter, err := client.loadDeviceProfile(context.Background())
	if err != nil {
		t.Fatalf("load replacement profile: %v", err)
	}
	if profileAfter.DeviceID != "7100000000000099" || profileAfter.InstallID != "7200000000000088" {
		t.Fatalf("persisted profile identity = %s/%s", profileAfter.DeviceID, profileAfter.InstallID)
	}
	if resolution.Diagnostics.Requests != registrations+activations+playbackCalls {
		t.Fatalf("request diagnostics=%d, observed exchanges=%d; attempts=%+v",
			resolution.Diagnostics.Requests, registrations+activations+playbackCalls, resolution.Diagnostics.Attempts)
	}
	if resolution.Diagnostics.Requests > resolution.Diagnostics.RequestBudget {
		t.Fatalf("request budget exceeded: %+v", resolution.Diagnostics)
	}
	resetSuccesses := 0
	for _, attempt := range resolution.Diagnostics.Attempts {
		if attempt.Stage == "profile_reset" && attempt.Failure == PlaybackFailureNone {
			resetSuccesses++
		}
	}
	if resetSuccesses != 1 {
		t.Fatalf("successful profile-reset diagnostics=%d, attempts=%+v", resetSuccesses, resolution.Diagnostics.Attempts)
	}
}

func TestPlaybackProfileReplacementRecoveryIsBoundedToOnePass(t *testing.T) {
	const episodeID = "episode-profile-reset-bounded"
	profile, err := v103TestRegisteredProfile(t)
	if err != nil {
		t.Fatal(err)
	}
	stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
	if err != nil {
		t.Fatal(err)
	}
	store := &playbackMemoryStore{profile: cloneProfile(stored)}
	now := time.Date(2026, 12, 5, 18, 30, 0, 0, time.UTC)
	var registrations, activations, playbackCalls int

	roundTrip := m2TestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		status := http.StatusOK
		var body []byte
		switch request.URL.Path {
		case "/register":
			registrations++
			body = []byte(`{"device_id_str":"7100000000000099","install_id_str":"7200000000000088","klink_egdi":"fresh-egdi"}`)
		case "/activate":
			activations++
			status = http.StatusNoContent
		case v103PlaybackVideoTabPath:
			playbackCalls++
			body = []byte(`{"code":110001,"data":{}}`)
		default:
			status = http.StatusNotFound
			body = []byte("unexpected path")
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
		ProfileStore:     store,
		Device:           testDevice(),
		DeviceProtocol:   playbackProfileResetDeviceProtocol{origin: "https://device.invalid"},
		PlaybackProtocol: V103PlaybackProtocol{APIOrigin: "https://fixture.invalid"},
		Signer:           NewV103Signer(),
		RequestTimeout:   2 * time.Second,
		Clock:            func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	providerCalls := 0
	client.playbackIdentityProvider = playbackIdentityProviderFunc(func(_ time.Time, _ DeviceDescriptor, _ playbackIdentityExchange) (playbackIdentity, error) {
		providerCalls++
		return playbackIdentity{
			DeviceID: "identity-" + strings.Repeat("x", providerCalls),
			InstallID: "install-" + strings.Repeat("x", providerCalls),
			CDID: "cdid-" + strings.Repeat("x", providerCalls),
			OpenUDID: "open-" + strings.Repeat("x", providerCalls),
			ClientUDID: "client-" + strings.Repeat("x", providerCalls),
		}, nil
	})

	resolution, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
	if err == nil || ErrorCodeOf(err) != CodeDeviceRejected {
		t.Fatalf("ResolvePlayback error=%v, want CodeDeviceRejected after one recovery; diagnostics=%+v", err, resolution.Diagnostics)
	}
	if registrations != 1 {
		t.Fatalf("replacement registrations=%d, want exactly one bounded replacement", registrations)
	}
	if activations != 2 {
		t.Fatalf("activation calls=%d, want original and replacement profile activation", activations)
	}
	if playbackCalls != 4 {
		t.Fatalf("playback requests=%d, want two failures on each profile generation", playbackCalls)
	}
	if providerCalls != 4 {
		t.Fatalf("identity refresh calls=%d, want two per playback pass", providerCalls)
	}
	if resolution.Diagnostics.Requests != registrations+activations+playbackCalls {
		t.Fatalf("request diagnostics=%d, observed exchanges=%d", resolution.Diagnostics.Requests, registrations+activations+playbackCalls)
	}
	if resolution.Diagnostics.Requests > resolution.Diagnostics.RequestBudget {
		t.Fatalf("request budget exceeded: %+v", resolution.Diagnostics)
	}
}
