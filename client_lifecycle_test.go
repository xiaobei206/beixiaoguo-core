package core

import (
	"context"
	"errors"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type lifecycleRoundTripper func(*http.Request) (*http.Response, error)

func (roundTrip lifecycleRoundTripper) RoundTrip(request *http.Request) (*http.Response, error) {
	return roundTrip(request)
}

type closeSignalBody struct {
	readStarted chan struct{}
	closed      chan struct{}
	closeOnce   sync.Once
	closeCount  atomic.Int32
}

func newCloseSignalBody() *closeSignalBody {
	return &closeSignalBody{
		readStarted: make(chan struct{}),
		closed:      make(chan struct{}),
	}
}

func (body *closeSignalBody) Read([]byte) (int, error) {
	select {
	case <-body.readStarted:
	default:
		close(body.readStarted)
	}
	<-body.closed
	return 0, errors.New("body closed")
}

func (body *closeSignalBody) Close() error {
	body.closeCount.Add(1)
	body.closeOnce.Do(func() { close(body.closed) })
	return nil
}

type blockingLifecycleProfileStore struct {
	started chan struct{}
}

func (store *blockingLifecycleProfileStore) Load(ctx context.Context) (Profile, error) {
	close(store.started)
	<-ctx.Done()
	return Profile{}, ctx.Err()
}
func (*blockingLifecycleProfileStore) Save(context.Context, Profile) error { return nil }
func (*blockingLifecycleProfileStore) Delete(context.Context) error        { return nil }

func TestClientCloseCancelsInFlightRequestAndRejectsNewOperations(t *testing.T) {
	started := make(chan struct{})
	var calls atomic.Int32
	client, err := NewClient(Options{
		RoundTripper: lifecycleRoundTripper(func(request *http.Request) (*http.Response, error) {
			if calls.Add(1) == 1 {
				close(started)
			}
			<-request.Context().Done()
			return nil, request.Context().Err()
		}),
	})
	if err != nil {
		t.Fatal(err)
	}

	request, err := http.NewRequest(http.MethodGet, "https://core.invalid/in-flight", nil)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, requestErr := client.Do(context.Background(), request)
		done <- requestErr
	}()

	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("request did not enter RoundTripper")
	}
	if err := client.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	select {
	case requestErr := <-done:
		if got := ErrorCodeOf(requestErr); got != CodeCanceled {
			t.Fatalf("in-flight request error code = %q, want %q (err=%v)", got, CodeCanceled, requestErr)
		}
	case <-time.After(time.Second):
		t.Fatal("in-flight request was not canceled by Close")
	}

	rejected, err := http.NewRequest(http.MethodGet, "https://core.invalid/after-close", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Do(context.Background(), rejected); ErrorCodeOf(err) != CodeCanceled {
		t.Fatalf("operation after Close error code = %q, want %q (err=%v)", ErrorCodeOf(err), CodeCanceled, err)
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("RoundTripper calls = %d, want 1", got)
	}
}

func TestClientCloseCancelsReturnedBodyAndReleasesRequestSlotOnce(t *testing.T) {
	body := newCloseSignalBody()
	client, err := NewClient(Options{
		MaxConcurrentRequests: 1,
		RoundTripper: lifecycleRoundTripper(func(request *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusOK, Body: body, Request: request}, nil
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	request, err := http.NewRequest(http.MethodGet, "https://core.invalid/body", nil)
	if err != nil {
		t.Fatal(err)
	}
	response, err := client.Do(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}

	readDone := make(chan error, 1)
	go func() {
		_, readErr := io.Copy(io.Discard, response.Body)
		readDone <- readErr
	}()
	select {
	case <-body.readStarted:
	case <-time.After(time.Second):
		t.Fatal("response body Read did not start")
	}

	if err := client.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	select {
	case <-body.closed:
	case <-time.After(time.Second):
		t.Fatal("Close did not close the returned response body")
	}
	select {
	case readErr := <-readDone:
		if got := ErrorCodeOf(readErr); got != CodeCanceled {
			t.Fatalf("body read error code = %q, want %q (err=%v)", got, CodeCanceled, readErr)
		}
	case <-time.After(time.Second):
		t.Fatal("Close did not unblock response body Read")
	}

	deadline := time.Now().Add(time.Second)
	for len(client.requestSlots) != 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if got := len(client.requestSlots); got != 0 {
		t.Fatalf("request slots after Close = %d, want 0", got)
	}
	_ = response.Body.Close()
	if got := body.closeCount.Load(); got != 1 {
		t.Fatalf("underlying body Close calls = %d, want exactly 1", got)
	}
}

func TestClientCloseCancelsProfileStoreOperationAndRejectsLaterCalls(t *testing.T) {
	store := &blockingLifecycleProfileStore{started: make(chan struct{})}
	client, err := NewClient(Options{ProfileStore: store})
	if err != nil {
		t.Fatal(err)
	}

	done := make(chan error, 1)
	go func() {
		_, loadErr := client.LoadProfile(context.Background())
		done <- loadErr
	}()
	select {
	case <-store.started:
	case <-time.After(time.Second):
		t.Fatal("ProfileStore.Load did not start")
	}
	if err := client.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	select {
	case loadErr := <-done:
		if got := ErrorCodeOf(loadErr); got != CodeCanceled {
			t.Fatalf("ProfileStore.Load error code = %q, want %q (err=%v)", got, CodeCanceled, loadErr)
		}
	case <-time.After(time.Second):
		t.Fatal("Close did not cancel ProfileStore.Load")
	}
	if _, err := client.LoadProfile(context.Background()); ErrorCodeOf(err) != CodeCanceled {
		t.Fatalf("LoadProfile after Close error code = %q, want %q (err=%v)", ErrorCodeOf(err), CodeCanceled, err)
	}
}

type lateSuccessProfileStore struct {
	started chan struct{}
	release chan struct{}
	once    sync.Once
}

func newLateSuccessProfileStore() *lateSuccessProfileStore {
	return &lateSuccessProfileStore{started: make(chan struct{}), release: make(chan struct{})}
}

func (store *lateSuccessProfileStore) wait() {
	store.once.Do(func() { close(store.started) })
	<-store.release
}

func (store *lateSuccessProfileStore) Load(context.Context) (Profile, error) {
	store.wait()
	return Profile{Data: []byte("late profile")}, nil
}
func (store *lateSuccessProfileStore) Save(context.Context, Profile) error {
	store.wait()
	return nil
}
func (store *lateSuccessProfileStore) Delete(context.Context) error {
	store.wait()
	return nil
}

func TestClientCloseRejectsLateSuccessfulProfileStoreCallbacks(t *testing.T) {
	tests := []struct {
		name string
		run  func(*Client) error
	}{
		{
			name: "load",
			run: func(client *Client) error {
				_, err := client.LoadProfile(context.Background())
				return err
			},
		},
		{
			name: "save",
			run: func(client *Client) error {
				return client.SaveProfile(context.Background(), Profile{Data: []byte("input")})
			},
		},
		{
			name: "delete",
			run: func(client *Client) error {
				return client.DeleteProfile(context.Background())
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			store := newLateSuccessProfileStore()
			client, err := NewClient(Options{ProfileStore: store})
			if err != nil {
				t.Fatal(err)
			}
			if test.name == "delete" {
				client.activatedDeviceID = "cached-device"
			}

			done := make(chan error, 1)
			go func() { done <- test.run(client) }()
			select {
			case <-store.started:
			case <-time.After(time.Second):
				t.Fatal("ProfileStore callback did not start")
			}

			if err := client.Close(); err != nil {
				t.Fatalf("Close: %v", err)
			}
			close(store.release)
			select {
			case operationErr := <-done:
				if got := ErrorCodeOf(operationErr); got != CodeCanceled {
					t.Fatalf("late successful callback error code = %q, want %q (err=%v)", got, CodeCanceled, operationErr)
				}
			case <-time.After(time.Second):
				t.Fatal("ProfileStore operation did not finish after callback release")
			}
			if test.name == "delete" && client.activatedDeviceID != "cached-device" {
				t.Fatalf("late DeleteProfile mutated activation cache: %q", client.activatedDeviceID)
			}
		})
	}
}

func TestClientCloseIsConcurrentAndIdempotent(t *testing.T) {
	client, err := NewClient(Options{})
	if err != nil {
		t.Fatal(err)
	}
	var group sync.WaitGroup
	for i := 0; i < 16; i++ {
		group.Add(1)
		go func() {
			defer group.Done()
			if err := client.Close(); err != nil {
				t.Errorf("Close: %v", err)
			}
		}()
	}
	group.Wait()
	if err := client.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
}


// A synchronous protocol adapter may not accept a context. If Client.Close
// races with such a callback, its late success must not escape the operation.
func TestClientCloseRejectsLateSynchronousOperationSuccess(t *testing.T) {
	client, err := NewClient(Options{})
	if err != nil {
		t.Fatal(err)
	}
	started := make(chan struct{})
	release := make(chan struct{})
	done := make(chan error, 1)

	go func() {
		done <- client.withClientOperation(context.Background(), "test.lifecycle", func(context.Context) error {
			close(started)
			<-release
			return nil
		})
	}()

	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("operation callback did not start")
	}
	if err := client.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	close(release)

	select {
	case operationErr := <-done:
		if got := ErrorCodeOf(operationErr); got != CodeCanceled {
			t.Fatalf("late synchronous operation error code = %q, want %q (err=%v)", got, CodeCanceled, operationErr)
		}
	case <-time.After(time.Second):
		t.Fatal("late synchronous operation did not finish")
	}
}
