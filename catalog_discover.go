package core

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const (
	maxCatalogDiscoverCursorBytes  = 4096
	maxCatalogDiscoverSessionBytes = 256
	maxCatalogDiscoverOffset       = 100000
	maxCatalogDiscoverItems        = 100
)

// CatalogDiscoverOptions selects one anonymous bookmall channel and page.
// Channel defaults to 推荐. Cursor is an opaque Core-owned continuation token.
type CatalogDiscoverOptions struct {
	Channel string
	Cursor  string
}

// CatalogDiscoverChannel is normalized channel metadata for the v1.0.3
// bookmall query. RequestTab and ResponseTab differ for 推荐.
type CatalogDiscoverChannel struct {
	Name        string
	RequestTab  string
	ResponseTab int
	BottomTab   string
}

// CatalogDiscoverContinuation is the service-issued cell/session continuation.
// It is carried inside a bounded opaque Core cursor, never persisted to profile.
type CatalogDiscoverContinuation struct {
	CellID         string
	SessionID      string
	ClientTemplate string
	ShowType       string
	TabType        string
	Offset         int
}

// CatalogDiscoverTab contains preloaded cards and an optional unlimited-feed
// continuation discovered in the tab response.
type CatalogDiscoverTab struct {
	Items        []CatalogItem
	HasMore      bool
	Continuation *CatalogDiscoverContinuation
}

// CatalogDiscoverChange is one page returned by bookmall cell/change.
type CatalogDiscoverChange struct {
	Items      []CatalogItem
	HasMore    bool
	NextOffset int
	SessionID  string
}

// CatalogDiscoveryProtocol owns bookmall wire encoding and parsing; Core owns
// device lifecycle, signing, request budgets and bounded transport.
type CatalogDiscoveryProtocol interface {
	ResolveDiscoverChannel(name string) (CatalogDiscoverChannel, error)
	BuildDiscoverTabRequest(profile DeviceProfile, channel CatalogDiscoverChannel, now time.Time) (*http.Request, error)
	ParseDiscoverTabResponse(statusCode int, body []byte, channel CatalogDiscoverChannel) (CatalogDiscoverTab, error)
	BuildDiscoverCellChangeRequest(profile DeviceProfile, next CatalogDiscoverContinuation, now time.Time) (*http.Request, error)
	ParseDiscoverCellChangeResponse(statusCode int, body []byte) (CatalogDiscoverChange, error)
}

// DiscoverCatalog loads the first or next page of a bookmall channel.
// The first page may require two signed GETs (tab + cell/change); both share
// one operation budget and one active anonymous device profile.
func (c *Client) DiscoverCatalog(ctx context.Context, options CatalogDiscoverOptions) (CatalogPage, error) {
	const operation = "catalog.discover"
	if c == nil || ctx == nil {
		return CatalogPage{}, newCoreError(CodeInvalidArgument, operation, errors.New("client and context are required"))
	}
	if c.catalogDiscoveryProtocol == nil {
		return CatalogPage{}, newCoreError(CodeProtocolUnavailable, operation, nil)
	}
	if c.signer == nil {
		return CatalogPage{}, newCoreError(CodeSignerUnavailable, operation, nil)
	}
	if len(options.Cursor) > maxCatalogDiscoverCursorBytes {
		return CatalogPage{}, newCoreError(CodeInvalidArgument, operation, errors.New("discover cursor exceeds its size limit"))
	}
	if len(options.Channel) > 64 || hasControlChars(options.Channel) {
		return CatalogPage{}, newCoreError(CodeInvalidArgument, operation, errors.New("discover channel is invalid"))
	}

	var continuation *CatalogDiscoverContinuation
	cursorChannel := ""
	if options.Cursor != "" {
		decoded, channel, err := decodeCatalogDiscoverCursor(options.Cursor)
		if err != nil {
			return CatalogPage{}, newCoreError(CodeInvalidArgument, operation, err)
		}
		continuation = &decoded
		cursorChannel = channel
	}
	channelName := strings.TrimSpace(options.Channel)
	if channelName == "" && continuation != nil {
		channelName = cursorChannel
	}
	channel, err := c.catalogDiscoveryProtocol.ResolveDiscoverChannel(channelName)
	if err != nil {
		return CatalogPage{}, newCoreError(CodeInvalidArgument, operation+".channel", err)
	}
	if continuation != nil && cursorChannel != channel.Name {
		return CatalogPage{}, newCoreError(CodeInvalidArgument, operation+".cursor", errors.New("discover cursor belongs to another channel"))
	}

	var result CatalogPage
	err = c.withDeviceRecoveryOperationBudget(ctx, func(budgeted context.Context) error {
		profile, err := c.ensureActiveDevice(budgeted)
		if err != nil {
			return err
		}
		fetch := func(request *http.Request, stage string) ([]byte, error) {
			defer closeRequestBody(request)
			if err := validateBuiltRequest(request, http.MethodGet); err != nil {
				return nil, newCoreError(CodeProtocol, operation+"."+stage+".build", err)
			}
			signed, err := c.signRequest(budgeted, request, profile)
			if err != nil {
				return nil, err
			}
			response, err := c.doWithPolicy(budgeted, signed, requestPolicy{signed: true})
			if err != nil {
				return nil, err
			}
			body, err := readAndCloseResponse(response)
			if err != nil {
				return nil, err
			}
			if response.StatusCode < 200 || response.StatusCode >= 300 {
				return nil, newCoreError(CodeHTTPStatus, operation+"."+stage, fmt.Errorf("catalog request returned HTTP %d", response.StatusCode))
			}
			return body, nil
		}

		if continuation != nil {
			request, err := c.catalogDiscoveryProtocol.BuildDiscoverCellChangeRequest(profile, *continuation, c.clock())
			if err != nil {
				return newCoreError(CodeProtocol, operation+".cell_change.build", err)
			}
			body, err := fetch(request, "cell_change")
			if err != nil {
				return err
			}
			change, err := c.catalogDiscoveryProtocol.ParseDiscoverCellChangeResponse(http.StatusOK, body)
			if err != nil {
				return newCoreError(CodeProtocol, operation+".cell_change.parse", err)
			}
			result, err = finishCatalogDiscoverPage(change.Items, *continuation, change, channel.Name)
			if err != nil {
				return newCoreError(CodeProtocol, operation+".cursor", err)
			}
			return nil
		}

		request, err := c.catalogDiscoveryProtocol.BuildDiscoverTabRequest(profile, channel, c.clock())
		if err != nil {
			return newCoreError(CodeProtocol, operation+".tab.build", err)
		}
		body, err := fetch(request, "tab")
		if err != nil {
			return err
		}
		tab, err := c.catalogDiscoveryProtocol.ParseDiscoverTabResponse(http.StatusOK, body, channel)
		if err != nil {
			return newCoreError(CodeProtocol, operation+".tab.parse", err)
		}
		if len(tab.Items) > maxCatalogDiscoverItems {
			return newCoreError(CodeProtocol, operation+".tab.parse", errors.New("discover tab exceeds its item limit"))
		}
		if tab.Continuation == nil {
			items := mergeCatalogDiscoverItems(nil, tab.Items)
			if len(items) == 0 {
				return newCoreError(CodeContentUnavailable, operation, errors.New("discover tab has no usable catalog items or continuation"))
			}
			result = CatalogPage{Items: items}
			return nil
		}
		next := *tab.Continuation
		next.Offset = 0
		request, err = c.catalogDiscoveryProtocol.BuildDiscoverCellChangeRequest(profile, next, c.clock())
		if err != nil {
			return newCoreError(CodeProtocol, operation+".cell_change.build", err)
		}
		body, err = fetch(request, "cell_change")
		if err != nil {
			return err
		}
		change, err := c.catalogDiscoveryProtocol.ParseDiscoverCellChangeResponse(http.StatusOK, body)
		if err != nil {
			return newCoreError(CodeProtocol, operation+".cell_change.parse", err)
		}
		items := mergeCatalogDiscoverItems(tab.Items, change.Items)
		result, err = finishCatalogDiscoverPage(items, next, change, channel.Name)
		if err != nil {
			return newCoreError(CodeProtocol, operation+".cursor", err)
		}
		return nil
	})
	if err != nil {
		return CatalogPage{}, err
	}
	return result, nil
}

func finishCatalogDiscoverPage(items []CatalogItem, current CatalogDiscoverContinuation, change CatalogDiscoverChange, channel string) (CatalogPage, error) {
	page := CatalogPage{Items: mergeCatalogDiscoverItems(nil, items)}
	if !change.HasMore {
		return page, nil
	}
	if len(change.Items) == 0 {
		return CatalogPage{}, errors.New("discover response claims more pages without items")
	}
	if change.NextOffset <= current.Offset || change.NextOffset > maxCatalogDiscoverOffset {
		return CatalogPage{}, errors.New("discover next offset is not advancing or exceeds its limit")
	}
	next := current
	next.Offset = change.NextOffset
	if change.SessionID != "" {
		next.SessionID = change.SessionID
	}
	cursor, err := encodeCatalogDiscoverCursor(channel, next)
	if err != nil {
		return CatalogPage{}, err
	}
	page.Cursor = cursor
	page.HasMore = true
	return page, nil
}

func mergeCatalogDiscoverItems(base, extra []CatalogItem) []CatalogItem {
	seen := make(map[string]struct{}, len(base)+len(extra))
	items := make([]CatalogItem, 0, len(base)+len(extra))
	for _, item := range append(append([]CatalogItem(nil), base...), extra...) {
		if item.ID == "" || item.Title == "" {
			continue
		}
		if _, ok := seen[item.ID]; ok {
			continue
		}
		seen[item.ID] = struct{}{}
		items = append(items, item)
		if len(items) >= maxCatalogDiscoverItems {
			break
		}
	}
	return items
}

type catalogDiscoverCursorPayload struct {
	Channel        string
	CellID         string
	SessionID      string
	ClientTemplate string
	ShowType       string
	TabType        string
	Offset         int
}

func encodeCatalogDiscoverCursor(channel string, next CatalogDiscoverContinuation) (string, error) {
	if channel == "" || len(channel) > 64 || hasControlChars(channel) ||
		!validV103SeriesID(next.CellID) || !validDiscoverTypeCode(next.TabType) || !validDiscoverTypeCode(next.ShowType) ||
		next.Offset <= 0 || next.Offset > maxCatalogDiscoverOffset ||
		next.SessionID == "" || len(next.SessionID) > maxCatalogDiscoverSessionBytes ||
		hasControlChars(next.SessionID) || len(next.ClientTemplate) > 32 || hasControlChars(next.ClientTemplate) {
		return "", errors.New("discover cursor state is invalid")
	}
	payload, err := json.Marshal(catalogDiscoverCursorPayload{
		Channel: channel, CellID: next.CellID, SessionID: next.SessionID,
		ClientTemplate: next.ClientTemplate, ShowType: next.ShowType,
		TabType: next.TabType, Offset: next.Offset,
	})
	if err != nil {
		return "", err
	}
	token := "d1." + base64.RawURLEncoding.EncodeToString(payload)
	if len(token) > maxCatalogDiscoverCursorBytes {
		return "", errors.New("discover cursor exceeds its size limit")
	}
	return token, nil
}

func decodeCatalogDiscoverCursor(token string) (CatalogDiscoverContinuation, string, error) {
	bad := errors.New("discover cursor is invalid")
	payload, ok := strings.CutPrefix(token, "d1.")
	if !ok || payload == "" || len(token) > maxCatalogDiscoverCursorBytes {
		return CatalogDiscoverContinuation{}, "", bad
	}
	raw, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil || len(raw) > maxCatalogDiscoverCursorBytes {
		return CatalogDiscoverContinuation{}, "", bad
	}
	var cur catalogDiscoverCursorPayload
	if err := json.Unmarshal(raw, &cur); err != nil {
		return CatalogDiscoverContinuation{}, "", bad
	}
	if cur.Channel == "" || len(cur.Channel) > 64 || hasControlChars(cur.Channel) ||
		!validV103SeriesID(cur.CellID) || !validDiscoverTypeCode(cur.TabType) || !validDiscoverTypeCode(cur.ShowType) ||
		cur.Offset <= 0 || cur.Offset > maxCatalogDiscoverOffset ||
		cur.SessionID == "" || len(cur.SessionID) > maxCatalogDiscoverSessionBytes ||
		hasControlChars(cur.SessionID) || len(cur.ClientTemplate) > 32 || hasControlChars(cur.ClientTemplate) {
		return CatalogDiscoverContinuation{}, "", bad
	}
	return CatalogDiscoverContinuation{
		CellID: cur.CellID, SessionID: cur.SessionID, ClientTemplate: cur.ClientTemplate,
		ShowType: cur.ShowType, TabType: cur.TabType, Offset: cur.Offset,
	}, cur.Channel, nil
}
