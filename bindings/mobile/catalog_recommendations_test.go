package mobile

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	core "github.com/xiaobei206/beixiaoguo-core"
)

func TestMobileSeriesRecommendationsReturnsDataAndProfile(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/register":
			_, _ = w.Write([]byte(`{"device_id_str":"7100000000000011","install_id_str":"7200000000000022"}`))
		case "/activate":
			w.WriteHeader(http.StatusNoContent)
		case "/reading/bookapi/plan/v1/":
			if r.Method != http.MethodGet || r.URL.Query().Get("book_id") != "7100000000000701" ||
				r.URL.Query().Get("from") != "select_panel_recommend" || r.URL.Query().Get("scene") != "10" ||
				r.URL.Query().Get("session_uuid") == "" {
				t.Errorf("unexpected mobile recommendations request: %s", r.URL)
			}
			_, _ = w.Write([]byte(`{"code":0,"data":[{"show_type":160,"cell_name":"Related","video_data":[
				{"series_id_str":"7100000000000702","series_title":"Mobile Recommendation"}
			]}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client := newTestMobileClient(t, server, &memoryProfileStore{})
	defer client.Close()
	resultJSON, err := client.SeriesRecommendations("7100000000000701")
	if err != nil {
		t.Fatal(err)
	}
	var envelope struct {
		Data    core.CatalogSeriesRecommendations `json:"data"`
		Profile string                            `json:"profile_json"`
	}
	if err := json.Unmarshal([]byte(resultJSON), &envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.Data.CellTitle != "Related" || len(envelope.Data.Items) != 1 ||
		envelope.Data.Items[0].ID != "7100000000000702" || envelope.Data.Items[0].Title != "Mobile Recommendation" || envelope.Profile == "" {
		t.Fatalf("mobile recommendations envelope = %#v", envelope)
	}
}
