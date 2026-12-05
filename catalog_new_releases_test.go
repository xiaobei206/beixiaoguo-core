package core

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestCatalogNewReleasesCursorIsDateBoundAndBounded(t *testing.T) {
	want := catalogNewReleasesCursor{Version: 1, Offset: 10, Session: "release-session", Date: "20261204"}
	token, err := encodeCatalogNewReleasesCursor(want)
	if err != nil {
		t.Fatal(err)
	}
	got, err := decodeCatalogNewReleasesCursor(token)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("cursor = %#v, want %#v", got, want)
	}
	for _, invalid := range []string{
		"wrong." + strings.TrimPrefix(token, "nr1."),
		"nr1.!", strings.Repeat("x", maxCatalogNewReleaseCursorBytes+1),
	} {
		if _, err := decodeCatalogNewReleasesCursor(invalid); err == nil {
			t.Errorf("accepted invalid cursor %q", invalid)
		}
	}
	for _, date := range []string{"20260230", "2026-12-04", "abcdefgh", "00000000"} {
		if validCatalogDate(date) {
			t.Errorf("accepted invalid date %q", date)
		}
	}
	if !validCatalogDate("20261204") {
		t.Fatal("rejected valid calendar date")
	}
}

func TestV103BuildAndParseNewReleasesContract(t *testing.T) {
	profile := v103TestProfile(t)
	now := time.Date(2026, 12, 4, 3, 10, 11, 123000000, time.UTC)
	protocol := v103Protocol()

	request, err := protocol.BuildNewReleasesRequest(profile, "20261204", 0, "", now)
	if err != nil {
		t.Fatal(err)
	}
	if request.Method != http.MethodGet || request.URL.Path != v103SubscribeListPath {
		t.Fatalf("request = %s %s", request.Method, request.URL)
	}
	query, err := url.ParseQuery(request.URL.RawQuery)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"order_experiment": "descend", "offset": "0", "target_date": "20261204",
		"active_panel": "5", "session_id": "", "version": "0", "gender_type": "2",
		"tab_type": "5", "filter_type": "gender", "subscribe_list_opt": "0",
		"tab_style": "2", "need_calendar_schema": "true", "user_is_login": "0",
	}
	for key, value := range want {
		if query.Get(key) != value {
			t.Errorf("%s = %q, want %q", key, query.Get(key), value)
		}
	}
	if _, err := NewV103Signer().Sign(context.Background(), SigningInput{
		Method: request.Method, URL: request.URL.String(), Profile: profile,
	}); err != nil {
		t.Fatalf("signer rejected release-calendar path: %v", err)
	}

	body := []byte(`{
		"code":0,
		"data":{
			"subscribe_items":[
				{
					"is_online":true,"item_id":"7100000000000901","name":"outer title",
					"subscribe_data":{
						"series_id":7100000000000901,"title":"Released Work",
						"video_desc":"description","cover":"https://media.example/released.jpg?x-expires=1796420000",
						"episode_cnt":"24"
					},
					"rec_tags":[{"content":"热度 100"},{"content":"extra"}],
					"categories":["都市","短剧"]
				},
				{
					"is_online":false,"item_id":7100000000000902,"name":"Upcoming Work",
					"item_desc":"coming soon","cover":"https://media.example/upcoming.jpg",
					"expected_rec_text":"预计上线","sub_info":"预计12月5日上线",
					"expected_publish_time":"1796420000","categories":["悬疑"]
				}
			],
			"next_offset":10,"has_more":true,"session_id":"release-session",
			"calendar_schema":{"date_list":["20261204","20261205"],"default_date":"20261204"}
		}
	}`)
	page, offset, session, err := protocol.ParseNewReleasesResponse(http.StatusOK, body)
	if err != nil {
		t.Fatal(err)
	}
	if offset != 10 || session != "release-session" || !page.HasMore ||
		page.Date != "20261204" || len(page.Dates) != 2 || len(page.Items) != 2 {
		t.Fatalf("parsed page=%#v offset=%d session=%q", page, offset, session)
	}
	released := page.Items[0]
	if released.SeriesID != "7100000000000901" || released.Title != "Released Work" ||
		released.EpisodeCount != 24 || !released.Online || released.Heat != "热度 100" ||
		released.Description != "description" || released.CoverExpiresAt.Unix() != 1796420000 {
		t.Fatalf("released item = %#v", released)
	}
	upcoming := page.Items[1]
	if upcoming.SeriesID != "7100000000000902" || upcoming.Title != "Upcoming Work" ||
		upcoming.Online || upcoming.Heat != "预计上线" || upcoming.Note != "预计12月5日上线" ||
		upcoming.PublishAt.Unix() != 1796420000 {
		t.Fatalf("upcoming item = %#v", upcoming)
	}
}

func TestV103NewReleasesRejectsMalformedAndOversizedPayloads(t *testing.T) {
	protocol := v103Protocol()
	for _, test := range []struct {
		status int
		body   string
	}{
		{http.StatusServiceUnavailable, `{}`},
		{http.StatusOK, `not-json`},
		{http.StatusOK, `{"code":123,"data":{}}`},
		{http.StatusOK, `{"code":0,"data":{"next_offset":-1}}`},
		{http.StatusOK, `{"code":0,"data":{"calendar_schema":{"default_date":"20260230"}}}`},
		{http.StatusOK, `{"code":0,"data":{"subscribe_items":[{"is_online":true,"item_id":"1","name":"bad","cover":"javascript:alert(1)"}]}}`},
	} {
		if _, _, _, err := protocol.ParseNewReleasesResponse(test.status, []byte(test.body)); err == nil {
			t.Errorf("accepted malformed response status=%d body=%s", test.status, test.body)
		}
	}

	items := make([]map[string]any, maxCatalogNewReleaseItems+1)
	for index := range items {
		items[index] = map[string]any{
			"is_online": false, "item_id": strconv.Itoa(7100000000001000 + index),
			"name": "Upcoming",
		}
	}
	body, err := json.Marshal(map[string]any{"code": 0, "data": map[string]any{"subscribe_items": items}})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := protocol.ParseNewReleasesResponse(http.StatusOK, body); err == nil {
		t.Fatal("accepted too many release-calendar rows")
	}
}

func TestNewReleasesCoreLifecyclePaginationAndDateBinding(t *testing.T) {
	var requests []string
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.RequestURI())
		switch r.URL.Path {
		case "/register":
			_, _ = w.Write([]byte(`{"device_id_str":"device-fixture-01","install_id_str":"install-fixture-01"}`))
		case "/activate":
			w.WriteHeader(http.StatusNoContent)
		case v103SubscribeListPath:
			if r.Header.Get("x-medusa") == "" {
				t.Error("release-calendar request was not signed")
			}
			query := r.URL.Query()
			if query.Get("target_date") != "20261204" {
				t.Errorf("target_date = %q", query.Get("target_date"))
			}
			if query.Get("offset") == "0" {
				if query.Get("session_id") != "" || query.Get("tab_type") != "5" {
					t.Errorf("first page query = %s", r.URL.RawQuery)
				}
				_, _ = w.Write([]byte(`{
					"code":0,"data":{"subscribe_items":[
						{"is_online":true,"item_id":"7100000000000901","name":"First Work"}
					],"next_offset":10,"has_more":true,"session_id":"release-session",
					"calendar_schema":{"date_list":["20261204"],"default_date":"20261204"}}
				}`))
			} else {
				if query.Get("offset") != "10" || query.Get("session_id") != "release-session" {
					t.Errorf("continuation query = %s", r.URL.RawQuery)
				}
				_, _ = w.Write([]byte(`{
					"code":0,"data":{"subscribe_items":[
						{"is_online":false,"item_id":"7100000000000902","name":"Second Work","expected_rec_text":"预约"}
					],"next_offset":20,"has_more":false,"session_id":"release-session",
					"calendar_schema":{"date_list":["20261204"],"default_date":"20261204"}}
				}`))
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	protocol := V103CatalogProtocol{APIOrigin: server.URL}
	deviceProtocol := &fixtureDeviceProtocol{origin: server.URL}
	client, err := NewClient(Options{
		RoundTripper: server.Client().Transport, ProfileStore: &memoryProfileStore{}, Device: testDevice(),
		DeviceProtocol: deviceProtocol, CatalogExtrasProtocol: protocol, Signer: NewV103Signer(),
		RequestBudget: 4, MaxConcurrentRequests: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	first, err := client.NewReleases(context.Background(), CatalogNewReleasesOptions{Date: "20261204"})
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Items) != 1 || first.Cursor == "" || !first.HasMore || first.Date != "20261204" {
		t.Fatalf("first page = %#v", first)
	}
	if _, err := client.NewReleases(context.Background(), CatalogNewReleasesOptions{
		Date: "20261205", Cursor: first.Cursor,
	}); ErrorCodeOf(err) != CodeInvalidArgument {
		t.Fatalf("cursor accepted another date: code=%q err=%v", ErrorCodeOf(err), err)
	}
	second, err := client.NewReleases(context.Background(), CatalogNewReleasesOptions{Cursor: first.Cursor})
	if err != nil {
		t.Fatal(err)
	}
	if second.HasMore || second.Cursor != "" || len(second.Items) != 1 || second.Items[0].SeriesID != "7100000000000902" {
		t.Fatalf("second page = %#v", second)
	}
	if len(requests) != 4 {
		t.Fatalf("request sequence = %#v", requests)
	}
}

func TestNewReleasesRejectsInvalidDateBeforeNetwork(t *testing.T) {
	client, err := NewClient(Options{
		Device: testDevice(), CatalogExtrasProtocol: v103Protocol(), Signer: NewV103Signer(),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	for _, date := range []string{"20260230", "2026-12-04", "bad"} {
		if _, err := client.NewReleases(context.Background(), CatalogNewReleasesOptions{Date: date}); ErrorCodeOf(err) != CodeInvalidArgument {
			t.Errorf("date %q error code=%q err=%v", date, ErrorCodeOf(err), err)
		}
	}
}


func TestV103NewReleasesPreflightOuterArraysBeforeTypedDecode(t *testing.T) {
	protocol := v103Protocol()

	oversizedItems := make([]any, maxCatalogNewReleaseItems+1)
	for index := range oversizedItems {
		oversizedItems[index] = map[string]any{"name": "valid"}
	}
	oversizedItems[0] = map[string]any{"name": 123}
	body, err := json.Marshal(map[string]any{"code": 0, "data": map[string]any{
		"subscribe_items": oversizedItems,
	}})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := protocol.ParseNewReleasesResponse(http.StatusOK, body); err == nil ||
		!strings.Contains(err.Error(), "release-calendar items response exceeds") {
		t.Fatalf("oversized malformed items error = %v, want item-limit error", err)
	}

	oversizedDates := make([]any, maxCatalogNewReleaseDays+1)
	for index := range oversizedDates {
		oversizedDates[index] = "20261201"
	}
	oversizedDates[0] = 123
	body, err = json.Marshal(map[string]any{"code": 0, "data": map[string]any{
		"calendar_schema": map[string]any{"date_list": oversizedDates},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := protocol.ParseNewReleasesResponse(http.StatusOK, body); err == nil ||
		!strings.Contains(err.Error(), "release-calendar dates response exceeds") {
		t.Fatalf("oversized malformed dates error = %v, want date-limit error", err)
	}

	items := make([]map[string]any, maxCatalogNewReleaseItems)
	for index := range items {
		items[index] = map[string]any{
			"is_online": false,
			"item_id":   strconv.Itoa(7100000000002000 + index),
			"name":      "Upcoming",
		}
	}
	dates := make([]string, maxCatalogNewReleaseDays)
	for index := range dates {
		dates[index] = time.Date(2026, time.December, index+1, 0, 0, 0, 0, time.UTC).Format("20060102")
	}
	body, err = json.Marshal(map[string]any{"code": 0, "data": map[string]any{
		"subscribe_items": items,
		"calendar_schema": map[string]any{"date_list": dates},
	}})
	if err != nil {
		t.Fatal(err)
	}
	page, _, _, err := protocol.ParseNewReleasesResponse(http.StatusOK, body)
	if err != nil {
		t.Fatalf("rejected exact-limit arrays: %v", err)
	}
	if len(page.Items) != maxCatalogNewReleaseItems || len(page.Dates) != maxCatalogNewReleaseDays {
		t.Fatalf("decoded lengths items=%d dates=%d", len(page.Items), len(page.Dates))
	}
}
