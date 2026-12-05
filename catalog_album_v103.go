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

const maxCatalogAlbumSeasons = 100

var _ catalogAlbumProtocol = V103CatalogProtocol{}

// BuildCatalogAlbumRequest creates the album-detail POST documented by v1.0.6.
func (p V103CatalogProtocol) BuildCatalogAlbumRequest(profile DeviceProfile, albumID string, now time.Time) (*http.Request, error) {
	if !validV103SeriesID(albumID) || now.IsZero() {
		return nil, errors.New("album ID or timestamp is invalid")
	}
	pairs, err := v103DeviceQueryPairs(profile, p.DeviceType)
	if err != nil {
		return nil, err
	}
	body, err := json.Marshal(map[string]any{
		"album_id":               albumID,
		"biz_param":              map[string]any{"video_platform": 3},
		"need_video_detail_info": true,
		"series_ids":             []int64{},
	})
	if err != nil {
		return nil, err
	}
	requestURL, err := p.buildURL(v103AlbumPath, pairs, now)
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

// ParseCatalogAlbumResponse accepts object or JSON-string album_data and
// prefers series_list, falling back to video_list when the former is absent.
func (p V103CatalogProtocol) ParseCatalogAlbumResponse(statusCode int, body []byte, requestedID string) (CatalogAlbum, error) {
	if statusCode < 200 || statusCode >= 300 {
		return CatalogAlbum{}, fmt.Errorf("unexpected album HTTP status %d", statusCode)
	}
	if !validV103SeriesID(requestedID) {
		return CatalogAlbum{}, errors.New("requested album ID is invalid")
	}
	var envelope struct {
		Code    json.RawMessage `json:"code"`
		Message string          `json:"message"`
		Data    struct {
			AlbumData json.RawMessage `json:"album_data"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return CatalogAlbum{}, fmt.Errorf("decode album envelope: %w", err)
	}
	code, err := v103WireString(envelope.Code)
	if err != nil || (code != "" && code != "0") {
		message := strings.TrimSpace(envelope.Message)
		if message == "" {
			message = "album unavailable"
		}
		return CatalogAlbum{}, fmt.Errorf("%s (%s)", message, code)
	}
	object, err := decodeV103AlbumObject(envelope.Data.AlbumData)
	if err != nil {
		return CatalogAlbum{}, fmt.Errorf("decode album_data: %w", err)
	}
	var wire struct {
		ID      json.RawMessage `json:"album_id_str"`
		Numeric json.RawMessage `json:"album_id"`
		Title   string          `json:"album_title"`
		Cover   string          `json:"album_cover"`
		Intro   string          `json:"album_intro"`
		Count   json.RawMessage `json:"season_cnt"`
		Video   json.RawMessage `json:"video_list"`
		Series  json.RawMessage `json:"series_list"`
	}
	if err := json.Unmarshal(object, &wire); err != nil {
		return CatalogAlbum{}, fmt.Errorf("decode album model: %w", err)
	}
	id, err := v103FirstWireString(wire.ID, wire.Numeric)
	if err != nil {
		return CatalogAlbum{}, fmt.Errorf("decode album ID: %w", err)
	}
	if id == "" {
		id = requestedID
	}
	if id != requestedID || !validV103SeriesID(id) {
		return CatalogAlbum{}, errors.New("album response ID mismatch")
	}
	seasonCount, err := v103DiscoverWireInt(wire.Count)
	if err != nil || seasonCount < 0 || seasonCount > 1000 {
		return CatalogAlbum{}, errors.New("invalid album season count")
	}
	rowsRaw := wire.Series
	if len(bytes.TrimSpace(rowsRaw)) == 0 || bytes.Equal(bytes.TrimSpace(rowsRaw), []byte("null")) {
		rowsRaw = wire.Video
	}
	rows := []json.RawMessage{}
	if len(bytes.TrimSpace(rowsRaw)) != 0 && !bytes.Equal(bytes.TrimSpace(rowsRaw), []byte("null")) {
		if err := v103RequireObjectListLimit(rowsRaw, maxCatalogAlbumSeasons, "album season list"); err != nil {
			return CatalogAlbum{}, err
		}
		rows, err = v103ObjectList(rowsRaw)
		if err != nil {
			return CatalogAlbum{}, fmt.Errorf("decode album season list: %w", err)
		}
	}
	if len(rows) > maxCatalogAlbumSeasons {
		return CatalogAlbum{}, errors.New("album season list exceeds its item limit")
	}
	seasons := make([]CatalogAlbumSeason, 0, len(rows))
	for index, rawRow := range rows {
		var row struct {
			IDString json.RawMessage `json:"series_id_str"`
			ID       json.RawMessage `json:"series_id"`
			Title    string          `json:"series_title"`
			Index    json.RawMessage `json:"season_index"`
			Cover    string          `json:"series_cover"`
			Count    json.RawMessage `json:"episode_cnt"`
			Status   json.RawMessage `json:"series_status"`
		}
		if err := json.Unmarshal(rawRow, &row); err != nil {
			return CatalogAlbum{}, fmt.Errorf("decode season %d: %w", index+1, err)
		}
		seriesID, err := v103FirstWireString(row.IDString, row.ID)
		if err != nil {
			return CatalogAlbum{}, fmt.Errorf("decode season %d ID: %w", index+1, err)
		}
		if seriesID == "" {
			continue
		}
		if !validV103SeriesID(seriesID) {
			return CatalogAlbum{}, fmt.Errorf("season %d has invalid ID", index+1)
		}
		seasonIndex, err := v103DiscoverWireInt(row.Index)
		if err != nil {
			return CatalogAlbum{}, fmt.Errorf("decode season %d index: %w", index+1, err)
		}
		episodeCount, err := v103DiscoverWireInt(row.Count)
		if err != nil {
			return CatalogAlbum{}, fmt.Errorf("decode season %d episode count: %w", index+1, err)
		}
		status, err := v103DiscoverWireInt(row.Status)
		if err != nil {
			return CatalogAlbum{}, fmt.Errorf("decode season %d status: %w", index+1, err)
		}
		seasons = append(seasons, CatalogAlbumSeason{
			SeriesID: seriesID, Title: strings.TrimSpace(row.Title), Index: seasonIndex,
			CoverURL: strings.TrimSpace(row.Cover), EpisodeCount: episodeCount, Status: status,
		})
	}
	album := CatalogAlbum{
		ID: id, Title: strings.TrimSpace(wire.Title), Description: strings.Join(strings.Fields(wire.Intro), " "),
		CoverURL: strings.TrimSpace(wire.Cover), SeasonCount: seasonCount, Seasons: seasons,
	}
	if err := validateCatalogAlbum(requestedID, &album); err != nil {
		return CatalogAlbum{}, err
	}
	if album.CoverURL != "" {
		album.CoverExpiresAt = catalogNewReleaseURLExpiry(album.CoverURL)
	}
	return album, nil
}
