package mobile

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	core "github.com/xiaobei206/beixiaoguo-core"
)

func TestMobileListDanmakuReturnsPagesAndUpdatedProfile(t *testing.T) {
	const seriesID = "7100000000000901"
	const episodeID = "7200000000000901"
	requestCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/register":
			_, _ = w.Write([]byte(`{"device_id_str":"7100000000000011","install_id_str":"7200000000000022"}`))
		case "/activate":
			w.WriteHeader(http.StatusNoContent)
		case "/novel/player/video_detail/v1/":
			_, _ = w.Write([]byte(`{"code":0,"data":{"video_data":{"series_id":"7100000000000901","series_title":"Mobile Danmaku","episode_cnt":1,"video_list":[{"vid":"7200000000000901","vid_index":1,"duration":120,"disable_play":false}]}}}`))
		case "/novel/commentapi/comment/list/" + episodeID + "/v1/":
			requestCount++
			var body struct {
				GroupID string `json:"group_id"`
				Cursor  string `json:"cursor"`
				Param   struct {
					BookID     string `json:"book_id"`
					StartMS    int64  `json:"start_offset_time"`
					DurationMS int64  `json:"playlet_item_duration"`
				} `json:"business_param"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode Danmaku request body: %v", err)
			}
			if body.GroupID != episodeID || body.Param.BookID != seriesID || body.Param.DurationMS != 121000 {
				t.Errorf("Danmaku request body = %#v", body)
			}
			switch requestCount {
			case 1:
				if body.Param.StartMS != 0 || body.Cursor != "" {
					t.Errorf("first Danmaku request = %#v", body)
				}
				_, _ = w.Write([]byte(`{"code":0,"data":{"data_list":[{"comment":{"comment_id":"9100000000000001","common":{"content":{"text":" hello "},"create_timestamp":1787839345},"expand":{"offset_time":500},"stat":{"digg_count":3,"add_one_count":1}}}],"common_list_info":{"cursor":"{\"start_offset_time\":0,\"end_offset_time\":30000,\"danmaku_count\":3}","has_more":true},"extra":{"next_query_danmaku_list_time":30000}}}`))
			case 2:
				if body.Param.StartMS != 30000 || body.Cursor == "" {
					t.Errorf("continuation Danmaku request = %#v", body)
				}
				_, _ = w.Write([]byte(`{"code":0,"data":{"data_list":[],"common_list_info":{"cursor":"{\"start_offset_time\":30000,\"end_offset_time\":121000,\"danmaku_count\":3}","has_more":true},"extra":{"next_query_danmaku_list_time":121000}}}`))
			default:
				t.Errorf("unexpected extra Danmaku request #%d", requestCount)
				http.Error(w, "unexpected", http.StatusInternalServerError)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client := newTestMobileClient(t, server, &memoryProfileStore{})
	defer client.Close()

	firstJSON, err := client.ListDanmaku(seriesID, episodeID, "", 0, 90)
	if err != nil {
		t.Fatal(err)
	}
	var first struct {
		Data    core.DanmakuPage `json:"data"`
		Profile string           `json:"profile_json"`
	}
	if err := json.Unmarshal([]byte(firstJSON), &first); err != nil {
		t.Fatal(err)
	}
	if len(first.Data.Items) != 1 || first.Data.Items[0].Text != "hello" ||
		first.Data.Items[0].OffsetMS != 500 || first.Data.StartMS != 0 ||
		first.Data.EndMS != 30000 || first.Data.Total != 3 ||
		!first.Data.HasMore || first.Data.Cursor == "" || first.Profile == "" {
		t.Fatalf("first mobile Danmaku envelope = %#v", first)
	}

	secondJSON, err := client.ListDanmaku(seriesID, episodeID, first.Data.Cursor, 0, 90)
	if err != nil {
		t.Fatal(err)
	}
	var second struct {
		Data    core.DanmakuPage `json:"data"`
		Profile string           `json:"profile_json"`
	}
	if err := json.Unmarshal([]byte(secondJSON), &second); err != nil {
		t.Fatal(err)
	}
	if len(second.Data.Items) != 0 || second.Data.StartMS != 30000 ||
		second.Data.EndMS != 121000 || second.Data.HasMore || second.Data.Cursor != "" ||
		second.Profile == "" || requestCount != 2 {
		t.Fatalf("last mobile Danmaku envelope = %#v, request count %d", second, requestCount)
	}
	if _, err := client.ListDanmaku(seriesID, "not-an-episode", "", 0, 90); err == nil {
		t.Fatal("invalid episode ID accepted by mobile façade")
	}
}
