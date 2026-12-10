package core

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Options configures a Client. Resource-limit zero values select defaults.
// Device must be valid whenever a protocol that performs registered operations is configured.
type Options struct {
	// Transport is the legacy high-level HTTP boundary. A custom implementation
	// that is not *http.Client owns and MUST enforce its own redirect policy:
	// reject signed-request redirects, cross-origin redirects, and every redirect
	// except same-origin GET/HEAD. It must consume/close request bodies within
	// Do and not retain them afterward. Prefer RoundTripper for central enforcement.
	Transport Transport
	// RoundTripper is the preferred injection point. Redirects are handled by
	// Client, not by the RoundTripper.
	RoundTripper RoundTripper
	// ProfileStore persists the active anonymous device profile.
	ProfileStore ProfileStore
	// RequestTimeout covers the request and response-body lifetime.
	RequestTimeout time.Duration
	// MaxResponseBodyBytes limits bytes exposed by each response body.
	// Zero selects 8 MiB. Values <= 0 other than zero are rejected.
	MaxResponseBodyBytes int64
	// MaxProfileBytes bounds the serialized device profile. Zero selects 64 KiB.
	MaxProfileBytes int64
	// MaxRequestBodyBytes bounds the body snapshot passed to Signer. Zero selects
	// 1 MiB. Positive overrides are limited to 8 MiB to keep signing memory bounded.
	MaxRequestBodyBytes int64
	// MaxConcurrentRequests is a fail-fast cap on in-flight exchanges, including
	// response-body reads. Zero selects 4. It is independent of HTTP/2 streams.
	MaxConcurrentRequests int
	// RequestBudget is the maximum exchanges per standard high-level operation,
	// including followed redirects. Zero selects 8; PersonWorks, SeriesBatch and
	// playback have dedicated operation budgets.
	RequestBudget int
	// SeriesBatchRequestBudget bounds device preflight, all batch chunks and fallbacks.
	// Zero selects 10 exchanges for up to 20 unique IDs; values above 64 are rejected.
	SeriesBatchRequestBudget int
	// Device describes the anonymous device profile created on first use.
	Device DeviceDescriptor
	// DeviceProtocol builds/parses registration and activation wire messages.
	DeviceProtocol DeviceProtocol
	// CatalogProtocol builds and parses the catalog search vertical slice.
	CatalogProtocol CatalogProtocol
	// CatalogExtrasProtocol builds and parses auxiliary catalog search surfaces.
	CatalogExtrasProtocol CatalogExtrasProtocol
	// CatalogDiscoveryProtocol builds and parses channel-based bookmall discovery feeds.
	CatalogDiscoveryProtocol CatalogDiscoveryProtocol
	// CatalogRankingProtocol builds and parses the classic book ranking surfaces.
	CatalogRankingProtocol CatalogRankingProtocol
	// PersonProtocol builds and parses public person profiles and their short-drama works.
	PersonProtocol PersonProtocol
	// ShortFilterProtocol builds and parses short-drama selector and content pages.
	ShortFilterProtocol ShortFilterProtocol
	// SeriesProtocol builds and parses series detail and episode metadata.
	SeriesProtocol SeriesProtocol
	// PersonWorksRequestBudget bounds first-page tab discovery, works listing and
	// device preflight. Zero selects 10 exchanges, including one device-recovery replay.
	PersonWorksRequestBudget int
	// PlaybackProtocol builds and parses playback requests without doing I/O.
	PlaybackProtocol PlaybackProtocol
	// PlaybackRequestBudget bounds device preflight, routes, fallback variants,
	// one MiniReel identity rotation, one replacement registration, and the
	// shared-profile recovery pass. Zero selects 43 exchanges; non-playback
	// operations use an 8-exchange default budget.
	PlaybackRequestBudget int
	// Signer signs a request without changing its method, origin, path or body.
	Signer Signer
	// Clock is injectable for deterministic protocol tests; nil selects time.Now.
	Clock func() time.Time
}

// Client is the platform-neutral Core facade. Its stateful components are safe
// for concurrent use; injected stores and legacy transports must also be safe.
type Client struct {
	transport                 Transport
	httpClient                *http.Client
	profileStore              ProfileStore
	requestTimeout            time.Duration
	maxResponseBodyBytes      int64
	maxProfileBytes           int64
	maxRequestBodyBytes       int64
	requestBudgetLimit        int
	requestSlots              chan struct{}
	deviceLock                chan struct{}
	device                    DeviceDescriptor
	deviceProtocol            DeviceProtocol
	catalogProtocol           CatalogProtocol
	catalogExtrasProtocol     CatalogExtrasProtocol
	catalogDiscoveryProtocol  CatalogDiscoveryProtocol
	catalogRankingProtocol    CatalogRankingProtocol
	personProtocol            PersonProtocol
	shortFilterProtocol       ShortFilterProtocol
	seriesProtocol            SeriesProtocol
	playbackProtocol          PlaybackProtocol
	playbackRequestBudget     int
	personWorksRequestBudget  int
	seriesBatchRequestBudget  int
	signer                    Signer
	clock                     func() time.Time
	activatedDeviceID         string
	lifecycleMu               sync.Mutex
	closed                    bool
	operations                map[*clientOperation]struct{}
	playbackIdentityCache     *playbackIdentityCache
	playbackProfileGeneration atomic.Uint64
	danmakuDurations          danmakuDurationCache
	playbackIdentityProvider  playbackIdentityProvider
}

// NewClient creates a Client without doing network or storage I/O and without
// starting background goroutines.
func NewClient(options Options) (*Client, error) {
	if options.RequestTimeout < 0 || options.MaxResponseBodyBytes < 0 ||
		options.MaxProfileBytes < 0 || options.MaxConcurrentRequests < 0 || options.RequestBudget < 0 ||
		options.PlaybackRequestBudget < 0 || options.PersonWorksRequestBudget < 0 ||
		options.SeriesBatchRequestBudget < 0 {
		return nil, newCoreError(CodeInvalidArgument, "client.new", errors.New("resource limits must not be negative"))
	}
	if options.PlaybackRequestBudget > maxPlaybackRequestBudget {
		return nil, newCoreError(CodeInvalidArgument, "client.new", errors.New("PlaybackRequestBudget must not exceed 64"))
	}
	if options.SeriesBatchRequestBudget > maxSeriesBatchRequestBudget {
		return nil, newCoreError(CodeInvalidArgument, "client.new", errors.New("SeriesBatchRequestBudget must not exceed 64"))
	}
	if options.MaxRequestBodyBytes < 0 || options.MaxRequestBodyBytes > maxConfigurableRequestBodyBytes {
		return nil, newCoreError(CodeInvalidArgument, "client.new", errors.New("MaxRequestBodyBytes must be between 0 and 8 MiB"))
	}
	if options.DeviceProtocol != nil || options.CatalogProtocol != nil || options.CatalogExtrasProtocol != nil || options.CatalogDiscoveryProtocol != nil || options.CatalogRankingProtocol != nil || options.PersonProtocol != nil || options.ShortFilterProtocol != nil || options.SeriesProtocol != nil || options.PlaybackProtocol != nil {
		if err := options.Device.Validate(); err != nil {
			return nil, newCoreError(CodeInvalidArgument, "client.new.device", err)
		}
	}
	if options.Transport != nil && options.RoundTripper != nil {
		return nil, newCoreError(CodeInvalidArgument, "client.new", errors.New("choose Transport or RoundTripper, not both"))
	}
	timeout := options.RequestTimeout
	if timeout == 0 {
		timeout = defaultRequestTimeout
	}
	maxBody := options.MaxResponseBodyBytes
	if maxBody == 0 {
		maxBody = defaultMaxResponseBodyBytes
	}
	maxProfile := options.MaxProfileBytes
	if maxProfile == 0 {
		maxProfile = defaultMaxProfileBytes
	}
	maxRequestBody := options.MaxRequestBodyBytes
	if maxRequestBody == 0 {
		maxRequestBody = defaultMaxRequestBodyBytes
	}
	maxConcurrent := options.MaxConcurrentRequests
	if maxConcurrent == 0 {
		maxConcurrent = defaultMaxConcurrent
	}
	budget := options.RequestBudget
	if budget == 0 {
		budget = defaultRequestBudget
	}
	playbackBudget := options.PlaybackRequestBudget
	if playbackBudget == 0 {
		playbackBudget = defaultPlaybackRequestBudget
	}
	personWorksBudget := options.PersonWorksRequestBudget
	if personWorksBudget == 0 {
		personWorksBudget = defaultPersonWorksRequestBudget
	}
	seriesBatchBudget := options.SeriesBatchRequestBudget
	if seriesBatchBudget == 0 {
		seriesBatchBudget = defaultSeriesBatchRequestBudget
	}
	clock := options.Clock
	if clock == nil {
		clock = time.Now
	}
	identityCache, err := newPlaybackIdentityCache(defaultPlaybackIdentityTTL)
	if err != nil {
		return nil, newCoreError(CodeInvalidArgument, "client.new.playback_identity", err)
	}
	client := &Client{
		profileStore:             options.ProfileStore,
		requestTimeout:           timeout,
		maxResponseBodyBytes:     maxBody,
		maxProfileBytes:          maxProfile,
		maxRequestBodyBytes:      maxRequestBody,
		requestBudgetLimit:       budget,
		requestSlots:             make(chan struct{}, maxConcurrent),
		deviceLock:               make(chan struct{}, 1),
		device:                   options.Device,
		deviceProtocol:           options.DeviceProtocol,
		catalogProtocol:          options.CatalogProtocol,
		catalogExtrasProtocol:    options.CatalogExtrasProtocol,
		catalogDiscoveryProtocol: options.CatalogDiscoveryProtocol,
		catalogRankingProtocol:   options.CatalogRankingProtocol,
		personProtocol:           options.PersonProtocol,
		shortFilterProtocol:      options.ShortFilterProtocol,
		seriesProtocol:           options.SeriesProtocol,
		playbackProtocol:         options.PlaybackProtocol,
		playbackRequestBudget:    playbackBudget,
		personWorksRequestBudget: personWorksBudget,
		seriesBatchRequestBudget: seriesBatchBudget,
		signer:                   options.Signer,
		clock:                    clock,
		playbackIdentityCache:    identityCache,
	}
	client.deviceLock <- struct{}{}

	switch {
	case options.RoundTripper != nil:
		client.httpClient = guardedHTTPClient(&http.Client{Transport: options.RoundTripper})
	case options.Transport == nil:
		client.httpClient = newDefaultTransport()
	default:
		if httpClient, ok := options.Transport.(*http.Client); ok {
			client.httpClient = guardedHTTPClient(httpClient)
		} else {
			client.transport = options.Transport
		}
	}
	if options.RoundTripper == nil && options.Transport == nil &&
		defaultPassportIdentityPlaybackProtocol(options.PlaybackProtocol) {
		client.playbackIdentityProvider = passportMiniReelIdentityProvider{}
	}
	return client, nil
}

// Do executes an unsigned HTTP request. Same-origin redirects are allowed for
// safe methods; cross-origin and state-changing redirects are rejected.
// Callers MUST close the response body to release the in-flight request slot.
func (c *Client) Do(ctx context.Context, req *http.Request) (*http.Response, error) {
	if c == nil || ctx == nil || req == nil || req.URL == nil {
		return nil, newCoreError(CodeInvalidArgument, "client.do", errors.New("client, context, request and URL are required"))
	}
	var response *http.Response
	err := c.withOperationBudget(ctx, func(budgeted context.Context) error {
		var err error
		response, err = c.doWithPolicy(budgeted, req, requestPolicy{})
		return err
	})
	return response, err
}

// DoSigned applies the injected signer and executes the request with redirects
// disabled. Signed requests are never automatically replayed, even same-origin.
// An empty Method is normalized to GET. A Request.Host value that differs from
// URL.Host is rejected until a protocol defines how that authority is signed.
// A nil Header is supported; signature headers are added to the request clone.
// DoSigned takes ownership of req.Body and closes it exactly once on return;
// callers must not reuse or separately close that original body.
func (c *Client) DoSigned(ctx context.Context, req *http.Request, profile DeviceProfile) (*http.Response, error) {
	return c.doSigned(ctx, req, profile, nil, false, false)
}

// doSignedWithSigningBody applies a protocol-specific signer input while keeping
// the transmitted HTTP request body unchanged. The bodyless V5 video_tab route
// signs a non-nil empty slice, but its POST-only entity headers must not be sent.
func (c *Client) doSignedWithSigningBody(ctx context.Context, req *http.Request, profile DeviceProfile, signingBody []byte) (*http.Response, error) {
	return c.doSigned(ctx, req, profile, signingBody, true, true)
}

func (c *Client) doSigned(ctx context.Context, req *http.Request, profile DeviceProfile, signingBody []byte, override, stripBodyHeaders bool) (*http.Response, error) {
	defer closeRequestBody(req)
	if c == nil || ctx == nil || req == nil || req.URL == nil {
		return nil, newCoreError(CodeInvalidArgument, "client.do_signed", errors.New("client, context, request and URL are required"))
	}
	var response *http.Response
	err := c.withOperationBudget(ctx, func(budgeted context.Context) error {
		signed, err := c.signRequestWithBodyOverride(budgeted, req, profile, signingBody, override)
		if err != nil {
			return err
		}
		if stripBodyHeaders {
			// video_tab uses []byte{} to calculate MD5(empty), but it is a
			// bodyless GET. Do not leak signer-generated POST entity headers.
			signed.Header.Del("Content-Type")
			signed.Header.Del("Content-Encoding")
			signed.Header.Del("x-ss-stub")
		}
		response, err = c.doWithPolicy(budgeted, signed, requestPolicy{signed: true})
		return err
	})
	return response, err
}

// closeRequestBody releases a request body whose ownership has transferred to
// a Core entry point. It deliberately mirrors net/http's best-effort cleanup.
func closeRequestBody(req *http.Request) {
	if req != nil && req.Body != nil && req.Body != http.NoBody {
		_ = req.Body.Close()
	}
}

// closeOnceReadCloser allows the Core and an HTTP transport to both perform
// best-effort cleanup without closing an adapter-owned underlying body twice.
type closeOnceReadCloser struct {
	io.ReadCloser
	once sync.Once
	err  error
}

func (b *closeOnceReadCloser) Close() error {
	b.once.Do(func() {
		b.err = b.ReadCloser.Close()
	})
	return b.err
}

// guardRequestBodyClose makes a protocol-adapter request body safe for cleanup
// both by the downstream HTTP client/transport and by the owning Core operation.
func guardRequestBodyClose(req *http.Request) {
	if req == nil || req.Body == nil || req.Body == http.NoBody {
		return
	}
	if _, ok := req.Body.(*closeOnceReadCloser); !ok {
		req.Body = &closeOnceReadCloser{ReadCloser: req.Body}
	}
}

func (c *Client) signRequest(ctx context.Context, req *http.Request, profile DeviceProfile) (*http.Request, error) {
	return c.signRequestWithBodyOverride(ctx, req, profile, nil, false)
}

// signRequestWithBodyOverride preserves protocol-specific signing inputs that
// intentionally differ from the transmitted body, such as V5 video_tab's
// MD5(empty) signing input for a bodyless GET.
func (c *Client) signRequestWithBodyOverride(ctx context.Context, req *http.Request, profile DeviceProfile, signingBody []byte, override bool) (*http.Request, error) {
	if c.signer == nil {
		return nil, newCoreError(CodeSignerUnavailable, "signer.sign", nil)
	}
	if req.Host != "" && req.Host != req.URL.Host {
		return nil, newCoreError(CodeSignatureInvalid, "signer.sign", errors.New("signed requests cannot override the URL host"))
	}
	method := req.Method
	if method == "" {
		method = http.MethodGet
	}
	if req.Body != nil && req.Body != http.NoBody && req.GetBody == nil {
		return nil, newCoreError(CodeInvalidArgument, "signer.sign", errors.New("signed request body must provide GetBody"))
	}
	var body []byte
	if req.Body != nil && req.Body != http.NoBody {
		reader, err := req.GetBody()
		if err != nil {
			return nil, newCoreError(CodeInvalidArgument, "signer.sign", err)
		}
		body, err = io.ReadAll(io.LimitReader(reader, c.maxRequestBodyBytes+1))
		_ = reader.Close()
		if err != nil {
			return nil, newCoreError(CodeInvalidArgument, "signer.sign", err)
		}
		if int64(len(body)) > c.maxRequestBodyBytes {
			return nil, newCoreError(CodeInvalidArgument, "signer.sign", errors.New("signed request body exceeds limit"))
		}
	}
	signatureInputBody := append([]byte(nil), body...)
	if override {
		signatureInputBody = append([]byte{}, signingBody...)
	}
	input := SigningInput{Method: method, URL: req.URL.String(), Body: signatureInputBody, Profile: profile}
	signature, err := c.signer.Sign(ctx, input)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, contextError(ctxErr, "signer.sign")
		}
		return nil, newCoreError(CodeSignerUnavailable, "signer.sign", err)
	}
	finalURL := req.URL.String()
	if signature.URL != "" {
		finalURL = signature.URL
	}
	hasSignatureHeader := false
	for _, values := range signature.Headers {
		for _, value := range values {
			if strings.TrimSpace(value) != "" {
				hasSignatureHeader = true
				break
			}
		}
	}
	if finalURL == req.URL.String() && !hasSignatureHeader {
		return nil, newCoreError(CodeSignatureInvalid, "signer.sign", errors.New("signer returned no signature material"))
	}
	parsed, err := http.NewRequest(method, finalURL, nil)
	if err != nil {
		return nil, newCoreError(CodeSignatureInvalid, "signer.sign", err)
	}
	if !sameOrigin(req.URL, parsed.URL) || req.URL.EscapedPath() != parsed.URL.EscapedPath() ||
		parsed.URL.Fragment != "" || parsed.URL.User != nil {
		return nil, newCoreError(CodeSignatureInvalid, "signer.sign", errors.New("signer changed request origin or path"))
	}
	clone := req.Clone(ctx)
	clone.Method = method
	clone.URL = parsed.URL
	if clone.Header == nil {
		clone.Header = make(http.Header)
	}
	if req.Body != nil && req.Body != http.NoBody {
		clone.Body = io.NopCloser(bytes.NewReader(body))
		bodyCopy := append([]byte(nil), body...)
		clone.GetBody = func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(bodyCopy)), nil }
		clone.ContentLength = int64(len(body))
	}
	for name, values := range signature.Headers {
		if !validSignatureHeaderName(name) || forbiddenSignatureHeader(name) {
			return nil, newCoreError(CodeSignatureInvalid, "signer.sign", errors.New("signer returned a forbidden header"))
		}
		if len(values) == 0 {
			return nil, newCoreError(CodeSignatureInvalid, "signer.sign", errors.New("signer returned an empty header"))
		}
		for _, value := range values {
			if strings.TrimSpace(value) == "" || strings.ContainsAny(value, "\r\n") {
				return nil, newCoreError(CodeSignatureInvalid, "signer.sign", errors.New("signer returned an invalid header value"))
			}
		}
		// Signers may replace adapter-prepopulated placeholder values (notably
		// x-ss-req-ticket) while still returning multiple values for a custom header.
		clone.Header.Del(name)
		for _, value := range values {
			clone.Header.Add(name, value)
		}
	}
	return clone, nil
}

func validSignatureHeaderName(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			continue
		}
		if strings.ContainsRune("!#$%&'*+-.^_|~", r) || r == 96 {
			continue
		}
		return false
	}
	return true
}

func forbiddenSignatureHeader(name string) bool {
	switch strings.ToLower(name) {
	case "authorization", "proxy-authorization", "cookie", "set-cookie", "host", "content-length", "transfer-encoding", "connection":
		return true
	default:
		return false
	}
}

// Close cancels active Client operations and any response bodies they still own.
// It is idempotent. New operations after Close fail with CodeCanceled.
func (c *Client) Close() error {
	if c == nil {
		return nil
	}
	c.lifecycleMu.Lock()
	if !c.closed {
		c.closed = true
		for operation := range c.operations {
			operation.cancel()
		}
	}
	c.lifecycleMu.Unlock()

	if c.playbackIdentityCache != nil {
		c.playbackIdentityCache.close()
	}
	if c.httpClient != nil {
		c.httpClient.CloseIdleConnections()
	}
	if closer, ok := c.transport.(interface{ CloseIdleConnections() }); ok {
		closer.CloseIdleConnections()
	}
	return nil
}

// LoadProfile returns a defensive, caller-owned snapshot. The ProfileStore
// itself is contractually required to return independent snapshots as well.
func (c *Client) LoadProfile(ctx context.Context) (profile Profile, err error) {
	err = c.withClientOperation(ctx, "client.profile.load", func(operationCtx context.Context) error {
		if err := c.checkProfileStore(operationCtx, "client.profile.load"); err != nil {
			return err
		}
		loaded, loadErr := c.profileStore.Load(operationCtx)
		if loadErr != nil {
			if ctxErr := operationCtx.Err(); ctxErr != nil {
				return contextError(ctxErr, "client.profile.load")
			}
			if errors.Is(loadErr, ErrProfileNotFound) {
				return newCoreError(CodeProfileNotFound, "client.profile.load", loadErr)
			}
			return newCoreError(CodeProfileStore, "client.profile.load", loadErr)
		}
		if ctxErr := operationCtx.Err(); ctxErr != nil {
			return contextError(ctxErr, "client.profile.load")
		}
		if int64(len(loaded.Data)) > c.maxProfileBytes {
			return newCoreError(CodeProfileTooLarge, "client.profile.load", errResponseTooLarge)
		}
		profile = cloneProfile(loaded)
		return nil
	})
	return profile, err
}

// SaveProfile atomically stores a defensive copy of the supplied snapshot.
func (c *Client) SaveProfile(ctx context.Context, profile Profile) error {
	return c.withClientOperation(ctx, "client.profile.save", func(operationCtx context.Context) error {
		if err := c.checkProfileStore(operationCtx, "client.profile.save"); err != nil {
			return err
		}
		if int64(len(profile.Data)) > c.maxProfileBytes {
			return newCoreError(CodeProfileTooLarge, "client.profile.save", errResponseTooLarge)
		}
		if err := c.profileStore.Save(operationCtx, cloneProfile(profile)); err != nil {
			if ctxErr := operationCtx.Err(); ctxErr != nil {
				return contextError(ctxErr, "client.profile.save")
			}
			return newCoreError(CodeProfileStore, "client.profile.save", err)
		}
		if ctxErr := operationCtx.Err(); ctxErr != nil {
			return contextError(ctxErr, "client.profile.save")
		}
		return nil
	})
}

// DeleteProfile removes the active profile. Deleting an absent profile should
// be idempotent for Store implementations.
func (c *Client) DeleteProfile(ctx context.Context) error {
	return c.withClientOperation(ctx, "client.profile.delete", func(operationCtx context.Context) error {
		if err := c.checkProfileStore(operationCtx, "client.profile.delete"); err != nil {
			return err
		}
		if err := c.acquireDeviceLock(operationCtx); err != nil {
			return err
		}
		defer c.releaseDeviceLock()

		if err := c.profileStore.Delete(operationCtx); err != nil {
			if ctxErr := operationCtx.Err(); ctxErr != nil {
				return contextError(ctxErr, "client.profile.delete")
			}
			return newCoreError(CodeProfileStore, "client.profile.delete", err)
		}
		// Do not mutate runtime state after Close has canceled this operation.
		// Hold lifecycleMu across the check and mutation so Close cannot make this
		// look like a late cache update.
		c.lifecycleMu.Lock()
		if !c.closed {
			c.activatedDeviceID = ""
			c.playbackIdentityCache.invalidate()
			c.playbackProfileGeneration.Add(1)
		}
		c.lifecycleMu.Unlock()
		if ctxErr := operationCtx.Err(); ctxErr != nil {
			return contextError(ctxErr, "client.profile.delete")
		}
		return nil
	})
}

func (c *Client) checkProfileStore(ctx context.Context, op string) error {
	if c == nil {
		return newCoreError(CodeInvalidArgument, op, errors.New("nil client"))
	}
	if ctx == nil {
		return newCoreError(CodeInvalidArgument, op, errors.New("nil context"))
	}
	if c.profileStore == nil {
		return newCoreError(CodeProfileStoreUnavailable, op, nil)
	}
	if err := ctx.Err(); err != nil {
		return contextError(err, op)
	}
	return nil
}

func (c *Client) withOperationBudget(ctx context.Context, operation func(context.Context) error) error {
	if c == nil {
		return newCoreError(CodeInvalidArgument, "client.operation", errors.New("nil client"))
	}
	return c.withOperationBudgetLimit(ctx, c.requestBudgetLimit, operation)
}

// withOperationBudgetLimit applies an operation-specific exchange cap while
// preserving any parent budget already attached to the context.
func (c *Client) withOperationBudgetLimit(ctx context.Context, limit int, operation func(context.Context) error) error {
	return c.withClientOperation(ctx, "client.operation", func(operationCtx context.Context) error {
		if _, ok := operationCtx.Value(requestBudgetKey{}).(*requestBudget); ok {
			return operation(operationCtx)
		}
		budget := &requestBudget{limit: int64(limit)}
		return operation(context.WithValue(operationCtx, requestBudgetKey{}, budget))
	})
}

type clientOperationKey struct{}

type clientOperation struct {
	client *Client
	cancel context.CancelFunc
	refs   atomic.Int64
}

func (operation *clientOperation) retain() {
	if operation != nil {
		operation.refs.Add(1)
	}
}

func (operation *clientOperation) release() {
	if operation == nil {
		return
	}
	if operation.refs.Add(-1) == 0 {
		operation.client.lifecycleMu.Lock()
		delete(operation.client.operations, operation)
		operation.client.lifecycleMu.Unlock()
		operation.cancel()
	}
}

// withClientOperation gives every public operation a context canceled by either
// its caller or Client.Close. A response body retains the operation until it
// is closed or its request deadline expires.
func (c *Client) withClientOperation(ctx context.Context, op string, operation func(context.Context) error) error {
	if c == nil {
		return newCoreError(CodeInvalidArgument, op, errors.New("nil client"))
	}
	if ctx == nil {
		return newCoreError(CodeInvalidArgument, op, errors.New("nil context"))
	}
	if err := ctx.Err(); err != nil {
		return contextError(err, op)
	}
	if lifetime, ok := ctx.Value(clientOperationKey{}).(*clientOperation); ok && lifetime.client == c {
		c.lifecycleMu.Lock()
		closed := c.closed
		c.lifecycleMu.Unlock()
		if closed {
			return newCoreError(CodeCanceled, op, context.Canceled)
		}
		operationErr := operation(ctx)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return contextError(ctxErr, op)
		}
		return operationErr
	}

	c.lifecycleMu.Lock()
	if c.closed {
		c.lifecycleMu.Unlock()
		return newCoreError(CodeCanceled, op, context.Canceled)
	}
	operationCtx, cancel := context.WithCancel(ctx)
	lifetime := &clientOperation{client: c, cancel: cancel}
	lifetime.refs.Store(1)
	if c.operations == nil {
		c.operations = make(map[*clientOperation]struct{})
	}
	c.operations[lifetime] = struct{}{}
	c.lifecycleMu.Unlock()

	if err := operationCtx.Err(); err != nil {
		lifetime.release()
		return contextError(err, op)
	}
	operationCtx = context.WithValue(operationCtx, clientOperationKey{}, lifetime)
	defer lifetime.release()
	operationErr := operation(operationCtx)
	if ctxErr := operationCtx.Err(); ctxErr != nil {
		return contextError(ctxErr, op)
	}
	return operationErr
}

type requestBudget struct {
	limit int64
	used  atomic.Int64
}

func (b *requestBudget) consume() error {
	if b == nil {
		return nil
	}
	if b.used.Add(1) > b.limit {
		return errRequestBudgetExceeded
	}
	return nil
}

func (c *Client) doWithPolicy(ctx context.Context, req *http.Request, policy requestPolicy) (*http.Response, error) {
	if c == nil || ctx == nil || req == nil || req.URL == nil {
		return nil, newCoreError(CodeInvalidArgument, "client.do", errors.New("client, context, request and URL are required"))
	}
	if err := ctx.Err(); err != nil {
		return nil, contextError(err, "client.do")
	}
	// Signed requests must use the URL authority that the signer validated.
	// A non-empty Request.Host overrides the HTTP Host header independently
	// of URL.Host; reject it before spending budget or reaching Transport.
	if policy.signed && req.Host != "" && req.Host != req.URL.Host {
		return nil, newCoreError(CodeSignatureInvalid, "client.do", errors.New("signed requests cannot override the URL host"))
	}
	budget, ok := ctx.Value(requestBudgetKey{}).(*requestBudget)
	if !ok || budget == nil {
		budget = &requestBudget{limit: int64(c.requestBudgetLimit)}
	}
	if err := budget.consume(); err != nil {
		return nil, classifyTransportError(err, "client.do")
	}

	select {
	case <-ctx.Done():
		return nil, contextError(ctx.Err(), "client.do")
	default:
	}
	select {
	case c.requestSlots <- struct{}{}:
	default:
		return nil, newCoreError(CodeConcurrencyLimit, "client.do", nil)
	}
	releaseSlot := func() { <-c.requestSlots }
	requestCtx, cancel := context.WithTimeout(ctx, c.requestTimeout)
	requestCtx = context.WithValue(requestCtx, requestBudgetKey{}, budget)
	requestCtx = context.WithValue(requestCtx, requestPolicyKey{}, policy)
	request := req.Clone(requestCtx)

	var response *http.Response
	var err error
	if c.transport != nil {
		response, err = c.transport.Do(request)
	} else {
		response, err = c.httpClient.Do(request)
	}
	if err != nil {
		ctxErr := requestCtx.Err()
		if response != nil && response.Body != nil {
			_ = response.Body.Close()
		}
		cancel()
		releaseSlot()
		if ctxErr != nil {
			return nil, contextError(ctxErr, "client.do")
		}
		return nil, classifyTransportError(err, "client.do")
	}
	if ctxErr := requestCtx.Err(); ctxErr != nil {
		if response != nil && response.Body != nil {
			_ = response.Body.Close()
		}
		cancel()
		releaseSlot()
		return nil, contextError(ctxErr, "client.do")
	}
	if response == nil {
		cancel()
		releaseSlot()
		return nil, newCoreError(CodeTransport, "client.do", errors.New("transport returned a nil response"))
	}
	if response.Body == nil {
		response.Body = http.NoBody
	}
	if response.Body == http.NoBody {
		cancel()
		releaseSlot()
		return response, nil
	}
	var lifetime *clientOperation
	if candidate, ok := ctx.Value(clientOperationKey{}).(*clientOperation); ok && candidate.client == c {
		lifetime = candidate
		lifetime.retain()
	}
	release := func() {
		releaseSlot()
		if lifetime != nil {
			lifetime.release()
		}
	}
	body := &boundedResponseBody{ReadCloser: response.Body, cancel: cancel, release: release, ctx: requestCtx, op: "client.do", limit: c.maxResponseBodyBytes}
	body.setStopAfter(context.AfterFunc(requestCtx, body.finish))
	response.Body = body
	return response, nil
}

type boundedResponseBody struct {
	io.ReadCloser
	cancel       context.CancelFunc
	release      func()
	stopAfterMu  sync.Mutex
	stopAfter    func() bool
	finished     bool
	ctx          context.Context
	op           string
	limit        int64
	read         int64
	closeOnce    sync.Once
	closeErr     error
}

func (b *boundedResponseBody) setStopAfter(stop func() bool) {
	b.stopAfterMu.Lock()
	if b.finished {
		b.stopAfterMu.Unlock()
		if stop != nil {
			stop()
		}
		return
	}
	b.stopAfter = stop
	b.stopAfterMu.Unlock()
}

func (b *boundedResponseBody) stopContextCallback() {
	b.stopAfterMu.Lock()
	b.finished = true
	stop := b.stopAfter
	b.stopAfter = nil
	b.stopAfterMu.Unlock()
	if stop != nil {
		stop()
	}
}

func (b *boundedResponseBody) finish() {
	b.closeOnce.Do(func() {
		b.stopContextCallback()
		b.closeErr = b.ReadCloser.Close()
		b.cancel()
		b.release()
	})
}

func (b *boundedResponseBody) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	remaining := b.limit - b.read
	if remaining < 0 {
		b.finish()
		return 0, newCoreError(CodeResponseTooLarge, b.op, errResponseTooLarge)
	}
	if remaining < int64(len(p)) {
		// remaining < len(p) proves remaining+1 is representable as int.
		p = p[:int(remaining)+1]
	}
	n, err := b.ReadCloser.Read(p)
	if int64(n) > remaining {
		b.finish()
		return 0, newCoreError(CodeResponseTooLarge, b.op, errResponseTooLarge)
	}
	b.read += int64(n)
	if err != nil {
		if errors.Is(err, io.EOF) {
			b.finish()
			return n, err
		}
		if b.ctx != nil {
			if ctxErr := b.ctx.Err(); ctxErr != nil {
				b.finish()
				return n, contextError(ctxErr, b.op)
			}
		}
		classified := classifyTransportError(err, b.op)
		b.finish()
		return n, classified
	}
	return n, nil
}

func (b *boundedResponseBody) Close() error {
	b.finish()
	return b.closeErr
}

// readAndCloseResponse consumes a bounded response and applies shared business-envelope
// classification for endpoints whose response contract recognizes device rejection.
func readAndCloseResponse(response *http.Response) ([]byte, error) {
	body, err := readAndCloseResponseBody(response)
	if err != nil {
		return nil, err
	}
	if err := v103DeviceRejectionError(response.StatusCode, body); err != nil {
		return nil, err
	}
	return body, nil
}

// readAndCloseResponseBody consumes a bounded response and releases its Body without
// interpreting endpoint-specific business envelopes. Use it for endpoints such as
// V103 activation, whose pinned contract treats an HTTP 200 response body as opaque.
func readAndCloseResponseBody(response *http.Response) ([]byte, error) {
	if response == nil || response.Body == nil {
		return nil, newCoreError(CodeTransport, "response.read", errors.New("response body is missing"))
	}
	body, err := io.ReadAll(response.Body)
	closeErr := response.Body.Close()
	if err != nil {
		return nil, err
	}
	if closeErr != nil {
		return nil, classifyTransportError(closeErr, "response.close")
	}
	return body, nil
}
