package core

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

type memoryProfileStore struct {
	mu sync.Mutex
	p  Profile
	ok bool
}

func (s *memoryProfileStore) Load(ctx context.Context) (Profile, error) {
	if err := ctx.Err(); err != nil {
		return Profile{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.ok {
		return Profile{}, ErrProfileNotFound
	}
	return cloneProfile(s.p), nil
}
func (s *memoryProfileStore) Save(ctx context.Context, p Profile) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.p, s.ok = cloneProfile(p), true
	return nil
}
func (s *memoryProfileStore) Delete(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.p, s.ok = Profile{}, false
	return nil
}

type testTransport func(*http.Request) (*http.Response, error)

func (f testTransport) Do(r *http.Request) (*http.Response, error) { return f(r) }

type trackedBody struct{ closed bool }

func (b *trackedBody) Read([]byte) (int, error) { return 0, io.EOF }
func (b *trackedBody) Close() error {
	b.closed = true
	return nil
}

func TestClientFixtureAndProfileStore(t *testing.T) {
	fixture, err := os.ReadFile("testdata/transport/ok.json")
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/fixture" || r.Header.Get("X-Core-Test") != "fixture" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fixture)
	}))
	defer server.Close()

	store := &memoryProfileStore{}
	client, err := NewClient(Options{Transport: server.Client(), ProfileStore: store, RequestTimeout: 2 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	request, _ := http.NewRequest(http.MethodGet, server.URL+"/fixture", nil)
	request.Header.Set("X-Core-Test", "fixture")
	response, err := client.Do(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var got map[string]string
	if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got["status"] != "ok" || got["source"] != "local-fixture" {
		t.Fatalf("fixture = %#v", got)
	}

	profile := Profile{SchemaVersion: 1, Data: []byte("anonymous")}
	if err := client.SaveProfile(context.Background(), profile); err != nil {
		t.Fatal(err)
	}
	loaded, err := client.LoadProfile(context.Background())
	if err != nil || loaded.SchemaVersion != 1 || string(loaded.Data) != "anonymous" {
		t.Fatalf("loaded=%+v err=%v", loaded, err)
	}
	if err := client.DeleteProfile(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := client.LoadProfile(context.Background()); ErrorCodeOf(err) != CodeProfileNotFound {
		t.Fatalf("not-found code=%q", ErrorCodeOf(err))
	}
}

func TestClientFakeTransportAndErrorBodyCleanup(t *testing.T) {
	body := &trackedBody{}
	client, err := NewClient(Options{Transport: testTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/catalog" || r.Header.Get("X-Fixture") != "yes" {
			t.Errorf("request = %v", r)
		}
		return &http.Response{StatusCode: http.StatusFound, Body: body}, errors.New("redirect rejected")
	})})
	if err != nil {
		t.Fatal(err)
	}
	request, _ := http.NewRequest(http.MethodGet, "https://fixture.invalid/catalog", nil)
	request.Header.Set("X-Fixture", "yes")
	if _, err := client.Do(context.Background(), request); ErrorCodeOf(err) != CodeTransport {
		t.Fatalf("error code=%q", ErrorCodeOf(err))
	}
	if !body.closed {
		t.Fatal("response body was not closed")
	}
}

func TestClientTimeoutAndCancellation(t *testing.T) {
	started := make(chan struct{}, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started <- struct{}{}
		<-r.Context().Done()
	}))
	defer server.Close()
	request, _ := http.NewRequest(http.MethodGet, server.URL, nil)
	client, err := NewClient(Options{Transport: server.Client(), RequestTimeout: 30 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Do(context.Background(), request); ErrorCodeOf(err) != CodeTimeout {
		t.Fatalf("timeout code=%q err=%v", ErrorCodeOf(err), err)
	}
	<-started

	client, err = NewClient(Options{Transport: server.Client(), RequestTimeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, callErr := client.Do(ctx, request)
		done <- callErr
	}()
	<-started
	cancel()
	select {
	case err := <-done:
		if ErrorCodeOf(err) != CodeCanceled {
			t.Fatalf("cancel code=%q err=%v", ErrorCodeOf(err), err)
		}
	case <-time.After(time.Second):
		t.Fatal("request did not stop after cancellation")
	}
}

func TestClientValidationAndSafeErrors(t *testing.T) {
	if _, err := NewClient(Options{RequestTimeout: -time.Second}); ErrorCodeOf(err) != CodeInvalidArgument {
		t.Fatalf("negative timeout: %v", err)
	}
	client, err := NewClient(Options{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Do(context.Background(), nil); ErrorCodeOf(err) != CodeInvalidArgument {
		t.Fatalf("nil request: %v", err)
	}
	if _, err := client.Do(context.Background(), &http.Request{}); ErrorCodeOf(err) != CodeInvalidArgument {
		t.Fatalf("nil request URL: %v", err)
	}
	if _, err := client.LoadProfile(context.Background()); ErrorCodeOf(err) != CodeProfileStoreUnavailable {
		t.Fatalf("missing store: %v", err)
	}
	cause := errors.New("secret token should not print")
	wrapped := newCoreError(CodeTransport, "client.do", cause)
	if strings.Contains(wrapped.Error(), "secret token") || !errors.Is(wrapped, cause) {
		t.Fatalf("unsafe or lost cause: %v", wrapped)
	}
}

func BenchmarkClientInitialization(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		c, err := NewClient(Options{})
		if err != nil {
			b.Fatal(err)
		}
		_ = c.Close()
	}
}
func BenchmarkClientDoFakeTransport(b *testing.B) {
	c, err := NewClient(Options{Transport: testTransport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("{}"))}, nil
	})})
	if err != nil {
		b.Fatal(err)
	}
	req, _ := http.NewRequest(http.MethodGet, "https://fixture.invalid/item", nil)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r, err := c.Do(context.Background(), req)
		if err != nil {
			b.Fatal(err)
		}
		_, _ = io.Copy(io.Discard, r.Body)
		_ = r.Body.Close()
	}
}

type retainingProfileStore struct {
	profile Profile
}

func (s *retainingProfileStore) Load(context.Context) (Profile, error) {
	return Profile{}, ErrProfileNotFound
}
func (s *retainingProfileStore) Save(_ context.Context, profile Profile) error {
	s.profile = profile
	return nil
}
func (s *retainingProfileStore) Delete(context.Context) error { return nil }

func TestSaveProfileCopiesCallerData(t *testing.T) {
	store := &retainingProfileStore{}
	client, err := NewClient(Options{ProfileStore: store})
	if err != nil {
		t.Fatal(err)
	}
	input := []byte("anonymous-profile")
	if err := client.SaveProfile(context.Background(), Profile{SchemaVersion: 1, Data: input}); err != nil {
		t.Fatal(err)
	}
	input[0] = 'X'
	if got := string(store.profile.Data); got != "anonymous-profile" {
		t.Fatalf("store data changed through caller alias: %q", got)
	}
	if &store.profile.Data[0] == &input[0] {
		t.Fatal("store retained the caller's backing array")
	}
}

type timeoutNetError struct{ message string }

func (e timeoutNetError) Error() string   { return e.message }
func (e timeoutNetError) Timeout() bool   { return true }
func (e timeoutNetError) Temporary() bool { return true }

func TestClientClassifiesDNSAndDialTimeouts(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{
			name: "DNS resolver timeout",
			err:  &net.DNSError{Err: "i/o timeout", Name: "api.invalid", IsTimeout: true},
		},
		{
			name: "socket dial timeout",
			err:  &net.OpError{Op: "dial", Net: "tcp", Err: timeoutNetError{message: "i/o timeout"}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client, err := NewClient(Options{
				Transport: testTransport(func(*http.Request) (*http.Response, error) {
					return nil, test.err
				}),
			})
			if err != nil {
				t.Fatal(err)
			}
			request, _ := http.NewRequest(http.MethodGet, "https://api.invalid/", nil)
			_, err = client.Do(context.Background(), request)
			if got := ErrorCodeOf(err); got != CodeTimeout {
				t.Fatalf("error code = %q, want %q (err=%v)", got, CodeTimeout, err)
			}
		})
	}
}

func TestClientClassifiesResponseBodyTimeout(t *testing.T) {
	bodyStarted := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.(http.Flusher).Flush()
		close(bodyStarted)
		<-r.Context().Done()
	}))
	defer server.Close()

	client, err := NewClient(Options{
		Transport:      server.Client(),
		RequestTimeout: 120 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	request, _ := http.NewRequest(http.MethodGet, server.URL, nil)
	response, err := client.Do(context.Background(), request)
	if err != nil {
		t.Fatalf("Do before body deadline: %v", err)
	}
	defer response.Body.Close()
	select {
	case <-bodyStarted:
	case <-time.After(time.Second):
		t.Fatal("server did not flush response headers")
	}
	_, readErr := io.ReadAll(response.Body)
	if got := ErrorCodeOf(readErr); got != CodeTimeout {
		t.Fatalf("body read error code = %q, want %q (err=%v)", got, CodeTimeout, readErr)
	}
}

func TestDefaultTransportBlocksCrossOriginRedirect(t *testing.T) {
	destinationHit := make(chan struct{}, 1)
	destination := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		destinationHit <- struct{}{}
		w.WriteHeader(http.StatusOK)
	}))
	defer destination.Close()

	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Gorgon") != "signed-request-material" {
			t.Errorf("source did not receive signed header")
		}
		http.Redirect(w, r, destination.URL+"/capture", http.StatusFound)
	}))
	defer source.Close()

	client, err := NewClient(Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	request, _ := http.NewRequest(http.MethodGet, source.URL+"/start", nil)
	request.Header.Set("X-Gorgon", "signed-request-material")
	_, err = client.Do(context.Background(), request)
	if got := ErrorCodeOf(err); got != CodeRedirectRejected {
		t.Fatalf("redirect error code = %q, want %q (err=%v)", got, CodeRedirectRejected, err)
	}
	select {
	case <-destinationHit:
		t.Fatal("cross-origin redirect target received the request")
	default:
	}
}

func TestDefaultTransportAllowsSameOriginRedirect(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/start" {
			http.Redirect(w, r, "/final", http.StatusFound)
			return
		}
		if r.URL.Path != "/final" || r.Header.Get("X-Gorgon") != "same-origin-signature" {
			t.Errorf("unexpected redirected request: path=%q header=%q", r.URL.Path, r.Header.Get("X-Gorgon"))
		}
		_, _ = io.WriteString(w, "ok")
	}))
	defer server.Close()

	client, err := NewClient(Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	request, _ := http.NewRequest(http.MethodGet, server.URL+"/start", nil)
	request.Header.Set("X-Gorgon", "same-origin-signature")
	response, err := client.Do(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.StatusCode, http.StatusOK)
	}
}
