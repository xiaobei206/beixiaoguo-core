package core

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func testDevice() DeviceDescriptor {
	return DeviceDescriptor{Brand: "Test", Model: "Device-1", OSVersion: "14", OSAPI: 34, Build: "build-1", Resolution: "2400*1080", DPI: 420, Channel: "test-channel"}
}

type fixtureDeviceProtocol struct {
	origin        string
	registrations atomic.Int32
	activations   atomic.Int32
}

func (p *fixtureDeviceProtocol) BuildRegistrationRequest(profile DeviceProfile, _ time.Time) (*http.Request, error) {
	p.registrations.Add(1)
	req, err := http.NewRequest(http.MethodPost, p.origin+"/register", strings.NewReader("fixture-registration"))
	if err == nil {
		req.Header.Set("Content-Type", "application/octet-stream")
		req.Header.Set("X-Profile-Request", profile.RequestID)
	}
	return req, err
}

func (p *fixtureDeviceProtocol) ParseRegistrationResponse(status int, body []byte) (RegistrationResult, error) {
	if status != http.StatusOK {
		return RegistrationResult{}, errors.New("unexpected status")
	}
	var wire map[string]string
	if err := json.Unmarshal(body, &wire); err != nil {
		return RegistrationResult{}, err
	}
	return RegistrationResult{DeviceID: wire["device_id_str"], InstallID: wire["install_id_str"]}, nil
}

func (p *fixtureDeviceProtocol) BuildActivationRequest(profile DeviceProfile, _ time.Time) (*http.Request, error) {
	p.activations.Add(1)
	return http.NewRequest(http.MethodGet, p.origin+"/activate?device_id="+url.QueryEscape(profile.DeviceID), nil)
}

type fixtureCatalogProtocol struct{ origin string }

func (p fixtureCatalogProtocol) BuildSearchRequest(_ DeviceProfile, options CatalogSearchOptions, _ time.Time) (*http.Request, error) {
	u, _ := url.Parse(p.origin + "/catalog/search")
	q := u.Query()
	q.Set("query", options.Query)
	q.Set("cursor", options.Cursor)
	q.Set("count", strconv.Itoa(options.PageSize))
	u.RawQuery = q.Encode()
	return http.NewRequest(http.MethodGet, u.String(), nil)
}

func (p fixtureCatalogProtocol) ParseSearchResponse(status int, body []byte) (CatalogPage, error) {
	if status != http.StatusOK {
		return CatalogPage{}, errors.New("unexpected status")
	}
	var page CatalogPage
	err := json.Unmarshal(body, &page)
	return page, err
}

type fixtureSigner struct{ calls atomic.Int32 }

func (s *fixtureSigner) Sign(_ context.Context, input SigningInput) (Signature, error) {
	s.calls.Add(1)
	digest := sha256.Sum256(input.Body)
	u, err := url.Parse(input.URL)
	if err != nil {
		return Signature{}, err
	}
	q := u.Query()
	q.Set("fixture_sig", hex.EncodeToString(digest[:4]))
	u.RawQuery = q.Encode()
	return Signature{URL: u.String(), Headers: http.Header{"X-Fixture-Signature": []string{"verified"}}}, nil
}

func TestM2DeviceProfileGenerateAndValidate(t *testing.T) {
	profile, err := NewAnonymousDeviceProfile(testDevice(), bytes.NewReader(make([]byte, 72)), func() time.Time {
		return time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)
	})
	if err != nil {
		t.Fatal(err)
	}
	if profile.SchemaVersion != 1 || profile.DeviceID != "" || profile.InstallID != "" {
		t.Fatalf("unexpected profile: %+v", profile)
	}
	if len(profile.CDID) != 36 || len(profile.ClientUDID) != 36 || len(profile.OAID) != 36 || len(profile.RequestID) != 36 || len(profile.OpenUDID) != 16 {
		t.Fatalf("unexpected generated identifiers: %+v", profile)
	}
	stored, err := encodeDeviceProfile(profile, 64<<10)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := decodeDeviceProfile(stored, 64<<10)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.RequestID != profile.RequestID || loaded.Device != profile.Device {
		t.Fatalf("roundtrip mismatch: %+v", loaded)
	}
	stored.Data[0] = '!'
	if _, err := decodeDeviceProfile(stored, 64<<10); ErrorCodeOf(err) != CodeProfileInvalid {
		t.Fatalf("invalid profile code = %q, err=%v", ErrorCodeOf(err), err)
	}
}

func TestM2ProfileStoreLoadMustReturnOwnedSnapshot(t *testing.T) {
	data := []byte("stored-profile")
	store := &aliasingLoadStore{data: data}
	client, err := NewClient(Options{ProfileStore: store})
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := client.LoadProfile(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	loaded.Data[0] = 'X'
	if string(store.data) != "stored-profile" {
		t.Fatalf("Load exposed store backing array: %q", store.data)
	}
}

type aliasingLoadStore struct{ data []byte }

func (s *aliasingLoadStore) Load(context.Context) (Profile, error) {
	return Profile{SchemaVersion: 1, Data: s.data}, nil
}
func (s *aliasingLoadStore) Save(_ context.Context, p Profile) error { s.data = p.Data; return nil }
func (s *aliasingLoadStore) Delete(context.Context) error            { s.data = nil; return nil }

func TestM2DeviceRegistrationActivationAndCatalogSearch(t *testing.T) {
	registrationFixture, err := os.ReadFile("testdata/m2/registration_response.json")
	if err != nil {
		t.Fatal(err)
	}
	catalogFixture, err := os.ReadFile("testdata/m2/catalog_search.json")
	if err != nil {
		t.Fatal(err)
	}
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/register":
			if r.Method != http.MethodPost || r.Header.Get("X-Profile-Request") == "" {
				t.Errorf("bad register request: %+v", r)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(registrationFixture)
		case "/activate":
			if r.Method != http.MethodGet || r.URL.Query().Get("device_id") != "device-fixture-01" {
				t.Errorf("bad activation request: %s", r.URL)
			}
			w.WriteHeader(http.StatusNoContent)
		case "/catalog/search":
			if r.Header.Get("X-Fixture-Signature") != "verified" || r.URL.Query().Get("fixture_sig") == "" {
				t.Errorf("search was not signed: %s headers=%v", r.URL, r.Header)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(catalogFixture)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	deviceProtocol := &fixtureDeviceProtocol{origin: server.URL}
	signer := &fixtureSigner{}
	store := &memoryProfileStore{}
	client, err := NewClient(Options{
		RoundTripper: server.Client().Transport, ProfileStore: store, Device: testDevice(),
		DeviceProtocol: deviceProtocol, CatalogProtocol: fixtureCatalogProtocol{origin: server.URL}, Signer: signer,
		RequestBudget: 3, MaxConcurrentRequests: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	page, err := client.SearchCatalog(context.Background(), CatalogSearchOptions{Query: "sample", PageSize: 20})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || page.Items[0].ID != "series-1001" || page.Cursor != "next-20" || !page.HasMore {
		t.Fatalf("unexpected catalog page: %+v", page)
	}
	if got := strings.Join(requests, ","); got != "POST /register,GET /activate,GET /catalog/search" {
		t.Fatalf("request sequence=%s", got)
	}
	if deviceProtocol.registrations.Load() != 1 || deviceProtocol.activations.Load() != 1 || signer.calls.Load() != 1 {
		t.Fatalf("unexpected calls register=%d activate=%d sign=%d", deviceProtocol.registrations.Load(), deviceProtocol.activations.Load(), signer.calls.Load())
	}
	if _, err := client.SearchCatalog(context.Background(), CatalogSearchOptions{Query: "again"}); err != nil {
		t.Fatal(err)
	}
	if deviceProtocol.registrations.Load() != 1 || deviceProtocol.activations.Load() != 1 {
		t.Fatal("device lifecycle was not idempotent")
	}
}

func TestM2SignedRedirectsAreRejectedForAllCommonStatuses(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		for _, status := range []int{301, 302, 303, 307, 308} {
			t.Run(method+"/"+http.StatusText(status), func(t *testing.T) {
				var destination atomic.Int32
				target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					destination.Add(1)
					w.WriteHeader(http.StatusOK)
				}))
				defer target.Close()
				source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					http.Redirect(w, r, target.URL+"/target", status)
				}))
				defer source.Close()
				client, err := NewClient(Options{RoundTripper: source.Client().Transport, Signer: &fixtureSigner{}})
				if err != nil {
					t.Fatal(err)
				}
				req, _ := http.NewRequest(method, source.URL+"/signed", strings.NewReader("payload"))
				if method == http.MethodGet {
					req.Body = nil
					req.GetBody = nil
					req.ContentLength = 0
				}
				_, err = client.DoSigned(context.Background(), req, DeviceProfile{})
				if ErrorCodeOf(err) != CodeRedirectRejected {
					t.Fatalf("method=%s status=%d error=%v code=%q", method, status, err, ErrorCodeOf(err))
				}
				if destination.Load() != 0 {
					t.Fatal("redirect target received signed request")
				}
			})
		}
	}
}

func TestM2ResponseBodyLimit(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "123456789")
	}))
	defer server.Close()
	client, err := NewClient(Options{RoundTripper: server.Client().Transport, MaxResponseBodyBytes: 8})
	if err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequest(http.MethodGet, server.URL, nil)
	resp, err := client.Do(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	_, err = io.ReadAll(resp.Body)
	if ErrorCodeOf(err) != CodeResponseTooLarge {
		t.Fatalf("oversize code=%q err=%v", ErrorCodeOf(err), err)
	}
	_ = resp.Body.Close()
}

func TestM2RequestBudgetIsSharedByOperation(t *testing.T) {
	client, err := NewClient(Options{Transport: testTransport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("ok"))}, nil
	}), RequestBudget: 2})
	if err != nil {
		t.Fatal(err)
	}
	err = client.withOperationBudget(context.Background(), func(ctx context.Context) error {
		for i := 0; i < 3; i++ {
			req, _ := http.NewRequest(http.MethodGet, "https://fixture.invalid/", nil)
			resp, callErr := client.doWithPolicy(ctx, req, requestPolicy{})
			if callErr != nil {
				return callErr
			}
			_ = resp.Body.Close()
		}
		return nil
	})
	if ErrorCodeOf(err) != CodeRequestBudgetExceeded {
		t.Fatalf("budget code=%q err=%v", ErrorCodeOf(err), err)
	}
}

func TestM2ConcurrentRequestsFailFastUntilBodyClosed(t *testing.T) {
	started := make(chan struct{}, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		w.(http.Flusher).Flush()
		started <- struct{}{}
		<-r.Context().Done()
	}))
	defer server.Close()
	client, err := NewClient(Options{RoundTripper: server.Client().Transport, MaxConcurrentRequests: 1})
	if err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequest(http.MethodGet, server.URL, nil)
	resp, err := client.Do(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	<-started
	_, err = client.Do(context.Background(), req)
	if ErrorCodeOf(err) != CodeConcurrencyLimit {
		t.Fatalf("concurrency code=%q err=%v", ErrorCodeOf(err), err)
	}
	_ = resp.Body.Close()
}

func TestM2SignerCannotChangePathOrInjectCredentials(t *testing.T) {
	badPathSigner := signerFunc(func(input SigningInput) (Signature, error) {
		return Signature{URL: "https://fixture.invalid/other"}, nil
	})
	client, err := NewClient(Options{Signer: badPathSigner})
	if err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequest(http.MethodGet, "https://fixture.invalid/catalog", nil)
	if _, err := client.DoSigned(context.Background(), req, DeviceProfile{}); ErrorCodeOf(err) != CodeSignatureInvalid {
		t.Fatalf("path mutation err=%v", err)
	}
	credentialSigner := signerFunc(func(input SigningInput) (Signature, error) {
		return Signature{Headers: http.Header{"Cookie": []string{"secret"}}}, nil
	})
	client, err = NewClient(Options{Signer: credentialSigner})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.DoSigned(context.Background(), req, DeviceProfile{}); ErrorCodeOf(err) != CodeSignatureInvalid {
		t.Fatalf("credential header err=%v", err)
	}
}

type signerFunc func(SigningInput) (Signature, error)

func (f signerFunc) Sign(_ context.Context, input SigningInput) (Signature, error) {
	return f(input)
}

func TestM2NoDeviceOrSignerFallback(t *testing.T) {
	client, err := NewClient(Options{ProfileStore: &memoryProfileStore{}, Device: testDevice()})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.RegisterDevice(context.Background()); ErrorCodeOf(err) != CodeProtocolUnavailable {
		t.Fatalf("device protocol missing code=%q err=%v", ErrorCodeOf(err), err)
	}
	if _, err := client.DoSigned(context.Background(), mustRequest(t, "https://fixture.invalid"), DeviceProfile{}); ErrorCodeOf(err) != CodeSignerUnavailable {
		t.Fatalf("signer missing code=%q err=%v", ErrorCodeOf(err), err)
	}
}

func mustRequest(t *testing.T, raw string) *http.Request {
	t.Helper()
	r, err := http.NewRequest(http.MethodGet, raw, nil)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
