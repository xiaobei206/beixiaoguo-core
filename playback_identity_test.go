package core

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func testPlaybackIdentity(suffix string) playbackIdentity {
	return playbackIdentity{
		DeviceID: "device-" + suffix, InstallID: "install-" + suffix,
		CDID: "cdid-" + suffix, OpenUDID: "openudid-" + suffix,
		ClientUDID: "clientudid-" + suffix, EGDI: "egdi-" + suffix,
	}
}

func TestPlaybackIdentityCacheTTLAndForcedGeneration(t *testing.T) {
	cache, err := newPlaybackIdentityCache(time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(100, 0)
	var calls atomic.Int32
	refresh := func(context.Context) (playbackIdentity, error) {
		return testPlaybackIdentity(string(rune('0' + calls.Add(1)))), nil
	}

	first, generation, err := cache.get(context.Background(), false, now, refresh)
	if err != nil || generation != 1 || first.DeviceID != "device-1" {
		t.Fatalf("first get = (%+v, %d, %v)", first, generation, err)
	}
	cached, cachedGeneration, err := cache.get(context.Background(), false, now.Add(time.Minute), refresh)
	if err != nil || cached != first || cachedGeneration != generation || calls.Load() != 1 {
		t.Fatalf("cache hit = (%+v, %d, %v), calls=%d", cached, cachedGeneration, err, calls.Load())
	}
	forced, forcedGeneration, err := cache.get(context.Background(), true, now.Add(2*time.Minute), refresh)
	if err != nil || forcedGeneration != 2 || forced.DeviceID != "device-2" || calls.Load() != 2 {
		t.Fatalf("forced refresh = (%+v, %d, %v), calls=%d", forced, forcedGeneration, err, calls.Load())
	}
	expired, expiredGeneration, err := cache.get(context.Background(), false, now.Add(2*time.Hour), refresh)
	if err != nil || expiredGeneration != 3 || expired.DeviceID != "device-3" || calls.Load() != 3 {
		t.Fatalf("expired refresh = (%+v, %d, %v), calls=%d", expired, expiredGeneration, err, calls.Load())
	}
}

func TestPlaybackIdentityCacheRefreshesOnlyTheRejectedGeneration(t *testing.T) {
	cache, err := newPlaybackIdentityCache(time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(100, 0)
	first, generation, err := cache.get(context.Background(), false, now, func(context.Context) (playbackIdentity, error) {
		return testPlaybackIdentity("first"), nil
	})
	if err != nil || generation != 1 || first.DeviceID != "device-first" {
		t.Fatalf("initial identity = (%+v, %d, %v)", first, generation, err)
	}
	refreshCalls := 0
	second, secondGeneration, err := cache.refreshIfGeneration(context.Background(), generation, now.Add(time.Minute), func(context.Context) (playbackIdentity, error) {
		refreshCalls++
		return testPlaybackIdentity("second"), nil
	})
	if err != nil || secondGeneration != 2 || second.DeviceID != "device-second" || refreshCalls != 1 {
		t.Fatalf("rotated identity = (%+v, %d, %v), refresh calls=%d", second, secondGeneration, err, refreshCalls)
	}
	concurrent, concurrentGeneration, err := cache.refreshIfGeneration(context.Background(), generation, now.Add(2*time.Minute), func(context.Context) (playbackIdentity, error) {
		refreshCalls++
		return testPlaybackIdentity("unexpected-third"), nil
	})
	if err != nil || concurrentGeneration != secondGeneration || concurrent != second || refreshCalls != 1 {
		t.Fatalf("stale generation did not reuse the concurrent rotation: (%+v, %d, %v), calls=%d",
			concurrent, concurrentGeneration, err, refreshCalls)
	}
}

func TestPlaybackIdentityCacheSingleFlightAndWaiterCancellation(t *testing.T) {
	cache, err := newPlaybackIdentityCache(time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	started := make(chan struct{})
	release := make(chan struct{})
	var calls atomic.Int32
	refresh := func(context.Context) (playbackIdentity, error) {
		calls.Add(1)
		close(started)
		<-release
		return testPlaybackIdentity("shared"), nil
	}

	type result struct {
		value playbackIdentity
		gen   uint64
		err   error
	}
	firstResult := make(chan result, 1)
	go func() {
		v, g, e := cache.get(context.Background(), false, time.Unix(1, 0), refresh)
		firstResult <- result{v, g, e}
	}()
	<-started

	waiterCtx, cancel := context.WithCancel(context.Background())
	waiterResult := make(chan error, 1)
	go func() {
		_, _, e := cache.get(waiterCtx, true, time.Unix(1, 0), func(context.Context) (playbackIdentity, error) {
			t.Error("waiter must join the active refresh")
			return playbackIdentity{}, nil
		})
		waiterResult <- e
	}()
	cancel()
	if err := <-waiterResult; !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled waiter error = %v", err)
	}
	close(release)
	got := <-firstResult
	if got.err != nil || got.gen != 1 || got.value.DeviceID != "device-shared" || calls.Load() != 1 {
		t.Fatalf("refresh result = %+v, calls=%d", got, calls.Load())
	}
}

func TestPlaybackIdentityCacheRefreshFailureRollsBack(t *testing.T) {
	cache, err := newPlaybackIdentityCache(time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(10, 0)
	old := testPlaybackIdentity("old")
	if _, _, err := cache.get(context.Background(), false, now, func(context.Context) (playbackIdentity, error) {
		return old, nil
	}); err != nil {
		t.Fatal(err)
	}
	refreshErr := errors.New("registration failed")
	if _, _, err := cache.get(context.Background(), true, now.Add(time.Minute), func(context.Context) (playbackIdentity, error) {
		return playbackIdentity{}, refreshErr
	}); !errors.Is(err, refreshErr) {
		t.Fatalf("forced refresh error = %v", err)
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if !cache.hasValue || cache.value != old || cache.generation != 1 {
		t.Fatalf("failed refresh changed committed identity: has=%v value=%+v generation=%d", cache.hasValue, cache.value, cache.generation)
	}
}

func TestPlaybackIdentityCacheCloseCancelsRefreshAndPreventsReuse(t *testing.T) {
	cache, err := newPlaybackIdentityCache(time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	started := make(chan struct{})
	providerCanceled := make(chan struct{})
	result := make(chan error, 1)
	go func() {
		_, _, e := cache.get(context.Background(), false, time.Unix(1, 0), func(ctx context.Context) (playbackIdentity, error) {
			close(started)
			<-ctx.Done()
			close(providerCanceled)
			return playbackIdentity{}, ctx.Err()
		})
		result <- e
	}()
	<-started
	cache.close()
	select {
	case <-providerCanceled:
	case <-time.After(time.Second):
		t.Fatal("close did not cancel the in-flight provider context")
	}
	if err := <-result; !errors.Is(err, errPlaybackIdentityCacheClosed) {
		t.Fatalf("in-flight refresh after close = %v", err)
	}
	if _, _, err := cache.get(context.Background(), false, time.Now(), func(context.Context) (playbackIdentity, error) {
		t.Fatal("closed cache must not refresh")
		return playbackIdentity{}, nil
	}); !errors.Is(err, errPlaybackIdentityCacheClosed) {
		t.Fatalf("get after close = %v", err)
	}
}

func TestPlaybackIdentityCacheRejectsInvalidTTLAndIdentity(t *testing.T) {
	for _, ttl := range []time.Duration{0, -time.Second, 25 * time.Hour} {
		if _, err := newPlaybackIdentityCache(ttl); err == nil {
			t.Fatalf("TTL %s should be rejected", ttl)
		}
	}
	cache, err := newPlaybackIdentityCache(time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := cache.get(context.Background(), false, time.Now(), func(context.Context) (playbackIdentity, error) {
		invalid := testPlaybackIdentity("bad")
		invalid.CDID = ""
		return invalid, nil
	}); err == nil {
		t.Fatal("invalid identity should be rejected")
	}
}
