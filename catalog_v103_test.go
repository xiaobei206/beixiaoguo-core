package core

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func v103TestProfile(t *testing.T) DeviceProfile {
	t.Helper()
	device := DeviceDescriptor{
		Brand: "Xiaomi", Model: "Redmi K80 Pro", OSVersion: "17",
		OSAPI: 37, Build: "TEST-BUILD", Resolution: "1280*2772",
		DPI: 480, Channel: "xiaomi_8662_64",
	}
	profile, err := NewAnonymousDeviceProfile(device, bytes.NewReader(make([]byte, 72)), func() time.Time {
		return time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)
	})
	if err != nil {
		t.Fatal(err)
	}
	profile.DeviceID = "7100000000000991"
	profile.InstallID = "7100000000000992"
	profile.RegisteredAt = time.Date(2026, 12, 3, 0, 1, 0, 0, time.UTC)
	return profile
}

func v103Fixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "m2", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func v103Protocol() V103CatalogProtocol {
	return V103CatalogProtocol{
		APIOrigin:   "https://api.example.invalid",
		RandomInt31: func() (int32, error) { return 7, nil },
	}
}

func TestV103BuildSearchRequestUsesOrderedLegacyQuery(t *testing.T) {
	profile := v103TestProfile(t)
	now := time.Date(2026, 12, 3, 10, 11, 12, 345000000, time.UTC)
	request, err := v103Protocol().BuildSearchRequest(profile, CatalogSearchOptions{
		Query: "lantern court", Cursor: "20", PageSize: 10,
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if request.Method != http.MethodGet || request.URL.Host != "api.example.invalid" || request.URL.Path != v103SearchPath {
		t.Fatalf("request target = %s %s", request.Method, request.URL.String())
	}
	keys := make([]string, 0)
	for _, field := range strings.Split(request.URL.RawQuery, "&") {
		key, _, ok := strings.Cut(field, "=")
		if !ok {
			t.Fatalf("query component missing '=': %q", field)
		}
		keys = append(keys, key)
	}
	wantPrefix := []string{"iid", "device_id", "ac", "channel", "aid", "app_name", "cdid"}
	if len(keys) < len(wantPrefix) {
		t.Fatalf("query keys = %#v", keys)
	}
	for i, key := range wantPrefix {
		if keys[i] != key {
			t.Fatalf("query order at %d = %q, want %q", i, keys[i], key)
		}
	}
	if !strings.Contains(request.URL.RawQuery, "query=lantern%20court&tab_type=11&count=10&offset=20") {
		t.Fatalf("search parameters missing or reordered: %s", request.URL.RawQuery)
	}
	if !strings.HasSuffix(request.URL.RawQuery, "ts=1796292672&_rticket=1796292672345") {
		t.Fatalf("timestamp fields were not appended in order: %s", request.URL.RawQuery)
	}
	if got := request.Header.Get("x-reading-request"); got != "1796292672345-7" {
		t.Fatalf("x-reading-request = %q", got)
	}
	if got := request.Header.Get("User-Agent"); !strings.Contains(got, "Android 17; zh_CN; Redmi K80 Pro; Build/TEST-BUILD; Cronet/TTNetVersion:8d40f833") {
		t.Fatalf("User-Agent has unexpected value: %q", got)
	}
}

func TestV103BuildSearchRequestAddsDeduplicatedFilters(t *testing.T) {
	profile := v103TestProfile(t)
	request, err := v103Protocol().BuildSearchRequest(profile, CatalogSearchOptions{
		Query: "lantern court",
		Filters: []string{
			catalogSearchFilterComic,
			catalogSearchFilterShortPlay,
			catalogSearchFilterComic,
		},
	}, time.Date(2026, 12, 3, 10, 11, 12, 345000000, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := request.URL.Query().Get("selected_items"), "content_type_dynamic_comic,content_type_short_play"; got != want {
		t.Fatalf("selected_items = %q, want %q", got, want)
	}
	if got, want := strings.Count(request.URL.RawQuery, "selected_items="), 1; got != want {
		t.Fatalf("selected_items occurrences = %d, want %d: %s", got, want, request.URL.RawQuery)
	}
	if !strings.Contains(request.URL.RawQuery, "user_is_login=0&selected_items=content_type_dynamic_comic%2Ccontent_type_short_play&ts=") {
		t.Fatalf("selected_items query order differs from pinned upstream contract: %s", request.URL.RawQuery)
	}
}

func TestV103BuildSearchRequestRejectsInvalidFilters(t *testing.T) {
	profile := v103TestProfile(t)
	for _, filters := range [][]string{
		{"unknown_filter"},
		make([]string, maxCatalogSearchFilterInputs+1),
	} {
		_, err := v103Protocol().BuildSearchRequest(profile, CatalogSearchOptions{
			Query: "test", Filters: filters,
		}, time.Now())
		if err == nil {
			t.Errorf("invalid filters %#v were accepted", filters)
		}
	}
}

func TestV103BuildSeriesDetailRequestBodyAndHeaders(t *testing.T) {
	profile := v103TestProfile(t)
	now := time.Date(2026, 12, 3, 10, 11, 12, 345000000, time.UTC)
	request, err := v103Protocol().BuildSeriesDetailRequest(profile, "7100000000000101", now)
	if err != nil {
		t.Fatal(err)
	}
	if request.Method != http.MethodPost || request.URL.Path != v103SeriesPath {
		t.Fatalf("request target = %s %s", request.Method, request.URL.String())
	}
	raw, err := io.ReadAll(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	_ = request.Body.Close()
	var decoded struct {
		SeriesID string `json:"series_id"`
		BizParam struct {
			CallerScene            string `json:"caller_scene"`
			DetailPageVersion      int    `json:"detail_page_version"`
			FromVideoID            string `json:"from_video_id"`
			NeedAllVideoDefinition bool   `json:"need_all_video_definition"`
			NeedMP4Align           bool   `json:"need_mp4_align"`
			Source                 int    `json:"source"`
			VideoIDType            int    `json:"video_id_type"`
		} `json:"biz_param"`
	}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.SeriesID != "7100000000000101" || decoded.BizParam.CallerScene != "single_col" ||
		decoded.BizParam.DetailPageVersion != 0 || decoded.BizParam.Source != 4 || decoded.BizParam.VideoIDType != 1 ||
		decoded.BizParam.NeedAllVideoDefinition || decoded.BizParam.NeedMP4Align || decoded.BizParam.FromVideoID != "" {
		t.Fatalf("unexpected detail body: %s", raw)
	}
	if request.Header.Get("Content-Type") != "application/json; charset=utf-8" ||
		request.Header.Get("x-ss-stub") == "" || !strings.Contains(request.Header.Get("User-Agent"), "/74332 ") {
		t.Fatalf("missing V5 protocol headers: %#v", request.Header)
	}
	query := request.URL.Query()
	if query.Get("ts") != "" || query.Get("version_name") != v103PlaybackVersionName ||
		query.Get("rom_version") != profile.Device.PlaybackROMVersion() {
		t.Fatalf("series detail query does not match V5 profile: %s", request.URL.RawQuery)
	}
	if _, err := v103Protocol().BuildSeriesDetailRequest(profile, "not-an-id", now); err == nil {
		t.Fatal("invalid series ID accepted")
	}
}

func TestV103ParsesSearchResponseAndNumericIDs(t *testing.T) {
	page, err := v103Protocol().ParseSearchResponse(http.StatusOK, v103Fixture(t, "v103-search-response-shape.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 {
		t.Fatalf("items=%d, want 1: %#v", len(page.Items), page.Items)
	}
	item := page.Items[0]
	if item.ID != "7100000000000101" || item.Title != "Lantern Court" ||
		item.Description != "Synthetic fixture synopsis" ||
		item.CoverURL != "https://media.invalid/lantern-cover.jpg?x-expires=1796421100" ||
		item.CoverExpiresAt.Unix() != 1796421100 || item.EpisodeCount != 2 {
		t.Fatalf("unexpected catalog item: %#v", item)
	}
	if !page.HasMore || page.Cursor != "2" {
		t.Fatalf("page continuation = %#v", page)
	}
}

func TestV103SearchCardPreservesSignedCoverExpiry(t *testing.T) {
	body := []byte(`{"code":0,"search_tabs":[{"tab_type":11,"has_more":false,"data":[{"video_data":[{"video_detail":{"video_detail_list":[{"series_id":"7100000000000102","series_title":"Card title","series_intro":"Card synopsis","series_cover":"https://media.invalid/card.jpg?x-expires=1796421200","episode_cnt":3}]}}]}]}]}`)
	page, err := v103Protocol().ParseSearchResponse(http.StatusOK, body)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || page.Items[0].ID != "7100000000000102" ||
		page.Items[0].CoverExpiresAt.Unix() != 1796421200 {
		t.Fatalf("search card cover expiry was not preserved: %#v", page.Items)
	}
}

func TestV103ParsesSeriesDetailAndUnknownPlayability(t *testing.T) {
	protocol := v103Protocol()
	detail, err := protocol.ParseSeriesDetailResponse(http.StatusOK, v103Fixture(t, "v103-series-detail-shape.json"))
	if err != nil {
		t.Fatal(err)
	}
	if detail.ID != "7100000000000101" || detail.Title != "Lantern Court" || detail.EpisodeCount != 2 ||
		detail.CoverURL != "https://media.invalid/lantern-cover.jpg?x-expires=1796421050" ||
		detail.CoverExpiresAt.Unix() != 1796421050 ||
		detail.Status != 1 || detail.PayType != 0 || detail.ContentType != 1 || len(detail.Episodes) != 2 {
		t.Fatalf("unexpected detail: %#v", detail)
	}
	if !detail.IsMultiSeason || detail.SeasonIndex != 2 ||
		detail.RelatedAlbumID != "7300000000000101" ||
		detail.RelatedNovelBookID != "7400000000000101" {
		t.Fatalf("series relationship metadata = multi=%t season=%d album=%q novel=%q",
			detail.IsMultiSeason, detail.SeasonIndex, detail.RelatedAlbumID, detail.RelatedNovelBookID)
	}
	if detail.Novel == nil || detail.Novel.BookID != "7500000000000101" ||
		detail.Novel.Title != "The Lantern Novel" || detail.Novel.ShortTitle != "Lantern" ||
		detail.Novel.Status != 3 || detail.Novel.Reads != 123456 ||
		detail.Novel.ShowAtEpisode != 4 || detail.Novel.CoverURL != "https://media.invalid/novel-cover.jpg?x-expires=1796420000" ||
		detail.Novel.CoverExpiresAt.Unix() != 1796420000 ||
		len(detail.Novel.Tags) != 3 || detail.Novel.Tags[0] != "古风" || detail.Novel.Tags[2] != "复仇" {
		t.Fatalf("unexpected related novel: %#v", detail.Novel)
	}
	if detail.RightText != "更新至12集" || len(detail.Subtitles) != 2 ||
		detail.Subtitles[0] != "全网独播" || detail.Subtitles[1] != "高燃短剧" ||
		len(detail.SecondaryInfos) != 3 || detail.SecondaryInfos[0].Kind != 0 ||
		detail.SecondaryInfos[0].Text != "三季全" ||
		detail.SecondaryInfos[2].Kind != 9001 ||
		detail.SecondaryInfos[2].Schema != "douyin://unknown/schema" ||
		detail.Platform != 2 || detail.AgeGate != 12 || detail.Heat != 1234567 ||
		detail.PlayCount != 987654321 || detail.FollowCount != 43210 || detail.DiggCount != 7654 {
		t.Fatalf("unexpected series secondary metadata: %#v", detail)
	}
	first, second := detail.Episodes[0], detail.Episodes[1]
	if first.Number != 1 || first.ID != "7200000000000101" || !first.Playable || !first.PlayabilityKnown ||
		!first.Vertical || !first.IsNew || first.DurationSeconds != 640 ||
		first.CoverURL != "https://media.invalid/episode-one.jpg?x-expires=1796421000" ||
		first.CoverExpiresAt.Unix() != 1796421000 || first.CommentCount != 12 || first.DiggCount != 34 {
		t.Fatalf("unexpected first episode: %#v", first)
	}
	if second.Number != 2 || second.ID != "7200000000000102" || second.Playable || !second.PlayabilityKnown ||
		second.CoverURL != "https://media.invalid/episode-two.jpg" ||
		second.CommentCount != 5 || second.DiggCount != 6 {
		t.Fatalf("unexpected second episode: %#v", second)
	}
	unknown := []byte("{\"code\":0,\"data\":{\"video_data\":{\"series_id_str\":\"7100000000000101\",\"series_title\":\"Unknown playability\",\"video_list\":[{\"vid\":\"7200000000000101\",\"vid_index\":1}]}}}")
	unknownDetail, err := protocol.ParseSeriesDetailResponse(http.StatusOK, unknown)
	if err != nil {
		t.Fatal(err)
	}
	if len(unknownDetail.Episodes) != 1 || unknownDetail.Episodes[0].PlayabilityKnown || unknownDetail.Episodes[0].Playable {
		t.Fatalf("missing disable_play must remain unknown: %#v", unknownDetail.Episodes)
	}
}

func TestV103NormalizesEmptyAndDuplicatedEpisodeTitles(t *testing.T) {
	const seriesID = "7100000000000101"
	tests := []struct {
		name       string
		intro      string
		titles     []string
		wantTitles []string
	}{
		{name: "series synopsis copied into every episode", intro: "The series synopsis", titles: []string{" The series synopsis ", "The series synopsis"}, wantTitles: []string{"第1集", "第2集"}},
		{name: "same non-empty title copied into every episode", intro: "Different synopsis", titles: []string{"Repeated title", "Repeated title"}, wantTitles: []string{"第1集", "第2集"}},
		{name: "single empty episode title", intro: "Synopsis", titles: []string{""}, wantTitles: []string{"第1集"}},
		{name: "only empty title is replaced", intro: "Synopsis", titles: []string{"", "Named episode"}, wantTitles: []string{"第1集", "Named episode"}},
		{name: "distinct episode titles are preserved", intro: "Synopsis", titles: []string{"Opening", "Aftermath"}, wantTitles: []string{"Opening", "Aftermath"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			videoList := make([]map[string]any, 0, len(tc.titles))
			for index, title := range tc.titles {
				videoList = append(videoList, map[string]any{
					"vid":       "720000000000010" + string(rune('1'+index)),
					"vid_index": index + 1,
					"title":     title,
				})
			}
			body, err := json.Marshal(map[string]any{
				"code": 0,
				"data": map[string]any{
					"video_data": map[string]any{
						"series_id_str": seriesID,
						"series_title":  "Fixture",
						"series_intro":  tc.intro,
						"video_list":    videoList,
					},
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			detail, err := v103Protocol().ParseSeriesDetailResponse(http.StatusOK, body)
			if err != nil {
				t.Fatal(err)
			}
			if len(detail.Episodes) != len(tc.wantTitles) {
				t.Fatalf("episode count = %d, want %d", len(detail.Episodes), len(tc.wantTitles))
			}
			for index, want := range tc.wantTitles {
				if detail.Episodes[index].Title != want {
					t.Errorf("episode %d title = %q, want %q", index+1, detail.Episodes[index].Title, want)
				}
			}
		})
	}
}

func TestV103EpisodeEngagementCountersAcceptIntegerAndStringWireValues(t *testing.T) {
	const seriesID = "7100000000000101"
	const episodeID = "7200000000000101"
	protocol := v103Protocol()
	cases := []struct {
		name         string
		fields       string
		wantComments int64
		wantDiggs    int64
		wantError    bool
	}{
		{name: "numeric counters", fields: `"comment_count":12,"digged_count":34`, wantComments: 12, wantDiggs: 34},
		{name: "decimal string counters", fields: `"comment_count":"56","digged_count":"78"`, wantComments: 56, wantDiggs: 78},
		{name: "missing counters default to zero", fields: `"title":"Episode"`},
		{name: "null counters default to zero", fields: `"comment_count":null,"digged_count":null`},
		{name: "negative comment count rejected", fields: `"comment_count":-1`, wantError: true},
		{name: "negative digg count rejected", fields: `"digged_count":"-1"`, wantError: true},
		{name: "fractional comment count rejected", fields: `"comment_count":1.5`, wantError: true},
		{name: "boolean digg count rejected", fields: `"digged_count":true`, wantError: true},
		{name: "overflowing digg count rejected", fields: `"digged_count":9223372036854775808`, wantError: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := []byte(`{"code":0,"data":{"video_data":{"series_id_str":"` + seriesID + `","series_title":"Fixture","video_list":[{"vid":"` + episodeID + `","vid_index":1,` + tc.fields + `}]}}}`)
			detail, err := protocol.ParseSeriesDetailResponse(http.StatusOK, body)
			if tc.wantError {
				if err == nil {
					t.Fatal("invalid episode engagement counters were accepted")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(detail.Episodes) != 1 || detail.Episodes[0].CommentCount != tc.wantComments ||
				detail.Episodes[0].DiggCount != tc.wantDiggs {
				t.Fatalf("episode counters = %#v, want comments=%d diggs=%d",
					detail.Episodes, tc.wantComments, tc.wantDiggs)
			}
		})
	}
}

func TestValidateCatalogSeriesDetailRejectsNegativeEpisodeEngagementCounters(t *testing.T) {
	const seriesID = "7100000000000101"
	for _, episode := range []CatalogEpisode{
		{ID: "7200000000000101", Number: 1, CommentCount: -1},
		{ID: "7200000000000101", Number: 1, DiggCount: -1},
	} {
		detail := CatalogSeriesDetail{
			CatalogItem: CatalogItem{ID: seriesID, Title: "Fixture"},
			Episodes:    []CatalogEpisode{episode},
		}
		if err := validateCatalogSeriesDetail(seriesID, &detail); err == nil {
			t.Fatalf("negative episode counters were accepted: %#v", episode)
		}
	}
}

func TestV103SeriesSecondaryMetadataBounds(t *testing.T) {
	makeBody := func(video map[string]any) []byte {
		encoded, err := json.Marshal(video)
		if err != nil {
			t.Fatal(err)
		}
		return append(append([]byte(`{"code":0,"data":{"video_data":`), encoded...), []byte(`}}`)...)
	}
	cases := []struct {
		name  string
		video map[string]any
	}{
		{name: "negative play count", video: map[string]any{"series_id_str": "7100000000000101", "series_title": "Fixture", "series_play_cnt": -1}},
		{name: "age gate above limit", video: map[string]any{"series_id_str": "7100000000000101", "series_title": "Fixture", "age_gate_info": map[string]any{"age_gate": 256}}},
		{name: "too many subtitles", video: map[string]any{"series_id_str": "7100000000000101", "series_title": "Fixture", "series_sub_title_list": make([]string, 17)}},
		{name: "right text with control character", video: map[string]any{"series_id_str": "7100000000000101", "series_title": "Fixture", "episode_right_text": "bad\ntext"}},
		{name: "too many rows", video: map[string]any{"series_id_str": "7100000000000101", "series_title": "Fixture", "secondary_infos": make([]any, 65)}},
		{name: "invalid row kind", video: map[string]any{"series_id_str": "7100000000000101", "series_title": "Fixture", "secondary_infos": []any{map[string]any{"data_type": -1, "content": "row"}}}},
		{name: "row kind above limit", video: map[string]any{"series_id_str": "7100000000000101", "series_title": "Fixture", "secondary_infos": []any{map[string]any{"data_type": 10001, "content": "row"}}}},
		{name: "row content above limit", video: map[string]any{"series_id_str": "7100000000000101", "series_title": "Fixture", "secondary_infos": []any{map[string]any{"data_type": 1, "content": strings.Repeat("x", 513)}}}},
		{name: "row schema above limit", video: map[string]any{"series_id_str": "7100000000000101", "series_title": "Fixture", "secondary_infos": []any{map[string]any{"data_type": 1, "content": "row", "schema": strings.Repeat("x", 2049)}}}},
		{name: "row schema with control character", video: map[string]any{"series_id_str": "7100000000000101", "series_title": "Fixture", "secondary_infos": []any{map[string]any{"data_type": 1, "content": "row", "schema": "app://open\nmalicious"}}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := v103Protocol().ParseSeriesDetailResponse(http.StatusOK, makeBody(tc.video)); err == nil {
				t.Fatal("invalid series secondary metadata was accepted")
			}
		})
	}
}

func TestV103RelatedNovelMissingAndZeroBookIDsAreEmpty(t *testing.T) {
	for _, raw := range []string{`null`, `{}`, `{"book_info":{"book_id":"0"}}`} {
		detail, err := v103Protocol().ParseSeriesDetailResponse(http.StatusOK,
			[]byte(`{"code":0,"data":{"video_data":{"series_id_str":"7100000000000101","series_title":"Fixture"},"video_relate_book":`+raw+`}}`))
		if err != nil {
			t.Fatalf("raw=%s err=%v", raw, err)
		}
		if detail.Novel != nil {
			t.Fatalf("raw=%s produced unexpected novel: %#v", raw, detail.Novel)
		}
	}

	body := []byte(`{"code":0,"data":{"video_data":{"series_id_str":"7100000000000101","series_title":"Fixture"},"video_relate_book":{"book_info":{"book_id":"7500000000000101","book_name":"Untyped status"}}}}`)
	detail, err := v103Protocol().ParseSeriesDetailResponse(http.StatusOK, body)
	if err != nil {
		t.Fatal(err)
	}
	if detail.Novel == nil || detail.Novel.Status != -1 {
		t.Fatalf("missing creation status should remain unknown (-1): %#v", detail.Novel)
	}
}

func TestV103RelatedNovelRejectsInvalidMetadata(t *testing.T) {
	base := `{"code":0,"data":{"video_data":{"series_id_str":"7100000000000101","series_title":"Fixture"},"video_relate_book":{"book_info":{"book_id":"7500000000000101"}}}}`
	cases := []struct {
		name  string
		patch string
	}{
		{name: "invalid book ID", patch: `"book_id":"bad"`},
		{name: "negative reads", patch: `"read_count":-1`},
		{name: "invalid creation status", patch: `"creation_status":"ongoing"`},
		{name: "unsafe cover URL", patch: `"thumb_url":"javascript:alert(1)"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := strings.Replace(base, `"book_id":"7500000000000101"`,
				`"book_id":"7500000000000101",`+tc.patch, 1)
			if _, err := v103Protocol().ParseSeriesDetailResponse(http.StatusOK, []byte(body)); err == nil {
				t.Fatal("invalid related novel metadata was accepted")
			}
		})
	}
	badShowAt := strings.Replace(base, `"video_relate_book":{`,
		`"video_relate_book":{"ShowInEpisodeIndex":[-1],`, 1)
	if _, err := v103Protocol().ParseSeriesDetailResponse(http.StatusOK, []byte(badShowAt)); err == nil {
		t.Fatal("negative related novel display episode was accepted")
	}
}

func TestV103SeriesDetailRelationshipZeroSentinelsAreEmpty(t *testing.T) {
	body := []byte(`{"code":0,"data":{"video_data":{"series_id_str":"7100000000000101","series_title":"Single season","related_album_id":0,"related_novel_book_id":"0"}}}`)
	detail, err := v103Protocol().ParseSeriesDetailResponse(http.StatusOK, body)
	if err != nil {
		t.Fatal(err)
	}
	if detail.RelatedAlbumID != "" || detail.RelatedNovelBookID != "" {
		t.Fatalf("zero relationship sentinels were not normalized: album=%q novel=%q",
			detail.RelatedAlbumID, detail.RelatedNovelBookID)
	}
}

func TestV103SeriesDetailRejectsInvalidRelationshipMetadata(t *testing.T) {
	protocol := v103Protocol()
	base := `{"code":0,"data":{"video_data":{"series_id_str":"7100000000000101","series_title":"Fixture"}}}`
	cases := []struct {
		name string
		body string
	}{
		{name: "invalid album ID", body: strings.Replace(base, `"series_title":"Fixture"`, `"series_title":"Fixture","related_album_id":"not-an-id"`, 1)},
		{name: "invalid novel book ID", body: strings.Replace(base, `"series_title":"Fixture"`, `"series_title":"Fixture","related_novel_book_id":"not-an-id"`, 1)},
		{name: "season index above limit", body: strings.Replace(base, `"series_title":"Fixture"`, `"series_title":"Fixture","season_index":1001`, 1)},
		{name: "negative season index", body: strings.Replace(base, `"series_title":"Fixture"`, `"series_title":"Fixture","season_index":-1`, 1)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := protocol.ParseSeriesDetailResponse(http.StatusOK, []byte(tc.body)); err == nil {
				t.Fatal("invalid relationship metadata was accepted")
			}
		})
	}
}

func TestV103RejectsServiceErrorsAndMalformedResponses(t *testing.T) {
	protocol := v103Protocol()
	if _, err := protocol.ParseSearchResponse(http.StatusOK, []byte("{\"code\":10001,\"search_tabs\":[]}")); err == nil {
		t.Fatal("non-zero search service code accepted")
	}
	if _, err := protocol.ParseSeriesDetailResponse(http.StatusOK, []byte("{\"code\":0,\"data\":{\"video_data\":{\"series_id\":\"7100000000000101\"}}}")); err == nil {
		t.Fatal("series detail without title accepted")
	}
	if _, err := protocol.ParseSeriesDetailResponse(http.StatusServiceUnavailable, []byte("{}")); err == nil {
		t.Fatal("non-2xx series response accepted")
	}
	if _, err := protocol.ParseSearchResponse(http.StatusOK, []byte("not-json")); err == nil {
		t.Fatal("malformed JSON accepted")
	}
}

func TestV103RejectsInvalidOriginPadModeAndMissingRegisteredIdentity(t *testing.T) {
	profile := v103TestProfile(t)
	protocol := V103CatalogProtocol{APIOrigin: "https://user:pass@example.invalid/path"}
	if _, err := protocol.BuildSearchRequest(profile, CatalogSearchOptions{Query: "test", PageSize: 20}, time.Now()); err == nil {
		t.Fatal("origin with userinfo/path accepted")
	}
	protocol = V103CatalogProtocol{DeviceType: "television"}
	if _, err := protocol.BuildSeriesDetailRequest(profile, "7100000000000101", time.Now()); err == nil {
		t.Fatal("unknown device type accepted")
	}
	pending := profile
	pending.DeviceID, pending.InstallID = "", ""
	if _, err := v103Protocol().BuildSearchRequest(pending, CatalogSearchOptions{Query: "test"}, time.Now()); err == nil {
		t.Fatal("unregistered profile accepted")
	}
}

func TestGetSeriesDetailUsesCoreLifecycleAndBoundedSignedTransport(t *testing.T) {
	detailFixture := v103Fixture(t, "v103-series-detail-shape.json")
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/register":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte("{\"device_id_str\":\"device-fixture-01\",\"install_id_str\":\"install-fixture-01\"}"))
		case "/activate":
			if r.URL.Query().Get("device_id") != "device-fixture-01" {
				t.Errorf("unexpected activation request: %s", r.URL)
			}
			w.WriteHeader(http.StatusNoContent)
		case v103SeriesPath:
			if r.Method != http.MethodPost || r.Header.Get("X-Fixture-Signature") != "verified" || r.URL.Query().Get("fixture_sig") == "" {
				t.Errorf("request was not a signed detail POST: method=%s url=%s headers=%v", r.Method, r.URL, r.Header)
			}
			_, _ = w.Write(detailFixture)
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
	signer := &fixtureSigner{}
	store := &memoryProfileStore{}
	client, err := NewClient(Options{
		RoundTripper: server.Client().Transport, ProfileStore: store, Device: testDevice(),
		DeviceProtocol: deviceProtocol, SeriesProtocol: protocol, Signer: signer,
		RequestBudget: 3, MaxConcurrentRequests: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	detail, err := client.GetSeriesDetail(context.Background(), "7100000000000101")
	if err != nil {
		t.Fatal(err)
	}
	if detail.Title != "Lantern Court" || len(detail.Episodes) != 2 {
		t.Fatalf("unexpected detail: %#v", detail)
	}
	if got := strings.Join(requests, ","); got != "POST /register,GET /activate,POST "+v103SeriesPath {
		t.Fatalf("request sequence = %s", got)
	}
	if deviceProtocol.registrations.Load() != 1 || deviceProtocol.activations.Load() != 1 || signer.calls.Load() != 1 {
		t.Fatalf("unexpected calls register=%d activate=%d sign=%d", deviceProtocol.registrations.Load(), deviceProtocol.activations.Load(), signer.calls.Load())
	}
}

func TestV103SearchRequestUsesPersistedGuestCookie(t *testing.T) {
	profile := v103TestProfile(t)
	profile.TTReq = "guest-ticket"
	profile.StoreRegion = "cn"
	profile.StoreRegionSrc = "cn"
	request, err := v103Protocol().BuildSearchRequest(profile, CatalogSearchOptions{Query: "sample"}, time.Date(2026, 12, 3, 10, 11, 12, 345000000, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	want := "passport_csrf_token=; passport_csrf_token_default=; store-region=cn; store-region-src=cn; install_id=" +
		profile.InstallID + "; ttreq=guest-ticket"
	if got := request.Header.Get("Cookie"); got != want {
		t.Fatalf("guest cookie = %q, want %q", got, want)
	}

	profile.TTReq = ""
	request, err = v103Protocol().BuildSearchRequest(profile, CatalogSearchOptions{Query: "sample"}, time.Date(2026, 12, 3, 10, 11, 12, 345000000, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if request.Header.Get("Cookie") != "" {
		t.Fatalf("request without ttreq unexpectedly included guest cookies: %q", request.Header.Get("Cookie"))
	}
}

func TestV103SeriesDetailRejectsOversizedPrimaryCollections(t *testing.T) {
	makeBody := func(video any) []byte {
		encoded, err := json.Marshal(video)
		if err != nil {
			t.Fatal(err)
		}
		return append(append([]byte(`{"code":0,"data":{"video_data":`), encoded...), []byte(`}}`)...)
	}

	tooManyVideoRows := make([]any, maxCatalogAuxiliaryItems+1)
	for i := range tooManyVideoRows {
		tooManyVideoRows[i] = map[string]any{"series_id_str": "7100000000000101"}
	}
	if _, err := v103Protocol().ParseSeriesDetailResponse(http.StatusOK, makeBody(tooManyVideoRows)); err == nil {
		t.Fatal("oversized series video_data array was accepted")
	}

	tooManyEpisodes := make([]any, maxCatalogSeriesEpisodes+1)
	for i := range tooManyEpisodes {
		tooManyEpisodes[i] = map[string]any{"vid": "episode"}
	}
	if _, err := v103Protocol().ParseSeriesDetailResponse(http.StatusOK, makeBody(map[string]any{
		"series_id_str": "7100000000000101", "series_title": "Fixture", "video_list": tooManyEpisodes,
	})); err == nil {
		t.Fatal("oversized series video_list array was accepted")
	}
}

func TestV103SearchRejectsOversizedVideoDataArray(t *testing.T) {
	videos := make([]any, maxCatalogSearchRows+1)
	for i := range videos {
		videos[i] = map[string]any{"series_id_str": "7100000000000101", "title": "Fixture"}
	}
	body, err := json.Marshal(map[string]any{
		"code": 0,
		"search_tabs": []any{map[string]any{
			"tab_type": 11,
			"data":     []any{map[string]any{"video_data": videos}},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := v103Protocol().ParseSearchResponse(http.StatusOK, body); err == nil {
		t.Fatal("oversized search video_data array was accepted")
	}
}

func TestV103SearchRejectsOversizedCollectionsBeforeTypedDecode(t *testing.T) {
	makeBody := func(value any) []byte {
		encoded, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		return encoded
	}
	tooMany := maxCatalogAuxiliaryItems + 1

	t.Run("search tabs", func(t *testing.T) {
		tabs := make([]any, tooMany)
		for i := range tabs {
			tabs[i] = map[string]any{"tab_type": 1}
		}
		if _, err := v103Protocol().ParseSearchResponse(http.StatusOK, makeBody(map[string]any{"code": 0, "search_tabs": tabs})); err == nil {
			t.Fatal("oversized search_tabs accepted")
		}
	})
	t.Run("search rows", func(t *testing.T) {
		rows := make([]any, maxCatalogSearchRows+1)
		for i := range rows {
			rows[i] = map[string]any{"video_data": []any{}}
		}
		body := makeBody(map[string]any{"code": 0, "search_tabs": []any{map[string]any{"tab_type": 11, "data": rows}}})
		if _, err := v103Protocol().ParseSearchResponse(http.StatusOK, body); err == nil {
			t.Fatal("oversized search data rows accepted")
		}
	})
	t.Run("nested cards", func(t *testing.T) {
		cards := make([]any, maxCatalogSearchRows+1)
		for i := range cards {
			cards[i] = map[string]any{"series_id": "7100000000000101", "series_title": "Fixture"}
		}
		body := makeBody(map[string]any{"code": 0, "search_tabs": []any{map[string]any{
			"tab_type": 11,
			"data":     []any{map[string]any{"video_data": []any{map[string]any{"video_detail": map[string]any{"video_detail_list": cards}}}}},
		}}})
		if _, err := v103Protocol().ParseSearchResponse(http.StatusOK, body); err == nil {
			t.Fatal("oversized nested search cards accepted")
		}
	})
}

func TestV103SearchAcceptsCollectionsAtConfiguredLimit(t *testing.T) {
	rows := make([]any, maxCatalogSearchRows)
	for i := range rows {
		rows[i] = map[string]any{"video_data": []any{}}
	}
	tabs := make([]any, maxCatalogAuxiliaryItems)
	for i := range tabs {
		tabs[i] = map[string]any{"tab_type": 1}
	}
	for name, body := range map[string]any{
		"tabs": map[string]any{"code": 0, "search_tabs": tabs},
		"rows": map[string]any{"code": 0, "search_tabs": []any{map[string]any{"tab_type": 11, "data": rows}}},
	} {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := v103Protocol().ParseSearchResponse(http.StatusOK, encoded); err != nil {
			t.Errorf("%s exactly at limit rejected: %v", name, err)
		}
	}
}

func TestV103SeriesMetadataArraysArePreflightedBeforeTypedDecode(t *testing.T) {
	makeBody := func(field, value string) []byte {
		return []byte(`{"code":0,"data":{"video_data":{"series_id_str":"7100000000000101","series_title":"Fixture","` + field + `":` + value + `}}}`)
	}
	overSubtitles := "[" + strings.TrimSuffix(strings.Repeat("1,", 17), ",") + "]"
	if _, err := v103Protocol().ParseSeriesDetailResponse(http.StatusOK, makeBody("series_sub_title_list", overSubtitles)); err == nil || strings.Contains(err.Error(), "cannot unmarshal") {
		t.Fatalf("oversized subtitles were not rejected by preflight: %v", err)
	}

	overSecondary := "[" + strings.TrimSuffix(strings.Repeat("1,", 65), ",") + "]"
	if _, err := v103Protocol().ParseSeriesDetailResponse(http.StatusOK, makeBody("secondary_infos", overSecondary)); err == nil || strings.Contains(err.Error(), "cannot unmarshal") {
		t.Fatalf("oversized secondary infos were not rejected by preflight: %v", err)
	}

	overShowAt := "[" + strings.TrimSuffix(strings.Repeat("\"bad\",", 65), ",") + "]"
	novel := `{"ShowInEpisodeIndex":` + overShowAt + `,"book_info":{"book_id":"7100000000000102","book_name":"Novel"}}`
	if _, err := parseV103RelatedNovel(json.RawMessage(novel)); err == nil || strings.Contains(err.Error(), "cannot unmarshal") {
		t.Fatalf("oversized related-novel episode indices were not rejected by preflight: %v", err)
	}

	subtitles := make([]string, 16)
	secondary := make([]any, 64)
	for i := range secondary {
		secondary[i] = map[string]any{"content": "row", "data_type": 1}
	}
	encodedSubtitles, err := json.Marshal(subtitles)
	if err != nil {
		t.Fatal(err)
	}
	body := makeBody("series_sub_title_list", string(encodedSubtitles))
	var decoded map[string]any
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatal(err)
	}
	data := decoded["data"].(map[string]any)
	video := data["video_data"].(map[string]any)
	video["secondary_infos"] = secondary
	body, err = json.Marshal(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := v103Protocol().ParseSeriesDetailResponse(http.StatusOK, body); err != nil {
		t.Fatalf("metadata arrays at configured limits rejected: %v", err)
	}

	showAt := make([]int, 64)
	encodedShowAt, err := json.Marshal(showAt)
	if err != nil {
		t.Fatal(err)
	}
	novel = `{"ShowInEpisodeIndex":` + string(encodedShowAt) + `,"book_info":{"book_id":"7100000000000102","book_name":"Novel"}}`
	if _, err := parseV103RelatedNovel(json.RawMessage(novel)); err != nil {
		t.Fatalf("related-novel episode indices at configured limit rejected: %v", err)
	}
}
