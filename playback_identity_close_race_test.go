package core

import (
	"context"
	"errors"
	"testing"
	"time"
)

// A provider may finish concurrently with Close even after its context has
// been canceled. Its late result must never repopulate the closed cache.
func TestPlaybackIdentityCacheCloseRejectsLateProviderSuccess(t *testing.T) {
	cache, err := newPlaybackIdentityCache(time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	started := make(chan struct{})
	release := make(chan struct{})
	result := make(chan error, 1)
	go func() {
		_, _, err := cache.get(context.Background(), false, time.Unix(1, 0), func(context.Context) (playbackIdentity, error) {
			close(started)
			<-release // Deliberately ignore cancellation to model a late provider.
			return testPlaybackIdentity("late"), nil
		})
		result <- err
	}()
	<-started

	cache.close()
	close(release)

	select {
	case err := <-result:
		if !errors.Is(err, errPlaybackIdentityCacheClosed) {
			t.Fatalf("late refresh result error = %v, want cache closed", err)
		}
	case <-time.After(time.Second):
		t.Fatal("late provider completion did not return")
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()
	if cache.hasValue || cache.generation != 0 || cache.value != (playbackIdentity{}) {
		t.Fatalf("late provider repopulated closed cache: has=%v generation=%d value=%+v", cache.hasValue, cache.generation, cache.value)
	}
}
