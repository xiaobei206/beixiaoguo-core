package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	maxCatalogHotRows        = 20
	maxCatalogHotBoards      = 20
	maxCatalogHotTopics      = 20
	maxCatalogHotText        = 256
	maxCatalogHotTotalCells  = maxCatalogHotBoards * maxCatalogHotBoards
	maxCatalogHotTotalRows   = maxCatalogHotRows * maxCatalogHotBoards
	maxCatalogHotTotalTopics = maxCatalogHotTopics * maxCatalogHotBoards
	maxCatalogHotTotalInfo   = maxCatalogHotTopics * maxCatalogHotBoards
)

func validateCatalogHotSearch(result CatalogHotSearch) error {
	if len(result.Guesses) > maxCatalogHotRows || len(result.Boards) > maxCatalogHotBoards {
		return errors.New("hot-search result exceeds its item limit")
	}
	if err := validateCatalogHotItems(result.Guesses); err != nil {
		return fmt.Errorf("guess rows: %w", err)
	}
	for boardIndex, board := range result.Boards {
		if len(board.Name) > maxCatalogHotText || hasControlChars(board.Name) ||
			len(board.Items) > maxCatalogHotRows || len(board.Topics) > maxCatalogHotTopics {
			return fmt.Errorf("board %d has invalid metadata or exceeds its item limit", boardIndex+1)
		}
		if err := validateCatalogHotItems(board.Items); err != nil {
			return fmt.Errorf("board %d items: %w", boardIndex+1, err)
		}
		for topicIndex, topic := range board.Topics {
			values := []string{topic.ID, topic.Title, topic.Query, topic.Heat}
			for _, value := range values {
				if len(value) > maxCatalogHotText || hasControlChars(value) {
					return fmt.Errorf("board %d topic %d has invalid text", boardIndex+1, topicIndex+1)
				}
			}
		}
	}
	return nil
}

func validateCatalogHotItems(items []CatalogHotItem) error {
	if len(items) > maxCatalogHotRows {
		return errors.New("item count exceeds its limit")
	}
	for index, item := range items {
		if item.Position < 1 || item.Position > maxCatalogHotRows ||
			item.SeriesID == "" || len(item.SeriesID) > 128 || hasControlChars(item.SeriesID) ||
			item.Title == "" || len(item.Title) > maxCatalogHotText || hasControlChars(item.Title) ||
			len(item.CoverURL) > 2048 || hasControlChars(item.CoverURL) ||
			item.EpisodeCount < 0 || item.EpisodeCount > 100000 ||
			item.ContentType < 0 || item.ContentType > 10000 {
			return fmt.Errorf("item %d has invalid fields", index+1)
		}
		for _, value := range []string{item.SearchScore, item.Heat, item.Tag} {
			if len(value) > maxCatalogHotText || hasControlChars(value) {
				return fmt.Errorf("item %d has invalid display text", index+1)
			}
		}
		if item.CoverURL != "" {
			parsed, err := url.Parse(item.CoverURL)
			if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") ||
				parsed.Host == "" || parsed.User != nil {
				return fmt.Errorf("item %d has an invalid cover URL", index+1)
			}
		}
	}
	return nil
}

// ParseHotSearchResponse reads Lynx cells embedded in the search plan response.
// lynx_data may be either an inline JSON array or a string containing that array.
func (p V103CatalogProtocol) ParseHotSearchResponse(statusCode int, body []byte) (CatalogHotSearch, error) {
	if statusCode < 200 || statusCode >= 300 {
		return CatalogHotSearch{}, fmt.Errorf("unexpected hot-search HTTP status %d", statusCode)
	}
	if err := preflightHotSearchCollections(body); err != nil {
		return CatalogHotSearch{}, err
	}
	var envelope struct {
		Code json.RawMessage `json:"code"`
		Data []struct {
			LynxData json.RawMessage `json:"lynx_data"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return CatalogHotSearch{}, fmt.Errorf("decode hot-search response: %w", err)
	}
	code, err := v103WireString(envelope.Code)
	if err != nil {
		return CatalogHotSearch{}, fmt.Errorf("decode hot-search response code: %w", err)
	}
	if code != "" && code != "0" {
		return CatalogHotSearch{}, fmt.Errorf("hot-search service returned code %s", code)
	}
	if len(envelope.Data) > maxCatalogHotBoards {
		return CatalogHotSearch{}, errors.New("hot-search response has too many outer cells")
	}
	result := CatalogHotSearch{Guesses: []CatalogHotItem{}, Boards: []CatalogHotBoard{}}

	type hotRow struct {
		ID      json.RawMessage `json:"series_id"`
		Title   string          `json:"title"`
		Cover   string          `json:"cover"`
		Count   json.RawMessage `json:"episode_cnt"`
		Type    json.RawMessage `json:"content_type"`
		Tips    string          `json:"card_tips"`
		RecText string          `json:"rec_text"`
		Tag     struct {
			Text string `json:"text"`
		} `json:"tag_info"`
	}
	type hotTopic struct {
		ID    json.RawMessage `json:"topic_id"`
		Title string          `json:"title"`
		URL   string          `json:"url"`
		Info  []struct {
			Content string `json:"content"`
		} `json:"secondary_info_list"`
	}
	type hotCell struct {
		Name   string            `json:"cell_name"`
		Rows   []hotRow          `json:"video_data"`
		Topics []hotTopic        `json:"video_topic"`
		Boards []json.RawMessage `json:"cell_data"`
	}
	parseRows := func(rows []hotRow) ([]CatalogHotItem, error) {
		if len(rows) > maxCatalogHotRows {
			return nil, errors.New("hot-search row count exceeds its limit")
		}
		items := make([]CatalogHotItem, 0, len(rows))
		for _, row := range rows {
			id, err := v103WireString(row.ID)
			if err != nil {
				return nil, fmt.Errorf("decode hot-search work ID: %w", err)
			}
			if id == "" || id == "0" {
				continue
			}
			countText, err := v103WireString(row.Count)
			if err != nil {
				return nil, fmt.Errorf("decode episode count: %w", err)
			}
			count := 0
			if countText != "" {
				count, err = strconv.Atoi(countText)
				if err != nil || count < 0 || count > 100000 {
					return nil, errors.New("hot-search episode count is invalid")
				}
			}
			typeText, err := v103WireString(row.Type)
			if err != nil {
				return nil, fmt.Errorf("decode content type: %w", err)
			}
			contentType := 0
			if typeText != "" {
				contentType, err = strconv.Atoi(typeText)
				if err != nil || contentType < 0 || contentType > 10000 {
					return nil, errors.New("hot-search content type is invalid")
				}
			}
			items = append(items, CatalogHotItem{
				Position: len(items) + 1, SeriesID: id, Title: row.Title, CoverURL: row.Cover,
				EpisodeCount: count, ContentType: contentType, SearchScore: row.Tips,
				Heat: row.RecText, Tag: row.Tag.Text,
			})
		}
		return items, nil
	}
	parseTopics := func(topics []hotTopic) ([]CatalogHotTopic, error) {
		if len(topics) > maxCatalogHotTopics {
			return nil, errors.New("hot-search topic count exceeds its limit")
		}
		items := make([]CatalogHotTopic, 0, len(topics))
		for _, topic := range topics {
			id, err := v103WireString(topic.ID)
			if err != nil {
				return nil, fmt.Errorf("decode hot-topic ID: %w", err)
			}
			query := ""
			if strings.TrimSpace(topic.URL) != "" {
				parsed, parseErr := url.Parse(topic.URL)
				if parseErr == nil {
					query = parsed.Query().Get("directQueryWord")
				}
			}
			heat := ""
			if len(topic.Info) > 0 {
				heat = topic.Info[0].Content
			}
			if id == "" && strings.TrimSpace(topic.Title) == "" {
				continue
			}
			items = append(items, CatalogHotTopic{ID: id, Title: topic.Title, Query: query, Heat: heat})
		}
		return items, nil
	}

	for outerIndex, outer := range envelope.Data {
		raw := bytes.TrimSpace(outer.LynxData)
		if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
			continue
		}
		if raw[0] == '"' {
			var encoded string
			if err := json.Unmarshal(raw, &encoded); err != nil {
				return CatalogHotSearch{}, fmt.Errorf("decode Lynx cell %d string: %w", outerIndex+1, err)
			}
			raw = bytes.TrimSpace([]byte(encoded))
		}
		var cells []hotCell
		if err := json.Unmarshal(raw, &cells); err != nil {
			return CatalogHotSearch{}, fmt.Errorf("decode Lynx cell %d: %w", outerIndex+1, err)
		}
		if len(cells) > maxCatalogHotBoards {
			return CatalogHotSearch{}, errors.New("hot-search Lynx cell count exceeds its limit")
		}
		for _, cell := range cells {
			guesses, err := parseRows(cell.Rows)
			if err != nil {
				return CatalogHotSearch{}, err
			}
			if len(guesses) > 0 && len(result.Guesses) == 0 {
				result.Guesses = guesses
			}
			if len(cell.Boards) > maxCatalogHotBoards {
				return CatalogHotSearch{}, errors.New("hot-search board count exceeds its limit")
			}
			for _, rawBoard := range cell.Boards {
				var boardCell hotCell
				if err := json.Unmarshal(rawBoard, &boardCell); err != nil {
					return CatalogHotSearch{}, fmt.Errorf("decode hot-search board: %w", err)
				}
				items, err := parseRows(boardCell.Rows)
				if err != nil {
					return CatalogHotSearch{}, err
				}
				topics, err := parseTopics(boardCell.Topics)
				if err != nil {
					return CatalogHotSearch{}, err
				}
				if len(items) == 0 && len(topics) == 0 {
					continue
				}
				result.Boards = append(result.Boards, CatalogHotBoard{Name: boardCell.Name, Items: items, Topics: topics})
				if len(result.Boards) > maxCatalogHotBoards {
					return CatalogHotSearch{}, errors.New("hot-search board count exceeds its limit")
				}
			}
		}
	}
	return result, nil
}

// BuildHotSearchRequest creates the ordered signed request for the search landing page.
func (p V103CatalogProtocol) BuildHotSearchRequest(profile DeviceProfile, now time.Time) (*http.Request, error) {
	pairs, err := v103DeviceQueryPairs(profile, p.DeviceType)
	if err != nil {
		return nil, err
	}
	pairs = append(pairs,
		[2]string{"user_is_login", "0"},
		[2]string{"bookstore_tab", "16"},
		[2]string{"bookstore_tab_type", "16"},
		[2]string{"scene", "10"},
		[2]string{"limit", "0"},
		[2]string{"tab_name", "feed"},
		[2]string{"from", "search_input_page"},
		[2]string{"query_history_removed", "false"},
		[2]string{"offset", "0"},
		[2]string{"search_middle_page_version", "4"},
		[2]string{"search_source", "1"},
		[2]string{"new_search_middle_page", "true"},
		[2]string{"hot_word_exchange", "false"},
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

// preflightHotSearchCollections bounds every nested hot-search collection before
// typed decoding can allocate its row slices. The same per-collection limits
// used by the parser are applied to outer Lynx cells, board cells, rows,
// topics, and topic secondary text.
type hotSearchPreflightBudget struct {
	cells     int
	rows      int
	topics    int
	secondary int
	boards    int
}

func (b *hotSearchPreflightBudget) add(current *int, count, limit int, name string) error {
	if count > limit-*current {
		return fmt.Errorf("hot-search aggregate %s count exceeds its limit", name)
	}
	*current += count
	return nil
}

func preflightHotSearchCollections(body []byte) error {
	budget := &hotSearchPreflightBudget{}
	check := func(raw json.RawMessage, limit int, name string) ([]json.RawMessage, error) {
		raw = bytes.TrimSpace(raw)
		if err := v103RequireJSONArrayLimit(raw, limit, "hot-search "+name); err != nil {
			return nil, fmt.Errorf("hot-search %s count exceeds its limit: %w", name, err)
		}
		if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
			return nil, nil
		}
		var rows []json.RawMessage
		if err := json.Unmarshal(raw, &rows); err != nil {
			return nil, fmt.Errorf("decode hot-search %s: %w", name, err)
		}
		return rows, nil
	}
	var envelope struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return fmt.Errorf("decode hot-search collection envelope: %w", err)
	}
	outerCells, err := check(envelope.Data, maxCatalogHotBoards, "outer cells")
	if err != nil {
		return err
	}
	for outerIndex, rawOuter := range outerCells {
		var outer struct {
			Lynx json.RawMessage `json:"lynx_data"`
		}
		if err := json.Unmarshal(rawOuter, &outer); err != nil {
			return fmt.Errorf("decode hot-search outer cell %d: %w", outerIndex+1, err)
		}
		lynx := bytes.TrimSpace(outer.Lynx)
		if len(lynx) == 0 || bytes.Equal(lynx, []byte("null")) {
			continue
		}
		if lynx[0] == '"' {
			var encoded string
			if err := json.Unmarshal(lynx, &encoded); err != nil {
				return fmt.Errorf("decode hot-search Lynx cell %d string: %w", outerIndex+1, err)
			}
			lynx = bytes.TrimSpace([]byte(encoded))
		}
		cells, err := check(lynx, maxCatalogHotBoards, "Lynx cells")
		if err != nil {
			return err
		}
		if err := budget.add(&budget.cells, len(cells), maxCatalogHotTotalCells, "cell"); err != nil {
			return err
		}
		for cellIndex, rawCell := range cells {
			if err := preflightHotSearchCell(rawCell, check, budget, 0); err != nil {
				return fmt.Errorf("hot-search cell %d: %w", cellIndex+1, err)
			}
		}
	}
	return nil
}

func preflightHotSearchCell(raw json.RawMessage, check func(json.RawMessage, int, string) ([]json.RawMessage, error), budget *hotSearchPreflightBudget, depth int) error {
	var cell struct {
		Rows   json.RawMessage `json:"video_data"`
		Topics json.RawMessage `json:"video_topic"`
		Boards json.RawMessage `json:"cell_data"`
	}
	if err := json.Unmarshal(raw, &cell); err != nil {
		return err
	}
	rows, err := check(cell.Rows, maxCatalogHotRows, "video rows")
	if err != nil {
		return err
	}
	if err := budget.add(&budget.rows, len(rows), maxCatalogHotTotalRows, "video row"); err != nil {
		return err
	}
	topics, err := check(cell.Topics, maxCatalogHotTopics, "topics")
	if err != nil {
		return err
	}
	if err := budget.add(&budget.topics, len(topics), maxCatalogHotTotalTopics, "topic"); err != nil {
		return err
	}
	boards, err := check(cell.Boards, maxCatalogHotBoards, "board cells")
	if err != nil {
		return err
	}
	if err := budget.add(&budget.boards, len(boards), maxCatalogHotBoards, "board cell"); err != nil {
		return err
	}
	if depth >= 1 && len(boards) > 0 {
		return errors.New("hot-search board nesting exceeds its limit")
	}
	for topicIndex, rawTopic := range topics {
		var topic struct {
			Secondary json.RawMessage `json:"secondary_info_list"`
		}
		if err := json.Unmarshal(rawTopic, &topic); err != nil {
			return fmt.Errorf("decode topic %d: %w", topicIndex+1, err)
		}
		secondary, err := check(topic.Secondary, maxCatalogHotTopics, "topic secondary info")
		if err != nil {
			return err
		}
		if err := budget.add(&budget.secondary, len(secondary), maxCatalogHotTotalInfo, "topic secondary info"); err != nil {
			return err
		}
	}
	for boardIndex, rawBoard := range boards {
		if err := preflightHotSearchCell(rawBoard, check, budget, depth+1); err != nil {
			return fmt.Errorf("board cell %d: %w", boardIndex+1, err)
		}
	}
	return nil
}
