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

func TestV103DiscoverChannelAndRequestContracts(t *testing.T) {
	profile := v103TestProfile(t)
	protocol := v103Protocol()
	now := time.Date(2026, 12, 4, 10, 11, 12, 345000000, time.UTC)

	cases := []struct {
		name        string
		requestTab  string
		responseTab int
		bottom      string
	}{
		{"", "-1", 16, "7"},
		{"推荐", "-1", 16, "7"},
		{"漫剧", "36", 36, "7"},
		{"真人剧", "39", 39, "7"},
		{"找剧", "8", 8, "0"},
		{"社区", "33", 33, "10"},
		{"经典", "11", 11, "0"},
	}
	for _, tc := range cases {
		channel, err := protocol.ResolveDiscoverChannel(tc.name)
		if err != nil {
			t.Fatalf("resolve %q: %v", tc.name, err)
		}
		if channel.RequestTab != tc.requestTab || channel.ResponseTab != tc.responseTab || channel.BottomTab != tc.bottom {
			t.Errorf("channel %q = %#v", tc.name, channel)
		}
		request, err := protocol.BuildDiscoverTabRequest(profile, channel, now)
		if err != nil {
			t.Fatalf("build %q: %v", tc.name, err)
		}
		if request.Method != http.MethodGet || request.URL.Path != v103DiscoverTabPath {
			t.Fatalf("discover target = %s %s", request.Method, request.URL)
		}
		query, err := url.ParseQuery(request.URL.RawQuery)
		if err != nil {
			t.Fatal(err)
		}
		if query.Get("tab_type") != tc.requestTab || query.Get("offset") != "0" ||
			query.Get("client_req_type") != "3" || query.Get("bottom_tab_type") != tc.bottom ||
			query.Get("bottom_tab_type_list") != "7,0,1,2,3,4" {
			t.Errorf("discover query for %q = %s", tc.name, request.URL.RawQuery)
		}
		if !strings.HasSuffix(request.URL.RawQuery, "ts=1796379072&_rticket=1796379072345") {
			t.Errorf("timestamp suffix = %s", request.URL.RawQuery)
		}
	}
	if _, err := protocol.ResolveDiscoverChannel("not-a-channel"); err == nil {
		t.Fatal("unknown discover channel accepted")
	}
	channel, _ := protocol.ResolveDiscoverChannel("推荐")
	channel.RequestTab = "36"
	if _, err := protocol.BuildDiscoverTabRequest(profile, channel, now); err == nil {
		t.Fatal("forged discover channel was accepted")
	}

	next := CatalogDiscoverContinuation{
		CellID: "7100000000000701", SessionID: "session-1", ClientTemplate: "2",
		ShowType: "169", TabType: "16", Offset: 20,
	}
	request, err := protocol.BuildDiscoverCellChangeRequest(profile, next, now)
	if err != nil {
		t.Fatal(err)
	}
	query, err := url.ParseQuery(request.URL.RawQuery)
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{
		"cell_id": next.CellID, "session_id": next.SessionID, "client_template": "2",
		"show_type": "169", "tab_type": "16", "offset": "20", "limit": "20",
		"change_type": "0", "client_req_type": "2",
	} {
		if query.Get(key) != want {
			t.Errorf("%s = %q, want %q", key, query.Get(key), want)
		}
	}
	if request.URL.Path != v103DiscoverCellChangePath {
		t.Fatalf("cell-change path = %s", request.URL.Path)
	}
	if _, err := protocol.BuildDiscoverCellChangeRequest(profile, CatalogDiscoverContinuation{CellID: "bad", SessionID: "s", TabType: "16", ShowType: "169"}, now); err == nil {
		t.Fatal("invalid cell continuation accepted")
	}
	if _, err := protocol.BuildDiscoverCellChangeRequest(profile, CatalogDiscoverContinuation{CellID: "7100000000000701", SessionID: "s", TabType: "bad", ShowType: "169"}, now); err == nil {
		t.Fatal("non-numeric tab type accepted")
	}
}

func TestV103ParseDiscoverTabAndCellChangeFixtures(t *testing.T) {
	protocol := v103Protocol()
	channel, err := protocol.ResolveDiscoverChannel("推荐")
	if err != nil {
		t.Fatal(err)
	}
	tab, err := protocol.ParseDiscoverTabResponse(http.StatusOK, v103Fixture(t, "v103-discover-tab-shape.json"), channel)
	if err != nil {
		t.Fatal(err)
	}
	if len(tab.Items) != 1 || tab.Items[0].ID != "7100000000000702" ||
		tab.Items[0].Title != "Preloaded Lantern" || tab.Items[0].EpisodeCount != 12 {
		t.Fatalf("tab items = %#v", tab.Items)
	}
	if tab.Continuation == nil || tab.Continuation.CellID != "7100000000000701" ||
		tab.Continuation.SessionID != "discover-session-001" ||
		tab.Continuation.ClientTemplate != "2" || tab.Continuation.TabType != "16" ||
		tab.Continuation.ShowType != "169" {
		t.Fatalf("tab continuation = %#v", tab.Continuation)
	}

	change, err := protocol.ParseDiscoverCellChangeResponse(http.StatusOK, v103Fixture(t, "v103-discover-cell-change-shape.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(change.Items) != 2 || change.Items[1].ID != "7100000000000703" ||
		change.Items[1].Title != "River Market" || change.Items[1].EpisodeCount != 2 ||
		!change.HasMore || change.NextOffset != 20 || change.SessionID != "discover-session-002" {
		t.Fatalf("change = %#v", change)
	}
	last, err := protocol.ParseDiscoverCellChangeResponse(http.StatusOK, v103Fixture(t, "v103-discover-cell-change-last.json"))
	if err != nil {
		t.Fatal(err)
	}
	if last.HasMore || len(last.Items) != 2 || last.Items[0].ID != "7100000000000705" ||
		last.Items[0].Title != "Side Street" || last.Items[0].EpisodeCount != 5 ||
		last.Items[1].ID != "7100000000000704" || last.Items[1].Title != "Classic Book" || last.Items[1].EpisodeCount != 31 {
		t.Fatalf("last page = %#v", last)
	}

	for _, body := range []string{
		`{"code":10001,"data":{"tab_item":[]}}`,
		`{"code":0,"data":{"tab_item":"bad"}}`,
	} {
		if _, err := protocol.ParseDiscoverTabResponse(http.StatusOK, []byte(body), channel); err == nil {
			t.Errorf("invalid discover response accepted: %s", body)
		}
	}
	if _, err := protocol.ParseDiscoverCellChangeResponse(http.StatusOK, []byte(`{"code":0,"data":{"has_more":true,"next_offset":-1}}`)); err == nil {
		t.Fatal("negative next_offset accepted")
	}
	if _, err := finishCatalogDiscoverPage([]CatalogItem{{ID: "7100000000000799", Title: "item"}}, CatalogDiscoverContinuation{Offset: 20}, CatalogDiscoverChange{
		Items: []CatalogItem{{ID: "7100000000000799", Title: "item"}}, HasMore: true, NextOffset: 20,
	}, "推荐"); err == nil {
		t.Fatal("non-advancing discovery offset accepted")
	}
	if _, err := protocol.ParseDiscoverCellChangeResponse(http.StatusBadGateway, []byte(`{}`)); err == nil {
		t.Fatal("non-2xx cell-change response accepted")
	}
}

func TestCatalogDiscoverUsesCoreLifecycleBudgetAndChannelBoundCursor(t *testing.T) {
	var paths []string
	var offsets []string
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/register":
			_, _ = w.Write([]byte(`{"device_id_str":"device-fixture-01","install_id_str":"install-fixture-01"}`))
		case "/activate":
			w.WriteHeader(http.StatusNoContent)
		case v103DiscoverTabPath:
			if r.URL.Query().Get("tab_type") != "-1" || r.Header.Get("x-argus") == "" || r.Header.Get("x-ladon") == "" {
				t.Errorf("unexpected signed bookmall tab request: %s headers=%v", r.URL, r.Header)
			}
			_, _ = w.Write(v103Fixture(t, "v103-discover-tab-shape.json"))
		case v103DiscoverCellChangePath:
			if r.Header.Get("x-argus") == "" || r.Header.Get("x-ladon") == "" {
				t.Errorf("cell-change request missing full signature headers: %v", r.Header)
			}
			offset := r.URL.Query().Get("offset")
			offsets = append(offsets, offset)
			switch offset {
			case "0":
				_, _ = w.Write(v103Fixture(t, "v103-discover-cell-change-shape.json"))
			case "20":
				_, _ = w.Write(v103Fixture(t, "v103-discover-cell-change-last.json"))
			default:
				t.Errorf("unexpected cell-change offset %q", offset)
				http.Error(w, "bad offset", http.StatusBadRequest)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	protocol := V103CatalogProtocol{APIOrigin: server.URL, RandomInt31: func() (int32, error) { return 19, nil }}
	deviceProtocol := &fixtureDeviceProtocol{origin: server.URL}
	client, err := NewClient(Options{
		RoundTripper: server.Client().Transport, ProfileStore: &memoryProfileStore{}, Device: testDevice(),
		DeviceProtocol: deviceProtocol, CatalogDiscoveryProtocol: protocol, Signer: NewV103Signer(),
		RequestBudget: 4, MaxConcurrentRequests: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	first, err := client.DiscoverCatalog(context.Background(), CatalogDiscoverOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Items) != 2 || first.Items[0].ID != "7100000000000702" ||
		first.Items[1].ID != "7100000000000703" || !first.HasMore || first.Cursor == "" {
		t.Fatalf("first discover page = %#v", first)
	}
	if strings.Contains(first.Cursor, "discover-session-002") {
		t.Fatal("cursor must be opaque rather than exposing the session in plain text")
	}
	if _, err := client.DiscoverCatalog(context.Background(), CatalogDiscoverOptions{Channel: "漫剧", Cursor: first.Cursor}); ErrorCodeOf(err) != CodeInvalidArgument {
		t.Fatalf("cross-channel cursor error = %q (%v)", ErrorCodeOf(err), err)
	}

	second, err := client.DiscoverCatalog(context.Background(), CatalogDiscoverOptions{Cursor: first.Cursor})
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Items) != 2 || second.Items[0].ID != "7100000000000705" ||
		second.Items[1].ID != "7100000000000704" || second.HasMore || second.Cursor != "" {
		t.Fatalf("second discover page = %#v", second)
	}
	if strings.Join(offsets, ",") != "0,20" {
		t.Fatalf("cell-change offsets = %v", offsets)
	}
	if deviceProtocol.registrations.Load() != 1 || deviceProtocol.activations.Load() != 1 {
		t.Fatalf("device lifecycle register=%d activate=%d", deviceProtocol.registrations.Load(), deviceProtocol.activations.Load())
	}
	wantPaths := "POST /register,GET /activate,GET " + v103DiscoverTabPath + ",GET " + v103DiscoverCellChangePath + ",GET " + v103DiscoverCellChangePath
	if got := strings.Join(paths, ","); got != wantPaths {
		t.Fatalf("request sequence = %s, want %s", got, wantPaths)
	}
}

func TestCatalogDiscoverCursorRejectsMalformedAndOversizedTokens(t *testing.T) {
	for _, token := range []string{"bad", "d1.!not-base64", "d1." + strings.Repeat("A", maxCatalogDiscoverCursorBytes)} {
		if _, _, err := decodeCatalogDiscoverCursor(token); err == nil {
			t.Errorf("invalid cursor accepted: %q", token)
		}
	}
	next := CatalogDiscoverContinuation{CellID: "7100000000000701", SessionID: "session", ShowType: "169", TabType: "16", Offset: 20}
	if _, err := encodeCatalogDiscoverCursor("推荐", next); err != nil {
		t.Fatal(err)
	}
	next.Offset = maxCatalogDiscoverOffset + 1
	if _, err := encodeCatalogDiscoverCursor("推荐", next); err == nil {
		t.Fatal("oversized offset accepted")
	}
}

func TestV103DiscoverVideoNestedArraysAreBoundedBeforeDecode(t *testing.T) {
	list := func(count int) string {
		return "[" + strings.TrimSuffix(strings.Repeat("null,", count), ",") + "]"
	}
	for _, tc := range []struct {
		name string
		body string
	}{
		{
			name: "video list",
			body: `{"video_detail":{"video_list":` + list(maxCatalogAuxiliaryItems+1) + `}}`,
		},
		{
			name: "video detail cards",
			body: `{"video_detail":{"video_detail_list":` + list(maxCatalogAuxiliaryItems+1) + `}}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := v103AppendDiscoverVideo(json.RawMessage(tc.body), &[]CatalogItem{}); err == nil {
				t.Fatal("oversized nested array accepted")
			}
		})
	}

	body := `{"video_detail":{"video_list":` + list(maxCatalogAuxiliaryItems) +
		`, "video_detail_list":` + list(maxCatalogAuxiliaryItems) + `}}`
	if err := v103AppendDiscoverVideo(json.RawMessage(body), &[]CatalogItem{}); err != nil {
		t.Fatalf("arrays exactly at the configured limit rejected: %v", err)
	}
}

func TestV103DiscoverCellCollectionsAreBoundedBeforeDecode(t *testing.T) {
	list := func(count int) string {
		return "[" + strings.TrimSuffix(strings.Repeat("null,", count), ",") + "]"
	}
	cases := []struct {
		name string
		raw  string
	}{
		{name: "root cells", raw: list(maxCatalogAuxiliaryItems + 1)},
		{name: "video_data", raw: `[{"video_data":` + list(maxCatalogAuxiliaryItems+1) + `}]`},
		{name: "video detail cards", raw: `[{"video_detail":{"video_detail_list":` + list(maxCatalogAuxiliaryItems+1) + `}}]`},
		{name: "book_data", raw: `[{"book_data":` + list(maxCatalogAuxiliaryItems+1) + `}]`},
		{name: "nested cell_data", raw: `[{"cell_data":` + list(maxCatalogAuxiliaryItems+1) + `}]`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := v103ParseDiscoverCells(json.RawMessage(tc.raw), &[]CatalogItem{}); err == nil {
				t.Fatal("oversized discover collection accepted")
			}
		})
	}

	// Each independently bounded collection accepts the exact configured limit.
	boundaryCases := []struct {
		name string
		raw  string
	}{
		{name: "root cells", raw: list(maxCatalogAuxiliaryItems)},
		{name: "video_data", raw: `[{"video_data":` + list(maxCatalogAuxiliaryItems) + `}]`},
		{name: "video detail cards", raw: `[{"video_detail":{"video_detail_list":` + list(maxCatalogAuxiliaryItems) + `}}]`},
		{name: "book_data", raw: `[{"book_data":` + list(maxCatalogAuxiliaryItems) + `}]`},
		{name: "nested cell_data", raw: `[{"cell_data":` + list(maxCatalogAuxiliaryItems) + `}]`},
	}
	for _, tc := range boundaryCases {
		t.Run(tc.name+"/at-limit", func(t *testing.T) {
			if err := v103ParseDiscoverCells(json.RawMessage(tc.raw), &[]CatalogItem{}); err != nil {
				t.Fatalf("collection at configured limit rejected: %v", err)
			}
		})
	}
}

func TestV103DiscoverRejectsOversizedTabArrayBeforeDecode(t *testing.T) {
	protocol := v103Protocol()
	channel, err := protocol.ResolveDiscoverChannel("推荐")
	if err != nil {
		t.Fatal(err)
	}
	oversized := "[" + strings.TrimSuffix(strings.Repeat("null,", maxCatalogAuxiliaryItems+1), ",") + "]"
	body := []byte(`{"code":0,"data":{"tab_item":` + oversized + `}}`)
	if _, err := protocol.ParseDiscoverTabResponse(http.StatusOK, body, channel); err == nil {
		t.Fatal("oversized discover tab array accepted")
	}
}


func TestV103DiscoverBoundsAggregateFanoutBeforeTypedDecode(t *testing.T) {
	cells := make([]any, maxCatalogAuxiliaryItems)
	for i := range cells {
		videos := make([]any, maxCatalogAuxiliaryItems)
		books := make([]any, maxCatalogAuxiliaryItems)
		for j := range videos {
			// A typed decoder would reject this value (series_title is numeric).
			videos[j] = map[string]any{"video_detail": map[string]any{"series_title": 7}}
			books[j] = map[string]any{}
		}
		cells[i] = map[string]any{"video_data": videos, "book_data": books}
	}
	body, err := json.Marshal(cells)
	if err != nil {
		t.Fatal(err)
	}
	err = v103ParseDiscoverCells(body, &[]CatalogItem{})
	if err == nil || !strings.Contains(err.Error(), "discover aggregate entry count exceeds its limit") {
		t.Fatalf("expected aggregate fanout error before typed decode, got %v", err)
	}
}

func TestV103DiscoverAcceptsExactAggregateFanoutLimit(t *testing.T) {
	cells := make([]any, maxCatalogAuxiliaryItems)
	for i := range cells {
		videos := make([]any, maxCatalogAuxiliaryItems)
		for j := range videos {
			videos[j] = nil
		}
		booksCount := maxCatalogAuxiliaryItems
		if i == 4 {
			booksCount = 12
		} else if i > 4 {
			booksCount = 0
		}
		books := make([]any, booksCount)
		for j := range books {
			books[j] = nil
		}
		cells[i] = map[string]any{"video_data": videos, "book_data": books}
	}
	body, err := json.Marshal(cells)
	if err != nil {
		t.Fatal(err)
	}
	if err := v103ParseDiscoverCells(body, &[]CatalogItem{}); err != nil {
		t.Fatalf("exact aggregate fanout limit rejected: %v", err)
	}
}
