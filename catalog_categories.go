package core

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	maxCatalogCategoryIDBytes       = 24
	maxCatalogCategoryItems         = 20
	maxCatalogCategoryTabs          = 10
	maxCatalogCategoryFilterGroups  = 4
	maxCatalogCategoryFilterOptions = 30
	maxCatalogCategoryCursorBytes   = 2048
	maxCatalogCategoryOffset        = 100000
	maxCatalogCategoryTextBytes     = 512
)

var catalogCategoryFilterKeys = []string{"book_status", "sort_by", "sub_category", "word_type"}
var catalogCategoryFilterParams = map[string]string{
	"book_status":  "book_status",
	"sort_by":      "sort_by",
	"sub_category": "sub_category_id",
	"word_type":    "word_number",
}

// CatalogCategoryFilterOption is one option in a category tab or filter group.
type CatalogCategoryFilterOption struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// CatalogCategoryFilterGroup is one selectable category filter such as status or sort.
type CatalogCategoryFilterGroup struct {
	Key     string                        `json:"key"`
	Options []CatalogCategoryFilterOption `json:"options"`
}

// CatalogCategories describes the category's audience tabs. The actual rows
// are loaded separately through GetCatalogCategoryLanding.
type CatalogCategories struct {
	CategoryID string                        `json:"category_id"`
	DefaultTab int                           `json:"default_tab"`
	Tabs       []CatalogCategoryFilterOption `json:"tabs"`
}

// CatalogCategoryBook is one novel/book row from a category landing page.
// It is distinct from CatalogItem because this endpoint returns author,
// word count and score rather than playable-series metadata.
type CatalogCategoryBook struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Author      string `json:"author,omitempty"`
	CoverURL    string `json:"cover_url,omitempty"`
	Category    string `json:"category,omitempty"`
	Words       int64  `json:"words,omitempty"`
	Score       string `json:"score,omitempty"`
}

// CatalogCategoryLandingPage contains one bounded category list page and its
// current filter schema. Cursor binds category, audience tab and filter values.
type CatalogCategoryLandingPage struct {
	CategoryID   string                       `json:"category_id"`
	CategoryName string                       `json:"category_name,omitempty"`
	Description  string                       `json:"description,omitempty"`
	Filters      []CatalogCategoryFilterGroup `json:"filters"`
	Items        []CatalogCategoryBook        `json:"items"`
	HasMore      bool                         `json:"has_more"`
	Cursor       string                       `json:"cursor,omitempty"`
}

// CatalogCategoryLandingOptions selects one category list tab/filter set.
// Tab is 8 (all/default), 1 (male) or 0 (female). Cursor resumes the exact
// category/tab/filter combination from the previous page.
type CatalogCategoryLandingOptions struct {
	Tab     string
	Filters map[string]string
	Cursor  string
}

type catalogCategoryCursor struct {
	Version    int               `json:"v"`
	CategoryID string            `json:"c"`
	Tab        string            `json:"t"`
	Filters    map[string]string `json:"f,omitempty"`
	Offset     int               `json:"o"`
}

func validCatalogCategoryID(value string) bool {
	if value == "" || len(value) > maxCatalogCategoryIDBytes {
		return false
	}
	for _, char := range value {
		if char < '0' || char > '9' {
			return false
		}
	}
	return value != "0"
}

func normalizeCatalogCategoryFilters(input map[string]string) (map[string]string, error) {
	if len(input) > maxCatalogCategoryFilterGroups {
		return nil, errors.New("too many category filters")
	}
	result := make(map[string]string, len(input))
	for key, value := range input {
		if _, ok := catalogCategoryFilterParams[key]; !ok {
			return nil, fmt.Errorf("unknown category filter %q", key)
		}
		value = strings.TrimSpace(value)
		if value == "" || len(value) > 128 || hasControlChars(value) {
			return nil, fmt.Errorf("category filter %q has an invalid value", key)
		}
		result[key] = value
	}
	return result, nil
}

func normalizeCatalogCategoryTab(value string) (string, error) {
	switch strings.TrimSpace(value) {
	case "", "8":
		return "8", nil
	case "1":
		return "1", nil
	case "0":
		return "0", nil
	default:
		return "", errors.New("category tab must be 8 (all), 1 (male) or 0 (female)")
	}
}

func encodeCatalogCategoryCursor(cursor catalogCategoryCursor) (string, error) {
	if cursor.Version != 1 || !validCatalogCategoryID(cursor.CategoryID) ||
		(cursor.Tab != "8" && cursor.Tab != "1" && cursor.Tab != "0") ||
		cursor.Offset <= 0 || cursor.Offset > maxCatalogCategoryOffset {
		return "", errors.New("category cursor state is invalid")
	}
	filters, err := normalizeCatalogCategoryFilters(cursor.Filters)
	if err != nil {
		return "", err
	}
	cursor.Filters = filters
	raw, err := json.Marshal(cursor)
	if err != nil {
		return "", err
	}
	token := "cat1." + base64.RawURLEncoding.EncodeToString(raw)
	if len(token) > maxCatalogCategoryCursorBytes {
		return "", errors.New("category cursor exceeds its size limit")
	}
	return token, nil
}

func decodeCatalogCategoryCursor(token string) (catalogCategoryCursor, error) {
	invalid := errors.New("category cursor is invalid")
	if token == "" {
		return catalogCategoryCursor{}, nil
	}
	if len(token) > maxCatalogCategoryCursorBytes || !strings.HasPrefix(token, "cat1.") {
		return catalogCategoryCursor{}, invalid
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(token, "cat1."))
	if err != nil {
		return catalogCategoryCursor{}, invalid
	}
	var cursor catalogCategoryCursor
	if json.Unmarshal(raw, &cursor) != nil || cursor.Version != 1 ||
		!validCatalogCategoryID(cursor.CategoryID) ||
		(cursor.Tab != "8" && cursor.Tab != "1" && cursor.Tab != "0") ||
		cursor.Offset <= 0 || cursor.Offset > maxCatalogCategoryOffset {
		return catalogCategoryCursor{}, invalid
	}
	filters, err := normalizeCatalogCategoryFilters(cursor.Filters)
	if err != nil {
		return catalogCategoryCursor{}, invalid
	}
	cursor.Filters = filters
	return cursor, nil
}

// GetCatalogCategories loads the audience tabs for one novel category.
func (c *Client) GetCatalogCategories(ctx context.Context, categoryID string) (CatalogCategories, error) {
	var result CatalogCategories
	err := c.withDeviceRecoveryOperationBudgetLimit(ctx, "catalog.categories", c.requestBudgetLimit, func(operationCtx context.Context) error {
		var innerErr error
		result, innerErr = c.getCatalogCategories(operationCtx, categoryID)
		return innerErr
	})
	if err != nil {
		return CatalogCategories{}, err
	}
	return result, nil
}

func (c *Client) getCatalogCategories(ctx context.Context, categoryID string) (CatalogCategories, error) {
	const operation = "catalog.categories"
	if c == nil || ctx == nil {
		return CatalogCategories{}, newCoreError(CodeInvalidArgument, operation, errors.New("client and context are required"))
	}
	categoryID = strings.TrimSpace(categoryID)
	if !validCatalogCategoryID(categoryID) {
		return CatalogCategories{}, newCoreError(CodeInvalidArgument, operation, errors.New("category ID must be a positive decimal identifier"))
	}
	if c.catalogExtrasProtocol == nil {
		return CatalogCategories{}, newCoreError(CodeProtocolUnavailable, operation, nil)
	}
	body, err := c.fetchCatalogExtrasGET(ctx, operation, func(profile DeviceProfile, now time.Time) (*http.Request, error) {
		return c.catalogExtrasProtocol.BuildCategoryFrontRequest(profile, categoryID, now)
	})
	if err != nil {
		return CatalogCategories{}, err
	}
	result, err := c.catalogExtrasProtocol.ParseCategoryFrontResponse(http.StatusOK, body)
	if err != nil {
		return CatalogCategories{}, newCoreError(CodeProtocol, operation+".parse", err)
	}
	result.CategoryID = categoryID
	if err := validateCatalogCategories(&result); err != nil {
		return CatalogCategories{}, newCoreError(CodeProtocol, operation+".validate", err)
	}
	return result, nil
}

// GetCatalogCategoryLanding loads one page of novels from a category. The
// returned cursor owns category, tab and filters for all later pages.
func (c *Client) GetCatalogCategoryLanding(ctx context.Context, categoryID string, options CatalogCategoryLandingOptions) (CatalogCategoryLandingPage, error) {
	var result CatalogCategoryLandingPage
	err := c.withDeviceRecoveryOperationBudgetLimit(ctx, "catalog.category_landing", c.requestBudgetLimit, func(operationCtx context.Context) error {
		var innerErr error
		result, innerErr = c.getCatalogCategoryLanding(operationCtx, categoryID, options)
		return innerErr
	})
	if err != nil {
		return CatalogCategoryLandingPage{}, err
	}
	return result, nil
}

func (c *Client) getCatalogCategoryLanding(ctx context.Context, categoryID string, options CatalogCategoryLandingOptions) (CatalogCategoryLandingPage, error) {
	const operation = "catalog.category_landing"
	if c == nil || ctx == nil {
		return CatalogCategoryLandingPage{}, newCoreError(CodeInvalidArgument, operation, errors.New("client and context are required"))
	}
	categoryID = strings.TrimSpace(categoryID)
	if !validCatalogCategoryID(categoryID) {
		return CatalogCategoryLandingPage{}, newCoreError(CodeInvalidArgument, operation, errors.New("category ID must be a positive decimal identifier"))
	}
	if c.catalogExtrasProtocol == nil {
		return CatalogCategoryLandingPage{}, newCoreError(CodeProtocolUnavailable, operation, nil)
	}

	cursor, err := decodeCatalogCategoryCursor(options.Cursor)
	if err != nil {
		return CatalogCategoryLandingPage{}, newCoreError(CodeInvalidArgument, operation+".cursor", err)
	}
	tab, err := normalizeCatalogCategoryTab(options.Tab)
	if err != nil {
		return CatalogCategoryLandingPage{}, newCoreError(CodeInvalidArgument, operation+".tab", err)
	}
	filters, err := normalizeCatalogCategoryFilters(options.Filters)
	if err != nil {
		return CatalogCategoryLandingPage{}, newCoreError(CodeInvalidArgument, operation+".filters", err)
	}
	offset := 0
	if options.Cursor != "" {
		if cursor.CategoryID != categoryID ||
			(options.Tab != "" && tab != cursor.Tab) ||
			(len(options.Filters) > 0 && !equalCatalogCategoryFilters(filters, cursor.Filters)) {
			return CatalogCategoryLandingPage{}, newCoreError(CodeInvalidArgument, operation+".cursor", errors.New("cursor belongs to a different category, tab or filter set"))
		}
		tab = cursor.Tab
		filters = cursor.Filters
		offset = cursor.Offset
	}

	body, err := c.fetchCatalogExtrasGET(ctx, operation, func(profile DeviceProfile, now time.Time) (*http.Request, error) {
		return c.catalogExtrasProtocol.BuildCategoryLandingRequest(profile, categoryID, tab, filters, offset, now)
	})
	if err != nil {
		return CatalogCategoryLandingPage{}, err
	}
	result, nextOffset, err := c.catalogExtrasProtocol.ParseCategoryLandingResponse(http.StatusOK, body)
	if err != nil {
		return CatalogCategoryLandingPage{}, newCoreError(CodeProtocol, operation+".parse", err)
	}
	if result.CategoryID == "" {
		result.CategoryID = categoryID
	}
	if result.CategoryID != categoryID {
		return CatalogCategoryLandingPage{}, newCoreError(CodeProtocol, operation+".validate", errors.New("category response ID does not match the request"))
	}
	if err := validateCatalogCategoryLandingPage(&result); err != nil {
		return CatalogCategoryLandingPage{}, newCoreError(CodeProtocol, operation+".validate", err)
	}
	if result.HasMore {
		if nextOffset <= offset || nextOffset > maxCatalogCategoryOffset || len(result.Items) == 0 {
			return CatalogCategoryLandingPage{}, newCoreError(CodeProtocol, operation+".cursor", errors.New("server pagination state cannot be continued safely"))
		}
		next, err := encodeCatalogCategoryCursor(catalogCategoryCursor{
			Version: 1, CategoryID: categoryID, Tab: tab, Filters: filters, Offset: nextOffset,
		})
		if err != nil {
			return CatalogCategoryLandingPage{}, newCoreError(CodeProtocol, operation+".cursor", err)
		}
		result.Cursor = next
	}
	return result, nil
}

func equalCatalogCategoryFilters(left, right map[string]string) bool {
	if len(left) != len(right) {
		return false
	}
	for key, value := range left {
		if right[key] != value {
			return false
		}
	}
	return true
}

func validateCatalogCategories(result *CatalogCategories) error {
	if result == nil || !validCatalogCategoryID(result.CategoryID) ||
		result.DefaultTab < 0 || result.DefaultTab > 1000 ||
		len(result.Tabs) == 0 || len(result.Tabs) > maxCatalogCategoryTabs {
		return errors.New("category tab response exceeds its bounds")
	}
	seen := make(map[string]struct{}, len(result.Tabs))
	for index, tab := range result.Tabs {
		tab.Name = strings.TrimSpace(tab.Name)
		tab.Value = strings.TrimSpace(tab.Value)
		if tab.Name == "" || len(tab.Name) > 128 || hasControlChars(tab.Name) ||
			tab.Value == "" || len(tab.Value) > 16 || hasControlChars(tab.Value) {
			return fmt.Errorf("category tab %d is invalid", index+1)
		}
		if _, ok := seen[tab.Value]; ok {
			return fmt.Errorf("category tab %d is duplicated", index+1)
		}
		seen[tab.Value] = struct{}{}
		result.Tabs[index] = tab
	}
	return nil
}

func validateCatalogCategoryLandingPage(result *CatalogCategoryLandingPage) error {
	if result != nil {
		result.CategoryName = strings.TrimSpace(result.CategoryName)
		result.Description = normalizeV103DisplayText(result.Description)
	}
	if result == nil || !validCatalogCategoryID(result.CategoryID) ||
		len(result.CategoryName) > maxCatalogCategoryTextBytes || hasControlChars(result.CategoryName) ||
		len(result.Description) > 2048 || hasControlChars(result.Description) ||
		len(result.Filters) > maxCatalogCategoryFilterGroups ||
		len(result.Items) > maxCatalogCategoryItems {
		return errors.New("category landing response exceeds its bounds")
	}
	if result.Filters == nil {
		result.Filters = []CatalogCategoryFilterGroup{}
	}
	if result.Items == nil {
		result.Items = []CatalogCategoryBook{}
	}
	seenGroups := make(map[string]struct{}, len(result.Filters))
	for groupIndex, group := range result.Filters {
		if _, ok := catalogCategoryFilterParams[group.Key]; !ok {
			return fmt.Errorf("category filter group %d has an unknown key", groupIndex+1)
		}
		if _, ok := seenGroups[group.Key]; ok {
			return fmt.Errorf("category filter group %d is duplicated", groupIndex+1)
		}
		seenGroups[group.Key] = struct{}{}
		if len(group.Options) > maxCatalogCategoryFilterOptions {
			return fmt.Errorf("category filter group %d exceeds its option limit", groupIndex+1)
		}
		seenValues := make(map[string]struct{}, len(group.Options))
		for optionIndex, option := range group.Options {
			option.Name = strings.TrimSpace(option.Name)
			option.Value = strings.TrimSpace(option.Value)
			if option.Name == "" || len(option.Name) > 128 || hasControlChars(option.Name) ||
				option.Value == "" || len(option.Value) > 128 || hasControlChars(option.Value) {
				return fmt.Errorf("category filter %d option %d is invalid", groupIndex+1, optionIndex+1)
			}
			if _, ok := seenValues[option.Value]; ok {
				return fmt.Errorf("category filter %d option %d is duplicated", groupIndex+1, optionIndex+1)
			}
			seenValues[option.Value] = struct{}{}
			result.Filters[groupIndex].Options[optionIndex] = option
		}
	}
	for index, item := range result.Items {
		if !validV103SeriesID(item.ID) || item.ID == "0" || strings.TrimSpace(item.Title) == "" ||
			len(item.Title) > maxCatalogCategoryTextBytes || hasControlChars(item.Title) ||
			len(item.Description) > 512 || hasControlChars(item.Description) ||
			len(item.Author) > 256 || hasControlChars(item.Author) ||
			len(item.Category) > 128 || hasControlChars(item.Category) ||
			item.Words < 0 || item.Words > 100000000000 || len(item.Score) > 64 || hasControlChars(item.Score) {
			return fmt.Errorf("category book %d has invalid fields", index+1)
		}
		if err := validateCatalogNewReleaseURL(item.CoverURL); err != nil {
			return fmt.Errorf("category book %d cover: %w", index+1, err)
		}
	}
	return nil
}

func v103CategoryInt(raw json.RawMessage, max int64) (int64, error) {
	value, err := v103WireString(raw)
	if err != nil {
		return 0, err
	}
	if value == "" {
		return 0, nil
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil || parsed < 0 || parsed > max {
		return 0, errors.New("value is outside its allowed integer range")
	}
	return parsed, nil
}

func categoryOneLineText(value string) string {
	value = strings.Join(strings.Fields(strings.TrimSpace(value)), " ")
	runes := []rune(value)
	if len(runes) > 120 {
		runes = runes[:120]
	}
	return string(runes)
}
