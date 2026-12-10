package core

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

func TestV103SeriesDetailAcceptsHundredEpisodeShortDrama(t *testing.T) {
	const episodeCount = 100
	episodes := make([]map[string]any, episodeCount)
	for i := 0; i < episodeCount; i++ {
		episodes[i] = map[string]any{
			"vid":          fmt.Sprintf("720000000000%04d", i+1),
			"vid_index":    i + 1,
			"duration":     90,
			"disable_play": false,
		}
	}
	body, err := json.Marshal(map[string]any{
		"code": 0,
		"data": map[string]any{
			"video_data": map[string]any{
				"series_id_str": "7100000000000101",
				"series_title":  "100-Episode Short Drama",
				"episode_cnt":   episodeCount,
				"video_list":    episodes,
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	detail, err := v103Protocol().ParseSeriesDetailResponse(http.StatusOK, body)
	if err != nil {
		t.Fatalf("100-episode series detail rejected: %v", err)
	}
	if len(detail.Episodes) != episodeCount {
		t.Fatalf("episodes = %d, want %d", len(detail.Episodes), episodeCount)
	}
}

func TestV103SearchAcceptsMaxPageSizeFiftyRows(t *testing.T) {
	rows := make([]map[string]any, 50)
	for i := range rows {
		rows[i] = map[string]any{
			"video_data": []any{
				map[string]any{
					"series_id_str": fmt.Sprintf("710000000000%04d", i+1),
					"video_detail": map[string]any{
						"series_title": fmt.Sprintf("Drama %d", i+1),
						"episode_cnt":  80,
					},
				},
			},
		}
	}
	body, err := json.Marshal(map[string]any{
		"code": 0,
		"search_tabs": []any{
			map[string]any{
				"tab_type":    11,
				"has_more":    true,
				"next_offset": 50,
				"data":        rows,
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	page, err := v103Protocol().ParseSearchResponse(http.StatusOK, body)
	if err != nil {
		t.Fatalf("50-row search page rejected: %v", err)
	}
	if len(page.Items) != 50 || !page.HasMore || page.Cursor != "50" {
		t.Fatalf("search page = items:%d has_more:%v cursor:%q", len(page.Items), page.HasMore, page.Cursor)
	}
}

func TestV103RankGroupsHandlesLargeBookmallTabPayload(t *testing.T) {
	books := make([]map[string]any, 30)
	for i := range books {
		books[i] = map[string]any{
			"book_id":   fmt.Sprintf("710000000000%04d", i+1),
			"book_name": fmt.Sprintf("Book %d", i+1),
			"author":    "Author",
			"abstract":  "Synopsis",
			"score":     "9.5",
			"category":  "Fiction",
			"tags":      []string{"t1", "t2", "t3", "t4", "t5"},
			"extra":     map[string]any{"a": 1, "b": 2, "c": 3, "d": 4, "e": 5, "f": 6, "g": 7, "h": 8},
		}
	}
	body, err := json.Marshal(map[string]any{
		"code": 0,
		"data": map[string]any{
			"tab_item": []any{
				map[string]any{
					"tab_type": 11,
					"cell_data": []any{
						map[string]any{"book_data": books},
						map[string]any{
							"rank_with_category_data": map[string]any{
								"rank_algo_list": []any{
									map[string]any{"rank_algo": "weekly", "rank_name": "周榜"},
									map[string]any{"rank_algo": 2, "rank_name": "高分榜"},
								},
							},
						},
					},
				},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	groups, err := v103Protocol().ParseRankGroupsResponse(http.StatusOK, body)
	if err != nil {
		t.Fatalf("realistic large rank-groups response rejected: %v", err)
	}
	if len(groups) != 2 || groups[0].ID != "weekly" || groups[1].ID != "2" {
		t.Fatalf("rank groups = %#v", groups)
	}
}
