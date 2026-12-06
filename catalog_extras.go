package core

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// CatalogSuggestion is one structured search suggestion. Keyword is the value
// intended for submission; it may be a text query or a numeric content ID.
type CatalogSuggestion struct {
	Text    string `json:"text"`
	Keyword string `json:"keyword"`
	Kind    int    `json:"kind,omitempty"`
}

// CatalogHotSearch is the public search landing page before a query is entered.
type CatalogHotSearch struct {
	Guesses []CatalogHotItem  `json:"guesses"`
	Boards  []CatalogHotBoard `json:"boards"`
}

// CatalogHotBoard separates work rows from hot-topic rows.
type CatalogHotBoard struct {
	Name   string            `json:"name"`
	Items  []CatalogHotItem  `json:"items"`
	Topics []CatalogHotTopic `json:"topics"`
}

// CatalogHotItem is one ranked public work row.
type CatalogHotItem struct {
	Position     int    `json:"position"`
	SeriesID     string `json:"series_id"`
	Title        string `json:"title"`
	CoverURL     string `json:"cover_url,omitempty"`
	EpisodeCount int    `json:"episode_count,omitempty"`
	ContentType  int    `json:"content_type,omitempty"`
	SearchScore  string `json:"search_score,omitempty"`
	Heat         string `json:"heat,omitempty"`
	Tag          string `json:"tag,omitempty"`
}

// CatalogHotTopic is one topic row in a hot-topic board.
type CatalogHotTopic struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Query string `json:"query,omitempty"`
	Heat  string `json:"heat,omitempty"`
}

// CatalogExtrasProtocol supplies auxiliary search surfaces. Its methods only
// build requests or parse bounded bodies; lifecycle, signing, transport and
// resource policy stay in Client.
type CatalogExtrasProtocol interface {
	BuildSearchSuggestionsRequest(profile DeviceProfile, prefix string, now time.Time) (*http.Request, error)
	ParseSearchSuggestionsResponse(statusCode int, body []byte) ([]CatalogSuggestion, error)
	BuildSearchCuesRequest(profile DeviceProfile, now time.Time) (*http.Request, error)
	ParseSearchCuesResponse(statusCode int, body []byte) ([]string, error)
	BuildHotSearchRequest(profile DeviceProfile, now time.Time) (*http.Request, error)
	ParseHotSearchResponse(statusCode int, body []byte) (CatalogHotSearch, error)
	BuildShortRankRequest(profile DeviceProfile, content, board string, offset int, seen []string, session string, now time.Time) (*http.Request, error)
	ParseShortRankResponse(statusCode int, body []byte) (CatalogShortRankResponse, error)
	BuildNewReleasesRequest(profile DeviceProfile, date string, offset int, session string, now time.Time) (*http.Request, error)
	ParseNewReleasesResponse(statusCode int, body []byte) (CatalogNewReleasesPage, int, string, error)
	BuildCategoryFrontRequest(profile DeviceProfile, categoryID string, now time.Time) (*http.Request, error)
	ParseCategoryFrontResponse(statusCode int, body []byte) (CatalogCategories, error)
	BuildCategoryLandingRequest(profile DeviceProfile, categoryID, tab string, filters map[string]string, offset int, now time.Time) (*http.Request, error)
	ParseCategoryLandingResponse(statusCode int, body []byte) (CatalogCategoryLandingPage, int, error)
}

// SearchSuggestions returns the structured suggestions shown while typing.
// The returned list is bounded and normalized but keeps the service order.
func (c *Client) SearchSuggestions(ctx context.Context, prefix string) ([]CatalogSuggestion, error) {
	var result []CatalogSuggestion
	err := c.withDeviceRecoveryOperationBudgetLimit(ctx, "catalog.suggestions", c.requestBudgetLimit, func(operationCtx context.Context) error {
		var innerErr error
		result, innerErr = c.searchSuggestions(operationCtx, prefix)
		return innerErr
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *Client) searchSuggestions(ctx context.Context, prefix string) ([]CatalogSuggestion, error) {
	if c == nil || ctx == nil {
		return nil, newCoreError(CodeInvalidArgument, "catalog.suggestions", errors.New("client and context are required"))
	}
	prefix = strings.TrimSpace(prefix)
	if prefix == "" || len(prefix) > 128 || hasControlChars(prefix) {
		return nil, newCoreError(CodeInvalidArgument, "catalog.suggestions", errors.New("search prefix is empty or invalid"))
	}
	if c.catalogExtrasProtocol == nil {
		return nil, newCoreError(CodeProtocolUnavailable, "catalog.suggestions", nil)
	}

	body, err := c.fetchCatalogExtrasGET(ctx, "catalog.suggestions", func(profile DeviceProfile, now time.Time) (*http.Request, error) {
		return c.catalogExtrasProtocol.BuildSearchSuggestionsRequest(profile, prefix, now)
	})
	if err != nil {
		return nil, err
	}
	items, err := c.catalogExtrasProtocol.ParseSearchSuggestionsResponse(http.StatusOK, body)
	if err != nil {
		return nil, newCoreError(CodeProtocol, "catalog.suggestions.parse", err)
	}
	if len(items) > maxCatalogAuxiliaryItems {
		return nil, newCoreError(CodeProtocol, "catalog.suggestions.parse", errors.New("suggestion response exceeds its item limit"))
	}

	result := make([]CatalogSuggestion, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for index, item := range items {
		item.Text = strings.TrimSpace(item.Text)
		item.Keyword = strings.TrimSpace(item.Keyword)
		if item.Text == "" || len(item.Text) > maxCatalogSuggestionTextBytes || hasControlChars(item.Text) {
			return nil, newCoreError(CodeProtocol, "catalog.suggestions.parse", fmt.Errorf("suggestion %d has invalid text", index+1))
		}
		if item.Keyword == "" {
			item.Keyword = item.Text
		}
		if len(item.Keyword) > maxCatalogSuggestionKeywordBytes || hasControlChars(item.Keyword) {
			return nil, newCoreError(CodeProtocol, "catalog.suggestions.parse", fmt.Errorf("suggestion %d has an invalid keyword", index+1))
		}
		key := item.Text + "\x00" + item.Keyword
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, item)
	}
	if result == nil {
		result = []CatalogSuggestion{}
	}
	return result, nil
}

// HotSearch loads the public search landing page with guesses and ranking boards.
func (c *Client) HotSearch(ctx context.Context) (CatalogHotSearch, error) {
	var result CatalogHotSearch
	err := c.withDeviceRecoveryOperationBudgetLimit(ctx, "catalog.hot_search", c.requestBudgetLimit, func(operationCtx context.Context) error {
		var innerErr error
		result, innerErr = c.hotSearch(operationCtx)
		return innerErr
	})
	if err != nil {
		return CatalogHotSearch{}, err
	}
	return result, nil
}

func (c *Client) hotSearch(ctx context.Context) (CatalogHotSearch, error) {
	if c == nil || ctx == nil {
		return CatalogHotSearch{}, newCoreError(CodeInvalidArgument, "catalog.hot_search", errors.New("client and context are required"))
	}
	if c.catalogExtrasProtocol == nil {
		return CatalogHotSearch{}, newCoreError(CodeProtocolUnavailable, "catalog.hot_search", nil)
	}
	body, err := c.fetchCatalogExtrasGET(ctx, "catalog.hot_search", func(profile DeviceProfile, now time.Time) (*http.Request, error) {
		return c.catalogExtrasProtocol.BuildHotSearchRequest(profile, now)
	})
	if err != nil {
		return CatalogHotSearch{}, err
	}
	result, err := c.catalogExtrasProtocol.ParseHotSearchResponse(http.StatusOK, body)
	if err != nil {
		return CatalogHotSearch{}, newCoreError(CodeProtocol, "catalog.hot_search.parse", err)
	}
	if err := validateCatalogHotSearch(result); err != nil {
		return CatalogHotSearch{}, newCoreError(CodeProtocol, "catalog.hot_search.validate", err)
	}
	if result.Guesses == nil {
		result.Guesses = []CatalogHotItem{}
	}
	if result.Boards == nil {
		result.Boards = []CatalogHotBoard{}
	}
	return result, nil
}

// SearchCues returns rotating prompt labels displayed in the search box.
// These are prompts such as "书名" or "主角", not a hot-search ranking.
func (c *Client) SearchCues(ctx context.Context) ([]string, error) {
	var result []string
	err := c.withDeviceRecoveryOperationBudgetLimit(ctx, "catalog.search_cues", c.requestBudgetLimit, func(operationCtx context.Context) error {
		var innerErr error
		result, innerErr = c.searchCues(operationCtx)
		return innerErr
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *Client) searchCues(ctx context.Context) ([]string, error) {
	if c == nil || ctx == nil {
		return nil, newCoreError(CodeInvalidArgument, "catalog.search_cues", errors.New("client and context are required"))
	}
	if c.catalogExtrasProtocol == nil {
		return nil, newCoreError(CodeProtocolUnavailable, "catalog.search_cues", nil)
	}
	body, err := c.fetchCatalogExtrasGET(ctx, "catalog.search_cues", func(profile DeviceProfile, now time.Time) (*http.Request, error) {
		return c.catalogExtrasProtocol.BuildSearchCuesRequest(profile, now)
	})
	if err != nil {
		return nil, err
	}
	items, err := c.catalogExtrasProtocol.ParseSearchCuesResponse(http.StatusOK, body)
	if err != nil {
		return nil, newCoreError(CodeProtocol, "catalog.search_cues.parse", err)
	}
	if len(items) > maxCatalogAuxiliaryItems {
		return nil, newCoreError(CodeProtocol, "catalog.search_cues.parse", errors.New("search cue response exceeds its item limit"))
	}

	result := make([]string, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for index, item := range items {
		item = strings.TrimSpace(item)
		if item == "" || len(item) > maxCatalogCueTextBytes || hasControlChars(item) {
			return nil, newCoreError(CodeProtocol, "catalog.search_cues.parse", fmt.Errorf("search cue %d has invalid text", index+1))
		}
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		result = append(result, item)
	}
	if result == nil {
		result = []string{}
	}
	return result, nil
}

const (
	maxCatalogAuxiliaryItems         = 20
	maxCatalogSuggestionTextBytes    = 160
	maxCatalogSuggestionKeywordBytes = 128
	maxCatalogCueTextBytes           = 128
)

// fetchCatalogExtrasGET routes auxiliary reads through the same registered-
// device lifecycle, signer, redirect policy, operation budget, concurrency
// limit, timeout and response-size limit as the primary catalog.
func (c *Client) fetchCatalogExtrasGET(ctx context.Context, operation string, build func(DeviceProfile, time.Time) (*http.Request, error)) ([]byte, error) {
	if c.signer == nil {
		return nil, newCoreError(CodeSignerUnavailable, operation, nil)
	}
	var body []byte
	err := c.withOperationBudget(ctx, func(budgeted context.Context) error {
		profile, err := c.ensureActiveDevice(budgeted)
		if err != nil {
			return err
		}
		request, buildErr := build(profile, c.clock())
		defer closeRequestBody(request)
		if buildErr != nil {
			return newCoreError(CodeProtocol, operation+".build", buildErr)
		}
		if err := validateBuiltRequest(request, http.MethodGet); err != nil {
			return newCoreError(CodeProtocol, operation+".build", err)
		}
		signed, err := c.signRequest(budgeted, request, profile)
		if err != nil {
			return err
		}
		response, err := c.doWithPolicy(budgeted, signed, requestPolicy{signed: true})
		if err != nil {
			return err
		}
		responseBody, err := readAndCloseResponse(response)
		if err != nil {
			return err
		}
		if response.StatusCode < 200 || response.StatusCode >= 300 {
			return newCoreError(CodeHTTPStatus, operation, fmt.Errorf("catalog request returned HTTP %d", response.StatusCode))
		}
		body = responseBody
		return nil
	})
	if err != nil {
		return nil, err
	}
	return body, nil
}
