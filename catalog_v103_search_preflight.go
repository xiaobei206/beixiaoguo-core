package core

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

const (
	maxV103SearchAggregateItems    = maxCatalogSearchRows * maxCatalogSearchRows
	maxV103SearchAggregateEpisodes = maxCatalogSeriesEpisodes * 4
)

type v103SearchPreflightBudget struct {
	rows     int
	videos   int
	cards    int
	episodes int
}

func (b *v103SearchPreflightBudget) add(target *int, count, limit int, name string) error {
	if count > limit-*target {
		return fmt.Errorf("search aggregate %s count exceeds its limit", name)
	}
	*target += count
	return nil
}

// preflightV103SearchCollections enforces aggregate fan-out limits before the
// parser decodes nested typed slices. Per-collection limits remain unchanged.
func preflightV103SearchCollections(body []byte) error {
	var envelope struct {
		Tabs json.RawMessage `json:"search_tabs"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return fmt.Errorf("decode search preflight envelope: %w", err)
	}
	tabs, err := v103SearchJSONArray(envelope.Tabs, maxCatalogAuxiliaryItems, "tabs")
	if err != nil {
		return err
	}
	budget := &v103SearchPreflightBudget{}
	for tabIndex, rawTab := range tabs {
		var tab struct {
			Type int             `json:"tab_type"`
			Data json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(rawTab, &tab); err != nil {
			return fmt.Errorf("decode search preflight tab %d: %w", tabIndex+1, err)
		}
		if tab.Type != 11 {
			continue
		}
		rows, err := v103SearchJSONArray(tab.Data, maxCatalogSearchRows, "rows")
		if err != nil {
			return err
		}
		if err := budget.add(&budget.rows, len(rows), maxV103SearchAggregateItems, "row"); err != nil {
			return err
		}
		for rowIndex, rawRow := range rows {
			var row struct {
				Videos json.RawMessage `json:"video_data"`
			}
			if err := json.Unmarshal(rawRow, &row); err != nil {
				return fmt.Errorf("decode search preflight row %d: %w", rowIndex+1, err)
			}
			videos, err := v103SearchObjectList(row.Videos, maxCatalogSearchRows, "video_data")
			if err != nil {
				return err
			}
			if err := budget.add(&budget.videos, len(videos), maxV103SearchAggregateItems, "video"); err != nil {
				return err
			}
			for videoIndex, rawVideo := range videos {
				var video struct {
					SeriesID    json.RawMessage `json:"series_id"`
					SeriesIDStr json.RawMessage `json:"series_id_str"`
					Title       json.RawMessage `json:"title"`
					Detail      struct {
						SeriesTitle  json.RawMessage `json:"series_title"`
						EpisodeCount int             `json:"episode_cnt"`
						VideoList    json.RawMessage `json:"video_list"`
						Cards        json.RawMessage `json:"video_detail_list"`
					} `json:"video_detail"`
				}
				if err := json.Unmarshal(rawVideo, &video); err != nil {
					return fmt.Errorf("decode search preflight video %d: %w", videoIndex+1, err)
				}
				id, idErr := v103FirstWireString(video.SeriesIDStr, video.SeriesID)
				if idErr != nil {
					// Do not let a typed-field error mask an aggregate resource
					// limit elsewhere in the response. The normal parser will
					// report malformed IDs after this preflight completes.
					id = ""
				}
				title := strings.TrimSpace(v103SearchStringIfValid(video.Detail.SeriesTitle))
				if title == "" {
					title = strings.TrimSpace(v103SearchStringIfValid(video.Title))
				}
				// ParseSearchResponse decodes video_list only for a recognized
				// series item with zero/missing episode_cnt. Count that fan-out
				// before typed decoding, matching the parser's skip conditions.
				if id != "" && title != "" && video.Detail.EpisodeCount == 0 {
					episodes, err := v103SearchJSONArray(video.Detail.VideoList, maxCatalogSeriesEpisodes, "series video_list")
					if err != nil {
						return err
					}
					if err := budget.add(&budget.episodes, len(episodes), maxV103SearchAggregateEpisodes, "episode"); err != nil {
						return err
					}
				}
				cards, err := v103SearchJSONArray(video.Detail.Cards, maxCatalogSearchRows, "nested cards")
				if err != nil {
					return err
				}
				if err := budget.add(&budget.cards, len(cards), maxV103SearchAggregateItems, "card"); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// v103SearchStringIfValid reads a discriminator-like string field for
// preflight budgeting without making typed parse errors win over resource
// bounds. The regular typed parser remains responsible for reporting invalid
// wire types once all aggregate collection limits have been checked.
func v103SearchStringIfValid(raw json.RawMessage) string {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return ""
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return ""
	}
	return value
}

func v103SearchJSONArray(raw json.RawMessage, limit int, name string) ([]json.RawMessage, error) {
	raw = bytes.TrimSpace(raw)
	if err := v103RequireJSONArrayLimit(raw, limit, "search "+name); err != nil {
		return nil, fmt.Errorf("search %s count exceeds its limit: %w", name, err)
	}
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return nil, nil
	}
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, fmt.Errorf("decode search %s: %w", name, err)
	}
	return items, nil
}

func v103SearchObjectList(raw json.RawMessage, limit int, name string) ([]json.RawMessage, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return nil, nil
	}
	var items []json.RawMessage
	if raw[0] == '[' {
		var err error
		items, err = v103SearchJSONArray(raw, limit, name)
		if err != nil {
			return nil, err
		}
	} else if raw[0] == '{' {
		items = []json.RawMessage{raw}
	} else {
		return nil, fmt.Errorf("search %s must be an object or array", name)
	}
	if len(items) > limit {
		return nil, fmt.Errorf("search %s count exceeds its limit", name)
	}
	return items, nil
}
