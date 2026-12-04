package mobile

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	core "github.com/xiaobei206/beixiaoguo-core"
)

func TestMobileSeriesDetailPreservesSecondaryMetadataJSON(t *testing.T) {
	const seriesID = "7100000000000991"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/register":
			_, _ = w.Write([]byte(`{"device_id_str":"7100000000000011","install_id_str":"7200000000000022"}`))
		case "/activate":
			w.WriteHeader(http.StatusNoContent)
		case "/novel/player/video_detail/v1/":
			_, _ = w.Write([]byte(`{"code":0,"data":{"video_data":{"series_id":"7100000000000991","series_title":"Metadata parity","series_cover":"https://media.invalid/series-cover.jpg?x-expires=1796421550","series_sub_title_list":["  First subtitle  ","Second subtitle"],"episode_right_text":"Watch all 110 episodes","secondary_infos":[{"data_type":"17","content":"  Cast: Example  ","schema":"{\"kind\":\"cast\"}"},{"data_type":9876,"content":"Future metadata kind","schema":""}],"video_platform":3,"age_gate_info":{"age_gate":18},"hot_score":"1200","series_play_cnt":2300,"followed_cnt":"45","digg_cnt":67,"video_list":[{"vid":"7200000000000991","vid_index":1,"comment_count":321,"digged_count":654,"episode_cover":"https://media.invalid/episode-cover.jpg?x-expires=1796421500"}]}}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := newTestMobileClient(t, server, &memoryProfileStore{})
	defer client.Close()
	result, err := client.GetSeriesDetail(seriesID)
	if err != nil {
		t.Fatal(err)
	}
	var envelope struct {
		Data        core.CatalogSeriesDetail `json:"data"`
		ProfileJSON string                   `json:"profile_json"`
	}
	if err := json.Unmarshal([]byte(result), &envelope); err != nil {
		t.Fatal(err)
	}
	got := envelope.Data
	if got.ID != seriesID || got.RightText != "Watch all 110 episodes" ||
		got.CoverExpiresAt.Unix() != 1796421550 ||
		len(got.Episodes) != 1 || got.Episodes[0].CommentCount != 321 || got.Episodes[0].DiggCount != 654 ||
		got.Episodes[0].CoverExpiresAt.Unix() != 1796421500 ||
		len(got.Subtitles) != 2 || got.Subtitles[0] != "First subtitle" ||
		len(got.SecondaryInfos) != 2 || got.SecondaryInfos[0].Kind != 17 ||
		got.SecondaryInfos[0].Text != "Cast: Example" ||
		got.SecondaryInfos[0].Schema != `{"kind":"cast"}` ||
		got.SecondaryInfos[1].Kind != 9876 || got.Platform != 3 || got.AgeGate != 18 ||
		got.Heat != 1200 || got.PlayCount != 2300 || got.FollowCount != 45 || got.DiggCount != 67 {
		t.Fatalf("mobile series metadata was not preserved: %+v", got)
	}
	if envelope.ProfileJSON == "" {
		t.Fatal("profile_json missing from mobile response envelope")
	}

	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &fields); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"cover_expires_at", "right_text", "subtitles", "secondary_infos", "platform", "age_gate", "heat", "play_count", "follow_count", "digg_count"} {
		if _, ok := fields[key]; !ok {
			t.Errorf("mobile JSON omitted populated field %q: %s", key, encoded)
		}
	}
	var episodeRows []map[string]json.RawMessage
	if err := json.Unmarshal(fields["episodes"], &episodeRows); err != nil {
		t.Fatal(err)
	}
	if len(episodeRows) != 1 {
		t.Fatalf("mobile JSON episodes = %s", fields["episodes"])
	}
	for _, key := range []string{"comment_count", "digg_count", "cover_expires_at"} {
		if _, ok := episodeRows[0][key]; !ok {
			t.Errorf("mobile episode JSON omitted populated field %q: %s", key, fields["episodes"])
		}
	}
}
