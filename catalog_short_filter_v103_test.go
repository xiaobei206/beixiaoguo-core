package core

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestV103ShortFilterRequestsSignerAndParser(t *testing.T) {
	profile := v103TestProfile(t)
	protocol := v103Protocol()
	now := time.Date(2026, 12, 4, 4, 5, 6, 123000000, time.UTC)

	panel, err := protocol.BuildShortFilterPanelRequest(profile, "comic_series", now)
	if err != nil {
		t.Fatal(err)
	}
	if panel.Method != http.MethodPost || panel.URL.Path != v103ShortFilterPath {
		t.Fatalf("panel request = %s %s", panel.Method, panel.URL)
	}
	panelBody, err := readRequestBodyForV103Test(panel)
	if err != nil {
		t.Fatal(err)
	}
	var panelInput map[string]any
	if err := json.Unmarshal(panelBody, &panelInput); err != nil {
		t.Fatal(err)
	}
	if panelInput["req_scene"] != "comic_series" || panelInput["req_type"] != "only_panel" {
		t.Fatalf("panel body = %s", panelBody)
	}
	if _, err := NewV103Signer().Sign(context.Background(), SigningInput{
		Method: panel.Method, URL: panel.URL.String(), Body: panelBody, Profile: profile,
	}); err != nil {
		t.Fatalf("short-filter panel signer: %v", err)
	}

	selections := map[string][]string{"genre": {"comic_series"}, "online_time": {"recent"}}
	content, err := protocol.BuildShortFilterRequest(profile, selections, 18,
		[]string{"7100000000000101"}, "filter-session", now)
	if err != nil {
		t.Fatal(err)
	}
	contentBody, err := readRequestBodyForV103Test(content)
	if err != nil {
		t.Fatal(err)
	}
	var input map[string]any
	if err := json.Unmarshal(contentBody, &input); err != nil {
		t.Fatal(err)
	}
	selectItems, ok := input["select_items"].(map[string]any)
	if !ok || input["req_type"] != "only_content" || input["req_scene"] != "comic_series" ||
		input["offset"] != float64(18) || input["limit"] != float64(18) ||
		input["filter_ids"] != "7100000000000101" || input["session_id"] != "filter-session" ||
		selectItems["genre"].([]any)[0] != "comic_series" || len(selectItems) != len(catalogShortFilterKeys) {
		t.Fatalf("content body = %s", contentBody)
	}
	if _, err := NewV103Signer().Sign(context.Background(), SigningInput{
		Method: content.Method, URL: content.URL.String(), Body: contentBody, Profile: profile,
	}); err != nil {
		t.Fatalf("short-filter content signer: %v", err)
	}

	parsed, err := protocol.ParseShortFilterResponse(http.StatusOK, []byte(`{
		"code":0,"data":{
			"selector_rows":[{"type":"genre","row_name":"类型","items":[
				{"show_name":"漫剧","selector_item_id":"comic_series"},
				{"show_name":"短剧","selector_item_id":12}
			]}],
			"video_data":[
				{"series_id_str":"7100000000000201","series_title":"Lantern Court",
				 "series_intro":"first line\nsecond line","series_cover":"https://media.example/cover.jpg","episode_cnt":"24"}
			],
			"next_offset":18,"has_more":true,"session_id":"filter-session"
		}}
	`))
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed.Rows) != 1 || parsed.Rows[0].Options[1].Value != "12" ||
		len(parsed.Items) != 1 || parsed.Items[0].ID != "7100000000000201" ||
		parsed.Items[0].EpisodeCount != 24 || parsed.NextOffset != 18 ||
		!parsed.HasMore || parsed.SessionID != "filter-session" {
		t.Fatalf("parsed response = %#v", parsed)
	}
}

func TestV103ShortFilterUsesIndependentDistributionOrigin(t *testing.T) {
	profile := v103TestProfile(t)
	now := time.Date(2026, 12, 4, 4, 5, 6, 123000000, time.UTC)
	protocol := V103CatalogProtocol{
		APIOrigin:          "https://regional-api.example.test",
		DistributionOrigin: "https://distribution.example.test",
	}
	request, err := protocol.BuildShortFilterPanelRequest(profile, "", now)
	if err != nil {
		t.Fatal(err)
	}
	if request.URL.Host != "distribution.example.test" {
		t.Fatalf("distribution request used API origin: %s", request.URL)
	}

	// The pinned v1.0.3 defaults share APIHost, but explicit API routing must
	// not silently change the independently configured distribution route.
	protocol.DistributionOrigin = ""
	request, err = protocol.BuildShortFilterPanelRequest(profile, "", now)
	if err != nil {
		t.Fatal(err)
	}
	if request.URL.Host != "api5-normal-sinfonlinea.fqnovel.com" {
		t.Fatalf("default distribution host = %s", request.URL.Host)
	}
}

func TestCatalogShortFilterCursorAndInvalidSelectionBounds(t *testing.T) {
	selections := map[string][]string{"genre": {"ai_series"}, "sort": {"hot"}}
	cursor := catalogShortFilterCursor{
		Version: 1, Offset: 18, Seen: []string{"7100000000000101"},
		Session: "session-1", Selections: selections,
	}
	token, err := encodeCatalogShortFilterCursor(cursor)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := decodeCatalogShortFilterCursor(token)
	if err != nil || decoded.Version != cursor.Version || decoded.Offset != cursor.Offset ||
		decoded.Session != cursor.Session || !containsString(decoded.Seen, cursor.Seen[0]) ||
		decoded.Selections["genre"][0] != "ai_series" {
		t.Fatalf("decoded cursor = %#v, err=%v", decoded, err)
	}
	for _, bad := range []string{"wrong." + strings.TrimPrefix(token, "sf1."), "sf1.!", strings.Repeat("x", maxCatalogShortFilterCursorBytes+1)} {
		if _, err := decodeCatalogShortFilterCursor(bad); err == nil {
			t.Errorf("accepted bad cursor %q", bad)
		}
	}
	for _, invalid := range []map[string][]string{
		{"unknown": {"1"}},
		{"genre": {"short_play", "comic_series"}},
		{"sort": {""}},
		{"sort": {strings.Repeat("x", maxCatalogShortFilterValueBytes+1)}},
	} {
		if _, err := normalizeCatalogShortFilterSelections(invalid); err == nil {
			t.Errorf("accepted invalid selections %#v", invalid)
		}
	}
}

func TestCatalogShortFilterPanelAndContentPagination(t *testing.T) {
	var requests []string
	server := httptest.NewTLSServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requests = append(requests, request.Method+" "+request.URL.Path)
		if request.URL.Path == "/register" {
			_, _ = writer.Write([]byte(`{"device_id_str":"device-fixture-01","install_id_str":"install-fixture-01"}`))
			return
		}
		if request.URL.Path == "/activate" {
			writer.WriteHeader(http.StatusNoContent)
			return
		}
		if request.URL.Path != v103ShortFilterPath || request.Method != http.MethodPost ||
			request.Header.Get("X-Fixture-Signature") != "verified" {
			http.NotFound(writer, request)
			return
		}
		var input map[string]any
		if err := json.NewDecoder(request.Body).Decode(&input); err != nil {
			t.Errorf("decode request body: %v", err)
		}
		switch input["req_type"] {
		case "only_panel":
			if input["req_scene"] != "default" {
				t.Errorf("panel scene = %#v", input["req_scene"])
			}
			_, _ = writer.Write([]byte(`{"code":0,"data":{"selector_rows":[
				{"type":"genre","row_name":"类型","items":[{"show_name":"真人短剧","selector_item_id":"short_play"}]}
			]}}`))
		case "only_content":
			switch input["offset"] {
			case float64(0):
				if input["session_id"] != "" {
					t.Errorf("first-page session = %#v", input["session_id"])
				}
				if input["filter_ids"] != "" {
					t.Errorf("first filter_ids = %#v", input["filter_ids"])
				}
				_, _ = writer.Write([]byte(`{"code":0,"data":{"video_data":[
					{"series_id_str":"7100000000000101","series_title":"First"}
				],"next_offset":18,"has_more":true,"session_id":"session-1"}}`))
			case float64(18):
				if input["session_id"] != "session-1" {
					t.Errorf("next-page session = %#v", input["session_id"])
				}
				if input["filter_ids"] != "7100000000000101" {
					t.Errorf("next filter_ids = %#v", input["filter_ids"])
				}
				_, _ = writer.Write([]byte(`{"code":0,"data":{"video_data":[
					{"series_id_str":"7100000000000102","series_title":"Second"}
				],"next_offset":36,"has_more":false,"session_id":"session-1"}}`))
			default:
				t.Errorf("unexpected offset %#v", input["offset"])
			}
		default:
			t.Errorf("unexpected req_type %#v", input["req_type"])
		}
	}))
	defer server.Close()

	signer := &fixtureSigner{}
	client, err := NewClient(Options{
		RoundTripper:        server.Client().Transport,
		ProfileStore:        &memoryProfileStore{},
		Device:              testDevice(),
		DeviceProtocol:      &fixtureDeviceProtocol{origin: server.URL},
		ShortFilterProtocol: V103CatalogProtocol{APIOrigin: server.URL, DistributionOrigin: server.URL},
		Signer:              signer,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	rows, err := client.ShortFilterPanel(context.Background(), "")
	if err != nil || len(rows) != 1 || rows[0].Key != "genre" {
		t.Fatalf("panel rows = %#v, err=%v", rows, err)
	}
	selections := map[string][]string{"genre": {"short_play"}}
	first, err := client.ShortFilter(context.Background(), CatalogShortFilterOptions{Selections: selections})
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Items) != 1 || first.Items[0].ID != "7100000000000101" || !first.HasMore || first.Cursor == "" {
		t.Fatalf("first page = %#v", first)
	}
	if _, err := client.ShortFilter(context.Background(), CatalogShortFilterOptions{
		Selections: map[string][]string{"genre": {"ai_series"}}, Cursor: first.Cursor,
	}); ErrorCodeOf(err) != CodeInvalidArgument {
		t.Fatalf("cursor accepted changed selections: %v", err)
	}
	second, err := client.ShortFilter(context.Background(), CatalogShortFilterOptions{Cursor: first.Cursor})
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Items) != 1 || second.Items[0].ID != "7100000000000102" || second.HasMore || second.Cursor != "" {
		t.Fatalf("second page = %#v", second)
	}
	if len(requests) != 5 || signer.calls.Load() != 3 {
		t.Fatalf("request sequence=%#v signed calls=%d", requests, signer.calls.Load())
	}
}

func TestCatalogShortFilterRejectsAmbiguousPanelRowsItemsAndCursorHistory(t *testing.T) {
	rows := []CatalogShortFilterRow{{
		Key: "genre", Name: " 类型 ",
		Options: []CatalogShortFilterOption{{Name: " 漫剧 ", Value: " comic_series "}},
	}}
	if err := validateCatalogShortFilterRows(rows); err != nil {
		t.Fatal(err)
	}
	if rows[0].Name != "类型" || rows[0].Options[0].Name != "漫剧" ||
		rows[0].Options[0].Value != "comic_series" {
		t.Fatalf("panel row was not normalized: %#v", rows)
	}
	for _, invalidRows := range [][]CatalogShortFilterRow{
		{{Key: "genre", Name: "类型", Options: []CatalogShortFilterOption{{Name: "空值", Value: " "}}}},
		{{Key: "genre", Name: "类型", Options: []CatalogShortFilterOption{
			{Name: "漫剧", Value: "comic_series"}, {Name: "漫剧 ", Value: " comic_series "},
		}}},
	} {
		if err := validateCatalogShortFilterRows(invalidRows); err == nil {
			t.Errorf("accepted ambiguous selector rows: %#v", invalidRows)
		}
	}

	duplicateItems := []CatalogItem{
		{ID: "7100000000000101", Title: "First"},
		{ID: "7100000000000101", Title: "Duplicate"},
	}
	if err := validateCatalogShortFilterItems(duplicateItems); err == nil {
		t.Fatal("accepted duplicate series IDs in one page")
	}

	duplicateSeen := catalogShortFilterCursor{
		Version: 1, Offset: 18, Seen: []string{"7100000000000101", "7100000000000101"},
		Session: "session-1", Selections: map[string][]string{"genre": {"short_play"}},
	}
	if _, err := encodeCatalogShortFilterCursor(duplicateSeen); err == nil {
		t.Fatal("encoded duplicate seen IDs")
	}
	raw, err := json.Marshal(duplicateSeen)
	if err != nil {
		t.Fatal(err)
	}
	forged := "sf1." + base64.RawURLEncoding.EncodeToString(raw)
	if _, err := decodeCatalogShortFilterCursor(forged); err == nil {
		t.Fatal("decoded forged cursor with duplicate seen IDs")
	}
}

func TestCatalogShortFilterRejectsInvalidArgumentsBeforeNetwork(t *testing.T) {
	client, err := NewClient(Options{Device: testDevice(), ShortFilterProtocol: V103CatalogProtocol{}, Signer: NewV103Signer()})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if _, err := client.ShortFilterPanel(context.Background(), "unknown"); ErrorCodeOf(err) != CodeInvalidArgument {
		t.Fatalf("invalid panel genre error=%v", err)
	}
	if _, err := client.ShortFilter(context.Background(), CatalogShortFilterOptions{
		Selections: map[string][]string{"unknown": {"x"}},
	}); ErrorCodeOf(err) != CodeInvalidArgument {
		t.Fatalf("invalid selection error=%v", err)
	}
	if _, err := client.ShortFilter(context.Background(), CatalogShortFilterOptions{Cursor: "bad"}); ErrorCodeOf(err) != CodeInvalidArgument {
		t.Fatalf("invalid cursor error=%v", err)
	}
}

func TestV103ShortFilterRejectsOversizedSelectorArraysBeforeTypedDecode(t *testing.T) {
	protocol := V103CatalogProtocol{}
	tooManyRows := strings.TrimSuffix(strings.Repeat(`{"type":"genre","row_name":"类型","items":[]},`, maxCatalogShortFilterRows+1), ",")
	body := []byte(`{"code":0,"data":{"selector_rows":[` + tooManyRows + `]}}`)
	if _, err := protocol.ParseShortFilterResponse(http.StatusOK, body); err == nil ||
		!strings.Contains(err.Error(), "selector rows") {
		t.Fatalf("oversized selector rows error = %v, want row-limit rejection", err)
	}

	tooManyOptions := strings.TrimSuffix(strings.Repeat(`{"show_name":"选项","selector_item_id":"1"},`, maxCatalogShortFilterOptions+1), ",")
	body = []byte(`{"code":0,"data":{"selector_rows":[{"type":"genre","row_name":"类型","items":[` +
		tooManyOptions + `]}]}}`)
	if _, err := protocol.ParseShortFilterResponse(http.StatusOK, body); err == nil ||
		!strings.Contains(err.Error(), "selector options") {
		t.Fatalf("oversized selector options error = %v, want option-limit rejection", err)
	}
}

func TestV103ShortFilterAcceptsSelectorArraysAtConfiguredLimits(t *testing.T) {
	protocol := V103CatalogProtocol{}
	rows := strings.TrimSuffix(strings.Repeat(`{"type":"genre","row_name":"类型","items":[]},`, maxCatalogShortFilterRows), ",")
	body := []byte(`{"code":0,"data":{"selector_rows":[` + rows + `]}}`)
	parsed, err := protocol.ParseShortFilterResponse(http.StatusOK, body)
	if err != nil || len(parsed.Rows) != maxCatalogShortFilterRows {
		t.Fatalf("selector rows at limit = %d, err=%v", len(parsed.Rows), err)
	}

	options := strings.TrimSuffix(strings.Repeat(`{"show_name":"选项","selector_item_id":"1"},`, maxCatalogShortFilterOptions), ",")
	body = []byte(`{"code":0,"data":{"selector_rows":[{"type":"genre","row_name":"类型","items":[` +
		options + `]}]}}`)
	parsed, err = protocol.ParseShortFilterResponse(http.StatusOK, body)
	if err != nil || len(parsed.Rows) != 1 || len(parsed.Rows[0].Options) != maxCatalogShortFilterOptions {
		t.Fatalf("selector options at limit = %#v, err=%v", parsed.Rows, err)
	}
}


func TestV103ShortFilterBoundsContentBeforeTypedDecode(t *testing.T) {
	protocol := V103CatalogProtocol{}
	list := func(count int) string {
		return "[" + strings.TrimSuffix(strings.Repeat("null,", count), ",") + "]"
	}
	body := []byte(`{"code":0,"data":{"video_data":` + list(maxCatalogShortFilterItems+1) + `}}`)
	if _, err := protocol.ParseShortFilterResponse(http.StatusOK, body); err == nil ||
		!strings.Contains(err.Error(), "content items") {
		t.Fatalf("oversized short-filter content error = %v, want preflight limit rejection", err)
	}

	body = []byte(`{"code":0,"data":{"video_data":` + list(maxCatalogShortFilterItems) + `}}`)
	if _, err := protocol.ParseShortFilterResponse(http.StatusOK, body); err != nil {
		t.Fatalf("content at configured limit rejected: %v", err)
	}
}
