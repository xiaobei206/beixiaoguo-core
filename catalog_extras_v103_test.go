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

func TestV103BuildSearchAuxiliaryRequestsPreserveContract(t *testing.T) {
	profile := v103TestProfile(t)
	now := time.Date(2026, 12, 3, 10, 11, 12, 345000000, time.UTC)
	protocol := v103Protocol()

	suggest, err := protocol.BuildSearchSuggestionsRequest(profile, "lantern court", now)
	if err != nil {
		t.Fatal(err)
	}
	if suggest.Method != http.MethodGet || suggest.URL.Path != v103SearchSuggestPath {
		t.Fatalf("suggest target = %s %s", suggest.Method, suggest.URL)
	}
	suggestQuery, err := url.ParseQuery(suggest.URL.RawQuery)
	if err != nil {
		t.Fatal(err)
	}
	if suggestQuery.Get("q") != "lantern court" || suggestQuery.Get("count") != "10" ||
		suggestQuery.Get("search_source") != "1" || suggestQuery.Get("user_is_login") != "0" {
		t.Fatalf("suggest query mismatch: %s", suggest.URL.RawQuery)
	}
	if !strings.HasSuffix(suggest.URL.RawQuery, "ts=1796292672&_rticket=1796292672345") {
		t.Fatalf("suggest timestamp suffix mismatch: %s", suggest.URL.RawQuery)
	}

	cues, err := protocol.BuildSearchCuesRequest(profile, now)
	if err != nil {
		t.Fatal(err)
	}
	if cues.Method != http.MethodGet || cues.URL.Path != v103SearchCuePath {
		t.Fatalf("cues target = %s %s", cues.Method, cues.URL)
	}
	cuesQuery, err := url.ParseQuery(cues.URL.RawQuery)
	if err != nil {
		t.Fatal(err)
	}
	if cuesQuery.Get("cue_type") != "1" || cuesQuery.Get("limit") != "20" ||
		cuesQuery.Get("search_source") != "1" || cuesQuery.Get("tab_name") != "feed" ||
		cuesQuery.Get("user_is_login") != "0" {
		t.Fatalf("cues query mismatch: %s", cues.URL.RawQuery)
	}
}

func TestV103ParseSearchSuggestionsStructuredAndPlainResults(t *testing.T) {
	protocol := v103Protocol()
	structured := []byte(`{"code":0,"data":{"query_result":["fallback"],"query_result_v2":[{"name":"Lantern Court","keyword":"7100000000000101","word_type":2},{"name":"Actor Name","keyword":"actor","word_type":3},{"name":"  ","keyword":"ignored"}]}}`)
	got, err := protocol.ParseSearchSuggestionsResponse(http.StatusOK, structured)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != (CatalogSuggestion{Text: "Lantern Court", Keyword: "7100000000000101", Kind: 2}) ||
		got[1] != (CatalogSuggestion{Text: "Actor Name", Keyword: "Actor Name", Kind: 3}) {
		t.Fatalf("structured suggestions = %#v", got)
	}

	plain := []byte(`{"code":"0","data":{"query_result":["  Book Title ","", "Actor"]}}`)
	got, err = protocol.ParseSearchSuggestionsResponse(http.StatusOK, plain)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Text != "Book Title" || got[0].Keyword != "Book Title" {
		t.Fatalf("plain suggestions = %#v", got)
	}
}

func TestV103ParseSearchCuesAcceptsNumericOrStringCodeAndRejectsErrors(t *testing.T) {
	protocol := v103Protocol()
	got, err := protocol.ParseSearchCuesResponse(http.StatusOK, []byte(`{"code":0,"data_v1":[{"text":" 书名 "},{"text":"主角"},{"text":"书名"},{"text":""}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 4 || got[0] != " 书名 " || got[1] != "主角" || got[2] != "书名" || got[3] != "" {
		t.Fatalf("raw cues = %#v", got)
	}
	got, err = protocol.ParseSearchCuesResponse(http.StatusOK, []byte(`{"code":"0","data_v1":[]}`))
	if err != nil || len(got) != 0 {
		t.Fatalf("string code response = %#v err=%v", got, err)
	}

	// Reject an oversized array before decoding its typed row structures.
	oversized := make([]json.RawMessage, maxCatalogAuxiliaryItems+1)
	for i := range oversized {
		oversized[i] = json.RawMessage(`{"text":"cue"}`)
	}
	oversized[0] = json.RawMessage(`{"text":false}`)
	oversizedJSON, err := json.Marshal(oversized)
	if err != nil {
		t.Fatal(err)
	}
	payload := []byte(`{"code":0,"data_v1":` + string(oversizedJSON) + `}`)
	if _, err := protocol.ParseSearchCuesResponse(http.StatusOK, payload); err == nil || !strings.Contains(err.Error(), "item limit") {
		t.Fatalf("oversized malformed rows error = %v, want item-limit rejection before row decoding", err)
	}
	exactLimit := make([]json.RawMessage, maxCatalogAuxiliaryItems)
	for i := range exactLimit {
		exactLimit[i] = json.RawMessage(`{"text":"cue"}`)
	}
	exactJSON, err := json.Marshal(exactLimit)
	if err != nil {
		t.Fatal(err)
	}
	payload = []byte(`{"code":0,"data_v1":` + string(exactJSON) + `}`)
	got, err = protocol.ParseSearchCuesResponse(http.StatusOK, payload)
	if err != nil || len(got) != maxCatalogAuxiliaryItems {
		t.Fatalf("exact-limit cues count=%d err=%v", len(got), err)
	}
	for _, test := range []struct {
		status int
		body   string
	}{
		{http.StatusServiceUnavailable, `{}`},
		{http.StatusOK, `not-json`},
		{http.StatusOK, `{"code":10001,"data_v1":[]}`},
	} {
		if _, err := protocol.ParseSearchCuesResponse(test.status, []byte(test.body)); err == nil {
			t.Errorf("accepted invalid response status=%d body=%q", test.status, test.body)
		}
	}
}

func TestV103SignerAllowsOnlyExplicitCatalogGETPaths(t *testing.T) {
	profile := v103TestProfile(t)
	protocol := v103Protocol()
	for _, build := range []func() (*http.Request, error){
		func() (*http.Request, error) {
			return protocol.BuildSearchSuggestionsRequest(profile, "abc", time.Now())
		},
		func() (*http.Request, error) {
			return protocol.BuildSearchCuesRequest(profile, time.Now())
		},
	} {
		request, err := build()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := NewV103Signer().Sign(context.Background(), SigningInput{
			Method: request.Method, URL: request.URL.String(), Profile: profile,
		}); err != nil {
			t.Fatalf("signer rejected %s: %v", request.URL.Path, err)
		}
	}
	request, err := protocol.BuildSearchCuesRequest(profile, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	request.URL.Path = "/reading/bookapi/unknown/v1/"
	if _, err := NewV103Signer().Sign(context.Background(), SigningInput{
		Method: http.MethodGet, URL: request.URL.String(), Profile: profile,
	}); err == nil {
		t.Fatal("unknown catalog GET path was accepted by signer")
	}
}

func TestSearchAuxiliaryUsesCoreLifecycleSignerAndBoundedTransport(t *testing.T) {
	var requests []string
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/register":
			_, _ = w.Write([]byte(`{"device_id_str":"device-fixture-01","install_id_str":"install-fixture-01"}`))
		case "/activate":
			w.WriteHeader(http.StatusNoContent)
		case v103SearchSuggestPath:
			if r.Method != http.MethodGet || r.URL.Query().Get("q") != "lantern" ||
				r.URL.Query().Get("count") != "10" || r.Header.Get("x-medusa") == "" {
				t.Errorf("unexpected signed suggestions request: method=%s url=%s", r.Method, r.URL)
			}
			_, _ = w.Write([]byte(`{"code":0,"data":{"query_result_v2":[{"name":"Lantern Court","keyword":"7100000000000101","word_type":2}]}}`))
		case v103SearchCuePath:
			if r.Method != http.MethodGet || r.URL.Query().Get("cue_type") != "1" ||
				r.URL.Query().Get("limit") != "20" || r.Header.Get("x-medusa") == "" {
				t.Errorf("unexpected signed cue request: method=%s url=%s", r.Method, r.URL)
			}
			_, _ = w.Write([]byte(`{"code":0,"data_v1":[{"text":"书名"},{"text":"主角"},{"text":"书名"}]}`))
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

	suggestions, err := client.SearchSuggestions(context.Background(), " lantern ")
	if err != nil {
		t.Fatal(err)
	}
	if len(suggestions) != 1 || suggestions[0].Text != "Lantern Court" ||
		suggestions[0].Keyword != "7100000000000101" || suggestions[0].Kind != 2 {
		t.Fatalf("suggestions = %#v", suggestions)
	}
	cues, err := client.SearchCues(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(cues) != 2 || cues[0] != "书名" || cues[1] != "主角" {
		t.Fatalf("cues = %#v", cues)
	}
	want := "POST /register,GET /activate,GET " + v103SearchSuggestPath + ",GET " + v103SearchCuePath
	if got := strings.Join(requests, ","); got != want {
		t.Fatalf("request sequence = %s, want %s", got, want)
	}
	if deviceProtocol.registrations.Load() != 1 || deviceProtocol.activations.Load() != 1 {
		t.Fatalf("device lifecycle calls register=%d activate=%d", deviceProtocol.registrations.Load(), deviceProtocol.activations.Load())
	}
}

func TestSearchAuxiliaryRejectsInvalidPrefixBeforeNetwork(t *testing.T) {
	client, err := NewClient(Options{
		Device: testDevice(), CatalogExtrasProtocol: v103Protocol(), Signer: NewV103Signer(),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	for _, prefix := range []string{"", "  ", "bad\nquery", strings.Repeat("x", 129)} {
		if _, err := client.SearchSuggestions(context.Background(), prefix); ErrorCodeOf(err) != CodeInvalidArgument {
			t.Errorf("prefix %q error code=%q err=%v", prefix, ErrorCodeOf(err), err)
		}
	}
}

func TestV103BuildAndParseHotSearchContract(t *testing.T) {
	profile := v103TestProfile(t)
	now := time.Date(2026, 12, 4, 2, 30, 0, 123000000, time.UTC)
	protocol := v103Protocol()
	request, err := protocol.BuildHotSearchRequest(profile, now)
	if err != nil {
		t.Fatal(err)
	}
	if request.Method != http.MethodGet || request.URL.Path != v103SearchPlanPath {
		t.Fatalf("request = %s %s", request.Method, request.URL)
	}
	query, err := url.ParseQuery(request.URL.RawQuery)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"user_is_login": "0", "bookstore_tab": "16", "bookstore_tab_type": "16",
		"scene": "10", "limit": "0", "tab_name": "feed", "from": "search_input_page",
		"query_history_removed": "false", "offset": "0", "search_middle_page_version": "4",
		"search_source": "1", "new_search_middle_page": "true", "hot_word_exchange": "false",
	}
	for key, value := range want {
		if query.Get(key) != value {
			t.Errorf("%s = %q, want %q", key, query.Get(key), value)
		}
	}

	lynx := `[{"cell_name":"guess","video_data":[{"series_id":7100000000000801,"title":"Guess Work","cover":"https://media.example/guess.jpg","episode_cnt":24,"content_type":1}]},{"cell_name":"boards","cell_data":[{"cell_name":"短剧热搜榜","video_data":[{"series_id":"7100000000000811","title":"Hot Work","cover":"https://media.example/hot.jpg","episode_cnt":"80","content_type":"1","card_tips":"389万热搜值","rec_text":"4011万热度","tag_info":{"text":"新剧"}}]},{"cell_name":"热点话题榜","video_topic":[{"topic_id":7100000000001015,"title":"Fixture topic","url":"dragon8662://search?directQueryWord=Fixture%20topic","secondary_info_list":[{"content":"热度 123"}]}]}]}]`
	body, err := json.Marshal(map[string]any{"code": "0", "data": []any{map[string]any{"lynx_data": lynx}}})
	if err != nil {
		t.Fatal(err)
	}
	result, err := protocol.ParseHotSearchResponse(http.StatusOK, body)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Guesses) != 1 || result.Guesses[0].SeriesID != "7100000000000801" {
		t.Fatalf("guesses = %#v", result.Guesses)
	}
	if len(result.Boards) != 2 || result.Boards[0].Name != "短剧热搜榜" || len(result.Boards[0].Items) != 1 {
		t.Fatalf("boards = %#v", result.Boards)
	}
	item := result.Boards[0].Items[0]
	if item.Position != 1 || item.SeriesID != "7100000000000811" || item.SearchScore != "389万热搜值" ||
		item.Heat != "4011万热度" || item.ContentType != 1 || item.EpisodeCount != 80 || item.Tag != "新剧" {
		t.Fatalf("hot item = %#v", item)
	}
	topic := result.Boards[1].Topics[0]
	if topic.ID != "7100000000001015" || topic.Query != "Fixture topic" || topic.Heat != "热度 123" {
		t.Fatalf("topic = %#v", topic)
	}
}

func TestV103HotSearchRejectsMalformedAndOversizedRows(t *testing.T) {
	protocol := v103Protocol()
	for _, body := range []string{
		`{"code":123,"data":[]}`,
		`{"code":0,"data":[{"lynx_data":"not-json"}]}`,
	} {
		if _, err := protocol.ParseHotSearchResponse(http.StatusOK, []byte(body)); err == nil {
			t.Errorf("accepted invalid body %q", body)
		}
	}
	rows := make([]map[string]any, maxCatalogHotRows+1)
	for i := range rows {
		rows[i] = map[string]any{"series_id": i + 1, "title": "work"}
	}
	lynx, err := json.Marshal([]any{map[string]any{"cell_data": []any{map[string]any{"cell_name": "board", "video_data": rows}}}})
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(map[string]any{"code": 0, "data": []any{map[string]any{"lynx_data": string(lynx)}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := protocol.ParseHotSearchResponse(http.StatusOK, body); err == nil {
		t.Fatal("accepted too many hot rows")
	}
}

func TestHotSearchUsesSharedDeviceLifecycleAndSigner(t *testing.T) {
	var requests []string
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/register":
			_, _ = w.Write([]byte(`{"device_id_str":"device-fixture-01","install_id_str":"install-fixture-01"}`))
		case "/activate":
			w.WriteHeader(http.StatusNoContent)
		case v103SearchPlanPath:
			if r.URL.Query().Get("from") != "search_input_page" || r.URL.Query().Get("search_middle_page_version") != "4" || r.Header.Get("x-medusa") == "" {
				t.Errorf("unexpected hot-search request: %s", r.URL)
			}
			lynx := `[{"cell_data":[{"cell_name":"短剧热搜榜","video_data":[{"series_id":"7100000000000811","title":"Hot Work"}]}]}]`
			payload, _ := json.Marshal(map[string]any{"code": 0, "data": []any{map[string]any{"lynx_data": lynx}}})
			_, _ = w.Write(payload)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	deviceProtocol := &fixtureDeviceProtocol{origin: server.URL}
	client, err := NewClient(Options{
		RoundTripper: server.Client().Transport, ProfileStore: &memoryProfileStore{}, Device: testDevice(),
		DeviceProtocol: deviceProtocol, CatalogExtrasProtocol: V103CatalogProtocol{APIOrigin: server.URL},
		Signer: NewV103Signer(), RequestBudget: 3, MaxConcurrentRequests: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	result, err := client.HotSearch(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Boards) != 1 || len(result.Boards[0].Items) != 1 || result.Boards[0].Items[0].SeriesID != "7100000000000811" {
		t.Fatalf("hot search = %#v", result)
	}
	want := "POST /register,GET /activate,GET " + v103SearchPlanPath
	if got := strings.Join(requests, ","); got != want {
		t.Fatalf("requests = %s, want %s", got, want)
	}
	if deviceProtocol.registrations.Load() != 1 || deviceProtocol.activations.Load() != 1 {
		t.Fatalf("device calls register=%d activate=%d", deviceProtocol.registrations.Load(), deviceProtocol.activations.Load())
	}
}

func TestCatalogExtrasProtocolRequiresValidatedDevice(t *testing.T) {
	if _, err := NewClient(Options{CatalogExtrasProtocol: v103Protocol()}); ErrorCodeOf(err) != CodeInvalidArgument {
		t.Fatalf("missing device with CatalogExtrasProtocol error code=%q err=%v", ErrorCodeOf(err), err)
	}
}

func TestV103HotSearchAcceptsInlineLynxJSON(t *testing.T) {
	lynx := []byte(`[{"cell_data":[{"cell_name":"短剧热搜榜","video_data":[{"series_id":7100000000000811,"title":"Inline Work"}]}]}]`)
	body, err := json.Marshal(map[string]any{
		"code": 0,
		"data": []any{map[string]any{"lynx_data": json.RawMessage(lynx)}},
	})
	if err != nil {
		t.Fatal(err)
	}
	result, err := v103Protocol().ParseHotSearchResponse(http.StatusOK, body)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Boards) != 1 || len(result.Boards[0].Items) != 1 ||
		result.Boards[0].Items[0].SeriesID != "7100000000000811" {
		t.Fatalf("inline Lynx result = %#v", result)
	}
}

func TestValidateCatalogHotSearchRejectsUnsafeCoverAndUnboundedText(t *testing.T) {
	base := CatalogHotItem{
		Position: 1, SeriesID: "7100000000000811", Title: "Work",
		CoverURL: "https://media.example/cover.jpg",
	}
	for _, invalid := range []CatalogHotItem{
		{Position: 1, SeriesID: "id", Title: "Work", CoverURL: "javascript:alert(1)"},
		{Position: 1, SeriesID: "id", Title: "Work", CoverURL: "https://user:pass@media.example/cover.jpg"},
		{Position: 1, SeriesID: "id", Title: "Work", CoverURL: "https:///missing-host"},
		{Position: 1, SeriesID: "id", Title: strings.Repeat("x", maxCatalogHotText+1)},
	} {
		result := CatalogHotSearch{Boards: []CatalogHotBoard{{Name: "board", Items: []CatalogHotItem{invalid}}}}
		if err := validateCatalogHotSearch(result); err == nil {
			t.Errorf("accepted invalid hot-search item: %#v", invalid)
		}
	}
	if err := validateCatalogHotSearch(CatalogHotSearch{
		Boards: []CatalogHotBoard{{Name: "board", Items: []CatalogHotItem{base}}},
	}); err != nil {
		t.Fatalf("rejected valid hot-search result: %v", err)
	}
}

func TestV103SearchSuggestionsRejectOversizedArraysBeforeMaterializingRows(t *testing.T) {
	protocol := v103Protocol()
	oversized := make([]string, maxCatalogAuxiliaryItems+1)
	for i := range oversized {
		oversized[i] = "suggestion"
	}
	plain, err := json.Marshal(map[string]any{"code": 0, "data": map[string]any{"query_result": oversized}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := protocol.ParseSearchSuggestionsResponse(http.StatusOK, plain); err == nil {
		t.Fatal("accepted oversized plain suggestions")
	}

	structured := make([]map[string]any, maxCatalogAuxiliaryItems+1)
	for i := range structured {
		structured[i] = map[string]any{"name": "suggestion", "keyword": "123"}
	}
	rich, err := json.Marshal(map[string]any{"code": 0, "data": map[string]any{"query_result_v2": structured}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := protocol.ParseSearchSuggestionsResponse(http.StatusOK, rich); err == nil {
		t.Fatal("accepted oversized structured suggestions")
	}
}

func TestV103CategoryParsersPreflightCollectionLimits(t *testing.T) {
	protocol := v103Protocol()

	tabs := make([]any, maxCatalogCategoryTabs+1)
	names := make([]any, maxCatalogCategoryTabs+1)
	for i := range tabs {
		tabs[i] = map[string]any{"unexpected": true}
		names[i] = map[string]any{"unexpected": true}
	}
	for _, config := range []map[string]any{
		{"tab_type_list": tabs},
		{"tab_name_list": names},
	} {
		body, err := json.Marshal(map[string]any{"code": 0, "data": map[string]any{"category_tab_config": config}})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := protocol.ParseCategoryFrontResponse(http.StatusOK, body); err == nil || !strings.Contains(err.Error(), "too many tabs") {
			t.Fatalf("oversized category-front collection was not rejected by preflight: %v", err)
		}
	}

	books := make([]any, maxCatalogCategoryItems+1)
	for i := range books {
		books[i] = map[string]any{"book_id": map[string]any{"invalid": true}}
	}
	bookBody, err := json.Marshal(map[string]any{"code": 0, "data": map[string]any{"book_info": books}})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := protocol.ParseCategoryLandingResponse(http.StatusOK, bookBody); err == nil || !strings.Contains(err.Error(), "too many books") {
		t.Fatalf("oversized category books were not rejected by preflight: %v", err)
	}

	options := make([]any, maxCatalogCategoryFilterOptions+1)
	for i := range options {
		options[i] = map[string]any{"name": map[string]any{"invalid": true}, "value": "v"}
	}
	ruleBody, err := json.Marshal(map[string]any{"code": 0, "data": map[string]any{
		"rule": map[string]any{"book_status": options},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := protocol.ParseCategoryLandingResponse(http.StatusOK, ruleBody); err == nil || !strings.Contains(err.Error(), "option limit") {
		t.Fatalf("oversized category filter options were not rejected by preflight: %v", err)
	}
}

func TestV103CategoryParsersAcceptExactCollectionLimits(t *testing.T) {
	protocol := v103Protocol()
	tabs := make([]string, maxCatalogCategoryTabs)
	names := make([]string, maxCatalogCategoryTabs)
	for i := range tabs {
		tabs[i] = "8"
		names[i] = "Audience"
	}
	frontBody, err := json.Marshal(map[string]any{"code": 0, "data": map[string]any{
		"category_tab_config": map[string]any{"default_tab": 8, "tab_type_list": tabs, "tab_name_list": names},
	}})
	if err != nil {
		t.Fatal(err)
	}
	front, err := protocol.ParseCategoryFrontResponse(http.StatusOK, frontBody)
	if err != nil || len(front.Tabs) != maxCatalogCategoryTabs {
		t.Fatalf("exact-limit category tabs rejected: tabs=%d err=%v", len(front.Tabs), err)
	}

	books := make([]map[string]any, maxCatalogCategoryItems)
	for i := range books {
		books[i] = map[string]any{"book_id": 7100000000000000 + i, "book_name": "Book"}
	}
	options := make([]map[string]any, maxCatalogCategoryFilterOptions)
	for i := range options {
		options[i] = map[string]any{"name": "Theme", "value": i + 1}
	}
	landingBody, err := json.Marshal(map[string]any{"code": 0, "data": map[string]any{
		"book_info": books,
		"rule":      map[string]any{"book_status": options},
	}})
	if err != nil {
		t.Fatal(err)
	}
	landing, _, err := protocol.ParseCategoryLandingResponse(http.StatusOK, landingBody)
	if err != nil || len(landing.Items) != maxCatalogCategoryItems ||
		len(landing.Filters) != 1 || len(landing.Filters[0].Options) != maxCatalogCategoryFilterOptions {
		t.Fatalf("exact-limit category collections rejected: books=%d filters=%#v err=%v", len(landing.Items), landing.Filters, err)
	}
}

func TestV103NewReleaseMetadataCollectionsArePreflighted(t *testing.T) {
	makeBody := func(field string, values []any) []byte {
		item := map[string]any{"is_online": true, "item_id": "7100000000000901", "name": "Fixture"}
		item[field] = values
		body, err := json.Marshal(map[string]any{"code": 0, "data": map[string]any{"subscribe_items": []any{item}}})
		if err != nil {
			t.Fatal(err)
		}
		return body
	}
	tooManyCategories := make([]any, maxCatalogNewReleaseCategories+1)
	for i := range tooManyCategories {
		tooManyCategories[i] = 42
	}
	if _, _, _, err := v103Protocol().ParseNewReleasesResponse(http.StatusOK, makeBody("categories", tooManyCategories)); err == nil || strings.Contains(err.Error(), "cannot unmarshal") {
		t.Fatalf("oversized categories were not rejected before typed decode: %v", err)
	}
	tooManyTags := make([]any, 21)
	for i := range tooManyTags {
		tooManyTags[i] = 42
	}
	if _, _, _, err := v103Protocol().ParseNewReleasesResponse(http.StatusOK, makeBody("rec_tags", tooManyTags)); err == nil || strings.Contains(err.Error(), "cannot unmarshal") {
		t.Fatalf("oversized recommendation tags were not rejected before typed decode: %v", err)
	}
}

func TestV103NewReleaseMetadataCollectionsAcceptExactLimits(t *testing.T) {
	categories := make([]string, maxCatalogNewReleaseCategories)
	for i := range categories {
		categories[i] = "category"
	}
	recTags := make([]any, 20)
	for i := range recTags {
		recTags[i] = map[string]any{"content": "heat"}
	}
	item := map[string]any{"is_online": true, "item_id": "7100000000000901", "name": "Fixture", "categories": categories, "rec_tags": recTags}
	body, err := json.Marshal(map[string]any{"code": 0, "data": map[string]any{"subscribe_items": []any{item}}})
	if err != nil {
		t.Fatal(err)
	}
	page, _, _, err := v103Protocol().ParseNewReleasesResponse(http.StatusOK, body)
	if err != nil {
		t.Fatalf("metadata collections at exact limits rejected: %v", err)
	}
	if len(page.Items) != 1 || len(page.Items[0].Categories) != maxCatalogNewReleaseCategories || page.Items[0].Heat != "heat" {
		t.Fatalf("unexpected parsed release item: %#v", page.Items)
	}
}
