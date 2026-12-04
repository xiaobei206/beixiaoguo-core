package core

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestV103SeriesSubtitleAndRightTextExactBounds(t *testing.T) {
	protocol := v103Protocol()
	base := map[string]any{
		"series_id_str": "7100000000000101",
		"series_title":  "Fixture",
	}
	parse := func(video map[string]any) error {
		encoded, err := json.Marshal(video)
		if err != nil {
			t.Fatal(err)
		}
		body := append([]byte(`{"code":0,"data":{"video_data":`), encoded...)
		body = append(body, []byte(`}}`)...)
		_, err = protocol.ParseSeriesDetailResponse(http.StatusOK, body)
		return err
	}

	t.Run("subtitle text at byte limit accepted", func(t *testing.T) {
		video := map[string]any{}
		for key, value := range base {
			video[key] = value
		}
		video["series_sub_title_list"] = []string{strings.Repeat("x", 512)}
		if err := parse(video); err != nil {
			t.Fatalf("512-byte subtitle rejected: %v", err)
		}
	})

	t.Run("subtitle text above byte limit rejected", func(t *testing.T) {
		video := map[string]any{}
		for key, value := range base {
			video[key] = value
		}
		video["series_sub_title_list"] = []string{strings.Repeat("x", 513)}
		if err := parse(video); err == nil {
			t.Fatal("513-byte subtitle accepted")
		}
	})

	t.Run("right text at byte limit accepted", func(t *testing.T) {
		video := map[string]any{}
		for key, value := range base {
			video[key] = value
		}
		video["episode_right_text"] = strings.Repeat("x", 512)
		if err := parse(video); err != nil {
			t.Fatalf("512-byte right text rejected: %v", err)
		}
	})

	t.Run("right text above byte limit rejected", func(t *testing.T) {
		video := map[string]any{}
		for key, value := range base {
			video[key] = value
		}
		video["episode_right_text"] = strings.Repeat("x", 513)
		if err := parse(video); err == nil {
			t.Fatal("513-byte right text accepted")
		}
	})
}
