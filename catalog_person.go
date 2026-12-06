package core

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	maxCatalogPersonIDBytes         = 25
	maxCatalogPersonCursorBytes     = 4096
	maxCatalogPersonNextCursorBytes = 1024
	maxCatalogPersonItems           = 18
	maxCatalogPersonTextBytes       = 512
	maxCatalogPersonTags            = 32
)

type CatalogPerson struct {
	UserID      string   `json:"user_id"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	AvatarURL   string   `json:"avatar_url,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	Labels      []string `json:"labels,omitempty"`
	Followers   int64    `json:"followers,omitempty"`
	Likes       int64    `json:"likes,omitempty"`
}

type CatalogPersonWork struct {
	SeriesID       string    `json:"series_id"`
	Title          string    `json:"title"`
	Description    string    `json:"description,omitempty"`
	CoverURL       string    `json:"cover_url,omitempty"`
	CoverExpiresAt time.Time `json:"cover_expires_at,omitempty"`
	EpisodeCount   int       `json:"episode_count,omitempty"`
	Tags           []string  `json:"tags,omitempty"`
	Heat           int64     `json:"heat,omitempty"`
	Plays          int64     `json:"plays,omitempty"`
}

type CatalogPersonWorksTab struct {
	Tab int `json:"tab"`
	Sub int `json:"sub"`
}

type CatalogPersonWorksResult struct {
	Items      []CatalogPersonWork `json:"items"`
	HasMore    bool                `json:"has_more"`
	NextCursor string              `json:"-"`
}

type CatalogPersonWorksPage struct {
	Items   []CatalogPersonWork `json:"items"`
	HasMore bool                `json:"has_more"`
	Cursor  string              `json:"cursor,omitempty"`
}

// PersonProtocol supplies profile and profile-works request adapters.
// Builders do no I/O; Client owns signing, bounded transport and lifecycle.
type PersonProtocol interface {
	BuildPersonProfileRequest(profile DeviceProfile, userID string, now time.Time) (*http.Request, error)
	ParsePersonProfileResponse(statusCode int, body []byte) (CatalogPerson, error)
	BuildPersonWorksTabsRequest(profile DeviceProfile, userID string, now time.Time) (*http.Request, error)
	ParsePersonWorksTabsResponse(statusCode int, body []byte) (CatalogPersonWorksTab, bool, error)
	BuildPersonWorksRequest(profile DeviceProfile, userID, cursor string, tab CatalogPersonWorksTab, now time.Time) (*http.Request, error)
	ParsePersonWorksResponse(statusCode int, body []byte) (CatalogPersonWorksResult, error)
}

type catalogPersonWorksCursor struct {
	Version int                   `json:"v"`
	UserID  string                `json:"u"`
	Next    string                `json:"n"`
	Tab     CatalogPersonWorksTab `json:"t"`
}

func validCatalogPersonID(value string) bool {
	if value == "" || len(value) > maxCatalogPersonIDBytes {
		return false
	}
	nonZero := false
	for _, ch := range value {
		if ch < '0' || ch > '9' {
			return false
		}
		if ch != '0' {
			nonZero = true
		}
	}
	return nonZero
}

func validCatalogPersonWorksTab(tab CatalogPersonWorksTab) bool {
	return tab.Tab >= 0 && tab.Tab <= 1000 && tab.Sub >= 0 && tab.Sub <= 1000
}

func encodeCatalogPersonWorksCursor(cursor catalogPersonWorksCursor) (string, error) {
	if cursor.Version != 1 || !validCatalogPersonID(cursor.UserID) || cursor.Next == "" ||
		len(cursor.Next) > maxCatalogPersonNextCursorBytes || hasControlChars(cursor.Next) ||
		!validCatalogPersonWorksTab(cursor.Tab) {
		return "", errors.New("person-works cursor state is invalid")
	}
	raw, err := json.Marshal(cursor)
	if err != nil {
		return "", err
	}
	token := "pw1." + base64.RawURLEncoding.EncodeToString(raw)
	if len(token) > maxCatalogPersonCursorBytes {
		return "", errors.New("person-works cursor exceeds its size limit")
	}
	return token, nil
}

func decodeCatalogPersonWorksCursor(token string) (catalogPersonWorksCursor, error) {
	invalid := errors.New("person-works cursor is invalid")
	if token == "" {
		return catalogPersonWorksCursor{}, nil
	}
	if len(token) > maxCatalogPersonCursorBytes || !strings.HasPrefix(token, "pw1.") {
		return catalogPersonWorksCursor{}, invalid
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(token, "pw1."))
	if err != nil {
		return catalogPersonWorksCursor{}, invalid
	}
	var cursor catalogPersonWorksCursor
	if json.Unmarshal(raw, &cursor) != nil || cursor.Version != 1 || !validCatalogPersonID(cursor.UserID) ||
		cursor.Next == "" || len(cursor.Next) > maxCatalogPersonNextCursorBytes || hasControlChars(cursor.Next) ||
		!validCatalogPersonWorksTab(cursor.Tab) {
		return catalogPersonWorksCursor{}, invalid
	}
	return cursor, nil
}

// Person loads the public profile of an actor or character by user ID.
func (c *Client) Person(ctx context.Context, userID string) (CatalogPerson, error) {
	const op = "catalog.person"
	if c == nil || ctx == nil {
		return CatalogPerson{}, newCoreError(CodeInvalidArgument, op, errors.New("client and context are required"))
	}
	if !validCatalogPersonID(userID) || strings.TrimSpace(userID) != userID {
		return CatalogPerson{}, newCoreError(CodeInvalidArgument, op, errors.New("user ID must be a positive decimal identifier"))
	}
	if c.personProtocol == nil {
		return CatalogPerson{}, newCoreError(CodeProtocolUnavailable, op, nil)
	}
	if c.signer == nil {
		return CatalogPerson{}, newCoreError(CodeSignerUnavailable, op, nil)
	}
	var result CatalogPerson
	err := c.withDeviceRecoveryOperationBudget(ctx, func(budgeted context.Context) error {
		profile, err := c.ensureActiveDevice(budgeted)
		if err != nil {
			return err
		}
		body, err := c.doPersonSignedRequest(budgeted, op, profile, http.MethodGet, func(now time.Time) (*http.Request, error) {
			return c.personProtocol.BuildPersonProfileRequest(profile, userID, now)
		})
		if err != nil {
			return err
		}
		result, err = c.personProtocol.ParsePersonProfileResponse(http.StatusOK, body)
		if err != nil {
			return newCoreError(CodeProtocol, op+".parse", err)
		}
		if result.UserID == "" {
			result.UserID = userID
		}
		if result.UserID != userID {
			return newCoreError(CodeProtocol, op+".validate", errors.New("profile response belongs to a different user"))
		}
		if strings.TrimSpace(result.Name) == "" {
			return newCoreError(CodeContentUnavailable, op, errors.New("profile name is unavailable"))
		}
		if err := validateCatalogPerson(&result); err != nil {
			return newCoreError(CodeProtocol, op+".validate", err)
		}
		return nil
	})
	return result, err
}

// PersonWorks loads a page of short dramas from a public profile.
// Its opaque cursor binds the user ID and the device-discovered works tab.
func (c *Client) PersonWorks(ctx context.Context, userID, token string) (CatalogPersonWorksPage, error) {
	const op = "catalog.person_works"
	if c == nil || ctx == nil {
		return CatalogPersonWorksPage{}, newCoreError(CodeInvalidArgument, op, errors.New("client and context are required"))
	}
	if !validCatalogPersonID(userID) || strings.TrimSpace(userID) != userID {
		return CatalogPersonWorksPage{}, newCoreError(CodeInvalidArgument, op, errors.New("user ID must be a positive decimal identifier"))
	}
	if c.personProtocol == nil {
		return CatalogPersonWorksPage{}, newCoreError(CodeProtocolUnavailable, op, nil)
	}
	if c.signer == nil {
		return CatalogPersonWorksPage{}, newCoreError(CodeSignerUnavailable, op, nil)
	}
	cursor, err := decodeCatalogPersonWorksCursor(token)
	if err != nil {
		return CatalogPersonWorksPage{}, newCoreError(CodeInvalidArgument, op+".cursor", err)
	}
	if token != "" && cursor.UserID != userID {
		return CatalogPersonWorksPage{}, newCoreError(CodeInvalidArgument, op+".cursor", errors.New("cursor belongs to a different person"))
	}
	var page CatalogPersonWorksPage
	err = c.withDeviceRecoveryOperationBudgetLimit(ctx, "catalog.person_works", c.personWorksRequestBudget, func(budgeted context.Context) error {
		profile, err := c.ensureActiveDevice(budgeted)
		if err != nil {
			return err
		}
		tab, next := cursor.Tab, cursor.Next
		if token == "" {
			tabsBody, err := c.doPersonSignedRequest(budgeted, op+".tabs", profile, http.MethodPost, func(now time.Time) (*http.Request, error) {
				return c.personProtocol.BuildPersonWorksTabsRequest(profile, userID, now)
			})
			if err != nil {
				return err
			}
			var found bool
			tab, found, err = c.personProtocol.ParsePersonWorksTabsResponse(http.StatusOK, tabsBody)
			if err != nil {
				return newCoreError(CodeProtocol, op+".tabs.parse", err)
			}
			if !found {
				page.Items = []CatalogPersonWork{}
				return nil
			}
		}
		worksBody, err := c.doPersonSignedRequest(budgeted, op, profile, http.MethodPost, func(now time.Time) (*http.Request, error) {
			return c.personProtocol.BuildPersonWorksRequest(profile, userID, next, tab, now)
		})
		if err != nil {
			return err
		}
		result, err := c.personProtocol.ParsePersonWorksResponse(http.StatusOK, worksBody)
		if err != nil {
			return newCoreError(CodeProtocol, op+".parse", err)
		}
		page = CatalogPersonWorksPage{Items: result.Items, HasMore: result.HasMore}
		if err := validateCatalogPersonWorksPage(&page); err != nil {
			return newCoreError(CodeProtocol, op+".validate", err)
		}
		if result.HasMore {
			if result.NextCursor == "" || len(result.Items) == 0 || (token != "" && result.NextCursor == cursor.Next) {
				return newCoreError(CodeProtocol, op+".cursor", errors.New("works response cannot be continued safely"))
			}
			page.Cursor, err = encodeCatalogPersonWorksCursor(catalogPersonWorksCursor{Version: 1, UserID: userID, Next: result.NextCursor, Tab: tab})
			if err != nil {
				return newCoreError(CodeProtocol, op+".cursor", err)
			}
		}
		return nil
	})
	return page, err
}

func (c *Client) doPersonSignedRequest(ctx context.Context, op string, profile DeviceProfile, method string, build func(time.Time) (*http.Request, error)) ([]byte, error) {
	req, buildErr := build(c.clock())
	guardRequestBodyClose(req)
	defer closeRequestBody(req)
	if buildErr != nil {
		return nil, newCoreError(CodeProtocol, op+".build", buildErr)
	}
	if err := validateBuiltRequest(req, method); err != nil {
		return nil, newCoreError(CodeProtocol, op+".build", err)
	}
	signed, err := c.signRequest(ctx, req, profile)
	if err != nil {
		return nil, err
	}
	response, err := c.doWithPolicy(ctx, signed, requestPolicy{signed: true})
	if err != nil {
		return nil, err
	}
	body, err := readAndCloseResponse(response)
	if err != nil {
		return nil, err
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, newCoreError(CodeHTTPStatus, op, fmt.Errorf("person request returned HTTP %d", response.StatusCode))
	}
	return body, nil
}

func validateCatalogPerson(person *CatalogPerson) error {
	if person == nil || !validCatalogPersonID(person.UserID) || len(person.Name) > maxCatalogPersonTextBytes ||
		hasControlChars(person.Name) || len(person.Description) > 4096 || person.Followers < 0 || person.Likes < 0 ||
		len(person.Tags) > maxCatalogPersonTags || len(person.Labels) > maxCatalogPersonTags {
		return errors.New("person profile exceeds its bounds")
	}
	person.Name = strings.TrimSpace(person.Name)
	if person.Name == "" {
		return errors.New("person name is empty")
	}
	person.Description = strings.Join(strings.Fields(person.Description), " ")
	if hasControlChars(person.Description) {
		return errors.New("person description contains invalid characters")
	}
	if err := validateCatalogPersonURL(person.AvatarURL); err != nil {
		return fmt.Errorf("person avatar: %w", err)
	}
	if person.Tags == nil {
		person.Tags = []string{}
	}
	if person.Labels == nil {
		person.Labels = []string{}
	}
	for _, list := range []*[]string{&person.Tags, &person.Labels} {
		for i, v := range *list {
			v = strings.TrimSpace(v)
			if v == "" || len(v) > 128 || hasControlChars(v) {
				return fmt.Errorf("person label %d is invalid", i+1)
			}
			(*list)[i] = v
		}
	}
	return nil
}

func validateCatalogPersonWorksPage(page *CatalogPersonWorksPage) error {
	if page == nil || len(page.Items) > maxCatalogPersonItems {
		return errors.New("person-works page exceeds its item limit")
	}
	if page.Items == nil {
		page.Items = []CatalogPersonWork{}
	}
	for i := range page.Items {
		item := &page.Items[i]
		item.SeriesID = strings.TrimSpace(item.SeriesID)
		item.Title = strings.TrimSpace(item.Title)
		item.Description = strings.Join(strings.Fields(item.Description), " ")
		if !validV103SeriesID(item.SeriesID) || item.SeriesID == "0" || item.Title == "" ||
			len(item.Title) > maxCatalogPersonTextBytes || hasControlChars(item.Title) || len(item.Description) > 4096 ||
			hasControlChars(item.Description) || item.EpisodeCount < 0 || item.EpisodeCount > 100000 ||
			item.Heat < 0 || item.Plays < 0 || len(item.Tags) > maxCatalogPersonTags {
			return fmt.Errorf("person work %d has invalid fields", i+1)
		}
		if err := validateCatalogPersonURL(item.CoverURL); err != nil {
			return fmt.Errorf("person work %d cover: %w", i+1, err)
		}
		if item.Tags == nil {
			item.Tags = []string{}
		}
		for j, tag := range item.Tags {
			tag = strings.TrimSpace(tag)
			if tag == "" || len(tag) > 128 || hasControlChars(tag) {
				return fmt.Errorf("person work %d tag %d is invalid", i+1, j+1)
			}
			item.Tags[j] = tag
		}
	}
	if !page.HasMore {
		page.Cursor = ""
	}
	return nil
}

func validateCatalogPersonURL(value string) error {
	if value == "" {
		return nil
	}
	parsed, err := url.Parse(value)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" || parsed.User != nil || len(value) > 2048 || hasControlChars(value) {
		return errors.New("URL must be an absolute HTTP(S) URL without user information")
	}
	return nil
}
