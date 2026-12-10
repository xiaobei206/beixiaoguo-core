package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
	pairs, err := v103PlaybackQueryPairs(profile, p.DeviceType, now)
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
	requestURL, err := p.buildV5URL(v103SeriesBatchPath, pairs, now)
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequest(http.MethodPost, requestURL.String(), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	if err := p.applyV5CatalogHeaders(request, profile, now, body); err != nil {
		return nil, err
	}
	return request, nil
}

// preflightV103SeriesBatchData counts unique data-object keys before the typed
// map decode. The transport bounds response bytes, but a small batch can still
// carry a large number of tiny, unexpected keys.
func preflightV103SeriesBatchData(body []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(body))
	token, err := decoder.Token()
	if err != nil {
		return fmt.Errorf("decode series batch envelope: %w", err)
	}
	if token != json.Delim('{') {
		return errors.New("series batch envelope is not an object")
	}
	seenDataIDs := make(map[string]struct{}, maxCatalogSeriesBatchIDs)
	dataTooLarge := false
	for decoder.More() {
		keyToken, err := decoder.Token()
		if err != nil {
			return fmt.Errorf("decode series batch envelope key: %w", err)
		}
		key, ok := keyToken.(string)
		if !ok {
			return errors.New("series batch envelope key is not a string")
		}
		if !strings.EqualFold(key, "data") {
			if err := skipV103JSONValue(decoder); err != nil {
				return fmt.Errorf("skip series batch envelope field %q: %w", key, err)
			}
			continue
		}
		dataToken, err := decoder.Token()
		if err != nil {
			return fmt.Errorf("decode series batch data: %w", err)
		}
		// encoding/json treats a later duplicate "data": null as a reset of
		// the destination map, discarding keys from earlier data members.
		// Mirror that merge/reset behaviour so preflight never rejects a body
		// that the typed envelope decoder would accept within its final limit.
		if dataToken == nil {
			clear(seenDataIDs)
			dataTooLarge = false
			continue
		}
		if dataToken == json.Delim('{') {
			for decoder.More() {
				rowToken, err := decoder.Token()
				if err != nil {
					return fmt.Errorf("decode series batch row key: %w", err)
				}
				rowID, ok := rowToken.(string)
				if !ok {
					return errors.New("series batch row key is not a string")
				}
				if _, exists := seenDataIDs[rowID]; !exists {
					if len(seenDataIDs) == maxCatalogSeriesBatchIDs {
						dataTooLarge = true
					} else {
						seenDataIDs[rowID] = struct{}{}
					}
				}
				if err := skipV103JSONValue(decoder); err != nil {
					return fmt.Errorf("skip series batch row %q: %w", rowID, err)
				}
			}
			if _, err := decoder.Token(); err != nil {
				return fmt.Errorf("close series batch data: %w", err)
			}
		} else if delim, ok := dataToken.(json.Delim); ok && (delim == '[' || delim == '{') {
			if err := skipV103JSONContainer(decoder, delim); err != nil {
				return fmt.Errorf("skip invalid series batch data: %w", err)
			}
		}
	}
	if _, err := decoder.Token(); err != nil {
		return fmt.Errorf("close series batch envelope: %w", err)
	}
	if dataTooLarge {
		return errors.New("series batch response exceeds its item limit")
	}
	if _, err := decoder.Token(); err != io.EOF {
		if err == nil {
			return errors.New("series batch response contains trailing JSON")
		}
		return fmt.Errorf("check series batch trailing data: %w", err)
	}
	return nil
}

const maxCatalogSeriesBatchJSONDepth = 64

func skipV103JSONValue(decoder *json.Decoder) error {
	return skipV103JSONValueAtDepth(decoder, 0)
}

func skipV103JSONValueAtDepth(decoder *json.Decoder, parentDepth int) error {
	token, err := decoder.Token()
	if err != nil {
		return err
	}
	if delim, ok := token.(json.Delim); ok && (delim == '{' || delim == '[') {
		depth := parentDepth + 1
		if depth > maxCatalogSeriesBatchJSONDepth {
			return errors.New("series batch JSON nesting exceeds its limit")
		}
		return skipV103JSONContainerAtDepth(decoder, delim, depth)
	}
	return nil
}

func skipV103JSONContainer(decoder *json.Decoder, opening json.Delim) error {
	return skipV103JSONContainerAtDepth(decoder, opening, 1)
}

func skipV103JSONContainerAtDepth(decoder *json.Decoder, opening json.Delim, depth int) error {
	if depth > maxCatalogSeriesBatchJSONDepth {
		return errors.New("series batch JSON nesting exceeds its limit")
	}
	for decoder.More() {
		if opening == '{' {
			if _, err := decoder.Token(); err != nil {
				return err
			}
		}
		if err := skipV103JSONValueAtDepth(decoder, depth); err != nil {
			return err
		}
	}
	_, err := decoder.Token()
	return err
}

// ParseSeriesBatchResponse parses the ID-keyed multi_video_detail envelope.
func (p V103CatalogProtocol) ParseSeriesBatchResponse(statusCode int, body []byte) (map[string]CatalogSeriesDetail, error) {
	if statusCode < 200 || statusCode >= 300 {
		return nil, fmt.Errorf("unexpected series batch HTTP status %d", statusCode)
	}
	if err := preflightV103SeriesBatchData(body); err != nil {
		return nil, err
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
