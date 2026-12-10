package core

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

var errPlaybackIdentityCacheClosed = errors.New("playback identity cache is closed")

const defaultPlaybackIdentityTTL = 2 * time.Hour

var (
	errPlaybackIdentityProviderUnavailable  = errors.New("playback identity provider is unavailable")
	errPlaybackIdentityOperationRequired    = errors.New("playback identity exchange requires an active Client operation")
	errPlaybackIdentityTransportUnsupported = errors.New("playback identity exchange requires Client-managed RoundTripper redirects")
	errPlaybackIdentityInvalidated          = errors.New("playback identity invalidated")
)

// playbackIdentityExchange is the only network capability exposed to an
// identity provider. It is bound to the refresh operation's context and budget.
type playbackIdentityExchange func(request *http.Request) (statusCode int, body []byte, err error)

// playbackIdentityProvider builds and parses one independent playback identity.
// It receives no Transport, Client, or caller context; exchanges are possible
// only through the bounded callback supplied by Core.
type playbackIdentityProvider interface {
	RefreshPlaybackIdentity(now time.Time, device DeviceDescriptor, exchange playbackIdentityExchange) (playbackIdentity, error)
}

// playbackIdentity is deliberately separate from DeviceProfile. Its fields are
// opaque protocol inputs; this type does not imply a registration wire format.
type playbackIdentity struct {
	DeviceID   string
	InstallID  string
	CDID       string
	OpenUDID   string
	ClientUDID string
	EGDI       string
}

func (i playbackIdentity) valid() bool {
	for _, value := range []string{i.DeviceID, i.InstallID, i.CDID, i.OpenUDID, i.ClientUDID} {
		if value == "" || len(value) > 256 || strings.ContainsAny(value, "\r\n\x00") {
			return false
		}
	}
	return len(i.EGDI) <= 4096 && !strings.ContainsAny(i.EGDI, "\r\n\x00") && !strings.Contains(i.EGDI, ";")
}

type playbackIdentityRefresh struct {
	done       chan struct{}
	cancel     context.CancelFunc
	waiters    int
	value      playbackIdentity
	generation uint64
	err        error
	finished   bool
}

// playbackIdentityCache owns only process-local playback identity state. It
// never reads or writes the catalog ProfileStore.
type playbackIdentityCache struct {
	mu         sync.Mutex
	ttl        time.Duration
	value      playbackIdentity
	expiresAt  time.Time
	generation uint64
	hasValue   bool
	refresh    *playbackIdentityRefresh
	closed     bool
}

func newPlaybackIdentityCache(ttl time.Duration) (*playbackIdentityCache, error) {
	if ttl <= 0 || ttl > 24*time.Hour {
		return nil, errors.New("playback identity TTL must be within (0, 24h]")
	}
	return &playbackIdentityCache{ttl: ttl}, nil
}

// get returns a cached identity unless force is set. Concurrent refresh callers
// join one generation; a failed refresh never replaces the last good value.
func (c *playbackIdentityCache) get(
	ctx context.Context,
	force bool,
	now time.Time,
	refresh func(context.Context) (playbackIdentity, error),
) (playbackIdentity, uint64, error) {
	return c.getInternal(ctx, force, 0, false, now, refresh, nil, nil)
}

func (c *playbackIdentityCache) getWithLifecycle(
	ctx context.Context,
	force bool,
	now time.Time,
	refresh func(context.Context) (playbackIdentity, error),
	retain, release func(),
) (playbackIdentity, uint64, error) {
	return c.getInternal(ctx, force, 0, false, now, refresh, retain, release)
}

// refreshIfGeneration avoids a second rotation when another resolve operation
// has already replaced the identity rejected by this route.
func (c *playbackIdentityCache) refreshIfGeneration(
	ctx context.Context,
	failedGeneration uint64,
	now time.Time,
	refresh func(context.Context) (playbackIdentity, error),
) (playbackIdentity, uint64, error) {
	return c.getInternal(ctx, true, failedGeneration, true, now, refresh, nil, nil)
}

func (c *playbackIdentityCache) refreshIfGenerationWithLifecycle(
	ctx context.Context,
	failedGeneration uint64,
	now time.Time,
	refresh func(context.Context) (playbackIdentity, error),
	retain, release func(),
) (playbackIdentity, uint64, error) {
	return c.getInternal(ctx, true, failedGeneration, true, now, refresh, retain, release)
}

func (c *playbackIdentityCache) getInternal(
	ctx context.Context,
	force bool,
	expectedGeneration uint64,
	checkGeneration bool,
	now time.Time,
	refresh func(context.Context) (playbackIdentity, error),
	retain, release func(),
) (playbackIdentity, uint64, error) {
	if c == nil || ctx == nil || refresh == nil {
		return playbackIdentity{}, 0, errors.New("cache, context and refresh function are required")
	}
	for attempt := 0; attempt < 2; attempt++ {
		if err := ctx.Err(); err != nil {
			return playbackIdentity{}, 0, err
		}
		c.mu.Lock()
		if c.closed {
			c.mu.Unlock()
			return playbackIdentity{}, 0, errPlaybackIdentityCacheClosed
		}
		if checkGeneration && c.hasValue && c.generation != expectedGeneration && now.Before(c.expiresAt) {
			value, generation := c.value, c.generation
			c.mu.Unlock()
			return value, generation, nil
		}
		if !force && c.hasValue && now.Before(c.expiresAt) {
			value, generation := c.value, c.generation
			c.mu.Unlock()
			return value, generation, nil
		}

		isLeader := false
		flight := c.refresh
		if flight != nil {
			flight.waiters++
			c.mu.Unlock()
		} else {
			isLeader = true
			// Inherit operation/budget/trace values, but detach cancellation and
			// deadline so one leader cannot cancel a refresh shared by other callers.
			refreshCtx, cancelRefresh := context.WithCancel(context.WithoutCancel(ctx))
			flight = &playbackIdentityRefresh{
				done: make(chan struct{}), cancel: cancelRefresh,
				waiters: 1, generation: c.generation,
			}
			c.refresh = flight
			// Retain before scheduling the worker so a canceled caller cannot
			// release the last Client operation reference before the goroutine starts.
			if retain != nil {
				retain()
			}
			c.mu.Unlock()
			go c.runRefresh(flight, refreshCtx, now, refresh, release)
		}

		select {
		case <-ctx.Done():
			c.leaveRefresh(flight)
			return playbackIdentity{}, 0, ctx.Err()
		case <-flight.done:
			if err := ctx.Err(); err != nil {
				c.leaveRefresh(flight)
				return playbackIdentity{}, 0, err
			}
			value, generation, err := flight.value, flight.generation, flight.err
			c.leaveRefresh(flight)
			if err != nil {
				if attempt == 0 && !isLeader && ctx.Err() == nil && ErrorCodeOf(err) == CodeRequestBudgetExceeded {
					continue
				}
				return playbackIdentity{}, generation, err
			}
			return value, generation, nil
		}
	}
	return playbackIdentity{}, 0, errRequestBudgetExceeded
}

func (c *playbackIdentityCache) runRefresh(
	flight *playbackIdentityRefresh,
	refreshCtx context.Context,
	now time.Time,
	refresh func(context.Context) (playbackIdentity, error),
	release func(),
) {
	if release != nil {
		defer release()
	}
	defer flight.cancel()
	value, err := refresh(refreshCtx)
	if err == nil && refreshCtx.Err() != nil {
		err = refreshCtx.Err()
	}
	if err == nil && !value.valid() {
		err = errors.New("refreshed playback identity is invalid")
	}

	c.mu.Lock()
	if flight.finished {
		c.mu.Unlock()
		return
	}
	if c.closed {
		err = errPlaybackIdentityCacheClosed
	}
	if err == nil {
		c.generation++
		c.value = value
		c.expiresAt = now.Add(c.ttl)
		c.hasValue = true
		flight.value = value
		flight.generation = c.generation
	} else {
		flight.generation = c.generation
	}
	flight.err = err
	flight.finished = true
	if c.refresh == flight {
		c.refresh = nil
	}
	close(flight.done)
	c.mu.Unlock()
}

func (c *playbackIdentityCache) leaveRefresh(flight *playbackIdentityRefresh) {
	if c == nil || flight == nil {
		return
	}
	var cancel context.CancelFunc
	c.mu.Lock()
	if flight.waiters > 0 {
		flight.waiters--
	}
	if flight.waiters == 0 && !flight.finished && c.refresh == flight {
		flight.err = context.Canceled
		flight.generation = c.generation
		flight.finished = true
		c.refresh = nil
		close(flight.done)
		cancel = flight.cancel
	}
	c.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// invalidate removes the cached identity after the catalog profile is replaced.
// An in-flight refresh is canceled and cannot publish its result into the new
// generation; waiters are released with a retryable internal error.
func (c *playbackIdentityCache) invalidate() {
	if c == nil {
		return
	}
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.generation++
	c.value = playbackIdentity{}
	c.hasValue = false
	c.expiresAt = time.Time{}
	if flight := c.refresh; flight != nil && !flight.finished {
		flight.err = errPlaybackIdentityInvalidated
		flight.generation = c.generation
		flight.finished = true
		c.refresh = nil
		flight.cancel()
		close(flight.done)
	}
	c.mu.Unlock()
}

// close invalidates cached state, cancels an in-progress refresh, and wakes all
// waiters immediately. A late provider completion cannot publish or close twice.
func (c *playbackIdentityCache) close() {
	if c == nil {
		return
	}
	c.mu.Lock()
	c.closed = true
	c.value = playbackIdentity{}
	c.hasValue = false
	c.expiresAt = time.Time{}
	if flight := c.refresh; flight != nil && !flight.finished {
		flight.err = errPlaybackIdentityCacheClosed
		flight.finished = true
		c.refresh = nil
		flight.cancel()
		close(flight.done)
	}
	c.mu.Unlock()
}

func (c *Client) getPlaybackIdentity(ctx context.Context, force bool) (playbackIdentity, uint64, error) {
	return c.getPlaybackIdentityForGeneration(ctx, force, 0, false)
}

func (c *Client) getPlaybackIdentityAfterFailure(ctx context.Context, failedGeneration uint64) (playbackIdentity, uint64, error) {
	return c.getPlaybackIdentityForGeneration(ctx, true, failedGeneration, true)
}

func (c *Client) getPlaybackIdentityForGeneration(ctx context.Context, force bool, failedGeneration uint64, checkGeneration bool) (playbackIdentity, uint64, error) {
	if c == nil || ctx == nil {
		return playbackIdentity{}, 0, errors.New("client and context are required")
	}
	operation, ok := ctx.Value(clientOperationKey{}).(*clientOperation)
	if !ok || operation == nil || operation.client != c {
		return playbackIdentity{}, 0, errPlaybackIdentityOperationRequired
	}
	if _, ok := ctx.Value(requestBudgetKey{}).(*requestBudget); !ok {
		return playbackIdentity{}, 0, errPlaybackIdentityOperationRequired
	}

	c.lifecycleMu.Lock()
	closed := c.closed
	cache := c.playbackIdentityCache
	provider := c.playbackIdentityProvider
	c.lifecycleMu.Unlock()
	if closed {
		return playbackIdentity{}, 0, errPlaybackIdentityCacheClosed
	}
	if cache == nil || provider == nil {
		return playbackIdentity{}, 0, errPlaybackIdentityProviderUnavailable
	}
	refresh := func(refreshCtx context.Context) (playbackIdentity, error) {
		exchange := func(request *http.Request) (int, []byte, error) {
			exchangeCtx := refreshCtx
			if request != nil && request.Context() != nil {
				reqCtx := request.Context()
				if deadline, ok := reqCtx.Deadline(); ok {
					var cancelDeadline context.CancelFunc
					exchangeCtx, cancelDeadline = context.WithDeadline(exchangeCtx, deadline)
					defer cancelDeadline()
				}
				if reqCtx.Done() != nil {
					var cancelReq context.CancelFunc
					exchangeCtx, cancelReq = context.WithCancel(exchangeCtx)
					stop := context.AfterFunc(reqCtx, func() {
						// Preserve the activation request's own timeout as a deadline
						// error. Explicit cancellation must still stop the exchange.
						if !errors.Is(reqCtx.Err(), context.DeadlineExceeded) {
							cancelReq()
						}
					})
					defer stop()
					defer cancelReq()
				}
			}
			return c.doPlaybackIdentityExchange(exchangeCtx, request)
		}
		return provider.RefreshPlaybackIdentity(c.clock(), c.device, exchange)
	}
	if checkGeneration {
		return cache.refreshIfGenerationWithLifecycle(ctx, failedGeneration, c.clock(), refresh, operation.retain, operation.release)
	}
	return cache.getWithLifecycle(ctx, force, c.clock(), refresh, operation.retain, operation.release)
}

func (c *Client) cachedPlaybackIdentity() (playbackIdentity, uint64, bool) {
	if c == nil || c.playbackIdentityCache == nil {
		return playbackIdentity{}, 0, false
	}
	cache := c.playbackIdentityCache
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if cache.closed || !cache.hasValue || !c.clock().Before(cache.expiresAt) {
		return playbackIdentity{}, 0, false
	}
	return cache.value, cache.generation, true
}

func overlayPlaybackIdentity(profile DeviceProfile, identity playbackIdentity) DeviceProfile {
	profile.DeviceID = identity.DeviceID
	profile.InstallID = identity.InstallID
	profile.CDID = identity.CDID
	profile.OpenUDID = identity.OpenUDID
	profile.ClientUDID = identity.ClientUDID
	profile.KlinkEGDI = identity.EGDI
	return profile
}

func (c *Client) isPlaybackIdentityProfile(profile DeviceProfile) bool {
	identity, _, ok := c.cachedPlaybackIdentity()
	return ok && identity.DeviceID == profile.DeviceID && identity.InstallID == profile.InstallID
}

// doPlaybackIdentityExchange owns the request body and sends pre-signed HTTPS
// Passport registration/activation exchanges through shared Client safeguards.
func (c *Client) doPlaybackIdentityExchange(ctx context.Context, request *http.Request) (statusCode int, body []byte, err error) {
	if c == nil || ctx == nil || request == nil || request.URL == nil {
		return 0, nil, newCoreError(CodeInvalidArgument, "playback_identity.exchange", errors.New("client, context, request and URL are required"))
	}
	operation, ok := ctx.Value(clientOperationKey{}).(*clientOperation)
	if !ok || operation == nil || operation.client != c {
		return 0, nil, errPlaybackIdentityOperationRequired
	}
	if _, ok := ctx.Value(requestBudgetKey{}).(*requestBudget); !ok {
		return 0, nil, errPlaybackIdentityOperationRequired
	}
	if err := ctx.Err(); err != nil {
		return 0, nil, contextError(err, "playback_identity.exchange")
	}
	if c.transport != nil {
		return 0, nil, newCoreError(CodeProtocol, "playback_identity.exchange", errPlaybackIdentityTransportUnsupported)
	}
	if (request.Method != http.MethodPost && request.Method != http.MethodGet) ||
		!strings.EqualFold(request.URL.Scheme, "https") ||
		request.URL.Host == "" || request.URL.User != nil ||
		request.URL.Fragment != "" ||
		(request.Host != "" && request.Host != request.URL.Host) {
		return 0, nil, newCoreError(CodeInvalidArgument, "playback_identity.exchange", errors.New("identity exchange request must be a pre-signed HTTPS GET or POST without authority overrides"))
	}
	if request.Method == http.MethodGet && request.Body != nil && request.Body != http.NoBody {
		return 0, nil, newCoreError(CodeInvalidArgument, "playback_identity.exchange", errors.New("identity GET must not contain a request body"))
	}

	guardRequestBodyClose(request)
	defer closeRequestBody(request)
	clone := request.Clone(ctx)
	if request.Body != nil && request.Body != http.NoBody {
		if request.GetBody == nil {
			return 0, nil, newCoreError(CodeInvalidArgument, "playback_identity.exchange", errors.New("identity request body must be replayable for size validation"))
		}
		reader, readErr := request.GetBody()
		if readErr != nil {
			return 0, nil, newCoreError(CodeInvalidArgument, "playback_identity.exchange", readErr)
		}
		payload, readErr := io.ReadAll(io.LimitReader(reader, c.maxRequestBodyBytes+1))
		_ = reader.Close()
		if readErr != nil {
			return 0, nil, newCoreError(CodeInvalidArgument, "playback_identity.exchange", readErr)
		}
		if int64(len(payload)) > c.maxRequestBodyBytes ||
			(request.ContentLength >= 0 && request.ContentLength != int64(len(payload))) {
			return 0, nil, newCoreError(CodeInvalidArgument, "playback_identity.exchange", errors.New("identity request body exceeds its configured limit or length"))
		}
		payload = append([]byte(nil), payload...)
		clone.Body = io.NopCloser(bytes.NewReader(payload))
		clone.GetBody = func() (io.ReadCloser, error) {
			return io.NopCloser(bytes.NewReader(payload)), nil
		}
		clone.ContentLength = int64(len(payload))
	} else {
		if request.ContentLength > 0 {
			return 0, nil, newCoreError(CodeInvalidArgument, "playback_identity.exchange", errors.New("identity request declares a body that is missing"))
		}
		clone.Body = http.NoBody
		clone.ContentLength = 0
	}

	guardRequestBodyClose(clone)
	defer closeRequestBody(clone)
	response, exchangeErr := c.doWithPolicy(ctx, clone, requestPolicy{noRedirect: true, signed: true})
	if exchangeErr != nil {
		return 0, nil, exchangeErr
	}
	payload, readErr := readAndCloseResponse(response)
	if readErr != nil {
		return 0, nil, readErr
	}
	return response.StatusCode, payload, nil
}
