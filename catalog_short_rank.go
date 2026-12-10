package core

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const (
	ShortRankActors          = "ranklist_celebrity"
	maxShortRankOffset       = 100000
	maxShortRankSeenIDs      = 100
	maxShortRankSessionBytes = 256
	maxShortRankTokenBytes   = 4096
	maxShortRankItems        = 20
	maxShortRankSelectors    = 20
	maxShortRankTextBytes    = 256
)

var shortRankSelectorPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

// CatalogShortRankOptions selects a public short-drama ranking. A continuation
// cursor owns its content and board selection and cannot be reused elsewhere.
type CatalogShortRankOptions struct {
	Content string
	Board   string
	Cursor  string
}

// CatalogRankContent is one top-level ranking category and its available boards.
type CatalogRankContent struct {
	ID       string             `json:"id"`
	Name     string             `json:"name"`
	Selected bool               `json:"selected,omitempty"`
	Boards   []CatalogRankBoard `json:"boards"`
}

// CatalogRankBoard is one sub-ranking such as recommended or most watched.
type CatalogRankBoard struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Selected bool   `json:"selected,omitempty"`
}

// CatalogRankChange describes an actor's movement from the prior ranking.
type CatalogRankChange struct {
	Kind   int `json:"kind"`
	Places int `json:"places,omitempty"`
}

// CatalogShortRankItem is either a short-drama work row or an actor row.
type CatalogShortRankItem struct {
	Position     int                `json:"position"`
	Rank         int                `json:"rank,omitempty"`
	SeriesID     string             `json:"series_id,omitempty"`
	Title        string             `json:"title,omitempty"`
	CoverURL     string             `json:"cover_url,omitempty"`
	EpisodeCount int                `json:"episode_count,omitempty"`
	Score        string             `json:"score,omitempty"`
	Promoted     bool               `json:"promoted,omitempty"`
	ActorID      string             `json:"actor_id,omitempty"`
	UserID       string             `json:"user_id,omitempty"`
	Actor        string             `json:"actor,omitempty"`
	AvatarURL    string             `json:"avatar_url,omitempty"`
	Intro        string             `json:"intro,omitempty"`
	Details      []string           `json:"details,omitempty"`
	Change       *CatalogRankChange `json:"change,omitempty"`
}

// CatalogShortRankResponse is the adapter's decoded upstream page before Core
// adds its own opaque continuation cursor.
type CatalogShortRankResponse struct {
	Contents   []CatalogRankContent   `json:"contents"`
	Items      []CatalogShortRankItem `json:"items"`
	NextOffset int                    `json:"-"`
	HasMore    bool                   `json:"has_more"`
	SessionID  string                 `json:"-"`
	Version    string                 `json:"version,omitempty"`
}

// CatalogShortRankPage is one stable, player-independent ranking page.
type CatalogShortRankPage struct {
	Contents []CatalogRankContent   `json:"contents"`
	Content  string                 `json:"content"`
	Board    string                 `json:"board"`
	Version  string                 `json:"version,omitempty"`
	Items    []CatalogShortRankItem `json:"items"`
	HasMore  bool                   `json:"has_more"`
	Cursor   string                 `json:"cursor,omitempty"`
}

type shortRankCursor struct {
	Version int      `json:"v"`
	Offset  int      `json:"o"`
	Seen    []string `json:"s,omitempty"`
	Session string   `json:"x,omitempty"`
	Content string   `json:"c"`
	Board   string   `json:"b,omitempty"`
}

func encodeShortRankCursor(cursor shortRankCursor) (string, error) {
	if cursor.Version != 1 || cursor.Offset < 0 || cursor.Offset > maxShortRankOffset ||
		!validShortRankSelector(cursor.Content) || (cursor.Board != "" && !validShortRankSelector(cursor.Board)) ||
		len(cursor.Seen) > maxShortRankSeenIDs || len(cursor.Session) > maxShortRankSessionBytes ||
		hasControlChars(cursor.Session) {
		return "", errors.New("short-rank cursor is invalid")
	}
	seen := make(map[string]struct{}, len(cursor.Seen))
	for _, id := range cursor.Seen {
		if !shortRankDigits(id) {
			return "", errors.New("short-rank cursor contains an invalid seen ID")
		}
		if _, exists := seen[id]; exists {
			return "", errors.New("short-rank cursor contains duplicate seen IDs")
		}
		seen[id] = struct{}{}
	}
	raw, err := json.Marshal(cursor)
	if err != nil {
		return "", err
	}
	token := "sr1." + base64.RawURLEncoding.EncodeToString(raw)
	if len(token) > maxShortRankTokenBytes {
		return "", errors.New("short-rank cursor exceeds its size limit")
	}
	return token, nil
}

func decodeShortRankCursor(token string) (shortRankCursor, error) {
	if token == "" {
		return shortRankCursor{}, nil
	}
	invalid := errors.New("short-rank cursor is invalid")
	if len(token) > maxShortRankTokenBytes || !strings.HasPrefix(token, "sr1.") {
		return shortRankCursor{}, invalid
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(token, "sr1."))
	if err != nil {
		return shortRankCursor{}, invalid
	}
	var cursor shortRankCursor
	if json.Unmarshal(raw, &cursor) != nil || cursor.Version != 1 ||
		cursor.Offset <= 0 || cursor.Offset > maxShortRankOffset ||
		!validShortRankSelector(cursor.Content) ||
		(cursor.Board != "" && !validShortRankSelector(cursor.Board)) ||
		len(cursor.Seen) == 0 || len(cursor.Seen) > maxShortRankSeenIDs ||
		len(cursor.Session) == 0 || len(cursor.Session) > maxShortRankSessionBytes ||
		hasControlChars(cursor.Session) {
		return shortRankCursor{}, invalid
	}
	seen := make(map[string]struct{}, len(cursor.Seen))
	for _, id := range cursor.Seen {
		if !shortRankDigits(id) {
			return shortRankCursor{}, invalid
		}
		if _, exists := seen[id]; exists {
			return shortRankCursor{}, invalid
		}
		seen[id] = struct{}{}
	}
	return cursor, nil
}

func validShortRankSelector(value string) bool {
	return shortRankSelectorPattern.MatchString(value)
}

func shortRankDigits(value string) bool {
	if value == "" || len(value) > 25 {
		return false
	}
	for _, char := range value {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}

// ShortRank loads one public short-drama ranking page. Device lifecycle,
// signing, bounded I/O and redirect policy remain shared with Core.
func (c *Client) ShortRank(ctx context.Context, options CatalogShortRankOptions) (CatalogShortRankPage, error) {
	if c == nil || ctx == nil {
		return CatalogShortRankPage{}, newCoreError(CodeInvalidArgument, "catalog.short_rank", errors.New("client and context are required"))
	}
	if c.catalogExtrasProtocol == nil {
		return CatalogShortRankPage{}, newCoreError(CodeProtocolUnavailable, "catalog.short_rank", nil)
	}
	if c.signer == nil {
		return CatalogShortRankPage{}, newCoreError(CodeSignerUnavailable, "catalog.short_rank", nil)
	}
	content, board := strings.TrimSpace(options.Content), strings.TrimSpace(options.Board)
	cursor, err := decodeShortRankCursor(options.Cursor)
	if err != nil {
		return CatalogShortRankPage{}, newCoreError(CodeInvalidArgument, "catalog.short_rank.cursor", err)
	}
	if options.Cursor != "" {
		if (content != "" && content != cursor.Content) || (board != "" && board != cursor.Board) {
			return CatalogShortRankPage{}, newCoreError(CodeInvalidArgument, "catalog.short_rank.cursor", errors.New("cursor belongs to a different content or board"))
		}
		content, board = cursor.Content, cursor.Board
	}
	if content == "" {
		content = "all"
	}
	if !validShortRankSelector(content) || (board != "" && !validShortRankSelector(board)) {
		return CatalogShortRankPage{}, newCoreError(CodeInvalidArgument, "catalog.short_rank", errors.New("content or board selector is invalid"))
	}

	var page CatalogShortRankPage
	err = c.withDeviceRecoveryOperationBudget(ctx, func(budgeted context.Context) error {
		profile, err := c.ensureActiveDevice(budgeted)
		if err != nil {
			return err
		}
		request, buildErr := c.catalogExtrasProtocol.BuildShortRankRequest(
			profile, content, board, cursor.Offset, cursor.Seen, cursor.Session, c.clock(),
		)
		if buildErr != nil {
			closeRequestBody(request)
			return newCoreError(CodeProtocol, "catalog.short_rank.build", buildErr)
		}
		backupBuilder := c.v103APIBackupBuilder(c.catalogExtrasProtocol, func(v103 V103CatalogProtocol, now time.Time) (*http.Request, error) {
			return v103.BuildShortRankRequest(profile, content, board, cursor.Offset, cursor.Seen, cursor.Session, now)
		})
		statusCode, body, err := c.doSignedCatalogRequestWithFallback(
			budgeted, profile, request, http.MethodGet, "catalog.short_rank", backupBuilder, nil,
		)
		if err != nil {
			return err
		}
		if statusCode < 200 || statusCode >= 300 {
			return newCoreError(CodeHTTPStatus, "catalog.short_rank", fmt.Errorf("short rank returned HTTP %d", statusCode))
		}
		decoded, err := c.catalogExtrasProtocol.ParseShortRankResponse(statusCode, body)
		if err != nil {
			return newCoreError(CodeProtocol, "catalog.short_rank.parse", err)
		}
		if err := validateShortRankResponse(&decoded); err != nil {
			return newCoreError(CodeProtocol, "catalog.short_rank.validate", err)
		}

		selectedContent, selectedBoard := "", ""
		for _, entry := range decoded.Contents {
			if !entry.Selected {
				continue
			}
			selectedContent = entry.ID
			for _, selected := range entry.Boards {
				if selected.Selected {
					selectedBoard = selected.ID
					break
				}
			}
			break
		}
		if selectedContent == "" {
			selectedContent = content
		}
		if selectedBoard == "" {
			selectedBoard = board
		}

		seenSet := make(map[string]struct{}, len(cursor.Seen)+len(decoded.Items))
		for _, id := range cursor.Seen {
			seenSet[id] = struct{}{}
		}
		items := make([]CatalogShortRankItem, 0, len(decoded.Items))
		nextSeen := append([]string(nil), cursor.Seen...)
		for _, item := range decoded.Items {
			id := item.SeriesID
			if id == "" {
				id = item.ActorID
			}
			if _, duplicate := seenSet[id]; duplicate {
				continue
			}
			seenSet[id] = struct{}{}
			item.Position = len(cursor.Seen) + len(items) + 1
			items = append(items, item)
			if id != "" {
				nextSeen = append(nextSeen, id)
			}
		}
		page = CatalogShortRankPage{
			Contents: decoded.Contents,
			Content:  selectedContent,
			Board:    selectedBoard,
			Version:  decoded.Version,
			Items:    items,
			HasMore:  decoded.HasMore,
		}
		if decoded.HasMore {
			// Do not fail a useful page when the opaque cursor would exceed its
			// bounded cumulative de-duplication state; end pagination instead.
			if len(nextSeen) > maxShortRankSeenIDs {
				page.HasMore = false
				return nil
			}
			session := shortRankContinuationSession(cursor.Session, decoded.SessionID)
			if decoded.NextOffset <= cursor.Offset || len(items) == 0 ||
				len(nextSeen) == 0 || session == "" {
				return newCoreError(CodeProtocol, "catalog.short_rank.cursor", errors.New("server pagination state cannot be continued safely"))
			}
			next := shortRankCursor{
				Version: 1,
				Offset:  decoded.NextOffset,
				Seen:    nextSeen,
				Session: session,
				Content: selectedContent,
				Board:   selectedBoard,
			}
			page.Cursor, err = encodeShortRankCursor(next)
			if err != nil {
				return newCoreError(CodeProtocol, "catalog.short_rank.cursor", err)
			}
		}
		return nil
	})
	if err != nil {
		return CatalogShortRankPage{}, err
	}
	if page.Contents == nil {
		page.Contents = []CatalogRankContent{}
	}
	if page.Items == nil {
		page.Items = []CatalogShortRankItem{}
	}
	return page, nil
}

func shortRankContinuationSession(previous, incoming string) string {
	if incoming != "" {
		return incoming
	}
	return previous
}

func validateShortRankResponse(response *CatalogShortRankResponse) error {
	if response == nil || len(response.Contents) > maxShortRankSelectors || len(response.Items) > maxShortRankItems ||
		response.NextOffset < 0 || response.NextOffset > maxShortRankOffset ||
		len(response.SessionID) > maxShortRankSessionBytes || hasControlChars(response.SessionID) ||
		len(response.Version) > maxShortRankTextBytes || hasControlChars(response.Version) {
		return errors.New("short-rank response exceeds its bounds")
	}
	if response.Contents == nil {
		response.Contents = []CatalogRankContent{}
	}
	if response.Items == nil {
		response.Items = []CatalogShortRankItem{}
	}
	for index := range response.Contents {
		content := &response.Contents[index]
		content.Name = normalizeV103DisplayText(content.Name)
		if !validShortRankSelector(content.ID) || len(content.Name) > maxShortRankTextBytes ||
			hasControlChars(content.Name) || len(content.Boards) > maxShortRankSelectors {
			return fmt.Errorf("short-rank content selector %d is invalid", index+1)
		}
		if content.Boards == nil {
			content.Boards = []CatalogRankBoard{}
		}
		for boardIndex := range content.Boards {
			board := &content.Boards[boardIndex]
			board.Name = normalizeV103DisplayText(board.Name)
			if !validShortRankSelector(board.ID) || len(board.Name) > maxShortRankTextBytes || hasControlChars(board.Name) {
				return fmt.Errorf("short-rank board selector %d/%d is invalid", index+1, boardIndex+1)
			}
		}
	}
	for index := range response.Items {
		item := &response.Items[index]
		item.Score = normalizeV103DisplayText(item.Score)
		item.Title = normalizeV103DisplayText(item.Title)
		item.Actor = normalizeV103DisplayText(item.Actor)
		item.Intro = normalizeV103DisplayText(item.Intro)
		for detailIndex := range item.Details {
			item.Details[detailIndex] = normalizeV103DisplayText(item.Details[detailIndex])
		}
		if item.Position != index+1 {
			return fmt.Errorf("short-rank item %d has a non-contiguous position", index+1)
		}
		if len(item.Score) > maxShortRankTextBytes || hasControlChars(item.Score) ||
			len(item.Title) > maxShortRankTextBytes || hasControlChars(item.Title) ||
			len(item.Actor) > maxShortRankTextBytes || hasControlChars(item.Actor) ||
			len(item.Intro) > maxShortRankTextBytes || hasControlChars(item.Intro) ||
			len(item.Details) > 20 {
			return fmt.Errorf("short-rank item %d has invalid display fields", index+1)
		}
		if item.SeriesID != "" {
			if !shortRankDigits(item.SeriesID) || strings.TrimSpace(item.Title) == "" {
				return fmt.Errorf("short-rank work item %d is invalid", index+1)
			}
			if err := validateShortRankURL(item.CoverURL); err != nil {
				return fmt.Errorf("short-rank work item %d cover: %w", index+1, err)
			}
		} else {
			if !shortRankDigits(item.ActorID) || (item.UserID != "" && !shortRankDigits(item.UserID)) ||
				strings.TrimSpace(item.Actor) == "" {
				return fmt.Errorf("short-rank actor item %d is invalid", index+1)
			}
			if err := validateShortRankURL(item.AvatarURL); err != nil {
				return fmt.Errorf("short-rank actor item %d avatar: %w", index+1, err)
			}
		}
		for _, detail := range item.Details {
			if len(detail) > maxShortRankTextBytes || hasControlChars(detail) {
				return fmt.Errorf("short-rank item %d has an invalid detail", index+1)
			}
		}
		if item.Change != nil && (item.Change.Kind < 0 || item.Change.Kind > 3 ||
			item.Change.Places < 0 || item.Change.Places > 10000) {
			return fmt.Errorf("short-rank item %d has an invalid rank change", index+1)
		}
	}
	return nil
}

func validateShortRankURL(value string) error {
	if value == "" {
		return nil
	}
	parsed, err := url.Parse(value)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") ||
		parsed.Host == "" || parsed.User != nil {
		return errors.New("URL must be absolute HTTP(S) without user information")
	}
	return nil
}
