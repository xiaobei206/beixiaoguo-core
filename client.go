package core

import (
	"context"
	"errors"
	"io"
	"net/http"
	"time"
)

// Options configures a Client. Zero values select conservative defaults.
type Options struct {
	// Transport overrides the default standard-library HTTP transport.
	// Implementations must honor request contexts and support concurrent use.
	Transport Transport
	// ProfileStore persists the active anonymous profile. It may be nil until
	// the consuming application provides a storage adapter.
	ProfileStore ProfileStore
	// RequestTimeout is the maximum time for a request, including response-body
	// reads. Zero selects the 15-second default; negative values are rejected.
	RequestTimeout time.Duration
}

// Client is the small public facade for Core operations. It is safe for
// concurrent use when its injected Transport and ProfileStore are safe.
type Client struct {
	transport      Transport
	profileStore   ProfileStore
	requestTimeout time.Duration
}

// NewClient creates a Client with bounded network defaults and no background
// goroutines. It does not perform network or storage I/O during construction.
func NewClient(options Options) (*Client, error) {
	if options.RequestTimeout < 0 {
		return nil, newCoreError(CodeInvalidArgument, "client.new", errors.New("request timeout must not be negative"))
	}
	timeout := options.RequestTimeout
	if timeout == 0 {
		timeout = defaultRequestTimeout
	}
	transport := options.Transport
	if transport == nil {
		transport = newDefaultTransport()
	}
	return &Client{
		transport:      transport,
		profileStore:   options.ProfileStore,
		requestTimeout: timeout,
	}, nil
}

// Do executes one HTTP request through the injected Transport. The request is
// cloned, so its original context and headers are not mutated. The caller must
// close the returned response body; closing it releases the request deadline.
func (c *Client) Do(ctx context.Context, req *http.Request) (*http.Response, error) {
	if c == nil {
		return nil, newCoreError(CodeInvalidArgument, "client.do", errors.New("nil client"))
	}
	if ctx == nil {
		return nil, newCoreError(CodeInvalidArgument, "client.do", errors.New("nil context"))
	}
	if req == nil || req.URL == nil {
		return nil, newCoreError(CodeInvalidArgument, "client.do", errors.New("request and request URL are required"))
	}
	if err := ctx.Err(); err != nil {
		return nil, contextError(err, "client.do")
	}

	requestCtx, cancel := context.WithTimeout(ctx, c.requestTimeout)
	request := req.Clone(requestCtx)
	response, err := c.transport.Do(request)
	if err != nil {
		ctxErr := requestCtx.Err()
		if response != nil && response.Body != nil {
			_ = response.Body.Close()
		}
		cancel()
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
		return nil, contextError(ctxErr, "client.do")
	}
	if response == nil {
		cancel()
		return nil, newCoreError(CodeTransport, "client.do", errors.New("transport returned a nil response"))
	}
	if response.Body == nil {
		cancel()
		response.Body = http.NoBody
		return response, nil
	}
	response.Body = &cancelOnCloseBody{
		ReadCloser: response.Body,
		cancel:     cancel,
		ctx:        requestCtx,
		op:         "client.do",
	}
	return response, nil
}

// Close releases idle network connections owned by the underlying Transport.
// It does not cancel in-flight requests and is safe to call more than once.
func (c *Client) Close() error {
	if c == nil {
		return nil
	}
	if closer, ok := c.transport.(interface{ CloseIdleConnections() }); ok {
		closer.CloseIdleConnections()
	}
	return nil
}

// LoadProfile loads the active profile through the configured ProfileStore.
func (c *Client) LoadProfile(ctx context.Context) (Profile, error) {
	if err := c.checkProfileStore(ctx, "client.profile.load"); err != nil {
		return Profile{}, err
	}
	profile, err := c.profileStore.Load(ctx)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return Profile{}, contextError(ctxErr, "client.profile.load")
		}
		if errors.Is(err, ErrProfileNotFound) {
			return Profile{}, newCoreError(CodeProfileNotFound, "client.profile.load", err)
		}
		return Profile{}, newCoreError(CodeProfileStore, "client.profile.load", err)
	}
	return profile, nil
}

// SaveProfile atomically stores the active profile through ProfileStore. It
// passes the store a defensive copy so later caller mutations cannot alter the
// stored snapshot through a shared byte-slice backing array.
func (c *Client) SaveProfile(ctx context.Context, profile Profile) error {
	if err := c.checkProfileStore(ctx, "client.profile.save"); err != nil {
		return err
	}
	if err := c.profileStore.Save(ctx, cloneProfile(profile)); err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return contextError(ctxErr, "client.profile.save")
		}
		return newCoreError(CodeProfileStore, "client.profile.save", err)
	}
	return nil
}

// DeleteProfile removes the active profile. Store implementations should make
// deleting an already absent profile idempotent.
func (c *Client) DeleteProfile(ctx context.Context) error {
	if err := c.checkProfileStore(ctx, "client.profile.delete"); err != nil {
		return err
	}
	if err := c.profileStore.Delete(ctx); err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return contextError(ctxErr, "client.profile.delete")
		}
		return newCoreError(CodeProfileStore, "client.profile.delete", err)
	}
	return nil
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

type cancelOnCloseBody struct {
	io.ReadCloser
	cancel context.CancelFunc
	ctx    context.Context
	op     string
}

func (b *cancelOnCloseBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	if err == nil || errors.Is(err, io.EOF) {
		return n, err
	}
	if b.ctx != nil {
		if ctxErr := b.ctx.Err(); ctxErr != nil {
			return n, contextError(ctxErr, b.op)
		}
	}
	return n, classifyTransportError(err, b.op)
}

func (b *cancelOnCloseBody) Close() error {
	err := b.ReadCloser.Close()
	b.cancel()
	return err
}
