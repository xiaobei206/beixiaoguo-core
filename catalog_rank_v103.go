package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	v103DefaultRankCellID  = "7224069876808155173"
	maxV103RankGroupsDepth = 24
	maxV103RankGroupsNodes = 65536
)

// V103CatalogProtocol implements the legacy bookmall classic ranking surfaces.
var _ CatalogRankingProtocol = V103CatalogProtocol{}

func (p V103CatalogProtocol) BuildRankGroupsRequest(profile DeviceProfile, now time.Time) (*http.Request, error) {
	channel, err := p.ResolveDiscoverChannel("经典")
	if err != nil {
		return nil, err
	}
	return p.BuildDiscoverTabRequest(profile, channel, now)
}

func (p V103CatalogProtocol) ParseRankGroupsResponse(statusCode int, body []byte) ([]CatalogRankGroup, error) {
	if statusCode < 200 || statusCode >= 300 {
		return nil, fmt.Errorf("unexpected rank-groups HTTP status %d", statusCode)
	}
	var envelope struct {
		Code json.RawMessage `json:"code"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, fmt.Errorf("decode rank-groups response: %w", err)
	}
	code, err := v103WireString(envelope.Code)
	if err != nil || (code != "" && code != "0") {
		return nil, fmt.Errorf("rank groups returned invalid service code %q", code)
	}
	if err := preflightV103RankGroupsTree(body); err != nil {
		return nil, err
	}
	groups := make([]CatalogRankGroup, 0, 8)
	seen := make(map[string]struct{})
	if err := extractV103RankGroups(body, seen, &groups); err != nil {
		return nil, err
	}
	return groups, nil
}

// preflightV103RankGroupsTree enforces the same depth/node limits before
// decoding the response into an interface tree. This prevents a bounded walk
// from allocating an arbitrarily wide tree before its limits are checked.
func preflightV103RankGroupsTree(body []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(body))
	nodes := 0
	var walk func(int) error
	walk = func(depth int) error {
		if depth > maxV103RankGroupsDepth {
			return errors.New("rank-groups response nesting exceeds its limit")
		}
		token, err := decoder.Token()
		if err != nil {
			return fmt.Errorf("decode rank-groups tree: %w", err)
		}
		nodes++
		if nodes > maxV103RankGroupsNodes {
			return errors.New("rank-groups response exceeds its node limit")
		}
		delim, ok := token.(json.Delim)
		if !ok || (delim != '{' && delim != '[') {
			return nil
		}
		for decoder.More() {
			if delim == '{' {
				if _, err := decoder.Token(); err != nil {
					return fmt.Errorf("decode rank-groups object key: %w", err)
				}
			}
			if err := walk(depth + 1); err != nil {
				return err
			}
		}
		if _, err := decoder.Token(); err != nil {
			return fmt.Errorf("close rank-groups container: %w", err)
		}
		return nil
	}
	if err := walk(0); err != nil {
		return err
	}
	if _, err := decoder.Token(); err != io.EOF {
		if err == nil {
			return errors.New("rank-groups response contains trailing JSON")
		}
		return fmt.Errorf("check rank-groups trailing data: %w", err)
	}
	return nil
}

// extractV103RankGroups streams the bookmall response and decodes only the
// rank category subtree. Unrelated preloaded books are never materialized as an
// interface{} tree.
func extractV103RankGroups(body []byte, seen map[string]struct{}, groups *[]CatalogRankGroup) error {
	decoder := json.NewDecoder(bytes.NewReader(body))
	var walk func(int) error
	walk = func(depth int) error {
		if depth > maxV103RankGroupsDepth {
			return errors.New("rank-groups response nesting exceeds its limit")
		}
		token, err := decoder.Token()
		if err != nil {
			return fmt.Errorf("decode rank-groups tree: %w", err)
		}
		delim, ok := token.(json.Delim)
		if !ok || (delim != '{' && delim != '[') {
			return nil
		}
		for decoder.More() {
			if delim == '{' {
				keyToken, err := decoder.Token()
				if err != nil {
					return fmt.Errorf("decode rank-groups object key: %w", err)
				}
				key, ok := keyToken.(string)
				if !ok {
					return errors.New("rank-groups object key is not a string")
				}
				if key == "rank_with_category_data" {
					var raw json.RawMessage
					if err := decoder.Decode(&raw); err != nil {
						return fmt.Errorf("decode rank_with_category_data: %w", err)
					}
					if err := appendV103RankGroupsFromCategory(raw, seen, groups); err != nil {
						return err
					}
					continue
				}
			}
			if err := walk(depth + 1); err != nil {
				return err
			}
		}
		if _, err := decoder.Token(); err != nil {
			return fmt.Errorf("close rank-groups container: %w", err)
		}
		return nil
	}
	return walk(0)
}

func appendV103RankGroupsFromCategory(raw json.RawMessage, seen map[string]struct{}, groups *[]CatalogRankGroup) error {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || raw[0] != '{' || len(*groups) >= maxCatalogRankItems {
		return nil
	}
	var category struct {
		List json.RawMessage `json:"rank_algo_list"`
	}
	if err := json.Unmarshal(raw, &category); err != nil {
		return nil
	}
	listRaw := bytes.TrimSpace(category.List)
	if len(listRaw) == 0 || listRaw[0] != '[' {
		return nil
	}
	if err := v103RequireJSONArrayLimit(listRaw, maxCatalogRankItems, "rank algo list"); err != nil {
		return err
	}
	var rows []struct {
		ID   json.RawMessage `json:"rank_algo"`
		Name json.RawMessage `json:"rank_name"`
	}
	if err := json.Unmarshal(listRaw, &rows); err != nil {
		return nil
	}
	for _, row := range rows {
		id, idErr := v103WireString(row.ID)
		nameRaw, nameErr := v103WireString(row.Name)
		if idErr != nil || nameErr != nil {
			continue
		}
		name := strings.TrimSpace(nameRaw)
		if id == "" || name == "" || len(id) > 32 || hasControlChars(id) || len(name) > 64 || hasControlChars(name) {
			continue
		}
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		*groups = append(*groups, CatalogRankGroup{ID: id, Name: name})
		if len(*groups) >= maxCatalogRankItems {
			break
		}
	}
	return nil
}

func (p V103CatalogProtocol) BuildRankRowsRequest(profile DeviceProfile, cellID string, offset int, now time.Time) (*http.Request, error) {
	if strings.TrimSpace(cellID) == "" {
		cellID = v103DefaultRankCellID
	}
	if !validV103SeriesID(cellID) || offset < 0 || offset > maxCatalogRankOffset {
		return nil, errors.New("rank cell ID or offset is invalid")
	}
	if now.IsZero() {
		return nil, errors.New("rank request timestamp is required")
	}
	pairs, err := v103DeviceQueryPairs(profile, p.DeviceType)
	if err != nil {
		return nil, err
	}
	pairs = append(pairs,
		[2]string{"cell_id", cellID},
		[2]string{"show_type", "169"},
		[2]string{"offset", strconv.Itoa(offset)},
		[2]string{"limit", "20"},
		[2]string{"change_type", "1"},
		[2]string{"tab_type", "11"},
		[2]string{"client_req_type", "3"},
		[2]string{"user_is_login", "0"},
	)
	requestURL, err := p.buildURL(v103DiscoverCellChangePath, pairs, now)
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

func (p V103CatalogProtocol) ParseRankRowsResponse(statusCode int, body []byte, currentOffset int) (CatalogRankPage, error) {
	if statusCode < 200 || statusCode >= 300 {
		return CatalogRankPage{}, fmt.Errorf("unexpected rank-rows HTTP status %d", statusCode)
	}
	if currentOffset < 0 || currentOffset > maxCatalogRankOffset {
		return CatalogRankPage{}, errors.New("rank offset is invalid")
	}
	var envelope struct {
		Code json.RawMessage `json:"code"`
		Data struct {
			HasMore    bool            `json:"has_more"`
			NextOffset json.RawMessage `json:"next_offset"`
			CellView   json.RawMessage `json:"cell_view"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return CatalogRankPage{}, fmt.Errorf("decode rank-rows response: %w", err)
	}
	code, err := v103WireString(envelope.Code)
	if err != nil || (code != "" && code != "0") {
		return CatalogRankPage{}, fmt.Errorf("rank rows returned invalid service code %q", code)
	}
	var view struct {
		BookData json.RawMessage `json:"book_data"`
	}
	if len(envelope.Data.CellView) > 0 {
		if err := json.Unmarshal(envelope.Data.CellView, &view); err != nil {
			return CatalogRankPage{}, fmt.Errorf("decode rank cell view: %w", err)
		}
	}
	if err := v103RequireObjectListLimit(view.BookData, maxCatalogAuxiliaryItems, "ranking book rows"); err != nil {
		return CatalogRankPage{}, err
	}
	rows, err := v103ObjectList(view.BookData)
	if err != nil {
		return CatalogRankPage{}, fmt.Errorf("decode ranking book rows: %w", err)
	}
	items := make([]CatalogRankItem, 0, len(rows))
	for _, row := range rows {
		var wire struct {
			ID        json.RawMessage `json:"book_id"`
			Title     string          `json:"book_name"`
			Author    string          `json:"author"`
			Cover     string          `json:"thumb_url"`
			Score     json.RawMessage `json:"rank_score"`
			Recommend json.RawMessage `json:"recommend_info"`
		}
		if err := json.Unmarshal(row, &wire); err != nil {
			return CatalogRankPage{}, fmt.Errorf("decode ranking book row: %w", err)
		}
		id, err := v103WireString(wire.ID)
		if err != nil {
			return CatalogRankPage{}, fmt.Errorf("decode ranking book ID: %w", err)
		}
		title := strings.TrimSpace(wire.Title)
		if id == "" || title == "" {
			continue
		}
		score, err := v103WireString(wire.Score)
		if err != nil {
			return CatalogRankPage{}, errors.New("ranking book row contains an invalid score")
		}
		if hasControlChars(id) || len(id) > 64 || len(title) > 512 || hasControlChars(title) ||
			len(wire.Author) > 256 || hasControlChars(wire.Author) || len(wire.Cover) > 4096 || hasControlChars(wire.Cover) ||
			len(score) > 128 || hasControlChars(score) {
			return CatalogRankPage{}, errors.New("ranking book row contains an invalid field")
		}
		rank := v103RankFromRecommendation(wire.Recommend)
		items = append(items, CatalogRankItem{
			ID: id, Title: title, Author: strings.TrimSpace(wire.Author),
			CoverURL: wire.Cover, Rank: rank, RankScore: score,
		})
		if len(items) > maxCatalogRankItems {
			return CatalogRankPage{}, errors.New("rank-rows response exceeds its item limit")
		}
	}
	nextOffset := bytes.TrimSpace(envelope.Data.NextOffset)
	nextOffsetMissing := len(nextOffset) == 0 || bytes.Equal(nextOffset, []byte("null"))
	next := 0
	if !nextOffsetMissing {
		next, err = v103DiscoverWireInt(envelope.Data.NextOffset)
		if err != nil || next < 0 || next > maxCatalogRankOffset {
			return CatalogRankPage{}, errors.New("rank next offset is invalid")
		}
	}
	if envelope.Data.HasMore {
		if len(items) == 0 {
			return CatalogRankPage{}, errors.New("rank-rows next offset is not advancing")
		}
		if nextOffsetMissing {
			if len(rows) > maxCatalogRankOffset-currentOffset {
				return CatalogRankPage{}, errors.New("derived rank next offset exceeds its limit")
			}
			next = currentOffset + len(rows)
		}
		if next <= currentOffset || next > maxCatalogRankOffset {
			return CatalogRankPage{}, errors.New("rank-rows next offset is not advancing")
		}
	}
	if !envelope.Data.HasMore {
		next = 0
	}
	return CatalogRankPage{Items: items, HasMore: envelope.Data.HasMore, NextOffset: next}, nil
}

func v103RankFromRecommendation(raw json.RawMessage) int {
	if len(raw) == 0 || string(raw) == "null" {
		return 0
	}
	value := raw
	var encoded string
	if json.Unmarshal(raw, &encoded) == nil && encoded != "" {
		value = json.RawMessage(encoded)
	}
	var info struct {
		Rank json.RawMessage `json:"rank"`
	}
	if json.Unmarshal(value, &info) != nil {
		return 0
	}
	rank, err := v103DiscoverWireInt(info.Rank)
	if err != nil || rank < 1 || rank > 100000 {
		return 0
	}
	return rank
}
