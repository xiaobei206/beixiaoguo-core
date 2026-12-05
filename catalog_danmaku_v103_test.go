package core

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestV103DanmakuRequestUsesV5ProfileAndSignatureFamily(t *testing.T) {
	profile := v103TestProfile(t)
	protocol := v103Protocol()
	now := time.Date(2026, 12, 5, 10, 11, 12, 345000000, time.UTC)
	request, err := protocol.buildDanmakuRequest(profile, "7100000000000101", "7200000000000201", 30000, 91000, 90, `{"end_offset_time":30000}`, now)
	if err != nil {
		t.Fatal(err)
	}
	if request.Method != http.MethodPost || request.URL.Path != "/novel/commentapi/comment/list/7200000000000201/v1/" {
		t.Fatalf("request target = %s %s", request.Method, request.URL)
	}
	if request.Header.Get("Content-Type") != "application/json; charset=utf-8" ||
		request.Header.Get("Accept") != "application/json" || request.Header.Get("x-ss-stub") == "" {
		t.Fatalf("missing V5 Danmaku headers: %#v", request.Header)
	}
	query := request.URL.Query()
	if query.Get("ts") != "" || query.Get("_rticket") == "" ||
		query.Get("rom_version") == "" || query.Get("version_name") != v103PlaybackVersionName ||
		query.Get("device_id") != profile.DeviceID || query.Get("iid") != profile.InstallID {
		t.Fatalf("V5 query profile incomplete: %v", query)
	}
	body, err := readRequestBodyForV103Test(request)
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		AID         int    `json:"aid"`
		Count       int    `json:"count"`
		Cursor      string `json:"cursor"`
		GroupID     string `json:"group_id"`
		CommentType int    `json:"comment_type"`
		Param       struct {
			BookID   string `json:"book_id"`
			Start    int64  `json:"start_offset_time"`
			Duration int64  `json:"playlet_item_duration"`
			Guide    []int  `json:"need_danmaku_guide_type"`
		} `json:"business_param"`
	}
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.AID != 8662 || decoded.Count != 90 || decoded.GroupID != "7200000000000201" ||
		decoded.CommentType != 20 || decoded.Cursor != `{"end_offset_time":30000}` ||
		decoded.Param.BookID != "7100000000000101" || decoded.Param.Start != 30000 ||
		decoded.Param.Duration != 91000 || len(decoded.Param.Guide) != 4 ||
		decoded.Param.Guide[0] != 1 || decoded.Param.Guide[1] != 3 ||
		decoded.Param.Guide[2] != 4 || decoded.Param.Guide[3] != 2 {
		t.Fatalf("Danmaku request body did not match the protocol: %s", body)
	}
	signed, err := NewV103Signer().Sign(context.Background(), SigningInput{
		Method: request.Method, URL: request.URL.String(), Body: body, Profile: profile,
	})
	if err != nil {
		t.Fatalf("V5 Danmaku signer rejected request: %v", err)
	}
	for _, header := range []string{"x-gorgon", "x-helios", "x-medusa", "x-khronos", "x-ladon", "x-argus"} {
		if signed.Headers.Get(header) == "" {
			t.Errorf("missing signature header %s", header)
		}
	}
}

func TestV103ParseDanmakuSortsRowsAndExtractsWindow(t *testing.T) {
	raw := []byte(`{"code":0,"data":{"data_list":[
		{"comment":{"comment_id":"9100000000000002","common":{"content":{"text":" second "},"create_timestamp":1787839345},"expand":{"offset_time":12500},"stat":{"digg_count":15,"add_one_count":7}}},
		{"comment":{"comment_id":"9100000000000001","common":{"content":{"text":" first "},"create_timestamp":"1787839345"},"expand":{"offset_time":"329"},"stat":{"digg_count":"3","add_one_count":1}}},
		{"comment":{"common":{"content":{"text":"missing offset"}}}},
		{"data_type":9}
	],"common_list_info":{"cursor":"{\"start_offset_time\":0,\"end_offset_time\":30000,\"danmaku_count\":8093}","has_more":true},
	"extra":{"next_query_danmaku_list_time":30000}}}`)
	window, err := (V103CatalogProtocol{}).parseDanmakuResponse(http.StatusOK, raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(window.Items) != 2 || window.Items[0].ID != "9100000000000001" ||
		window.Items[0].Text != "first" || window.Items[0].OffsetMS != 329 ||
		window.Items[0].Likes != 3 || window.Items[0].PlusOnes != 1 ||
		!window.Items[0].CreatedAt.Equal(time.Unix(1787839345, 0).UTC()) ||
		window.Items[1].OffsetMS != 12500 || window.Items[1].Text != "second" {
		t.Fatalf("parsed Danmaku rows = %#v", window.Items)
	}
	if window.StartMS != 0 || window.EndMS != 30000 || window.Total != 8093 ||
		!window.HasMore || window.NextStartMS != 30000 {
		t.Fatalf("parsed window metadata = %#v", window)
	}
}

func TestV103ParseDanmakuRejectsBadCodeAndOversizedRows(t *testing.T) {
	if _, err := (V103CatalogProtocol{}).parseDanmakuResponse(http.StatusOK, []byte(`{"code":103001,"data":{}}`)); err == nil {
		t.Fatal("service error code accepted")
	}
	var b strings.Builder
	b.WriteString(`{"code":0,"data":{"data_list":[`)
	for i := 0; i < maxDanmakuResponseItems+1; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString("{}")
	}
	b.WriteString(`]}}`)
	if _, err := (V103CatalogProtocol{}).parseDanmakuResponse(http.StatusOK, []byte(b.String())); err == nil {
		t.Fatal("oversized Danmaku list accepted")
	}
}

func TestDanmakuCursorIsBoundToSeriesAndEpisode(t *testing.T) {
	cursor, err := encodeDanmakuCursor(danmakuCursor{
		Version: 1, SeriesID: "7100000000000101", EpisodeID: "7200000000000201",
		DurationMS: 91000, StartMS: 30000, ServiceCursor: "opaque",
	})
	if err != nil {
		t.Fatal(err)
	}
	client := &Client{seriesProtocol: V103CatalogProtocol{}, signer: NewV103Signer()}
	if _, err := client.ListDanmaku(context.Background(), "7100000000000101", "7200000000000202",
		DanmakuOptions{Cursor: cursor}); ErrorCodeOf(err) != CodeInvalidArgument {
		t.Fatalf("cross-episode cursor error = %v", err)
	}
	if _, err := client.ListDanmaku(context.Background(), "7100000000000999", "7200000000000201",
		DanmakuOptions{Cursor: cursor}); ErrorCodeOf(err) != CodeInvalidArgument {
		t.Fatalf("cross-series cursor error = %v", err)
	}
	if _, err := client.ListDanmaku(context.Background(), "7100000000000101", "7200000000000201",
		DanmakuOptions{StartMS: -1}); ErrorCodeOf(err) != CodeInvalidArgument {
		t.Fatalf("negative start error = %v", err)
	}
	if _, err := client.ListDanmaku(context.Background(), "7100000000000101", "7200000000000201",
		DanmakuOptions{PageSize: maxDanmakuPageSize + 1}); ErrorCodeOf(err) != CodeInvalidArgument {
		t.Fatalf("oversized page-size error = %v", err)
	}
}
