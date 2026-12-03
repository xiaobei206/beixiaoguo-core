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

type Options struct {
	// Transport is the legacy Do boundary. Custom implementations (other than
	// *http.Client) own and MUST enforce redirect policy. Prefer RoundTripper.
	Transport Transport
	RoundTripper RoundTripper
	ProfileStore ProfileStore
	RequestTimeout time.Duration
	MaxResponseBodyBytes int64
	MaxProfileBytes int64
	MaxConcurrentRequests int
	RequestBudget int
	Device DeviceDescriptor
	DeviceProtocol DeviceProtocol
	CatalogProtocol CatalogProtocol
	Signer Signer
	Clock func() time.Time
}

type Client struct {
	transport Transport
	httpClient *http.Client
	profileStore ProfileStore
	requestTimeout time.Duration
	maxResponseBodyBytes int64
	maxProfileBytes int64
	requestBudgetLimit int
	requestSlots chan struct{}
	deviceLock chan struct{}
	device DeviceDescriptor
	deviceProtocol DeviceProtocol
	catalogProtocol CatalogProtocol
	signer Signer
	clock func() time.Time
	activatedDeviceID string
}

func NewClient(options Options) (*Client, error) {
	if options.RequestTimeout < 0 || options.MaxResponseBodyBytes < 0 ||
		options.MaxProfileBytes < 0 || options.MaxConcurrentRequests < 0 || options.RequestBudget < 0 {
		return nil, newCoreError(CodeInvalidArgument, "client.new", errors.New("resource limits must not be negative"))
	}
	if options.Transport != nil && options.RoundTripper != nil {
		return nil, newCoreError(CodeInvalidArgument, "client.new", errors.New("choose Transport or RoundTripper, not both"))
	}
	timeout := options.RequestTimeout
	if timeout == 0 { timeout = defaultRequestTimeout }
	maxBody := options.MaxResponseBodyBytes
	if maxBody == 0 { maxBody = defaultMaxResponseBodyBytes }
	maxProfile := options.MaxProfileBytes
	if maxProfile == 0 { maxProfile = defaultMaxProfileBytes }
	maxConcurrent := options.MaxConcurrentRequests
	if maxConcurrent == 0 { maxConcurrent = defaultMaxConcurrent }
	budget := options.RequestBudget
	if budget == 0 { budget = defaultRequestBudget }
	clock := options.Clock
	if clock == nil { clock = time.Now }
	c := &Client{
		profileStore: options.ProfileStore, requestTimeout: timeout,
		maxResponseBodyBytes: maxBody, maxProfileBytes: maxProfile,
		requestBudgetLimit: budget, requestSlots: make(chan struct{}, maxConcurrent),
		deviceLock: make(chan struct{}, 1), device: options.Device,
		deviceProtocol: options.DeviceProtocol, catalogProtocol: options.CatalogProtocol,
		signer: options.Signer, clock: clock,
	}
	c.deviceLock <- struct{}{}
	switch {
	case options.RoundTripper != nil:
		c.httpClient = guardedHTTPClient(&http.Client{Transport: options.RoundTripper})
	case options.Transport == nil:
		c.httpClient = newDefaultTransport()
	default:
		if hc, ok := options.Transport.(*http.Client); ok {
			c.httpClient = guardedHTTPClient(hc)
		} else {
			c.transport = options.Transport
		}
	}
	return c, nil
}

// Do permits same-origin redirects only for safe methods. Response bodies must
// be closed; the in-flight slot remains held through EOF or Close.
func (c *Client) Do(ctx context.Context, req *http.Request) (*http.Response, error) {
	if c == nil || ctx == nil || req == nil || req.URL == nil {
		return nil, newCoreError(CodeInvalidArgument, "client.do", errors.New("client, context, request and URL are required"))
	}
	var response *http.Response
	err := c.withOperationBudget(ctx, func(ctx context.Context) error {
		var err error
		response, err = c.doWithPolicy(ctx, req, requestPolicy{})
		return err
	})
	return response, err
}

// DoSigned applies the configured signer and rejects every redirect.
func (c *Client) DoSigned(ctx context.Context, req *http.Request, profile DeviceProfile) (*http.Response, error) {
	if c == nil || ctx == nil || req == nil || req.URL == nil {
		return nil, newCoreError(CodeInvalidArgument, "client.do_signed", errors.New("client, context, request and URL are required"))
	}
	var response *http.Response
	err := c.withOperationBudget(ctx, func(ctx context.Context) error {
		signed, err := c.signRequest(ctx, req, profile)
		if err != nil { return err }
		response, err = c.doWithPolicy(ctx, signed, requestPolicy{signed: true})
		return err
	})
	return response, err
}

func (c *Client) signRequest(ctx context.Context, req *http.Request, profile DeviceProfile) (*http.Request, error) {
	if c.signer == nil { return nil, newCoreError(CodeSignerUnavailable, "signer.sign", nil) }
	if req.Body != nil && req.Body != http.NoBody && req.GetBody == nil {
		return nil, newCoreError(CodeInvalidArgument, "signer.sign", errors.New("signed request body must provide GetBody"))
	}
	var body []byte
	if req.Body != nil && req.Body != http.NoBody {
		reader, err := req.GetBody()
		if err != nil { return nil, newCoreError(CodeInvalidArgument, "signer.sign", err) }
		body, err = io.ReadAll(io.LimitReader(reader, defaultMaxRequestBodyBytes+1))
		_ = reader.Close()
		if err != nil { return nil, newCoreError(CodeInvalidArgument, "signer.sign", err) }
		if int64(len(body)) > defaultMaxRequestBodyBytes {
			return nil, newCoreError(CodeInvalidArgument, "signer.sign", errors.New("signed request body exceeds limit"))
		}
	}
	input := SigningInput{Method: req.Method, URL: req.URL.String(), Body: append([]byte(nil), body...), Profile: profile}
	signature, err := c.signer.Sign(ctx, input)
	if err != nil {
		if ctx.Err() != nil { return nil, contextError(ctx.Err(), "signer.sign") }
		return nil, newCoreError(CodeSignerUnavailable, "signer.sign", err)
	}
	finalURL := req.URL.String()
	if signature.URL != "" { finalURL = signature.URL }
	hasHeader := false
	for _, values := range signature.Headers {
		for _, value := range values {
			if strings.TrimSpace(value) != "" { hasHeader = true; break }
		}
	}
	if finalURL == req.URL.String() && !hasHeader {
		return nil, newCoreError(CodeSignatureInvalid, "signer.sign", errors.New("signer returned no signature material"))
	}
	parsed, err := http.NewRequest(req.Method, finalURL, nil)
	if err != nil { return nil, newCoreError(CodeSignatureInvalid, "signer.sign", err) }
	if !sameOrigin(req.URL, parsed.URL) || req.URL.EscapedPath() != parsed.URL.EscapedPath() ||
		parsed.URL.Fragment != "" || parsed.URL.User != nil {
		return nil, newCoreError(CodeSignatureInvalid, "signer.sign", errors.New("signer changed request origin or path"))
	}
	clone := req.Clone(ctx)
	clone.URL = parsed.URL
	if req.Body != nil && req.Body != http.NoBody {
		clone.Body = io.NopCloser(bytes.NewReader(body))
		bodyCopy := append([]byte(nil), body...)
		clone.GetBody = func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(bodyCopy)), nil }
		clone.ContentLength = int64(len(body))
	}
	for name, values := range signature.Headers {
		if !validSignatureHeaderName(name) || forbiddenSignatureHeader(name) || len(values) == 0 {
			return nil, newCoreError(CodeSignatureInvalid, "signer.sign", errors.New("signer returned a forbidden or empty header"))
		}
		for _, value := range values {
			if strings.TrimSpace(value) == "" || strings.ContainsAny(value, "\r\n") {
				return nil, newCoreError(CodeSignatureInvalid, "signer.sign", errors.New("signer returned an invalid header value"))
			}
			clone.Header.Add(name, value)
		}
	}
	return clone, nil
}

func validSignatureHeaderName(name string) bool {
	if name == "" { return false }
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') { continue }
		if strings.ContainsRune("!#$%&'*+-.^_|~", r) || r == 96 { continue }
		return false
	}
	return true
}

func forbiddenSignatureHeader(name string) bool {
	switch strings.ToLower(name) {
	case "authorization", "proxy-authorization", "cookie", "set-cookie", "host",
		"content-length", "transfer-encoding", "connection":
		return true
	default:
		return false
	}
}

func (c *Client) Close() error {
	if c == nil { return nil }
	if c.httpClient != nil { c.httpClient.CloseIdleConnections() }
	if closer, ok := c.transport.(interface{ CloseIdleConnections() }); ok { closer.CloseIdleConnections() }
	return nil
}

func (c *Client) LoadProfile(ctx context.Context) (Profile, error) {
	if err := c.checkProfileStore(ctx, "client.profile.load"); err != nil { return Profile{}, err }
	profile, err := c.profileStore.Load(ctx)
	if err != nil {
		if ctx.Err() != nil { return Profile{}, contextError(ctx.Err(), "client.profile.load") }
		if errors.Is(err, ErrProfileNotFound) { return Profile{}, newCoreError(CodeProfileNotFound, "client.profile.load", err) }
		return Profile{}, newCoreError(CodeProfileStore, "client.profile.load", err)
	}
	if int64(len(profile.Data)) > c.maxProfileBytes {
		return Profile{}, newCoreError(CodeProfileTooLarge, "client.profile.load", errResponseTooLarge)
	}
	return cloneProfile(profile), nil
}

func (c *Client) SaveProfile(ctx context.Context, profile Profile) error {
	if err := c.checkProfileStore(ctx, "client.profile.save"); err != nil { return err }
	if int64(len(profile.Data)) > c.maxProfileBytes {
		return newCoreError(CodeProfileTooLarge, "client.profile.save", errResponseTooLarge)
	}
	if err := c.profileStore.Save(ctx, cloneProfile(profile)); err != nil {
		if ctx.Err() != nil { return contextError(ctx.Err(), "client.profile.save") }
		return newCoreError(CodeProfileStore, "client.profile.save", err)
	}
	return nil
}

func (c *Client) DeleteProfile(ctx context.Context) error {
	if err := c.checkProfileStore(ctx, "client.profile.delete"); err != nil { return err }
	if err := c.profileStore.Delete(ctx); err != nil {
		if ctx.Err() != nil { return contextError(ctx.Err(), "client.profile.delete") }
		return newCoreError(CodeProfileStore, "client.profile.delete", err)
	}
	return nil
}

func (c *Client) checkProfileStore(ctx context.Context, op string) error {
	if c == nil { return newCoreError(CodeInvalidArgument, op, errors.New("nil client")) }
	if ctx == nil { return newCoreError(CodeInvalidArgument, op, errors.New("nil context")) }
	if c.profileStore == nil { return newCoreError(CodeProfileStoreUnavailable, op, nil) }
	if err := ctx.Err(); err != nil { return contextError(err, op) }
	return nil
}

func (c *Client) withOperationBudget(ctx context.Context, operation func(context.Context) error) error {
	if c == nil { return newCoreError(CodeInvalidArgument, "client.operation", errors.New("nil client")) }
	if ctx == nil { return newCoreError(CodeInvalidArgument, "client.operation", errors.New("nil context")) }
	if ctx.Err() != nil { return contextError(ctx.Err(), "client.operation") }
	if _, ok := ctx.Value(requestBudgetKey{}).(*requestBudget); ok { return operation(ctx) }
	budget := &requestBudget{limit: int64(c.requestBudgetLimit)}
	return operation(context.WithValue(ctx, requestBudgetKey{}, budget))
}

type requestBudget struct {
	limit int64
	used atomic.Int64
}
func (b *requestBudget) consume() error {
	if b == nil { return nil }
	if b.used.Add(1) > b.limit { return errRequestBudgetExceeded }
	return nil
}

func (c *Client) doWithPolicy(ctx context.Context, req *http.Request, policy requestPolicy) (*http.Response, error) {
	if c == nil || ctx == nil || req == nil || req.URL == nil {
		return nil, newCoreError(CodeInvalidArgument, "client.do", errors.New("client, context, request and URL are required"))
	}
	if err := ctx.Err(); err != nil { return nil, contextError(err, "client.do") }
	budget, ok := ctx.Value(requestBudgetKey{}).(*requestBudget)
	if !ok || budget == nil { budget = &requestBudget{limit: int64(c.requestBudgetLimit)} }
	if err := budget.consume(); err != nil { return nil, classifyTransportError(err, "client.do") }
	select {
	case <-ctx.Done(): return nil, contextError(ctx.Err(), "client.do")
	default:
	}
	select {
	case c.requestSlots <- struct{}{}:
	default:
		return nil, newCoreError(CodeConcurrencyLimit, "client.do", nil)
	}
	release := func() { <-c.requestSlots }
	requestCtx, cancel := context.WithTimeout(ctx, c.requestTimeout)
	requestCtx = context.WithValue(requestCtx, requestBudgetKey{}, budget)
	requestCtx = context.WithValue(requestCtx, requestPolicyKey{}, policy)
	request := req.Clone(requestCtx)

	var response *http.Response
	var err error
	if c.transport != nil { response, err = c.transport.Do(request) } else { response, err = c.httpClient.Do(request) }
	if err != nil {
		ctxErr := requestCtx.Err()
		if response != nil && response.Body != nil { _ = response.Body.Close() }
		cancel(); release()
		if ctxErr != nil { return nil, contextError(ctxErr, "client.do") }
		return nil, classifyTransportError(err, "client.do")
	}
	if ctxErr := requestCtx.Err(); ctxErr != nil {
		if response != nil && response.Body != nil { _ = response.Body.Close() }
		cancel(); release()
		return nil, contextError(ctxErr, "client.do")
	}
	if response == nil {
		cancel(); release()
		return nil, newCoreError(CodeTransport, "client.do", errors.New("transport returned a nil response"))
	}
	if response.Body == nil { response.Body = http.NoBody }
	if response.Body == http.NoBody {
		cancel(); release()
		return response, nil
	}
	body := &boundedResponseBody{ReadCloser: response.Body, cancel: cancel, release: release, ctx: requestCtx, op: "client.do", limit: c.maxResponseBodyBytes}
	body.stopContextWatch = context.AfterFunc(requestCtx, body.finish)
	response.Body = body
	return response, nil
}

type boundedResponseBody struct {
	io.ReadCloser
	cancel context.CancelFunc
	release func()
	ctx context.Context
	op string
	limit int64
	read int64
	closeOnce sync.Once
	closeErr error
	stopContextWatch func() bool
}
func (b *boundedResponseBody) finish() {
	b.closeOnce.Do(func() {
		if b.stopContextWatch != nil { b.stopContextWatch() }
		b.closeErr = b.ReadCloser.Close()
		b.cancel(); b.release()
	})
}
func (b *boundedResponseBody) Read(p []byte) (int, error) {
	if len(p) == 0 { return 0, nil }
	remaining := b.limit - b.read
	if remaining < 0 {
		b.finish()
		return 0, newCoreError(CodeResponseTooLarge, b.op, errResponseTooLarge)
	}
	if int64(len(p)) > remaining+1 { p = p[:remaining+1] }
	n, err := b.ReadCloser.Read(p)
	if int64(n) > remaining {
		b.finish()
		return 0, newCoreError(CodeResponseTooLarge, b.op, errResponseTooLarge)
	}
	b.read += int64(n)
	if err != nil {
		if errors.Is(err, io.EOF) { b.finish(); return n, err }
		if b.ctx != nil && b.ctx.Err() != nil {
			ctxErr := b.ctx.Err(); b.finish(); return n, contextError(ctxErr, b.op)
		}
		classified := classifyTransportError(err, b.op)
		b.finish()
		return n, classified
	}
	return n, nil
}
func (b *boundedResponseBody) Close() error { b.finish(); return b.closeErr }

func readAndCloseResponse(response *http.Response) ([]byte, error) {
	if response == nil || response.Body == nil {
		return nil, newCoreError(CodeTransport, "response.read", errors.New("response body is missing"))
	}
	body, err := io.ReadAll(response.Body)
	closeErr := response.Body.Close()
	if err != nil { return nil, err }
	if closeErr != nil { return nil, classifyTransportError(closeErr, "response.close") }
	return body, nil
}
