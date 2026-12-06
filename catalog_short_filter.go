package core

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"time"
)

const (
	maxCatalogShortFilterCursorBytes  = 4096
	maxCatalogShortFilterOffset       = 100000
	maxCatalogShortFilterSeenIDs      = 64
	maxCatalogShortFilterItems        = 18
	maxCatalogShortFilterRows         = 20
	maxCatalogShortFilterOptions      = 100
	maxCatalogShortFilterSelections   = 8
	maxCatalogShortFilterValueBytes   = 128
	maxCatalogShortFilterSessionBytes = 256
)

var catalogShortFilterKeys = []string{
	"category_dim_epoch", "online_time", "gender", "category_dim_role",
	"genre", "creation_status", "sort", "category_dim_theme",
}

// CatalogShortFilterOptions describes one filtered short-drama query.
// Selections uses the selector row keys returned by ShortFilterPanel.
type CatalogShortFilterOptions struct {
	Selections map[string][]string
	Cursor     string
}

// CatalogShortFilterOption is one selectable value in a filter row.
type CatalogShortFilterOption struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// CatalogShortFilterRow is one selector row for the short-drama filter page.
type CatalogShortFilterRow struct {
	Key     string                     `json:"key"`
	Name    string                     `json:"name"`
	Options []CatalogShortFilterOption `json:"options"`
}

// CatalogShortFilterResult is the protocol adapter's parsed panel or content response.
type CatalogShortFilterResult struct {
	Rows       []CatalogShortFilterRow `json:"rows,omitempty"`
	Items      []CatalogItem           `json:"items,omitempty"`
	NextOffset int                     `json:"-"`
	HasMore    bool                    `json:"has_more"`
	SessionID  string                  `json:"-"`
}

// CatalogShortFilterPage is one page of results for a fixed selection set.
type CatalogShortFilterPage struct {
	Items   []CatalogItem `json:"items"`
	HasMore bool          `json:"has_more"`
	Cursor  string        `json:"cursor,omitempty"`
}

// ShortFilterProtocol isolates short-drama selector/content request shapes and parsing.
type ShortFilterProtocol interface {
	BuildShortFilterPanelRequest(profile DeviceProfile, genre string, now time.Time) (*http.Request, error)
	BuildShortFilterRequest(profile DeviceProfile, selections map[string][]string, offset int, seen []string, session string, now time.Time) (*http.Request, error)
	ParseShortFilterResponse(statusCode int, body []byte) (CatalogShortFilterResult, error)
}

type catalogShortFilterCursor struct {
	Version    int                 `json:"v"`
	Offset     int                 `json:"o"`
	Seen       []string            `json:"s,omitempty"`
	Session    string              `json:"x"`
	Selections map[string][]string `json:"q"`
}

// ShortFilterPanel fetches the selector rows for a genre. An empty genre selects
// the default short-play filter family.
func (c *Client) ShortFilterPanel(ctx context.Context, genre string) ([]CatalogShortFilterRow, error) {
	var result []CatalogShortFilterRow
	err := c.withDeviceRecoveryOperationBudgetLimit(ctx, "catalog.short_filter.panel", c.requestBudgetLimit, func(operationCtx context.Context) error {
		var innerErr error
		result, innerErr = c.shortFilterPanel(operationCtx, genre)
		return innerErr
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *Client) shortFilterPanel(ctx context.Context, genre string) ([]CatalogShortFilterRow, error) {
	const operation = "catalog.short_filter.panel"
	if c == nil || ctx == nil {
		return nil, newCoreError(CodeInvalidArgument, operation, errors.New("client and context are required"))
	}
	if _, err := catalogShortFilterScene(genre); err != nil {
		return nil, newCoreError(CodeInvalidArgument, operation, err)
	}
	if c.shortFilterProtocol == nil {
		return nil, newCoreError(CodeProtocolUnavailable, operation, nil)
	}
	if c.signer == nil {
		return nil, newCoreError(CodeSignerUnavailable, operation, nil)
	}
	body, err := c.fetchCatalogShortFilterPOST(ctx, operation, func(profile DeviceProfile, now time.Time) (*http.Request, error) {
		return c.shortFilterProtocol.BuildShortFilterPanelRequest(profile, genre, now)
	})
	if err != nil {
		return nil, err
	}
	result, err := c.shortFilterProtocol.ParseShortFilterResponse(http.StatusOK, body)
	if err != nil {
		return nil, newCoreError(CodeProtocol, operation+".parse", err)
	}
	if err := validateCatalogShortFilterRows(result.Rows); err != nil {
		return nil, newCoreError(CodeProtocol, operation+".validate", err)
	}
	if len(result.Rows) == 0 {
		return nil, newCoreError(CodeContentUnavailable, operation, errors.New("short-drama filter panel is unavailable"))
	}
	return result.Rows, nil
}

// ShortFilter fetches one page and returns a cursor bound to the exact
// selections, service session and IDs already shown to the caller.
func (c *Client) ShortFilter(ctx context.Context, options CatalogShortFilterOptions) (CatalogShortFilterPage, error) {
	var result CatalogShortFilterPage
	err := c.withDeviceRecoveryOperationBudgetLimit(ctx, "catalog.short_filter", c.requestBudgetLimit, func(operationCtx context.Context) error {
		var innerErr error
		result, innerErr = c.shortFilter(operationCtx, options)
		return innerErr
	})
	if err != nil {
		return CatalogShortFilterPage{}, err
	}
	return result, nil
}

func (c *Client) shortFilter(ctx context.Context, options CatalogShortFilterOptions) (CatalogShortFilterPage, error) {
	const operation = "catalog.short_filter"
	if c == nil || ctx == nil {
		return CatalogShortFilterPage{}, newCoreError(CodeInvalidArgument, operation, errors.New("client and context are required"))
	}
	selections, err := normalizeCatalogShortFilterSelections(options.Selections)
	if err != nil {
		return CatalogShortFilterPage{}, newCoreError(CodeInvalidArgument, operation+".selections", err)
	}
	cursor, err := decodeCatalogShortFilterCursor(options.Cursor)
	if err != nil {
		return CatalogShortFilterPage{}, newCoreError(CodeInvalidArgument, operation+".cursor", err)
	}
	if options.Cursor != "" {
		if len(selections) > 0 && !reflect.DeepEqual(selections, cursor.Selections) {
			return CatalogShortFilterPage{}, newCoreError(CodeInvalidArgument, operation+".cursor", errors.New("cursor belongs to different filter selections"))
		}
		selections = cursor.Selections
	}
	if _, err := catalogShortFilterScene(catalogShortFilterGenre(selections)); err != nil {
		return CatalogShortFilterPage{}, newCoreError(CodeInvalidArgument, operation+".selections", err)
	}
	if c.shortFilterProtocol == nil {
		return CatalogShortFilterPage{}, newCoreError(CodeProtocolUnavailable, operation, nil)
	}
	if c.signer == nil {
		return CatalogShortFilterPage{}, newCoreError(CodeSignerUnavailable, operation, nil)
	}
	body, err := c.fetchCatalogShortFilterPOST(ctx, operation, func(profile DeviceProfile, now time.Time) (*http.Request, error) {
		return c.shortFilterProtocol.BuildShortFilterRequest(profile, selections, cursor.Offset, cursor.Seen, cursor.Session, now)
	})
	if err != nil {
		return CatalogShortFilterPage{}, err
	}
	result, err := c.shortFilterProtocol.ParseShortFilterResponse(http.StatusOK, body)
	if err != nil {
		return CatalogShortFilterPage{}, newCoreError(CodeProtocol, operation+".parse", err)
	}
	page := CatalogShortFilterPage{Items: result.Items, HasMore: result.HasMore}
	if err := validateCatalogShortFilterItems(page.Items); err != nil {
		return CatalogShortFilterPage{}, newCoreError(CodeProtocol, operation+".validate", err)
	}
	if len(page.Items) == 0 && cursor.Offset == 0 {
		return CatalogShortFilterPage{}, newCoreError(CodeContentUnavailable, operation, errors.New("short-drama filter returned no content"))
	}
	if result.HasMore {
		if result.NextOffset <= cursor.Offset || result.NextOffset > maxCatalogShortFilterOffset ||
			len(page.Items) == 0 {
			return CatalogShortFilterPage{}, newCoreError(CodeProtocol, operation+".cursor", errors.New("short-filter response cannot be continued safely"))
		}
		session := result.SessionID
		if session == "" {
			session = cursor.Session
		}
		if session == "" || len(session) > maxCatalogShortFilterSessionBytes || hasControlChars(session) {
			return CatalogShortFilterPage{}, newCoreError(CodeProtocol, operation+".cursor", errors.New("short-filter session is missing or invalid"))
		}
		seen := append([]string(nil), cursor.Seen...)
		for _, item := range page.Items {
			if containsString(seen, item.ID) {
				continue
			}
			seen = append(seen, item.ID)
		}
		if len(seen) > maxCatalogShortFilterSeenIDs {
			return CatalogShortFilterPage{}, newCoreError(CodeContentUnavailable, operation+".cursor", errors.New("short-filter cursor has reached its bounded history limit"))
		}
		page.Cursor, err = encodeCatalogShortFilterCursor(catalogShortFilterCursor{
			Version: 1, Offset: result.NextOffset, Seen: seen, Session: session, Selections: selections,
		})
		if err != nil {
			return CatalogShortFilterPage{}, newCoreError(CodeProtocol, operation+".cursor", err)
		}
	}
	return page, nil
}

func (c *Client) fetchCatalogShortFilterPOST(
	ctx context.Context,
	operation string,
	build func(DeviceProfile, time.Time) (*http.Request, error),
) ([]byte, error) {
	if c.signer == nil {
		return nil, newCoreError(CodeSignerUnavailable, operation, nil)
	}
	var result []byte
	err := c.withOperationBudget(ctx, func(budgeted context.Context) error {
		profile, err := c.ensureActiveDevice(budgeted)
		if err != nil {
			return err
		}
		request, buildErr := build(profile, c.clock())
		guardRequestBodyClose(request)
		defer closeRequestBody(request)
		if buildErr != nil {
			return newCoreError(CodeProtocol, operation+".build", buildErr)
		}
		if err := validateBuiltRequest(request, http.MethodPost); err != nil {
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
		body, err := readAndCloseResponse(response)
		if err != nil {
			return err
		}
		if response.StatusCode < 200 || response.StatusCode >= 300 {
			return newCoreError(CodeHTTPStatus, operation, fmt.Errorf("short-filter request returned HTTP %d", response.StatusCode))
		}
		result = body
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func normalizeCatalogShortFilterSelections(input map[string][]string) (map[string][]string, error) {
	if len(input) > maxCatalogShortFilterSelections {
		return nil, errors.New("too many short-filter selection rows")
	}
	allowed := make(map[string]struct{}, len(catalogShortFilterKeys))
	for _, key := range catalogShortFilterKeys {
		allowed[key] = struct{}{}
	}
	out := make(map[string][]string, len(input))
	for key, values := range input {
		if _, ok := allowed[key]; !ok {
			return nil, fmt.Errorf("unknown short-filter selection key %q", key)
		}
		if len(values) > 20 {
			return nil, fmt.Errorf("too many values for short-filter key %q", key)
		}
		normalized := make([]string, 0, len(values))
		for _, value := range values {
			value = strings.TrimSpace(value)
			if value == "" || len(value) > maxCatalogShortFilterValueBytes || hasControlChars(value) {
				return nil, fmt.Errorf("short-filter value for %q is empty or invalid", key)
			}
			if containsString(normalized, value) {
				return nil, fmt.Errorf("short-filter key %q contains a duplicate value", key)
			}
			normalized = append(normalized, value)
		}
		if len(normalized) > 0 {
			out[key] = normalized
		}
	}
	if len(out["genre"]) > 1 {
		return nil, errors.New("short-filter genre must contain at most one value")
	}
	return out, nil
}

func catalogShortFilterGenre(selections map[string][]string) string {
	if values := selections["genre"]; len(values) == 1 {
		return values[0]
	}
	return ""
}

func catalogShortFilterScene(genre string) (string, error) {
	switch genre {
	case "", "short_play":
		return "default", nil
	case "comic_series", "ai_series":
		return genre, nil
	default:
		return "", fmt.Errorf("unknown short-drama genre %q", genre)
	}
}

func validateCatalogShortFilterRows(rows []CatalogShortFilterRow) error {
	if len(rows) > maxCatalogShortFilterRows {
		return errors.New("short-filter panel exceeds its row limit")
	}
	seenKeys := make(map[string]struct{}, len(rows))
	for rowIndex := range rows {
		row := &rows[rowIndex]
		if !validCatalogShortFilterKey(row.Key) || strings.TrimSpace(row.Name) == "" ||
			len(row.Name) > 128 || hasControlChars(row.Name) ||
			len(row.Options) > maxCatalogShortFilterOptions {
			return fmt.Errorf("short-filter row %d is invalid", rowIndex+1)
		}
		if _, duplicate := seenKeys[row.Key]; duplicate {
			return fmt.Errorf("short-filter row %q is duplicated", row.Key)
		}
		seenKeys[row.Key] = struct{}{}
		row.Name = strings.TrimSpace(row.Name)
		seenValues := make(map[string]struct{}, len(row.Options))
		for optionIndex := range row.Options {
			option := &row.Options[optionIndex]
			option.Name = strings.TrimSpace(option.Name)
			option.Value = strings.TrimSpace(option.Value)
			if option.Name == "" || len(option.Name) > 128 ||
				option.Value == "" || len(option.Value) > maxCatalogShortFilterValueBytes ||
				hasControlChars(option.Name) || hasControlChars(option.Value) {
				return fmt.Errorf("short-filter row %q option %d is invalid", row.Key, optionIndex+1)
			}
			if _, duplicate := seenValues[option.Value]; duplicate {
				return fmt.Errorf("short-filter row %q contains duplicate option values", row.Key)
			}
			seenValues[option.Value] = struct{}{}
		}
	}
	return nil
}

func validCatalogShortFilterKey(key string) bool {
	for _, allowed := range catalogShortFilterKeys {
		if key == allowed {
			return true
		}
	}
	return false
}

func validateCatalogShortFilterItems(items []CatalogItem) error {
	if len(items) > maxCatalogShortFilterItems {
		return errors.New("short-filter page exceeds its item limit")
	}
	seenIDs := make(map[string]struct{}, len(items))
	for index := range items {
		item := &items[index]
		item.Title = strings.TrimSpace(item.Title)
		item.Description = strings.Join(strings.Fields(item.Description), " ")
		if !validV103SeriesID(item.ID) || item.ID == "0" ||
			item.Title == "" || len(item.Title) > 512 ||
			len(item.Description) > 4096 || hasControlChars(item.Title) ||
			hasControlChars(item.Description) || item.EpisodeCount < 0 ||
			item.EpisodeCount > 100000 {
			return fmt.Errorf("short-filter item %d is invalid", index+1)
		}
		if _, duplicate := seenIDs[item.ID]; duplicate {
			return fmt.Errorf("short-filter item %d duplicates a series ID", index+1)
		}
		seenIDs[item.ID] = struct{}{}
		if err := validateCatalogPersonURL(item.CoverURL); err != nil {
			return fmt.Errorf("short-filter item %d cover: %w", index+1, err)
		}
	}
	return nil
}

func encodeCatalogShortFilterCursor(cursor catalogShortFilterCursor) (string, error) {
	selections, err := normalizeCatalogShortFilterSelections(cursor.Selections)
	if err != nil {
		return "", err
	}
	if cursor.Version != 1 || cursor.Offset < 1 || cursor.Offset > maxCatalogShortFilterOffset ||
		len(cursor.Seen) == 0 || len(cursor.Seen) > maxCatalogShortFilterSeenIDs ||
		cursor.Session == "" || len(cursor.Session) > maxCatalogShortFilterSessionBytes ||
		hasControlChars(cursor.Session) {
		return "", errors.New("short-filter cursor state is invalid")
	}
	seenIDs := make(map[string]struct{}, len(cursor.Seen))
	for _, id := range cursor.Seen {
		if !validV103SeriesID(id) || id == "0" {
			return "", errors.New("short-filter cursor contains an invalid seen ID")
		}
		if _, duplicate := seenIDs[id]; duplicate {
			return "", errors.New("short-filter cursor contains duplicate seen IDs")
		}
		seenIDs[id] = struct{}{}
	}
	cursor.Selections = selections
	raw, err := json.Marshal(cursor)
	if err != nil {
		return "", err
	}
	token := "sf1." + base64.RawURLEncoding.EncodeToString(raw)
	if len(token) > maxCatalogShortFilterCursorBytes {
		return "", errors.New("short-filter cursor exceeds its size limit")
	}
	return token, nil
}

func decodeCatalogShortFilterCursor(token string) (catalogShortFilterCursor, error) {
	invalid := errors.New("short-filter cursor is invalid")
	if token == "" {
		return catalogShortFilterCursor{}, nil
	}
	if len(token) > maxCatalogShortFilterCursorBytes || !strings.HasPrefix(token, "sf1.") {
		return catalogShortFilterCursor{}, invalid
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(token, "sf1."))
	if err != nil {
		return catalogShortFilterCursor{}, invalid
	}
	var cursor catalogShortFilterCursor
	if err := json.Unmarshal(raw, &cursor); err != nil {
		return catalogShortFilterCursor{}, invalid
	}
	if cursor.Version != 1 || cursor.Offset < 1 || cursor.Offset > maxCatalogShortFilterOffset ||
		len(cursor.Seen) == 0 || len(cursor.Seen) > maxCatalogShortFilterSeenIDs ||
		cursor.Session == "" || len(cursor.Session) > maxCatalogShortFilterSessionBytes ||
		hasControlChars(cursor.Session) {
		return catalogShortFilterCursor{}, invalid
	}
	seenIDs := make(map[string]struct{}, len(cursor.Seen))
	for _, id := range cursor.Seen {
		if !validV103SeriesID(id) || id == "0" {
			return catalogShortFilterCursor{}, invalid
		}
		if _, duplicate := seenIDs[id]; duplicate {
			return catalogShortFilterCursor{}, invalid
		}
		seenIDs[id] = struct{}{}
	}
	selections, err := normalizeCatalogShortFilterSelections(cursor.Selections)
	if err != nil {
		return catalogShortFilterCursor{}, invalid
	}
	cursor.Selections = selections
	return cursor, nil
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
