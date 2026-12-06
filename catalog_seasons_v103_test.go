package core

import (
	"context"
	"encoding/json"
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
		case v103SeriesPath:
			if r.Method != http.MethodPost || r.Header.Get("x-medusa") == "" {
				t.Errorf("unexpected signed series-detail request: %s headers=%v", r.URL, r.Header)
			}
			_, _ = w.Write([]byte(`{"code":0,"data":{"video_data":{
				"series_id_str":"7100000000000701","series_title":"First Season",
				"episode_cnt":12,"series_status":3,"is_multi_season":true,
				"season_index":1,"video_list":[]
			}}}`))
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
					{"series_id":"7100000000000701","title":"First Season","season_index":1,"episode_cnt":12,"series_status":0}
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
		DeviceProtocol: deviceProtocol, CatalogProtocol: protocol, CatalogExtrasProtocol: protocol,
		SeriesProtocol: protocol, Signer: NewV103Signer(),
		RequestBudget: 1, MaxConcurrentRequests: 1,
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
		seasons[0].Status != 3 || seasons[1].SeriesID != "7100000000000702" {
		t.Fatalf("series seasons = %#v", seasons)
	}
	if receivedSession == "" || deviceProtocol.registrations.Load() != 1 || deviceProtocol.activations.Load() != 1 {
		t.Fatalf("session=%q registrations=%d activations=%d", receivedSession, deviceProtocol.registrations.Load(), deviceProtocol.activations.Load())
	}
	want := "POST /register,GET /activate,POST " + v103SeriesPath + ",GET " + v103SearchPlanPath
	if got := strings.Join(requests, ","); got != want {
		t.Fatalf("request sequence = %s, want %s", got, want)
	}
}

func TestCatalogSeasonTitleBaseAndMatching(t *testing.T) {
	for _, test := range []struct {
		title string
		want  string
	}{
		{" 星河长夜归人终 第二季 ", "星河长夜归人终"},
		{"星河长夜归人终第 3 部", "星河长夜归人终"},
		{"星河长夜归人终4", "星河长夜归人终"},
		{"第2季", "第2季"},
		{"One Shot", "One Shot"},
	} {
		if got := catalogSeasonBaseTitle(test.title); got != test.want {
			t.Errorf("catalogSeasonBaseTitle(%q) = %q, want %q", test.title, got, test.want)
		}
	}
	if !catalogSeasonTitleMatches("星河长夜归人终 第一季", "星河长夜归人终") ||
		!catalogSeasonTitleMatches("星河长夜归人终加长版", "星河长夜归人终") ||
		catalogSeasonTitleMatches("银河长夜归人终 第一季", "星河长夜归人终") {
		t.Fatal("season-title prefix matching did not preserve the reference behavior")
	}
}

func TestGetSeriesSeasonsFallsBackThroughSearchAndBatch(t *testing.T) {
	const currentID = "7100000000000701"
	const firstID = "7100000000000702"
	const wrongAlbumID = "7100000000000703"
	var requests []string
	var batchIDs string

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		switch {
		case r.URL.Path == "/register":
			_, _ = w.Write([]byte(`{"device_id_str":"device-fixture-01","install_id_str":"install-fixture-01"}`))
		case r.URL.Path == "/activate":
			w.WriteHeader(http.StatusNoContent)
		case r.URL.Path == v103SeriesPath:
			_, _ = w.Write([]byte(`{"code":0,"data":{"video_data":{
				"series_id_str":"7100000000000701","series_title":"星河长夜归人终 第二季",
				"episode_cnt":12,"series_status":2,"is_multi_season":true,
				"season_index":2,"related_album_id":"7300000000000701","video_list":[]
			}}}`))
		case r.URL.Path == v103SearchPlanPath:
			_, _ = w.Write([]byte(`{"code":0,"data":[{"show_type":401,"video_data":[]}]}`))
		case r.URL.Path == v103AlbumPath:
			w.WriteHeader(http.StatusBadGateway)
		case strings.HasPrefix(r.URL.Path, v103SearchPath):
			if r.URL.Query().Get("query") != "星河长夜归人" || r.URL.Query().Get("tab_type") != "11" {
				t.Errorf("search query was not shortened/pinned correctly: %s", r.URL)
			}
			_, _ = w.Write([]byte(`{"code":0,"search_tabs":[{"tab_type":11,"has_more":false,"data":[{"video_data":[{"video_detail":{"video_detail_list":[
				{"series_id":"7100000000000702","series_title":"星河长夜归人终 第一季","episode_cnt":12},
				{"series_id":"7100000000000703","series_title":"星河长夜归人终 第三季","episode_cnt":10}
			]}}]}]}]}`))
		case r.URL.Path == v103SeriesBatchPath:
			var body struct {
				SeriesIDs string `json:"series_id"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode batch request: %v", err)
			}
			batchIDs = body.SeriesIDs
			_, _ = w.Write([]byte(`{"code":0,"data":{
				"7100000000000702":{"video_data":{
					"series_id_str":"7100000000000702","series_title":"星河长夜归人终 第一季",
					"episode_cnt":12,"series_status":1,"season_index":1,
					"related_album_id":"7300000000000701","video_list":[]
				}},
				"7100000000000703":{"video_data":{
					"series_id_str":"7100000000000703","series_title":"星河长夜归人终 第三季",
					"episode_cnt":10,"series_status":1,"season_index":1,
					"related_album_id":"7300000000000999","video_list":[]
				}}
			}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	protocol := V103CatalogProtocol{APIOrigin: server.URL, RandomInt31: func() (int32, error) { return 23, nil }}
	deviceProtocol := &fixtureDeviceProtocol{origin: server.URL}
	client, err := NewClient(Options{
		RoundTripper: server.Client().Transport, ProfileStore: &memoryProfileStore{}, Device: testDevice(),
		DeviceProtocol: deviceProtocol, CatalogProtocol: protocol, CatalogExtrasProtocol: protocol,
		SeriesProtocol: protocol, Signer: NewV103Signer(), RequestBudget: 1,
		SeriesBatchRequestBudget: 1, MaxConcurrentRequests: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	seasons, err := client.GetSeriesSeasons(context.Background(), currentID)
	if err != nil {
		t.Fatal(err)
	}
	if len(seasons) != 2 || seasons[0].SeriesID != firstID || seasons[0].Index != 1 ||
		seasons[1].SeriesID != currentID || seasons[1].Index != 2 || seasons[1].Status != 2 {
		t.Fatalf("fallback seasons = %#v", seasons)
	}
	if batchIDs != firstID+","+wrongAlbumID {
		t.Fatalf("multi-detail candidates = %q, want title-matched candidates %q", batchIDs, firstID+","+wrongAlbumID)
	}
	want := []string{
		"POST /register", "GET /activate", "POST " + v103SeriesPath,
		"GET " + v103SearchPlanPath, "POST " + v103AlbumPath,
		"GET " + v103SearchPath, "POST " + v103SeriesBatchPath,
	}
	got := strings.Join(requests, "|")
	if !strings.Contains(got, "GET "+v103SearchPath) || len(requests) != len(want) {
		t.Fatalf("fallback request sequence = %v", requests)
	}
	for i, expected := range want {
		if requests[i] != expected {
			t.Fatalf("request %d = %q, want %q (all %v)", i, requests[i], expected, requests)
		}
	}
}

func TestGetSeriesSeasonsReturnsOnlyCurrentSingleSeasonWhenPlanCellMissing(t *testing.T) {
	var requests []string
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/register":
			_, _ = w.Write([]byte(`{"device_id_str":"device-fixture-01","install_id_str":"install-fixture-01"}`))
		case "/activate":
			w.WriteHeader(http.StatusNoContent)
		case v103SeriesPath:
			_, _ = w.Write([]byte(`{"code":0,"data":{"video_data":{
				"series_id_str":"7100000000000711","series_title":"Standalone Story",
				"episode_cnt":8,"series_status":1,"is_multi_season":false,
				"season_index":1,"video_list":[]
			}}}`))
		case v103SearchPlanPath:
			_, _ = w.Write([]byte(`{"code":0,"data":[{"show_type":401}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	protocol := V103CatalogProtocol{APIOrigin: server.URL, RandomInt31: func() (int32, error) { return 31, nil }}
	client, err := NewClient(Options{
		RoundTripper: server.Client().Transport, ProfileStore: &memoryProfileStore{}, Device: testDevice(),
		DeviceProtocol:  &fixtureDeviceProtocol{origin: server.URL},
		CatalogProtocol: protocol, CatalogExtrasProtocol: protocol, SeriesProtocol: protocol,
		Signer: NewV103Signer(), RequestBudget: 1, MaxConcurrentRequests: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	seasons, err := client.GetSeriesSeasons(context.Background(), "7100000000000711")
	if err != nil {
		t.Fatal(err)
	}
	if len(seasons) != 1 || seasons[0].SeriesID != "7100000000000711" ||
		seasons[0].Title != "Standalone Story" || seasons[0].EpisodeCount != 8 {
		t.Fatalf("single-season fallback = %#v", seasons)
	}
	if len(requests) != 4 || requests[2] != "POST "+v103SeriesPath || requests[3] != "GET "+v103SearchPlanPath {
		t.Fatalf("single-season path unexpectedly searched/fetched another endpoint: %v", requests)
	}
}

func TestGetSeriesSeasonsPrefersRelatedAlbumFallback(t *testing.T) {
	const currentID = "7100000000000731"
	const firstID = "7100000000000732"
	var requests []string

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/register":
			_, _ = w.Write([]byte(`{"device_id_str":"device-fixture-01","install_id_str":"install-fixture-01"}`))
		case "/activate":
			w.WriteHeader(http.StatusNoContent)
		case v103SeriesPath:
			_, _ = w.Write([]byte(`{"code":0,"data":{"video_data":{
				"series_id_str":"7100000000000731","series_title":"Album Story 第二季",
				"episode_cnt":16,"series_status":2,"is_multi_season":true,
				"season_index":2,"related_album_id":"7300000000000731","video_list":[]
			}}}`))
		case v103SearchPlanPath:
			_, _ = w.Write([]byte(`{"code":0,"data":[{"show_type":401}]}`))
		case v103AlbumPath:
			_, _ = w.Write([]byte(`{"code":0,"data":{"album_data":{
				"album_id_str":"7300000000000731","album_title":"Album Story","season_cnt":2,
				"series_list":[
					{"series_id_str":"7100000000000732","series_title":"Album Story 第一季","season_index":1,"episode_cnt":12,"series_status":1},
					{"series_id_str":"7100000000000731","series_title":"Album Story 第二季","season_index":2,"episode_cnt":16,"series_status":2}
				]
			}}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	protocol := V103CatalogProtocol{APIOrigin: server.URL, RandomInt31: func() (int32, error) { return 41, nil }}
	client, err := NewClient(Options{
		RoundTripper: server.Client().Transport, ProfileStore: &memoryProfileStore{}, Device: testDevice(),
		DeviceProtocol:  &fixtureDeviceProtocol{origin: server.URL},
		CatalogProtocol: protocol, CatalogExtrasProtocol: protocol, SeriesProtocol: protocol,
		Signer: NewV103Signer(), RequestBudget: 1, MaxConcurrentRequests: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	seasons, err := client.GetSeriesSeasons(context.Background(), currentID)
	if err != nil {
		t.Fatal(err)
	}
	if len(seasons) != 2 || seasons[0].SeriesID != firstID || seasons[0].Index != 1 ||
		seasons[1].SeriesID != currentID || seasons[1].Index != 2 {
		t.Fatalf("album fallback seasons = %#v", seasons)
	}
	want := []string{
		"POST /register", "GET /activate", "POST " + v103SeriesPath,
		"GET " + v103SearchPlanPath, "POST " + v103AlbumPath,
	}
	if strings.Join(requests, "|") != strings.Join(want, "|") {
		t.Fatalf("album fallback should short-circuit search: got %v want %v", requests, want)
	}
}

func TestSeriesSeasonsPreservesPlanOnlyCompatibilityWithoutSeriesProtocol(t *testing.T) {
	var requests []string
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/register":
			_, _ = w.Write([]byte(`{"device_id_str":"device-fixture-01","install_id_str":"install-fixture-01"}`))
		case "/activate":
			w.WriteHeader(http.StatusNoContent)
		case v103SearchPlanPath:
			_, _ = w.Write([]byte(`{"code":0,"data":[{"show_type":547,"video_data":[
				{"series_id":"7100000000000741","title":"Plan Only Season","season_index":1,"episode_cnt":6}
			]}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	protocol := V103CatalogProtocol{APIOrigin: server.URL, RandomInt31: func() (int32, error) { return 43, nil }}
	client, err := NewClient(Options{
		RoundTripper: server.Client().Transport, ProfileStore: &memoryProfileStore{}, Device: testDevice(),
		DeviceProtocol:        &fixtureDeviceProtocol{origin: server.URL},
		CatalogExtrasProtocol: protocol, Signer: NewV103Signer(),
		RequestBudget: 1, MaxConcurrentRequests: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	seasons, err := client.GetSeriesSeasons(context.Background(), "7100000000000741")
	if err != nil {
		t.Fatal(err)
	}
	if len(seasons) != 1 || seasons[0].SeriesID != "7100000000000741" ||
		seasons[0].Title != "Plan Only Season" || seasons[0].EpisodeCount != 6 {
		t.Fatalf("plan-only compatibility result = %#v", seasons)
	}
	want := "POST /register,GET /activate,GET " + v103SearchPlanPath
	if got := strings.Join(requests, ","); got != want {
		t.Fatalf("plan-only request sequence = %s, want %s", got, want)
	}
}
