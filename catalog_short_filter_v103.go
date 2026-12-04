package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var _ ShortFilterProtocol = V103CatalogProtocol{}

// BuildShortFilterPanelRequest retrieves the selector rows for one genre.
func (p V103CatalogProtocol) BuildShortFilterPanelRequest(profile DeviceProfile, genre string, now time.Time) (*http.Request, error) {
	scene, err := catalogShortFilterScene(genre)
	if err != nil || now.IsZero() {
		return nil, errors.New("short-filter panel genre or timestamp is invalid")
	}
	pairs, err := v103DeviceQueryPairs(profile, p.DeviceType)
	if err != nil {
		return nil, err
	}
	body, err := json.Marshal(map[string]any{
		"req_scene": scene,
		"need_selector_panel": false,
		"req_type": "only_panel",
	})
	if err != nil {
		return nil, err
	}
	return p.buildShortFilterPOST(profile, pairs, body, now)
}

// BuildShortFilterRequest builds a content page request, including the IDs
// already displayed so the service can skip duplicates across pages.
func (p V103CatalogProtocol) BuildShortFilterRequest(profile DeviceProfile, selections map[string][]string, offset int, seen []string, session string, now time.Time) (*http.Request, error) {
	normalized, err := normalizeCatalogShortFilterSelections(selections)
	if err != nil {
		return nil, err
	}
	if offset < 0 || offset > maxCatalogShortFilterOffset || len(seen) > maxCatalogShortFilterSeenIDs ||
		len(session) > maxCatalogShortFilterSessionBytes || hasControlChars(session) || now.IsZero() {
		return nil, errors.New("short-filter paging state is invalid")
	}
	for _, id := range seen {
		if !validV103SeriesID(id) || id == "0" {
			return nil, errors.New("short-filter seen ID is invalid")
		}
	}
	scene, err := catalogShortFilterScene(catalogShortFilterGenre(normalized))
	if err != nil {
		return nil, err
	}
	selectItems := make(map[string][]string, len(catalogShortFilterKeys))
	for _, key := range catalogShortFilterKeys {
		selectItems[key] = append([]string{}, normalized[key]...)
	}
	body, err := json.Marshal(map[string]any{
		"filter_ids": strings.Join(seen, ","),
		"req_scene": scene,
		"offset": offset,
		"limit": maxCatalogShortFilterItems,
		"need_selector_panel": false,
		"select_items": selectItems,
		"session_id": session,
		"req_type": "only_content",
	})
	if err != nil {
		return nil, err
	}
	pairs, err := v103DeviceQueryPairs(profile, p.DeviceType)
	if err != nil {
		return nil, err
	}
	return p.buildShortFilterPOST(profile, pairs, body, now)
}

func (p V103CatalogProtocol) buildShortFilterPOST(profile DeviceProfile, pairs [][2]string, body []byte, now time.Time) (*http.Request, error) {
	requestURL, err := p.buildURL(v103ShortFilterPath, pairs, now)
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequest(http.MethodPost, requestURL.String(), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	if err := p.applyHeaders(request, profile, now, body); err != nil {
		return nil, err
	}
	return request, nil
}

// ParseShortFilterResponse parses either a selector panel or filtered series page.
func (p V103CatalogProtocol) ParseShortFilterResponse(statusCode int, body []byte) (CatalogShortFilterResult, error) {
	if statusCode < 200 || statusCode >= 300 {
		return CatalogShortFilterResult{}, fmt.Errorf("unexpected short-filter HTTP status %d", statusCode)
	}
	var envelope struct {
		Code json.RawMessage ${bt}json:"code"${bt}
		Data struct {
			NextOffset int ${bt}json:"next_offset"${bt}
			HasMore bool ${bt}json:"has_more"${bt}
			SessionID json.RawMessage ${bt}json:"session_id"${bt}
			Rows []struct {
				Type string ${bt}json:"type"${bt}
				Name string ${bt}json:"row_name"${bt}
				Items []struct {
					Name string ${bt}json:"show_name"${bt}
					ID json.RawMessage ${bt}json:"selector_item_id"${bt}
				} ${bt}json:"items"${bt}
			} ${bt}json:"selector_rows"${bt}
			VideoData json.RawMessage ${bt}json:"video_data"${bt}
		} ${bt}json:"data"${bt}
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return CatalogShortFilterResult{}, fmt.Errorf("decode short-filter response: %w", err)
	}
	code, err := v103WireString(envelope.Code)
	if err != nil {
		return CatalogShortFilterResult{}, fmt.Errorf("decode short-filter code: %w", err)
	}
	if code != "" && code != "0" {
		return CatalogShortFilterResult{}, fmt.Errorf("short-filter service code %s", code)
	}
	session, err := v103WireString(envelope.Data.SessionID)
	if err != nil {
		return CatalogShortFilterResult{}, fmt.Errorf("decode short-filter session: %w", err)
	}
	result := CatalogShortFilterResult{
		Rows: []CatalogShortFilterRow{},
		Items: []CatalogItem{},
		NextOffset: envelope.Data.NextOffset,
		HasMore: envelope.Data.HasMore,
		SessionID: session,
	}
	if len(envelope.Data.Rows) > maxCatalogShortFilterRows {
		return CatalogShortFilterResult{}, errors.New("short-filter selector response exceeds its row limit")
	}
	for _, rawRow := range envelope.Data.Rows {
		row := CatalogShortFilterRow{Key: rawRow.Type, Name: rawRow.Name, Options: []CatalogShortFilterOption{}}
		if len(rawRow.Items) > maxCatalogShortFilterOptions {
			return CatalogShortFilterResult{}, errors.New("short-filter selector row exceeds its option limit")
		}
		for _, rawOption := range rawRow.Items {
			value, err := v103WireString(rawOption.ID)
			if err != nil {
				return CatalogShortFilterResult{}, fmt.Errorf("decode short-filter option: %w", err)
			}
			if value != "" && strings.TrimSpace(rawOption.Name) != "" {
				row.Options = append(row.Options, CatalogShortFilterOption{Name: rawOption.Name, Value: value})
			}
		}
		if row.Key != "" {
			result.Rows = append(result.Rows, row)
		}
	}
	trimmed := bytes.TrimSpace(envelope.Data.VideoData)
	if len(trimmed) > 0 && string(trimmed) != "null" {
		if trimmed[0] != '[' {
			return CatalogShortFilterResult{}, errors.New("short-filter video_data must be an array")
		}
		var rawItems []struct {
			ID json.RawMessage ${bt}json:"series_id_str"${bt}
			NumericID json.RawMessage ${bt}json:"series_id"${bt}
			VideoID json.RawMessage ${bt}json:"vid"${bt}
			Title string ${bt}json:"series_title"${bt}
			RawTitle string ${bt}json:"title"${bt}
			Cover string ${bt}json:"series_cover"${bt}
			RawCover string ${bt}json:"cover"${bt}
			Intro string ${bt}json:"series_intro"${bt}
			Episodes json.RawMessage ${bt}json:"episode_cnt"${bt}
		}
		if err := json.Unmarshal(trimmed, &rawItems); err != nil {
			return CatalogShortFilterResult{}, fmt.Errorf("decode short-filter video rows: %w", err)
		}
		if len(rawItems) > maxCatalogShortFilterItems {
			return CatalogShortFilterResult{}, errors.New("short-filter content exceeds its item limit")
		}
		for _, rawItem := range rawItems {
			id, err := v103WireString(rawItem.ID)
			if err != nil { return CatalogShortFilterResult{}, err }
			if id == "" {
				id, err = v103WireString(rawItem.NumericID)
				if err != nil { return CatalogShortFilterResult{}, err }
			}
			if id == "" {
				id, err = v103WireString(rawItem.VideoID)
				if err != nil { return CatalogShortFilterResult{}, err }
			}
			title := rawItem.Title
			if title == "" { title = rawItem.RawTitle }
			if id == "" || strings.TrimSpace(title) == "" { continue }
			episodes := 0
			if len(rawItem.Episodes) > 0 && string(rawItem.Episodes) != "null" {
				value, err := v103WireString(rawItem.Episodes)
				if err != nil { return CatalogShortFilterResult{}, err }
				if value != "" {
					parsed, err := strconv.Atoi(value)
					if err != nil || parsed < 0 || parsed > 100000 {
						return CatalogShortFilterResult{}, errors.New("short-filter episode count is out of range")
					}
					episodes = parsed
				}
			}
			cover := rawItem.Cover
			if cover == "" { cover = rawItem.RawCover }
			result.Items = append(result.Items, CatalogItem{
				ID: id, Title: strings.TrimSpace(title), Description: strings.Join(strings.Fields(rawItem.Intro), " "),
				CoverURL: cover, EpisodeCount: episodes,
			})
		}
	}
	return result, nil
}
