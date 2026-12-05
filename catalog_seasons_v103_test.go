package core

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestV103SeriesSeasonsRequestAndParserContract(t *testing.T) {
	profile := v103TestProfile(t)
	protocol := v103Protocol()
	now := time.Date(2026, 12, 4, 11, 12, 13, 456000000, time.UTC)
	const seriesID = "7100000000000701"
	const sessionID = "9c858901-8a57-4791-81fe-4c455b099bc9"

	request, err := protocol.BuildSeriesSeasonsRequest(profile, seriesID, sessionID, now)
	if err != nil {
		t.Fatal(err)
	}
	if request.Method != http.MethodGet || request.URL.Path != v103SearchPlanPath {
		t.Fatalf("series seasons target = %s %s", request.Method, request.URL)
	}
	query, err := url.ParseQuery(request.URL.RawQuery)
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{
		"book_id": seriesID, "from": "single_col_same_ip_series",
		"scene": "10", "session_uuid": sessionID, "user_is_login": "0",
		"filter_ids": seriesID,
	} {
		if query.Get(key) != want {
			t.Errorf("%s = %q, want %q", key, query.Get(key), want)
		}
	}
	if !strings.HasSuffix(request.URL.RawQuery, "ts=1796382733&_rticket=1796382733456") {
		t.Fatalf("series-seasons timestamp suffix = %s", request.URL.RawQuery)
	}
	if _, err := NewV103Signer().Sign(context.Background(), SigningInput{
		Method: request.Method, URL: request.URL.String(), Profile: profile,
	}); err != nil {
		t.Fatalf("V103 signer rejected series-seasons plan endpoint: %v", err)
	}

	body := []byte(`{"code":"0","data":[
		{"show_type":401,"video_data":[{"series_id":"7100000000000709","title":"Unrelated cell"}]},
		{"show_type":"547","video_data":[
			{"series_id_str":"7100000000000703","title":" Season Two ","cover":"https://media.example/2.jpg","episode_cnt":"12","season_index":"2","series_status":"3"},
			{"series_id":7100000000000702,"series_title":"Season One","series_cover":"https://media.example/1.jpg","episode_cnt":10,"season_index":1}
		]}
	]}`)
	seasons, err := protocol.ParseSeriesSeasonsResponse(http.StatusOK, body)
	if err != nil {
		t.Fatal(err)
	}
	if len(seasons) != 2 || seasons[0].SeriesID != "7100000000000703" ||
		seasons[0].Title != "Season Two" || seasons[0].Index != 2 ||
		seasons[0].EpisodeCount != 12 || seasons[0].Status != 3 ||
		seasons[1].SeriesID != "7100000000000702" || seasons[1].Title != "Season One" ||
		seasons[1].CoverURL != "https://media.example/1.jpg" {
		t.Fatalf("series seasons = %#v", seasons)
	}

	empty, err := protocol.ParseSeriesSeasonsResponse(http.StatusOK, []byte(`{"code":0,"data":[{"show_type":401,"video_data":[{"series_id":"7100000000000709","title":"Other"}]}]}`))
	if err != nil || empty == nil || len(empty) != 0 {
		t.Fatalf("unrelated cells result = %#v err=%v", empty, err)
	}
}

func TestV103SeriesSeasonsAggregateBudgetCountsRowsWithoutIDs(t *testing.T) {
	protocol := v103Protocol()
	makeBody := func(first, second int) []byte {
		rows := func(count int) string {
			parts := make([]string, count)
			for i := range parts {
				parts[i] = `{"title":"row without a series ID"}`
			}
			return strings.Join(parts, ",")
		}
		return []byte(`{"code":0,"data":[
			{"show_type":547,"video_data":[` + rows(first) + `]},
			{"show_type":547,"video_data":[` + rows(second) + `]}
		]}`)
	}
	if got, err := protocol.ParseSeriesSeasonsResponse(http.StatusOK, makeBody(50, 50)); err != nil || len(got) != 0 {
		t.Fatalf("exact aggregate row limit = %#v, err=%v", got, err)
	}
	if _, err := protocol.ParseSeriesSeasonsResponse(http.StatusOK, makeBody(50, 51)); err == nil {
		t.Fatal("aggregate season rows above the limit were accepted when rows had no usable IDs")
	}
}

func TestV103SeriesSeasonsRejectsInvalidRequestsAndResponses(t *testing.T) {
	profile := v103TestProfile(t)
	protocol := v103Protocol()
	now := time.Date(2026, 12, 4, 11, 12, 13, 0, time.UTC)
	const validSession = "9c858901-8a57-4791-81fe-4c455b099bc9"
	for _, test := range []struct {
		series, session string
		now             time.Time
	}{
		{"bad", validSession, now},
		{"7100000000000701", "not-a-uuid", now},
		{"7100000000000701", validSession, time.Time{}},
	} {
		if _, err := protocol.BuildSeriesSeasonsRequest(profile, test.series, test.session, test.now); err == nil {
			t.Errorf("accepted invalid series-seasons request: %#v", test)
		}
	}
	for _, test := range []struct {
		status int
		body   string
	}{
		{http.StatusBadGateway, `{}`},
		{http.StatusOK, "not-json"},
		{http.StatusOK, `{"code":10001,"data":[]}`},
		{http.StatusOK, `{"code":0,"data":[{"show_type":"bad"}]}`},
		{http.StatusOK, `{"code":0,"data":[{"show_type":547,"video_data":[{"series_id":"bad","title":"bad"}]}]}`},
		{http.StatusOK, `{"code":0,"data":[{"show_type":547,"video_data":[{"series_id":"7100000000000701","episode_cnt":"many"}]}]}`},
		{http.StatusOK, `{"code":0,"data":[{"show_type":547,"video_data":[{"series_id":"7100000000000701","cover":"javascript:alert(1)"}]}]}`},
	} {
		if _, err := protocol.ParseSeriesSeasonsResponse(test.status, []byte(test.body)); err == nil {
			t.Errorf("accepted invalid series-seasons response status=%d body=%q", test.status, test.body)
		}
	}
	cells := make([]string, maxCatalogSeriesSeasonCells+1)
	for i := range cells {
		cells[i] = `{"show_type":401}`
	}
	tooMany := `{"code":0,"data":[` + strings.Join(cells, ",") + `]}`
	if _, err := protocol.ParseSeriesSeasonsResponse(http.StatusOK, []byte(tooMany)); err == nil {
		t.Fatal("oversized series-seasons cell list was accepted")
	}
	rows := make([]string, maxCatalogSeriesSeasons+1)
	for i := range rows {
		rows[i] = `{"series_id":"7100000000000701","title":"Season"}`
	}
	tooManyRows := `{"code":0,"data":[{"show_type":547,"video_data":[` + strings.Join(rows, ",") + `]}]}`
	if _, err := protocol.ParseSeriesSeasonsResponse(http.StatusOK, []byte(tooManyRows)); err == nil {
		t.Fatal("oversized series-seasons row list was accepted")
	}
}

func TestSeriesSeasonsUsesCoreLifecycleAndSignedRequest(t *testing.T) {
	var requests []string
	var receivedSession string
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/register":
			_, _ = w.Write([]byte(`{"device_id_str":"device-fixture-01","install_id_str":"install-fixture-01"}`))
		case "/activate":
			w.WriteHeader(http.StatusNoContent)
		case v103SearchPlanPath:
			query := r.URL.Query()
			receivedSession = query.Get("session_uuid")
			if r.Method != http.MethodGet || query.Get("book_id") != "7100000000000701" ||
				query.Get("from") != "single_col_same_ip_series" || query.Get("scene") != "10" ||
				query.Get("user_is_login") != "0" || query.Get("filter_ids") != "7100000000000701" ||
				!validCatalogSessionUUID(receivedSession) || r.Header.Get("x-medusa") == "" {
				t.Errorf("unexpected signed series-seasons request: %s headers=%v", r.URL, r.Header)
			}
			_, _ = w.Write([]byte(`{"code":0,"data":[
				{"show_type":547,"cell_name":"系列剧","video_data":[
					{"series_id":"7100000000000702","title":"Second Season","season_index":2,"episode_cnt":16},
					{"series_id":"7100000000000701","title":"First Season","season_index":1,"episode_cnt":12}
				]}
			]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	protocol := V103CatalogProtocol{APIOrigin: server.URL, RandomInt31: func() (int32, error) { return 17, nil }}
	deviceProtocol := &fixtureDeviceProtocol{origin: server.URL}
	client, err := NewClient(Options{
		RoundTripper: server.Client().Transport, ProfileStore: &memoryProfileStore{}, Device: testDevice(),
		DeviceProtocol: deviceProtocol, CatalogExtrasProtocol: protocol, Signer: NewV103Signer(),
		RequestBudget: 3, MaxConcurrentRequests: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	if _, err := client.GetSeriesSeasons(context.Background(), "bad"); ErrorCodeOf(err) != CodeInvalidArgument {
		t.Fatalf("invalid series ID error = %v", err)
	}
	seasons, err := client.GetSeriesSeasons(context.Background(), "7100000000000701")
	if err != nil {
		t.Fatal(err)
	}
	if len(seasons) != 2 || seasons[0].SeriesID != "7100000000000701" ||
		seasons[1].SeriesID != "7100000000000702" {
		t.Fatalf("series seasons = %#v", seasons)
	}
	if receivedSession == "" || deviceProtocol.registrations.Load() != 1 || deviceProtocol.activations.Load() != 1 {
		t.Fatalf("session=%q registrations=%d activations=%d", receivedSession, deviceProtocol.registrations.Load(), deviceProtocol.activations.Load())
	}
	want := "POST /register,GET /activate,GET " + v103SearchPlanPath
	if got := strings.Join(requests, ","); got != want {
		t.Fatalf("request sequence = %s, want %s", got, want)
	}
}
