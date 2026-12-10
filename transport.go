package core

import (
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Transport is the legacy high-level transport boundary. Implementations must
// honor request contexts and support concurrent use. A custom implementation
// owns its redirect policy: Client cannot inspect redirects hidden inside an
// arbitrary Do implementation. It MUST reject redirects for signed requests,
// and MUST reject cross-origin redirects and redirects for every method other
// than GET or HEAD. Unsigned GET/HEAD requests may follow only same-origin
// redirects. Implementations must consume/close request bodies synchronously
// and must not retain a request or its Body after Do returns. Adapter-created
// request bodies are also closed by Core using an idempotent close guard.
// Prefer Options.RoundTripper so Client can enforce redirect rules centrally.
type Transport interface {
	Do(req *http.Request) (*http.Response, error)
}

// RoundTripper is the lower-level HTTP exchange boundary. Unlike http.Client,
// a RoundTripper must not follow redirects; Client wraps it in an http.Client
// and applies the Core redirect policy centrally.
type RoundTripper interface {
	RoundTrip(req *http.Request) (*http.Response, error)
}

var (
	errCrossOriginRedirect   = errors.New("cross-origin redirect blocked")
	errSignedRedirect        = errors.New("redirect blocked for signed request")
	errUnsafeMethodRedirect  = errors.New("redirect blocked for state-changing request")
	errNoRedirect            = errors.New("redirect disabled for request")
	errTooManyRedirects      = errors.New("stopped after 10 redirects")
	errRequestBudgetExceeded = errors.New("request budget exceeded")
	errResponseTooLarge      = errors.New("response body exceeds configured limit")
)

const (
	defaultRequestTimeout           = 15 * time.Second
	dialTimeout                     = 5 * time.Second
	tlsHandshakeTimeout             = 5 * time.Second
	idleConnectionTimeout           = 30 * time.Second
	maxConnectionsPerHost           = 4
	defaultMaxResponseBodyBytes     = int64(8 << 20)
	defaultMaxProfileBytes          = int64(64 << 10)
	defaultMaxRequestBodyBytes      = int64(1 << 20)
	maxConfigurableRequestBodyBytes = int64(8 << 20)
	defaultMaxConcurrent            = 4
	// The default budget covers one full anonymous-profile replacement and
	// replay of a two-exchange catalog read, including first-use registration.
	defaultRequestBudget            = 8
	defaultPersonWorksRequestBudget = 10
	maxRedirects                    = 10
)

type requestPolicyKey struct{}
type requestBudgetKey struct{}

type requestPolicy struct {
	noRedirect bool
	signed     bool
}

// newDefaultTransport uses the standard library and keeps the connection pool
// deliberately small for low-resource devices. It does not start background
// work until a request is made.
func newDefaultTransport() *http.Client {
	dialer := &net.Dialer{
		Timeout:   dialTimeout,
		KeepAlive: 30 * time.Second,
	}

	pool := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           dialer.DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          8,
		MaxIdleConnsPerHost:   2,
		MaxConnsPerHost:       maxConnectionsPerHost,
		IdleConnTimeout:       idleConnectionTimeout,
		TLSHandshakeTimeout:   tlsHandshakeTimeout,
		ExpectContinueTimeout: time.Second,
	}

	return guardedHTTPClient(&http.Client{Transport: pool})
}

func guardedHTTPClient(source *http.Client) *http.Client {
	if source == nil {
		return newDefaultTransport()
	}
	clone := *source
	previous := clone.CheckRedirect
	clone.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if err := checkRedirect(req, via); err != nil {
			return err
		}
		if previous != nil {
			return previous(req, via)
		}
		return nil
	}
	return &clone
}

func checkRedirect(req *http.Request, via []*http.Request) error {
	if len(via) > 0 {
		if policy, ok := via[0].Context().Value(requestPolicyKey{}).(requestPolicy); ok {
			if policy.noRedirect {
				return errNoRedirect
			}
			if policy.signed {
				return errSignedRedirect
			}
		}
		// Redirects are only safe by default for explicitly read-only methods.
		// Do not maintain a blacklist: extension methods may have side effects.
		if via[0].Method != "" && via[0].Method != http.MethodGet && via[0].Method != http.MethodHead {
			return errUnsafeMethodRedirect
		}
		if !sameOrigin(req.URL, via[0].URL) {
			return errCrossOriginRedirect
		}
	}
	if len(via) >= maxRedirects {
		return errTooManyRedirects
	}
	if budget, ok := req.Context().Value(requestBudgetKey{}).(*requestBudget); ok && budget != nil {
		if err := budget.consume(); err != nil {
			return err
		}
	}
	return nil
}

func sameOrigin(a, b *url.URL) bool {
	if a == nil || b == nil || !strings.EqualFold(a.Scheme, b.Scheme) {
		return false
	}
	return strings.EqualFold(a.Hostname(), b.Hostname()) && effectivePort(a) == effectivePort(b)
}

func effectivePort(u *url.URL) string {
	if port := u.Port(); port != "" {
		return port
	}
	switch strings.ToLower(u.Scheme) {
	case "http":
		return "80"
	case "https":
		return "443"
	default:
		return ""
	}
}
