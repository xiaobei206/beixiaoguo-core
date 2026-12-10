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

func TestV103ClassicRankRequestContracts(t *testing.T) {
	profile := v103TestProfile(t)
	protocol := v103Protocol()
	now := time.Date(2026, 12, 4, 10, 11, 12, 345000000, time.UTC)

	groupsRequest, err := protocol.BuildRankGroupsRequest(profile, now)
	if err != nil {
		t.Fatal(err)
	}
	if groupsRequest.Method != http.MethodGet || groupsRequest.URL.Path != v103DiscoverTabPath {
		t.Fatalf("groups request = %s %s", groupsRequest.Method, groupsRequest.URL)
	}
	groupsQuery, err := url.ParseQuery(groupsRequest.URL.RawQuery)
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{
		"tab_type": "11", "offset": "0", "client_req_type": "3",
		"bottom_tab_type": "0", "bottom_tab_type_list": "7,0,1,2,3,4",
	} {
		if got := groupsQuery.Get(key); got != want {
			t.Errorf("groups query %s=%q want %q", key, got, want)
		}
	}

	rowsRequest, err := protocol.BuildRankRowsRequest(profile, "", 40, now)
	if err != nil {
		t.Fatal(err)
	}
	if rowsRequest.Method != http.MethodGet || rowsRequest.URL.Path != v103DiscoverCellChangePath {
		t.Fatalf("rank rows request = %s %s", rowsRequest.Method, rowsRequest.URL)
	}
	query, err := url.ParseQuery(rowsRequest.URL.RawQuery)
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{
		"cell_id": v103DefaultRankCellID, "show_type": "169", "offset": "40",
		"limit": "20", "change_type": "1", "tab_type": "11",
		"client_req_type": "3", "user_is_login": "0",
	} {
		if got := query.Get(key); got != want {
			t.Errorf("rank query %s=%q want %q", key, got, want)
		}
	}
	if !strings.HasSuffix(rowsRequest.URL.RawQuery, "ts=1796379072&_rticket=1796379072345") {
		t.Errorf("rank query timestamp suffix = %s", rowsRequest.URL.RawQuery)
	}
	if _, err := protocol.BuildRankRowsRequest(profile, "invalid", 0, now); err == nil {
		t.Fatal("invalid rank cell ID accepted")
	}
	if _, err := protocol.BuildRankRowsRequest(profile, v103DefaultRankCellID, -1, now); err == nil {
		t.Fatal("negative rank offset accepted")
	}
	if _, err := protocol.BuildRankRowsRequest(profile, v103DefaultRankCellID, maxCatalogRankOffset+1, now); err == nil {
		t.Fatal("oversized rank offset accepted")
	}
}

func TestV103ParseClassicRankGroupsAndRows(t *testing.T) {
	protocol := v103Protocol()
	groups, err := protocol.ParseRankGroupsResponse(http.StatusOK, v103Fixture(t, "v103-rank-groups-shape.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) != 2 || groups[0] != (CatalogRankGroup{ID: "book_rank_week", Name: "周榜"}) ||
		groups[1] != (CatalogRankGroup{ID: "2", Name: "高分榜"}) {
		t.Fatalf("rank groups = %#v", groups)
	}

	page, err := protocol.ParseRankRowsResponse(http.StatusOK, v103Fixture(t, "v103-rank-rows-shape.json"), 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 2 || !page.HasMore || page.NextOffset != 20 {
		t.Fatalf("rank page metadata = %#v", page)
	}
	if page.Items[0].ID != "7100000000000501" || page.Items[0].Title != "Fixture Rank One" ||
		page.Items[0].Author != "Fixture Author" || page.Items[0].Rank != 1 ||
		page.Items[0].RankScore != "2550万热度" {
		t.Fatalf("first rank row = %#v", page.Items[0])
	}
	if page.Items[1].Rank != 2 {
		t.Fatalf("second rank position = %d", page.Items[1].Rank)
	}

	last, err := protocol.ParseRankRowsResponse(http.StatusOK, v103Fixture(t, "v103-rank-rows-last.json"), 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(last.Items) != 1 || last.HasMore || last.NextOffset != 0 || last.Items[0].Rank != 3 {
		t.Fatalf("last rank page = %#v", last)
	}

	for _, body := range []string{
		`{"code":10001,"data":{"has_more":false,"cell_view":{"book_data":[]}}}`,
		`{"code":0,"data":{"has_more":true,"next_offset":0,"cell_view":{"book_data":[{"book_id":"7100000000000501","book_name":"ok"}]}}}`,
		`{"code":0,"data":{"has_more":true,"next_offset":20,"cell_view":{"book_data":[{"book_id":"7100000000000501","book_name":"ok","rank_score":"bad\u0000score"}]}}}`,
		`{"code":0,"data":{"has_more":false,"next_offset":0,"cell_view":{"book_data":[{"book_id":"7100000000000501","book_name":"ok","rank_score":{"value":1}}]}}}`,
	} {
		if _, err := protocol.ParseRankRowsResponse(http.StatusOK, []byte(body), 0); err == nil {
			t.Errorf("invalid rank rows accepted: %s", body)
		}
	}
	if _, err := protocol.ParseRankGroupsResponse(http.StatusOK, []byte(`{"code":10001}`)); err == nil {
		t.Fatal("rank groups accepted an upstream error code")
	}
	if _, err := protocol.ParseRankRowsResponse(http.StatusBadGateway, []byte(`{}`), 0); err == nil {
		t.Fatal("rank rows accepted non-2xx status")
	}
}

func TestClientClassicRankRequestsReuseActiveProfileAndSigner(t *testing.T) {
	var paths []string
	var rowQueries []url.Values
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/register":
			_, _ = w.Write([]byte(`{"device_id_str":"device-rank-01","install_id_str":"install-rank-01"}`))
		case "/activate":
			w.WriteHeader(http.StatusNoContent)
		case v103DiscoverTabPath:
			if r.URL.Query().Get("tab_type") != "11" {
				t.Errorf("rank groups tab_type = %q", r.URL.Query().Get("tab_type"))
			}
			if r.Header.Get("x-argus") == "" || r.Header.Get("x-ladon") == "" {
				t.Errorf("rank groups request missing full sign_v3 headers")
			}
			_, _ = w.Write(v103Fixture(t, "v103-rank-groups-shape.json"))
		case v103DiscoverCellChangePath:
			if r.Header.Get("x-argus") == "" || r.Header.Get("x-ladon") == "" {
				t.Errorf("rank rows request missing full sign_v3 headers")
			}
			rowQueries = append(rowQueries, r.URL.Query())
			switch r.URL.Query().Get("offset") {
			case "0":
				_, _ = w.Write(v103Fixture(t, "v103-rank-rows-shape.json"))
			case "20":
				_, _ = w.Write(v103Fixture(t, "v103-rank-rows-last.json"))
			default:
				t.Errorf("unexpected rank offset %q", r.URL.Query().Get("offset"))
				http.Error(w, "bad offset", http.StatusBadRequest)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	deviceProtocol := &fixtureDeviceProtocol{origin: server.URL}
	client, err := NewClient(Options{
		RoundTripper:   server.Client().Transport,
		ProfileStore:   &memoryProfileStore{},
		Device:         testDevice(),
		DeviceProtocol: deviceProtocol,
		CatalogRankingProtocol: V103CatalogProtocol{
			APIOrigin:   server.URL,
			RandomInt31: func() (int32, error) { return 23, nil },
		},
		Signer:                NewV103Signer(),
		RequestBudget:         4,
		MaxConcurrentRequests: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	if _, err := client.GetCatalogRankRows(context.Background(), CatalogRankRowsOptions{CellID: "   "}); ErrorCodeOf(err) != CodeInvalidArgument {
		t.Fatalf("whitespace-only cell ID error = %v, want invalid_argument", err)
	}

	groups, err := client.GetCatalogRankGroups(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) != 2 || groups[0].Name != "周榜" {
		t.Fatalf("rank groups = %#v", groups)
	}
	first, err := client.GetCatalogRankRows(context.Background(), CatalogRankRowsOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Items) != 2 || !first.HasMore || first.NextOffset != 20 {
		t.Fatalf("first rank page = %#v", first)
	}
	second, err := client.GetCatalogRankRows(context.Background(), CatalogRankRowsOptions{
		CellID: v103DefaultRankCellID,
		Offset: first.NextOffset,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Items) != 1 || second.Items[0].ID != "7100000000000503" || second.HasMore {
		t.Fatalf("second rank page = %#v", second)
	}
	if deviceProtocol.registrations.Load() != 1 || deviceProtocol.activations.Load() != 1 {
		t.Fatalf("device lifecycle register=%d activate=%d", deviceProtocol.registrations.Load(), deviceProtocol.activations.Load())
	}
	if len(rowQueries) != 2 || rowQueries[0].Get("cell_id") != v103DefaultRankCellID ||
		rowQueries[0].Get("offset") != "0" || rowQueries[1].Get("offset") != "20" {
		t.Fatalf("rank row queries = %#v", rowQueries)
	}
	if len(paths) != 5 || strings.Join(paths, ",") != "POST /register,GET /activate,GET "+v103DiscoverTabPath+",GET "+v103DiscoverCellChangePath+",GET "+v103DiscoverCellChangePath {
		t.Fatalf("rank request sequence = %v", paths)
	}
}

func TestV103RankRowsDeriveMissingNextOffsetFromRawResponseRows(t *testing.T) {
	body := []byte(`{"code":0,"data":{"has_more":true,"cell_view":{"book_data":[
		{"book_id":"7100000000000521","book_name":"Valid rank row"},
		{"book_id":"","book_name":"Filtered row"}
	]}}}`)
	page, err := v103Protocol().ParseRankRowsResponse(http.StatusOK, body, 20)
	if err != nil {
		t.Fatalf("derive missing next offset: %v", err)
	}
	if len(page.Items) != 1 || page.Items[0].ID != "7100000000000521" || page.NextOffset != 22 || !page.HasMore {
		t.Fatalf("derived rank page = %#v, want one item and next offset 22 from two raw rows", page)
	}

	nullOffsetBody := []byte(`{"code":0,"data":{"has_more":true,"next_offset":null,"cell_view":{"book_data":[
		{"book_id":"7100000000000522","book_name":"Null offset row"}
	]}}}`)
	nullPage, err := v103Protocol().ParseRankRowsResponse(http.StatusOK, nullOffsetBody, 40)
	if err != nil {
		t.Fatalf("derive null next offset: %v", err)
	}
	if nullPage.NextOffset != 41 {
		t.Fatalf("null next offset derived to %d, want 41", nullPage.NextOffset)
	}

	if _, err := v103Protocol().ParseRankRowsResponse(http.StatusOK, []byte(`{"code":0,"data":{"has_more":true,"cell_view":{"book_data":[{"book_id":"7100000000000523","book_name":"Boundary row"}]}}}`), maxCatalogRankOffset); err == nil {
		t.Fatal("derived next offset beyond the maximum was accepted")
	}
}

func TestV103RankGroupsPreflightBoundsTreeBeforeDecode(t *testing.T) {
	withinLimit := []byte(`{"code":0,"data":[` + strings.TrimSuffix(strings.Repeat("null,", maxV103RankGroupsNodes-3), ",") + `]}`)
	if err := preflightV103RankGroupsTree(withinLimit); err != nil {
		t.Fatalf("accepted tree at node limit: %v", err)
	}

	overLimit := []byte(`{"code":0,"data":[` + strings.TrimSuffix(strings.Repeat("null,", maxV103RankGroupsNodes-2), ",") + `]}`)
	if err := preflightV103RankGroupsTree(overLimit); err == nil || !strings.Contains(err.Error(), "node limit") {
		t.Fatalf("node-limit error = %v, want node limit", err)
	}

	deep := []byte(strings.Repeat("[", maxV103RankGroupsDepth+1) + "0" + strings.Repeat("]", maxV103RankGroupsDepth+1))
	if err := preflightV103RankGroupsTree(deep); err == nil || !strings.Contains(err.Error(), "nesting") {
		t.Fatalf("depth-limit error = %v, want nesting limit", err)
	}

	if err := preflightV103RankGroupsTree([]byte(`{"code":0} {}`)); err == nil || !strings.Contains(err.Error(), "trailing") {
		t.Fatalf("trailing-data error = %v, want trailing JSON rejection", err)
	}
}

func TestV103RankRowsRejectOversizedBookDataArray(t *testing.T) {
	rows := make([]any, maxCatalogAuxiliaryItems+1)
	for i := range rows {
		rows[i] = map[string]any{"book_id": "7100000000000501", "book_name": "Fixture"}
	}
	encoded, err := json.Marshal(map[string]any{
		"code": 0,
		"data": map[string]any{
			"has_more":  false,
			"cell_view": map[string]any{"book_data": rows},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := v103Protocol().ParseRankRowsResponse(http.StatusOK, encoded, 0); err == nil {
		t.Fatal("oversized ranking book_data array was accepted")
	}
}
