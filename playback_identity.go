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
)

// playbackIdentityExchange is the only network capability exposed to an
// identity provider. It is bound to the refresh operation's context and budget.
type playbackIdentityExchange func(request *http.Request) (statusCode int, body []byte, err error)

// playbackIdentityProvider builds and parses one independent playback identity.
// It receives no Transport, Client, or caller context; exchanges are possible
// only through the bounded callback supplied by Core.
type playbackIdentityProvider interface {
	RefreshPlaybackIdentity(now time.Time, exchange playbackIdentityExchange) (playbackIdentity, error)
}

// playbackIdentity is deliberately separate from DeviceProfile. Its fields are
// opaque protocol inputs; this type does not imply a registration wire format.
type playbackIdentity struct {
	DeviceID  string
	InstallID string
	CDID      string
	OpenUDID  string
	EGDI      string
}

func (i playbackIdentity) valid() bool {
	for _, value := range []string{i.DeviceID, i.InstallID, i.CDID, i.OpenUDID, i.EGDI} {
		if value == "" || len(value) > 256 || strings.ContainsAny(value, "\r\n\x00") {
			return false
		}
	}
	return true
}

type playbackIdentityRefresh struct {
	done       chan struct{}
	cancel     context.CancelFunc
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
	if c == nil || ctx == nil || refresh == nil {
		return playbackIdentity{}, 0, errors.New("cache, context and refresh function are required")
	}
	if err := ctx.Err(); err != nil {
		return playbackIdentity{}, 0, err
	}

	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return playbackIdentity{}, 0, errPlaybackIdentityCacheClosed
	}
	if !force && c.hasValue && now.Before(c.expiresAt) {
		value, generation := c.value, c.generation
		c.mu.Unlock()
		return value, generation, nil
	}
	if flight := c.refresh; flight != nil {
		c.mu.Unlock()
		select {
		case <-ctx.Done():
			return playbackIdentity{}, 0, ctx.Err()
		case <-flight.done:
			if flight.err != nil {
				return playbackIdentity{}, flight.generation, flight.err
			}
			return flight.value, flight.generation, nil
		}
	}
	refreshCtx, cancelRefresh := context.WithCancel(ctx)
	flight := &playbackIdentityRefresh{done: make(chan struct{}), cancel: cancelRefresh, generation: c.generation}
	c.refresh = flight
	c.mu.Unlock()

	value, err := refresh(refreshCtx)
	if err == nil && ctx.Err() != nil {
		err = ctx.Err()
	}
	if err == nil && !value.valid() {
		err = errors.New("refreshed playback identity is invalid")
	}

	c.mu.Lock()
	if flight.finished {
		err = flight.err
		generation := flight.generation
		c.mu.Unlock()
		cancelRefresh()
		return playbackIdentity{}, generation, err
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
	c.refresh = nil
	close(flight.done)
	c.mu.Unlock()
	cancelRefresh()

	if err != nil {
		return playbackIdentity{}, flight.generation, err
	}
	return value, flight.generation, nil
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

	return cache.get(ctx, force, c.clock(), func(refreshCtx context.Context) (playbackIdentity, error) {
		exchange := func(request *http.Request) (int, []byte, error) {
			return c.doPlaybackIdentityExchange(refreshCtx, request)
		}
		return provider.RefreshPlaybackIdentity(c.clock(), exchange)
	})
}

// doPlaybackIdentityExchange owns the adapter request body and sends a
// pre-signed HTTPS registration request through the shared Client safeguards.
// Passport encoding/signing is intentionally not implemented by this seam.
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
	if request.Method != http.MethodPost ||
		!strings.EqualFold(request.URL.Scheme, "https") ||
		request.URL.Host == "" || request.URL.User != nil ||
		request.URL.Fragment != "" ||
		(request.Host != "" && request.Host != request.URL.Host) {
		return 0, nil, newCoreError(CodeInvalidArgument, "playback_identity.exchange", errors.New("identity exchange request must be a pre-signed HTTPS POST without authority overrides"))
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
