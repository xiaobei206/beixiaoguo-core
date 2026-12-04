package core

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type playbackIdentityProviderFunc func(time.Time, DeviceDescriptor, playbackIdentityExchange) (playbackIdentity, error)

func (f playbackIdentityProviderFunc) RefreshPlaybackIdentity(now time.Time, device DeviceDescriptor, exchange playbackIdentityExchange) (playbackIdentity, error) {
	return f(now, device, exchange)
}

type playbackIdentityRoundTripperFunc func(*http.Request) (*http.Response, error)

func (f playbackIdentityRoundTripperFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func playbackIdentityTestRequest(payload string) *http.Request {
	request, err := http.NewRequest(http.MethodPost, "https://identity.fixture.invalid/register", strings.NewReader(payload))
	if err != nil {
		panic(err)
	}
	return request
}

func runPlaybackIdentityForTest(client *Client, ctx context.Context, budget int) (playbackIdentity, uint64, error) {
	var value playbackIdentity
	var generation uint64
	err := client.withClientOperation(ctx, "test.playback_identity", func(operationCtx context.Context) error {
		budgeted := context.WithValue(operationCtx, requestBudgetKey{}, &requestBudget{limit: int64(budget)})
		var refreshErr error
		value, generation, refreshErr = client.getPlaybackIdentity(budgeted, false)
		return refreshErr
	})
	return value, generation, err
}

func newPlaybackIdentityTestClient(t *testing.T, roundTripper RoundTripper, store ProfileStore, maxConcurrent int, maxRequestBody int64) *Client {
	t.Helper()
	client, err := NewClient(Options{
		RoundTripper:          roundTripper,
		ProfileStore:          store,
		MaxConcurrentRequests: maxConcurrent,
		MaxRequestBodyBytes:   maxRequestBody,
		RequestTimeout:        time.Second,
		Clock:                 func() time.Time { return time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC) },
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	return client
}

func TestPlaybackIdentityExchangeSharesOneOperationBudget(t *testing.T) {
	var calls atomic.Int32
	client := newPlaybackIdentityTestClient(t, playbackIdentityRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		calls.Add(1)
		return playbackResponse(request, http.StatusOK, "registered"), nil
	}), nil, 2, 128)

	client.playbackIdentityProvider = playbackIdentityProviderFunc(func(_ time.Time, _ DeviceDescriptor, exchange playbackIdentityExchange) (playbackIdentity, error) {
		if _, body, err := exchange(playbackIdentityTestRequest("registration")); err != nil || string(body) != "registered" {
			return playbackIdentity{}, errors.Join(err, errors.New("unexpected registration response"))
		}
		_, _, err := exchange(playbackIdentityTestRequest("second exchange must not run"))
		return playbackIdentity{}, err
	})

	_, _, err := runPlaybackIdentityForTest(client, context.Background(), 1)
	if ErrorCodeOf(err) != CodeRequestBudgetExceeded {
		t.Fatalf("refresh error = %v, want CodeRequestBudgetExceeded", err)
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("RoundTripper calls = %d, want exactly one", got)
	}
}

func TestPlaybackIdentityExchangeAllowsBodylessActivationGETWithinSameBudget(t *testing.T) {
	var methods []string
	client := newPlaybackIdentityTestClient(t, playbackIdentityRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		methods = append(methods, request.Method)
		if request.URL.Scheme != "https" || request.URL.Host != "identity.fixture.invalid" {
			t.Errorf("unexpected identity exchange URL: %s", request.URL)
		}
		if request.Method == http.MethodGet && request.Body != http.NoBody {
			t.Errorf("activation GET body = %#v, want http.NoBody", request.Body)
		}
		return playbackResponse(request, http.StatusOK, "ok"), nil
	}), nil, 2, 128)

	client.playbackIdentityProvider = playbackIdentityProviderFunc(func(_ time.Time, _ DeviceDescriptor, exchange playbackIdentityExchange) (playbackIdentity, error) {
		if _, _, err := exchange(playbackIdentityTestRequest("registration")); err != nil {
			return playbackIdentity{}, err
		}
		request, err := http.NewRequest(http.MethodGet, "https://identity.fixture.invalid/activate", nil)
		if err != nil {
			return playbackIdentity{}, err
		}
		if _, _, err := exchange(request); err != nil {
			return playbackIdentity{}, err
		}
		return testPlaybackIdentity("get"), nil
	})

	value, generation, err := runPlaybackIdentityForTest(client, context.Background(), 2)
	if err != nil || generation != 1 || value.DeviceID != "device-get" {
		t.Fatalf("identity exchange result = (%+v, %d, %v)", value, generation, err)
	}
	if got, want := strings.Join(methods, ","), "POST,GET"; got != want {
		t.Fatalf("identity exchange methods = %q, want %q", got, want)
	}
}

func TestPlaybackIdentityExchangeEnforcesRequestBodyBoundAndRedirectPolicy(t *testing.T) {
	t.Run("request body bound before transport", func(t *testing.T) {
		var calls atomic.Int32
		client := newPlaybackIdentityTestClient(t, playbackIdentityRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
			calls.Add(1)
			return playbackResponse(request, http.StatusOK, "unexpected"), nil
		}), nil, 1, 4)
		client.playbackIdentityProvider = playbackIdentityProviderFunc(func(_ time.Time, _ DeviceDescriptor, exchange playbackIdentityExchange) (playbackIdentity, error) {
			_, _, err := exchange(playbackIdentityTestRequest("payload exceeds bound"))
			return playbackIdentity{}, err
		})

		_, _, err := runPlaybackIdentityForTest(client, context.Background(), 2)
		if ErrorCodeOf(err) != CodeInvalidArgument {
			t.Fatalf("refresh error = %v, want CodeInvalidArgument", err)
		}
		if got := calls.Load(); got != 0 {
			t.Fatalf("RoundTripper calls = %d, want 0", got)
		}
	})

	t.Run("signed registration redirect is rejected", func(t *testing.T) {
		var calls atomic.Int32
		client := newPlaybackIdentityTestClient(t, playbackIdentityRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
			calls.Add(1)
			return &http.Response{
				StatusCode: http.StatusFound,
				Header:     http.Header{"Location": []string{"https://identity.fixture.invalid/redirected"}},
				Body:       io.NopCloser(strings.NewReader("redirect")),
				Request:    request,
			}, nil
		}), nil, 2, 128)
		client.playbackIdentityProvider = playbackIdentityProviderFunc(func(_ time.Time, _ DeviceDescriptor, exchange playbackIdentityExchange) (playbackIdentity, error) {
			_, _, err := exchange(playbackIdentityTestRequest("registration"))
			return playbackIdentity{}, err
		})

		_, _, err := runPlaybackIdentityForTest(client, context.Background(), 2)
		if err == nil {
			t.Fatal("expected signed/no-redirect policy to reject the redirect")
		}
		if got := calls.Load(); got != 1 {
			t.Fatalf("RoundTripper calls = %d, want exactly one (no redirect follow)", got)
		}
	})
}

func TestPlaybackIdentityExchangeSharesRequestSlotLimit(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	var calls atomic.Int32
	client := newPlaybackIdentityTestClient(t, playbackIdentityRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		calls.Add(1)
		close(started)
		<-release
		return playbackResponse(request, http.StatusOK, "registered"), nil
	}), nil, 1, 128)

	client.playbackIdentityProvider = playbackIdentityProviderFunc(func(_ time.Time, _ DeviceDescriptor, exchange playbackIdentityExchange) (playbackIdentity, error) {
		type exchangeResult struct {
			body []byte
			err  error
		}
		firstDone := make(chan exchangeResult, 1)
		go func() {
			_, body, err := exchange(playbackIdentityTestRequest("first"))
			firstDone <- exchangeResult{body: body, err: err}
		}()
		<-started
		_, _, secondErr := exchange(playbackIdentityTestRequest("second"))
		close(release)
		first := <-firstDone
		if ErrorCodeOf(secondErr) != CodeConcurrencyLimit {
			return playbackIdentity{}, errors.New("second exchange did not respect the Client request slot limit")
		}
		if first.err != nil || string(first.body) != "registered" {
			return playbackIdentity{}, errors.Join(first.err, errors.New("first exchange failed"))
		}
		return testPlaybackIdentity("slot-bound"), nil
	})

	value, generation, err := runPlaybackIdentityForTest(client, context.Background(), 4)
	if err != nil || generation != 1 || value.DeviceID != "device-slot-bound" {
		t.Fatalf("identity result = (%+v, %d, %v)", value, generation, err)
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("RoundTripper calls = %d, want exactly one", got)
	}
}

func TestPlaybackIdentitySingleFlightDoesNotTouchCatalogProfileStore(t *testing.T) {
	store := &playbackMemoryStore{profile: Profile{Data: []byte("catalog-profile-must-remain-identical")}}
	store.mu.Lock()
	before := append([]byte(nil), store.profile.Data...)
	store.mu.Unlock()

	var providerCalls atomic.Int32
	var transportCalls atomic.Int32
	providerStarted := make(chan struct{})
	releaseProvider := make(chan struct{})
	client := newPlaybackIdentityTestClient(t, playbackIdentityRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		transportCalls.Add(1)
		return playbackResponse(request, http.StatusOK, "ok"), nil
	}), store, 2, 128)
	client.playbackIdentityProvider = playbackIdentityProviderFunc(func(_ time.Time, _ DeviceDescriptor, exchange playbackIdentityExchange) (playbackIdentity, error) {
		providerCalls.Add(1)
		if _, _, err := exchange(playbackIdentityTestRequest("register")); err != nil {
			return playbackIdentity{}, err
		}
		close(providerStarted)
		<-releaseProvider
		return testPlaybackIdentity("shared"), nil
	})

	type result struct {
		value playbackIdentity
		gen   uint64
		err   error
	}
	firstDone := make(chan result, 1)
	go func() {
		value, generation, err := runPlaybackIdentityForTest(client, context.Background(), 4)
		firstDone <- result{value: value, gen: generation, err: err}
	}()
	<-providerStarted

	secondDone := make(chan result, 1)
	go func() {
		value, generation, err := runPlaybackIdentityForTest(client, context.Background(), 4)
		secondDone <- result{value: value, gen: generation, err: err}
	}()
	deadline := time.After(time.Second)
	for {
		client.lifecycleMu.Lock()
		active := len(client.operations)
		client.lifecycleMu.Unlock()
		if active >= 2 {
			break
		}
		select {
		case <-deadline:
			t.Fatal("second Client operation was not admitted")
		default:
			time.Sleep(time.Millisecond)
		}
	}
	close(releaseProvider)

	first := <-firstDone
	second := <-secondDone
	for index, got := range []result{first, second} {
		if got.err != nil || got.gen != 1 || got.value.DeviceID != "device-shared" {
			t.Fatalf("waiter %d result = (%+v, %d, %v)", index+1, got.value, got.gen, got.err)
		}
	}
	if got := providerCalls.Load(); got != 1 {
		t.Fatalf("provider calls = %d, want one single-flight refresh", got)
	}
	if got := transportCalls.Load(); got != 1 {
		t.Fatalf("transport calls = %d, want one shared registration exchange", got)
	}
	store.mu.Lock()
	after := append([]byte(nil), store.profile.Data...)
	store.mu.Unlock()
	if string(after) != string(before) {
		t.Fatalf("catalog ProfileStore bytes changed: before=%q after=%q", before, after)
	}
}

func TestPlaybackIdentityExchangeIsCanceledByCallerAndClientClose(t *testing.T) {
	for _, mode := range []string{"caller", "client_close"} {
		t.Run(mode, func(t *testing.T) {
			started := make(chan struct{})
			client := newPlaybackIdentityTestClient(t, playbackIdentityRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
				close(started)
				<-request.Context().Done()
				return nil, request.Context().Err()
			}), nil, 1, 128)
			client.playbackIdentityProvider = playbackIdentityProviderFunc(func(_ time.Time, _ DeviceDescriptor, exchange playbackIdentityExchange) (playbackIdentity, error) {
				_, _, err := exchange(playbackIdentityTestRequest("registration"))
				return playbackIdentity{}, err
			})

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			done := make(chan error, 1)
			go func() {
				_, _, err := runPlaybackIdentityForTest(client, ctx, 2)
				done <- err
			}()
			select {
			case <-started:
			case <-time.After(time.Second):
				t.Fatal("identity exchange did not reach RoundTripper")
			}

			if mode == "caller" {
				cancel()
			} else if err := client.Close(); err != nil {
				t.Fatalf("Client.Close: %v", err)
			}

			select {
			case err := <-done:
				if err == nil {
					t.Fatal("expected cancellation to abort the identity refresh")
				}
				if mode == "caller" && !errors.Is(err, context.Canceled) {
					t.Fatalf("caller cancellation error = %v", err)
				}
				if mode == "client_close" &&
					!errors.Is(err, context.Canceled) &&
					!errors.Is(err, errPlaybackIdentityCacheClosed) {
					t.Fatalf("Client.Close error = %v, want cancellation or closed-cache error", err)
				}
			case <-time.After(time.Second):
				t.Fatal("identity exchange did not stop after cancellation")
			}
		})
	}
}

func TestPlaybackIdentityRequiresBoundClientOperationAndBudget(t *testing.T) {
	client := newPlaybackIdentityTestClient(t, playbackIdentityRoundTripperFunc(func(request *http.Request) (*http.Response, error) {
		return playbackResponse(request, http.StatusOK, "unused"), nil
	}), nil, 1, 128)
	client.playbackIdentityProvider = playbackIdentityProviderFunc(func(_ time.Time, _ DeviceDescriptor, _ playbackIdentityExchange) (playbackIdentity, error) {
		return testPlaybackIdentity("unused"), nil
	})
	if _, _, err := client.getPlaybackIdentity(context.Background(), false); !errors.Is(err, errPlaybackIdentityOperationRequired) {
		t.Fatalf("unbound identity refresh error = %v", err)
	}
}
