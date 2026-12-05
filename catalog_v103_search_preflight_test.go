package core

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestV103SearchPreflightBoundsAggregateVideoFanout(t *testing.T) {
	makeTab := func() map[string]any {
		rows := make([]any, maxCatalogAuxiliaryItems)
		for i := range rows {
			videos := make([]any, maxCatalogAuxiliaryItems)
			for j := range videos {
				videos[j] = map[string]any{
					"title":        "work",
					"video_detail": map[string]any{"series_title": "work"},
				}
			}
			rows[i] = map[string]any{"video_data": videos}
		}
		return map[string]any{"tab_type": 11, "data": rows}
	}
	tabs := []any{makeTab(), makeTab()}
	body, err := json.Marshal(map[string]any{"code": 0, "search_tabs": tabs})
	if err != nil {
		t.Fatal(err)
	}
	_, err = (V103CatalogProtocol{}).ParseSearchResponse(200, body)
	if err == nil || !strings.Contains(err.Error(), "search aggregate video count exceeds its limit") {
		t.Fatalf("expected aggregate video budget error, got %v", err)
	}
}

func TestV103SearchPreflightChecksAggregateBeforeTypedVideoDecode(t *testing.T) {
	makeTab := func(malformedFirst bool) map[string]any {
		rows := make([]any, maxCatalogAuxiliaryItems)
		for i := range rows {
			videos := make([]any, maxCatalogAuxiliaryItems)
			for j := range videos {
				title := "valid"
				if malformedFirst && i == 0 && j == 0 {
					title = "invalid"
				}
				videos[j] = map[string]any{"title": title, "video_detail": map[string]any{"series_title": 7}}
			}
			rows[i] = map[string]any{"video_data": videos}
		}
		return map[string]any{"tab_type": 11, "data": rows}
	}
	body, err := json.Marshal(map[string]any{"code": 0, "search_tabs": []any{makeTab(true), makeTab(false)}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = (V103CatalogProtocol{}).ParseSearchResponse(200, body)
	if err == nil || !strings.Contains(err.Error(), "aggregate video count exceeds its limit") {
		t.Fatalf("expected preflight aggregate error before typed decode, got %v", err)
	}
}

func TestV103SearchPreflightAcceptsExactAggregateVideoLimit(t *testing.T) {
	rows := make([]any, maxCatalogAuxiliaryItems)
	for i := range rows {
		videos := make([]any, maxCatalogAuxiliaryItems)
		for j := range videos {
			videos[j] = map[string]any{"series_id": "7100000000000101", "video_detail": map[string]any{"series_title": "Fixture"}}
		}
		rows[i] = map[string]any{"video_data": videos}
	}
	body, err := json.Marshal(map[string]any{"code": 0, "search_tabs": []any{map[string]any{"tab_type": 11, "data": rows}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := (V103CatalogProtocol{}).ParseSearchResponse(200, body); err != nil {
		t.Fatalf("exact aggregate video limit rejected: %v", err)
	}
}

func TestV103SearchPreflightAcceptsExactAggregateNestedCardLimit(t *testing.T) {
	videos := make([]any, maxCatalogAuxiliaryItems)
	for i := range videos {
		cards := make([]any, maxCatalogAuxiliaryItems)
		for j := range cards {
			cards[j] = map[string]any{"title": "card"}
		}
		videos[i] = map[string]any{"video_detail": map[string]any{"video_detail_list": cards}}
	}
	body, err := json.Marshal(map[string]any{
		"search_tabs": []any{map[string]any{
			"tab_type": 11,
			"data":     []any{map[string]any{"video_data": videos}},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := preflightV103SearchCollections(body); err != nil {
		t.Fatalf("exact aggregate nested-card limit rejected: %v", err)
	}
}

func TestV103SearchPreflightBoundsAggregateNestedCardsBeforeTypedDecode(t *testing.T) {
	videos := make([]any, maxCatalogAuxiliaryItems)
	for i := range videos {
		cards := make([]any, maxCatalogAuxiliaryItems)
		for j := range cards {
			cards[j] = map[string]any{"title": "card"}
		}
		videos[i] = map[string]any{"video_detail": map[string]any{"video_detail_list": cards}}
	}
	// A second row contributes one more card without exceeding any individual
	// collection limit. Its malformed first card must not reach typed decoding.
	body, err := json.Marshal(map[string]any{
		"search_tabs": []any{map[string]any{
			"tab_type": 11,
			"data": []any{
				map[string]any{"video_data": videos},
				map[string]any{"video_data": []any{
					map[string]any{"video_detail": map[string]any{"video_detail_list": []any{"malformed"}}},
				}},
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = (V103CatalogProtocol{}).ParseSearchResponse(200, body)
	if err == nil || !strings.Contains(err.Error(), "search aggregate card count exceeds its limit") {
		t.Fatalf("expected aggregate nested-card error before typed decode, got %v", err)
	}
}

func TestV103SearchPreflightBoundsAggregateSeriesVideoListFanoutBeforeTypedDecode(t *testing.T) {
	makeVideo := func(malformedCover bool) map[string]any {
		episodes := make([]any, maxCatalogAuxiliaryItems)
		seriesCover := any("https://img.invalid/cover.jpg")
		if malformedCover {
			// The aggregate resource bound must fail before this field reaches
			// ParseSearchResponse's typed video decoder.
			seriesCover = 7
		}
		return map[string]any{
			"series_id": "7100000000000101",
			"video_detail": map[string]any{
				"series_title": "Fixture",
				"series_cover": seriesCover,
				"episode_cnt":  0,
				"video_list":   episodes,
			},
		}
	}
	videos := make([]any, maxCatalogAuxiliaryItems+1)
	for i := range videos {
		videos[i] = makeVideo(i == 0)
	}
	rows := []any{
		map[string]any{"video_data": videos[:maxCatalogAuxiliaryItems]},
		map[string]any{"video_data": videos[maxCatalogAuxiliaryItems:]},
	}
	body, err := json.Marshal(map[string]any{
		"code": 0,
		"search_tabs": []any{map[string]any{
			"tab_type": 11,
			"data":     rows,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = (V103CatalogProtocol{}).ParseSearchResponse(200, body)
	if err == nil || !strings.Contains(err.Error(), "search aggregate episode count exceeds its limit") {
		t.Fatalf("expected aggregate episode preflight error before typed video decode, got %v", err)
	}
}

func TestV103SearchPreflightAcceptsExactAggregateSeriesVideoListLimit(t *testing.T) {
	videos := make([]any, maxCatalogAuxiliaryItems)
	for i := range videos {
		episodes := make([]any, maxCatalogAuxiliaryItems)
		videos[i] = map[string]any{
			"series_id": "7100000000000101",
			"video_detail": map[string]any{
				"series_title": "Fixture",
				"episode_cnt":  0,
				"video_list":   episodes,
			},
		}
	}
	body, err := json.Marshal(map[string]any{
		"search_tabs": []any{map[string]any{
			"tab_type": 11,
			"data": []any{
				map[string]any{"video_data": videos},
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := preflightV103SearchCollections(body); err != nil {
		t.Fatalf("exact aggregate episode limit rejected: %v", err)
	}
}

func TestV103JSONArrayLimitCountsIncrementally(t *testing.T) {
	if err := v103RequireJSONArrayLimit(json.RawMessage(`["one","two","three"]`), 3, "fixture"); err != nil {
		t.Fatalf("exact-limit array rejected: %v", err)
	}
	if err := v103RequireJSONArrayLimit(json.RawMessage(`["malformed-for-typed-decode",null,{}]`), 2, "fixture"); err == nil ||
		!strings.Contains(err.Error(), "fixture response exceeds its item limit") {
		t.Fatalf("oversized array did not return its limit error: %v", err)
	}
	if err := v103RequireJSONArrayLimit(json.RawMessage(`{}`), 3, "fixture"); err == nil {
		t.Fatal("accepted an object where an array was required")
	}
	if err := v103RequireJSONArrayLimit(json.RawMessage(`[]`), -1, "fixture"); err == nil {
		t.Fatal("accepted a negative item limit")
	}
}
