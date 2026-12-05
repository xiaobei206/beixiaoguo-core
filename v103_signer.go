package core

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"

	"github.com/xiaobei206/beixiaoguo-core/internal/v103sign"
)

// V103Signer dispatches allowlisted requests to their endpoint-specific legacy,
// mobile sign_v3, or playback V5 signature family. The request origin and escaped
// path are always retained; the legacy reference host is used only for Medusa.
type V103Signer struct {
	v5Mu     sync.Mutex
	v5Signer *v103sign.PlaybackV5Signer
}

// NewV103Signer creates a signer whose V5 nonce/start time are stable for the
// lifetime of the owning Core client. Reuse one instance; do not make one per request.
func NewV103Signer() *V103Signer {
	return &V103Signer{}
}

func (s *V103Signer) playbackV5Signer(nowMillis int64) *v103sign.PlaybackV5Signer {
	s.v5Mu.Lock()
	defer s.v5Mu.Unlock()
	if s.v5Signer == nil {
		s.v5Signer = v103sign.NewPlaybackV5Signer(nowMillis)
	}
	return s.v5Signer
}

// Sign signs one allowlisted adapter request without performing network I/O.
// Legacy catalog paths require final ts/_rticket placeholders; V5 paths require
// exactly one _rticket placeholder and intentionally do not carry a ts query.
func (s *V103Signer) Sign(ctx context.Context, input SigningInput) (Signature, error) {
	if s == nil {
		return Signature{}, errors.New("v1.0.3 signer is nil")
	}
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

	var query string
	var upstreamHeaders map[string]string
	switch {
	case input.Method == http.MethodGet && u.Path == v103PlaybackVideoTabPath:
		pairs, nowMillis, err := splitV103PlaybackQuery(u.RawQuery)
		if err != nil {
			return Signature{}, err
		}
		if len(input.Body) != 0 {
			return Signature{}, errors.New("video_tab GET must not transmit a body")
		}
		// A non-nil empty signing body is the observed video_tab contract.
		query, upstreamHeaders, err = s.playbackV5Signer(nowMillis).Sign(pairs, nowMillis, []byte{}, nil)
		if err != nil {
			return Signature{}, err
		}

	case input.Method == http.MethodGet && isV103CatalogGETPath(u.Path):
		if len(input.Body) != 0 {
			return Signature{}, errors.New("catalog GET signing input must not contain a body")
		}
		if u.Path == v103RankCellsPath && v103RawQueryHasPair(u.RawQuery, "cell_id", v103ShortRankCell) &&
			!v103RawQueryHasKey(u.RawQuery, "ts") {
			// ShortRank shares cell/change with classic rank rows but uses V5.
			pairs, nowMillis, err := splitV103PlaybackQuery(u.RawQuery)
			if err != nil {
				return Signature{}, err
			}
			query, upstreamHeaders, err = s.playbackV5Signer(nowMillis).Sign(pairs, nowMillis, nil, nil)
			if err != nil {
				return Signature{}, err
			}
			break
		}
		pairs, ticketMillis, err := splitV103SigningQuery(u.RawQuery)
		if err != nil {
			return Signature{}, err
		}
		if u.Path == v103SearchSuggestPath {
			// Search Suggest is the one catalog GET using the dedicated mobile sign_v3 family.
			query, upstreamHeaders, err = v103sign.SignRequestV3(
				u.Scheme+"://"+u.Host+u.EscapedPath(), pairs, ticketMillis, input.Profile.DeviceID, v103VersionName, nil, nil,
			)
			if err != nil {
				return Signature{}, fmt.Errorf("v1.0.3 search-suggest signing failed: %w", err)
			}
			break
		}
		query, upstreamHeaders, err = v103sign.SignLegacyRequest(
			u.EscapedPath(), pairs, ticketMillis, input.Profile.DeviceID, v103VersionName, nil, nil,
		)
		if err != nil {
			return Signature{}, fmt.Errorf("v1.0.3 legacy catalog GET signing failed: %w", err)
		}

	case input.Method == http.MethodPost && (u.Path == v103SeriesPath || u.Path == v103SeriesBatchPath):
		body := append([]byte{}, input.Body...)
		if v103RawQueryHasKey(u.RawQuery, "ts") {
			// A ts-bearing request is the narrowly allowlisted legacy POST escape hatch.
			pairs, ticketMillis, err := splitV103SigningQuery(u.RawQuery)
			if err != nil {
				return Signature{}, err
			}
			query, upstreamHeaders, err = v103sign.SignLegacyRequest(
				u.EscapedPath(), pairs, ticketMillis, input.Profile.DeviceID, v103VersionName, body, nil,
			)
			if err != nil {
				return Signature{}, fmt.Errorf("v1.0.7 legacy series POST signing failed: %w", err)
			}
		} else {
			// The primary detail and batch endpoints use the 7.4.3.32 Mobile V5 profile.
			pairs, nowMillis, err := splitV103PlaybackQuery(u.RawQuery)
			if err != nil {
				return Signature{}, err
			}
			query, upstreamHeaders, err = s.playbackV5Signer(nowMillis).Sign(pairs, nowMillis, body, nil)
			if err != nil {
				return Signature{}, fmt.Errorf("v1.0.7 series V5 signing failed: %w", err)
			}
		}

	case input.Method == http.MethodPost && (u.Path == v103AlbumPath || isV103PersonWorksPath(u.Path) || u.Path == v103ShortFilterPath):
		pairs, ticketMillis, err := splitV103SigningQuery(u.RawQuery)
		if err != nil {
			return Signature{}, err
		}
		body := append([]byte{}, input.Body...)
		query, upstreamHeaders, err = v103sign.SignLegacyRequest(
			u.EscapedPath(), pairs, ticketMillis, input.Profile.DeviceID, v103VersionName, body, nil,
		)
		if err != nil {
			return Signature{}, fmt.Errorf("v1.0.7 legacy catalog POST signing failed: %w", err)
		}

	case input.Method == http.MethodPost && (u.Path == v103PlaybackSinglePath || u.Path == v103PlaybackMultiPath || u.Path == v103PlaybackDynamicPath || isV103DanmakuPath(u.Path)):
		pairs, nowMillis, err := splitV103PlaybackQuery(u.RawQuery)
		if err != nil {
			return Signature{}, err
		}
		var body []byte
		if input.Body != nil {
			body = append([]byte{}, input.Body...)
		}
		query, upstreamHeaders, err = s.playbackV5Signer(nowMillis).Sign(pairs, nowMillis, body, nil)
		if err != nil {
			return Signature{}, err
		}

	default:
		return Signature{}, errors.New("v1.0.3 signer does not support this method and path")
	}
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

const (
	v103SeriesBatchPath      = "/novel/player/multi_video_detail/player/v1"
	v103AlbumPath            = "/novel/player/album_detail/v1/"
	v103PlaybackSinglePath   = "/novel/player/video_model/v1/"
	v103PlaybackMultiPath    = "/novel/player/multi_video_model/v1/"
	v103PlaybackVideoTabPath = "/reading/bookapi/video_tab/video_model/v1/"
)

// splitV103PlaybackQuery preserves all query fields and their order. V5 owns
// the selected _rticket value and writes it back into its original parameter slot.
func v103RawQueryHasPair(raw, key, value string) bool {
	matches := 0
	for _, part := range strings.Split(raw, "&") {
		name, encoded, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		decodedName, nameErr := url.QueryUnescape(name)
		decodedValue, valueErr := url.QueryUnescape(encoded)
		if nameErr == nil && valueErr == nil && decodedName == key && decodedValue == value {
			matches++
		}
	}
	return matches == 1
}

func v103RawQueryHasKey(raw, key string) bool {
	for _, part := range strings.Split(raw, "&") {
		name, _, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		decodedName, err := url.QueryUnescape(name)
		if err == nil && decodedName == key {
			return true
		}
	}
	return false
}

// splitV103PlaybackQuery preserves all query fields and their order. V5 owns
// the selected _rticket value and writes it back into its original parameter slot.
func splitV103PlaybackQuery(raw string) ([][2]string, int64, error) {
	parts := strings.Split(raw, "&")
	if len(parts) < 2 {
		return nil, 0, errors.New("playback V5 query is missing its ticket")
	}
	pairs := make([][2]string, 0, len(parts))
	ticket := int64(0)
	ticketCount := 0
	for _, part := range parts {
		key, value, ok := strings.Cut(part, "=")
		if !ok {
			return nil, 0, errors.New("playback V5 query contains an invalid component")
		}
		decodedKey, err := url.QueryUnescape(key)
		if err != nil {
			return nil, 0, errors.New("playback V5 query contains an invalid key")
		}
		decodedValue, err := url.QueryUnescape(value)
		if err != nil {
			return nil, 0, errors.New("playback V5 query contains an invalid value")
		}
		if decodedKey == "ts" {
			return nil, 0, errors.New("playback V5 query must not contain ts")
		}
		if decodedKey == "_rticket" {
			ticketCount++
			ticket, err = strconv.ParseInt(decodedValue, 10, 64)
			if err != nil || ticket <= 0 {
				return nil, 0, errors.New("playback V5 query has an invalid _rticket")
			}
		}
		pairs = append(pairs, [2]string{decodedKey, decodedValue})
	}
	if ticketCount != 1 {
		return nil, 0, errors.New("playback V5 query must contain exactly one _rticket")
	}
	return pairs, ticket, nil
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

// isV103CatalogGETPath is an explicit allowlist. A path is not signable merely
// because it belongs to the same host or shares the same query shape.
func isV103CatalogGETPath(path string) bool {
	switch path {
	case v103SearchPath, v103SearchSuggestPath, v103SearchCuePath, v103SearchPlanPath, v103RankCellsPath, v103DiscoverTabPath, v103SubscribeListPath, v103CategoryFrontPath, v103CategoryLandingPath, v103PersonProfilePath:
		return true
	default:
		return false
	}
}

// v103ShortFilterPath is served by the distribution API host using the same
// v1.0.3 body-signature family as other signed catalog POST endpoints.
const v103ShortFilterPath = "/reading/distribution/category/landpage/v1/"

func isV103PersonWorksPath(path string) bool {
	const prefix = "/novel/commentapi/user/profile/"
	const suffix = "/v1"
	if !strings.HasPrefix(path, prefix) || !strings.HasSuffix(path, suffix) {
		return false
	}
	userID := strings.TrimSuffix(strings.TrimPrefix(path, prefix), suffix)
	return validCatalogPersonID(userID)
}
