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

func TestM2DoSignedHandlesNilHeaderWithoutMutatingOriginalRequest(t *testing.T) {
	var targetHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		targetHits.Add(1)
		if r.Method != http.MethodGet {
			t.Errorf("method = %q, want GET", r.Method)
		}
		if got := r.Header.Get("X-M2-Signature"); got != "nil-header-ok" {
			t.Errorf("signature header = %q, want nil-header-ok", got)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client, err := NewClient(Options{
		RoundTripper: server.Client().Transport,
		Signer: signerFunc(func(SigningInput) (Signature, error) {
			return Signature{Headers: http.Header{"X-M2-Signature": []string{"nil-header-ok"}}}, nil
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	req, err := http.NewRequest(http.MethodGet, server.URL+"/nil-header", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header = nil
	resp, err := client.DoSigned(context.Background(), req, DeviceProfile{})
	if err != nil {
		t.Fatalf("DoSigned panicked or failed for nil Header: %v", err)
	}
	_ = resp.Body.Close()
	if req.Header != nil {
		t.Fatal("DoSigned mutated the caller's original nil Header")
	}
	if got := targetHits.Load(); got != 1 {
		t.Fatalf("target hits = %d, want 1", got)
	}
}

func TestM2DoSignedNormalizesEmptyMethodToGet(t *testing.T) {
	var signingMethod string
	targetMethods := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		targetMethods <- r.Method
		if got := r.Header.Get("X-M2-Signature"); got != "get-method-ok" {
			t.Errorf("signature header = %q, want get-method-ok", got)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client, err := NewClient(Options{
		RoundTripper: server.Client().Transport,
		Signer: signerFunc(func(input SigningInput) (Signature, error) {
			signingMethod = input.Method
			return Signature{Headers: http.Header{"X-M2-Signature": []string{"get-method-ok"}}}, nil
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	req, err := http.NewRequest(http.MethodGet, server.URL+"/empty-method", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Method = ""
	resp, err := client.DoSigned(context.Background(), req, DeviceProfile{})
	if err != nil {
		t.Fatalf("DoSigned with empty Method failed: %v", err)
	}
	_ = resp.Body.Close()
	if signingMethod != http.MethodGet {
		t.Fatalf("SigningInput.Method = %q, want GET", signingMethod)
	}
	wireMethod := <-targetMethods
	if wireMethod != http.MethodGet {
		t.Fatalf("wire HTTP method = %q, want GET", wireMethod)
	}
	if req.Method != "" {
		t.Fatalf("DoSigned mutated the caller's original Method to %q", req.Method)
	}
}

func TestM2DoSignedRejectsHostOverrideBeforeSigningOrSending(t *testing.T) {
	var signerCalls atomic.Int32
	var transportCalls atomic.Int32
	client, err := NewClient(Options{
		Signer: signerFunc(func(SigningInput) (Signature, error) {
			signerCalls.Add(1)
			return Signature{Headers: http.Header{"X-M2-Signature": []string{"should-not-sign"}}}, nil
		}),
		Transport: testTransport(func(*http.Request) (*http.Response, error) {
			transportCalls.Add(1)
			return &http.Response{StatusCode: http.StatusNoContent, Body: http.NoBody}, nil
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	req := mustRequest(t, "https://fixture.invalid/catalog")
	req.Host = "alternate.fixture.invalid"
	if _, err := client.DoSigned(context.Background(), req, DeviceProfile{}); ErrorCodeOf(err) != CodeSignatureInvalid {
		t.Fatalf("Host override error code = %q, want %q (err=%v)", ErrorCodeOf(err), CodeSignatureInvalid, err)
	}
	if got := signerCalls.Load(); got != 0 {
		t.Fatalf("signer calls = %d, want 0", got)
	}
	if got := transportCalls.Load(); got != 0 {
		t.Fatalf("transport calls = %d, want 0", got)
	}
}

func TestM2RegisteredIdentityIDsMustBeCanonical(t *testing.T) {
	now := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)
	base, err := NewAnonymousDeviceProfile(testDevice(), bytes.NewReader(make([]byte, 72)), func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	base.DeviceID = "device-1"
	base.InstallID = "install-1"
	base.RegisteredAt = now

	tests := []struct {
		name      string
		deviceID  string
		installID string
		wantValid bool
	}{
		{name: "valid", deviceID: "device-1", installID: "install-1", wantValid: true},
		{name: "both empty pending identity", deviceID: "", installID: "", wantValid: true},
		{name: "device id whitespace only", deviceID: " 	 ", installID: "install-1"},
		{name: "install id whitespace only", deviceID: "device-1", installID: " "},
		{name: "device id leading space", deviceID: " device-1", installID: "install-1"},
		{name: "device id trailing space", deviceID: "device-1 ", installID: "install-1"},
		{name: "install id leading space", deviceID: "device-1", installID: " install-1"},
		{name: "install id trailing space", deviceID: "device-1", installID: "install-1 "},
		{name: "device id zero", deviceID: "0", installID: "install-1"},
		{name: "install id zero", deviceID: "device-1", installID: "0"},
		{name: "device id missing pair", deviceID: "", installID: "install-1"},
		{name: "install id missing pair", deviceID: "device-1", installID: ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			profile := base
			profile.DeviceID = tc.deviceID
			profile.InstallID = tc.installID

			stored, encodeErr := encodeDeviceProfile(profile, defaultMaxProfileBytes)
			if tc.wantValid {
				if encodeErr != nil {
					t.Fatalf("valid profile encode failed: %v", encodeErr)
				}
			} else if ErrorCodeOf(encodeErr) != CodeProfileInvalid {
				t.Fatalf("encode error code = %q, want %q (err=%v)", ErrorCodeOf(encodeErr), CodeProfileInvalid, encodeErr)
			}

			raw, err := json.Marshal(profile)
			if err != nil {
				t.Fatal(err)
			}
			_, decodeErr := decodeDeviceProfile(Profile{SchemaVersion: deviceProfileSchemaVersion, Data: raw}, defaultMaxProfileBytes)
			if tc.wantValid {
				if decodeErr != nil {
					t.Fatalf("valid profile decode failed: %v", decodeErr)
				}
			} else if ErrorCodeOf(decodeErr) != CodeProfileInvalid {
				t.Fatalf("decode error code = %q, want %q (err=%v)", ErrorCodeOf(decodeErr), CodeProfileInvalid, decodeErr)
			}
		})
	}
}

func TestM2CorruptRegisteredProfileDoesNotSkipRegistration(t *testing.T) {
	now := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)
	profile, err := NewAnonymousDeviceProfile(testDevice(), bytes.NewReader(make([]byte, 72)), func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	profile.DeviceID = " "
	profile.InstallID = " "
	profile.RegisteredAt = now
	data, err := json.Marshal(profile)
	if err != nil {
		t.Fatal(err)
	}
	store := &memoryProfileStore{
		p:  Profile{SchemaVersion: deviceProfileSchemaVersion, Data: data},
		ok: true,
	}
	protocol := &fixtureDeviceProtocol{origin: "https://fixture.invalid"}
	client, err := NewClient(Options{
		Device: testDevice(), DeviceProtocol: protocol, ProfileStore: store,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	if _, err := client.RegisterDevice(context.Background()); ErrorCodeOf(err) != CodeProfileInvalid {
		t.Fatalf("corrupt registered profile error code = %q, want %q (err=%v)", ErrorCodeOf(err), CodeProfileInvalid, err)
	}
	if got := protocol.registrations.Load(); got != 0 {
		t.Fatalf("registration adapter calls = %d, want 0 for corrupt profile", got)
	}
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

type closeCountingRequestBody struct {
	*strings.Reader
	closeCalls atomic.Int32
}

func (b *closeCountingRequestBody) Close() error {
	b.closeCalls.Add(1)
	return nil
}

func requestWithTrackedBody(t *testing.T, payload string) (*http.Request, *closeCountingRequestBody) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, "https://fixture.invalid/signed", strings.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	tracked := &closeCountingRequestBody{Reader: strings.NewReader(payload)}
	req.Body = tracked
	req.ContentLength = int64(len(payload))
	return req, tracked
}

func TestM2DoSignedClosesOriginalRequestBodyExactlyOnce(t *testing.T) {
	tests := []struct {
		name        string
		maxBody     int64
		signer      Signer
		wantErrCode ErrorCode
	}{
		{
			name:    "success",
			maxBody: 8,
			signer:  &fixtureSigner{},
		},
		{
			name:    "signer failure",
			maxBody: 8,
			signer: signerFunc(func(SigningInput) (Signature, error) {
				return Signature{}, errors.New("fixture signer failed")
			}),
			wantErrCode: CodeSignerUnavailable,
		},
		{
			name:        "body exceeds configured limit",
			maxBody:     3,
			signer:      &fixtureSigner{},
			wantErrCode: CodeInvalidArgument,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client, err := NewClient(Options{
				Transport: testTransport(func(*http.Request) (*http.Response, error) {
					return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("ok"))}, nil
				}),
				Signer: test.signer, MaxRequestBodyBytes: test.maxBody,
			})
			if err != nil {
				t.Fatal(err)
			}
			req, originalBody := requestWithTrackedBody(t, "payload")
			resp, callErr := client.DoSigned(context.Background(), req, DeviceProfile{})
			if test.wantErrCode != "" {
				if got := ErrorCodeOf(callErr); got != test.wantErrCode {
					t.Fatalf("error code = %q, want %q (err=%v)", got, test.wantErrCode, callErr)
				}
				if resp != nil {
					_ = resp.Body.Close()
					t.Fatal("unexpected response on failure")
				}
			} else {
				if callErr != nil {
					t.Fatal(callErr)
				}
				_, _ = io.Copy(io.Discard, resp.Body)
				_ = resp.Body.Close()
			}
			if got := originalBody.closeCalls.Load(); got != 1 {
				t.Fatalf("original request Body Close calls = %d, want exactly 1", got)
			}
		})
	}
}

type m2TestRoundTripperFunc func(*http.Request) (*http.Response, error)

func (f m2TestRoundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

type bodyTrackingDeviceProtocol struct {
	body                 *closeCountingRequestBody
	registrationBuildErr error
	activationBuildErr   error
	invalidRegistration  bool
	invalidActivation    bool
	cancelAfterBuild     context.CancelFunc
}

func (p *bodyTrackingDeviceProtocol) BuildRegistrationRequest(_ DeviceProfile, _ time.Time) (*http.Request, error) {
	req, err := http.NewRequest(http.MethodPost, "https://fixture.invalid/register", nil)
	if err != nil {
		return nil, err
	}
	req.Body = p.body
	if p.body != nil {
		req.ContentLength = p.body.Size()
	}
	if p.invalidRegistration {
		req.Method = http.MethodGet
	}
	if p.cancelAfterBuild != nil {
		p.cancelAfterBuild()
	}
	return req, p.registrationBuildErr
}

func (p *bodyTrackingDeviceProtocol) ParseRegistrationResponse(statusCode int, _ []byte) (RegistrationResult, error) {
	if statusCode != http.StatusOK {
		return RegistrationResult{}, errors.New("unexpected registration status")
	}
	return RegistrationResult{DeviceID: "device-close-test", InstallID: "install-close-test"}, nil
}

func (p *bodyTrackingDeviceProtocol) BuildActivationRequest(_ DeviceProfile, _ time.Time) (*http.Request, error) {
	req, err := http.NewRequest(http.MethodGet, "https://fixture.invalid/activate", nil)
	if err != nil {
		return nil, err
	}
	req.Body = p.body
	if p.body != nil {
		req.ContentLength = p.body.Size()
	}
	if p.invalidActivation {
		req.Method = http.MethodPost
	}
	if p.cancelAfterBuild != nil {
		p.cancelAfterBuild()
	}
	return req, p.activationBuildErr
}

func TestM2DeviceProtocolRequestBodyClosedExactlyOnce(t *testing.T) {
	type testCase struct {
		name          string
		transportKind string
		transportFail bool
		wantDispatch  bool
		wantError     bool
	}
	cases := []testCase{
		{name: "builder returns request and error", wantError: true},
		{name: "request validation fails", wantError: true},
		{name: "context cancelled after build", wantError: true},
		{name: "request slot rejected", wantError: true},
		{name: "request budget exhausted", wantError: true},
		{name: "RoundTripper success", transportKind: "round-tripper", wantDispatch: true},
		{name: "RoundTripper failure", transportKind: "round-tripper", transportFail: true, wantDispatch: true, wantError: true},
		{name: "legacy Transport success", transportKind: "legacy", wantDispatch: true},
		{name: "legacy Transport failure", transportKind: "legacy", transportFail: true, wantDispatch: true, wantError: true},
	}

	for _, operation := range []string{"registration", "activation"} {
		for _, tc := range cases {
			t.Run(operation+"/"+tc.name, func(t *testing.T) {
				now := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)
				profile, err := NewAnonymousDeviceProfile(testDevice(), bytes.NewReader(make([]byte, 72)), func() time.Time { return now })
				if err != nil {
					t.Fatal(err)
				}
				if operation == "activation" {
					profile.DeviceID = "device-already-registered"
					profile.InstallID = "install-already-registered"
					profile.RegisteredAt = now
				}
				stored, err := encodeDeviceProfile(profile, defaultMaxProfileBytes)
				if err != nil {
					t.Fatal(err)
				}
				store := &memoryProfileStore{p: stored, ok: true}
				body := &closeCountingRequestBody{Reader: strings.NewReader("adapter request body")}
				protocol := &bodyTrackingDeviceProtocol{body: body}

				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				switch tc.name {
				case "builder returns request and error":
					if operation == "registration" {
						protocol.registrationBuildErr = errors.New("fixture registration builder error")
					} else {
						protocol.activationBuildErr = errors.New("fixture activation builder error")
					}
				case "request validation fails":
					if operation == "registration" {
						protocol.invalidRegistration = true
					} else {
						protocol.invalidActivation = true
					}
				case "context cancelled after build":
					protocol.cancelAfterBuild = cancel
				}
				if tc.name == "request budget exhausted" {
					ctx = context.WithValue(ctx, requestBudgetKey{}, &requestBudget{limit: 0})
				}

				var dispatches atomic.Int32
				dispatch := func(req *http.Request) (*http.Response, error) {
					dispatches.Add(1)
					if req.Body != nil {
						_ = req.Body.Close()
					}
					if tc.transportFail {
						return nil, errors.New("fixture transport failure")
					}
					if operation == "registration" {
						return &http.Response{
							StatusCode: http.StatusOK, Header: make(http.Header),
							Body:    io.NopCloser(strings.NewReader("{\"device_id_str\":\"device-close-test\",\"install_id_str\":\"install-close-test\"}")),
							Request: req,
						}, nil
					}
					return &http.Response{
						StatusCode: http.StatusNoContent, Header: make(http.Header),
						Body: http.NoBody, Request: req,
					}, nil
				}

				options := Options{
					Device: testDevice(), DeviceProtocol: protocol, ProfileStore: store,
					MaxConcurrentRequests: 1, RequestBudget: 4,
				}
				if tc.transportKind == "round-tripper" {
					options.RoundTripper = m2TestRoundTripperFunc(dispatch)
				} else {
					options.Transport = testTransport(dispatch)
				}
				client, err := NewClient(options)
				if err != nil {
					t.Fatal(err)
				}
				defer client.Close()

				if tc.name == "request slot rejected" {
					client.requestSlots <- struct{}{}
				}
				var callErr error
				if operation == "registration" {
					_, callErr = client.registerDevice(ctx)
				} else {
					_, callErr = client.ensureActiveDevice(ctx)
				}
				if tc.name == "request slot rejected" {
					<-client.requestSlots
				}

				if (callErr != nil) != tc.wantError {
					t.Fatalf("operation error = %v, wantError=%v", callErr, tc.wantError)
				}
				if got := dispatches.Load(); (got != 0) != tc.wantDispatch {
					t.Fatalf("dispatch count = %d, wantDispatch=%v", got, tc.wantDispatch)
				}
				if got := body.closeCalls.Load(); got != 1 {
					t.Fatalf("adapter Body Close calls = %d, want exactly 1", got)
				}
			})
		}
	}
}

func TestM2ResponseBodyExtremeLimitsDoNotPanic(t *testing.T) {
	const maxInt64 = int64(1<<63 - 1)
	for _, limit := range []int64{maxInt64, maxInt64 - 1} {
		t.Run(strconv.FormatInt(limit, 10), func(t *testing.T) {
			client, err := NewClient(Options{
				Transport: testTransport(func(*http.Request) (*http.Response, error) {
					return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("safe"))}, nil
				}),
				MaxResponseBodyBytes: limit,
			})
			if err != nil {
				t.Fatal(err)
			}
			req, _ := http.NewRequest(http.MethodGet, "https://fixture.invalid/large-limit", nil)
			resp, err := client.Do(context.Background(), req)
			if err != nil {
				t.Fatal(err)
			}
			body, err := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			if err != nil {
				t.Fatalf("read with limit %d failed: %v", limit, err)
			}
			if string(body) != "safe" {
				t.Fatalf("body = %q, want %q", body, "safe")
			}
		})
	}
}

func TestM2RequestBodyLimitCanBeRaisedAboveDefault(t *testing.T) {
	payload := strings.Repeat("x", int(defaultMaxRequestBodyBytes)+1)
	client, err := NewClient(Options{
		MaxRequestBodyBytes: 2 << 20,
		Signer: signerFunc(func(input SigningInput) (Signature, error) {
			if len(input.Body) != len(payload) {
				return Signature{}, errors.New("signer received an unexpected body size")
			}
			return Signature{Headers: http.Header{"X-M2-Test-Signature": []string{"ok"}}}, nil
		}),
		Transport: testTransport(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("ok"))}, nil
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPost, "https://fixture.invalid/signed-large", strings.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.DoSigned(context.Background(), req, DeviceProfile{})
	if err != nil {
		t.Fatalf("configured 2 MiB request body limit rejected a body over the 1 MiB default: %v", err)
	}
	_ = resp.Body.Close()
}

func TestM2CustomMethodsNeverFollowRedirects(t *testing.T) {
	var targetHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/target/") {
			targetHits.Add(1)
			w.WriteHeader(http.StatusOK)
			return
		}
		statusPart := strings.TrimPrefix(r.URL.Path, "/start/")
		status, err := strconv.Atoi(statusPart)
		if err != nil {
			http.Error(w, "invalid fixture path", http.StatusBadRequest)
			return
		}
		http.Redirect(w, r, "/target/"+statusPart, status)
	}))
	defer server.Close()
	client, err := NewClient(Options{RoundTripper: server.Client().Transport})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	methods := []string{
		http.MethodOptions, http.MethodTrace, "PROPFIND", "LOCK", "PURGE", "CUSTOM-WRITE",
		http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete,
	}
	statuses := []int{301, 302, 303, 307, 308}
	for _, method := range methods {
		for _, status := range statuses {
			t.Run(method+"/"+strconv.Itoa(status), func(t *testing.T) {
				req, err := http.NewRequest(method, server.URL+"/start/"+strconv.Itoa(status), strings.NewReader("payload"))
				if err != nil {
					t.Fatal(err)
				}
				resp, callErr := client.Do(context.Background(), req)
				if resp != nil {
					_ = resp.Body.Close()
				}
				if got := ErrorCodeOf(callErr); got != CodeRedirectRejected {
					t.Fatalf("error code = %q, want %q (err=%v)", got, CodeRedirectRejected, callErr)
				}
				if got := targetHits.Load(); got != 0 {
					t.Fatalf("redirect target hit count = %d; method %s followed status %d", got, method, status)
				}
			})
		}
	}
}

func TestM2SafeGetAndHeadCanFollowSameOriginRedirect(t *testing.T) {
	methods := []string{http.MethodGet, http.MethodHead}
	statuses := []int{301, 302, 303, 307, 308}
	for _, method := range methods {
		for _, status := range statuses {
			t.Run(method+"/"+strconv.Itoa(status), func(t *testing.T) {
				var targetHits atomic.Int32
				var targetMethod atomic.Value
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Path == "/start" {
						http.Redirect(w, r, "/target", status)
						return
					}
					if r.URL.Path == "/target" {
						targetHits.Add(1)
						targetMethod.Store(r.Method)
						w.WriteHeader(http.StatusOK)
						return
					}
					http.NotFound(w, r)
				}))
				defer server.Close()
				client, err := NewClient(Options{RoundTripper: server.Client().Transport})
				if err != nil {
					t.Fatal(err)
				}
				defer client.Close()

				req, err := http.NewRequest(method, server.URL+"/start", nil)
				if err != nil {
					t.Fatal(err)
				}
				resp, err := client.Do(context.Background(), req)
				if err != nil {
					t.Fatalf("%s redirect status %d failed: %v", method, status, err)
				}
				_ = resp.Body.Close()
				if resp.StatusCode != http.StatusOK {
					t.Fatalf("final status = %d, want %d", resp.StatusCode, http.StatusOK)
				}
				if got := targetHits.Load(); got != 1 {
					t.Fatalf("redirect target hit count = %d, want 1", got)
				}
				if got := targetMethod.Load(); got != method {
					t.Fatalf("redirect changed method to %v, want %s", got, method)
				}
			})
		}
	}
}

func TestM2DeviceDescriptorIsValidatedDuringClientConstruction(t *testing.T) {
	if _, err := NewClient(Options{DeviceProtocol: &fixtureDeviceProtocol{origin: "https://fixture.invalid"}}); ErrorCodeOf(err) != CodeInvalidArgument {
		t.Fatalf("zero Device with DeviceProtocol error code=%q err=%v", ErrorCodeOf(err), err)
	}
	if _, err := NewClient(Options{CatalogProtocol: fixtureCatalogProtocol{origin: "https://fixture.invalid"}}); ErrorCodeOf(err) != CodeInvalidArgument {
		t.Fatalf("zero Device with CatalogProtocol error code=%q err=%v", ErrorCodeOf(err), err)
	}
	client, err := NewClient(Options{Device: testDevice(), DeviceProtocol: &fixtureDeviceProtocol{origin: "https://fixture.invalid"}})
	if err != nil {
		t.Fatalf("valid DeviceDescriptor rejected: %v", err)
	}
	_ = client.Close()
}

func TestM2RequestBodyLimitConfigurationIsBounded(t *testing.T) {
	if _, err := NewClient(Options{MaxRequestBodyBytes: -1}); ErrorCodeOf(err) != CodeInvalidArgument {
		t.Fatalf("negative request body limit error code=%q err=%v", ErrorCodeOf(err), err)
	}
	if _, err := NewClient(Options{MaxRequestBodyBytes: maxConfigurableRequestBodyBytes + 1}); ErrorCodeOf(err) != CodeInvalidArgument {
		t.Fatalf("over-cap request body limit error code=%q err=%v", ErrorCodeOf(err), err)
	}
	client, err := NewClient(Options{MaxRequestBodyBytes: 2 << 20})
	if err != nil {
		t.Fatalf("valid request body limit override rejected: %v", err)
	}
	_ = client.Close()
}
