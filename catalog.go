package core

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// CatalogSearchOptions describes one bounded search page.
type CatalogSearchOptions struct {
	Query    string
	Cursor   string
	PageSize int
	// Filters narrows the short-play search tab with upstream selected_items values.
	// Repeated values are removed in first-seen order; unknown values are rejected.
	Filters []string
}

const maxCatalogSearchFilterInputs = 16

const (
	catalogSearchFilterShortPlay = "content_type_short_play"
	catalogSearchFilterComic     = "content_type_dynamic_comic"
	catalogSearchFilterAIComic   = "content_type_ai_dynamic_comic"
	catalogSearchFilterFilm      = "content_type_long_video"
	catalogSearchFilterUnwatched = "search_range_unread"
)

// normalizeCatalogSearchFilters validates the upstream allowlist and preserves
// first-seen order when the same filter is supplied more than once.
func normalizeCatalogSearchFilters(filters []string) (string, error) {
	if len(filters) > maxCatalogSearchFilterInputs {
		return "", errors.New("too many catalog search filters")
	}
	allowed := map[string]struct{}{
		catalogSearchFilterShortPlay: {},
		catalogSearchFilterComic:     {},
		catalogSearchFilterAIComic:   {},
		catalogSearchFilterFilm:      {},
		catalogSearchFilterUnwatched: {},
	}
	seen := make(map[string]struct{}, len(filters))
	selected := make([]string, 0, len(filters))
	for _, filter := range filters {
		if _, ok := allowed[filter]; !ok {
			return "", fmt.Errorf("unknown catalog search filter %q", filter)
		}
		if _, ok := seen[filter]; ok {
			continue
		}
		seen[filter] = struct{}{}
		selected = append(selected, filter)
	}
	return strings.Join(selected, ","), nil
}

// CatalogItem is the minimal, player-independent public catalog row.
type CatalogItem struct {
	ID             string    `json:"id"`
	Title          string    `json:"title"`
	Description    string    `json:"description,omitempty"`
	CoverURL       string    `json:"cover_url,omitempty"`
	CoverExpiresAt time.Time `json:"cover_expires_at,omitempty"`
	EpisodeCount   int       `json:"episode_count,omitempty"`
}

// CatalogPage is a single page. Cursor is opaque and belongs to the adapter.
type CatalogPage struct {
	Items   []CatalogItem `json:"items"`
	Cursor  string        `json:"cursor,omitempty"`
	HasMore bool          `json:"has_more"`
}

// CatalogProtocol isolates endpoint-specific query construction and response
// parsing from Core lifecycle, signing, I/O limits and error policy. Implementations
// must be deterministic for a given input and must not perform network I/O.
type CatalogProtocol interface {
	BuildSearchRequest(profile DeviceProfile, options CatalogSearchOptions, now time.Time) (*http.Request, error)
	ParseSearchResponse(statusCode int, body []byte) (CatalogPage, error)
}

// SearchCatalog performs the vertical slice: profile -> registration ->
// activation -> request build -> signature -> bounded fetch -> parse.
// Exact upstream wire details are supplied by protocol adapters.
func (c *Client) SearchCatalog(ctx context.Context, options CatalogSearchOptions) (CatalogPage, error) {
	if c == nil || ctx == nil {
		return CatalogPage{}, newCoreError(CodeInvalidArgument, "catalog.search", errors.New("client and context are required"))
	}
	query := strings.TrimSpace(options.Query)
	if query == "" || len(query) > 256 || hasControlChars(query) {
		return CatalogPage{}, newCoreError(CodeInvalidArgument, "catalog.search", errors.New("query is empty or invalid"))
	}
	if len(options.Cursor) > 1024 || hasControlChars(options.Cursor) {
		return CatalogPage{}, newCoreError(CodeInvalidArgument, "catalog.search", errors.New("cursor is invalid"))
	}
	if options.PageSize == 0 {
		options.PageSize = 20
	}
	if options.PageSize < 1 || options.PageSize > 50 {
		return CatalogPage{}, newCoreError(CodeInvalidArgument, "catalog.search", errors.New("page size must be between 1 and 50"))
	}
	if _, err := normalizeCatalogSearchFilters(options.Filters); err != nil {
		return CatalogPage{}, newCoreError(CodeInvalidArgument, "catalog.search", err)
	}
	if c.catalogProtocol == nil {
		return CatalogPage{}, newCoreError(CodeProtocolUnavailable, "catalog.search", nil)
	}
	if c.signer == nil {
		return CatalogPage{}, newCoreError(CodeSignerUnavailable, "catalog.search", nil)
	}
	options.Query = query
	var page CatalogPage
	err := c.withDeviceRecoveryOperationBudget(ctx, func(budgeted context.Context) error {
		profile, err := c.ensureActiveDevice(budgeted)
		if err != nil {
			return err
		}
		request, err := c.catalogProtocol.BuildSearchRequest(profile, options, c.clock())
		// Ownership transfers to this operation once the adapter returns a request.
		// Close its original body on every path, including validation/signing errors.
		defer closeRequestBody(request)
		if err != nil {
			return newCoreError(CodeProtocol, "catalog.search.build", err)
		}
		if err := validateBuiltRequest(request, http.MethodGet); err != nil {
			return newCoreError(CodeProtocol, "catalog.search.build", err)
		}
		signed, err := c.signRequest(budgeted, request, profile)
		if err != nil {
			return err
		}
		response, err := c.doWithPolicy(budgeted, signed, requestPolicy{signed: true})
		if err != nil {
			return err
		}
		body, err := readAndCloseResponse(response)
		if err != nil {
			return err
		}
		if response.StatusCode < 200 || response.StatusCode >= 300 {
			return newCoreError(CodeHTTPStatus, "catalog.search", fmt.Errorf("catalog returned HTTP %d", response.StatusCode))
		}
		page, err = c.catalogProtocol.ParseSearchResponse(response.StatusCode, body)
		if err != nil {
			return newCoreError(CodeProtocol, "catalog.search.parse", err)
		}
		if page.Items == nil {
			page.Items = []CatalogItem{}
		}
		if len(page.Items) > maxCatalogSearchRows || len(page.Cursor) > 1024 {
			return newCoreError(CodeProtocol, "catalog.search.parse", errors.New("catalog page exceeds its bounds"))
		}
		if page.HasMore && page.Cursor == "" {
			return newCoreError(CodeProtocol, "catalog.search.parse", errors.New("next page is missing its cursor"))
		}
		for _, item := range page.Items {
			if strings.TrimSpace(item.ID) == "" || strings.TrimSpace(item.Title) == "" {
				return newCoreError(CodeProtocol, "catalog.search.parse", errors.New("catalog item is missing id or title"))
			}
		}
		if !page.HasMore {
			page.Cursor = ""
		}
		return nil
	})
	return page, err
}
