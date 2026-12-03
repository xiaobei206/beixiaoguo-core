package core

import (
	"net"
	"net/http"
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

	return &http.Client{Transport: pool}
}
