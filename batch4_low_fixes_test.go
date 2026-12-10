package core

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestV103TTEncryptUsesFreshRandomSeedPerCall(t *testing.T) {
	first, err := v103TTEncrypt([]byte("same-payload"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := v103TTEncrypt([]byte("same-payload"))
	if err != nil {
		t.Fatal(err)
	}
	if len(first) < 38 || len(second) < 38 {
		t.Fatalf("unexpected envelope lengths: %d / %d", len(first), len(second))
	}
	if bytes.Equal(first[6:38], second[6:38]) {
		t.Fatal("v103TTEncrypt reused identical static seed across calls")
	}
}

func TestDeviceHeartbeatRecoversAfterSystemClockRollback(t *testing.T) {
	clock := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	var heartbeats int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case v103RegisterPath:
			heartbeats++
			_, _ = w.Write([]byte(`{"device_id_str":"7100000000000011","install_id_str":"7200000000000022","klink_egdi":"recovered-egdi"}`))
		case v103ActivationPath:
			w.WriteHeader(http.StatusOK)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	store := &memoryProfileStore{}
	profile := v103TestProfile(t)
	profile.DeviceID = "7100000000000011"
	profile.InstallID = "7200000000000022"
	profile.LastDeviceHeartbeatAttemptAt = clock.Add(24 * time.Hour).UnixMilli()
	stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Save(context.Background(), stored); err != nil {
		t.Fatal(err)
	}

	client, err := NewClient(Options{
		RoundTripper:   server.Client().Transport,
		ProfileStore:   store,
		Device:         testDevice(),
		DeviceProtocol: V103DeviceProtocol{RegisterOrigin: server.URL, ActivationOrigin: server.URL},
		Clock:          func() time.Time { return clock },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	got, err := client.EnsureActiveDevice(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if heartbeats != 1 || got.KlinkEGDI != "recovered-egdi" || got.LastDeviceHeartbeatAttemptAt != clock.UnixMilli() {
		t.Fatalf("clock rollback blocked heartbeat: calls=%d profile=%+v", heartbeats, got)
	}
}

func TestTransportEmptyMethodSameOriginRedirectAndMaxRedirectCode(t *testing.T) {
	t.Run("empty method follows same-origin redirect", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/start" {
				http.Redirect(w, r, "/done", http.StatusFound)
				return
			}
			_, _ = io.WriteString(w, "ok")
		}))
		defer server.Close()
		client, err := NewClient(Options{RoundTripper: server.Client().Transport})
		if err != nil {
			t.Fatal(err)
		}
		defer client.Close()
		req, _ := http.NewRequest(http.MethodGet, server.URL+"/start", nil)
		req.Method = ""
		resp, err := client.Do(context.Background(), req)
		if err != nil {
			t.Fatalf("empty-method same-origin redirect failed: %v", err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status=%d, want 200", resp.StatusCode)
		}
	})

	t.Run("redirect loop classified as redirect_rejected", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/loop", http.StatusFound)
		}))
		defer server.Close()
		client, err := NewClient(Options{RoundTripper: server.Client().Transport, RequestBudget: 20})
		if err != nil {
			t.Fatal(err)
		}
		defer client.Close()
		req, _ := http.NewRequest(http.MethodGet, server.URL+"/loop", nil)
		_, err = client.Do(context.Background(), req)
		if got := ErrorCodeOf(err); got != CodeRedirectRejected {
			t.Fatalf("redirect loop error code=%q, want %q (err=%v)", got, CodeRedirectRejected, err)
		}
	})
}

func TestV103SeriesLegacyFallbackDoesNotJumpBackToAPI3V5(t *testing.T) {
	var hosts []string
	signer := &v103FallbackTestSigner{}
	transport := testTransport(func(request *http.Request) (*http.Response, error) {
		switch request.URL.Path {
		case "/register":
			return v103FallbackResponse(request, http.StatusOK, []byte(`{"device_id_str":"device-fixture-01","install_id_str":"install-fixture-01"}`)), nil
		case "/activate":
			return v103FallbackResponse(request, http.StatusNoContent, nil), nil
		case v103SeriesPath:
			hosts = append(hosts, request.URL.Host)
			_, hasTS := request.URL.Query()["ts"]
			if !hasTS {
				return v103FallbackResponse(request, http.StatusNotFound, []byte("not found")), nil
			}
			return v103FallbackResponse(request, http.StatusServiceUnavailable, []byte("down")), nil
		}
		return nil, http.ErrHandlerTimeout
	})
	client := newV103FallbackTestClient(t, V103CatalogProtocol{}, signer, transport, 6)
	_, err := client.GetSeriesDetail(context.Background(), "7100000000000101")
	if ErrorCodeOf(err) != CodeHTTPStatus {
		t.Fatalf("error code=%q, want %q (err=%v)", ErrorCodeOf(err), CodeHTTPStatus, err)
	}
	if strings.Join(hosts, ",") != "api5-normal-sinfonlinea.fqnovel.com,api5-normal-sinfonlinea.fqnovel.com" {
		t.Fatalf("legacy fallback unexpectedly jumped back to api3: %#v", hosts)
	}
}

func TestV103PlaybackWireItemAcceptsM3U8AsFallbackURL(t *testing.T) {
	item := v103PlaybackWireItem{
		M3U8:       "https://media.invalid/stream.m3u8",
		Definition: "720p",
		Codec:      "h264",
	}
	candidate, err := item.toCandidate("")
	if err != nil {
		t.Fatal(err)
	}
	if !candidate.HLS || candidate.URL != "https://media.invalid/stream.m3u8" {
		t.Fatalf("M3U8 URL was not extracted: %+v", candidate)
	}
}

func TestDanmakuCursorUsesDistinctPrefixAndDecodesLegacyD1(t *testing.T) {
	c := danmakuCursor{
		Version:       1,
		SeriesID:      "7100000000000101",
		EpisodeID:     "7200000000000201",
		DurationMS:    90000,
		StartMS:       30000,
		ServiceCursor: "srv",
	}
	token, err := encodeDanmakuCursor(c)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(token, "dm1.") {
		t.Fatalf("danmaku cursor prefix=%q, want dm1.", token)
	}
	decoded, err := decodeDanmakuCursor(token)
	if err != nil || decoded != c {
		t.Fatalf("decoded dm1 cursor=%+v, err=%v", decoded, err)
	}
	legacy := "d1." + strings.TrimPrefix(token, "dm1.")
	decodedLegacy, err := decodeDanmakuCursor(legacy)
	if err != nil || decodedLegacy != c {
		t.Fatalf("decoded legacy d1 cursor=%+v, err=%v", decodedLegacy, err)
	}
}
