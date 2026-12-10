package core

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/xiaobei206/beixiaoguo-core/internal/passport"
)

func TestV103DeviceDefaultOriginsSeparateRegistrationAndActivation(t *testing.T) {
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	profile := v103TestProfile(t)

	unregistered := profile
	unregistered.DeviceID, unregistered.InstallID = "", ""
	regReq, err := (V103DeviceProtocol{}).BuildRegistrationRequest(unregistered, now)
	if err != nil {
		t.Fatal(err)
	}
	_ = regReq.Body.Close()
	if regReq.URL.Host != "log5-applog-lq.fqnovel.com" {
		t.Fatalf("default register host = %q, want log5-applog-lq.fqnovel.com", regReq.URL.Host)
	}

	actReq, err := (V103DeviceProtocol{}).BuildActivationRequest(profile, now)
	if err != nil {
		t.Fatal(err)
	}
	if actReq.URL.Host != "log5-applog-lf.fqnovel.com" {
		t.Fatalf("default activation host = %q, want log5-applog-lf.fqnovel.com", actReq.URL.Host)
	}
}

func TestV103PlaybackV5SendsMatchingStubAndSynchronizedReqTicket(t *testing.T) {
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	profile := v103TestRegisteredProfile(t)
	stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
	if err != nil {
		t.Fatal(err)
	}
	successBody := v103IdentityRouteSuccessResponse(t, "episode-v5-headers")

	var checkedSingle bool
	var checkedVideoTab bool
	roundTrip := m2TestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		switch request.URL.Path {
		case "/activate":
			return v103IdentityRouteHTTPResponse(request, http.StatusNoContent, nil), nil
		case v103PlaybackVideoTabPath:
			checkedVideoTab = true
			if request.Header.Get("x-ss-stub") != "" {
				t.Errorf("bodyless video_tab must not send x-ss-stub: %q", request.Header.Get("x-ss-stub"))
			}
			tickets := request.Header.Values("X-Ss-Req-Ticket")
			rticket := request.URL.Query().Get("_rticket")
			if len(tickets) != 1 || tickets[0] != rticket {
				t.Errorf("video_tab x-ss-req-ticket=%v, want single value matching _rticket=%q", tickets, rticket)
			}
			return v103IdentityRouteHTTPResponse(request, http.StatusNotFound, nil), nil
		case v103PlaybackSinglePath:
			checkedSingle = true
			body, readErr := io.ReadAll(request.Body)
			if readErr != nil {
				t.Fatalf("read SingleV5 body: %v", readErr)
			}
			sum := md5.Sum(body)
			wantStub := strings.ToUpper(hex.EncodeToString(sum[:]))
			if got := request.Header.Get("x-ss-stub"); got != wantStub {
				t.Errorf("SingleV5 x-ss-stub = %q, want %q", got, wantStub)
			}
			tickets := request.Header.Values("X-Ss-Req-Ticket")
			rticket := request.URL.Query().Get("_rticket")
			if len(tickets) != 1 || tickets[0] != rticket {
				t.Errorf("SingleV5 x-ss-req-ticket=%v, want single value matching _rticket=%q", tickets, rticket)
			}
			return v103IdentityRouteHTTPResponse(request, http.StatusOK, successBody), nil
		default:
			t.Errorf("unexpected path %s", request.URL.Path)
			return v103IdentityRouteHTTPResponse(request, http.StatusNotFound, nil), nil
		}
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

	if _, err := client.ResolvePlayback(context.Background(), "episode-v5-headers", PlaybackOptions{}); err != nil {
		t.Fatalf("ResolvePlayback: %v", err)
	}
	if !checkedVideoTab || !checkedSingle {
		t.Fatalf("expected both video_tab (%v) and single_v5 (%v) checks to run", checkedVideoTab, checkedSingle)
	}
}

func TestMiniReelActivationTimeoutRemainsBestEffortAndDoesNotAbortPlayback(t *testing.T) {
	const episodeID = "episode-activation-timeout-best-effort"
	now := time.Date(2026, 12, 5, 13, 0, 0, 0, time.UTC)
	profile := v103TestRegisteredProfile(t)
	stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
	if err != nil {
		t.Fatal(err)
	}
	successBody := v103IdentityRouteSuccessResponse(t, episodeID)
	var activationHit, playbackHit bool

	roundTrip := m2TestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		switch {
		case request.URL.Host == "device.invalid" && request.URL.Path == "/activate":
			return v103IdentityRouteHTTPResponse(request, http.StatusNoContent, nil), nil
		case request.URL.Host == "log5-applog-lq.fqnovel.com" && request.URL.Path == miniReelRegisterPath:
			encoded, readErr := io.ReadAll(request.Body)
			if readErr != nil {
				t.Fatal(readErr)
			}
			resp, encErr := passport.EncryptTTData(
				[]byte(`{"code":0,"device_id_str":"7100000000012345","install_id_str":"7200000000012345","klink_egdi":"egdi-timeout"}`),
				encoded[6:38],
			)
			if encErr != nil {
				t.Fatal(encErr)
			}
			return v103IdentityRouteHTTPResponse(request, http.StatusOK, resp), nil
		case request.URL.Host == "log5-applog-lf.fqnovel.com" && request.URL.Path == miniReelActivationPath:
			activationHit = true
			<-request.Context().Done()
			return nil, request.Context().Err()
		case request.URL.Path == v103PlaybackVideoTabPath:
			playbackHit = true
			if got := request.URL.Query().Get("device_id"); got != "7100000000012345" {
				t.Errorf("playback did not use newly registered MiniReel identity: got %q", got)
			}
			return v103IdentityRouteHTTPResponse(request, http.StatusOK, successBody), nil
		default:
			t.Errorf("unexpected request: %s %s", request.Method, request.URL)
			return v103IdentityRouteHTTPResponse(request, http.StatusNotFound, nil), nil
		}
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
	client.playbackIdentityProvider = passportMiniReelIdentityProvider{
		random:            bytes.NewReader(bytes.Repeat([]byte{0x33}, 128)),
		activationTimeout: 40 * time.Millisecond,
	}

	resolution, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
	if err != nil {
		t.Fatalf("activation timeout aborted playback: %v (attempts=%+v)", err, resolution.Diagnostics.Attempts)
	}
	if !activationHit || !playbackHit {
		t.Fatalf("expected activation (%v) and playback (%v) to run", activationHit, playbackHit)
	}
	if resolution.Selection.Stream.URL != "https://media.invalid/"+episodeID+".mp4" {
		t.Fatalf("unexpected selected stream: %+v", resolution.Selection.Stream)
	}
}
