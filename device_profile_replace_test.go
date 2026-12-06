package core

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

type replacementFaultStore struct {
	base     *memoryProfileStore
	mu       sync.Mutex
	failSave bool
}

func (s *replacementFaultStore) Load(ctx context.Context) (Profile, error) {
	return s.base.Load(ctx)
}

func (s *replacementFaultStore) Save(ctx context.Context, profile Profile) error {
	s.mu.Lock()
	fail := s.failSave
	s.mu.Unlock()
	if fail {
		return errors.New("injected atomic save failure")
	}
	return s.base.Save(ctx, profile)
}

func (s *replacementFaultStore) Delete(ctx context.Context) error {
	return s.base.Delete(ctx)
}

func (s *replacementFaultStore) setSaveFailure(fail bool) {
	s.mu.Lock()
	s.failSave = fail
	s.mu.Unlock()
}

type cancellationDuringSaveStore struct {
	base      *memoryProfileStore
	mu        sync.Mutex
	blockNext bool
	started   chan struct{}
}

func (s *cancellationDuringSaveStore) Load(ctx context.Context) (Profile, error) {
	return s.base.Load(ctx)
}

func (s *cancellationDuringSaveStore) Save(ctx context.Context, profile Profile) error {
	s.mu.Lock()
	block := s.blockNext
	if block {
		s.blockNext = false
	}
	s.mu.Unlock()
	if block {
		close(s.started)
		<-ctx.Done()
		return ctx.Err()
	}
	return s.base.Save(ctx, profile)
}

func (s *cancellationDuringSaveStore) Delete(ctx context.Context) error {
	return s.base.Delete(ctx)
}

func (s *cancellationDuringSaveStore) arm() {
	s.mu.Lock()
	s.blockNext = true
	s.mu.Unlock()
}

func seedReplacementProfile(t *testing.T, store ProfileStore) (DeviceProfile, Profile) {
	t.Helper()
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	profile, err := NewAnonymousDeviceProfile(testDevice(), nil, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	profile.DeviceID = "7100000000000011"
	profile.InstallID = "7200000000000022"
	profile.KlinkEGDI = "old-egdi"
	profile.RegisteredAt = now
	stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Save(context.Background(), stored); err != nil {
		t.Fatal(err)
	}
	return profile, stored
}

func newReplacementTestClient(t *testing.T, server *httptest.Server, store ProfileStore) *Client {
	t.Helper()
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	client, err := NewClient(Options{
		Transport:    server.Client(),
		ProfileStore: store,
		Device:       testDevice(),
		DeviceProtocol: V103DeviceProtocol{
			RegisterOrigin: server.URL, ActivationOrigin: server.URL,
		},
		RequestTimeout: time.Second,
		RequestBudget:  4,
		Clock:          func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	return client
}

func assertProfileStoreBytes(t *testing.T, store ProfileStore, want Profile) {
	t.Helper()
	got, err := store.Load(context.Background())
	if err != nil {
		t.Fatalf("load profile after replacement attempt: %v", err)
	}
	if got.SchemaVersion != want.SchemaVersion || !bytes.Equal(got.Data, want.Data) {
		t.Fatalf("profile store changed after failed replacement: schema=%d want=%d bytes_equal=%t",
			got.SchemaVersion, want.SchemaVersion, bytes.Equal(got.Data, want.Data))
	}
}

func TestReplaceDeviceProfileAtomicallyPersistsFreshRegistration(t *testing.T) {
	var mu sync.Mutex
	registrations := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != v103RegisterPath {
			http.NotFound(w, r)
			return
		}
		mu.Lock()
		registrations++
		mu.Unlock()
		w.Header().Add("Set-Cookie", "ttreq=replacement-ticket; Path=/")
		_, _ = fmt.Fprint(w, `{"device_id_str":"7100000000000099","install_id_str":"7200000000000088","klink_egdi":"new-egdi"}`)
	}))
	t.Cleanup(server.Close)

	store := &memoryProfileStore{}
	oldProfile, _ := seedReplacementProfile(t, store)
	client := newReplacementTestClient(t, server, store)
	client.activatedDeviceID = oldProfile.DeviceID
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	_, _, err := client.playbackIdentityCache.get(context.Background(), false, now, func(context.Context) (playbackIdentity, error) {
		return playbackIdentity{
			DeviceID: "old-playback-device", InstallID: "old-playback-install",
			CDID: "old-cdid", OpenUDID: "old-openudid", ClientUDID: "old-clientudid",
		}, nil
	})
	if err != nil {
		t.Fatalf("seed playback identity cache: %v", err)
	}

	replaced, err := client.ReplaceDeviceProfile(context.Background())
	if err != nil {
		t.Fatalf("ReplaceDeviceProfile: %v", err)
	}
	if replaced.DeviceID != "7100000000000099" || replaced.InstallID != "7200000000000088" ||
		replaced.KlinkEGDI != "new-egdi" || replaced.TTReq != "replacement-ticket" {
		t.Fatalf("replacement profile does not contain registration state: %+v", replaced)
	}
	if replaced.CDID == oldProfile.CDID || replaced.OpenUDID == oldProfile.OpenUDID ||
		replaced.ClientUDID == oldProfile.ClientUDID {
		t.Fatal("replacement reused locally generated anonymous identifiers")
	}
	if client.activatedDeviceID != "" {
		t.Fatalf("activation cache still refers to the old profile: %q", client.activatedDeviceID)
	}
	client.playbackIdentityCache.mu.Lock()
	cacheHasValue := client.playbackIdentityCache.hasValue
	client.playbackIdentityCache.mu.Unlock()
	if cacheHasValue {
		t.Fatal("independent MiniReel identity was not invalidated after profile replacement")
	}

	stored, err := client.LoadProfile(context.Background())
	if err != nil {
		t.Fatalf("LoadProfile after replacement: %v", err)
	}
	persisted, err := decodeDeviceProfile(stored, defaultMaxProfileBytes)
	if err != nil {
		t.Fatalf("decode persisted replacement: %v", err)
	}
	if persisted.DeviceID != replaced.DeviceID || persisted.InstallID != replaced.InstallID ||
		persisted.CDID != replaced.CDID || persisted.RegisteredAt.IsZero() {
		t.Fatalf("persisted profile != replacement result: persisted=%+v replaced=%+v", persisted, replaced)
	}
	mu.Lock()
	gotRegistrations := registrations
	mu.Unlock()
	if gotRegistrations != 1 {
		t.Fatalf("registration calls=%d, want exactly one staged registration", gotRegistrations)
	}
}

func TestReplaceDeviceProfileKeepsPreviousProfileOnFailure(t *testing.T) {
	for _, tc := range []struct {
		name     string
		status   int
		body     string
		failSave bool
	}{
		{name: "server rejects registration", status: http.StatusServiceUnavailable, body: `{"error":"unavailable"}`},
		{name: "malformed identity response", status: http.StatusOK, body: `{"device_id_str":"0","install_id_str":"7200000000000088"}`},
		{name: "atomic store rejects replacement", status: http.StatusOK, body: `{"device_id_str":"7100000000000099","install_id_str":"7200000000000088"}`, failSave: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &replacementFaultStore{base: &memoryProfileStore{}}
			oldProfile, oldStored := seedReplacementProfile(t, store)
			if tc.failSave {
				store.setSaveFailure(true)
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != v103RegisterPath {
					http.NotFound(w, r)
					return
				}
				w.WriteHeader(tc.status)
				_, _ = fmt.Fprint(w, tc.body)
			}))
			t.Cleanup(server.Close)
			client := newReplacementTestClient(t, server, store)
			client.activatedDeviceID = oldProfile.DeviceID

			_, err := client.ReplaceDeviceProfile(context.Background())
			if err == nil {
				t.Fatal("ReplaceDeviceProfile unexpectedly succeeded")
			}
			assertProfileStoreBytes(t, store, oldStored)
			if client.activatedDeviceID != oldProfile.DeviceID {
				t.Fatalf("failed replacement cleared activation cache: got %q want %q", client.activatedDeviceID, oldProfile.DeviceID)
			}
		})
	}
}

func TestReplaceDeviceProfileDoesNotStartRegistrationAfterCancellation(t *testing.T) {
	store := &memoryProfileStore{}
	_, oldStored := seedReplacementProfile(t, store)
	var mu sync.Mutex
	registrations := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		registrations++
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprint(w, `{"device_id_str":"7100000000000099","install_id_str":"7200000000000088"}`)
	}))
	t.Cleanup(server.Close)
	client := newReplacementTestClient(t, server, store)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := client.ReplaceDeviceProfile(ctx)
	if err == nil || ErrorCodeOf(err) != CodeCanceled {
		t.Fatalf("ReplaceDeviceProfile error=%v, want CodeCanceled", err)
	}
	assertProfileStoreBytes(t, store, oldStored)
	mu.Lock()
	gotRegistrations := registrations
	mu.Unlock()
	if gotRegistrations != 0 {
		t.Fatalf("registration calls=%d after canceled context, want 0", gotRegistrations)
	}
}

func TestPlaybackIdentityCacheInvalidateCancelsActiveRefresh(t *testing.T) {
	cache, err := newPlaybackIdentityCache(time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cache.close)

	started := make(chan struct{})
	result := make(chan error, 1)
	go func() {
		_, _, err := cache.get(context.Background(), false, time.Now(), func(ctx context.Context) (playbackIdentity, error) {
			close(started)
			<-ctx.Done()
			return playbackIdentity{}, ctx.Err()
		})
		result <- err
	}()

	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("identity refresh did not start")
	}
	cache.invalidate()

	select {
	case err := <-result:
		if !errors.Is(err, errPlaybackIdentityInvalidated) {
			t.Fatalf("in-flight refresh error=%v, want invalidation sentinel", err)
		}
	case <-time.After(time.Second):
		t.Fatal("in-flight identity refresh did not finish after invalidation")
	}
	cache.mu.Lock()
	hasValue := cache.hasValue
	cache.mu.Unlock()
	if hasValue {
		t.Fatal("invalidated in-flight refresh published a stale identity")
	}
}

// TestReplaceDeviceProfileCancellationDuringRegistrationPreservesPreviousProfile
// covers cancellation after the replacement request is in flight but before the
// server returns a candidate identity.
func TestReplaceDeviceProfileCancellationDuringRegistrationPreservesPreviousProfile(t *testing.T) {
	store := &memoryProfileStore{}
	_, oldStored := seedReplacementProfile(t, store)
	started := make(chan struct{})
	serverDone := make(chan struct{})
	var startOnce sync.Once
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		startOnce.Do(func() { close(started) })
		select {
		case <-r.Context().Done():
		case <-serverDone:
		}
	}))
	defer server.Close()
	defer server.CloseClientConnections()
	defer close(serverDone)
	client := newReplacementTestClient(t, server, store)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := client.ReplaceDeviceProfile(ctx)
		done <- err
	}()
	select {
	case <-started:
	case <-time.After(time.Second):
		cancel()
		t.Fatal("replacement registration request did not start")
	}
	cancel()
	select {
	case err := <-done:
		if err == nil || ErrorCodeOf(err) != CodeCanceled {
			t.Fatalf("ReplaceDeviceProfile error=%v, want CodeCanceled after in-flight registration cancellation", err)
		}
	case <-time.After(time.Second):
		t.Fatal("replacement did not stop after registration cancellation")
	}
	assertProfileStoreBytes(t, store, oldStored)
}

// TestReplaceDeviceProfileCancellationDuringPersistencePreservesPreviousProfile
// covers cancellation while the atomic ProfileStore commit is still pending.
func TestReplaceDeviceProfileCancellationDuringPersistencePreservesPreviousProfile(t *testing.T) {
	store := &cancellationDuringSaveStore{
		base:    &memoryProfileStore{},
		started: make(chan struct{}),
	}
	_, oldStored := seedReplacementProfile(t, store)
	store.arm()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != v103RegisterPath {
			http.NotFound(w, r)
			return
		}
		_, _ = fmt.Fprint(w, `{"device_id_str":"7100000000000099","install_id_str":"7200000000000088","klink_egdi":"new-egdi"}`)
	}))
	t.Cleanup(server.Close)
	client := newReplacementTestClient(t, server, store)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := client.ReplaceDeviceProfile(ctx)
		done <- err
	}()
	select {
	case <-store.started:
	case <-time.After(time.Second):
		cancel()
		t.Fatal("replacement did not reach ProfileStore.Save")
	}
	cancel()
	select {
	case err := <-done:
		if err == nil || ErrorCodeOf(err) != CodeCanceled {
			t.Fatalf("ReplaceDeviceProfile error=%v, want CodeCanceled after persistence cancellation", err)
		}
	case <-time.After(time.Second):
		t.Fatal("replacement did not stop after persistence cancellation")
	}
	assertProfileStoreBytes(t, store, oldStored)
}
