package core

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

type playbackMemoryStore struct {
	mu      sync.Mutex
	profile Profile
	loadErr error
	saveErr error
}

func (s *playbackMemoryStore) Load(ctx context.Context) (Profile, error) {
	if err := ctx.Err(); err != nil {
		return Profile{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.loadErr != nil {
		return Profile{}, s.loadErr
	}
	if s.profile.Data == nil {
		return Profile{}, ErrProfileNotFound
	}
	return cloneProfile(s.profile), nil
}

func (s *playbackMemoryStore) Save(ctx context.Context, profile Profile) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.saveErr != nil {
		return s.saveErr
	}
	s.profile = cloneProfile(profile)
	return nil
}

func (s *playbackMemoryStore) Delete(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.profile = Profile{}
	return nil
}

type playbackFixtureResponse struct {
	status int
	body   string
}

type playbackFixtureProtocol struct {
	mu                   sync.Mutex
	candidates           map[PlaybackRoute]PlaybackCandidate
	parseErrors          map[PlaybackRoute]error
	unavailable          map[PlaybackRoute]bool
	fallbackUnavailable  map[int]bool
	fallbackCandidate    PlaybackCandidate
	fallbackParseError   error
	fallbackVariants     []string
	routeAttempts        map[PlaybackRoute]int
	hostOverride         map[PlaybackRoute]string
	fallbackHostOverride string
}

func (p *playbackFixtureProtocol) MaxRouteAttempts(route PlaybackRoute) int {
	if configured, ok := p.routeAttempts[route]; ok {
		return configured
	}
	if route == PlaybackRouteLegacy || route == playbackRouteDynamicV5 || route == playbackRouteNoSceneMultiV5 {
		return 1
	}
	return 2
}

func (p *playbackFixtureProtocol) BuildPlaybackRequest(route PlaybackRoute, _ string, attempt int, _ DeviceProfile, _ time.Time) (PlaybackRequest, error) {
	method := playbackExpectedMethod(route)
	body := io.Reader(nil)
	if method == http.MethodPost {
		body = strings.NewReader("fixture-playback")
	}
	path := "/" + string(route)
	if route == PlaybackRouteVideoTab && attempt == 2 {
		path = "/video_tab_alt"
	}
	request, err := http.NewRequest(method, "https://fixture.invalid"+path, body)
	if err != nil {
		return PlaybackRequest{}, err
	}
	playbackRequest := PlaybackRequest{Request: request, Signing: playbackExpectedSigning(route)}
	if route == PlaybackRouteVideoTab {
		playbackRequest.SigningBody = []byte{}
		playbackRequest.OverrideSigningBody = true
	}
	if host := p.hostOverride[route]; host != "" {
		request.Host = host
	}
	return playbackRequest, nil
}

func (p *playbackFixtureProtocol) ParsePlaybackResponse(route PlaybackRoute, _ int, _ []byte, _ string) (PlaybackCandidate, error) {
	candidate, ok := p.candidates[route]
	if err := p.parseErrors[route]; err != nil {
		return candidate, err
	}
	if !ok {
		return PlaybackCandidate{}, errors.New("fixture candidate is missing")
	}
	return candidate, nil
}

func (p *playbackFixtureProtocol) BuildFallbackRequest(_ PlaybackRoute, fallbackURL string, _ DeviceProfile, _ time.Time) (PlaybackRequest, error) {
	request, err := http.NewRequest(http.MethodGet, fallbackURL, nil)
	if err != nil {
		return PlaybackRequest{}, err
	}
	p.mu.Lock()
	p.fallbackVariants = append(p.fallbackVariants, request.URL.RawQuery)
	p.mu.Unlock()
	if p.fallbackHostOverride != "" {
		request.Host = p.fallbackHostOverride
	}
	return PlaybackRequest{Request: request, Signing: PlaybackSigningPreSigned}, nil
}

func (p *playbackFixtureProtocol) ParseFallbackResponse(_ PlaybackRoute, _ int, _ []byte, _ string) (PlaybackCandidate, error) {
	if p.fallbackParseError != nil {
		return PlaybackCandidate{}, p.fallbackParseError
	}
	return p.fallbackCandidate, nil
}

func (p *playbackFixtureProtocol) IsRouteUnavailable(route PlaybackRoute, _ int) bool {
	return p.unavailable[route]
}

func (p *playbackFixtureProtocol) IsFallbackVariantUnavailable(statusCode int) bool {
	return p.fallbackUnavailable[statusCode]
}

type playbackFixtureServer struct {
	mu         sync.Mutex
	calls      []string
	responses  map[string]playbackFixtureResponse
	activation playbackFixtureResponse
	fallback   playbackFixtureResponse
	block      map[string]bool
	cancel     map[string]context.CancelFunc
}

func (s *playbackFixtureServer) roundTrip(request *http.Request) (*http.Response, error) {
	path := request.URL.Path
	isFallback := request.URL.Host == "play.fqnovel.com"
	if isFallback {
		path = "/fallback"
	}
	s.mu.Lock()
	s.calls = append(s.calls, path)
	shouldBlock := s.block[path]
	cancel := s.cancel[path]
	response, ok := s.responses[path]
	fallback := s.fallback
	s.mu.Unlock()

	if shouldBlock {
		<-request.Context().Done()
		return nil, request.Context().Err()
	}
	if cancel != nil {
		cancel()
		return nil, request.Context().Err()
	}
	if path == "/activate" {
		if s.activation.status == 0 {
			s.activation = playbackFixtureResponse{status: http.StatusOK}
		}
		return playbackResponse(request, s.activation.status, s.activation.body), nil
	}
	if isFallback {
		if fallback.status == 0 {
			fallback = playbackFixtureResponse{status: http.StatusOK, body: "fixture-fallback"}
		}
		return playbackResponse(request, fallback.status, fallback.body), nil
	}
	if !ok {
		response = playbackFixtureResponse{status: http.StatusOK, body: ""}
	}
	return playbackResponse(request, response.status, response.body), nil
}

func playbackResponse(request *http.Request, status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    request,
	}
}

func (s *playbackFixtureServer) callSnapshot() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.calls...)
}

func newPlaybackFixtureClient(
	t *testing.T,
	protocol *playbackFixtureProtocol,
	server *playbackFixtureServer,
	budget int,
	timeout time.Duration,
	signers ...Signer,
) *Client {
	t.Helper()
	now := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)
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
	store := &playbackMemoryStore{profile: stored}
	deviceProtocol := &fixtureDeviceProtocol{origin: "https://fixture.invalid"}
	signer := Signer(&fixtureSigner{})
	if len(signers) > 0 && signers[0] != nil {
		signer = signers[0]
	}
	return newPlaybackFixtureClientWithDependencies(t, protocol, server, budget, timeout, store, deviceProtocol, signer)
}

func newPlaybackFixtureClientWithDependencies(
	t *testing.T,
	protocol *playbackFixtureProtocol,
	server *playbackFixtureServer,
	budget int,
	timeout time.Duration,
	store ProfileStore,
	deviceProtocol DeviceProtocol,
	signer Signer,
) *Client {
	t.Helper()
	now := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)
	client, err := NewClient(Options{
		RoundTripper:          m2TestRoundTripperFunc(server.roundTrip),
		ProfileStore:          store,
		Device:                testDevice(),
		DeviceProtocol:        deviceProtocol,
		PlaybackProtocol:      protocol,
		Signer:                signer,
		PlaybackRequestBudget: budget,
		RequestTimeout:        timeout,
		Clock:                 func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	return client
}

func newPlaybackFixtureServer() *playbackFixtureServer {
	return &playbackFixtureServer{
		responses: make(map[string]playbackFixtureResponse),
		block:     make(map[string]bool),
		cancel:    make(map[string]context.CancelFunc),
	}
}

func playbackKey(t *testing.T, label string) PlaybackKeyMaterial {
	t.Helper()
	key, err := NewPlaybackKeyMaterial(base64.StdEncoding.EncodeToString([]byte("wrapped-key-envelope-" + label)))
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func playbackClearStream(quality, codec, suffix string) PlaybackStreamCandidate {
	return PlaybackStreamCandidate{
		Definition: quality,
		Quality:    "normal",
		Codec:      codec,
		Width:      1280,
		Height:     720,
		Bitrate:    900_000,
		URL:        "https://media.invalid/" + suffix + ".mp4",
	}
}

func playbackProtectedStream(quality, codec, suffix string, key PlaybackKeyMaterial) PlaybackStreamCandidate {
	stream := playbackClearStream(quality, codec, suffix)
	stream.Protected = true
	stream.Encryption = "cenc-aes-ctr"
	stream.KeyMaterial = key
	return stream
}

func playbackCandidate(episodeID string, streams ...PlaybackStreamCandidate) PlaybackCandidate {
	return PlaybackCandidate{EpisodeID: episodeID, VideoID: "video-fixture", MediaType: "video", Streams: streams}
}

func TestPlaybackRoutesKeepV103OrderAndStopOnFirstSuccess(t *testing.T) {
	routes := []PlaybackRoute{
		PlaybackRouteVideoTab, PlaybackRouteSingleV5, playbackRouteDynamicV5, PlaybackRouteMultiV5, playbackRouteNoSceneMultiV5, PlaybackRouteLegacy,
	}
	for selectedIndex, selected := range routes {
		t.Run(string(selected), func(t *testing.T) {
			episodeID := "episode-fixture"
			protocol := &playbackFixtureProtocol{
				candidates: map[PlaybackRoute]PlaybackCandidate{
					selected: playbackCandidate(episodeID, playbackClearStream("720p", "h264", "selected")),
				},
				parseErrors: make(map[PlaybackRoute]error),
				unavailable: make(map[PlaybackRoute]bool),
			}
			server := newPlaybackFixtureServer()
			server.responses["/"+string(selected)] = playbackFixtureResponse{status: http.StatusOK, body: "valid"}
			client := newPlaybackFixtureClient(t, protocol, server, 0, time.Second)

			resolution, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
			if err != nil {
				t.Fatal(err)
			}
			if resolution.Diagnostics.SelectedRoute != selected {
				t.Fatalf("selected route = %q, want %q", resolution.Diagnostics.SelectedRoute, selected)
			}
			want := []string{"/activate"}
			for i := 0; i <= selectedIndex; i++ {
				want = append(want, "/"+string(routes[i]))
				if i < selectedIndex && (routes[i] == PlaybackRouteSingleV5 || routes[i] == PlaybackRouteMultiV5) {
					want = append(want, "/"+string(routes[i]))
				} else if i < selectedIndex && routes[i] == PlaybackRouteVideoTab {
					want = append(want, "/video_tab_alt")
				}
			}
			got := server.callSnapshot()
			if fmt.Sprint(got) != fmt.Sprint(want) {
				t.Fatalf("route calls = %v, want %v", got, want)
			}
			if resolution.Diagnostics.RequestBudget != defaultPlaybackRequestBudget {
				t.Fatalf("playback request budget = %d", resolution.Diagnostics.RequestBudget)
			}
		})
	}
}

func TestPlaybackDynamicRouteFollowsVideoTabAndSingleBeforeMultiLegacy(t *testing.T) {
	episodeID := "episode-dynamic-route"
	protocol := &playbackFixtureProtocol{
		candidates: map[PlaybackRoute]PlaybackCandidate{
			playbackRouteDynamicV5: playbackCandidate(episodeID, playbackClearStream("1080p", "h264", "dynamic")),
		},
		parseErrors: make(map[PlaybackRoute]error),
		unavailable: map[PlaybackRoute]bool{
			PlaybackRouteVideoTab: true,
			PlaybackRouteSingleV5: true,
		},
	}
	server := newPlaybackFixtureServer()
	server.responses["/video_tab"] = playbackFixtureResponse{status: http.StatusNotFound, body: "unsupported"}
	server.responses["/video_tab_alt"] = playbackFixtureResponse{status: http.StatusNotFound, body: "unsupported"}
	server.responses["/single_v5"] = playbackFixtureResponse{status: http.StatusNotFound, body: "unsupported"}
	server.responses["/dynamic_v5"] = playbackFixtureResponse{status: http.StatusOK, body: "dynamic"}
	client := newPlaybackFixtureClient(t, protocol, server, 0, time.Second)

	resolution, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if resolution.Diagnostics.SelectedRoute != playbackRouteDynamicV5 {
		t.Fatalf("selected route = %q, want Dynamic", resolution.Diagnostics.SelectedRoute)
	}
	want := []string{"/activate", "/video_tab", "/video_tab_alt", "/single_v5", "/dynamic_v5"}
	if got := server.callSnapshot(); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("route sequence = %v, want %v", got, want)
	}
}

func TestPlaybackResolverSkipsInapplicableNoSceneMultiRoute(t *testing.T) {
	episodeID := "episode-no-scene-skip"
	protocol := &playbackFixtureProtocol{
		candidates: map[PlaybackRoute]PlaybackCandidate{
			PlaybackRouteLegacy: playbackCandidate(episodeID, playbackClearStream("720p", "h264", "legacy")),
		},
		parseErrors: make(map[PlaybackRoute]error),
		unavailable: map[PlaybackRoute]bool{
			PlaybackRouteVideoTab:  true,
			PlaybackRouteSingleV5:  true,
			playbackRouteDynamicV5: true,
			PlaybackRouteMultiV5:   true,
		},
		routeAttempts: map[PlaybackRoute]int{
			playbackRouteNoSceneMultiV5: 0,
		},
	}
	server := newPlaybackFixtureServer()
	for _, path := range []string{"/video_tab", "/video_tab_alt", "/single_v5", "/dynamic_v5", "/multi_v5"} {
		server.responses[path] = playbackFixtureResponse{status: http.StatusNotFound, body: "route unavailable"}
	}
	server.responses["/legacy"] = playbackFixtureResponse{status: http.StatusOK, body: "legacy"}
	client := newPlaybackFixtureClient(t, protocol, server, 0, time.Second)

	resolution, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if resolution.Diagnostics.SelectedRoute != PlaybackRouteLegacy {
		t.Fatalf("selected route = %q, want Legacy", resolution.Diagnostics.SelectedRoute)
	}
	for _, path := range server.callSnapshot() {
		if path == "/no_scene_multi_v5" {
			t.Fatalf("inapplicable no-scene route was requested: %v", server.callSnapshot())
		}
	}
}

func TestPlaybackNoSceneMultiSkippedWhenSharedEndpointIsUnavailable(t *testing.T) {
	episodeID := "episode-no-scene-endpoint-absent"
	protocol := &playbackFixtureProtocol{
		candidates: map[PlaybackRoute]PlaybackCandidate{
			PlaybackRouteLegacy: playbackCandidate(episodeID, playbackClearStream("720p", "h264", "legacy")),
		},
		parseErrors: make(map[PlaybackRoute]error),
		unavailable: map[PlaybackRoute]bool{
			PlaybackRouteVideoTab:  true,
			PlaybackRouteSingleV5:  true,
			playbackRouteDynamicV5: true,
			PlaybackRouteMultiV5:   true,
		},
	}
	server := newPlaybackFixtureServer()
	for _, path := range []string{"/video_tab", "/video_tab_alt", "/single_v5", "/dynamic_v5", "/multi_v5"} {
		server.responses[path] = playbackFixtureResponse{status: http.StatusNotFound, body: "endpoint unavailable"}
	}
	server.responses["/legacy"] = playbackFixtureResponse{status: http.StatusOK, body: "legacy"}
	client := newPlaybackFixtureClient(t, protocol, server, 0, time.Second)

	resolution, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if resolution.Diagnostics.SelectedRoute != PlaybackRouteLegacy {
		t.Fatalf("selected route = %q, want Legacy", resolution.Diagnostics.SelectedRoute)
	}
	want := []string{"/activate", "/video_tab", "/video_tab_alt", "/single_v5", "/dynamic_v5", "/multi_v5", "/legacy"}
	if got := server.callSnapshot(); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("same unavailable multi-model endpoint was retried: got %v, want %v", got, want)
	}
}

func TestPlaybackValidPrimaryDoesNotCallFallbackAPI(t *testing.T) {
	episodeID := "episode-no-extra-fallback"
	candidate := playbackCandidate(episodeID, playbackClearStream("720p", "h264", "primary"))
	candidate.FallbackAPI = "https://play.fqnovel.com/api?token=must-not-be-requested"
	protocol := &playbackFixtureProtocol{
		candidates:  map[PlaybackRoute]PlaybackCandidate{PlaybackRouteSingleV5: candidate},
		parseErrors: make(map[PlaybackRoute]error),
		unavailable: make(map[PlaybackRoute]bool),
	}
	server := newPlaybackFixtureServer()
	server.responses["/single_v5"] = playbackFixtureResponse{status: http.StatusOK, body: "valid"}
	client := newPlaybackFixtureClient(t, protocol, server, 0, time.Second)

	resolution, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if resolution.Diagnostics.FallbackUsed {
		t.Fatal("fallback_api was called despite a valid primary stream")
	}
	for _, path := range server.callSnapshot() {
		if path == "/fallback" {
			t.Fatal("fallback_api request was sent")
		}
	}
}

func TestPlaybackFallbackStopsAfterFirstUsableVariantAndReplacesModel(t *testing.T) {
	episodeID := "episode-fallback"
	primaryKey := playbackKey(t, "primary")
	fallbackKey := playbackKey(t, "fallback")
	primary := playbackCandidate(episodeID, playbackProtectedStream("720p", "bytevc2", "primary", primaryKey))
	primary.FallbackAPI = "https://play.fqnovel.com/api?token=do-not-log-this"
	alternate := playbackCandidate(episodeID, playbackProtectedStream("720p", "h264", "alternate", fallbackKey))
	protocol := &playbackFixtureProtocol{
		candidates:        map[PlaybackRoute]PlaybackCandidate{PlaybackRouteSingleV5: primary},
		parseErrors:       make(map[PlaybackRoute]error),
		unavailable:       make(map[PlaybackRoute]bool),
		fallbackCandidate: alternate,
	}
	server := newPlaybackFixtureServer()
	server.responses["/single_v5"] = playbackFixtureResponse{status: http.StatusOK, body: "primary"}
	client := newPlaybackFixtureClient(t, protocol, server, 0, time.Second)

	resolution, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{
		Capabilities: PlaybackCapabilities{SupportedCodecs: []string{"h264"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !resolution.Diagnostics.FallbackUsed || resolution.Diagnostics.SelectedRoute != PlaybackRouteSingleV5 {
		t.Fatalf("diagnostics = %+v", resolution.Diagnostics)
	}
	if len(resolution.Playback.Streams) != 1 || resolution.Playback.Streams[0].URL != "https://media.invalid/alternate.mp4" {
		t.Fatalf("fallback candidate was not used as a separate model: %+v", resolution.Playback.Streams)
	}
	selectedKey, ok := resolution.Selection.KeyMaterial()
	if !ok || selectedKey.Encoded() != fallbackKey.Encoded() {
		t.Fatal("selected stream is not associated with the fallback response KeyMaterial")
	}
	protocol.mu.Lock()
	variants := append([]string(nil), protocol.fallbackVariants...)
	protocol.mu.Unlock()
	if len(variants) != 1 || !strings.HasSuffix(variants[0], playbackFallbackVariants[0]) ||
		!strings.Contains(variants[0], "token=do-not-log-this") {
		t.Fatalf("fallback URL query = %v; signed query must be retained with only first codec variant", variants)
	}
	encoded, err := json.Marshal(resolution)
	if err != nil {
		t.Fatal(err)
	}
	serialized := string(encoded) + fmt.Sprint(resolution.Diagnostics) +
		fmt.Sprintf("%+v %#v", resolution, resolution)
	for _, secret := range []string{"do-not-log-this", primaryKey.Encoded(), fallbackKey.Encoded()} {
		if strings.Contains(serialized, secret) {
			t.Fatalf("diagnostic/result leaked a sensitive value")
		}
	}
}

func TestPlaybackInvalidFallbackCandidateDoesNotLeakKeyMaterialIntoLaterRoute(t *testing.T) {
	episodeID := "episode-fallback-key-isolation"
	primaryKey := playbackKey(t, "primary-key-context")
	laterRouteKey := playbackKey(t, "later-route-key-context")
	primary := playbackCandidate(episodeID, playbackProtectedStream("720p", "bytevc2", "primary", primaryKey))
	primary.FallbackAPI = "https://play.fqnovel.com/api?token=private"
	// The fallback parser returns a structurally invalid protected stream. It
	// must be rejected as one candidate, not partially merged into a later route.
	invalidFallback := playbackCandidate(episodeID,
		playbackProtectedStream("1080p", "h264", "invalid-fallback", PlaybackKeyMaterial{}))
	later := playbackCandidate(episodeID,
		playbackProtectedStream("720p", "h264", "later-route", laterRouteKey))
	protocol := &playbackFixtureProtocol{
		candidates: map[PlaybackRoute]PlaybackCandidate{
			PlaybackRouteSingleV5:  primary,
			playbackRouteDynamicV5: later,
		},
		parseErrors:       make(map[PlaybackRoute]error),
		unavailable:       make(map[PlaybackRoute]bool),
		fallbackCandidate: invalidFallback,
	}
	server := newPlaybackFixtureServer()
	server.responses["/single_v5"] = playbackFixtureResponse{status: http.StatusOK, body: "primary"}
	server.responses["/dynamic_v5"] = playbackFixtureResponse{status: http.StatusOK, body: "later"}
	server.fallback = playbackFixtureResponse{status: http.StatusOK, body: "invalid-fallback"}
	client := newPlaybackFixtureClient(t, protocol, server, 0, time.Second)

	resolution, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{
		Capabilities: PlaybackCapabilities{SupportedCodecs: []string{"h264"}},
	})
	if err != nil {
		t.Fatalf("later route should succeed after invalid fallback: %v; attempts=%+v",
			err, resolution.Diagnostics.Attempts)
	}
	if resolution.Diagnostics.SelectedRoute != playbackRouteDynamicV5 ||
		resolution.Selection.Stream.URL != "https://media.invalid/later-route.mp4" {
		t.Fatalf("selected result did not come from the later route: route=%q selection=%+v",
			resolution.Diagnostics.SelectedRoute, resolution.Selection)
	}
	selectedKey, ok := resolution.Selection.KeyMaterial()
	if !ok || selectedKey.Encoded() != laterRouteKey.Encoded() {
		t.Fatal("later route selection inherited or lost KeyMaterial from another candidate")
	}
	if len(resolution.Playback.Streams) != 1 ||
		resolution.Playback.Streams[0].URL != "https://media.invalid/later-route.mp4" ||
		resolution.Playback.Streams[0].keyMaterial.Encoded() != laterRouteKey.Encoded() {
		t.Fatalf("later route playback contains streams from another candidate: %+v", resolution.Playback)
	}
	if !resolution.Diagnostics.FallbackUsed {
		t.Fatal("expected the invalid fallback candidate to have been attempted")
	}
	for _, attempt := range resolution.Diagnostics.Attempts {
		if attempt.Stage == "fallback_complete" {
			t.Fatalf("invalid fallback unexpectedly completed: %+v", attempt)
		}
	}
}

func TestPlaybackFallbackSelectionMissDoesNotLeakKeyMaterialIntoLaterRoute(t *testing.T) {
	episodeID := "episode-fallback-selection-isolation"
	fallbackKey := playbackKey(t, "fallback-selection-key")
	laterRouteKey := playbackKey(t, "later-selection-key")
	primary := playbackCandidate(episodeID, playbackProtectedStream("720p", "bytevc2", "primary", playbackKey(t, "primary-selection-key")))
	primary.FallbackAPI = "https://play.fqnovel.com/api?token=private"
	// This candidate is structurally valid, but its only codec is unsupported.
	fallback := playbackCandidate(episodeID, playbackProtectedStream("1080p", "hevc", "fallback-selection-miss", fallbackKey))
	later := playbackCandidate(episodeID, playbackProtectedStream("720p", "h264", "later-selection", laterRouteKey))
	protocol := &playbackFixtureProtocol{
		candidates: map[PlaybackRoute]PlaybackCandidate{
			PlaybackRouteSingleV5:  primary,
			playbackRouteDynamicV5: later,
		},
		parseErrors:       make(map[PlaybackRoute]error),
		unavailable:       make(map[PlaybackRoute]bool),
		fallbackCandidate: fallback,
	}
	server := newPlaybackFixtureServer()
	server.responses["/single_v5"] = playbackFixtureResponse{status: http.StatusOK, body: "primary"}
	server.responses["/dynamic_v5"] = playbackFixtureResponse{status: http.StatusOK, body: "later"}
	server.fallback = playbackFixtureResponse{status: http.StatusOK, body: "fallback-selection-miss"}
	client := newPlaybackFixtureClient(t, protocol, server, 0, time.Second)

	resolution, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{
		Capabilities: PlaybackCapabilities{SupportedCodecs: []string{"h264"}},
	})
	if err != nil {
		t.Fatalf("later route should succeed after fallback selection miss: %v; attempts=%+v",
			err, resolution.Diagnostics.Attempts)
	}
	if resolution.Diagnostics.SelectedRoute != playbackRouteDynamicV5 ||
		resolution.Selection.Stream.URL != "https://media.invalid/later-selection.mp4" {
		t.Fatalf("selected result did not come from the later route: route=%q selection=%+v",
			resolution.Diagnostics.SelectedRoute, resolution.Selection)
	}
	selectedKey, ok := resolution.Selection.KeyMaterial()
	if !ok || selectedKey.Encoded() != laterRouteKey.Encoded() {
		t.Fatal("later route selection inherited or lost KeyMaterial after fallback selection miss")
	}
	if len(resolution.Playback.Streams) != 1 ||
		resolution.Playback.Streams[0].URL != "https://media.invalid/later-selection.mp4" ||
		resolution.Playback.Streams[0].keyMaterial.Encoded() != laterRouteKey.Encoded() {
		t.Fatalf("later route playback contains streams from another candidate: %+v", resolution.Playback)
	}
	var selectionMisses, completions int
	for _, attempt := range resolution.Diagnostics.Attempts {
		if attempt.Stage == "fallback_select" {
			selectionMisses++
		}
		if attempt.Stage == "fallback_complete" {
			completions++
		}
	}
	if selectionMisses != len(playbackFallbackVariants) || completions != 0 {
		t.Fatalf("fallback selection diagnostics: misses=%d completions=%d attempts=%+v",
			selectionMisses, completions, resolution.Diagnostics.Attempts)
	}
	if !resolution.Diagnostics.FallbackUsed {
		t.Fatal("expected the fallback API to be attempted")
	}
}

func TestPlaybackNoSceneMultiSelectionDoesNotLeakKeyMaterialFromMulti(t *testing.T) {
	episodeID := "episode-no-scene-key-isolation"
	multiKey := playbackKey(t, "multi-unselected-key")
	noSceneKey := playbackKey(t, "no-scene-selected-key")
	protocol := &playbackFixtureProtocol{
		candidates: map[PlaybackRoute]PlaybackCandidate{
			PlaybackRouteMultiV5: playbackCandidate(
				episodeID,
				playbackProtectedStream("1080p", "hevc", "multi-unselected", multiKey),
			),
			playbackRouteNoSceneMultiV5: playbackCandidate(
				episodeID,
				playbackProtectedStream("720p", "h264", "no-scene-selected", noSceneKey),
			),
		},
		parseErrors: make(map[PlaybackRoute]error),
		unavailable: map[PlaybackRoute]bool{
			PlaybackRouteVideoTab:  true,
			PlaybackRouteSingleV5:  true,
			playbackRouteDynamicV5: true,
		},
	}
	server := newPlaybackFixtureServer()
	server.responses["/video_tab"] = playbackFixtureResponse{status: http.StatusNotFound, body: "route unavailable"}
	server.responses["/video_tab_alt"] = playbackFixtureResponse{status: http.StatusNotFound, body: "route unavailable"}
	server.responses["/single_v5"] = playbackFixtureResponse{status: http.StatusNotFound, body: "route unavailable"}
	server.responses["/dynamic_v5"] = playbackFixtureResponse{status: http.StatusNotFound, body: "route unavailable"}
	server.responses["/multi_v5"] = playbackFixtureResponse{status: http.StatusOK, body: "multi"}
	server.responses["/no_scene_multi_v5"] = playbackFixtureResponse{status: http.StatusOK, body: "no-scene-multi"}
	client := newPlaybackFixtureClient(t, protocol, server, 0, time.Second)

	resolution, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{
		Capabilities: PlaybackCapabilities{SupportedCodecs: []string{"h264"}},
	})
	if err != nil {
		t.Fatalf("no-scene Multi should succeed after ordinary Multi selection miss: %v; attempts=%+v",
			err, resolution.Diagnostics.Attempts)
	}
	if resolution.Diagnostics.SelectedRoute != playbackRouteNoSceneMultiV5 {
		t.Fatalf("selected route = %q, want no-scene Multi", resolution.Diagnostics.SelectedRoute)
	}
	if resolution.Selection.Stream.URL != "https://media.invalid/no-scene-selected.mp4" {
		t.Fatalf("selected stream = %q, want no-scene Multi stream", resolution.Selection.Stream.URL)
	}
	selectedKey, ok := resolution.Selection.KeyMaterial()
	if !ok || selectedKey.Encoded() != noSceneKey.Encoded() {
		t.Fatal("no-scene Multi selection inherited or lost its own KeyMaterial")
	}
	if selectedKey.Encoded() == multiKey.Encoded() {
		t.Fatal("no-scene Multi selection reused KeyMaterial from the unselected Multi candidate")
	}
	if len(resolution.Playback.Streams) != 1 {
		t.Fatalf("final playback has %d streams, want only the selected no-scene candidate", len(resolution.Playback.Streams))
	}
	stream := resolution.Playback.Streams[0]
	if stream.URL != "https://media.invalid/no-scene-selected.mp4" ||
		stream.keyMaterial.Encoded() != noSceneKey.Encoded() {
		t.Fatalf("final playback contains stream/key material from another route: %+v", resolution.Playback)
	}
	multiSelectionMiss := false
	for _, attempt := range resolution.Diagnostics.Attempts {
		if attempt.Route == PlaybackRouteMultiV5 && attempt.Stage == "select" &&
			attempt.Failure == PlaybackFailureNoCompatibleStream {
			multiSelectionMiss = true
			break
		}
	}
	if !multiSelectionMiss {
		t.Fatalf("ordinary Multi selection miss was not recorded: %+v", resolution.Diagnostics.Attempts)
	}
	wantCalls := []string{
		"/activate", "/video_tab", "/video_tab_alt", "/single_v5",
		"/dynamic_v5", "/multi_v5", "/no_scene_multi_v5",
	}
	if got := server.callSnapshot(); fmt.Sprint(got) != fmt.Sprint(wantCalls) {
		t.Fatalf("route calls = %v, want %v", got, wantCalls)
	}
}

func TestPlaybackNoSceneMultiParseFailureAdvancesToLegacy(t *testing.T) {
	episodeID := "episode-no-scene-parse-fallback"
	multiKey := playbackKey(t, "multi-before-no-scene-parse-error")
	legacyKey := playbackKey(t, "legacy-after-no-scene-parse-error")
	protocol := &playbackFixtureProtocol{
		candidates: map[PlaybackRoute]PlaybackCandidate{
			PlaybackRouteMultiV5: playbackCandidate(
				episodeID,
				playbackProtectedStream("1080p", "hevc", "multi-before-no-scene-parse-error", multiKey),
			),
			PlaybackRouteLegacy: playbackCandidate(
				episodeID,
				playbackProtectedStream("720p", "h264", "legacy-after-no-scene-parse-error", legacyKey),
			),
		},
		parseErrors: map[PlaybackRoute]error{
			playbackRouteNoSceneMultiV5: NewPlaybackProtocolError(PlaybackFailureInvalidResponse, errors.New("malformed no-scene Multi response")),
		},
		unavailable: map[PlaybackRoute]bool{
			PlaybackRouteVideoTab:  true,
			PlaybackRouteSingleV5:  true,
			playbackRouteDynamicV5: true,
		},
	}
	server := newPlaybackFixtureServer()
	server.responses["/video_tab"] = playbackFixtureResponse{status: http.StatusNotFound, body: "route unavailable"}
	server.responses["/video_tab_alt"] = playbackFixtureResponse{status: http.StatusNotFound, body: "route unavailable"}
	server.responses["/single_v5"] = playbackFixtureResponse{status: http.StatusNotFound, body: "route unavailable"}
	server.responses["/dynamic_v5"] = playbackFixtureResponse{status: http.StatusNotFound, body: "route unavailable"}
	server.responses["/multi_v5"] = playbackFixtureResponse{status: http.StatusOK, body: "multi"}
	server.responses["/no_scene_multi_v5"] = playbackFixtureResponse{status: http.StatusOK, body: "malformed"}
	server.responses["/legacy"] = playbackFixtureResponse{status: http.StatusOK, body: "legacy"}
	client := newPlaybackFixtureClient(t, protocol, server, 0, time.Second)

	resolution, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{
		Capabilities: PlaybackCapabilities{SupportedCodecs: []string{"h264"}},
	})
	if err != nil {
		t.Fatalf("Legacy should recover after no-scene Multi parse failure: %v; attempts=%+v",
			err, resolution.Diagnostics.Attempts)
	}
	if resolution.Diagnostics.SelectedRoute != PlaybackRouteLegacy ||
		resolution.Selection.Stream.URL != "https://media.invalid/legacy-after-no-scene-parse-error.mp4" {
		t.Fatalf("selected result = route %q, stream %q; want the Legacy candidate",
			resolution.Diagnostics.SelectedRoute, resolution.Selection.Stream.URL)
	}
	selectedKey, ok := resolution.Selection.KeyMaterial()
	if !ok || selectedKey.Encoded() != legacyKey.Encoded() || selectedKey.Encoded() == multiKey.Encoded() {
		t.Fatal("Legacy selection inherited or lost KeyMaterial across the no-scene Multi parse failure")
	}
	if len(resolution.Playback.Streams) != 1 ||
		resolution.Playback.Streams[0].URL != "https://media.invalid/legacy-after-no-scene-parse-error.mp4" ||
		resolution.Playback.Streams[0].keyMaterial.Encoded() != legacyKey.Encoded() {
		t.Fatalf("final playback retained a stream/key from an earlier route: %+v", resolution.Playback)
	}
	noSceneParseFailureRecorded := false
	for _, attempt := range resolution.Diagnostics.Attempts {
		if attempt.Route == playbackRouteNoSceneMultiV5 && attempt.Stage == "parse" &&
			attempt.Failure == PlaybackFailureInvalidResponse {
			noSceneParseFailureRecorded = true
			break
		}
	}
	if !noSceneParseFailureRecorded {
		t.Fatalf("no-scene Multi parse failure was not recorded: %+v", resolution.Diagnostics.Attempts)
	}
	wantCalls := []string{
		"/activate", "/video_tab", "/video_tab_alt", "/single_v5",
		"/dynamic_v5", "/multi_v5", "/no_scene_multi_v5", "/legacy",
	}
	if got := server.callSnapshot(); fmt.Sprint(got) != fmt.Sprint(wantCalls) {
		t.Fatalf("route calls = %v, want %v", got, wantCalls)
	}
}

func TestPlaybackDistinguishesMixedClearAndProtectedStreams(t *testing.T) {
	clear := playbackClearStream("720p", "h264", "clear")
	protectedKey := playbackKey(t, "mixed")
	protected := playbackProtectedStream("1080p", "hevc", "protected", protectedKey)
	candidate := playbackCandidate("episode-mixed", clear, protected)
	playback, err := buildPlayback(candidate, "episode-mixed", time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if !playback.ContainsProtectedStreams() {
		t.Fatal("mixed playback should contain a protected stream")
	}
	if playback.AllStreamsProtected() {
		t.Fatal("mixed playback must not be reported as fully protected")
	}

	clearSelection, err := playback.Select(PlaybackOptions{Quality: "720p"})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := clearSelection.KeyMaterial(); ok {
		t.Fatal("clear stream unexpectedly exposes KeyMaterial")
	}
	protectedSelection, err := playback.Select(PlaybackOptions{Quality: "1080p"})
	if err != nil {
		t.Fatal(err)
	}
	selectedKey, ok := protectedSelection.KeyMaterial()
	if !ok || selectedKey.Encoded() != protectedKey.Encoded() {
		t.Fatal("protected stream lost its own KeyMaterial")
	}
	encoded, err := json.Marshal(playback)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), protectedKey.Encoded()) {
		t.Fatal("Playback JSON exposed wrapped KeyMaterial")
	}
}

func TestPlaybackRejectsMissingOrMismatchedDRMMaterial(t *testing.T) {
	now := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)
	invalid := playbackProtectedStream("720p", "h264", "missing-key", PlaybackKeyMaterial{})
	if _, err := buildPlayback(playbackCandidate("episode", invalid), "episode", now); err == nil {
		t.Fatal("protected stream without KeyMaterial was accepted")
	}
	withKey := playbackKey(t, "unexpected-clear")
	clear := playbackClearStream("720p", "h264", "clear-with-key")
	clear.KeyMaterial = withKey
	if _, err := buildPlayback(playbackCandidate("episode", clear), "episode", now); err == nil {
		t.Fatal("clear stream with DRM material was accepted")
	}
	if _, err := NewPlaybackKeyMaterial("not base64"); err == nil {
		t.Fatal("malformed key envelope was accepted")
	}
	expired := playbackCandidate("episode", playbackClearStream("720p", "h264", "expired"))
	expired.ExpiresAt = now.Unix() - 1
	if _, err := buildPlayback(expired, "episode", now); err == nil {
		t.Fatal("expired playback candidate was accepted")
	}
}

func TestPlaybackCodecCapabilitiesAreAppliedWithoutPlatformTypes(t *testing.T) {
	candidate := playbackCandidate("episode",
		playbackClearStream("720p", "bytevc2", "unsupported"),
		playbackClearStream("480p", "h264", "supported"),
	)
	playback, err := buildPlayback(candidate, "episode", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	selection, err := playback.Select(PlaybackOptions{
		Capabilities: PlaybackCapabilities{SupportedCodecs: []string{"avc", "h264"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if selection.Stream.Codec != "h264" {
		t.Fatalf("selected codec = %q, want h264", selection.Stream.Codec)
	}
	if _, err := playback.Select(PlaybackOptions{
		Capabilities: PlaybackCapabilities{SupportedCodecs: []string{"av1"}},
	}); err == nil {
		t.Fatal("unsupported codec was selected")
	}
}

func TestPlaybackHTTPFailuresStopOrAdvanceOnlyWithProtocolEvidence(t *testing.T) {
	tests := []struct {
		name        string
		status      int
		unavailable bool
		wantFailure PlaybackFailureKind
		wantRoutes  int
	}{
		{name: "unauthorized", status: http.StatusUnauthorized, wantFailure: PlaybackFailureAuthentication, wantRoutes: 3},
		{name: "forbidden", status: http.StatusForbidden, wantFailure: PlaybackFailureAuthentication, wantRoutes: 3},
		{name: "rate limited", status: http.StatusTooManyRequests, wantFailure: PlaybackFailureRateLimited, wantRoutes: 3},
		{name: "server error", status: http.StatusBadGateway, wantFailure: PlaybackFailureServer, wantRoutes: 3},
		{name: "404 without route evidence", status: http.StatusNotFound, wantFailure: PlaybackFailureHTTPStatus, wantRoutes: 3},
		{name: "404 confirmed unsupported", status: http.StatusNotFound, unavailable: true, wantRoutes: 5},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			episodeID := "episode-http-failure"
			protocol := &playbackFixtureProtocol{
				candidates:  map[PlaybackRoute]PlaybackCandidate{PlaybackRouteMultiV5: playbackCandidate(episodeID, playbackClearStream("720p", "h264", "multi"))},
				parseErrors: make(map[PlaybackRoute]error),
				unavailable: map[PlaybackRoute]bool{PlaybackRouteSingleV5: test.unavailable},
			}
			server := newPlaybackFixtureServer()
			server.responses["/single_v5"] = playbackFixtureResponse{status: test.status, body: "error"}
			server.responses["/multi_v5"] = playbackFixtureResponse{status: http.StatusOK, body: "valid"}
			client := newPlaybackFixtureClient(t, protocol, server, 0, time.Second)
			resolution, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
			if test.unavailable {
				if err != nil {
					t.Fatal(err)
				}
				if resolution.Diagnostics.SelectedRoute != PlaybackRouteMultiV5 {
					t.Fatalf("selected route = %q", resolution.Diagnostics.SelectedRoute)
				}
			} else {
				if err == nil {
					t.Fatal("terminal HTTP failure unexpectedly succeeded")
				}
				if got := resolution.Diagnostics.Attempts[len(resolution.Diagnostics.Attempts)-1].Failure; got != test.wantFailure {
					t.Fatalf("failure = %q, want %q", got, test.wantFailure)
				}
			}
			routeCalls := 0
			for _, path := range server.callSnapshot() {
				if path != "/activate" {
					routeCalls++
				}
			}
			if routeCalls != test.wantRoutes {
				t.Fatalf("route calls = %d, want %d; all calls=%v", routeCalls, test.wantRoutes, server.callSnapshot())
			}
		})
	}
}

func TestPlaybackProtocolDeviceRejectionIsTerminal(t *testing.T) {
	episodeID := "episode-device-rejected"
	protocol := &playbackFixtureProtocol{
		candidates:  make(map[PlaybackRoute]PlaybackCandidate),
		parseErrors: map[PlaybackRoute]error{PlaybackRouteSingleV5: NewPlaybackProtocolError(PlaybackFailureDeviceRejected, errors.New("device rejected"))},
		unavailable: make(map[PlaybackRoute]bool),
	}
	server := newPlaybackFixtureServer()
	server.responses["/single_v5"] = playbackFixtureResponse{status: http.StatusOK, body: "valid"}
	client := newPlaybackFixtureClient(t, protocol, server, 0, time.Second)
	resolution, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
	if err == nil {
		t.Fatal("device rejection unexpectedly fell through to another route")
	}
	if got := resolution.Diagnostics.Attempts[len(resolution.Diagnostics.Attempts)-1].Failure; got != PlaybackFailureDeviceRejected {
		t.Fatalf("failure = %q", got)
	}
	if got := server.callSnapshot(); fmt.Sprint(got) != fmt.Sprint([]string{"/activate", "/video_tab", "/video_tab_alt", "/single_v5"}) {
		t.Fatalf("device rejection made extra requests: %v", got)
	}
}

func TestPlaybackUsesOneSharedBoundedRequestBudget(t *testing.T) {
	episodeID := "episode-budget"
	protocol := &playbackFixtureProtocol{
		candidates:  make(map[PlaybackRoute]PlaybackCandidate),
		parseErrors: make(map[PlaybackRoute]error),
		unavailable: make(map[PlaybackRoute]bool),
	}
	server := newPlaybackFixtureServer()
	client := newPlaybackFixtureClient(t, protocol, server, 3, time.Second)
	resolution, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
	if err == nil {
		t.Fatal("playback unexpectedly exceeded its three-request budget")
	}
	if ErrorCodeOf(err) != CodeRequestBudgetExceeded {
		t.Fatalf("error code = %q, want request_budget_exceeded", ErrorCodeOf(err))
	}
	if resolution.Diagnostics.Requests != 3 || resolution.Diagnostics.RequestBudget != 3 {
		t.Fatalf("budget diagnostics = %+v", resolution.Diagnostics)
	}
	if got := server.callSnapshot(); fmt.Sprint(got) != fmt.Sprint([]string{"/activate", "/video_tab", "/video_tab_alt"}) {
		t.Fatalf("requests bypassed or exceeded the shared budget: %v", got)
	}
}

func TestPlaybackCancellationAndTimeoutStopAllLaterRoutes(t *testing.T) {
	t.Run("canceled", func(t *testing.T) {
		episodeID := "episode-canceled"
		protocol := &playbackFixtureProtocol{
			candidates: make(map[PlaybackRoute]PlaybackCandidate), parseErrors: make(map[PlaybackRoute]error),
			unavailable: make(map[PlaybackRoute]bool),
		}
		server := newPlaybackFixtureServer()
		ctx, cancel := context.WithCancel(context.Background())
		server.cancel["/single_v5"] = cancel
		client := newPlaybackFixtureClient(t, protocol, server, 0, time.Second)
		resolution, err := client.ResolvePlayback(ctx, episodeID, PlaybackOptions{})
		if err == nil || ErrorCodeOf(err) != CodeCanceled {
			t.Fatalf("canceled call error = %v (%q)", err, ErrorCodeOf(err))
		}
		if got := server.callSnapshot(); fmt.Sprint(got) != fmt.Sprint([]string{"/activate", "/video_tab", "/video_tab_alt", "/single_v5"}) {
			t.Fatalf("cancellation did not stop routes: %v", got)
		}
		if resolution.Diagnostics.Attempts[len(resolution.Diagnostics.Attempts)-1].Failure != PlaybackFailureCanceled {
			t.Fatalf("cancellation diagnostics = %+v", resolution.Diagnostics)
		}
	})

	t.Run("timeout", func(t *testing.T) {
		episodeID := "episode-timeout"
		protocol := &playbackFixtureProtocol{
			candidates: make(map[PlaybackRoute]PlaybackCandidate), parseErrors: make(map[PlaybackRoute]error),
			unavailable: make(map[PlaybackRoute]bool),
		}
		server := newPlaybackFixtureServer()
		server.block["/single_v5"] = true
		client := newPlaybackFixtureClient(t, protocol, server, 0, 50*time.Millisecond)
		resolution, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
		if err == nil || ErrorCodeOf(err) != CodeTimeout {
			t.Fatalf("timed out call error = %v (%q)", err, ErrorCodeOf(err))
		}
		if got := server.callSnapshot(); fmt.Sprint(got) != fmt.Sprint([]string{"/activate", "/video_tab", "/video_tab_alt", "/single_v5"}) {
			t.Fatalf("timeout did not stop routes: %v", got)
		}
		if resolution.Diagnostics.Attempts[len(resolution.Diagnostics.Attempts)-1].Failure != PlaybackFailureTimeout {
			t.Fatalf("timeout diagnostics = %+v", resolution.Diagnostics)
		}
	})
}

func TestPlaybackRequestBudgetConfigurationIsBounded(t *testing.T) {
	if _, err := NewClient(Options{PlaybackRequestBudget: maxPlaybackRequestBudget + 1}); ErrorCodeOf(err) != CodeInvalidArgument {
		t.Fatalf("oversized playback budget error = %v", err)
	}
	if _, err := NewClient(Options{PlaybackRequestBudget: -1}); ErrorCodeOf(err) != CodeInvalidArgument {
		t.Fatalf("negative playback budget error = %v", err)
	}

	protocol := NewV103PlaybackProtocol()
	routeAttempts := 0
	for _, route := range playbackRouteOrder {
		routeAttempts += protocol.MaxRouteAttempts(route)
	}
	const maxDevicePreflightAttempts = 3   // registration, initial heartbeat and activation
	const maxMiniReelIdentityExchanges = 4 // initial registration+activation and one rotation
	perPassBudget := maxDevicePreflightAttempts + routeAttempts + len(playbackFallbackVariants) + maxMiniReelIdentityExchanges
	wantDefaultBudget := perPassBudget*(maxPlaybackProfileResets+1) + maxPlaybackProfileResets
	if defaultPlaybackRequestBudget != wantDefaultBudget {
		t.Fatalf("default playback budget = %d, want %d for a bounded profile-recovery pass (per pass=%d, replacements=%d)",
			defaultPlaybackRequestBudget, wantDefaultBudget, perPassBudget, maxPlaybackProfileResets)
	}
	if minimumPlaybackRecoveryRequestBudget != perPassBudget+1 {
		t.Fatalf("minimum profile-recovery reserve = %d, want one complete pass plus replacement registration (%d)",
			minimumPlaybackRecoveryRequestBudget, perPassBudget+1)
	}
}

func TestPlaybackFallbackVariantsHaveOneGlobalFiveRequestCap(t *testing.T) {
	episodeID := "episode-fallback-global-cap"
	protocol := &playbackFixtureProtocol{
		candidates:  make(map[PlaybackRoute]PlaybackCandidate),
		parseErrors: make(map[PlaybackRoute]error),
		unavailable: make(map[PlaybackRoute]bool),
	}
	for _, route := range playbackRouteOrder {
		candidate := playbackCandidate(episodeID, playbackClearStream("720p", "bytevc2", string(route)))
		candidate.FallbackAPI = "https://play.fqnovel.com/api?token=private"
		protocol.candidates[route] = candidate
	}
	server := newPlaybackFixtureServer()
	for _, route := range playbackRouteOrder {
		server.responses["/"+string(route)] = playbackFixtureResponse{status: http.StatusOK, body: "primary"}
		server.responses["/video_tab_alt"] = playbackFixtureResponse{status: http.StatusOK, body: "primary"}
	}
	server.fallback = playbackFixtureResponse{status: http.StatusOK}
	client := newPlaybackFixtureClient(t, protocol, server, 0, time.Second)

	_, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{
		Capabilities: PlaybackCapabilities{SupportedCodecs: []string{"h264"}},
	})
	if err == nil {
		t.Fatal("no compatible rendition unexpectedly succeeded")
	}
	protocol.mu.Lock()
	variants := append([]string(nil), protocol.fallbackVariants...)
	protocol.mu.Unlock()
	if len(variants) != len(playbackFallbackVariants) {
		t.Fatalf("fallback API requests = %d, want global cap %d", len(variants), len(playbackFallbackVariants))
	}
	calls := server.callSnapshot()
	fallbackCalls := 0
	for _, path := range calls {
		if path == "/fallback" {
			fallbackCalls++
		}
	}
	if fallbackCalls != len(playbackFallbackVariants) {
		t.Fatalf("fallback transport requests = %d, want %d; calls=%v", fallbackCalls, len(playbackFallbackVariants), calls)
	}
	if len(calls) != 1+len(playbackRouteOrder)+len(playbackFallbackVariants) {
		t.Fatalf("unexpected total request count: %v", calls)
	}
}

func TestPlaybackFallbackRateLimitStopsRemainingVariantsAndRoutes(t *testing.T) {
	episodeID := "episode-fallback-rate-limit"
	primary := playbackCandidate(episodeID, playbackClearStream("720p", "bytevc2", "primary"))
	primary.FallbackAPI = "https://play.fqnovel.com/api?token=private"
	protocol := &playbackFixtureProtocol{
		candidates:  map[PlaybackRoute]PlaybackCandidate{PlaybackRouteSingleV5: primary},
		parseErrors: make(map[PlaybackRoute]error),
		unavailable: make(map[PlaybackRoute]bool),
	}
	server := newPlaybackFixtureServer()
	server.responses["/single_v5"] = playbackFixtureResponse{status: http.StatusOK, body: "primary"}
	server.fallback = playbackFixtureResponse{status: http.StatusTooManyRequests, body: "rate limited"}
	client := newPlaybackFixtureClient(t, protocol, server, 0, time.Second)

	resolution, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{
		Capabilities: PlaybackCapabilities{SupportedCodecs: []string{"h264"}},
	})
	if err == nil {
		t.Fatal("fallback rate limit unexpectedly advanced to another route")
	}
	if got := resolution.Diagnostics.Attempts[len(resolution.Diagnostics.Attempts)-1].Failure; got != PlaybackFailureRateLimited {
		t.Fatalf("fallback failure = %q, want rate_limited", got)
	}
	protocol.mu.Lock()
	variants := append([]string(nil), protocol.fallbackVariants...)
	protocol.mu.Unlock()
	if len(variants) != 1 {
		t.Fatalf("rate limit triggered %d fallback variants, want 1", len(variants))
	}
	if got := server.callSnapshot(); fmt.Sprint(got) != fmt.Sprint([]string{"/activate", "/video_tab", "/video_tab_alt", "/single_v5", "/fallback"}) {
		t.Fatalf("rate limit did not stop requests: %v", got)
	}
}

func TestPlaybackVideoTabRetriesOnlyConfirmedEmptyOrUnavailableResponses(t *testing.T) {
	episodeID := "episode-video-tab-host-failover"
	protocol := &playbackFixtureProtocol{
		candidates: map[PlaybackRoute]PlaybackCandidate{
			PlaybackRouteVideoTab: playbackCandidate(episodeID, playbackClearStream("720p", "h264", "video-tab")),
		},
		parseErrors: make(map[PlaybackRoute]error),
		unavailable: map[PlaybackRoute]bool{PlaybackRouteVideoTab: true},
	}
	server := newPlaybackFixtureServer()
	server.responses["/single_v5"] = playbackFixtureResponse{status: http.StatusOK}
	server.responses["/multi_v5"] = playbackFixtureResponse{status: http.StatusOK}
	server.responses["/video_tab"] = playbackFixtureResponse{status: http.StatusNotFound, body: strings.Repeat("ignored", 100000)}
	server.responses["/video_tab_alt"] = playbackFixtureResponse{status: http.StatusOK, body: "valid"}
	client := newPlaybackFixtureClient(t, protocol, server, 0, time.Second)

	resolution, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if resolution.Diagnostics.SelectedRoute != PlaybackRouteVideoTab {
		t.Fatalf("selected route = %q", resolution.Diagnostics.SelectedRoute)
	}
	want := []string{"/activate", "/video_tab", "/video_tab_alt"}
	if got := server.callSnapshot(); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("route attempts = %v, want %v", got, want)
	}
	if resolution.Diagnostics.Requests != len(want) {
		t.Fatalf("request count = %d, want %d", resolution.Diagnostics.Requests, len(want))
	}
}

func TestPlaybackVideoTabSignsNonNilEmptyBodyButSendsNoBody(t *testing.T) {
	episodeID := "episode-empty-signing-body"
	protocol := &playbackFixtureProtocol{
		candidates: map[PlaybackRoute]PlaybackCandidate{
			PlaybackRouteVideoTab: playbackCandidate(episodeID, playbackClearStream("720p", "h264", "video-tab")),
		},
		parseErrors: make(map[PlaybackRoute]error),
		unavailable: make(map[PlaybackRoute]bool),
	}
	server := newPlaybackFixtureServer()
	server.responses["/single_v5"] = playbackFixtureResponse{status: http.StatusOK}
	server.responses["/multi_v5"] = playbackFixtureResponse{status: http.StatusOK}
	server.responses["/video_tab_alt"] = playbackFixtureResponse{status: http.StatusOK, body: "valid"}

	var gotBodyNil bool
	var gotMethod string
	rt := m2TestRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		if request.URL.Path == "/video_tab_alt" {
			gotMethod = request.Method
			gotBodyNil = request.Body == nil || request.Body == http.NoBody
		}
		return server.roundTrip(request)
	})
	now := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)
	profile, err := NewAnonymousDeviceProfile(testDevice(), nil, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	profile.DeviceID, profile.InstallID, profile.RegisteredAt = "fixture-device-id", "fixture-install-id", now
	stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
	if err != nil {
		t.Fatal(err)
	}
	client, err := NewClient(Options{
		RoundTripper: rt, ProfileStore: &playbackMemoryStore{profile: stored},
		Device: testDevice(), DeviceProtocol: &fixtureDeviceProtocol{origin: "https://fixture.invalid"},
		PlaybackProtocol: protocol, Signer: &fixtureSigner{}, Clock: func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	if _, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{}); err != nil {
		t.Fatal(err)
	}
	if gotMethod != http.MethodGet || !gotBodyNil {
		t.Fatalf("video_tab wire request = %s, body nil=%v; want bodyless GET", gotMethod, gotBodyNil)
	}
}

func TestPlaybackFallbackURLHostAllowlist(t *testing.T) {
	for _, host := range []string{"fqnovel.com", "a.fqnovel.com", "snssdk.com", "byteoversea.snssdk.com"} {
		if err := validateFallbackAPI("https://" + host + "/api?signature=private"); err != nil {
			t.Errorf("allowed host %q rejected: %v", host, err)
		}
	}
	for _, host := range []string{"fallback.invalid", "fqnovel.com.attacker.invalid", "evil-snssdk.com"} {
		if err := validateFallbackAPI("https://" + host + "/api"); err == nil {
			t.Errorf("untrusted host %q was accepted", host)
		}
	}
}

type playbackSigningBodyRecorder struct {
	calls []SigningInput
}

func (s *playbackSigningBodyRecorder) Sign(_ context.Context, input SigningInput) (Signature, error) {
	copyInput := input
	if input.Body != nil {
		copyInput.Body = append([]byte{}, input.Body...)
	}
	s.calls = append(s.calls, copyInput)
	u, err := url.Parse(input.URL)
	if err != nil {
		return Signature{}, err
	}
	q := u.Query()
	q.Set("signature_fixture", "ok")
	u.RawQuery = q.Encode()
	return Signature{URL: u.String()}, nil
}

func TestVideoTabUsesNonNilEmptySigningInput(t *testing.T) {
	recorder := &playbackSigningBodyRecorder{}
	client, err := NewClient(Options{Signer: recorder})
	if err != nil {
		t.Fatal(err)
	}
	request, err := http.NewRequest(http.MethodGet, "https://fixture.invalid/video-tab", nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Body = io.NopCloser(strings.NewReader(""))
	request.GetBody = func() (io.ReadCloser, error) { return io.NopCloser(strings.NewReader("")), nil }
	request.ContentLength = 0
	_, err = client.signRequestWithBodyOverride(context.Background(), request, DeviceProfile{}, []byte{}, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(recorder.calls) != 1 || recorder.calls[0].Body == nil || len(recorder.calls[0].Body) != 0 {
		t.Fatalf("signing body = %#v; want non-nil empty bytes", recorder.calls)
	}
}

func TestPlaybackParseFailureCanStillUseFallbackAPI(t *testing.T) {
	episodeID := "episode-parse-fallback"
	primary := playbackCandidate(episodeID)
	primary.FallbackAPI = "https://play.fqnovel.com/api?token=sensitive"
	alternate := playbackCandidate(episodeID, playbackClearStream("720p", "h264", "fallback-after-parse-error"))
	protocol := &playbackFixtureProtocol{
		candidates:        map[PlaybackRoute]PlaybackCandidate{PlaybackRouteSingleV5: primary},
		parseErrors:       map[PlaybackRoute]error{PlaybackRouteSingleV5: NewPlaybackProtocolError(PlaybackFailureInvalidResponse, errors.New("bad model"))},
		unavailable:       make(map[PlaybackRoute]bool),
		fallbackCandidate: alternate,
	}
	server := newPlaybackFixtureServer()
	server.responses["/single_v5"] = playbackFixtureResponse{status: http.StatusOK, body: "bad-primary"}
	client := newPlaybackFixtureClient(t, protocol, server, 0, time.Second)

	resolution, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !resolution.Diagnostics.FallbackUsed || resolution.Diagnostics.SelectedRoute != PlaybackRouteSingleV5 {
		t.Fatalf("fallback diagnostics = %+v", resolution.Diagnostics)
	}
	if resolution.Playback.Streams[0].URL != "https://media.invalid/fallback-after-parse-error.mp4" {
		t.Fatalf("unexpected fallback playback: %+v", resolution.Playback)
	}
}

func TestPlaybackFallbackURLPreservesSignedQueryComponents(t *testing.T) {
	raw := "https://play.fqnovel.com/api?sig=a%2Fb&codec_type=9&force_codec=old&other=x%2By"
	got, err := playbackFallbackURL(raw, "codec_type=1&force_codec=h264")
	if err != nil {
		t.Fatal(err)
	}
	want := "https://play.fqnovel.com/api?sig=a%2Fb&other=x%2By&codec_type=1&force_codec=h264"
	if got != want {
		t.Fatalf("fallback URL = %q, want %q", got, want)
	}
	last, err := playbackFallbackURL(raw, "")
	if err != nil {
		t.Fatal(err)
	}
	if last != raw {
		t.Fatalf("empty fallback variant changed signed URL: %q", last)
	}
	if _, err := playbackFallbackURL(raw, "codec_type=3&unexpected=1"); err == nil {
		t.Fatal("unrecognized fallback variant was accepted")
	}
}

func TestPlaybackSameQualityStreamsKeepIndependentKeyContexts(t *testing.T) {
	keyA := playbackKey(t, "stream-a-context")
	keyB := playbackKey(t, "stream-b-context")
	streamA := playbackProtectedStream("720p", "h264", "same-quality-a", keyA)
	streamA.Encryption = "cenc-aes-ctr"
	streamB := playbackProtectedStream("720p", "hevc", "same-quality-b", keyB)
	streamB.Encryption = "cbcs"
	candidate := playbackCandidate("episode-independent-contexts", streamA, streamB)

	playback, err := buildPlayback(candidate, "episode-independent-contexts", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(playback.Streams) != 2 {
		t.Fatalf("same-quality streams were merged: got %d", len(playback.Streams))
	}
	selectedA, err := playback.Select(PlaybackOptions{Quality: "720p", Capabilities: PlaybackCapabilities{SupportedCodecs: []string{"h264"}}})
	if err != nil {
		t.Fatal(err)
	}
	materialA, ok := selectedA.KeyMaterial()
	if !ok || materialA.Encoded() != keyA.Encoded() {
		t.Fatal("H.264 stream was not bound to its own key context")
	}
	selectedB, err := playback.Select(PlaybackOptions{Quality: "720p", Capabilities: PlaybackCapabilities{SupportedCodecs: []string{"hevc"}}})
	if err != nil {
		t.Fatal(err)
	}
	materialB, ok := selectedB.KeyMaterial()
	if !ok || materialB.Encoded() != keyB.Encoded() {
		t.Fatal("HEVC stream was not bound to its own key context")
	}
	if materialA.Encoded() == materialB.Encoded() {
		t.Fatal("different stream key contexts unexpectedly collapsed to one envelope")
	}
}

func TestPlaybackKeyMaterialRedactsFormattingAndTrimsLegacyPaddingWhitespace(t *testing.T) {
	raw := base64.StdEncoding.EncodeToString([]byte("opaque-fixture-material"))
	key, err := NewPlaybackKeyMaterial("  " + raw + "\n")
	if err != nil {
		t.Fatal(err)
	}
	if key.Encoded() != raw {
		t.Fatal("wrapped key material was not normalized")
	}
	if strings.Contains(fmt.Sprintf("%+v", key), raw) || strings.Contains(fmt.Sprintf("%#v", key), raw) {
		t.Fatal("wrapped key material leaked through formatting")
	}
}

func TestPlaybackUnconfirmedVideoTabNotFoundDoesNotRetryHost(t *testing.T) {
	episodeID := "episode-videotab-unconfirmed-404"
	protocol := &playbackFixtureProtocol{
		candidates:  make(map[PlaybackRoute]PlaybackCandidate),
		parseErrors: make(map[PlaybackRoute]error),
		unavailable: make(map[PlaybackRoute]bool),
	}
	server := newPlaybackFixtureServer()
	server.responses["/single_v5"] = playbackFixtureResponse{status: http.StatusOK, body: ""}
	server.responses["/multi_v5"] = playbackFixtureResponse{status: http.StatusOK, body: ""}
	server.responses["/video_tab"] = playbackFixtureResponse{status: http.StatusNotFound, body: "missing"}
	client := newPlaybackFixtureClient(t, protocol, server, 0, time.Second)

	_, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
	if err == nil || ErrorCodeOf(err) != CodeHTTPStatus {
		t.Fatalf("unconfirmed video_tab 404 error = %v (%q)", err, ErrorCodeOf(err))
	}
	calls := server.callSnapshot()
	for _, path := range calls {
		if path == "/video_tab_alt" || path == "/legacy" {
			t.Fatalf("unconfirmed 404 triggered another route: %v", calls)
		}
	}
}

func TestPlaybackParseFailureAdvancesToNextRoute(t *testing.T) {
	episodeID := "episode-parse-next-route"
	protocol := &playbackFixtureProtocol{
		candidates: map[PlaybackRoute]PlaybackCandidate{
			PlaybackRouteMultiV5: playbackCandidate(episodeID, playbackClearStream("720p", "h264", "multi")),
		},
		parseErrors: map[PlaybackRoute]error{
			PlaybackRouteSingleV5: NewPlaybackProtocolError(PlaybackFailureInvalidResponse, errors.New("malformed fixture")),
		},
		unavailable: make(map[PlaybackRoute]bool),
	}
	server := newPlaybackFixtureServer()
	server.responses["/single_v5"] = playbackFixtureResponse{status: http.StatusOK, body: "invalid"}
	server.responses["/multi_v5"] = playbackFixtureResponse{status: http.StatusOK, body: "valid"}
	client := newPlaybackFixtureClient(t, protocol, server, 0, time.Second)
	resolution, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if resolution.Diagnostics.SelectedRoute != PlaybackRouteMultiV5 {
		t.Fatalf("selected route = %q", resolution.Diagnostics.SelectedRoute)
	}
	wantCalls := []string{"/activate", "/video_tab", "/video_tab_alt", "/single_v5", "/dynamic_v5", "/multi_v5"}
	if got := server.callSnapshot(); fmt.Sprint(got) != fmt.Sprint(wantCalls) {
		t.Fatalf("unexpected route requests: got %v, want %v", got, wantCalls)
	}
}

func TestPlaybackFallback404RequiresFallbackSpecificEvidence(t *testing.T) {
	episodeID := "episode-fallback-404"
	primary := playbackCandidate(episodeID, playbackClearStream("720p", "bytevc2", "primary"))
	primary.FallbackAPI = "https://play.fqnovel.com/api?signature=private"
	protocol := &playbackFixtureProtocol{
		candidates:          map[PlaybackRoute]PlaybackCandidate{PlaybackRouteSingleV5: primary},
		parseErrors:         make(map[PlaybackRoute]error),
		unavailable:         make(map[PlaybackRoute]bool),
		fallbackUnavailable: make(map[int]bool),
	}
	server := newPlaybackFixtureServer()
	server.responses["/single_v5"] = playbackFixtureResponse{status: http.StatusOK, body: "valid"}
	server.fallback = playbackFixtureResponse{status: http.StatusNotFound, body: "not found"}
	client := newPlaybackFixtureClient(t, protocol, server, 0, time.Second)
	_, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{
		Capabilities: PlaybackCapabilities{SupportedCodecs: []string{"h264"}},
	})
	if err == nil || ErrorCodeOf(err) != CodeHTTPStatus {
		t.Fatalf("fallback 404 without evidence = %v (%q)", err, ErrorCodeOf(err))
	}
	if got := server.callSnapshot(); fmt.Sprint(got) != fmt.Sprint([]string{"/activate", "/video_tab", "/video_tab_alt", "/single_v5", "/fallback"}) {
		t.Fatalf("fallback 404 caused extra requests: %v", got)
	}
}

func TestPlaybackNormalizedCandidateFixtureBuildsSharedModel(t *testing.T) {
	raw, err := os.ReadFile("testdata/m3/playback-candidate-clear.json")
	if err != nil {
		t.Fatal(err)
	}
	var candidate PlaybackCandidate
	if err := json.Unmarshal(raw, &candidate); err != nil {
		t.Fatal(err)
	}
	playback, err := buildPlayback(candidate, "fixture-episode-720p", time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	selection, err := playback.Select(PlaybackOptions{
		Quality:      "720p",
		Capabilities: PlaybackCapabilities{SupportedCodecs: []string{"h264"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if playback.EpisodeID != "fixture-episode-720p" || selection.Stream.Codec != "h264" {
		t.Fatalf("normalized fixture model mismatch: playback=%+v selection=%+v", playback, selection)
	}
	if playback.ContainsProtectedStreams() || playback.AllStreamsProtected() {
		t.Fatal("clear fixture was reported as protected")
	}
}

type playbackFailingSigner struct{}

func (playbackFailingSigner) Sign(context.Context, SigningInput) (Signature, error) {
	return Signature{}, errors.New("fixture signer unavailable")
}

func TestPlaybackSignerFailureIsTerminal(t *testing.T) {
	episodeID := "episode-signer-failure"
	protocol := &playbackFixtureProtocol{
		candidates: map[PlaybackRoute]PlaybackCandidate{
			PlaybackRouteMultiV5: playbackCandidate(episodeID, playbackClearStream("720p", "h264", "multi")),
		},
		parseErrors: make(map[PlaybackRoute]error),
		unavailable: make(map[PlaybackRoute]bool),
	}
	server := newPlaybackFixtureServer()
	client := newPlaybackFixtureClient(t, protocol, server, 0, time.Second, playbackFailingSigner{})

	resolution, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
	if err == nil || ErrorCodeOf(err) != CodeSignerUnavailable {
		t.Fatalf("signer failure error = %v (%q)", err, ErrorCodeOf(err))
	}
	if len(resolution.Diagnostics.Attempts) == 0 || resolution.Diagnostics.Attempts[len(resolution.Diagnostics.Attempts)-1].Failure != PlaybackFailureSignature {
		t.Fatalf("signer failure diagnostics = %+v", resolution.Diagnostics)
	}
	if got := server.callSnapshot(); fmt.Sprint(got) != fmt.Sprint([]string{"/activate"}) {
		t.Fatalf("signer failure sent/continued route requests: %v", got)
	}
}

func TestPlaybackResourceFailuresKeepSpecificErrorCodes(t *testing.T) {
	tests := []struct {
		code ErrorCode
		want PlaybackFailureKind
	}{
		{code: CodeConcurrencyLimit, want: PlaybackFailureConcurrencyLimit},
		{code: CodeResponseTooLarge, want: PlaybackFailureResponseTooLarge},
		{code: CodeTransport, want: PlaybackFailureTransport},
	}
	for _, test := range tests {
		err := newCoreError(test.code, "fixture", errors.New("fixture"))
		kind := classifyPlaybackFailure(context.Background(), err, "request", 0, nil, PlaybackRouteSingleV5)
		if kind != test.want {
			t.Errorf("classify(%q) = %q, want %q", test.code, kind, test.want)
		}
		publicErr := playbackPublicError(kind, "fixture", err)
		if got := ErrorCodeOf(publicErr); got != test.code {
			t.Errorf("public error code for %q = %q, want %q", test.code, got, test.code)
		}
	}
}

func TestPlaybackDevicePreflightHTTPFailureIsTerminal(t *testing.T) {
	protocol := &playbackFixtureProtocol{
		candidates:  make(map[PlaybackRoute]PlaybackCandidate),
		parseErrors: make(map[PlaybackRoute]error),
		unavailable: make(map[PlaybackRoute]bool),
	}
	server := newPlaybackFixtureServer()
	server.activation = playbackFixtureResponse{status: http.StatusForbidden, body: "device denied"}
	client := newPlaybackFixtureClient(t, protocol, server, 0, time.Second)

	resolution, err := client.ResolvePlayback(context.Background(), "episode-device-preflight", PlaybackOptions{})
	if err == nil || ErrorCodeOf(err) != CodeHTTPStatus {
		t.Fatalf("device preflight error = %v (%q)", err, ErrorCodeOf(err))
	}
	// M2 exposes a typed HTTP-status error here but does not preserve the numeric
	// status or activation business code. Keep the diagnostic conservative
	// rather than calling a generic activation failure an auth rejection.
	if len(resolution.Diagnostics.Attempts) != 1 ||
		resolution.Diagnostics.Attempts[0].Stage != "device" ||
		resolution.Diagnostics.Attempts[0].Failure != PlaybackFailureHTTPStatus {
		t.Fatalf("device preflight diagnostics = %+v", resolution.Diagnostics)
	}
	if got := server.callSnapshot(); fmt.Sprint(got) != fmt.Sprint([]string{"/activate"}) {
		t.Fatalf("device preflight failure continued playback routes: %v", got)
	}
}

type playbackFaultDeviceProtocol struct {
	DeviceProtocol
	registrationBuildErr error
	activationBuildErr   error
}

func (p playbackFaultDeviceProtocol) BuildRegistrationRequest(profile DeviceProfile, now time.Time) (*http.Request, error) {
	if p.registrationBuildErr != nil {
		return nil, p.registrationBuildErr
	}
	return p.DeviceProtocol.BuildRegistrationRequest(profile, now)
}

func (p playbackFaultDeviceProtocol) BuildActivationRequest(profile DeviceProfile, now time.Time) (*http.Request, error) {
	if p.activationBuildErr != nil {
		return nil, p.activationBuildErr
	}
	return p.DeviceProtocol.BuildActivationRequest(profile, now)
}

func newRegisteredPlaybackProfile(t *testing.T) Profile {
	t.Helper()
	now := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)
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
	return stored
}

func TestPlaybackPreSignedLegacyHostOverrideRejectedBeforeTransport(t *testing.T) {
	episodeID := "episode-legacy-host-override"
	protocol := &playbackFixtureProtocol{
		candidates:    make(map[PlaybackRoute]PlaybackCandidate),
		parseErrors:   make(map[PlaybackRoute]error),
		unavailable:   map[PlaybackRoute]bool{PlaybackRouteVideoTab: true},
		routeAttempts: map[PlaybackRoute]int{PlaybackRouteVideoTab: 1},
		hostOverride:  map[PlaybackRoute]string{PlaybackRouteLegacy: "override.invalid"},
	}
	server := newPlaybackFixtureServer()
	server.responses["/single_v5"] = playbackFixtureResponse{status: http.StatusOK, body: ""}
	server.responses["/multi_v5"] = playbackFixtureResponse{status: http.StatusOK, body: ""}
	server.responses["/video_tab"] = playbackFixtureResponse{status: http.StatusNotFound, body: "unavailable"}
	client := newPlaybackFixtureClient(t, protocol, server, 0, 2*time.Second)

	resolution, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
	if ErrorCodeOf(err) != CodeSignatureInvalid {
		t.Fatalf("Legacy Host override error = %v (%q), want signature_invalid", err, ErrorCodeOf(err))
	}
	wantCalls := []string{"/activate", "/video_tab", "/single_v5", "/single_v5", "/dynamic_v5", "/multi_v5", "/multi_v5", "/no_scene_multi_v5"}
	if got := server.callSnapshot(); fmt.Sprint(got) != fmt.Sprint(wantCalls) {
		t.Fatalf("Host-override request reached transport or unexpected route was sent: got %v, want %v", got, wantCalls)
	}
	last := resolution.Diagnostics.Attempts[len(resolution.Diagnostics.Attempts)-1]
	if last.Route != PlaybackRouteLegacy || last.Failure != PlaybackFailureSignature {
		t.Fatalf("Host override was not diagnosed as terminal signature failure: %+v", last)
	}
}

func TestPlaybackPreSignedFallbackHostOverrideRejectedBeforeTransport(t *testing.T) {
	episodeID := "episode-fallback-host-override"
	primary := playbackCandidate(episodeID, playbackClearStream("720p", "bytevc2", "primary"))
	primary.FallbackAPI = "https://play.fqnovel.com/api?signature=private"
	protocol := &playbackFixtureProtocol{
		candidates:           map[PlaybackRoute]PlaybackCandidate{PlaybackRouteSingleV5: primary},
		parseErrors:          make(map[PlaybackRoute]error),
		unavailable:          make(map[PlaybackRoute]bool),
		fallbackHostOverride: "override.invalid",
		fallbackCandidate:    playbackCandidate(episodeID, playbackClearStream("720p", "h264", "fallback")),
	}
	server := newPlaybackFixtureServer()
	server.responses["/single_v5"] = playbackFixtureResponse{status: http.StatusOK, body: "valid"}
	client := newPlaybackFixtureClient(t, protocol, server, 0, time.Second)

	resolution, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{
		Capabilities: PlaybackCapabilities{SupportedCodecs: []string{"h264"}},
	})
	if ErrorCodeOf(err) != CodeSignatureInvalid {
		t.Fatalf("fallback Host override error = %v (%q), want signature_invalid", err, ErrorCodeOf(err))
	}
	if got := server.callSnapshot(); fmt.Sprint(got) != fmt.Sprint([]string{"/activate", "/video_tab", "/video_tab_alt", "/single_v5"}) {
		t.Fatalf("fallback Host-override request reached transport or later route ran: %v", got)
	}
	last := resolution.Diagnostics.Attempts[len(resolution.Diagnostics.Attempts)-1]
	if !last.Fallback || last.Failure != PlaybackFailureSignature {
		t.Fatalf("fallback Host override was not diagnosed as terminal signature failure: %+v", last)
	}
}

func TestPlaybackPreflightPreservesStableCoreErrorCodes(t *testing.T) {
	baseDeviceProtocol := &fixtureDeviceProtocol{origin: "https://fixture.invalid"}
	tests := []struct {
		name           string
		store          ProfileStore
		deviceProtocol DeviceProtocol
		want           ErrorCode
	}{
		{
			name:  "registration request build",
			store: &playbackMemoryStore{},
			deviceProtocol: playbackFaultDeviceProtocol{
				DeviceProtocol:       baseDeviceProtocol,
				registrationBuildErr: errors.New("registration builder failed"),
			},
			want: CodeDeviceRegistration,
		},
		{
			name:           "profile store load",
			store:          &playbackMemoryStore{loadErr: errors.New("profile store load failed")},
			deviceProtocol: baseDeviceProtocol,
			want:           CodeProfileStore,
		},
		{
			name:           "profile store save",
			store:          &playbackMemoryStore{saveErr: errors.New("profile store save failed")},
			deviceProtocol: baseDeviceProtocol,
			want:           CodeProfileStore,
		},
		{
			name:           "profile store unavailable",
			store:          nil,
			deviceProtocol: baseDeviceProtocol,
			want:           CodeProfileStoreUnavailable,
		},
		{
			name:           "profile decode invalid",
			store:          &playbackMemoryStore{profile: Profile{SchemaVersion: deviceProfileSchemaVersion, Data: []byte("{broken")}},
			deviceProtocol: baseDeviceProtocol,
			want:           CodeProfileInvalid,
		},
		{
			name:  "activation request build",
			store: &playbackMemoryStore{profile: newRegisteredPlaybackProfile(t)},
			deviceProtocol: playbackFaultDeviceProtocol{
				DeviceProtocol:     baseDeviceProtocol,
				activationBuildErr: errors.New("activation builder failed"),
			},
			want: CodeDeviceActivation,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			protocol := &playbackFixtureProtocol{
				candidates:  make(map[PlaybackRoute]PlaybackCandidate),
				parseErrors: make(map[PlaybackRoute]error),
				unavailable: make(map[PlaybackRoute]bool),
			}
			server := newPlaybackFixtureServer()
			client := newPlaybackFixtureClientWithDependencies(t, protocol, server, 0, time.Second, test.store, test.deviceProtocol, &fixtureSigner{})

			_, err := client.ResolvePlayback(context.Background(), "episode-preflight-error", PlaybackOptions{})
			if got := ErrorCodeOf(err); got != test.want {
				t.Fatalf("preflight ErrorCode = %q, want %q (err=%v)", got, test.want, err)
			}
			if calls := server.callSnapshot(); len(calls) != 0 {
				t.Fatalf("preflight error sent network requests: %v", calls)
			}
		})
	}
}

func TestPlaybackMissingProfileTriggersRegistrationInsteadOfPublicProfileNotFound(t *testing.T) {
	episodeID := "episode-register-from-missing-profile"
	protocol := &playbackFixtureProtocol{
		candidates: map[PlaybackRoute]PlaybackCandidate{
			PlaybackRouteSingleV5: playbackCandidate(episodeID, playbackClearStream("720p", "h264", "registered")),
		},
		parseErrors: make(map[PlaybackRoute]error),
		unavailable: make(map[PlaybackRoute]bool),
	}
	server := newPlaybackFixtureServer()
	server.responses["/register"] = playbackFixtureResponse{
		status: http.StatusOK,
		body:   `{"device_id_str":"new-device-id","install_id_str":"new-install-id"}`,
	}
	server.responses["/single_v5"] = playbackFixtureResponse{status: http.StatusOK, body: "valid"}
	store := &playbackMemoryStore{}
	client := newPlaybackFixtureClientWithDependencies(t, protocol, server, 0, time.Second, store,
		&fixtureDeviceProtocol{origin: "https://fixture.invalid"}, &fixtureSigner{})

	resolution, err := client.ResolvePlayback(context.Background(), episodeID, PlaybackOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if resolution.Diagnostics.SelectedRoute != PlaybackRouteSingleV5 {
		t.Fatalf("selected route = %q, want single V5", resolution.Diagnostics.SelectedRoute)
	}
	want := []string{"/register", "/activate", "/video_tab", "/video_tab_alt", "/single_v5"}
	if got := server.callSnapshot(); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("missing profile did not follow registration lifecycle: got %v want %v", got, want)
	}
}
