package core

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	v103DanmakuPathTemplate = "/novel/commentapi/comment/list/%s/v1/"
	v103DanmakuPathPrefix   = "/novel/commentapi/comment/list/"
	v103DanmakuPathSuffix   = "/v1/"
	defaultDanmakuPageSize  = 90
	maxDanmakuPageSize      = 200
	maxDanmakuResponseItems = 512
	maxDanmakuCursorBytes   = 8 << 10
	maxDanmakuServiceCursor = 4 << 10
	maxDanmakuTextBytes     = 4 << 10
	maxDanmakuIDBytes       = 128
	maxDanmakuDurations     = 4096
	fallbackDanmakuDuration = int64(60 * 60 * 1000)
)

// Danmaku is one player-independent timed comment. It deliberately omits the
// sender's identity and any account-related fields.
type Danmaku struct {
	ID        string    `json:"id,omitempty"`
	Text      string    `json:"text"`
	OffsetMS  int64     `json:"offset_ms"`
	CreatedAt time.Time `json:"created_at,omitempty"`
	Likes     int64     `json:"likes,omitempty"`
	PlusOnes  int64     `json:"plus_ones,omitempty"`
}

// DanmakuOptions selects one bounded time-window page. Cursor continues the
// previous window; StartMS starts a fresh read at that play position.
type DanmakuOptions struct {
	Cursor   string `json:"cursor,omitempty"`
	StartMS  int64  `json:"start_ms,omitempty"`
	PageSize int    `json:"page_size,omitempty"`
}

// DanmakuPage is one time-window page. Empty pages may still have HasMore=true
// when the upstream service describes an empty interval.
type DanmakuPage struct {
	Items   []Danmaku `json:"items"`
	Cursor  string    `json:"cursor,omitempty"`
	HasMore bool      `json:"has_more"`
	StartMS int64     `json:"start_ms"`
	EndMS   int64     `json:"end_ms"`
	Total   int64     `json:"total,omitempty"`
}

type danmakuProtocol interface {
	buildDanmakuRequest(profile DeviceProfile, seriesID, episodeID string, startMS, durationMS int64, pageSize int, serviceCursor string, now time.Time) (*http.Request, error)
	parseDanmakuResponse(statusCode int, body []byte) (danmakuWindow, error)
}

type danmakuWindow struct {
	Items         []Danmaku
	StartMS       int64
	EndMS         int64
	Total         int64
	HasMore       bool
	NextStartMS   int64
	ServiceCursor string
}

type danmakuCursor struct {
	Version       int    `json:"v"`
	SeriesID      string `json:"s"`
	EpisodeID     string `json:"e"`
	DurationMS    int64  `json:"d"`
	StartMS       int64  `json:"t"`
	ServiceCursor string `json:"n,omitempty"`
}

type danmakuDurationCache struct {
	mu     sync.Mutex
	values map[string]int64
}

func danmakuDurationKey(seriesID, episodeID string) string {
	return seriesID + "\x00" + episodeID
}

func (cache *danmakuDurationCache) get(seriesID, episodeID string) (int64, bool) {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	duration, ok := cache.values[danmakuDurationKey(seriesID, episodeID)]
	return duration, ok
}

func (cache *danmakuDurationCache) putSeries(seriesID string, episodes []CatalogEpisode) {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if cache.values == nil || len(cache.values)+len(episodes) > maxDanmakuDurations {
		cache.values = make(map[string]int64, min(len(episodes), maxDanmakuDurations))
	}
	for _, episode := range episodes {
		if episode.ID == "" {
			continue
		}
		duration := fallbackDanmakuDuration
		// Duration is seconds in the v1.0.7 episode detail wire model. Add a
		// second so a last-window comment exactly at the reported end is not lost.
		if episode.DurationSeconds > 0 && episode.DurationSeconds <= (1<<63-1-1000)/1000 {
			duration = episode.DurationSeconds*1000 + 1000
		}
		if len(cache.values) >= maxDanmakuDurations {
			break
		}
		cache.values[danmakuDurationKey(seriesID, episode.ID)] = duration
	}
}

func isV103DanmakuPath(path string) bool {
	if !strings.HasPrefix(path, v103DanmakuPathPrefix) || !strings.HasSuffix(path, v103DanmakuPathSuffix) {
		return false
	}
	episodeID := strings.TrimSuffix(strings.TrimPrefix(path, v103DanmakuPathPrefix), v103DanmakuPathSuffix)
	return validV103SeriesID(episodeID)
}

// ListDanmaku loads one bounded V5 time-window page for an episode. The cursor
// is versioned and bound to both series and episode; it carries the duration and
// service cursor so continuation does not need another detail request.
func (c *Client) ListDanmaku(ctx context.Context, seriesID, episodeID string, options DanmakuOptions) (DanmakuPage, error) {
	if c == nil || ctx == nil {
		return DanmakuPage{}, newCoreError(CodeInvalidArgument, "catalog.danmaku", errors.New("client and context are required"))
	}
	if !validV103SeriesID(seriesID) || !validV103SeriesID(episodeID) {
		return DanmakuPage{}, newCoreError(CodeInvalidArgument, "catalog.danmaku", errors.New("series and episode IDs must be 4-25 digit identifiers"))
	}
	if options.StartMS < 0 || len(options.Cursor) > maxDanmakuCursorBytes ||
		(options.Cursor != "" && options.StartMS != 0) {
		return DanmakuPage{}, newCoreError(CodeInvalidArgument, "catalog.danmaku.options", errors.New("cursor, start position or page size is invalid"))
	}
	if options.PageSize == 0 {
		options.PageSize = defaultDanmakuPageSize
	}
	if options.PageSize < 1 || options.PageSize > maxDanmakuPageSize {
		return DanmakuPage{}, newCoreError(CodeInvalidArgument, "catalog.danmaku.options", errors.New("page size must be between 1 and 200"))
	}
	protocol, ok := c.seriesProtocol.(danmakuProtocol)
	if !ok || c.seriesProtocol == nil {
		return DanmakuPage{}, newCoreError(CodeProtocolUnavailable, "catalog.danmaku", errors.New("Danmaku protocol is not implemented"))
	}
	if c.signer == nil {
		return DanmakuPage{}, newCoreError(CodeSignerUnavailable, "catalog.danmaku", nil)
	}

	current := danmakuCursor{Version: 1, SeriesID: seriesID, EpisodeID: episodeID}
	if options.Cursor != "" {
		decoded, err := decodeDanmakuCursor(options.Cursor)
		if err != nil {
			return DanmakuPage{}, newCoreError(CodeInvalidArgument, "catalog.danmaku.cursor", err)
		}
		if decoded.SeriesID != seriesID || decoded.EpisodeID != episodeID {
			return DanmakuPage{}, newCoreError(CodeInvalidArgument, "catalog.danmaku.cursor", errors.New("cursor belongs to a different series or episode"))
		}
		current = decoded
	} else {
		current.StartMS = options.StartMS
	}

	var page DanmakuPage
	err := c.withDeviceRecoveryOperationBudget(ctx, func(operation context.Context) error {
		if options.Cursor == "" {
			duration, err := c.episodeDanmakuDuration(operation, seriesID, episodeID)
			if err != nil {
				return err
			}
			current.DurationMS = duration
		}
		if current.StartMS >= current.DurationMS {
			page = DanmakuPage{Items: []Danmaku{}, StartMS: current.StartMS}
			return nil
		}
		profile, err := c.ensureActiveDevice(operation)
		if err != nil {
			return err
		}
		request, err := protocol.buildDanmakuRequest(profile, seriesID, episodeID,
			current.StartMS, current.DurationMS, options.PageSize, current.ServiceCursor, c.clock())
		if err != nil {
			closeRequestBody(request)
			return newCoreError(CodeProtocol, "catalog.danmaku.build", err)
		}
		backupBuilder := c.v103APIBackupBuilder(c.seriesProtocol, func(v103 V103CatalogProtocol, now time.Time) (*http.Request, error) {
			return v103.buildDanmakuRequest(profile, seriesID, episodeID,
				current.StartMS, current.DurationMS, options.PageSize, current.ServiceCursor, now)
		})
		statusCode, body, err := c.doSignedCatalogRequestWithFallback(
			operation, profile, request, http.MethodPost, "catalog.danmaku", backupBuilder, nil,
		)
		if err != nil {
			return err
		}
		if statusCode < 200 || statusCode >= 300 {
			return newCoreError(CodeHTTPStatus, "catalog.danmaku", fmt.Errorf("Danmaku returned HTTP %d", statusCode))
		}
		window, err := protocol.parseDanmakuResponse(statusCode, body)
		if err != nil {
			return newCoreError(CodeProtocol, "catalog.danmaku.parse", err)
		}
		if len(window.Items) > options.PageSize {
			return newCoreError(CodeProtocol, "catalog.danmaku.parse", errors.New("Danmaku page exceeds its item limit"))
		}
		page = DanmakuPage{
			Items: window.Items, StartMS: window.StartMS, EndMS: window.EndMS, Total: window.Total,
		}
		if page.Items == nil {
			page.Items = []Danmaku{}
		}
		if page.StartMS == 0 && page.EndMS == 0 {
			page.StartMS = current.StartMS
		}
		if window.HasMore && window.NextStartMS > current.StartMS && window.NextStartMS < current.DurationMS {
			next := danmakuCursor{
				Version: 1, SeriesID: seriesID, EpisodeID: episodeID, DurationMS: current.DurationMS,
				StartMS: window.NextStartMS, ServiceCursor: window.ServiceCursor,
			}
			page.Cursor, err = encodeDanmakuCursor(next)
			if err != nil {
				return newCoreError(CodeProtocol, "catalog.danmaku.cursor", err)
			}
			page.HasMore = true
		}
		return nil
	})
	if err != nil {
		return DanmakuPage{}, err
	}
	return page, nil
}

func (c *Client) episodeDanmakuDuration(ctx context.Context, seriesID, episodeID string) (int64, error) {
	if duration, ok := c.danmakuDurations.get(seriesID, episodeID); ok {
		return duration, nil
	}
	detail, err := c.GetSeriesDetail(ctx, seriesID)
	if err != nil {
		return 0, err
	}
	found := false
	for _, episode := range detail.Episodes {
		if episode.ID == episodeID {
			found = true
			break
		}
	}
	if !found {
		return 0, newCoreError(CodeInvalidArgument, "catalog.danmaku.episode", errors.New("episode does not belong to the requested series"))
	}
	c.danmakuDurations.putSeries(seriesID, detail.Episodes)
	duration, ok := c.danmakuDurations.get(seriesID, episodeID)
	if !ok {
		return fallbackDanmakuDuration, nil
	}
	return duration, nil
}

func encodeDanmakuCursor(cursor danmakuCursor) (string, error) {
	if !validDanmakuCursor(cursor) || len(cursor.ServiceCursor) > maxDanmakuServiceCursor {
		return "", errors.New("Danmaku cursor fields are invalid")
	}
	raw, err := json.Marshal(cursor)
	if err != nil {
		return "", err
	}
	token := "d1." + base64.RawURLEncoding.EncodeToString(raw)
	if len(token) > maxDanmakuCursorBytes {
		return "", errors.New("Danmaku cursor exceeds its size limit")
	}
	return token, nil
}

func decodeDanmakuCursor(token string) (danmakuCursor, error) {
	var cursor danmakuCursor
	payload, ok := strings.CutPrefix(token, "d1.")
	if !ok || len(token) > maxDanmakuCursorBytes {
		return cursor, errors.New("Danmaku cursor is not valid")
	}
	raw, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		return cursor, errors.New("Danmaku cursor is not valid")
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&cursor); err != nil {
		return danmakuCursor{}, errors.New("Danmaku cursor is not valid")
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return danmakuCursor{}, errors.New("Danmaku cursor is not valid")
	}
	if !validDanmakuCursor(cursor) || len(cursor.ServiceCursor) > maxDanmakuServiceCursor {
		return danmakuCursor{}, errors.New("Danmaku cursor is not valid")
	}
	return cursor, nil
}

func validDanmakuCursor(cursor danmakuCursor) bool {
	return cursor.Version == 1 && validV103SeriesID(cursor.SeriesID) &&
		validV103SeriesID(cursor.EpisodeID) && cursor.DurationMS > 0 &&
		cursor.StartMS > 0 && cursor.StartMS < cursor.DurationMS
}

func (p V103CatalogProtocol) buildDanmakuRequest(
	profile DeviceProfile,
	seriesID, episodeID string,
	startMS, durationMS int64,
	pageSize int,
	serviceCursor string,
	now time.Time,
) (*http.Request, error) {
	if !validV103SeriesID(seriesID) || !validV103SeriesID(episodeID) ||
		startMS < 0 || durationMS <= 0 || startMS >= durationMS ||
		pageSize < 1 || pageSize > maxDanmakuPageSize || len(serviceCursor) > maxDanmakuServiceCursor {
		return nil, errors.New("Danmaku request options are invalid")
	}
	pairs, err := v103PlaybackQueryPairs(profile, p.DeviceType, now)
	if err != nil {
		return nil, err
	}
	requestURL, err := p.buildV5URL(fmt.Sprintf(v103DanmakuPathTemplate, episodeID), pairs, now)
	if err != nil {
		return nil, err
	}
	body, err := json.Marshal(map[string]any{
		"aid":               json.Number(v103AID),
		"comment_source":    601,
		"server_channel":    1000,
		"comment_type":      20,
		"compliance_status": 0,
		"count":             pageSize,
		"cursor":            serviceCursor,
		"group_id":          episodeID,
		"group_type":        30,
		"sort":              1,
		"business_param": map[string]any{
			"book_id":                 seriesID,
			"start_offset_time":       startMS,
			"playlet_item_duration":   durationMS,
			"need_danmaku_guide_type": []int{1, 3, 4, 2},
		},
	})
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequest(http.MethodPost, requestURL.String(), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	if err := p.applyV5CatalogHeaders(request, profile, now, body); err != nil {
		closeRequestBody(request)
		return nil, err
	}
	// The pinned player uses application/json on the comment-list endpoint.
	request.Header.Set("Accept", "application/json")
	return request, nil
}

func (p V103CatalogProtocol) parseDanmakuResponse(statusCode int, body []byte) (danmakuWindow, error) {
	if statusCode < 200 || statusCode >= 300 {
		return danmakuWindow{}, fmt.Errorf("unexpected Danmaku HTTP status %d", statusCode)
	}
	var envelope struct {
		Code json.RawMessage `json:"code"`
		Data struct {
			List json.RawMessage `json:"data_list"`
			Info struct {
				Cursor  string `json:"cursor"`
				HasMore bool   `json:"has_more"`
			} `json:"common_list_info"`
			Extra struct {
				Next json.RawMessage `json:"next_query_danmaku_list_time"`
			} `json:"extra"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return danmakuWindow{}, fmt.Errorf("decode Danmaku response: %w", err)
	}
	code, err := v103WireString(envelope.Code)
	if err != nil || (code != "" && code != "0") {
		return danmakuWindow{}, fmt.Errorf("Danmaku returned invalid service code %q", code)
	}
	if len(envelope.Data.Info.Cursor) > maxDanmakuServiceCursor {
		return danmakuWindow{}, errors.New("Danmaku service cursor exceeds its size limit")
	}
	if err := v103RequireJSONArrayLimit(envelope.Data.List, maxDanmakuResponseItems, "Danmaku rows"); err != nil {
		return danmakuWindow{}, err
	}
	var rows []struct {
		Comment *struct {
			ID     json.RawMessage `json:"comment_id"`
			Common struct {
				Content struct {
					Text string `json:"text"`
				} `json:"content"`
				Created json.RawMessage `json:"create_timestamp"`
			} `json:"common"`
			Expand struct {
				Offset json.RawMessage `json:"offset_time"`
			} `json:"expand"`
			Stat struct {
				Likes    json.RawMessage `json:"digg_count"`
				PlusOnes json.RawMessage `json:"add_one_count"`
			} `json:"stat"`
		} `json:"comment"`
	}
	if err := json.Unmarshal(envelope.Data.List, &rows); err != nil && len(bytes.TrimSpace(envelope.Data.List)) > 0 &&
		!bytes.Equal(bytes.TrimSpace(envelope.Data.List), []byte("null")) {
		return danmakuWindow{}, fmt.Errorf("decode Danmaku rows: %w", err)
	}
	window := danmakuWindow{
		Items: []Danmaku{}, HasMore: envelope.Data.Info.HasMore,
		ServiceCursor: envelope.Data.Info.Cursor,
	}
	if next, parseErr := danmakuWireInt64(envelope.Data.Extra.Next); parseErr == nil && next >= 0 {
		window.NextStartMS = next
	}
	var metadata struct {
		Start json.RawMessage `json:"start_offset_time"`
		End   json.RawMessage `json:"end_offset_time"`
		Total json.RawMessage `json:"danmaku_count"`
	}
	if window.ServiceCursor != "" && json.Unmarshal([]byte(window.ServiceCursor), &metadata) == nil {
		if value, parseErr := danmakuWireInt64(metadata.Start); parseErr == nil && value >= 0 {
			window.StartMS = value
		}
		if value, parseErr := danmakuWireInt64(metadata.End); parseErr == nil && value >= 0 {
			window.EndMS = value
		}
		if value, parseErr := danmakuWireInt64(metadata.Total); parseErr == nil && value >= 0 {
			window.Total = value
		}
	}
	for _, row := range rows {
		comment := row.Comment
		if comment == nil {
			continue
		}
		offset, err := danmakuWireInt64(comment.Expand.Offset)
		if err != nil || offset < 0 {
			continue
		}
		text := strings.TrimSpace(comment.Common.Content.Text)
		if text == "" {
			continue
		}
		if len(text) > maxDanmakuTextBytes || hasControlChars(text) {
			return danmakuWindow{}, errors.New("Danmaku text is invalid or exceeds its size limit")
		}
		id, err := v103WireString(comment.ID)
		if err != nil || len(id) > maxDanmakuIDBytes || hasControlChars(id) {
			continue
		}
		item := Danmaku{ID: id, Text: text, OffsetMS: offset}
		if created, parseErr := danmakuWireInt64(comment.Common.Created); parseErr == nil &&
			created > 0 && created <= 253402300799 {
			item.CreatedAt = time.Unix(created, 0).UTC()
		}
		if value, parseErr := danmakuWireInt64(comment.Stat.Likes); parseErr == nil && value > 0 {
			item.Likes = value
		}
		if value, parseErr := danmakuWireInt64(comment.Stat.PlusOnes); parseErr == nil && value > 0 {
			item.PlusOnes = value
		}
		window.Items = append(window.Items, item)
	}
	sort.SliceStable(window.Items, func(i, j int) bool {
		return window.Items[i].OffsetMS < window.Items[j].OffsetMS
	})
	return window, nil
}

func danmakuWireInt64(raw json.RawMessage) (int64, error) {
	value, err := v103WireString(raw)
	if err != nil || value == "" {
		if err == nil {
			err = errors.New("integer is missing")
		}
		return 0, err
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, err
	}
	return parsed, nil
}
