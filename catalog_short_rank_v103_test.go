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

func TestShortRankCursorRoundTripAndRejectsMalformedState(t *testing.T) {
	want := shortRankCursor{
		Version: 1, Offset: 10, Seen: []string{"7100000000000101", "7100000000000102"},
		Session: "session-1", Content: "human", Board: "human_hot_play",
	}
	token, err := encodeShortRankCursor(want)
	if err != nil {
		t.Fatal(err)
	}
	got, err := decodeShortRankCursor(token)
	if err != nil {
		t.Fatal(err)
	}
	if got.Offset != want.Offset || got.Session != want.Session || got.Content != want.Content ||
		got.Board != want.Board || strings.Join(got.Seen, ",") != strings.Join(want.Seen, ",") {
		t.Fatalf("cursor = %#v, want %#v", got, want)
	}
	for _, invalid := range []string{"wrong." + strings.TrimPrefix(token, "sr1."), "sr1.!", strings.Repeat("x", maxShortRankTokenBytes+1)} {
		if _, err := decodeShortRankCursor(invalid); err == nil {
			t.Errorf("accepted invalid cursor %q", invalid)
		}
	}
	if _, err := encodeShortRankCursor(shortRankCursor{
		Version: 1, Offset: 1, Seen: []string{"7100000000000101", "7100000000000101"},
		Session: "session", Content: "human",
	}); err == nil {
		t.Fatal("accepted duplicate seen IDs")
	}
}

func TestV103ShortRankRequestPreservesFirstAndNextPageParameters(t *testing.T) {
	profile := v103TestProfile(t)
	now := time.Date(2026, 12, 4, 3, 10, 11, 123000000, time.UTC)
	protocol := v103Protocol()
	first, err := protocol.BuildShortRankRequest(profile, "human", "human_hot_play", 0, nil, "", now)
	if err != nil {
		t.Fatal(err)
	}
	if first.Method != http.MethodGet || first.URL.Path != v103RankCellsPath {
		t.Fatalf("first page request = %s %s", first.Method, first.URL)
	}
	if first.URL.Query().Get("ts") != "" ||
		first.URL.Query().Get("version_name") != v103PlaybackVersionName ||
		first.URL.Query().Get("rom_version") != profile.Device.PlaybackROMVersion() {
		t.Fatalf("ShortRank query does not match V5 profile: %s", first.URL.RawQuery)
	}
	query, err := url.ParseQuery(first.URL.RawQuery)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"cell_id": v103ShortRankCell, "tab_type": "26", "selected_items": "human",
		"sub_selected_items": "human_hot_play", "offset": "0", "limit": "0",
		"client_req_type": "2", "client_template": "2", "unlimited_selector_change_type": "1",
		"user_is_login": "0",
	}
	for key, value := range want {
		if query.Get(key) != value {
			t.Errorf("%s = %q, want %q", key, query.Get(key), value)
		}
	}
	next, err := protocol.BuildShortRankRequest(profile, "human", "human_hot_play", 10,
		[]string{"7100000000000101", "7100000000000102"}, "session-1", now)
	if err != nil {
		t.Fatal(err)
	}
	nextQuery, err := url.ParseQuery(next.URL.RawQuery)
	if err != nil {
		t.Fatal(err)
	}
	if nextQuery.Get("offset") != "10" || nextQuery.Get("unlimited_selector_change_type") != "2" ||
		nextQuery.Get("filter_ids") != "7100000000000101,7100000000000102" ||
		nextQuery.Get("session_id") != "session-1" {
		t.Fatalf("next-page query = %s", next.URL.RawQuery)
	}
	actor, err := protocol.BuildShortRankRequest(profile, ShortRankActors, "", 10,
		[]string{"7100000000001401"}, "actor-session", now)
	if err != nil {
		t.Fatal(err)
	}
	actorQuery, _ := url.ParseQuery(actor.URL.RawQuery)
	if actorQuery.Get("filter_ids") != "" || actorQuery.Get("session_id") != "actor-session" {
		t.Fatalf("actor query should omit filter_ids: %s", actor.URL.RawQuery)
	}
}

func TestV103ParseShortRankWorkAndActorRows(t *testing.T) {
	body := []byte(`{
		"code": 0,
		"data": {
			"next_offset": 10,
			"has_more": true,
			"session_id": "session-1",
			"rank_version": "1792811520",
			"cell_view": {
				"cell_selector": {"outer_row": {"items": [
					{"show_name":"全部","selector_item_id":"all","is_selected":false,
					 "sub_cell_selector":{"outer_row":{"items":[{"show_name":"推荐榜","selector_item_id":"ranklist_hot_sc"}]}}},
					{"show_name":"真人剧","selector_item_id":"human","is_selected":true,
					 "sub_cell_selector":{"outer_row":{"items":[{"show_name":"热播榜","selector_item_id":"human_hot_play","is_selected":true}]}}}
				]}},
				"cell_data": [{
					"video_data": [
						{"series_id":7100000000000101,"title":"Work One","cover":"https://media.example/101.jpg",
						 "episode_cnt":60,"recommend_info":"{\"rank\":\"1\"}","rec_text_item":{"RecommendText":"7921万热度"}},
						{"series_id":"7100000000000102","title":"Work Two","cover":"https://media.example/102.jpg",
						 "episode_cnt":"45","recommend_info":{"rank":2},"rec_text_item":{"RecommendText":"平台推荐"}}
					]
				}]
			}
		}
	}`)
	result, err := v103Protocol().ParseShortRankResponse(http.StatusOK, body)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Contents) != 2 || result.Contents[1].ID != "human" ||
		!result.Contents[1].Selected || result.Contents[1].Boards[0].ID != "human_hot_play" ||
		!result.Contents[1].Boards[0].Selected {
		t.Fatalf("selectors = %#v", result.Contents)
	}
	if len(result.Items) != 2 || result.Items[0].Rank != 1 || result.Items[0].Position != 1 ||
		result.Items[1].Rank != 2 || !result.Items[1].Promoted || result.Items[1].EpisodeCount != 45 {
		t.Fatalf("work rows = %#v", result.Items)
	}
	actorBody := []byte(`{
		"code": "0",
		"data": {
			"next_offset": 3,
			"has_more": false,
			"cell_view": {
				"cell_selector":{"outer_row":{"items":[{"show_name":"演员","selector_item_id":"ranklist_celebrity","is_selected":true}]}},
				"cell_data":[{"ugc_user_data":[{
					"user_info":{"user_id":"7100000000001301","base_info":{
						"user_id":"7100000000001301","user_name":"Actor A",
						"user_avatar":"https://media.example/a.jpg","actor_id_str":"7100000000001401"}},
					"rec_text_item":{"RecommendText":"700万人气"},"intro":"《Work One》",
					"sub_title_list":[{"content":"10部作品"}],
					"rank_change_data":{"rank_change_type":1,"ChangeNum":1}
				}]}]
			}
		}
	}`)
	actors, err := v103Protocol().ParseShortRankResponse(http.StatusOK, actorBody)
	if err != nil {
		t.Fatal(err)
	}
	if len(actors.Items) != 1 || actors.Items[0].ActorID != "7100000000001401" ||
		actors.Items[0].UserID != "7100000000001301" || actors.Items[0].Change == nil ||
		actors.Items[0].Change.Kind != 1 || actors.Items[0].Change.Places != 1 ||
		len(actors.Items[0].Details) != 1 {
		t.Fatalf("actor rows = %#v", actors.Items)
	}
}

func TestV103ShortRankParserRejectsOversizedCollections(t *testing.T) {
	protocol := v103Protocol()
	selectors := strings.TrimSuffix(strings.Repeat(`{"selector_item_id":"human"},`, maxShortRankSelectors+1), ",")
	selectorBody := `{"code":0,"data":{"cell_view":{"cell_selector":{"outer_row":{"items":[` + selectors + `]}}}}}`
	if _, err := protocol.ParseShortRankResponse(http.StatusOK, []byte(selectorBody)); err == nil {
		t.Fatal("short-rank parser accepted too many selectors")
	}

	rows := strings.TrimSuffix(strings.Repeat(`{"series_id":"7100000000000101","title":"Work"},`, maxShortRankItems+1), ",")
	rowBody := `{"code":0,"data":{"cell_view":{"cell_data":[{"video_data":[` + rows + `]}]}}}`
	if _, err := protocol.ParseShortRankResponse(http.StatusOK, []byte(rowBody)); err == nil {
		t.Fatal("short-rank parser accepted too many rows")
	}
}

func TestV103ShortRankParserPreflightsNestedCollections(t *testing.T) {
	protocol := v103Protocol()
	oversized := func(row string) string {
		return strings.TrimSuffix(strings.Repeat(row+",", maxShortRankItems+1), ",")
	}

	boards := strings.TrimSuffix(strings.Repeat(`{"selector_item_id":"board"},`, 5), ",")
	selector := `{"selector_item_id":"category","sub_cell_selector":{"outer_row":{"items":[` + boards + `]}}}`
	selectors := strings.TrimSuffix(strings.Repeat(selector+",", 6), ",")
	realisticSelectors := `{"code":0,"data":{"cell_view":{"cell_selector":{"outer_row":{"items":[` + selectors + `]}}}}}`
	if _, err := protocol.ParseShortRankResponse(http.StatusOK, []byte(realisticSelectors)); err != nil {
		t.Fatalf("realistic 6x5 short-rank selectors rejected: %v", err)
	}

	details := strings.TrimSuffix(strings.Repeat(`{"content":"detail"},`, 3), ",")
	actor := `{"user_info":{"base_info":{"actor_id_str":"7100000000000101","user_name":"Actor"}},"sub_title_list":[` + details + `]}`
	actors := strings.TrimSuffix(strings.Repeat(actor+",", 10), ",")
	realisticActors := `{"code":0,"data":{"cell_view":{"cell_data":[{"ugc_user_data":[` + actors + `]}]}}}`
	if _, err := protocol.ParseShortRankResponse(http.StatusOK, []byte(realisticActors)); err != nil {
		t.Fatalf("realistic 10x3 actor subtitles rejected: %v", err)
	}

	cases := []struct {
		name string
		body string
	}{
		{"nested selector items", `{"data":{"cell_view":{"cell_selector":{"outer_row":{"items":[{"sub_cell_selector":{"outer_row":{"items":[` + oversized(`{"selector_item_id":"x"}`) + `]}}}]}}}}}`},
		{"cell_data", `{"data":{"cell_view":{"cell_data":[` + oversized(`{"video_data":[]}`) + `]}}}`},
		{"video_data", `{"data":{"cell_view":{"cell_data":[{"video_data":[` + oversized(`{"series_id":"1","title":7}`) + `]}]}}}`},
		{"ugc_user_data", `{"data":{"cell_view":{"cell_data":[{"ugc_user_data":[` + oversized(`{"user_info":7}`) + `]}]}}}`},
		{"actor subtitle rows", `{"data":{"cell_view":{"cell_data":[{"ugc_user_data":[{"sub_title_list":[` + oversized(`{"content":7}`) + `]}]}]}}}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := protocol.ParseShortRankResponse(http.StatusOK, []byte(tc.body))
			if err == nil || !strings.Contains(err.Error(), "exceeds its limit") {
				t.Fatalf("error = %v, want preflight limit error", err)
			}
		})
	}
}

func TestV103ShortRankParserAcceptsExactNestedCollectionLimits(t *testing.T) {
	selectors := strings.TrimSuffix(strings.Repeat(`{"selector_item_id":"x"},`, maxShortRankSelectors), ",")
	selectorBody := `{"code":0,"data":{"cell_view":{"cell_selector":{"outer_row":{"items":[` + selectors + `]}}}}}`
	if _, err := v103Protocol().ParseShortRankResponse(http.StatusOK, []byte(selectorBody)); err != nil {
		t.Fatalf("exact selector limit rejected: %v", err)
	}
	rows := strings.TrimSuffix(strings.Repeat(`{"series_id":"7100000000000101","title":"Work","episode_cnt":1},`, maxShortRankItems), ",")
	rowBody := `{"code":0,"data":{"cell_view":{"cell_data":[{"video_data":[` + rows + `]}]}}}`
	if _, err := v103Protocol().ParseShortRankResponse(http.StatusOK, []byte(rowBody)); err != nil {
		t.Fatalf("exact video-row limit rejected: %v", err)
	}
	details := strings.TrimSuffix(strings.Repeat(`{"content":"detail"},`, maxShortRankItems), ",")
	actorBody := `{"code":0,"data":{"cell_view":{"cell_data":[{"ugc_user_data":[{"user_info":{"base_info":{"actor_id_str":"7100000000000101","user_name":"Actor"}},"sub_title_list":[` + details + `]}]}]}}}`
	if _, err := v103Protocol().ParseShortRankResponse(http.StatusOK, []byte(actorBody)); err != nil {
		t.Fatalf("exact actor-subtitle limit rejected: %v", err)
	}
}

func TestShortRankCoreLifecyclePaginationAndCursorBinding(t *testing.T) {
	var requests []string
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.RequestURI())
		switch r.URL.Path {
		case "/register":
			_, _ = w.Write([]byte(`{"device_id_str":"device-fixture-01","install_id_str":"install-fixture-01"}`))
		case "/activate":
			w.WriteHeader(http.StatusNoContent)
		case v103RankCellsPath:
			if r.Header.Get("x-medusa") == "" {
				t.Error("short-rank request was not signed")
			}
			query := r.URL.Query()
			if query.Get("selected_items") != "human" {
				t.Errorf("selected_items = %q", query.Get("selected_items"))
			}
			if query.Get("offset") == "0" {
				if query.Get("unlimited_selector_change_type") != "1" || query.Get("filter_ids") != "" {
					t.Errorf("first page query = %s", r.URL.RawQuery)
				}
				_, _ = w.Write([]byte(`{
					"code":0,"data":{"next_offset":10,"has_more":true,"session_id":"session-1",
					"rank_version":"v1","cell_view":{"cell_selector":{"outer_row":{"items":[
						{"show_name":"真人剧","selector_item_id":"human","is_selected":true,
						 "sub_cell_selector":{"outer_row":{"items":[{"show_name":"热播榜","selector_item_id":"human_hot_play","is_selected":true}]}}}
					]}},"cell_data":[{"video_data":[
						{"series_id":"7100000000000101","title":"Work One","recommend_info":{"rank":1}}
					]}]}}
				}`))
			} else {
				if query.Get("offset") != "10" || query.Get("unlimited_selector_change_type") != "2" ||
					query.Get("filter_ids") != "7100000000000101" || query.Get("session_id") != "session-1" {
					t.Errorf("next page query = %s", r.URL.RawQuery)
				}
				_, _ = w.Write([]byte(`{
					"code":0,"data":{"next_offset":20,"has_more":false,"session_id":"session-1",
					"cell_view":{"cell_selector":{"outer_row":{"items":[
						{"show_name":"真人剧","selector_item_id":"human","is_selected":true,
						 "sub_cell_selector":{"outer_row":{"items":[{"show_name":"热播榜","selector_item_id":"human_hot_play","is_selected":true}]}}}
					]}},"cell_data":[{"video_data":[
						{"series_id":"7100000000000102","title":"Work Two","recommend_info":"{\"rank\":\"2\"}"}
					]}]}}
				}`))
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	deviceProtocol := &fixtureDeviceProtocol{origin: server.URL}
	client, err := NewClient(Options{
		RoundTripper: server.Client().Transport,
		ProfileStore: &memoryProfileStore{},
		Device:       testDevice(), DeviceProtocol: deviceProtocol,
		CatalogExtrasProtocol: V103CatalogProtocol{APIOrigin: server.URL},
		Signer:                NewV103Signer(), RequestBudget: 4, MaxConcurrentRequests: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	first, err := client.ShortRank(context.Background(), CatalogShortRankOptions{Content: "human", Board: "human_hot_play"})
	if err != nil {
		t.Fatal(err)
	}
	if first.Content != "human" || first.Board != "human_hot_play" || len(first.Items) != 1 ||
		first.Items[0].Position != 1 || first.Cursor == "" || !first.HasMore {
		t.Fatalf("first page = %#v", first)
	}
	if _, err := client.ShortRank(context.Background(), CatalogShortRankOptions{
		Content: "all", Cursor: first.Cursor,
	}); ErrorCodeOf(err) != CodeInvalidArgument {
		t.Fatalf("cursor accepted another content selector: code=%q err=%v", ErrorCodeOf(err), err)
	}
	second, err := client.ShortRank(context.Background(), CatalogShortRankOptions{Cursor: first.Cursor})
	if err != nil {
		t.Fatal(err)
	}
	if second.Content != "human" || second.Board != "human_hot_play" || len(second.Items) != 1 ||
		second.Items[0].Position != 2 || second.Items[0].SeriesID != "7100000000000102" ||
		second.HasMore || second.Cursor != "" {
		t.Fatalf("second page = %#v", second)
	}
	if len(requests) != 4 {
		t.Fatalf("requests = %#v", requests)
	}
}

func TestShortRankRejectsUnsafeContinuationState(t *testing.T) {
	response := CatalogShortRankResponse{
		HasMore: true, NextOffset: 10, SessionID: "",
		Items: []CatalogShortRankItem{{Position: 1, SeriesID: "7100000000000101", Title: "Work"}},
	}
	if err := validateShortRankResponse(&response); err != nil {
		t.Fatalf("base response validation failed: %v", err)
	}
}
