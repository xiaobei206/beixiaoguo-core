package core

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestHotSearchParserPreflightsNestedCollections(t *testing.T) {
	oversized := func(value string) string {
		return strings.TrimSuffix(strings.Repeat(value+",", maxCatalogHotRows+1), ",")
	}
	cases := []struct {
		name string
		cell string
	}{
		{"video rows", `{"video_data":[` + oversized(`{"series_id":"1","title":7}`) + `]}`},
		{"board cells", `{"cell_data":[` + oversized(`{"video_data":[]}`) + `]}`},
		{"topics", `{"video_topic":[` + oversized(`{"topic_id":"1","title":7}`) + `]}`},
		{"secondary info", `{"video_topic":[{"topic_id":"1","title":"topic","secondary_info_list":[` + oversized(`{"content":7}`) + `]}]}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lynx, err := json.Marshal([]json.RawMessage{json.RawMessage(tc.cell)})
			if err != nil {
				t.Fatal(err)
			}
			body, err := json.Marshal(map[string]any{"code": 0, "data": []any{map[string]any{"lynx_data": string(lynx)}}})
			if err != nil {
			t.Fatal(err)
		}
			_, err = (V103CatalogProtocol{}).ParseHotSearchResponse(200, body)
			if err == nil || !strings.Contains(err.Error(), "exceeds its limit") {
				t.Fatalf("expected preflight limit error, got %v", err)
			}
		})
	}
}

func TestHotSearchParserAcceptsExactCollectionLimits(t *testing.T) {
	rows := make([]map[string]any, maxCatalogHotRows)
	for i := range rows {
		rows[i] = map[string]any{"series_id": i + 1, "title": "title"}
	}
	lynx, err := json.Marshal([]any{map[string]any{"video_data": rows}})
	if err != nil {
			t.Fatal(err)
		}
	body, err := json.Marshal(map[string]any{"code": 0, "data": []any{map[string]any{"lynx_data": string(lynx)}}})
	if err != nil {
			t.Fatal(err)
		}
	got, err := (V103CatalogProtocol{}).ParseHotSearchResponse(200, body)
	if err != nil {
		t.Fatalf("exact-limit rows rejected: %v", err)
	}
	if len(got.Guesses) != maxCatalogHotRows {
		t.Fatalf("got %d guesses, want %d", len(got.Guesses), maxCatalogHotRows)
	}
}
