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
	v103SearchSuggestPath = "/reading/bookapi/search/suggest/v1/"
	v103SearchCuePath     = "/reading/bookapi/search/cue/v1/"
	v103SearchPlanPath    = "/reading/bookapi/plan/v1/"
	v103RankCellsPath     = "/reading/bookapi/bookmall/cell/change/v1/"
	v103ShortRankCell     = "7470092475068071998"
)

var _ CatalogExtrasProtocol = V103CatalogProtocol{}

// BuildSearchSuggestionsRequest creates the ordered, signed search-suggest GET.
// The q field is the observed client name for the search prefix.
func (p V103CatalogProtocol) BuildSearchSuggestionsRequest(profile DeviceProfile, prefix string, now time.Time) (*http.Request, error) {
	prefix = strings.TrimSpace(prefix)
	if prefix == "" || len(prefix) > 128 || hasControlChars(prefix) {
		return nil, errors.New("search prefix is empty or invalid")
	}
	pairs, err := v103DeviceQueryPairs(profile, p.DeviceType)
	if err != nil {
		return nil, err
	}
	pairs = append(pairs,
		[2]string{"q", prefix},
		[2]string{"count", "10"},
		[2]string{"search_source", "1"},
		[2]string{"user_is_login", "0"},
	)
	requestURL, err := p.buildURL(v103SearchSuggestPath, pairs, now)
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

// ParseSearchSuggestionsResponse prefers structured suggestions and falls
// back to the plain result strings only when no structured rows are usable.
func (p V103CatalogProtocol) ParseSearchSuggestionsResponse(statusCode int, body []byte) ([]CatalogSuggestion, error) {
	if statusCode < 200 || statusCode >= 300 {
		return nil, fmt.Errorf("unexpected suggestions HTTP status %d", statusCode)
	}
	var envelope struct {
		Code json.RawMessage `json:"code"`
		Data struct {
			Plain   []string        `json:"query_result"`
			Rich    json.RawMessage `json:"query_result_v2"`
			Suggest json.RawMessage `json:"suggest_result"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, fmt.Errorf("decode suggestions response: %w", err)
	}
	code, err := v103WireString(envelope.Code)
	if err != nil {
		return nil, fmt.Errorf("decode suggestions response code: %w", err)
	}
	if code != "" && code != "0" {
		return nil, fmt.Errorf("suggestions returned service code %s", code)
	}
	for _, rawRows := range []json.RawMessage{envelope.Data.Rich, envelope.Data.Suggest} {
		if len(rawRows) == 0 || string(rawRows) == "null" {
			continue
		}
		var rows []struct {
			Name    string `json:"name"`
			Keyword string `json:"keyword"`
			Kind    int    `json:"word_type"`
		}
		if err := json.Unmarshal(rawRows, &rows); err != nil {
			continue
		}
		items := make([]CatalogSuggestion, 0, len(rows))
		for _, row := range rows {
			text := strings.TrimSpace(row.Name)
			if text == "" {
				continue
			}
			keyword := strings.TrimSpace(row.Keyword)
			if keyword == "" || len(keyword) > 40 || !v103IsDecimal(keyword) {
				keyword = text
			}
			items = append(items, CatalogSuggestion{Text: text, Keyword: keyword, Kind: row.Kind})
		}
		if len(items) > 0 {
			if len(items) > maxCatalogAuxiliaryItems {
				return nil, errors.New("suggestions response exceeds its item limit")
			}
			return items, nil
		}
	}
	items := make([]CatalogSuggestion, 0, len(envelope.Data.Plain))
	for _, item := range envelope.Data.Plain {
		if text := strings.TrimSpace(item); text != "" {
			items = append(items, CatalogSuggestion{Text: text, Keyword: text})
		}
	}
	if len(items) > maxCatalogAuxiliaryItems {
		return nil, errors.New("suggestions response exceeds its item limit")
	}
	return items, nil
}

// BuildSearchCuesRequest creates the signed search-box prompt request.
func (p V103CatalogProtocol) BuildSearchCuesRequest(profile DeviceProfile, now time.Time) (*http.Request, error) {
	pairs, err := v103DeviceQueryPairs(profile, p.DeviceType)
	if err != nil {
		return nil, err
	}
	pairs = append(pairs,
		[2]string{"cue_type", "1"},
		[2]string{"limit", "20"},
		[2]string{"search_source", "1"},
		[2]string{"tab_name", "feed"},
		[2]string{"user_is_login", "0"},
	)
	requestURL, err := p.buildURL(v103SearchCuePath, pairs, now)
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

// ParseSearchCuesResponse returns search-box prompt labels from data_v1.
func (p V103CatalogProtocol) ParseSearchCuesResponse(statusCode int, body []byte) ([]string, error) {
	if statusCode < 200 || statusCode >= 300 {
		return nil, fmt.Errorf("unexpected search-cues HTTP status %d", statusCode)
	}
	var envelope struct {
		Code   json.RawMessage `json:"code"`
		DataV1 []struct {
			Text string `json:"text"`
		} `json:"data_v1"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, fmt.Errorf("decode search-cues response: %w", err)
	}
	code, err := v103WireString(envelope.Code)
	if err != nil {
		return nil, fmt.Errorf("decode search-cues response code: %w", err)
	}
	if code != "" && code != "0" {
		return nil, fmt.Errorf("search cues returned service code %s", code)
	}
	if len(envelope.DataV1) > maxCatalogAuxiliaryItems {
		return nil, errors.New("search-cues response exceeds its item limit")
	}
	items := make([]string, 0, len(envelope.DataV1))
	for _, row := range envelope.DataV1 {
		items = append(items, row.Text)
	}
	return items, nil
}

func v103IsDecimal(value string) bool {
	if value == "" {
		return false
	}
	for _, char := range value {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}


// BuildShortRankRequest builds the v1.0.3 anonymous short-drama ranking query.
// Paging state is passed as decoded bounded values; Core owns cursor encoding.
func (p V103CatalogProtocol) BuildShortRankRequest(profile DeviceProfile, content, board string, offset int, seen []string, session string, now time.Time) (*http.Request, error) {
	if !validShortRankSelector(content) || (board != "" && !validShortRankSelector(board)) {
		return nil, errors.New("short-rank content or board selector is invalid")
	}
	if offset < 0 || offset > maxShortRankOffset || len(seen) > maxShortRankSeenIDs ||
		len(session) > maxShortRankSessionBytes || hasControlChars(session) {
		return nil, errors.New("short-rank paging state exceeds its bounds")
	}
	if offset > 0 && session == "" {
		return nil, errors.New("short-rank continuation requires a session ID")
	}
	for _, id := range seen {
		if !shortRankDigits(id) {
			return nil, errors.New("short-rank seen ID is invalid")
		}
	}
	pairs, err := v103DeviceQueryPairs(profile, p.DeviceType)
	if err != nil {
		return nil, err
	}
	pairs = append(pairs,
		[2]string{"cell_id", v103ShortRankCell},
		[2]string{"tab_type", "26"},
		[2]string{"selected_items", content},
	)
	if board != "" {
		pairs = append(pairs, [2]string{"sub_selected_items", board})
	}
	change := "1"
	if offset > 0 {
		change = "2"
	}
	pairs = append(pairs,
		[2]string{"offset", strconv.Itoa(offset)},
		[2]string{"limit", "0"},
		[2]string{"client_req_type", "2"},
		[2]string{"client_template", "2"},
		[2]string{"unlimited_selector_change_type", change},
	)
	if len(seen) > 0 && content != ShortRankActors {
		pairs = append(pairs, [2]string{"filter_ids", strings.Join(seen, ",")})
	}
	if session != "" {
		pairs = append(pairs, [2]string{"session_id", session})
	}
	pairs = append(pairs, [2]string{"user_is_login", "0"})
	requestURL, err := p.buildURL(v103RankCellsPath, pairs, now)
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
