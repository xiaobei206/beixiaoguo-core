// Package mobile exposes the deliberately small gomobile-compatible API.
// It converts platform calls into the Go-native core.Client API without
// exporting context, net/http, ProfileStore, or other unsupported Go types.
package mobile

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"sync"
	"time"

	core "github.com/xiaobei206/beixiaoguo-core"
)

const (
	maxDeviceJSONBytes        = 4 << 10
	maxProfileJSONBytes       = 64 << 10
	maxOptionsJSONBytes       = 16 << 10
	maxMobileJSONNestingDepth = 64
	defaultOperationTimeout   = 120 * time.Second
	minOperationTimeoutMillis = 1_000
	maxOperationTimeoutMillis = 300_000
)

// Client is the single public mobile handle. Its fields and all implementation
// interfaces remain private so gobind sees only the methods below.
type Client struct {
	inner *core.Client
	store *memoryProfileStore

	mu               sync.Mutex
	closed           bool
	operationTimeout time.Duration
	nextOperation    uint64
	active           map[uint64]context.CancelFunc
	operations       sync.WaitGroup
	activeOperations sync.WaitGroup
	resetting        bool
	closeOnce        sync.Once
}

type memoryProfileStore struct {
	mu      sync.RWMutex
	data    []byte
	present bool
}

var _ core.ProfileStore = (*memoryProfileStore)(nil)

// NewClient creates a v1.0.3 mobile Core client.
//
// deviceJSON is a DeviceDescriptor JSON object required when profileJSON is
// empty. When restoring a saved profile, profileJSON is the exact string
// previously returned by ProfileJSON and its embedded device descriptor is
// authoritative; deviceJSON may be empty, or must match it exactly.
//
// profileJSON contains anonymous identity and guest-state fields. The calling
// application must persist it atomically in encrypted/private app storage and
// must never log it or place it in ordinary preferences or analytics.
func NewClient(deviceJSON string, profileJSON string) (*Client, error) {
	var device core.DeviceDescriptor
	var initialProfile []byte

	if profileJSON != "" {
		if len(profileJSON) > maxProfileJSONBytes {
			return nil, errors.New("profile_too_large")
		}
		var saved core.DeviceProfile
		if err := decodeStrictJSON(profileJSON, &saved); err != nil {
			return nil, errors.New("profile_invalid")
		}
		if err := saved.Validate(); err != nil {
			return nil, errors.New("profile_invalid")
		}
		device = saved.Device
		if deviceJSON != "" {
			var supplied core.DeviceDescriptor
			if err := decodeDeviceJSON(deviceJSON, &supplied); err != nil || supplied != device {
				return nil, errors.New("invalid_argument")
			}
		}
		canonicalProfile, err := json.Marshal(saved)
		if err != nil || len(canonicalProfile) > maxProfileJSONBytes {
			return nil, errors.New("profile_invalid")
		}
		initialProfile = canonicalProfile
	} else {
		if err := decodeDeviceJSON(deviceJSON, &device); err != nil {
			return nil, errors.New("invalid_argument")
		}
	}

	store := &memoryProfileStore{}
	if len(initialProfile) > 0 {
		store.data = append([]byte(nil), initialProfile...)
		store.present = true
	}
	inner, err := core.NewClient(core.Options{
		ProfileStore:             store,
		Device:                   device,
		DeviceProtocol:           core.V103DeviceProtocol{},
		CatalogProtocol:          core.V103CatalogProtocol{},
		CatalogExtrasProtocol:    core.V103CatalogProtocol{},
		CatalogDiscoveryProtocol: core.V103CatalogProtocol{},
		CatalogRankingProtocol:   core.V103CatalogProtocol{},
		PersonProtocol:           core.V103CatalogProtocol{},
		ShortFilterProtocol:      core.V103CatalogProtocol{},
		SeriesProtocol:           core.V103CatalogProtocol{},
		PlaybackProtocol:         core.NewV103PlaybackProtocol(),
		Signer:                   core.NewV103Signer(),
	})
	if err != nil {
		store.destroy()
		return nil, mobileCoreError(err)
	}
	return newClient(inner, store), nil
}

func newClient(inner *core.Client, store *memoryProfileStore) *Client {
	return &Client{
		inner:            inner,
		store:            store,
		operationTimeout: defaultOperationTimeout,
		active:           make(map[uint64]context.CancelFunc),
	}
}

// SearchCatalog searches one bounded catalog page. The returned JSON envelope
// contains {data: CatalogPage, profile_json: string}; persist the latter.
func (c *Client) SearchCatalog(query string, cursor string, pageSize int32) (string, error) {
	return c.searchCatalog(core.CatalogSearchOptions{
		Query: query, Cursor: cursor, PageSize: int(pageSize),
	})
}

// SearchCatalogWithOptions accepts a bounded JSON object with query, cursor,
// page_size and optional upstream selected_items filters.
func (c *Client) SearchCatalogWithOptions(optionsJSON string) (string, error) {
	options, err := decodeCatalogSearchOptions(optionsJSON)
	if err != nil {
		return "", errors.New("invalid_argument")
	}
	return c.searchCatalog(options)
}

func (c *Client) searchCatalog(options core.CatalogSearchOptions) (string, error) {
	return c.withOperation(func(ctx context.Context) (any, error) {
		page, err := c.inner.SearchCatalog(ctx, options)
		return page, err
	})
}

// SearchSuggestions returns structured suggestions for the current input prefix.
func (c *Client) SearchSuggestions(prefix string) (string, error) {
	return c.withOperation(func(ctx context.Context) (any, error) {
		return c.inner.SearchSuggestions(ctx, prefix)
	})
}

// SearchCues returns the rotating prompt labels shown in the search box.
func (c *Client) SearchCues() (string, error) {
	return c.withOperation(func(ctx context.Context) (any, error) {
		return c.inner.SearchCues(ctx)
	})
}

// SeriesBatch loads a bounded batch of series details from a JSON string array.
func (c *Client) SeriesBatch(seriesIDsJSON string) (string, error) {
	if len(seriesIDsJSON) > maxOptionsJSONBytes {
		return "", errors.New("options_too_large")
	}
	seriesIDs, err := decodeSeriesBatchIDs(seriesIDsJSON)
	if err != nil {
		return "", errors.New("options_invalid")
	}
	return c.withOperation(func(ctx context.Context) (any, error) {
		return c.inner.GetSeriesBatch(ctx, seriesIDs)
	})
}

// SeriesRecommendations loads the related-work rows shown on a series detail page.
func (c *Client) SeriesRecommendations(seriesID string) (string, error) {
	return c.withOperation(func(ctx context.Context) (any, error) {
		return c.inner.GetSeriesRecommendations(ctx, seriesID)
	})
}

// SeriesSeasons loads the explicit season rows shown on a series detail page.
func (c *Client) SeriesSeasons(seriesID string) (string, error) {
	return c.withOperation(func(ctx context.Context) (any, error) {
		return c.inner.GetSeriesSeasons(ctx, seriesID)
	})
}

// ShortRank loads one short-drama ranking page. Cursor is an opaque Core token.
func (c *Client) ShortRank(content string, board string, cursor string) (string, error) {
	return c.withOperation(func(ctx context.Context) (any, error) {
		return c.inner.ShortRank(ctx, core.CatalogShortRankOptions{
			Content: content, Board: board, Cursor: cursor,
		})
	})
}

// HotSearch loads the public search landing page with its data/profile JSON envelope.
func (c *Client) HotSearch() (string, error) {
	return c.withOperation(func(ctx context.Context) (any, error) {
		return c.inner.HotSearch(ctx)
	})
}

// NewReleases loads one date from the public release calendar. Pass the returned
// cursor unchanged to continue paging the same date.
func (c *Client) NewReleases(date string, cursor string) (string, error) {
	return c.withOperation(func(ctx context.Context) (any, error) {
		return c.inner.NewReleases(ctx, core.CatalogNewReleasesOptions{
			Date: date, Cursor: cursor,
		})
	})
}

// Person loads the public profile for an actor or character user ID.
func (c *Client) Person(userID string) (string, error) {
	return c.withOperation(func(ctx context.Context) (any, error) { return c.inner.Person(ctx, userID) })
}

// PersonWorks loads one page of short dramas associated with a public profile.
// Pass the returned cursor unchanged to continue the same person's works list.
func (c *Client) PersonWorks(userID string, cursor string) (string, error) {
	return c.withOperation(func(ctx context.Context) (any, error) { return c.inner.PersonWorks(ctx, userID, cursor) })
}

// ShortFilterPanel loads the selector rows for a short-drama filter genre.
func (c *Client) ShortFilterPanel(genre string) (string, error) {
	return c.withOperation(func(ctx context.Context) (any, error) {
		return c.inner.ShortFilterPanel(ctx, genre)
	})
}

// ShortFilter loads one bounded short-drama result page. selectionsJSON is a
// JSON object whose keys and values come from ShortFilterPanel.
func (c *Client) ShortFilter(selectionsJSON string, cursor string) (string, error) {
	if len(selectionsJSON) > maxOptionsJSONBytes {
		return "", errors.New("options_too_large")
	}
	var selections map[string][]string
	if selectionsJSON != "" {
		if err := decodeStrictJSON(selectionsJSON, &selections); err != nil || selections == nil {
			return "", errors.New("options_invalid")
		}
	}
	return c.withOperation(func(ctx context.Context) (any, error) {
		return c.inner.ShortFilter(ctx, core.CatalogShortFilterOptions{
			Selections: selections,
			Cursor:     cursor,
		})
	})
}

// CatalogCategories loads the available audience tabs for one novel category.
func (c *Client) CatalogCategories(categoryID string) (string, error) {
	return c.withOperation(func(ctx context.Context) (any, error) {
		return c.inner.GetCatalogCategories(ctx, categoryID)
	})
}

// CatalogCategoryLanding loads one page of novels and filter metadata.
// filtersJSON is a JSON object keyed by book_status, sort_by, sub_category or word_type.
func (c *Client) CatalogCategoryLanding(categoryID string, tab string, filtersJSON string, cursor string) (string, error) {
	filters, err := decodeCatalogCategoryFilters(filtersJSON)
	if err != nil {
		if len(filtersJSON) > maxOptionsJSONBytes {
			return "", errors.New("options_too_large")
		}
		return "", errors.New("options_invalid")
	}
	return c.withOperation(func(ctx context.Context) (any, error) {
		return c.inner.GetCatalogCategoryLanding(ctx, categoryID, core.CatalogCategoryLandingOptions{
			Tab: tab, Filters: filters, Cursor: cursor,
		})
	})
}

// DiscoverCatalog loads one bookmall discovery page. Pass the returned cursor
// unchanged to fetch the next page; an empty channel resumes the cursor's channel.
func (c *Client) DiscoverCatalog(channel string, cursor string) (string, error) {
	return c.withOperation(func(ctx context.Context) (any, error) {
		return c.inner.DiscoverCatalog(ctx, core.CatalogDiscoverOptions{
			Channel: channel,
			Cursor:  cursor,
		})
	})
}

// CatalogRankGroups returns the available classic book ranking categories.
func (c *Client) CatalogRankGroups() (string, error) {
	return c.withOperation(func(ctx context.Context) (any, error) {
		return c.inner.GetCatalogRankGroups(ctx)
	})
}

// CatalogRankRows returns one page from a classic ranking cell.
// Use the returned next_offset as the offset for the next request.
func (c *Client) CatalogRankRows(cellID string, offset int32) (string, error) {
	return c.withOperation(func(ctx context.Context) (any, error) {
		return c.inner.GetCatalogRankRows(ctx, core.CatalogRankRowsOptions{
			CellID: cellID,
			Offset: int(offset),
		})
	})
}

// GetSeriesDetail loads a single series and its ordered episode metadata.
func (c *Client) GetSeriesDetail(seriesID string) (string, error) {
	return c.withOperation(func(ctx context.Context) (any, error) {
		detail, err := c.inner.GetSeriesDetail(ctx, seriesID)
		return detail, err
	})
}

// ListDanmaku loads one bounded time-window page for an episode.
// Pass the returned cursor unchanged to continue the same episode. Set startMS
// only for a fresh seek; cursor and non-zero startMS are mutually exclusive.
func (c *Client) ListDanmaku(seriesID string, episodeID string, cursor string, startMS int64, pageSize int32) (string, error) {
	if len(cursor) > maxOptionsJSONBytes {
		return "", errors.New("invalid_argument")
	}
	return c.withOperation(func(ctx context.Context) (any, error) {
		return c.inner.ListDanmaku(ctx, seriesID, episodeID, core.DanmakuOptions{
			Cursor: cursor, StartMS: startMS, PageSize: int(pageSize),
		})
	})
}

// CatalogAlbum loads public multi-season album metadata.
func (c *Client) CatalogAlbum(albumID string) (string, error) {
	return c.withOperation(func(ctx context.Context) (any, error) {
		return c.inner.GetCatalogAlbum(ctx, albumID)
	})
}

// EnsureActiveDevice explicitly runs the anonymous registration/heartbeat/
// activation preflight. Device identifiers are returned only in profile_json.
func (c *Client) EnsureActiveDevice() (string, error) {
	return c.withOperation(func(ctx context.Context) (any, error) {
		profile, err := c.inner.EnsureActiveDevice(ctx)
		return struct {
			Registered bool `json:"registered"`
			Activated  bool `json:"activated"`
		}{Registered: profile.DeviceID != "" && profile.InstallID != "", Activated: err == nil}, err
	})
}

// ResolvePlayback resolves and returns stream metadata without exposing content keys.
// optionsJSON may be empty or contain quality, supported_codecs and preferred_codecs.
func (c *Client) ResolvePlayback(episodeID string, optionsJSON string) (string, error) {
	options, err := decodePlaybackOptions(optionsJSON)
	if err != nil {
		return "", errors.New("invalid_argument")
	}
	return c.withOperation(func(ctx context.Context) (any, error) {
		resolution, resolveErr := c.inner.ResolvePlayback(ctx, episodeID, options)
		if resolveErr != nil {
			return nil, resolveErr
		}
		return struct {
			Playback                 *core.Playback           `json:"playback"`
			SelectedStream           core.PlaybackStream      `json:"selected_stream"`
			Diagnostics              core.PlaybackDiagnostics `json:"diagnostics"`
			ContainsProtectedStreams bool                     `json:"contains_protected_streams"`
			AllStreamsProtected      bool                     `json:"all_streams_protected"`
		}{
			Playback:                 resolution.Playback,
			SelectedStream:           resolution.Selection.Stream,
			Diagnostics:              resolution.Diagnostics,
			ContainsProtectedStreams: resolution.Playback.ContainsProtectedStreams(),
			AllStreamsProtected:      resolution.Playback.AllStreamsProtected(),
		}, nil
	})
}

/*
ResetProfile explicitly discards the current anonymous identity and guest
state. It cancels and drains in-flight operations before deleting the profile.
The next catalog or playback operation creates a new anonymous profile.

Call ProfileJSON before reset when the current profile must be backed up.
ResetProfile is intentionally manual; the Core never rotates identity by itself.
*/
func (c *Client) ResetProfile() (string, error) {
	inner, ctx, operationID, cancel, err := c.beginExclusiveOperation()
	if err != nil {
		return "", err
	}
	defer c.finishExclusiveOperation(operationID, cancel)

	// beginOperation adds to activeOperations while holding mu. Setting
	// resetting in beginExclusiveOperation prevents any further additions.
	if err := c.waitActiveOperations(ctx); err != nil {
		return "", err
	}
	if err := inner.DeleteProfile(ctx); err != nil {
		return "", mobileCoreError(err)
	}
	return `{"reset":true}`, nil
}

// ReplaceDeviceProfile registers a new anonymous identity without deleting the
// old one first. It drains active calls, commits through Core's atomic profile
// replacement, and returns the new profile_json for encrypted app-side storage.
func (c *Client) ReplaceDeviceProfile() (string, error) {
	inner, ctx, operationID, cancel, err := c.beginExclusiveOperation()
	if err != nil {
		return "", err
	}
	defer c.finishExclusiveOperation(operationID, cancel)

	if err := c.waitActiveOperations(ctx); err != nil {
		return "", err
	}
	profile, err := inner.ReplaceDeviceProfile(ctx)
	if err != nil {
		return "", mobileCoreError(err)
	}
	if profile.DeviceID == "" || profile.InstallID == "" {
		return "", errors.New("profile_invalid")
	}
	payload := struct {
		Data struct {
			Replaced bool `json:"replaced"`
		} `json:"data"`
		ProfileJSON string `json:"profile_json"`
	}{ProfileJSON: c.store.snapshotJSON()}
	payload.Data.Replaced = true
	encoded, err := json.Marshal(payload)
	if err != nil {
		return "", errors.New("serialization_failed")
	}
	return string(encoded), nil
}

func (c *Client) waitActiveOperations(ctx context.Context) error {
	drained := make(chan struct{})
	go func() {
		c.activeOperations.Wait()
		close(drained)
	}()
	select {
	case <-drained:
		return nil
	case <-ctx.Done():
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return errors.New(string(core.CodeTimeout))
		}
		return errors.New(string(core.CodeCanceled))
	}
}

func (c *Client) beginExclusiveOperation() (*core.Client, context.Context, uint64, context.CancelFunc, error) {
	if c == nil {
		return nil, nil, 0, nil, errors.New("client_closed")
	}
	c.mu.Lock()
	if c.closed || c.inner == nil {
		c.mu.Unlock()
		return nil, nil, 0, nil, errors.New("client_closed")
	}
	if c.resetting {
		c.mu.Unlock()
		return nil, nil, 0, nil, errors.New("profile_reset_in_progress")
	}
	c.resetting = true
	for _, cancel := range c.active {
		cancel()
	}
	timeout := c.operationTimeout
	if timeout <= 0 {
		timeout = defaultOperationTimeout
	}
	operationID := c.nextOperation
	c.nextOperation++
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	c.active[operationID] = cancel
	inner := c.inner
	c.operations.Add(1)
	c.mu.Unlock()
	return inner, ctx, operationID, cancel, nil
}

func (c *Client) finishExclusiveOperation(operationID uint64, cancel context.CancelFunc) {
	cancel()
	c.mu.Lock()
	delete(c.active, operationID)
	c.resetting = false
	c.mu.Unlock()
	c.operations.Done()
}

// ProfileJSON returns the current anonymous profile for encrypted app-side
// persistence. It returns an empty string when no profile exists. Call it after
// operations, including failed operations, before closing the client.
func (c *Client) ProfileJSON() string {
	if c == nil || c.store == nil {
		return ""
	}
	return c.store.snapshotJSON()
}

// SetOperationTimeoutMillis sets the total wall-clock timeout for each mobile
// operation. Valid values are 1000..300000 milliseconds.
func (c *Client) SetOperationTimeoutMillis(milliseconds int64) error {
	if c == nil || milliseconds < minOperationTimeoutMillis || milliseconds > maxOperationTimeoutMillis {
		return errors.New("invalid_argument")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return errors.New("client_closed")
	}
	c.operationTimeout = time.Duration(milliseconds) * time.Millisecond
	return nil
}

// Cancel cancels every operation currently running on this Client. It is safe
// to call from a separate platform thread while a synchronous method is blocked.
func (c *Client) Cancel() {
	if c == nil {
		return
	}
	c.mu.Lock()
	for _, cancel := range c.active {
		cancel()
	}
	c.mu.Unlock()
}

// Close cancels in-flight work, waits for operation cleanup, closes idle HTTP
// connections, and drops the in-memory profile state.
// Call ProfileJSON first when the application needs to persist the latest state.
func (c *Client) Close() {
	if c == nil {
		return
	}
	c.closeOnce.Do(func() {
		c.mu.Lock()
		c.closed = true
		for _, cancel := range c.active {
			cancel()
		}
		inner := c.inner
		c.mu.Unlock()

		c.operations.Wait()
		if inner != nil {
			_ = inner.Close()
		}
		if c.store != nil {
			c.store.destroy()
		}
	})
}

func (c *Client) withOperation(operation func(context.Context) (any, error)) (string, error) {
	ctx, finish, err := c.beginOperation()
	if err != nil {
		return "", err
	}
	defer finish()
	data, err := operation(ctx)
	if err != nil {
		return "", mobileCoreError(err)
	}
	encoded, err := json.Marshal(struct {
		Data        any    `json:"data"`
		ProfileJSON string `json:"profile_json"`
	}{Data: data, ProfileJSON: c.store.snapshotJSON()})
	if err != nil {
		return "", errors.New("serialization_failed")
	}
	return string(encoded), nil
}

func (c *Client) beginOperation() (context.Context, func(), error) {
	if c == nil {
		return nil, nil, errors.New("client_closed")
	}
	c.mu.Lock()
	if c.closed || c.inner == nil {
		c.mu.Unlock()
		return nil, nil, errors.New("client_closed")
	}
	if c.resetting {
		c.mu.Unlock()
		return nil, nil, errors.New("profile_reset_in_progress")
	}
	timeout := c.operationTimeout
	if timeout <= 0 {
		timeout = defaultOperationTimeout
	}
	id := c.nextOperation
	c.nextOperation++
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	c.active[id] = cancel
	c.operations.Add(1)
	c.activeOperations.Add(1)
	c.mu.Unlock()

	finish := func() {
		cancel()
		c.mu.Lock()
		delete(c.active, id)
		c.mu.Unlock()
		c.activeOperations.Done()
		c.operations.Done()
	}
	return ctx, finish, nil
}

func decodeSeriesBatchIDs(raw string) ([]string, error) {
	// Share the mobile JSON preflight so malformed nested values cannot bypass
	// the explicit nesting ceiling through encoding/json's typed slice decode.
	if err := rejectDuplicateJSONMembers(raw); err != nil {
		return nil, err
	}
	var seriesIDs []string
	if err := json.Unmarshal([]byte(raw), &seriesIDs); err != nil {
		return nil, err
	}
	if seriesIDs == nil {
		return nil, errors.New("series IDs must be a JSON array of strings")
	}
	return seriesIDs, nil
}

func decodeDeviceJSON(raw string, device *core.DeviceDescriptor) error {
	if raw == "" || len(raw) > maxDeviceJSONBytes {
		return errors.New("invalid device descriptor JSON size")
	}
	if err := decodeStrictJSON(raw, device); err != nil {
		return err
	}
	return device.Validate()
}

const maxMobileCatalogSearchFilters = 16

func decodeCatalogCategoryFilters(raw string) (map[string]string, error) {
	if len(raw) > maxOptionsJSONBytes {
		return nil, errors.New("category filters JSON exceeds its size limit")
	}
	if raw == "" {
		return nil, nil
	}
	var filters map[string]string
	if err := decodeStrictJSON(raw, &filters); err != nil {
		return nil, err
	}
	if filters == nil {
		return nil, errors.New("category filters JSON must be an object")
	}
	return filters, nil
}

func decodeCatalogSearchOptions(raw string) (core.CatalogSearchOptions, error) {
	if raw == "" {
		return core.CatalogSearchOptions{}, errors.New("missing catalog search options")
	}
	if len(raw) > maxOptionsJSONBytes {
		return core.CatalogSearchOptions{}, errors.New("catalog search options JSON is too large")
	}
	var input struct {
		Query    string   `json:"query"`
		Cursor   string   `json:"cursor"`
		PageSize int32    `json:"page_size"`
		Filters  []string `json:"filters"`
	}
	if err := decodeStrictJSON(raw, &input); err != nil {
		return core.CatalogSearchOptions{}, err
	}
	if len(input.Filters) > maxMobileCatalogSearchFilters {
		return core.CatalogSearchOptions{}, errors.New("catalog search filters exceed their limit")
	}
	return core.CatalogSearchOptions{
		Query: input.Query, Cursor: input.Cursor, PageSize: int(input.PageSize),
		Filters: append([]string(nil), input.Filters...),
	}, nil
}

func decodePlaybackOptions(raw string) (core.PlaybackOptions, error) {
	if raw == "" {
		return core.PlaybackOptions{}, nil
	}
	if len(raw) > maxOptionsJSONBytes {
		return core.PlaybackOptions{}, errors.New("playback options JSON is too large")
	}
	var input struct {
		Quality         string   `json:"quality"`
		SupportedCodecs []string `json:"supported_codecs"`
		PreferredCodecs []string `json:"preferred_codecs"`
	}
	if err := decodeStrictJSON(raw, &input); err != nil {
		return core.PlaybackOptions{}, err
	}
	if len(input.Quality) > 32 || len(input.SupportedCodecs) > 32 || len(input.PreferredCodecs) > 32 {
		return core.PlaybackOptions{}, errors.New("playback options exceed limits")
	}
	if strings.TrimSpace(input.Quality) != input.Quality || hasControlChars(input.Quality) {
		return core.PlaybackOptions{}, errors.New("invalid quality")
	}
	for _, codecs := range [][]string{input.SupportedCodecs, input.PreferredCodecs} {
		for _, codec := range codecs {
			if codec == "" || len(codec) > 64 || hasControlChars(codec) {
				return core.PlaybackOptions{}, errors.New("invalid codec")
			}
		}
	}
	return core.PlaybackOptions{
		Quality: input.Quality,
		Capabilities: core.PlaybackCapabilities{
			SupportedCodecs: append([]string(nil), input.SupportedCodecs...),
			PreferredCodecs: append([]string(nil), input.PreferredCodecs...),
		},
	}, nil
}

// rejectDuplicateJSONMembers prevents ambiguous last-key-wins semantics at every
// object depth. JSON object names are compared after escape decoding, so "query"
// and "\u0071uery" are treated as the same member name.
func rejectDuplicateJSONMembers(raw string) error {
	decoder := json.NewDecoder(strings.NewReader(raw))
	if err := scanJSONValue(decoder); err != nil {
		return err
	}
	if _, err := decoder.Token(); err != io.EOF {
		if err == nil {
			return errors.New("multiple JSON values")
		}
		return err
	}
	return nil
}

func scanJSONValue(decoder *json.Decoder) error {
	return scanJSONValueAtDepth(decoder, 0)
}

func scanJSONValueAtDepth(decoder *json.Decoder, depth int) error {
	token, err := decoder.Token()
	if err != nil {
		return err
	}
	delim, ok := token.(json.Delim)
	if !ok {
		return nil
	}
	switch delim {
	case '{', '[':
		if depth >= maxMobileJSONNestingDepth {
			return errors.New("JSON nesting exceeds its limit")
		}
		if delim == '{' {
			seen := make(map[string]struct{})
			for decoder.More() {
				keyToken, err := decoder.Token()
				if err != nil {
					return err
				}
				key, ok := keyToken.(string)
				if !ok {
					return errors.New("invalid JSON object member")
				}
				foldedKey := strings.ToLower(key)
				if _, exists := seen[foldedKey]; exists {
					return errors.New("duplicate JSON object member")
				}
				seen[foldedKey] = struct{}{}
				if err := scanJSONValueAtDepth(decoder, depth+1); err != nil {
					return err
				}
			}
			closing, err := decoder.Token()
			if err != nil {
				return err
			}
			if closing != json.Delim('}') {
				return errors.New("invalid JSON object closing delimiter")
			}
			return nil
		}
		for decoder.More() {
			if err := scanJSONValueAtDepth(decoder, depth+1); err != nil {
				return err
			}
		}
		closing, err := decoder.Token()
		if err != nil {
			return err
		}
		if closing != json.Delim(']') {
			return errors.New("invalid JSON array closing delimiter")
		}
	default:
		return errors.New("unexpected JSON delimiter")
	}
	return nil
}

func decodeStrictJSON(raw string, target any) error {
	// The mobile JSON APIs accept object-shaped inputs only. encoding/json
	// treats a top-level null as a no-op when decoding into a struct or map.
	trimmed := strings.TrimLeft(raw, " \t\r\n")
	if trimmed == "" || trimmed[0] != '{' {
		return errors.New("expected JSON object")
	}
	if err := rejectDuplicateJSONMembers(raw); err != nil {
		return err
	}
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("multiple JSON values")
		}
		return err
	}
	return nil
}

func mobileCoreError(err error) error {
	if err == nil {
		return nil
	}
	code := core.ErrorCodeOf(err)
	if code == core.CodeUnknown {
		return errors.New("unknown")
	}
	return errors.New(string(code))
}

func hasControlChars(value string) bool {
	for _, r := range value {
		if r < 0x20 || r == 0x7f {
			return true
		}
	}
	return false
}

func (s *memoryProfileStore) Load(ctx context.Context) (core.Profile, error) {
	if err := ctx.Err(); err != nil {
		return core.Profile{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.present {
		return core.Profile{}, core.ErrProfileNotFound
	}
	if err := ctx.Err(); err != nil {
		return core.Profile{}, err
	}
	return core.Profile{SchemaVersion: 1, Data: append([]byte(nil), s.data...)}, nil
}

func (s *memoryProfileStore) Save(ctx context.Context, profile core.Profile) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if profile.SchemaVersion != 1 || len(profile.Data) == 0 || len(profile.Data) > maxProfileJSONBytes || !json.Valid(profile.Data) {
		return errors.New("invalid profile payload")
	}
	data := append([]byte(nil), profile.Data...)
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		wipe(data)
		return err
	}
	wipe(s.data)
	s.data = data
	s.present = true
	return nil
}

func (s *memoryProfileStore) Delete(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	wipe(s.data)
	s.data = nil
	s.present = false
	return nil
}

func (s *memoryProfileStore) snapshotJSON() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.present {
		return ""
	}
	return string(s.data)
}

func (s *memoryProfileStore) destroy() {
	s.mu.Lock()
	wipe(s.data)
	s.data = nil
	s.present = false
	s.mu.Unlock()
}

func wipe(data []byte) {
	for index := range data {
		data[index] = 0
	}
}
