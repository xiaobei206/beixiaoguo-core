package mobile

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	core "github.com/xiaobei206/beixiaoguo-core"
)

func TestMobileCatalogAlbumReturnsDataAndProfile(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/register":
			_, _ = w.Write([]byte(`{"device_id_str":"7100000000000011","install_id_str":"7200000000000022"}`))
		case "/activate":
			w.WriteHeader(http.StatusNoContent)
		case "/novel/player/album_detail/v1/":
			_, _ = w.Write([]byte(`{"code":0,"data":{"album_data":{"album_id":"7100000000000801","album_title":"Mobile Album","series_list":[{"series_id":"7100000000000802","series_title":"Mobile Season","season_index":1}]}}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client := newTestMobileClient(t, server, &memoryProfileStore{})
	defer client.Close()
	resultJSON, err := client.CatalogAlbum("7100000000000801")
	if err != nil {
		t.Fatal(err)
	}
	var envelope struct {
		Data    core.CatalogAlbum `json:"data"`
		Profile string            `json:"profile_json"`
	}
	if err := json.Unmarshal([]byte(resultJSON), &envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.Data.ID != "7100000000000801" || envelope.Data.Title != "Mobile Album" ||
		len(envelope.Data.Seasons) != 1 || envelope.Data.Seasons[0].SeriesID != "7100000000000802" || envelope.Profile == "" {
		t.Fatalf("mobile album envelope = %#v", envelope)
	}
}
