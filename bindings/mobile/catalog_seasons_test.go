package mobile

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	core "github.com/xiaobei206/beixiaoguo-core"
)

func TestMobileSeriesSeasonsReturnsDataAndProfile(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/register":
			_, _ = w.Write([]byte(`{"device_id_str":"7100000000000011","install_id_str":"7200000000000022"}`))
		case "/activate":
			w.WriteHeader(http.StatusNoContent)
		case "/novel/player/video_detail/v1/":
			_, _ = w.Write([]byte(`{"code":0,"data":{"video_data":{
				"series_id_str":"7100000000000801","series_title":"Mobile Series",
				"episode_cnt":8,"series_status":1,"is_multi_season":false,
				"season_index":1,"video_list":[]
			}}}`))
		case "/reading/bookapi/plan/v1/":
			if r.URL.Query().Get("from") != "single_col_same_ip_series" ||
				r.URL.Query().Get("filter_ids") != "7100000000000801" ||
				r.Header.Get("X-Test-Signature") == "" {
				t.Errorf("unexpected series-seasons request: %s", r.URL)
			}
			_, _ = w.Write([]byte(`{"code":0,"data":[{"show_type":547,"video_data":[
				{"series_id":"7100000000000802","title":"Mobile Season","season_index":2,"episode_cnt":14}
			]}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	store := &memoryProfileStore{}
	client := newTestMobileClient(t, server, store)
	defer client.Close()
	resultJSON, err := client.SeriesSeasons("7100000000000801")
	if err != nil {
		t.Fatal(err)
	}
	var envelope struct {
		Data    []core.CatalogAlbumSeason `json:"data"`
		Profile string                    `json:"profile_json"`
	}
	if err := json.Unmarshal([]byte(resultJSON), &envelope); err != nil {
		t.Fatal(err)
	}
	if len(envelope.Data) != 1 || envelope.Data[0].SeriesID != "7100000000000802" ||
		envelope.Data[0].Index != 2 || envelope.Profile == "" {
		t.Fatalf("mobile series-seasons envelope = %#v", envelope)
	}
}
