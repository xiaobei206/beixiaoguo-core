package core

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestV103CatalogAlbumRequestParserAndSigning(t *testing.T) {
	profile := v103TestProfile(t)
	protocol := v103Protocol()
	now := time.Date(2026, 12, 4, 12, 30, 15, 123000000, time.UTC)
	request, err := protocol.BuildCatalogAlbumRequest(profile, "7100000000000801", now)
	if err != nil {
		t.Fatal(err)
	}
	if request.Method != http.MethodPost || request.URL.Path != v103AlbumPath {
		t.Fatalf("album request = %s", request.URL)
	}
	if request.Header.Get("Content-Type") == "" || request.Header.Get("x-ss-stub") == "" {
		t.Fatalf("headers = %v", request.Header)
	}
	var requestBody map[string]any
	if err := json.NewDecoder(request.Body).Decode(&requestBody); err != nil {
		t.Fatal(err)
	}
	_ = request.Body.Close()
	if requestBody["album_id"] != "7100000000000801" || requestBody["need_video_detail_info"] != true {
		t.Fatalf("request body = %#v", requestBody)
	}
	biz := requestBody["biz_param"].(map[string]any)
	if biz["video_platform"] != float64(3) {
		t.Fatalf("biz_param = %#v", biz)
	}
	request, err = protocol.BuildCatalogAlbumRequest(profile, "7100000000000801", now)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := io.ReadAll(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	_ = request.Body.Close()
	signed, err := NewV103Signer().Sign(context.Background(), SigningInput{
		Method: request.Method, URL: request.URL.String(), Body: encoded, Profile: profile,
	})
	if err != nil {
		t.Fatalf("album signer: %v", err)
	}
	if signed.Headers.Get("x-medusa") == "" || request.Header.Get("x-ss-stub") == "" {
		t.Fatalf("signature headers = %v; request headers = %v", signed.Headers, request.Header)
	}

	albumData := []byte(`{"album_id_str":"7100000000000801","album_title":" Collection ","album_cover":"https://media.example/a.jpg?x-expires=1796420000","album_intro":"line one\nline two","season_cnt":"2","series_list":[{"series_id_str":"7100000000000802","series_title":"Season 1","season_index":"1","series_cover":"https://media.example/s1.jpg","episode_cnt":"24","series_status":1},{"series_id":7100000000000803,"series_title":"Season 2","season_index":2,"episode_cnt":0,"series_status":"2"}]}`)
	wire, _ := json.Marshal(map[string]any{
		"code": 0,
		"data": map[string]any{"album_data": json.RawMessage(albumData)},
	})
	album, err := protocol.ParseCatalogAlbumResponse(http.StatusOK, wire, "7100000000000801")
	if err != nil {
		t.Fatal(err)
	}
	if album.Title != "Collection" || album.Description != "line one line two" || album.SeasonCount != 2 ||
		len(album.Seasons) != 2 || album.Seasons[0].SeriesID != "7100000000000802" ||
		album.Seasons[1].SeriesID != "7100000000000803" || album.CoverExpiresAt.Unix() != 1796420000 {
		t.Fatalf("album = %#v", album)
	}

	stringWrapped, _ := json.Marshal(map[string]any{
		"code": "0",
		"data": map[string]any{"album_data": string(albumData)},
	})
	if _, err := protocol.ParseCatalogAlbumResponse(http.StatusOK, stringWrapped, "7100000000000801"); err != nil {
		t.Fatalf("string album_data: %v", err)
	}
	fallback := []byte(`{"code":0,"data":{"album_data":{"album_id":"7100000000000801","video_list":[{"series_id":"7100000000000804","series_title":"Fallback"}]}}}`)
	got, err := protocol.ParseCatalogAlbumResponse(http.StatusOK, fallback, "7100000000000801")
	if err != nil || len(got.Seasons) != 1 || got.Seasons[0].SeriesID != "7100000000000804" {
		t.Fatalf("fallback album = %#v, err = %v", got, err)
	}
	empty := []byte(`{"code":0,"data":{"album_data":{"album_id":"7100000000000801"}}}`)
	got, err = protocol.ParseCatalogAlbumResponse(http.StatusOK, empty, "7100000000000801")
	if err != nil || len(got.Seasons) != 0 {
		t.Fatalf("empty seasons = %#v, err = %v", got.Seasons, err)
	}
}

func TestV103CatalogAlbumRejectsInvalidPayloadsAndBounds(t *testing.T) {
	protocol := v103Protocol()
	for _, sample := range []struct {
		status int
		body   string
	}{
		{http.StatusBadGateway, `{}`},
		{http.StatusOK, "not-json"},
		{http.StatusOK, `{"code":101001,"message":"anonymous denied","data":{}}`},
		{http.StatusOK, `{"code":0,"data":{"album_data":"not-json"}}`},
		{http.StatusOK, `{"code":0,"data":{"album_data":{"album_id":"7100000000000999"}}}`},
		{http.StatusOK, `{"code":0,"data":{"album_data":{"album_id":"7100000000000801","series_list":[{"series_id":"bad"}]}}}`},
	} {
		if _, err := protocol.ParseCatalogAlbumResponse(sample.status, []byte(sample.body), "7100000000000801"); err == nil {
			t.Errorf("accepted sample %q", sample.body)
		}
	}
	rows := make([]string, maxCatalogAlbumSeasons+1)
	for index := range rows {
		rows[index] = `{"series_id":"7100000000000802"}`
	}
	tooMany := `{"code":0,"data":{"album_data":{"album_id":"7100000000000801","series_list":[` +
		strings.Join(rows, ",") + `]}}}`
	if _, err := protocol.ParseCatalogAlbumResponse(http.StatusOK, []byte(tooMany), "7100000000000801"); err == nil {
		t.Fatal("oversized seasons accepted")
	}
	if _, err := protocol.BuildCatalogAlbumRequest(v103TestProfile(t), "bad", time.Now()); err == nil {
		t.Fatal("bad album ID accepted")
	}
}

func TestGetCatalogAlbumUsesLifecycleAndSignedTransport(t *testing.T) {
	var requests []string
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/register":
			_, _ = w.Write([]byte(`{"device_id_str":"device-fixture-01","install_id_str":"install-fixture-01"}`))
		case "/activate":
			w.WriteHeader(http.StatusNoContent)
		case v103AlbumPath:
			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Errorf("read body: %v", err)
			}
			if r.Method != http.MethodPost || r.Header.Get("x-medusa") == "" ||
				r.Header.Get("x-ss-stub") == "" || !strings.Contains(string(body), "7100000000000801") {
				t.Errorf("unexpected album request: %s headers=%v body=%s", r.URL, r.Header, body)
			}
			_, _ = w.Write([]byte(`{"code":0,"data":{"album_data":{"album_id":"7100000000000801","album_title":"Core Album","series_list":[{"series_id":"7100000000000802","series_title":"Core Season","season_index":1}]}}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	protocol := V103CatalogProtocol{
		APIOrigin:   server.URL,
		RandomInt31: func() (int32, error) { return 9, nil },
	}
	deviceProtocol := &fixtureDeviceProtocol{origin: server.URL}
	client, err := NewClient(Options{
		RoundTripper:          server.Client().Transport,
		ProfileStore:          &memoryProfileStore{},
		Device:                testDevice(),
		DeviceProtocol:        deviceProtocol,
		CatalogExtrasProtocol: protocol,
		Signer:                NewV103Signer(),
		RequestBudget:         3,
		MaxConcurrentRequests: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if _, err := client.GetCatalogAlbum(context.Background(), "bad"); ErrorCodeOf(err) != CodeInvalidArgument {
		t.Fatalf("bad ID error = %v", err)
	}
	album, err := client.GetCatalogAlbum(context.Background(), "7100000000000801")
	if err != nil {
		t.Fatal(err)
	}
	if album.Title != "Core Album" || len(album.Seasons) != 1 || album.Seasons[0].SeriesID != "7100000000000802" {
		t.Fatalf("album = %#v", album)
	}
	want := "POST /register,GET /activate,POST " + v103AlbumPath
	if got := strings.Join(requests, ","); got != want {
		t.Fatalf("request sequence = %s, want %s", got, want)
	}
}

func TestV103CatalogAlbumPreflightsSeasonArrayBeforeExpansion(t *testing.T) {
	rows := make([]string, maxCatalogAlbumSeasons+1)
	for i := range rows {
		rows[i] = `{}`
	}
	body := `{"code":0,"data":{"album_data":{"album_id":"7100000000000801","series_list":[` + strings.Join(rows, ",") + `]}}}`
	if _, err := v103Protocol().ParseCatalogAlbumResponse(http.StatusOK, []byte(body), "7100000000000801"); err == nil {
		t.Fatal("oversized album season array accepted")
	}
}
