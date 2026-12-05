package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

var _ catalogSeriesBatchProtocol = V103CatalogProtocol{}

// BuildSeriesBatchRequest creates the player multi_video_detail POST.
func (p V103CatalogProtocol) BuildSeriesBatchRequest(profile DeviceProfile, seriesIDs []string, now time.Time) (*http.Request, error) {
	if len(seriesIDs) == 0 || len(seriesIDs) > maxCatalogSeriesBatchIDs || now.IsZero() {
		return nil, errors.New("series batch size or timestamp is invalid")
	}
	seen := make(map[string]struct{}, len(seriesIDs))
	for index, id := range seriesIDs {
		if !validV103SeriesID(id) {
			return nil, fmt.Errorf("series batch ID %d is invalid", index+1)
		}
		if _, ok := seen[id]; ok {
			return nil, errors.New("series batch request contains duplicate IDs")
		}
		seen[id] = struct{}{}
	}
	pairs, err := v103DeviceQueryPairs(profile, p.DeviceType)
	if err != nil {
		return nil, err
	}
	body, err := json.Marshal(map[string]any{
		"series_id": strings.Join(seriesIDs, ","),
		"dr_scene":  "player",
		"biz_param": map[string]any{
			"detail_page_version":       0,
			"need_all_video_definition": false,
			"need_mp4_align":            false,
			"source":                    7,
			"use_os_player":             false,
			"use_server_dns":            false,
		},
	})
	if err != nil {
		return nil, err
	}
	requestURL, err := p.buildURL(v103SeriesBatchPath, pairs, now)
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

// ParseSeriesBatchResponse parses the ID-keyed multi_video_detail envelope.
func (p V103CatalogProtocol) ParseSeriesBatchResponse(statusCode int, body []byte) (map[string]CatalogSeriesDetail, error) {
	if statusCode < 200 || statusCode >= 300 {
		return nil, fmt.Errorf("unexpected series batch HTTP status %d", statusCode)
	}
	var envelope struct {
		Code json.RawMessage            `json:"code"`
		Data map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, fmt.Errorf("decode series batch response: %w", err)
	}
	code, err := v103WireString(envelope.Code)
	if err != nil || (code != "" && code != "0") {
		return nil, fmt.Errorf("series batch returned service code %q", code)
	}
	if len(envelope.Data) > maxCatalogSeriesBatchIDs {
		return nil, errors.New("series batch response exceeds its item limit")
	}
	result := make(map[string]CatalogSeriesDetail, len(envelope.Data))
	for key, payload := range envelope.Data {
		if !validV103SeriesID(key) {
			return nil, fmt.Errorf("series batch response key %q is invalid", key)
		}
		payload = bytes.TrimSpace(payload)
		if len(payload) == 0 || payload[0] != '{' {
			return nil, fmt.Errorf("series batch row %s is not an object", key)
		}
		var row struct {
			VideoData   json.RawMessage `json:"video_data"`
			RelatedBook json.RawMessage `json:"video_relate_book"`
		}
		if err := json.Unmarshal(payload, &row); err != nil {
			return nil, fmt.Errorf("decode series batch row %s: %w", key, err)
		}
		detail, err := p.parseSeriesDetailData(json.RawMessage("0"), row.VideoData, row.RelatedBook)
		if err != nil {
			return nil, fmt.Errorf("parse series batch row %s: %w", key, err)
		}
		if detail.ID != key {
			return nil, fmt.Errorf("series batch row %s contains mismatched series ID %s", key, detail.ID)
		}
		result[key] = detail
	}
	if result == nil {
		result = make(map[string]CatalogSeriesDetail)
	}
	return result, nil
}
