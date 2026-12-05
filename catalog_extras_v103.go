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

const (
	v103SearchSuggestPath   = "/reading/bookapi/search/suggest/v1/"
	v103SearchCuePath       = "/reading/bookapi/search/cue/v1/"
	v103SearchPlanPath      = "/reading/bookapi/plan/v1/"
	v103RankCellsPath       = "/reading/bookapi/bookmall/cell/change/v1/"
	v103ShortRankCell       = "7470092475068071998"
	v103SubscribeListPath   = "/reading/user/subscribe/list/v1/"
	v103CategoryFrontPath   = "/reading/bookapi/new_category/front/v1/"
	v103CategoryLandingPath = "/reading/bookapi/new_category/landing/v1/"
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
			Plain   json.RawMessage `json:"query_result"`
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
		if err := v103RequireJSONArrayLimit(rawRows, maxCatalogAuxiliaryItems, "suggestions"); err != nil {
			return nil, err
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
	if err := v103RequireJSONArrayLimit(envelope.Data.Plain, maxCatalogAuxiliaryItems, "suggestions"); err != nil {
		return nil, err
	}
	var plain []string
	if len(envelope.Data.Plain) > 0 && string(envelope.Data.Plain) != "null" {
		if err := json.Unmarshal(envelope.Data.Plain, &plain); err != nil {
			return nil, fmt.Errorf("decode plain suggestions: %w", err)
		}
	}
	items := make([]CatalogSuggestion, 0, len(plain))
	for _, item := range plain {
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
		DataV1 json.RawMessage `json:"data_v1"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, fmt.Errorf("decode search-cues response: %w", err)
	}
	if err := v103RequireJSONArrayLimit(envelope.DataV1, maxCatalogAuxiliaryItems, "search-cues"); err != nil {
		return nil, err
	}
	var rows []struct {
		Text string `json:"text"`
	}
	if len(envelope.DataV1) > 0 && string(envelope.DataV1) != "null" {
		if err := json.Unmarshal(envelope.DataV1, &rows); err != nil {
			return nil, fmt.Errorf("decode search-cues rows: %w", err)
		}
	}
	code, err := v103WireString(envelope.Code)
	if err != nil {
		return nil, fmt.Errorf("decode search-cues response code: %w", err)
	}
	if code != "" && code != "0" {
		return nil, fmt.Errorf("search cues returned service code %s", code)
	}
	items := make([]string, 0, len(rows))
	for _, row := range rows {
		items = append(items, row.Text)
	}
	return items, nil
}

// v103RequireJSONArrayLimit rejects oversized arrays before decoding their
// potentially expensive element structures into application-facing values.
func v103RequireJSONArrayLimit(raw json.RawMessage, limit int, label string) error {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	if limit < 0 {
		return fmt.Errorf("%s has an invalid item limit", label)
	}

	// Count incrementally instead of unmarshalling the entire array into a
	// []json.RawMessage. The response body is byte-bounded, but retaining one
	// RawMessage per element would still amplify allocations for oversized
	// collections before the limit could be enforced.
	decoder := json.NewDecoder(bytes.NewReader(raw))
	token, err := decoder.Token()
	if err != nil {
		return fmt.Errorf("decode %s array: %w", label, err)
	}
	if delimiter, ok := token.(json.Delim); !ok || delimiter != '[' {
		return fmt.Errorf("decode %s array: expected an array", label)
	}
	count := 0
	for decoder.More() {
		var element json.RawMessage
		if err := decoder.Decode(&element); err != nil {
			return fmt.Errorf("decode %s array: %w", label, err)
		}
		count++
		if count > limit {
			return fmt.Errorf("%s response exceeds its item limit", label)
		}
	}
	closing, err := decoder.Token()
	if err != nil {
		return fmt.Errorf("decode %s array: %w", label, err)
	}
	if delimiter, ok := closing.(json.Delim); !ok || delimiter != ']' {
		return fmt.Errorf("decode %s array: expected an array terminator", label)
	}
	return nil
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
	pairs, err := v103PlaybackQueryPairs(profile, p.DeviceType, now)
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
	requestURL, err := p.buildV5URL(v103RankCellsPath, pairs, now)
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequest(http.MethodGet, requestURL.String(), nil)
	if err != nil {
		return nil, err
	}
	if err := p.applyV5CatalogHeaders(request, profile, now, nil); err != nil {
		return nil, err
	}
	return request, nil
}

// BuildNewReleasesRequest constructs the signed public release-calendar query.
// The selected date and session are carried forward by Core's opaque cursor.
func (p V103CatalogProtocol) BuildNewReleasesRequest(profile DeviceProfile, date string, offset int, session string, now time.Time) (*http.Request, error) {
	if date != "" && !validCatalogDate(date) {
		return nil, errors.New("release-calendar date must be YYYYMMDD")
	}
	if offset < 0 || offset > maxCatalogNewReleaseOffset ||
		len(session) > maxCatalogNewReleaseSessionBytes || hasControlChars(session) {
		return nil, errors.New("release-calendar paging state exceeds its bounds")
	}
	if offset > 0 && (date == "" || session == "") {
		return nil, errors.New("release-calendar continuation requires a date and session")
	}
	if offset == 0 && session != "" {
		return nil, errors.New("first release-calendar page must not carry a session")
	}
	if now.IsZero() {
		return nil, errors.New("release-calendar request timestamp is required")
	}
	pairs, err := v103DeviceQueryPairs(profile, p.DeviceType)
	if err != nil {
		return nil, err
	}
	pairs = append(pairs,
		[2]string{"order_experiment", "descend"},
		[2]string{"offset", strconv.Itoa(offset)},
	)
	if date != "" {
		pairs = append(pairs, [2]string{"target_date", date})
	}
	pairs = append(pairs,
		[2]string{"active_panel", "5"},
		[2]string{"session_id", session},
		[2]string{"version", "0"},
		[2]string{"gender_type", "2"},
		[2]string{"tab_type", "5"},
		[2]string{"filter_type", "gender"},
		[2]string{"subscribe_list_opt", "0"},
		[2]string{"tab_style", "2"},
		[2]string{"need_calendar_schema", "true"},
		[2]string{"user_is_login", "0"},
	)
	requestURL, err := p.buildURL(v103SubscribeListPath, pairs, now)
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

// ParseNewReleasesResponse parses the v1.0.3 public release calendar. Offset
// and session are returned separately so the public page only exposes Core's
// opaque continuation token.
func (p V103CatalogProtocol) ParseNewReleasesResponse(statusCode int, body []byte) (CatalogNewReleasesPage, int, string, error) {
	if statusCode < 200 || statusCode >= 300 {
		return CatalogNewReleasesPage{}, 0, "", fmt.Errorf("unexpected release-calendar HTTP status %d", statusCode)
	}
	var envelope struct {
		Code json.RawMessage `json:"code"`
		Data struct {
			Items      json.RawMessage `json:"subscribe_items"`
			NextOffset json.RawMessage `json:"next_offset"`
			HasMore    bool            `json:"has_more"`
			SessionID  json.RawMessage `json:"session_id"`
			Calendar   struct {
				Dates   json.RawMessage `json:"date_list"`
				Default string          `json:"default_date"`
			} `json:"calendar_schema"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return CatalogNewReleasesPage{}, 0, "", fmt.Errorf("decode release-calendar response: %w", err)
	}
	code, err := v103WireString(envelope.Code)
	if err != nil || (code != "" && code != "0") {
		return CatalogNewReleasesPage{}, 0, "", fmt.Errorf("release-calendar returned invalid service code %q", code)
	}
	if err := v103RequireJSONArrayLimit(envelope.Data.Items, maxCatalogNewReleaseItems, "release-calendar items"); err != nil {
		return CatalogNewReleasesPage{}, 0, "", err
	}
	if err := v103RequireJSONArrayLimit(envelope.Data.Calendar.Dates, maxCatalogNewReleaseDays, "release-calendar dates"); err != nil {
		return CatalogNewReleasesPage{}, 0, "", err
	}
	var items []struct {
		Online     bool            `json:"is_online"`
		ItemID     json.RawMessage `json:"item_id"`
		Name       string          `json:"name"`
		Desc       string          `json:"item_desc"`
		Cover      string          `json:"cover"`
		Expected   string          `json:"expected_rec_text"`
		SubInfo    string          `json:"sub_info"`
		Schedule   json.RawMessage `json:"schedule_publish_time"`
		Planned    json.RawMessage `json:"expected_publish_time"`
		Categories json.RawMessage `json:"categories"`
		RecTags    json.RawMessage `json:"rec_tags"`
		Row        *struct {
			ID    json.RawMessage `json:"series_id"`
			Title string          `json:"title"`
			Desc  string          `json:"video_desc"`
			Cover string          `json:"cover"`
			Count json.RawMessage `json:"episode_cnt"`
		} `json:"subscribe_data"`
	}
	if len(envelope.Data.Items) > 0 && string(envelope.Data.Items) != "null" {
		if err := json.Unmarshal(envelope.Data.Items, &items); err != nil {
			return CatalogNewReleasesPage{}, 0, "", fmt.Errorf("decode release-calendar items: %w", err)
		}
	}
	var dates []string
	if len(envelope.Data.Calendar.Dates) > 0 && string(envelope.Data.Calendar.Dates) != "null" {
		if err := json.Unmarshal(envelope.Data.Calendar.Dates, &dates); err != nil {
			return CatalogNewReleasesPage{}, 0, "", fmt.Errorf("decode release-calendar dates: %w", err)
		}
	}
	nextOffset, err := v103ReleaseCalendarInt(envelope.Data.NextOffset)
	if err != nil || nextOffset < 0 || nextOffset > maxCatalogNewReleaseOffset {
		return CatalogNewReleasesPage{}, 0, "", errors.New("release-calendar next offset is invalid")
	}
	session, err := v103WireString(envelope.Data.SessionID)
	if err != nil || len(session) > maxCatalogNewReleaseSessionBytes || hasControlChars(session) {
		return CatalogNewReleasesPage{}, 0, "", errors.New("release-calendar session is invalid")
	}
	if len(items) > maxCatalogNewReleaseItems ||
		len(dates) > maxCatalogNewReleaseDays {
		return CatalogNewReleasesPage{}, 0, "", errors.New("release-calendar response exceeds its item limit")
	}
	result := CatalogNewReleasesPage{
		Date:    envelope.Data.Calendar.Default,
		Dates:   append([]string{}, dates...),
		Items:   []CatalogNewRelease{},
		HasMore: envelope.Data.HasMore,
	}
	if result.Date != "" && !validCatalogDate(result.Date) {
		return CatalogNewReleasesPage{}, 0, "", errors.New("release-calendar default date is invalid")
	}
	for index, date := range result.Dates {
		if !validCatalogDate(date) {
			return CatalogNewReleasesPage{}, 0, "", fmt.Errorf("release-calendar date %d is invalid", index+1)
		}
	}
	for _, item := range items {
		id, title, description, cover := "", "", "", ""
		episodeCount := 0
		if item.Row != nil {
			id, err = v103WireString(item.Row.ID)
			if err != nil {
				return CatalogNewReleasesPage{}, 0, "", fmt.Errorf("decode release-calendar series ID: %w", err)
			}
			title, description, cover = item.Row.Title, item.Row.Desc, item.Row.Cover
			episodeCount, err = v103ReleaseCalendarInt(item.Row.Count)
			if err != nil || episodeCount < 0 || episodeCount > 100000 {
				return CatalogNewReleasesPage{}, 0, "", errors.New("release-calendar episode count is invalid")
			}
		} else {
			id, err = v103WireString(item.ItemID)
			if err != nil {
				return CatalogNewReleasesPage{}, 0, "", fmt.Errorf("decode release-calendar item ID: %w", err)
			}
			title, description, cover = item.Name, item.Desc, item.Cover
		}
		if id == "" || id == "0" || strings.TrimSpace(title) == "" {
			continue
		}
		scheduled, err := v103ReleaseCalendarInt64(item.Schedule)
		if err != nil {
			return CatalogNewReleasesPage{}, 0, "", fmt.Errorf("decode release-calendar schedule: %w", err)
		}
		if scheduled == 0 {
			scheduled, err = v103ReleaseCalendarInt64(item.Planned)
			if err != nil {
				return CatalogNewReleasesPage{}, 0, "", fmt.Errorf("decode release-calendar expected schedule: %w", err)
			}
		}
		if scheduled < 0 || scheduled > 4102444800 {
			return CatalogNewReleasesPage{}, 0, "", errors.New("release-calendar publication timestamp is out of range")
		}
		if err := v103RequireJSONArrayLimit(item.Categories, maxCatalogNewReleaseCategories, "release-calendar categories"); err != nil {
			return CatalogNewReleasesPage{}, 0, "", fmt.Errorf("release-calendar item categories: %w", err)
		}
		if err := v103RequireJSONArrayLimit(item.RecTags, 20, "release-calendar recommendation tags"); err != nil {
			return CatalogNewReleasesPage{}, 0, "", fmt.Errorf("release-calendar item recommendation tags: %w", err)
		}
		var categories []string
		if len(item.Categories) > 0 {
			if err := json.Unmarshal(item.Categories, &categories); err != nil {
				return CatalogNewReleasesPage{}, 0, "", fmt.Errorf("decode release-calendar categories: %w", err)
			}
		}
		var recTags []struct {
			Content string `json:"content"`
		}
		if len(item.RecTags) > 0 {
			if err := json.Unmarshal(item.RecTags, &recTags); err != nil {
				return CatalogNewReleasesPage{}, 0, "", fmt.Errorf("decode release-calendar recommendation tags: %w", err)
			}
		}
		entry := CatalogNewRelease{
			SeriesID: id, Title: title, Description: description, CoverURL: cover,
			EpisodeCount: episodeCount, Online: item.Online,
			Categories: append([]string{}, categories...), Note: item.SubInfo,
		}
		if scheduled > 0 {
			entry.PublishAt = time.Unix(scheduled, 0).UTC()
		}
		if item.Online && len(recTags) > 0 {
			entry.Heat = recTags[0].Content
		} else if !item.Online {
			entry.Heat = item.Expected
		}
		entry.CoverExpiresAt = catalogNewReleaseURLExpiry(entry.CoverURL)
		result.Items = append(result.Items, entry)
	}
	if err := validateCatalogNewReleasesPage(&result); err != nil {
		return CatalogNewReleasesPage{}, 0, "", err
	}
	return result, nextOffset, session, nil
}

func v103ReleaseCalendarInt(raw json.RawMessage) (int, error) {
	value, err := v103WireString(raw)
	if err != nil {
		return 0, err
	}
	if value == "" {
		return 0, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, errors.New("value is not an integer")
	}
	return parsed, nil
}

func v103ReleaseCalendarInt64(raw json.RawMessage) (int64, error) {
	value, err := v103WireString(raw)
	if err != nil {
		return 0, err
	}
	if value == "" {
		return 0, nil
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, errors.New("value is not an integer")
	}
	return parsed, nil
}

// BuildCategoryFrontRequest builds the signed category-tab shell query.
func (p V103CatalogProtocol) BuildCategoryFrontRequest(profile DeviceProfile, categoryID string, now time.Time) (*http.Request, error) {
	categoryID = strings.TrimSpace(categoryID)
	if !validCatalogCategoryID(categoryID) || now.IsZero() {
		return nil, errors.New("category front request ID or timestamp is invalid")
	}
	pairs, err := v103DeviceQueryPairs(profile, p.DeviceType)
	if err != nil {
		return nil, err
	}
	pairs = append(pairs,
		[2]string{"category_id", categoryID},
		[2]string{"count", "20"},
		[2]string{"offset", "0"},
		[2]string{"user_is_login", "0"},
	)
	requestURL, err := p.buildURL(v103CategoryFrontPath, pairs, now)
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

// ParseCategoryFrontResponse returns the audience tabs advertised by the API.
func (p V103CatalogProtocol) ParseCategoryFrontResponse(statusCode int, body []byte) (CatalogCategories, error) {
	if statusCode < 200 || statusCode >= 300 {
		return CatalogCategories{}, fmt.Errorf("unexpected category-front HTTP status %d", statusCode)
	}
	var envelope struct {
		Code json.RawMessage `json:"code"`
		Data struct {
			Config struct {
				DefaultTab json.RawMessage `json:"default_tab"`
				Names      json.RawMessage `json:"tab_name_list"`
				Tabs       json.RawMessage `json:"tab_type_list"`
			} `json:"category_tab_config"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return CatalogCategories{}, fmt.Errorf("decode category-front response: %w", err)
	}
	code, err := v103WireString(envelope.Code)
	if err != nil || (code != "" && code != "0") {
		return CatalogCategories{}, fmt.Errorf("category front returned invalid service code %q", code)
	}
	defaultTab, err := v103CategoryInt(envelope.Data.Config.DefaultTab, 1000)
	if err != nil {
		return CatalogCategories{}, fmt.Errorf("decode category default tab: %w", err)
	}
	if err := v103RequireJSONArrayLimit(envelope.Data.Config.Tabs, maxCatalogCategoryTabs, "category tabs"); err != nil {
		return CatalogCategories{}, errors.New("category front returned too many tabs")
	}
	if err := v103RequireJSONArrayLimit(envelope.Data.Config.Names, maxCatalogCategoryTabs, "category tab names"); err != nil {
		return CatalogCategories{}, errors.New("category front returned too many tabs")
	}
	var tabs []json.RawMessage
	var names []string
	if len(envelope.Data.Config.Tabs) > 0 {
		if err := json.Unmarshal(envelope.Data.Config.Tabs, &tabs); err != nil {
			return CatalogCategories{}, fmt.Errorf("decode category tabs: %w", err)
		}
	}
	if len(envelope.Data.Config.Names) > 0 {
		if err := json.Unmarshal(envelope.Data.Config.Names, &names); err != nil {
			return CatalogCategories{}, fmt.Errorf("decode category tab names: %w", err)
		}
	}
	result := CatalogCategories{
		DefaultTab: int(defaultTab),
		Tabs:       make([]CatalogCategoryFilterOption, 0, len(tabs)),
	}
	for index, rawTab := range tabs {
		tab, err := v103WireString(rawTab)
		if err != nil || tab == "" || len(tab) > 16 {
			return CatalogCategories{}, fmt.Errorf("category tab %d has an invalid value", index+1)
		}
		name := ""
		if index < len(names) {
			name = names[index]
		}
		result.Tabs = append(result.Tabs, CatalogCategoryFilterOption{Name: name, Value: tab})
	}
	return result, nil
}

// BuildCategoryLandingRequest constructs one page query for the selected
// audience tab and the four observed category-filter groups.
func (p V103CatalogProtocol) BuildCategoryLandingRequest(profile DeviceProfile, categoryID, tab string, filters map[string]string, offset int, now time.Time) (*http.Request, error) {
	categoryID = strings.TrimSpace(categoryID)
	if !validCatalogCategoryID(categoryID) || offset < 0 || offset > maxCatalogCategoryOffset || now.IsZero() {
		return nil, errors.New("category landing request ID, offset or timestamp is invalid")
	}
	tab, err := normalizeCatalogCategoryTab(tab)
	if err != nil {
		return nil, err
	}
	normalizedFilters, err := normalizeCatalogCategoryFilters(filters)
	if err != nil {
		return nil, err
	}
	pairs, err := v103DeviceQueryPairs(profile, p.DeviceType)
	if err != nil {
		return nil, err
	}
	pairs = append(pairs, [2]string{"category_id", categoryID})
	if tab != "8" {
		pairs = append(pairs, [2]string{"query_gender", tab})
	}
	for _, key := range catalogCategoryFilterKeys {
		if value := normalizedFilters[key]; value != "" {
			pairs = append(pairs, [2]string{catalogCategoryFilterParams[key], value})
		}
	}
	pairs = append(pairs,
		[2]string{"count", "20"},
		[2]string{"offset", strconv.Itoa(offset)},
		[2]string{"user_is_login", "0"},
	)
	requestURL, err := p.buildURL(v103CategoryLandingPath, pairs, now)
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

// ParseCategoryLandingResponse parses filter metadata and category book rows.
// The service's next offset is returned separately for Core cursor construction.
func (p V103CatalogProtocol) ParseCategoryLandingResponse(statusCode int, body []byte) (CatalogCategoryLandingPage, int, error) {
	if statusCode < 200 || statusCode >= 300 {
		return CatalogCategoryLandingPage{}, 0, fmt.Errorf("unexpected category-landing HTTP status %d", statusCode)
	}
	var envelope struct {
		Code json.RawMessage `json:"code"`
		Data struct {
			Offset   json.RawMessage `json:"offset"`
			HasMore  bool            `json:"has_more"`
			Rule     json.RawMessage `json:"rule"`
			Books    json.RawMessage `json:"book_info"`
			Category struct {
				ID   json.RawMessage `json:"id"`
				Name string          `json:"name"`
				Desc string          `json:"description"`
			} `json:"category"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return CatalogCategoryLandingPage{}, 0, fmt.Errorf("decode category-landing response: %w", err)
	}
	code, err := v103WireString(envelope.Code)
	if err != nil || (code != "" && code != "0") {
		return CatalogCategoryLandingPage{}, 0, fmt.Errorf("category landing returned invalid service code %q", code)
	}
	offset, err := v103CategoryInt(envelope.Data.Offset, maxCatalogCategoryOffset)
	if err != nil {
		return CatalogCategoryLandingPage{}, 0, fmt.Errorf("decode category next offset: %w", err)
	}
	categoryID, err := v103WireString(envelope.Data.Category.ID)
	if err != nil {
		return CatalogCategoryLandingPage{}, 0, fmt.Errorf("decode category ID: %w", err)
	}
	result := CatalogCategoryLandingPage{
		CategoryID:   categoryID,
		CategoryName: strings.TrimSpace(envelope.Data.Category.Name),
		Description:  strings.TrimSpace(envelope.Data.Category.Desc),
		Filters:      []CatalogCategoryFilterGroup{},
		Items:        []CatalogCategoryBook{},
		HasMore:      envelope.Data.HasMore,
	}
	if err := v103RequireJSONArrayLimit(envelope.Data.Books, maxCatalogCategoryItems, "category books"); err != nil {
		return CatalogCategoryLandingPage{}, 0, errors.New("category landing returned too many books")
	}
	var books []struct {
		ID       json.RawMessage `json:"book_id"`
		Title    string          `json:"book_name"`
		Author   string          `json:"author"`
		Abstract string          `json:"abstract"`
		Cover    string          `json:"thumb_url"`
		Category string          `json:"category"`
		Words    json.RawMessage `json:"word_number"`
		Score    json.RawMessage `json:"score"`
	}
	if len(envelope.Data.Books) > 0 {
		if err := json.Unmarshal(envelope.Data.Books, &books); err != nil {
			return CatalogCategoryLandingPage{}, 0, fmt.Errorf("decode category books: %w", err)
		}
	}
	ruleText := strings.TrimSpace(string(envelope.Data.Rule))
	if ruleText != "" && ruleText != "null" {
		// Decode only the four supported rule fields. A dynamic map would
		// allocate one entry per untrusted key even though unknown rules are ignored.
		var rules struct {
			BookStatus  json.RawMessage `json:"book_status"`
			SortBy      json.RawMessage `json:"sort_by"`
			SubCategory json.RawMessage `json:"sub_category"`
			WordType    json.RawMessage `json:"word_type"`
		}
		if err := json.Unmarshal(envelope.Data.Rule, &rules); err != nil {
			return CatalogCategoryLandingPage{}, 0, fmt.Errorf("decode category filter rules: %w", err)
		}
		knownRules := [...]struct {
			key string
			raw json.RawMessage
		}{
			{key: "book_status", raw: rules.BookStatus},
			{key: "sort_by", raw: rules.SortBy},
			{key: "sub_category", raw: rules.SubCategory},
			{key: "word_type", raw: rules.WordType},
		}
		for _, rule := range knownRules {
			key, rawOptions := rule.key, rule.raw
			if len(rawOptions) == 0 {
				continue
			}
			if err := v103RequireJSONArrayLimit(rawOptions, maxCatalogCategoryFilterOptions, "category filter "+key); err != nil {
				return CatalogCategoryLandingPage{}, 0, fmt.Errorf("category filter %s exceeds its option limit", key)
			}
			var options []struct {
				Name  string          `json:"name"`
				Value json.RawMessage `json:"value"`
			}
			if len(rawOptions) > 0 {
				if err := json.Unmarshal(rawOptions, &options); err != nil {
					return CatalogCategoryLandingPage{}, 0, fmt.Errorf("decode category filter %s: %w", key, err)
				}
			}
			group := CatalogCategoryFilterGroup{Key: key, Options: []CatalogCategoryFilterOption{}}
			for index, option := range options {
				value, err := v103WireString(option.Value)
				if err != nil {
					return CatalogCategoryLandingPage{}, 0, fmt.Errorf("category filter %s option %d has an invalid value", key, index+1)
				}
				group.Options = append(group.Options, CatalogCategoryFilterOption{Name: option.Name, Value: value})
			}
			result.Filters = append(result.Filters, group)
		}
	}
	for index, book := range books {
		id, err := v103WireString(book.ID)
		if err != nil {
			return CatalogCategoryLandingPage{}, 0, fmt.Errorf("decode category book %d ID: %w", index+1, err)
		}
		words, err := v103CategoryInt(book.Words, 100000000000)
		if err != nil {
			return CatalogCategoryLandingPage{}, 0, fmt.Errorf("decode category book %d word count: %w", index+1, err)
		}
		score, err := v103WireString(book.Score)
		if err != nil {
			return CatalogCategoryLandingPage{}, 0, fmt.Errorf("decode category book %d score: %w", index+1, err)
		}
		result.Items = append(result.Items, CatalogCategoryBook{
			ID:          id,
			Title:       strings.TrimSpace(book.Title),
			Description: categoryOneLineText(book.Abstract),
			Author:      strings.TrimSpace(book.Author),
			CoverURL:    strings.TrimSpace(book.Cover),
			Category:    strings.TrimSpace(book.Category),
			Words:       words,
			Score:       strings.TrimSpace(score),
		})
	}
	return result, int(offset), nil
}

// v103RequireObjectListLimit preserves object-or-array collection shapes while
// checking array lengths before v103ObjectList expands them.
func v103RequireObjectListLimit(raw json.RawMessage, limit int, label string) error {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" || strings.HasPrefix(trimmed, "{") {
		return nil
	}
	if strings.HasPrefix(trimmed, "[") {
		return v103RequireJSONArrayLimit(raw, limit, label)
	}
	return fmt.Errorf("%s must be an object, array or null", label)
}
