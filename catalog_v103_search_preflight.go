package core

import (
	"bytes"
	"encoding/json"
	"fmt"
)

const maxV103SearchAggregateItems = maxCatalogAuxiliaryItems * maxCatalogAuxiliaryItems

type v103SearchPreflightBudget struct {
	rows   int
	videos int
	cards  int
}

func (b *v103SearchPreflightBudget) add(target *int, count int, name string) error {
	if count > maxV103SearchAggregateItems-*target {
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
		rows, err := v103SearchJSONArray(tab.Data, maxCatalogAuxiliaryItems, "rows")
		if err != nil {
			return err
		}
		if err := budget.add(&budget.rows, len(rows), "row"); err != nil {
			return err
		}
		for rowIndex, rawRow := range rows {
			var row struct {
				Videos json.RawMessage `json:"video_data"`
			}
			if err := json.Unmarshal(rawRow, &row); err != nil {
				return fmt.Errorf("decode search preflight row %d: %w", rowIndex+1, err)
			}
			videos, err := v103SearchObjectList(row.Videos, maxCatalogAuxiliaryItems, "video_data")
			if err != nil {
				return err
			}
			if err := budget.add(&budget.videos, len(videos), "video"); err != nil {
				return err
			}
			for videoIndex, rawVideo := range videos {
				var video struct {
					Detail struct {
						Cards     json.RawMessage `json:"video_detail_list"`
						Episodes  json.RawMessage `json:"video_list"`
					} `json:"video_detail"`
				}
				if err := json.Unmarshal(rawVideo, &video); err != nil {
					return fmt.Errorf("decode search preflight video %d: %w", videoIndex+1, err)
				}
				cards, err := v103SearchJSONArray(video.Detail.Cards, maxCatalogAuxiliaryItems, "nested cards")
				if err != nil {
					return err
				}
				if err := budget.add(&budget.cards, len(cards), "card"); err != nil {
					return err
				}
				// video_list is only expanded by the runtime parser when episode_cnt
				// is absent/zero; retain its existing local cap without adding it to
				// the aggregate budget because each list is consumed only for a count.
				if _, err := v103SearchJSONArray(video.Detail.Episodes, maxCatalogAuxiliaryItems, "series video_list"); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func v103SearchJSONArray(raw json.RawMessage, limit int, name string) ([]json.RawMessage, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return nil, nil
	}
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, fmt.Errorf("decode search %s: %w", name, err)
	}
	if len(items) > limit {
		return nil, fmt.Errorf("search %s count exceeds its limit", name)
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
