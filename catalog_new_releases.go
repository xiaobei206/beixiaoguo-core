package core

import (
	"context"
	"encoding/base64"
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
	maxCatalogNewReleaseItems        = 50
	maxCatalogNewReleaseDays         = 31
	maxCatalogNewReleaseCategories   = 20
	maxCatalogNewReleaseTextBytes    = 512
	maxCatalogNewReleaseCursorBytes  = 4096
	maxCatalogNewReleaseSessionBytes = 256
	maxCatalogNewReleaseOffset       = 100000
)

// CatalogNewRelease is one public release-calendar entry. Online entries
// describe a released series; upcoming entries may contain only a calendar
// item ID and expected publication metadata.
type CatalogNewRelease struct {
	SeriesID       string    `json:"series_id"`
	Title          string    `json:"title"`
	Description    string    `json:"description,omitempty"`
	CoverURL       string    `json:"cover_url,omitempty"`
	CoverExpiresAt time.Time `json:"cover_expires_at,omitempty"`
	EpisodeCount   int       `json:"episode_count,omitempty"`
	Online         bool      `json:"online"`
	PublishAt      time.Time `json:"publish_at,omitempty"`
	Categories     []string  `json:"categories,omitempty"`
	Heat           string    `json:"heat,omitempty"`
	Note           string    `json:"note,omitempty"`
}

// CatalogNewReleasesOptions selects one date from the public release calendar.
// Date is YYYYMMDD; empty selects the server's default date. Cursor is an
// opaque Core token and, when present, owns the date for all later pages.
type CatalogNewReleasesOptions struct {
	Date   string
	Cursor string
}

// CatalogNewReleasesPage is one bounded release-calendar page.
type CatalogNewReleasesPage struct {
	Date    string              `json:"date,omitempty"`
	Dates   []string            `json:"dates"`
	Items   []CatalogNewRelease `json:"items"`
	HasMore bool                `json:"has_more"`
	Cursor  string              `json:"cursor,omitempty"`
}

type catalogNewReleasesCursor struct {
	Version int    `json:"v"`
	Offset  int    `json:"o"`
	Session string `json:"s"`
	Date    string `json:"d"`
}

func validCatalogDate(value string) bool {
	if len(value) != 8 {
		return false
	}
	for _, char := range value {
		if char < '0' || char > '9' {
			return false
		}
	}
	parsed, err := time.Parse("20060102", value)
	return err == nil && parsed.Format("20060102") == value
}

func encodeCatalogNewReleasesCursor(cursor catalogNewReleasesCursor) (string, error) {
	if cursor.Version != 1 || cursor.Offset <= 0 || cursor.Offset > maxCatalogNewReleaseOffset ||
		cursor.Session == "" || len(cursor.Session) > maxCatalogNewReleaseSessionBytes ||
		hasControlChars(cursor.Session) || !validCatalogDate(cursor.Date) {
		return "", errors.New("new-release cursor is invalid")
	}
	raw, err := json.Marshal(cursor)
	if err != nil {
		return "", err
	}
	token := "nr1." + base64.RawURLEncoding.EncodeToString(raw)
	if len(token) > maxCatalogNewReleaseCursorBytes {
		return "", errors.New("new-release cursor exceeds its size limit")
	}
	return token, nil
}

func decodeCatalogNewReleasesCursor(token string) (catalogNewReleasesCursor, error) {
	invalid := errors.New("new-release cursor is invalid")
	if token == "" {
		return catalogNewReleasesCursor{}, nil
	}
	if len(token) > maxCatalogNewReleaseCursorBytes || !strings.HasPrefix(token, "nr1.") {
		return catalogNewReleasesCursor{}, invalid
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(token, "nr1."))
	if err != nil {
		return catalogNewReleasesCursor{}, invalid
	}
	var cursor catalogNewReleasesCursor
	if json.Unmarshal(raw, &cursor) != nil || cursor.Version != 1 ||
		cursor.Offset <= 0 || cursor.Offset > maxCatalogNewReleaseOffset ||
		cursor.Session == "" || len(cursor.Session) > maxCatalogNewReleaseSessionBytes ||
		hasControlChars(cursor.Session) || !validCatalogDate(cursor.Date) {
		return catalogNewReleasesCursor{}, invalid
	}
	return cursor, nil
}

// NewReleases loads one date from the public release calendar. A returned
// cursor is bound to the selected date; pass it unchanged to continue paging.
func (c *Client) NewReleases(ctx context.Context, options CatalogNewReleasesOptions) (CatalogNewReleasesPage, error) {
	var result CatalogNewReleasesPage
	err := c.withDeviceRecoveryOperationBudgetLimit(ctx, "catalog.new_releases", c.requestBudgetLimit, func(operationCtx context.Context) error {
		var innerErr error
		result, innerErr = c.newReleases(operationCtx, options)
		return innerErr
	})
	if err != nil {
		return CatalogNewReleasesPage{}, err
	}
	return result, nil
}

func (c *Client) newReleases(ctx context.Context, options CatalogNewReleasesOptions) (CatalogNewReleasesPage, error) {
	if c == nil || ctx == nil {
		return CatalogNewReleasesPage{}, newCoreError(CodeInvalidArgument, "catalog.new_releases", errors.New("client and context are required"))
	}
	if c.catalogExtrasProtocol == nil {
		return CatalogNewReleasesPage{}, newCoreError(CodeProtocolUnavailable, "catalog.new_releases", nil)
	}

	date := strings.TrimSpace(options.Date)
	if date != "" && !validCatalogDate(date) {
		return CatalogNewReleasesPage{}, newCoreError(CodeInvalidArgument, "catalog.new_releases.date", errors.New("date must be YYYYMMDD"))
	}
	cursor, err := decodeCatalogNewReleasesCursor(options.Cursor)
	if err != nil {
		return CatalogNewReleasesPage{}, newCoreError(CodeInvalidArgument, "catalog.new_releases.cursor", err)
	}
	if options.Cursor != "" {
		if date != "" && date != cursor.Date {
			return CatalogNewReleasesPage{}, newCoreError(CodeInvalidArgument, "catalog.new_releases.cursor", errors.New("cursor belongs to a different date"))
		}
		date = cursor.Date
	}

	body, err := c.fetchCatalogExtrasGET(ctx, "catalog.new_releases", func(profile DeviceProfile, now time.Time) (*http.Request, error) {
		return c.catalogExtrasProtocol.BuildNewReleasesRequest(profile, date, cursor.Offset, cursor.Session, now)
	})
	if err != nil {
		return CatalogNewReleasesPage{}, err
	}
	page, nextOffset, session, err := c.catalogExtrasProtocol.ParseNewReleasesResponse(http.StatusOK, body)
	if err != nil {
		return CatalogNewReleasesPage{}, newCoreError(CodeProtocol, "catalog.new_releases.parse", err)
	}
	if date != "" {
		// calendar_schema.default_date is the home calendar default, not
		// necessarily the date selected by target_date.
		page.Date = date
	}
	if err := validateCatalogNewReleasesPage(&page); err != nil {
		return CatalogNewReleasesPage{}, newCoreError(CodeProtocol, "catalog.new_releases.validate", err)
	}
	if page.HasMore {
		if page.Date == "" || !validCatalogDate(page.Date) ||
			nextOffset <= cursor.Offset || nextOffset > maxCatalogNewReleaseOffset || len(page.Items) == 0 {
			return CatalogNewReleasesPage{}, newCoreError(CodeProtocol, "catalog.new_releases.cursor", errors.New("server pagination state cannot be continued safely"))
		}
		if session == "" {
			session = cursor.Session
		}
		next, err := encodeCatalogNewReleasesCursor(catalogNewReleasesCursor{
			Version: 1, Offset: nextOffset, Session: session, Date: page.Date,
		})
		if err != nil {
			return CatalogNewReleasesPage{}, newCoreError(CodeProtocol, "catalog.new_releases.cursor", err)
		}
		page.Cursor = next
	}
	return page, nil
}

func validateCatalogNewReleasesPage(page *CatalogNewReleasesPage) error {
	if page == nil || (page.Date != "" && !validCatalogDate(page.Date)) ||
		len(page.Dates) > maxCatalogNewReleaseDays || len(page.Items) > maxCatalogNewReleaseItems {
		return errors.New("new-release page exceeds its bounds")
	}
	if page.Dates == nil {
		page.Dates = []string{}
	}
	if page.Items == nil {
		page.Items = []CatalogNewRelease{}
	}
	for index, date := range page.Dates {
		if !validCatalogDate(date) {
			return fmt.Errorf("calendar date %d is invalid", index+1)
		}
	}
	for index := range page.Items {
		item := &page.Items[index]
		item.SeriesID = strings.TrimSpace(item.SeriesID)
		item.Title = strings.TrimSpace(item.Title)
		item.Description = normalizeV103DisplayText(item.Description)
		if !validV103SeriesID(item.SeriesID) || item.SeriesID == "0" || item.Title == "" ||
			len(item.Title) > maxCatalogNewReleaseTextBytes || hasControlChars(item.Title) ||
			len(item.Description) > 2048 || hasControlChars(item.Description) ||
			len(item.Heat) > maxCatalogNewReleaseTextBytes || hasControlChars(item.Heat) ||
			len(item.Note) > maxCatalogNewReleaseTextBytes || hasControlChars(item.Note) ||
			item.EpisodeCount < 0 || item.EpisodeCount > 100000 ||
			len(item.Categories) > maxCatalogNewReleaseCategories {
			return fmt.Errorf("new-release item %d has invalid fields", index+1)
		}
		if err := validateCatalogNewReleaseURL(item.CoverURL); err != nil {
			return fmt.Errorf("new-release item %d cover: %w", index+1, err)
		}
		if item.Categories == nil {
			item.Categories = []string{}
		}
		for categoryIndex, category := range item.Categories {
			if strings.TrimSpace(category) == "" || len(category) > 128 || hasControlChars(category) {
				return fmt.Errorf("new-release item %d category %d is invalid", index+1, categoryIndex+1)
			}
			item.Categories[categoryIndex] = strings.TrimSpace(category)
		}
	}
	return nil
}

func validateCatalogNewReleaseURL(value string) error {
	if value == "" {
		return nil
	}
	parsed, err := url.Parse(value)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") ||
		parsed.Host == "" || parsed.User != nil || len(value) > 2048 || hasControlChars(value) {
		return errors.New("URL must be an absolute HTTP(S) URL without user information")
	}
	return nil
}

func catalogNewReleaseURLExpiry(raw string) time.Time {
	parsed, err := url.Parse(raw)
	if err != nil {
		return time.Time{}
	}
	value := parsed.Query().Get("x-expires")
	if value == "" {
		return time.Time{}
	}
	seconds, err := strconv.ParseInt(value, 10, 64)
	if err != nil || seconds <= 0 {
		return time.Time{}
	}
	return time.Unix(seconds, 0)
}
