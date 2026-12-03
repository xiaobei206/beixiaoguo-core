package core

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/xiaobei206/beixiaoguo-core/internal/v103sign"
)

// V103Signer applies the v1.0.3 request-signature family to the currently
// implemented catalog endpoints. It accepts only the search GET and single
// series-detail POST. The request origin and escaped path are always retained;
// the reference's reading.snssdk.com host is used only inside Medusa's hash.
type V103Signer struct{}

// Sign signs an ordered v1.0.3 catalog request without performing network I/O.
// The incoming adapter URL must end in ts and _rticket candidates; the signer
// removes those candidates and chooses the accepted pair using the legacy
// 32-millisecond SM3 branch search.
func (V103Signer) Sign(ctx context.Context, input SigningInput) (Signature, error) {
	if ctx == nil {
		return Signature{}, errors.New("signing context is required")
	}
	if err := ctx.Err(); err != nil {
		return Signature{}, err
	}
	u, err := url.Parse(input.URL)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.Fragment != "" || u.Opaque != "" {
		return Signature{}, errors.New("v1.0.3 signer requires an absolute HTTPS URL")
	}
	if input.Profile.DeviceID == "" || strings.TrimSpace(input.Profile.DeviceID) != input.Profile.DeviceID ||
		len(input.Profile.DeviceID) > 128 || hasControlChars(input.Profile.DeviceID) {
		return Signature{}, errors.New("v1.0.3 signer requires a registered device ID")
	}

	switch {
	case input.Method == http.MethodGet && u.Path == v103SearchPath:
	case input.Method == http.MethodPost && u.Path == v103SeriesPath:
	default:
		return Signature{}, errors.New("v1.0.3 signer does not support this method and path")
	}
	pairs, ticketMillis, err := splitV103SigningQuery(u.RawQuery)
	if err != nil {
		return Signature{}, err
	}
	var body []byte
	if input.Method == http.MethodPost {
		body = append([]byte{}, input.Body...)
	} else if len(input.Body) != 0 {
		return Signature{}, errors.New("GET signing input must not contain a body")
	}

	query, upstreamHeaders := v103sign.SignRequest(
		u.EscapedPath(), pairs, ticketMillis, input.Profile.DeviceID, v103VersionName, body, nil,
	)
	u.RawQuery = query
	if err := ctx.Err(); err != nil {
		return Signature{}, err
	}

	// The adapter already sets stable transport/app headers and the matching
	// x-ss-stub. Keep only non-empty signature headers to avoid duplicate values
	// and to comply with Core's rejection of empty header values.
	headers := make(http.Header)
	for name, value := range upstreamHeaders {
		switch strings.ToLower(name) {
		case "accept", "content-type", "x-ss-stub", "x-xs-from-web", "x-vc-bdturing-sdk-version":
			continue
		}
		if strings.TrimSpace(value) == "" {
			continue
		}
		headers.Set(name, value)
	}
	if headers.Get("x-gorgon") == "" || headers.Get("x-helios") == "" || headers.Get("x-medusa") == "" ||
		headers.Get("x-khronos") == "" || headers.Get("x-ladon") == "" || headers.Get("x-argus") == "" {
		return Signature{}, fmt.Errorf("v1.0.3 signer did not produce the required signature family")
	}
	return Signature{URL: u.String(), Headers: headers}, nil
}

// splitV103SigningQuery removes the adapter's timestamp candidates while
// retaining every preceding field and its order. The legacy signer must be
// the only component that selects and appends ts/_rticket.
func splitV103SigningQuery(raw string) ([][2]string, int64, error) {
	parts := strings.Split(raw, "&")
	if len(parts) < 2 {
		return nil, 0, errors.New("v1.0.3 signing query is missing timestamp candidates")
	}
	decodePair := func(part string) (string, string, error) {
		key, value, ok := strings.Cut(part, "=")
		if !ok {
			return "", "", errors.New("v1.0.3 signing query contains an invalid component")
		}
		decodedKey, err := url.QueryUnescape(key)
		if err != nil {
			return "", "", errors.New("v1.0.3 signing query contains an invalid key")
		}
		decodedValue, err := url.QueryUnescape(value)
		if err != nil {
			return "", "", errors.New("v1.0.3 signing query contains an invalid value")
		}
		return decodedKey, decodedValue, nil
	}
	tsKey, tsValue, err := decodePair(parts[len(parts)-2])
	if err != nil || tsKey != "ts" {
		return nil, 0, errors.New("v1.0.3 signing query must end in ts then _rticket")
	}
	ticketKey, ticketValue, err := decodePair(parts[len(parts)-1])
	if err != nil || ticketKey != "_rticket" {
		return nil, 0, errors.New("v1.0.3 signing query must end in ts then _rticket")
	}
	ts, tsErr := strconv.ParseInt(tsValue, 10, 64)
	ticket, ticketErr := strconv.ParseInt(ticketValue, 10, 64)
	if tsErr != nil || ticketErr != nil || ts <= 0 || ticket <= 0 || ticket/1000 != ts {
		return nil, 0, errors.New("v1.0.3 signing query has inconsistent timestamps")
	}
	pairs := make([][2]string, 0, len(parts)-2)
	for _, part := range parts[:len(parts)-2] {
		key, value, err := decodePair(part)
		if err != nil {
			return nil, 0, err
		}
		if key == "ts" || key == "_rticket" {
			return nil, 0, errors.New("v1.0.3 signing query contains duplicate timestamp fields")
		}
		pairs = append(pairs, [2]string{key, value})
	}
	return pairs, ticket, nil
}
