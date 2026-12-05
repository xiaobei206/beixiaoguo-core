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

const (
	maxCatalogSeriesRecommendationCells = 128
	v103DetailRelatedVideoShowType      = 160
)

var _ catalogSeriesRecommendationsProtocol = V103CatalogProtocol{}

// BuildSeriesRecommendationsRequest builds the v1.0.3 detail-page plan feed query.
func (p V103CatalogProtocol) BuildSeriesRecommendationsRequest(profile DeviceProfile, seriesID, sessionID string, now time.Time) (*http.Request, error) {
	if !validV103SeriesID(seriesID) || !validCatalogSessionUUID(sessionID) || now.IsZero() {
		return nil, errors.New("series recommendations request ID, session or timestamp is invalid")
	}
	pairs, err := v103DeviceQueryPairs(profile, p.DeviceType)
	if err != nil {
		return nil, err
	}
	pairs = append(pairs,
		[2]string{"book_id", seriesID},
		[2]string{"from", "select_panel_recommend"},
		[2]string{"scene", "10"},
		[2]string{"session_uuid", sessionID},
		[2]string{"user_is_login", "0"},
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

// ParseSeriesRecommendationsResponse selects the related-video plan cell.
// It tolerates numeric or string show_type/session fields and falls back to the
// first non-empty cell for anonymous devices whose server-side cell type differs.
func (p V103CatalogProtocol) ParseSeriesRecommendationsResponse(statusCode int, body []byte) (CatalogSeriesRecommendations, error) {
	if statusCode < 200 || statusCode >= 300 {
		return CatalogSeriesRecommendations{}, fmt.Errorf("unexpected series-recommendations HTTP status %d", statusCode)
	}
	var envelope struct {
		Code      json.RawMessage `json:"code"`
		SessionID json.RawMessage `json:"session_id"`
		Data      json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return CatalogSeriesRecommendations{}, fmt.Errorf("decode series-recommendations response: %w", err)
	}
	code, err := v103WireString(envelope.Code)
	if err != nil || (code != "" && code != "0") {
		return CatalogSeriesRecommendations{}, fmt.Errorf("series recommendations returned invalid service code %q", code)
	}
	topSession, err := v103WireString(envelope.SessionID)
	if err != nil || len(topSession) > 256 || hasControlChars(topSession) {
		return CatalogSeriesRecommendations{}, errors.New("series recommendations response session is invalid")
	}
	if err := v103RequireObjectListLimit(envelope.Data, maxCatalogSeriesRecommendationCells, "series-recommendations cells"); err != nil {
		return CatalogSeriesRecommendations{}, err
	}
	cells, err := v103ObjectList(envelope.Data)
	if err != nil {
		return CatalogSeriesRecommendations{}, fmt.Errorf("decode series-recommendations cells: %w", err)
	}
	if len(cells) > maxCatalogSeriesRecommendationCells {
		return CatalogSeriesRecommendations{}, errors.New("series recommendations response exceeds its cell limit")
	}
	if err := preflightV103SeriesRecommendationRows(cells); err != nil {
		return CatalogSeriesRecommendations{}, err
	}

	var fallback CatalogSeriesRecommendations
	for index, rawCell := range cells {
		var cell struct {
			ShowType  json.RawMessage `json:"show_type"`
			CellName  string          `json:"cell_name"`
			SessionID json.RawMessage `json:"session_id"`
			CellData  json.RawMessage `json:"cell_data"`
			VideoData json.RawMessage `json:"video_data"`
		}
		if err := json.Unmarshal(rawCell, &cell); err != nil {
			return CatalogSeriesRecommendations{}, fmt.Errorf("decode recommendation cell %d: %w", index+1, err)
		}
		showType, err := v103DiscoverWireInt(cell.ShowType)
		if err != nil || showType < 0 {
			return CatalogSeriesRecommendations{}, fmt.Errorf("recommendation cell %d has an invalid show type", index+1)
		}
		cellSession, err := v103WireString(cell.SessionID)
		if err != nil || len(cellSession) > 256 || hasControlChars(cellSession) {
			return CatalogSeriesRecommendations{}, fmt.Errorf("recommendation cell %d has an invalid session", index+1)
		}
		name := strings.TrimSpace(cell.CellName)
		if len(name) > 512 || hasControlChars(name) {
			return CatalogSeriesRecommendations{}, fmt.Errorf("recommendation cell %d has an invalid title", index+1)
		}
		items, err := parseV103PlanSeriesRows(cell.VideoData)
		if err != nil {
			return CatalogSeriesRecommendations{}, fmt.Errorf("decode recommendation cell %d video_data: %w", index+1, err)
		}
		if len(items) == 0 {
			items, err = parseV103PlanSeriesRows(cell.CellData)
			if err != nil {
				return CatalogSeriesRecommendations{}, fmt.Errorf("decode recommendation cell %d cell_data: %w", index+1, err)
			}
		}
		if len(items) == 0 {
			continue
		}
		session := cellSession
		if session == "" {
			session = topSession
		}
		candidate := CatalogSeriesRecommendations{CellTitle: name, SessionID: session, Items: items}
		if showType == v103DetailRelatedVideoShowType {
			return candidate, nil
		}
		if fallback.Items == nil {
			fallback = candidate
		}
	}
	if fallback.Items == nil {
		fallback.Items = []CatalogItem{}
	}
	return fallback, nil
}

// preflightV103SeriesRecommendationRows bounds the total rows expanded across
// all plan cells, not just each individual cell. The parser may inspect many
// fallback cells before selecting show_type=160 (or the first non-empty cell).
func preflightV103SeriesRecommendationRows(cells []json.RawMessage) error {
	var total int
	for index, rawCell := range cells {
		var cell struct {
			VideoData json.RawMessage `json:"video_data"`
			CellData  json.RawMessage `json:"cell_data"`
		}
		if err := json.Unmarshal(rawCell, &cell); err != nil {
			return fmt.Errorf("decode recommendation cell %d preflight: %w", index+1, err)
		}
		// Count both candidate lists: cell_data is parsed as a fallback not
		// only when video_data is absent, but also when it yields no usable rows.
		for _, rawRows := range []json.RawMessage{cell.VideoData, cell.CellData} {
			if len(bytes.TrimSpace(rawRows)) == 0 || bytes.Equal(bytes.TrimSpace(rawRows), []byte("null")) {
				continue
			}
			if err := v103RequireObjectListLimit(rawRows, maxCatalogSeriesRecommendations, "recommendation rows"); err != nil {
				return fmt.Errorf("recommendation cell %d: %w", index+1, err)
			}
			rows, err := v103ObjectList(rawRows)
			if err != nil {
				return fmt.Errorf("decode recommendation cell %d rows preflight: %w", index+1, err)
			}
			if len(rows) > maxCatalogSeriesRecommendations-total {
				return errors.New("series recommendations response exceeds its aggregate item limit")
			}
			total += len(rows)
		}
	}
	return nil
}

func parseV103PlanSeriesRows(raw json.RawMessage) ([]CatalogItem, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return []CatalogItem{}, nil
	}
	if err := v103RequireObjectListLimit(raw, maxCatalogSeriesRecommendations, "recommendation rows"); err != nil {
		return nil, err
	}
	rows, err := v103ObjectList(raw)
	if err != nil {
		return nil, err
	}
	if len(rows) > maxCatalogSeriesRecommendations {
		return nil, errors.New("recommendation row count exceeds its limit")
	}
	items := make([]CatalogItem, 0, len(rows))
	for index, encoded := range rows {
		var row struct {
			IDString json.RawMessage `json:"series_id_str"`
			ID       json.RawMessage `json:"series_id"`
			VID      json.RawMessage `json:"vid"`
			Title    string          `json:"series_title"`
			RawTitle string          `json:"title"`
			Cover    string          `json:"series_cover"`
			RawCover string          `json:"cover"`
			Intro    string          `json:"series_intro"`
			Count    json.RawMessage `json:"episode_cnt"`
		}
		if err := json.Unmarshal(encoded, &row); err != nil {
			return nil, fmt.Errorf("decode recommendation row %d: %w", index+1, err)
		}
		id, err := v103FirstWireString(row.IDString, row.ID, row.VID)
		if err != nil {
			return nil, fmt.Errorf("decode recommendation row %d ID: %w", index+1, err)
		}
		title := strings.TrimSpace(row.Title)
		if title == "" {
			title = strings.TrimSpace(row.RawTitle)
		}
		if id == "" || title == "" {
			continue
		}
		if !validV103SeriesID(id) || len(title) > 512 || hasControlChars(title) {
			return nil, fmt.Errorf("recommendation row %d has invalid identity or title", index+1)
		}
		cover := strings.TrimSpace(row.Cover)
		if cover == "" {
			cover = strings.TrimSpace(row.RawCover)
		}
		if err := validateCatalogNewReleaseURL(cover); err != nil {
			return nil, fmt.Errorf("recommendation row %d has an invalid cover URL", index+1)
		}
		count, err := v103DiscoverWireInt(row.Count)
		if err != nil || count < 0 || count > 100000 {
			return nil, fmt.Errorf("recommendation row %d has an invalid episode count", index+1)
		}
		intro := strings.Join(strings.Fields(row.Intro), " ")
		if len(intro) > 4096 || hasControlChars(intro) {
			return nil, fmt.Errorf("recommendation row %d description exceeds its limit", index+1)
		}
		items = append(items, CatalogItem{ID: id, Title: title, Description: intro, CoverURL: cover, EpisodeCount: count})
	}
	return items, nil
}
