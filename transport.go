package core

import (
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Transport is the only network boundary used by Client. Implementations must
// honor req.Context() and be safe for concurrent use.
//
// *http.Client satisfies this interface and is suitable for tests and custom
// transports. Client supplies the request context and deadline.
type Transport interface {
	Do(req *http.Request) (*http.Response, error)
}

var errCrossOriginRedirect = errors.New("cross-origin redirect blocked")

const (
	defaultRequestTimeout = 15 * time.Second
	dialTimeout           = 5 * time.Second
	tlsHandshakeTimeout   = 5 * time.Second
	idleConnectionTimeout = 30 * time.Second
	maxConnectionsPerHost = 4
)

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

	return &http.Client{
		Transport:     pool,
		CheckRedirect: checkRedirect,
	}
}

// checkRedirect allows same-origin redirects but blocks a change in scheme,
// host, or effective port. Signed custom headers must never be forwarded to a
// different origin by the default client.
func checkRedirect(req *http.Request, via []*http.Request) error {
	if len(via) > 0 && !sameOrigin(req.URL, via[0].URL) {
		return errCrossOriginRedirect
	}
	// Preserve net/http's default maximum redirect count when using a custom
	// CheckRedirect callback.
	if len(via) >= 10 {
		return errors.New("stopped after 10 redirects")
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
