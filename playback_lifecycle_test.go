package core

import (
	"context"
	"net/http"
	"sync"
	"testing"
	"time"
)

type playbackLifecycleRoundTripperFunc func(*http.Request) (*http.Response, error)

func (f playbackLifecycleRoundTripperFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

type blockingPlaybackParser struct {
	PlaybackProtocol
	started chan struct{}
	release chan struct{}
	once    sync.Once
}

func (p *blockingPlaybackParser) ParsePlaybackResponse(route PlaybackRoute, statusCode int, body []byte, episodeID string) (PlaybackCandidate, error) {
	p.once.Do(func() { close(p.started) })
	<-p.release
	return p.PlaybackProtocol.ParsePlaybackResponse(route, statusCode, body, episodeID)
}

func TestResolvePlaybackIsCanceledWhenClientClosesDuringProtocolParsing(t *testing.T) {
	now := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	episodeID := "episode-close-during-parse"
	baseProtocol := &playbackFixtureProtocol{
		candidates: map[PlaybackRoute]PlaybackCandidate{
			PlaybackRouteVideoTab: playbackCandidate(episodeID, playbackClearStream("720p", "h264", "close-parse")),
		},
		parseErrors: make(map[PlaybackRoute]error),
		unavailable: make(map[PlaybackRoute]bool),
	}
	protocol := &blockingPlaybackParser{
		PlaybackProtocol: baseProtocol,
		started:          make(chan struct{}),
		release:          make(chan struct{}),
	}
	server := newPlaybackFixtureServer()
	server.responses["/video_tab"] = playbackFixtureResponse{status: http.StatusOK, body: "fixture-response"}

	profile, err := NewAnonymousDeviceProfile(testDevice(), nil, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	profile.DeviceID = "fixture-device-id"
	profile.InstallID = "fixture-install-id"
	profile.RegisteredAt = now
	stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
	if err != nil {
		t.Fatal(err)
	}

	client, err := NewClient(Options{
		RoundTripper:          playbackLifecycleRoundTripperFunc(server.roundTrip),
		ProfileStore:          &playbackMemoryStore{profile: stored},
		Device:                testDevice(),
		DeviceProtocol:        &fixtureDeviceProtocol{origin: "https://fixture.invalid"},
		PlaybackProtocol:      protocol,
		Signer:                &fixtureSigner{},
		PlaybackRequestBudget: 8,
		RequestTimeout:        time.Second,
		Clock:                 func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	var releaseOnce sync.Once
	closeParse := func() { releaseOnce.Do(func() { close(protocol.release) }) }
	t.Cleanup(func() {
		closeParse()
		_ = client.Close()
	})

	type result struct {
		resolution PlaybackResolution
		err        error
	}
	done := make(chan result, 1)
	go func() {
		resolution, resolveErr := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
		done <- result{resolution: resolution, err: resolveErr}
	}()

	select {
	case <-protocol.started:
	case <-time.After(time.Second):
		t.Fatal("playback protocol parser did not start")
	}
	if err := client.Close(); err != nil {
		t.Fatalf("Client.Close: %v", err)
	}
	closeParse()

	select {
	case got := <-done:
		if got.err == nil || ErrorCodeOf(got.err) != CodeCanceled {
			t.Fatalf("ResolvePlayback error = %v, want CodeCanceled", got.err)
		}
		if got.resolution.Playback != nil {
			t.Fatal("ResolvePlayback published a result after Client.Close")
		}
	case <-time.After(time.Second):
		t.Fatal("ResolvePlayback did not finish after parser was released")
	}

	wantCalls := []string{"/activate", "/video_tab"}
	if got := server.callSnapshot(); len(got) != len(wantCalls) || got[0] != wantCalls[0] || got[1] != wantCalls[1] {
		t.Fatalf("network calls = %v, want %v", got, wantCalls)
	}
}
