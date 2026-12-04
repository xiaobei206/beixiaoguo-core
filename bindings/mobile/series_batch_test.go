package mobile

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	core "github.com/xiaobei206/beixiaoguo-core"
)

func TestMobileSeriesBatchReturnsDataAndProfile(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/register":
			_, _ = w.Write([]byte(`{"device_id_str":"7100000000000011","install_id_str":"7200000000000022"}`))
		case "/activate":
			w.WriteHeader(http.StatusNoContent)
		case "/novel/player/multi_video_detail/player/v1":
			var request struct {
				SeriesIDs string `json:"series_id"`
			}
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Errorf("decode request: %v", err)
			}
			if request.SeriesIDs != "7100000000000901" {
				t.Errorf("series IDs = %q", request.SeriesIDs)
			}
			_, _ = w.Write([]byte(`{"code":0,"data":{"7100000000000901":{"video_data":{"series_id":"7100000000000901","series_title":"Mobile Batch"}}}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client := newTestMobileClient(t, server, &memoryProfileStore{})
	defer client.Close()
	resultJSON, err := client.SeriesBatch(`["7100000000000901","7100000000000901"]`)
	if err != nil {
		t.Fatal(err)
	}
	var envelope struct {
		Data    []core.CatalogSeriesDetail `json:"data"`
		Profile string                     `json:"profile_json"`
	}
	if err := json.Unmarshal([]byte(resultJSON), &envelope); err != nil {
		t.Fatal(err)
	}
	if len(envelope.Data) != 1 || envelope.Data[0].ID != "7100000000000901" ||
		envelope.Data[0].Title != "Mobile Batch" || envelope.Profile == "" {
		t.Fatalf("mobile batch envelope = %#v", envelope)
	}
	for _, invalid := range []string{"not-json", "null", "{}", `[1,2]`} {
		if _, err := client.SeriesBatch(invalid); err == nil {
			t.Errorf("accepted invalid series batch JSON %q", invalid)
		}
	}
}
