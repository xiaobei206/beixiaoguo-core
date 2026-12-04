package core

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"
)

var errPlaybackIdentityCacheClosed = errors.New("playback identity cache is closed")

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
