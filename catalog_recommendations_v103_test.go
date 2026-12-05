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

func TestV103SeriesRecommendationsRequestAndParserContract(t *testing.T) {
	profile := v103TestProfile(t)
	protocol := v103Protocol()
	now := time.Date(2026, 12, 4, 11, 12, 13, 456000000, time.UTC)
	const sessionID = "9c858901-8a57-4791-81fe-4c455b099bc9"

	request, err := protocol.BuildSeriesRecommendationsRequest(profile, "7100000000000701", sessionID, now)
	if err != nil {
		t.Fatal(err)
	}
	if request.Method != http.MethodGet || request.URL.Path != v103SearchPlanPath {
		t.Fatalf("recommendations target = %s %s", request.Method, request.URL)
	}
	query, err := url.ParseQuery(request.URL.RawQuery)
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{
		"book_id": "7100000000000701", "from": "select_panel_recommend",
		"scene": "10", "session_uuid": sessionID, "user_is_login": "0",
	} {
		if query.Get(key) != want {
			t.Errorf("%s = %q, want %q", key, query.Get(key), want)
		}
	}
	if !strings.HasSuffix(request.URL.RawQuery, "ts=1796382733&_rticket=1796382733456") {
		t.Fatalf("recommendations timestamp suffix = %s", request.URL.RawQuery)
	}
	if _, err := NewV103Signer().Sign(context.Background(), SigningInput{Method: request.Method, URL: request.URL.String(), Profile: profile}); err != nil {
		t.Fatalf("V103 signer rejected plan endpoint: %v", err)
	}

	body := []byte(`{"code":"0","session_id":"outer-session","data":[
		{"show_type":401,"cell_name":"More good shows","cell_data":[
			{"series_id_str":"7100000000000702","series_title":"Fallback row"}
		]},
		{"show_type":"160","cell_name":"Related works","session_id":"related-session","video_data":[
			{"series_id_str":"7100000000000703","series_title":"  River Market ","series_intro":"line one\nline two","series_cover":"https://media.example/cover.jpg","episode_cnt":"12"},
			{"series_id":7100000000000704,"title":"Second related","cover":"https://media.example/second.jpg","episode_cnt":8}
		]}
	]}`)
	result, err := protocol.ParseSeriesRecommendationsResponse(http.StatusOK, body)
	if err != nil {
		t.Fatal(err)
	}
	if result.CellTitle != "Related works" || result.SessionID != "related-session" || len(result.Items) != 2 {
		t.Fatalf("recommendations result = %#v", result)
	}
	if result.Items[0].ID != "7100000000000703" || result.Items[0].Title != "River Market" ||
		result.Items[0].Description != "line one line two" || result.Items[0].EpisodeCount != 12 ||
		result.Items[1].ID != "7100000000000704" || result.Items[1].Title != "Second related" {
		t.Fatalf("recommendation items = %#v", result.Items)
	}

	fallback, err := protocol.ParseSeriesRecommendationsResponse(http.StatusOK, []byte(`{"code":0,"session_id":"top","data":[
		{"show_type":401,"cell_name":"Fallback","video_data":[{"series_id":"7100000000000705","title":"Fallback work"}]},
		{"show_type":402,"cell_name":"Later","video_data":[{"series_id":"7100000000000706","title":"Later work"}]}
	]}`))
	if err != nil || fallback.CellTitle != "Fallback" || fallback.SessionID != "top" || len(fallback.Items) != 1 || fallback.Items[0].ID != "7100000000000705" {
		t.Fatalf("fallback = %#v err=%v", fallback, err)
	}
}

func TestV103SeriesRecommendationsRejectsInvalidRequestsAndResponses(t *testing.T) {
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
		if _, err := protocol.BuildSeriesRecommendationsRequest(profile, test.series, test.session, test.now); err == nil {
			t.Errorf("accepted invalid plan request: %#v", test)
		}
	}
	for _, test := range []struct {
		status int
		body   string
	}{
		{http.StatusBadGateway, `{}`},
		{http.StatusOK, "not-json"},
		{http.StatusOK, `{"code":10001,"data":[]} `},
		{http.StatusOK, `{"code":0,"data":[{"show_type":"bad"}]} `},
		{http.StatusOK, `{"code":0,"data":[{"show_type":160,"video_data":[{"series_id":"bad","title":"bad"}]}]} `},
	} {
		if _, err := protocol.ParseSeriesRecommendationsResponse(test.status, []byte(test.body)); err == nil {
			t.Errorf("accepted invalid response status=%d body=%q", test.status, test.body)
		}
	}
	cells := make([]string, maxCatalogSeriesRecommendationCells+1)
	for i := range cells {
		cells[i] = `{}`
	}
	tooMany := `{"code":0,"data":[` + strings.Join(cells, ",") + `]}`
	if _, err := protocol.ParseSeriesRecommendationsResponse(http.StatusOK, []byte(tooMany)); err == nil {
		t.Fatal("oversized plan cell list was accepted")
	}
}

func TestSeriesRecommendationsUsesCoreLifecycleAndSignedRequest(t *testing.T) {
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
				query.Get("from") != "select_panel_recommend" || query.Get("scene") != "10" ||
				query.Get("user_is_login") != "0" || !validCatalogSessionUUID(receivedSession) || r.Header.Get("x-medusa") == "" {
				t.Errorf("unexpected signed recommendation request: %s headers=%v", r.URL, r.Header)
			}
			_, _ = w.Write([]byte(`{"code":0,"session_id":"outer-session","data":[
				{"show_type":160,"cell_name":"Related works","video_data":[
					{"series_id_str":"7100000000000702","series_title":"Related Work","episode_cnt":18}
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

	if _, err := client.GetSeriesRecommendations(context.Background(), "bad"); ErrorCodeOf(err) != CodeInvalidArgument {
		t.Fatalf("invalid series ID error = %v", err)
	}
	result, err := client.GetSeriesRecommendations(context.Background(), "7100000000000701")
	if err != nil {
		t.Fatal(err)
	}
	if result.CellTitle != "Related works" || result.SessionID != "outer-session" ||
		len(result.Items) != 1 || result.Items[0].ID != "7100000000000702" || result.Items[0].Title != "Related Work" {
		t.Fatalf("result = %#v", result)
	}
	if receivedSession == "" || deviceProtocol.registrations.Load() != 1 || deviceProtocol.activations.Load() != 1 {
		t.Fatalf("session=%q registrations=%d activations=%d", receivedSession, deviceProtocol.registrations.Load(), deviceProtocol.activations.Load())
	}
	want := "POST /register,GET /activate,GET " + v103SearchPlanPath
	if got := strings.Join(requests, ","); got != want {
		t.Fatalf("request sequence = %s, want %s", got, want)
	}
}

func TestV103SeriesRecommendationsPreflightsCollectionsBeforeExpansion(t *testing.T) {
	cells := make([]string, maxCatalogSeriesRecommendationCells+1)
	for i := range cells {
		cells[i] = `{}`
	}
	body := `{"code":0,"data":[` + strings.Join(cells, ",") + `]}`
	if _, err := v103Protocol().ParseSeriesRecommendationsResponse(http.StatusOK, []byte(body)); err == nil {
		t.Fatal("oversized recommendation cells accepted")
	}

	rows := make([]string, maxCatalogSeriesRecommendations+1)
	for i := range rows {
		rows[i] = `{}`
	}
	body = `{"code":0,"data":[{"show_type":160,"video_data":[` + strings.Join(rows, ",") + `]}]}`
	if _, err := v103Protocol().ParseSeriesRecommendationsResponse(http.StatusOK, []byte(body)); err == nil {
		t.Fatal("oversized recommendation rows accepted")
	}
}

func TestV103SeriesRecommendationsPreflightsAggregateRowsAcrossCells(t *testing.T) {
	protocol := v103Protocol()
	row := `{"series_id":"7100000000000705","title":"Related work"}`
	rows := func(count int) string {
		return "[" + strings.TrimSuffix(strings.Repeat(row+",", count), ",") + "]"
	}
	body := func(first, second int) []byte {
		return []byte(`{"code":0,"data":[
			{"show_type":401,"video_data":` + rows(first) + `},
			{"show_type":160,"video_data":` + rows(second) + `}
		]}`)
	}

	if _, err := protocol.ParseSeriesRecommendationsResponse(http.StatusOK, body(50, 50)); err != nil {
		t.Fatalf("aggregate at exact limit rejected: %v", err)
	}
	if _, err := protocol.ParseSeriesRecommendationsResponse(http.StatusOK, body(51, 50)); err == nil {
		t.Fatal("aggregate recommendation rows above the limit were accepted")
	}

	// cell_data is also expanded when video_data exists but contains no usable
	// recommendation. Preflight must budget both possible lists.
	fallbackRows := strings.TrimSuffix(strings.Repeat(row+",", 60), ",")
	laterRows := strings.TrimSuffix(strings.Repeat(row+",", 50), ",")
	fallbackBody := []byte(`{"code":0,"data":[
		{"show_type":401,"video_data":[{"title":"row without an ID"}],"cell_data":[` + fallbackRows + `]},
		{"show_type":160,"video_data":[` + laterRows + `]}
	]}`)
	if _, err := protocol.ParseSeriesRecommendationsResponse(http.StatusOK, fallbackBody); err == nil {
		t.Fatal("aggregate fallback candidates above the limit were accepted")
	}
}
