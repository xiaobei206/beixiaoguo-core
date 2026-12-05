package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	v103SeriesSeasonsShowType   = 547
	maxCatalogSeriesSeasonCells = 128
	maxCatalogSeriesSeasons     = 100
)

var _ catalogSeriesSeasonsProtocol = V103CatalogProtocol{}

// BuildSeriesSeasonsRequest builds the v1.0.3 plan query for the detail-page
// 系列剧 row. filter_ids follows user_is_login, matching the pinned request.
func (p V103CatalogProtocol) BuildSeriesSeasonsRequest(profile DeviceProfile, seriesID, sessionID string, now time.Time) (*http.Request, error) {
	if !validV103SeriesID(seriesID) || !validCatalogSessionUUID(sessionID) || now.IsZero() {
		return nil, errors.New("series seasons request ID, session or timestamp is invalid")
	}
	pairs, err := v103DeviceQueryPairs(profile, p.DeviceType)
	if err != nil {
		return nil, err
	}
	pairs = append(pairs,
		[2]string{"book_id", seriesID},
		[2]string{"from", "single_col_same_ip_series"},
		[2]string{"scene", "10"},
		[2]string{"session_uuid", sessionID},
		[2]string{"user_is_login", "0"},
		[2]string{"filter_ids", seriesID},
	)
	requestURL, err := p.buildURL(v103SearchPlanPath, pairs, now)
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequest(http.MethodGet, requestURL.String(), nil)
	if err != nil {
		return nil, err
	}
	if err := p.applyHeaders(request, profile, now, nil); err != nil {
		return nil, err
	}
	return request, nil
}

// ParseSeriesSeasonsResponse extracts only show_type=547 cells. Unlike the
// recommendations parser, it never falls back to an unrelated non-empty cell.
func (p V103CatalogProtocol) ParseSeriesSeasonsResponse(statusCode int, body []byte) ([]CatalogAlbumSeason, error) {
	if statusCode < 200 || statusCode >= 300 {
		return nil, fmt.Errorf("unexpected series-seasons HTTP status %d", statusCode)
	}
	var envelope struct {
		Code json.RawMessage `json:"code"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, fmt.Errorf("decode series-seasons response: %w", err)
	}
	code, err := v103WireString(envelope.Code)
	if err != nil || (code != "" && code != "0") {
		return nil, fmt.Errorf("series seasons returned invalid service code %q", code)
	}
	if err := v103RequireObjectListLimit(envelope.Data, maxCatalogSeriesSeasonCells, "series-seasons cells"); err != nil {
		return nil, err
	}
	cells, err := v103ObjectList(envelope.Data)
	if err != nil {
		return nil, fmt.Errorf("decode series-seasons cells: %w", err)
	}
	if len(cells) > maxCatalogSeriesSeasonCells {
		return nil, errors.New("series-seasons response exceeds its cell limit")
	}

	seasons := make([]CatalogAlbumSeason, 0)
	for cellIndex, rawCell := range cells {
		var cell struct {
			ShowType  json.RawMessage `json:"show_type"`
			VideoData json.RawMessage `json:"video_data"`
		}
		if err := json.Unmarshal(rawCell, &cell); err != nil {
			return nil, fmt.Errorf("decode series-seasons cell %d: %w", cellIndex+1, err)
		}
		showTypeText, err := v103WireString(cell.ShowType)
		if err != nil {
			return nil, fmt.Errorf("series-seasons cell %d has an invalid show type", cellIndex+1)
		}
		showType, err := strconv.Atoi(showTypeText)
		if err != nil || showType < 0 {
			return nil, fmt.Errorf("series-seasons cell %d has an invalid show type", cellIndex+1)
		}
		if showType != v103SeriesSeasonsShowType {
			continue
		}
		if err := v103RequireObjectListLimit(cell.VideoData, maxCatalogSeriesSeasons, "series-seasons video_data"); err != nil {
			return nil, fmt.Errorf("series-seasons cell %d: %w", cellIndex+1, err)
		}
		rows, err := v103ObjectList(cell.VideoData)
		if err != nil {
			return nil, fmt.Errorf("decode series-seasons cell %d rows: %w", cellIndex+1, err)
		}
		if len(rows) > maxCatalogSeriesSeasons || len(seasons)+len(rows) > maxCatalogSeriesSeasons {
			return nil, errors.New("series-seasons response exceeds its item limit")
		}
		for rowIndex, rawRow := range rows {
			season, err := parseV103SeriesSeasonRow(rawRow)
			if err != nil {
				return nil, fmt.Errorf("decode series-seasons cell %d row %d: %w", cellIndex+1, rowIndex+1, err)
			}
			if season.SeriesID == "" {
				continue
			}
			seasons = append(seasons, season)
		}
	}
	return seasons, nil
}

func parseV103SeriesSeasonRow(raw json.RawMessage) (CatalogAlbumSeason, error) {
	var row struct {
		IDString json.RawMessage `json:"series_id_str"`
		ID       json.RawMessage `json:"series_id"`
		Title    string          `json:"title"`
		AltTitle string          `json:"series_title"`
		Cover    string          `json:"cover"`
		AltCover string          `json:"series_cover"`
		Count    json.RawMessage `json:"episode_cnt"`
		Index    json.RawMessage `json:"season_index"`
		Status   json.RawMessage `json:"series_status"`
	}
	if err := json.Unmarshal(raw, &row); err != nil {
		return CatalogAlbumSeason{}, err
	}
	id, err := v103FirstWireString(row.IDString, row.ID)
	if err != nil {
		return CatalogAlbumSeason{}, fmt.Errorf("decode series ID: %w", err)
	}
	if id == "" {
		return CatalogAlbumSeason{}, nil
	}
	if !validV103SeriesID(id) {
		return CatalogAlbumSeason{}, errors.New("series ID is invalid")
	}
	title := strings.TrimSpace(row.Title)
	if title == "" {
		title = strings.TrimSpace(row.AltTitle)
	}
	if len(title) > 512 || hasControlChars(title) {
		return CatalogAlbumSeason{}, errors.New("season title exceeds its limit")
	}
	cover := strings.TrimSpace(row.Cover)
	if cover == "" {
		cover = strings.TrimSpace(row.AltCover)
	}
	if err := validateCatalogNewReleaseURL(cover); err != nil {
		return CatalogAlbumSeason{}, fmt.Errorf("season cover URL: %w", err)
	}
	count, err := parseV103SeasonInt(row.Count, "episode count", 100000)
	if err != nil {
		return CatalogAlbumSeason{}, err
	}
	index, err := parseV103SeasonInt(row.Index, "season index", 1000)
	if err != nil {
		return CatalogAlbumSeason{}, err
	}
	status, err := parseV103SeasonInt(row.Status, "series status", 255)
	if err != nil {
		return CatalogAlbumSeason{}, err
	}
	return CatalogAlbumSeason{
		SeriesID: id, Title: title, Index: index, CoverURL: cover,
		EpisodeCount: count, Status: status,
	}, nil
}

func parseV103SeasonInt(raw json.RawMessage, field string, maximum int) (int, error) {
	value, err := v103WireString(raw)
	if err != nil {
		return 0, fmt.Errorf("decode %s: %w", field, err)
	}
	if value == "" {
		return 0, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 0 || parsed > maximum {
		return 0, fmt.Errorf("%s is outside its limit", field)
	}
	return parsed, nil
}
