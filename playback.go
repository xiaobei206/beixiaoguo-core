package core

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/xiaobei206/beixiaoguo-core/internal/v103media"
)

const (
	maxPlaybackProfileResets = 1
	// A shared-profile recovery reserves one complete bounded playback pass
	// plus the staged registration request. If this cannot fit, keep the old
	// profile and return the original playback failure without partial reset.
	minimumPlaybackRecoveryRequestBudget = 22
	defaultPlaybackRequestBudget         = 43
	maxPlaybackRequestBudget             = 64
)

// PlaybackRoute identifies one protocol family in the v1.0.3 compatibility order.
type PlaybackRoute string

const (
	PlaybackRouteSingleV5 PlaybackRoute = "single_v5"
	PlaybackRouteMultiV5  PlaybackRoute = "multi_v5"
	PlaybackRouteVideoTab PlaybackRoute = "video_tab"
	PlaybackRouteLegacy   PlaybackRoute = "legacy"

	playbackRouteDynamicV5      PlaybackRoute = "dynamic_v5"
	playbackRouteNoSceneMultiV5 PlaybackRoute = "no_scene_multi_v5"
)

var playbackRouteOrder = [...]PlaybackRoute{
	PlaybackRouteVideoTab,
	PlaybackRouteSingleV5,
	playbackRouteDynamicV5,
	PlaybackRouteMultiV5,
	playbackRouteNoSceneMultiV5,
	PlaybackRouteLegacy,
}

// PlaybackSigningMode prevents Legacy signing from being accidentally routed
// through the V5 Signer. Pre-signed requests are still sent through Client's
// bounded, redirect-disabled transport.
type PlaybackSigningMode uint8

const (
	PlaybackSigningUnspecified PlaybackSigningMode = iota
	PlaybackSigningV5
	PlaybackSigningPreSigned
)

// PlaybackRequest is a pure adapter result. Build methods must not perform I/O.
// For PreSigned, the adapter must have applied the route's own signing family.
type PlaybackRequest struct {
	Request *http.Request
	Signing PlaybackSigningMode
	// OverrideSigningBody supplies signer input independently of the transmitted
	// body. video_tab requires a non-nil empty slice while sending a bodyless GET.
	SigningBody         []byte
	OverrideSigningBody bool
}

// String omits the request URL, headers and body because they may contain signed data.
func (r PlaybackRequest) String() string {
	method := ""
	if r.Request != nil {
		method = r.Request.Method
	}
	return fmt.Sprintf("PlaybackRequest{method:%q signing:%d request:[REDACTED]}", method, r.Signing)
}

// GoString keeps %#v formatting redacted as well.
func (r PlaybackRequest) GoString() string { return r.String() }

// PlaybackProtocol supplies endpoint-specific request construction and parsing.
// V5 routes use Client.Signer; Legacy and fallback_api requests are expected to
// be explicitly pre-signed by the adapter. No adapter method may perform I/O.
type PlaybackProtocol interface {
	// MaxRouteAttempts returns zero when a route does not apply to this request;
	// otherwise it returns one or two bounded attempts. Larger values are rejected.
	MaxRouteAttempts(route PlaybackRoute) int
	BuildPlaybackRequest(route PlaybackRoute, episodeID string, attempt int, profile DeviceProfile, now time.Time) (PlaybackRequest, error)
	ParsePlaybackResponse(route PlaybackRoute, statusCode int, body []byte, episodeID string) (PlaybackCandidate, error)
	BuildFallbackRequest(route PlaybackRoute, fallbackURL string, profile DeviceProfile, now time.Time) (PlaybackRequest, error)
	ParseFallbackResponse(route PlaybackRoute, statusCode int, body []byte, episodeID string) (PlaybackCandidate, error)
	// IsRouteUnavailable must return true only when protocol evidence says this
	// route is unsupported for the current request. HTTP 404/405 alone is not proof.
	IsRouteUnavailable(route PlaybackRoute, statusCode int) bool
	// IsFallbackVariantUnavailable has the same evidence requirement for a
	// fallback_api codec variant; route-level evidence must not be reused here.
	IsFallbackVariantUnavailable(statusCode int) bool
}

// PlaybackKeyMaterial is opaque wrapped DRM material. It is intentionally not
// serializable and its default string representation is always redacted.
type PlaybackKeyMaterial struct {
	encoded string
}

// NewPlaybackKeyMaterial validates and takes a copy of a base64-encoded wrapped
// key envelope. It does not unwrap or claim that the envelope can decrypt media.
func NewPlaybackKeyMaterial(encoded string) (PlaybackKeyMaterial, error) {
	normalized := strings.TrimSpace(encoded)
	if normalized == "" || len(normalized) > 24*1024 {
		return PlaybackKeyMaterial{}, errors.New("invalid playback key material")
	}
	decoded, err := base64.StdEncoding.DecodeString(normalized)
	// Match openhongguo/lvguo-core playback compatibility: accept standard
	// Base64 both with and without padding. Do not repair malformed padded input.
	if err != nil && !strings.Contains(normalized, "=") {
		decoded, err = base64.RawStdEncoding.DecodeString(normalized)
	}
	if err != nil || len(decoded) < 4 || len(decoded) > 16*1024 {
		return PlaybackKeyMaterial{}, errors.New("invalid playback key material")
	}
	return PlaybackKeyMaterial{encoded: strings.Clone(normalized)}, nil
}

// IsZero reports whether the envelope is absent.
func (k PlaybackKeyMaterial) IsZero() bool {
	return k.encoded == ""
}

// Encoded returns the wrapped envelope for an explicitly authorized DRM adapter.
// The caller owns the returned string and must not log, persist or expose it.
func (k PlaybackKeyMaterial) Encoded() string {
	return strings.Clone(k.encoded)
}

// String redacts the wrapped envelope in ordinary formatting.
func (PlaybackKeyMaterial) String() string { return "[REDACTED]" }

// GoString redacts the wrapped envelope in Go-syntax formatting.
func (PlaybackKeyMaterial) GoString() string { return "PlaybackKeyMaterial([REDACTED])" }

// PlaybackStreamCandidate is one representation parsed from a single coherent
// protocol response. KeyMaterial belongs only to this stream.
type PlaybackStreamCandidate struct {
	Definition  string              `json:"definition,omitempty"`
	Quality     string              `json:"quality,omitempty"`
	Codec       string              `json:"codec,omitempty"`
	Width       int                 `json:"width,omitempty"`
	Height      int                 `json:"height,omitempty"`
	Bitrate     int64               `json:"bitrate,omitempty"`
	Size        int64               `json:"size,omitempty"`
	URL         string              `json:"url,omitempty"`
	BackupURL   string              `json:"backup_url,omitempty"`
	HLS         bool                `json:"hls,omitempty"`
	DASH        bool                `json:"dash,omitempty"`
	Protected   bool                `json:"protected"`
	Encryption  string              `json:"encryption,omitempty"`
	KeyMaterial PlaybackKeyMaterial `json:"-"`
}

// String omits media URLs and wrapped keys to make accidental formatting safe.
func (s PlaybackStreamCandidate) String() string {
	return fmt.Sprintf("PlaybackStreamCandidate{definition:%q quality:%q codec:%q protected:%t url:[REDACTED] key:[REDACTED]}", s.Definition, s.Quality, s.Codec, s.Protected)
}
func (s PlaybackStreamCandidate) GoString() string { return s.String() }

// PlaybackCandidate is one unmerged response model. FallbackAPI is deliberately
// excluded from JSON and diagnostics because its query can contain signed data.
type PlaybackCandidate struct {
	EpisodeID       string                    `json:"episode_id,omitempty"`
	VideoID         string                    `json:"video_id,omitempty"`
	MediaType       string                    `json:"media_type,omitempty"`
	DurationSeconds int                       `json:"duration_seconds,omitempty"`
	ExpiresAt       int64                     `json:"expires_at,omitempty"`
	AudioURL        string                    `json:"audio_url,omitempty"`
	FallbackAPI     string                    `json:"-"`
	Streams         []PlaybackStreamCandidate `json:"streams,omitempty"`
}

// String redacts the fallback API and all stream URLs.
func (c PlaybackCandidate) String() string {
	return fmt.Sprintf("PlaybackCandidate{streams:%d fallback_api:[REDACTED]}", len(c.Streams))
}
func (c PlaybackCandidate) GoString() string { return c.String() }

// PlaybackStream is a safe platform-neutral stream model. Wrapped key material
// is held privately and omitted from JSON serialization.
type PlaybackStream struct {
	Definition string `json:"definition,omitempty"`
	Quality    string `json:"quality,omitempty"`
	Codec      string `json:"codec,omitempty"`
	Width      int    `json:"width,omitempty"`
	Height     int    `json:"height,omitempty"`
	Bitrate    int64  `json:"bitrate,omitempty"`
	Size       int64  `json:"size,omitempty"`
	URL        string `json:"url,omitempty"`
	BackupURL  string `json:"backup_url,omitempty"`
	HLS        bool   `json:"hls,omitempty"`
	DASH       bool   `json:"dash,omitempty"`
	Protected  bool   `json:"protected"`
	Encryption string `json:"encryption,omitempty"`

	keyMaterial PlaybackKeyMaterial
}

// String omits signed media URLs and wrapped keys from default log formatting.
func (s PlaybackStream) String() string {
	return fmt.Sprintf("PlaybackStream{definition:%q quality:%q codec:%q protected:%t url:[REDACTED] key:[REDACTED]}", s.Definition, s.Quality, s.Codec, s.Protected)
}
func (s PlaybackStream) GoString() string { return s.String() }

// Playback is a validated, unmerged model from exactly one protocol response.
// It intentionally has no ambiguous package-level Protected boolean.
type Playback struct {
	EpisodeID       string           `json:"episode_id"`
	VideoID         string           `json:"video_id,omitempty"`
	MediaType       string           `json:"media_type,omitempty"`
	DurationSeconds int              `json:"duration_seconds,omitempty"`
	ExpiresAt       int64            `json:"expires_at,omitempty"`
	AudioURL        string           `json:"audio_url,omitempty"`
	Streams         []PlaybackStream `json:"streams"`
}

// String omits all media URLs and wrapped keys from default log formatting.
func (p Playback) String() string {
	return fmt.Sprintf("Playback{episode_id:%q streams:%d protected:%t}", p.EpisodeID, len(p.Streams), p.ContainsProtectedStreams())
}
func (p Playback) GoString() string { return p.String() }

// ContainsProtectedStreams is true when at least one stream is protected.
func (p Playback) ContainsProtectedStreams() bool {
	for _, stream := range p.Streams {
		if stream.Protected {
			return true
		}
	}
	return false
}

// AllStreamsProtected is true only for a non-empty model where every stream is protected.
func (p Playback) AllStreamsProtected() bool {
	if len(p.Streams) == 0 {
		return false
	}
	for _, stream := range p.Streams {
		if !stream.Protected {
			return false
		}
	}
	return true
}

// PlaybackCapabilities contains codec names the caller has confirmed the device
// can decode. An empty SupportedCodecs list means capability information is unknown.
type PlaybackCapabilities struct {
	SupportedCodecs []string
	PreferredCodecs []string
}

// PlaybackOptions controls quality selection without importing platform types.
type PlaybackOptions struct {
	Quality      string
	Capabilities PlaybackCapabilities
}

// PlaybackSelection is the chosen representation. KeyMaterial is available only
// through the explicit method and remains associated with this exact stream.
type PlaybackSelection struct {
	Stream PlaybackStream
}

// KeyMaterial returns this selected stream's wrapped key envelope, if protected.
func (s PlaybackSelection) KeyMaterial() (PlaybackKeyMaterial, bool) {
	if !s.Stream.Protected || s.Stream.keyMaterial.IsZero() {
		return PlaybackKeyMaterial{}, false
	}
	return s.Stream.keyMaterial, true
}

// PlaybackDerivedKey is the content key derived from one selected stream's
// wrapped Spade envelope. The key is private and formatting is always redacted;
// callers must explicitly request Hex when passing it to a DRM-capable player.
type PlaybackDerivedKey struct {
	hex     string
	version string
}

// Hex returns the derived AES key as lowercase hexadecimal.
func (k PlaybackDerivedKey) Hex() string { return strings.Clone(k.hex) }

// Version returns the stream scheme marker associated with the derived key.
func (k PlaybackDerivedKey) Version() string { return strings.Clone(k.version) }

func (PlaybackDerivedKey) String() string   { return "PlaybackDerivedKey([REDACTED])" }
func (PlaybackDerivedKey) GoString() string { return "PlaybackDerivedKey([REDACTED])" }

// DeriveContentKey derives the per-stream content key for this selection.
// A clear stream has no Spade envelope and returns an error.
func (s PlaybackSelection) DeriveContentKey() (PlaybackDerivedKey, error) {
	material, ok := s.KeyMaterial()
	if !ok {
		return PlaybackDerivedKey{}, errors.New("selected stream has no protected key material")
	}
	derived, err := v103media.DeriveSpade(material.Encoded())
	if err != nil {
		return PlaybackDerivedKey{}, err
	}
	return PlaybackDerivedKey{hex: derived.Hex, version: derived.Version}, nil
}

// PlaybackFailureKind is safe diagnostic classification, not a raw server error.
type PlaybackFailureKind string

const (
	PlaybackFailureNone               PlaybackFailureKind = ""
	PlaybackFailureCanceled           PlaybackFailureKind = "canceled"
	PlaybackFailureTimeout            PlaybackFailureKind = "timeout"
	PlaybackFailureAuthentication     PlaybackFailureKind = "authentication"
	PlaybackFailureSignature          PlaybackFailureKind = "signature"
	PlaybackFailureRateLimited        PlaybackFailureKind = "rate_limited"
	PlaybackFailureServer             PlaybackFailureKind = "server"
	PlaybackFailureRouteUnavailable   PlaybackFailureKind = "route_unavailable"
	PlaybackFailureEmptyResponse      PlaybackFailureKind = "empty_response"
	PlaybackFailureInvalidResponse    PlaybackFailureKind = "invalid_response"
	PlaybackFailureNoCompatibleStream PlaybackFailureKind = "no_compatible_stream"
	PlaybackFailureDeviceRejected     PlaybackFailureKind = "device_rejected"
	PlaybackFailureDevicePrecondition PlaybackFailureKind = "device_precondition"
	PlaybackFailureRequestBudget      PlaybackFailureKind = "request_budget"
	PlaybackFailureConcurrencyLimit   PlaybackFailureKind = "concurrency_limit"
	PlaybackFailureResponseTooLarge   PlaybackFailureKind = "response_too_large"
	PlaybackFailureTransport          PlaybackFailureKind = "transport"
	PlaybackFailureHTTPStatus         PlaybackFailureKind = "http_status"
	PlaybackFailureProtocol           PlaybackFailureKind = "protocol"
)

// PlaybackProtocolError allows a protocol parser to classify a documented
// business-level response without leaking its raw message into diagnostics.
type PlaybackProtocolError struct {
	kind  PlaybackFailureKind
	cause error
}

// NewPlaybackProtocolError creates a typed, redacted protocol failure.
func NewPlaybackProtocolError(kind PlaybackFailureKind, cause error) error {
	switch kind {
	case PlaybackFailureAuthentication, PlaybackFailureDeviceRejected, PlaybackFailureDevicePrecondition,
		PlaybackFailureSignature, PlaybackFailureRateLimited, PlaybackFailureServer,
		PlaybackFailureInvalidResponse, PlaybackFailureEmptyResponse,
		PlaybackFailureRouteUnavailable, PlaybackFailureNoCompatibleStream:
		return &PlaybackProtocolError{kind: kind, cause: cause}
	default:
		return &PlaybackProtocolError{kind: PlaybackFailureProtocol, cause: cause}
	}
}

func (e *PlaybackProtocolError) Error() string {
	if e == nil {
		return "playback protocol error"
	}
	return "playback protocol error: " + string(e.kind)
}

func (e *PlaybackProtocolError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.cause
}

// PlaybackAttempt is a redacted record of one route or fallback variant.
type PlaybackAttempt struct {
	Route      PlaybackRoute
	Attempt    int
	Stage      string
	Failure    PlaybackFailureKind
	HTTPStatus int
	Fallback   bool
	Variant    int
}

// PlaybackDiagnostics summarizes this resolution without URLs, signatures,
// device identifiers, credentials or KeyMaterial.
type PlaybackDiagnostics struct {
	Attempts           []PlaybackAttempt
	Requests           int
	RequestBudget      int
	FallbackUsed       bool
	SelectedRoute      PlaybackRoute
	SelectedDefinition string
	SelectedCodec      string
	CapabilitiesKnown  bool
}

// PlaybackResolution retains diagnostics on both success and failure.
type PlaybackResolution struct {
	Playback    *Playback
	Selection   PlaybackSelection
	Diagnostics PlaybackDiagnostics
}

type playbackRouteError struct {
	stage      string
	statusCode int
	err        error
}

func (e *playbackRouteError) Error() string {
	if e == nil || e.err == nil {
		return "playback route failed"
	}
	return e.err.Error()
}

func (e *playbackRouteError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.err
}

var playbackFallbackVariants = [...]string{
	"codec_type=1&force_codec=h264",
	"codec_type=1",
	"codec_type=3",
	"codec_type=0&force_codec=h264",
	"",
}

// ResolvePlayback executes the fixed v1.0.3 route order sequentially. All
// exchanges, including device activation and fallback_api variants, share one
// playback operation budget and the Client's concurrency/response limits.
func (c *Client) ResolvePlayback(ctx context.Context, episodeID string, options PlaybackOptions) (resolution PlaybackResolution, resolveErr error) {
	if c == nil || ctx == nil {
		return resolution, newCoreError(CodeInvalidArgument, "playback.resolve", errors.New("client and context are required"))
	}
	episodeID = strings.TrimSpace(episodeID)
	if episodeID == "" || len(episodeID) > 128 || hasControlChars(episodeID) {
		return resolution, newCoreError(CodeInvalidArgument, "playback.resolve", errors.New("episode ID is invalid"))
	}
	if c.playbackProtocol == nil {
		return resolution, newCoreError(CodeProtocolUnavailable, "playback.resolve", nil)
	}
	if err := validatePlaybackOptions(options); err != nil {
		return resolution, newCoreError(CodeInvalidArgument, "playback.resolve", err)
	}

	resolveErr = c.withClientOperation(ctx, "playback.resolve", func(operationCtx context.Context) error {
		budgeted, budget := c.withPlaybackRequestBudget(operationCtx)
		var operationErr error
		resolution, operationErr = c.resolvePlaybackBudgeted(budgeted, budget, episodeID, options)
		return operationErr
	})
	return resolution, resolveErr
}

// resolvePlaybackBudgeted runs at most one full shared-profile recovery after
// the pinned upstream rejects the anonymous device or an exhausted MiniReel
// identity rotation requires a shared-profile reset. Every pass and
// the replacement registration spend from the same operation budget.
func (c *Client) resolvePlaybackBudgeted(
	budgeted context.Context,
	budget *requestBudget,
	episodeID string,
	options PlaybackOptions,
) (resolution PlaybackResolution, resolveErr error) {
	budgetStart := budget.used.Load()
	var allAttempts []PlaybackAttempt
	fallbackUsed := false
	recoveryUsed := false

	for {
		expectedGeneration := c.playbackProfileGeneration.Load()
		pass, resetEligible, passErr := c.resolvePlaybackPassBudgeted(budgeted, budget, episodeID, options)
		allAttempts = append(allAttempts, pass.Diagnostics.Attempts...)
		fallbackUsed = fallbackUsed || pass.Diagnostics.FallbackUsed
		resolution = pass
		resolveErr = passErr

		eligible := isV103DeviceRejectedError(passErr) ||
			(resetEligible && (ErrorCodeOf(passErr) == CodeDeviceRejected || ErrorCodeOf(passErr) == CodeProtocol))
		if passErr == nil || !eligible || recoveryUsed {
			break
		}
		if err := budgeted.Err(); err != nil {
			resolveErr = contextError(err, "playback.resolve")
			break
		}
		remaining := budget.limit - budget.used.Load()
		if remaining < int64(minimumPlaybackRecoveryRequestBudget) {
			allAttempts = append(allAttempts, PlaybackAttempt{
				Stage: "profile_reset", Failure: PlaybackFailureRequestBudget,
			})
			resolveErr = passErr
			break
		}

		recoveryUsed = true
		_, _, replacementErr := c.replaceDeviceProfileIfGeneration(budgeted, expectedGeneration)
		if replacementErr != nil {
			kind := classifyPlaybackFailure(budgeted, replacementErr, "profile_reset", 0, c.playbackProtocol, PlaybackRouteVideoTab)
			allAttempts = append(allAttempts, PlaybackAttempt{Stage: "profile_reset", Failure: kind})
			if playbackIdentityRefreshFatal(replacementErr) || budgeted.Err() != nil {
				resolveErr = playbackPublicError(kind, "playback.profile_reset", replacementErr)
			} else {
				// Do not hide the original playback failure when staged registration
				// or atomic persistence fails; the previous profile remains intact.
				resolveErr = passErr
			}
			break
		}
		allAttempts = append(allAttempts, PlaybackAttempt{Stage: "profile_reset"})
		if c.playbackProfileGeneration.Load() == expectedGeneration {
			// A retry without a newly committed or concurrently committed profile
			// would replay the same request identity and is therefore not useful.
			resolveErr = passErr
			break
		}
	}

	resolution.Diagnostics.Attempts = allAttempts
	resolution.Diagnostics.FallbackUsed = fallbackUsed
	resolution.Diagnostics.RequestBudget = int(budget.limit)
	used := budget.used.Load() - budgetStart
	if used < 0 {
		used = 0
	}
	if used > budget.limit {
		used = budget.limit
	}
	resolution.Diagnostics.Requests = int(used)
	return resolution, resolveErr
}

// resolvePlaybackPassBudgeted executes one route-resolution pass inside the
// parent Client operation and shared request budget.
func (c *Client) resolvePlaybackPassBudgeted(
	budgeted context.Context,
	budget *requestBudget,
	episodeID string,
	options PlaybackOptions,
) (resolution PlaybackResolution, resetEligible bool, resolveErr error) {
	budgetStart := budget.used.Load()
	resolution.Diagnostics.RequestBudget = int(budget.limit)
	resolution.Diagnostics.CapabilitiesKnown = len(options.Capabilities.SupportedCodecs) > 0
	defer func() {
		used := budget.used.Load() - budgetStart
		remaining := budget.limit - budgetStart
		if remaining < 0 {
			remaining = 0
		}
		if used > remaining {
			used = remaining
		}
		resolution.Diagnostics.Requests = int(used)
	}()
	// Protocol adapters are synchronous and do not receive a context. If one
	// finishes after caller cancellation or Client.Close, do not publish a
	// late successful playback result.
	defer func() {
		if ctxErr := budgeted.Err(); ctxErr != nil {
			resolveErr = contextError(ctxErr, "playback.resolve")
			resolution.Playback = nil
			resolution.Selection = PlaybackSelection{}
		}
	}()

	profile, err := c.ensureActiveDevice(budgeted)
	if err != nil {
		kind := classifyPlaybackFailure(budgeted, err, "device", 0, c.playbackProtocol, PlaybackRouteSingleV5)
		resolution.Diagnostics.Attempts = append(resolution.Diagnostics.Attempts, PlaybackAttempt{
			Route: PlaybackRouteSingleV5, Stage: "device", Failure: kind,
		})
		return resolution, false, playbackPreflightPublicError(kind, "playback.device", err)
	}

	// Keep the persisted catalog identity immutable. MiniReel receives a
	// request-local overlay with its own short-lived playback identity.
	catalogProfile := profile
	identityGeneration := uint64(0)
	identityRefreshed := false
	if c.playbackIdentityProvider != nil {
		identity, generation, identityErr := c.getPlaybackIdentity(budgeted, false)
		if identityErr == nil {
			profile = overlayPlaybackIdentity(catalogProfile, identity)
			identityGeneration = generation
		} else {
			kind := classifyPlaybackFailure(budgeted, identityErr, "identity", 0, c.playbackProtocol, PlaybackRouteVideoTab)
			resolution.Diagnostics.Attempts = append(resolution.Diagnostics.Attempts, PlaybackAttempt{
				Route: PlaybackRouteVideoTab, Stage: "identity", Failure: kind,
				HTTPStatus: playbackFailureHTTPStatus(identityErr),
			})
			if playbackIdentityRefreshFatal(identityErr) {
				return resolution, false, playbackPublicError(kind, "playback.identity", identityErr)
			}
		}
	}

	fallbackVariantsRemaining := len(playbackFallbackVariants)
	multiEndpointUnavailable := false
	lastRouteFailureKind := PlaybackFailureNone
	lastRouteRetryPerformed := false
	for _, route := range playbackRouteOrder {
		// MultiV5 and no-scene MultiV5 share an endpoint. Once the adapter has
		// positively classified that endpoint as absent, do not send a second
		// body variant to the same unavailable path.
		if route == playbackRouteNoSceneMultiV5 && multiEndpointUnavailable {
			continue
		}
		// Some protocol routes are specific to a content family. An adapter
		// returns zero attempts to skip a route that does not apply.
		if c.playbackProtocol.MaxRouteAttempts(route) == 0 {
			continue
		}
		// Recovery eligibility is scoped to this exact route. A successful
		// identity rotation on an earlier route does not authorize registering a
		// new shared profile after an unrelated route failure.
		identityRetryPerformed := false
		lastRouteRetryPerformed = false
		resetEligible = false
		// Another concurrent resolution may already have replaced the rejected
		// identity generation. Reuse that cache entry instead of rotating again.
		if identity, generation, ok := c.cachedPlaybackIdentity(); ok && generation > identityGeneration {
			profile = overlayPlaybackIdentity(catalogProfile, identity)
			identityGeneration = generation
		}
		candidate, routeAttempts, routeErr := c.resolvePlaybackRoute(budgeted, route, episodeID, profile)
		resolution.Diagnostics.Attempts = append(resolution.Diagnostics.Attempts, routeAttempts...)
		if routeErr != nil {
			kind := classifyPlaybackFailure(budgeted, routeErr, routeErr.stage, routeErr.statusCode, c.playbackProtocol, route)
			// MiniReel's playback identity is independent from the catalog profile.
			// Empty 2xx bodies and the explicit anonymous-limit code 110001 are
			// the only route failures that trigger one generation-aware refresh.
			if identityGeneration > 0 && !identityRefreshed &&
				!isV103DeviceRejectedError(routeErr) &&
				(kind == PlaybackFailureEmptyResponse || kind == PlaybackFailureDeviceRejected) {
				identityRefreshed = true
				refreshed, nextGeneration, refreshErr := c.getPlaybackIdentityAfterFailure(budgeted, identityGeneration)
				if refreshErr != nil {
					refreshKind := classifyPlaybackFailure(budgeted, refreshErr, "identity_refresh", 0, c.playbackProtocol, route)
					resolution.Diagnostics.Attempts = append(resolution.Diagnostics.Attempts, PlaybackAttempt{
						Route: route, Stage: "identity_refresh", Failure: refreshKind,
						HTTPStatus: playbackFailureHTTPStatus(refreshErr),
					})
					if playbackIdentityRefreshFatal(refreshErr) {
						return resolution, false, playbackPublicError(refreshKind, "playback.identity_refresh", refreshErr)
					}
				} else if nextGeneration > identityGeneration {
					profile = overlayPlaybackIdentity(catalogProfile, refreshed)
					identityGeneration = nextGeneration
					identityRetryPerformed = true
					lastRouteRetryPerformed = true
					resolution.Diagnostics.Attempts = append(resolution.Diagnostics.Attempts, PlaybackAttempt{
						Route: route, Stage: "identity_refresh",
					})
					retriedCandidate, retriedAttempts, retriedErr := c.resolvePlaybackRoute(budgeted, route, episodeID, profile)
					resolution.Diagnostics.Attempts = append(resolution.Diagnostics.Attempts, retriedAttempts...)
					candidate, routeErr = retriedCandidate, retriedErr
					if routeErr != nil {
						kind = classifyPlaybackFailure(budgeted, routeErr, routeErr.stage, routeErr.statusCode, c.playbackProtocol, route)
					}
				}
			}
		}
		if routeErr != nil {
			kind := classifyPlaybackFailure(budgeted, routeErr, routeErr.stage, routeErr.statusCode, c.playbackProtocol, route)
			lastRouteFailureKind = kind
			resetEligible = identityRetryPerformed && kind == PlaybackFailureDeviceRejected
			if route == PlaybackRouteMultiV5 && kind == PlaybackFailureRouteUnavailable {
				multiEndpointUnavailable = true
			}
			if candidate.FallbackAPI != "" && fallbackVariantsRemaining > 0 && playbackMayAdvance(kind) {
				resolution.Diagnostics.FallbackUsed = true
				fallbackPlayback, fallbackSelection, attempts, fallbackErr := c.resolvePlaybackFallback(
					budgeted, route, candidate.FallbackAPI, episodeID, profile, options,
					playbackFallbackVariants[:fallbackVariantsRemaining],
				)
				fallbackVariantsRemaining -= len(attempts)
				resolution.Diagnostics.Attempts = append(resolution.Diagnostics.Attempts, attempts...)
				if fallbackErr != nil {
					fallbackKind := classifyPlaybackFailure(budgeted, fallbackErr, "fallback_request", 0, c.playbackProtocol, route)
					if !playbackMayAdvance(fallbackKind) {
						return resolution, false, playbackPublicError(fallbackKind, "playback.fallback", fallbackErr)
					}
				} else if fallbackPlayback != nil {
					resolution.Playback = fallbackPlayback
					resolution.Selection = fallbackSelection
					resolution.Diagnostics.SelectedRoute = route
					resolution.Diagnostics.SelectedDefinition = fallbackSelection.Stream.Definition
					resolution.Diagnostics.SelectedCodec = fallbackSelection.Stream.Codec
					resolution.Diagnostics.Attempts = append(resolution.Diagnostics.Attempts, PlaybackAttempt{Route: route, Stage: "complete", Fallback: true})
					return resolution, false, nil
				}
			}
			if !playbackMayAdvance(kind) {
				return resolution, resetEligible, playbackPublicError(kind, "playback.route", routeErr)
			}
			continue
		}

		playback, buildErr := buildPlayback(candidate, episodeID, c.clock())
		var selection PlaybackSelection
		selectErr := buildErr
		if buildErr == nil {
			selection, selectErr = playback.Select(options)
		} else {
			resolution.Diagnostics.Attempts = append(resolution.Diagnostics.Attempts, PlaybackAttempt{
				Route: route, Stage: "validate", Failure: PlaybackFailureInvalidResponse,
			})
		}
		if selectErr == nil {
			resolution.Playback = playback
			resolution.Selection = selection
			resolution.Diagnostics.SelectedRoute = route
			resolution.Diagnostics.SelectedDefinition = selection.Stream.Definition
			resolution.Diagnostics.SelectedCodec = selection.Stream.Codec
			resolution.Diagnostics.Attempts = append(resolution.Diagnostics.Attempts, PlaybackAttempt{Route: route, Stage: "complete"})
			return resolution, false, nil
		}

		lastRouteFailureKind = PlaybackFailureNoCompatibleStream
		if candidate.FallbackAPI != "" && fallbackVariantsRemaining > 0 {
			resolution.Diagnostics.FallbackUsed = true
			fallbackPlayback, fallbackSelection, attempts, fallbackErr := c.resolvePlaybackFallback(
				budgeted, route, candidate.FallbackAPI, episodeID, profile, options,
				playbackFallbackVariants[:fallbackVariantsRemaining],
			)
			fallbackVariantsRemaining -= len(attempts)
			resolution.Diagnostics.Attempts = append(resolution.Diagnostics.Attempts, attempts...)
			if fallbackErr != nil {
				kind := classifyPlaybackFailure(budgeted, fallbackErr, "fallback_request", 0, c.playbackProtocol, route)
				if !playbackMayAdvance(kind) {
					return resolution, false, playbackPublicError(kind, "playback.fallback", fallbackErr)
				}
			} else if fallbackPlayback != nil {
				// A fallback model replaces the original candidate. Streams from
				// separate responses are never merged across key contexts.
				resolution.Playback = fallbackPlayback
				resolution.Selection = fallbackSelection
				resolution.Diagnostics.SelectedRoute = route
				resolution.Diagnostics.SelectedDefinition = fallbackSelection.Stream.Definition
				resolution.Diagnostics.SelectedCodec = fallbackSelection.Stream.Codec
				resolution.Diagnostics.Attempts = append(resolution.Diagnostics.Attempts, PlaybackAttempt{Route: route, Stage: "complete", Fallback: true})
				return resolution, false, nil
			}
		}

		resolution.Diagnostics.Attempts = append(resolution.Diagnostics.Attempts, PlaybackAttempt{
			Route: route, Stage: "select", Failure: PlaybackFailureNoCompatibleStream,
		})
	}

	resetEligible = lastRouteFailureKind == PlaybackFailureEmptyResponse && lastRouteRetryPerformed
	return resolution, resetEligible, newCoreError(CodeProtocol, "playback.resolve", errors.New("no route returned a usable playback stream"))
}

func playbackIdentityRefreshFatal(err error) bool {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	switch ErrorCodeOf(err) {
	case CodeCanceled, CodeTimeout, CodeRequestBudgetExceeded, CodeConcurrencyLimit,
		CodeResponseTooLarge, CodeSignerUnavailable, CodeSignatureInvalid, CodeRedirectRejected:
		return true
	default:
		return false
	}
}

func (c *Client) withPlaybackRequestBudget(ctx context.Context) (context.Context, *requestBudget) {
	if existing, ok := ctx.Value(requestBudgetKey{}).(*requestBudget); ok && existing != nil {
		return ctx, existing
	}
	budget := &requestBudget{limit: int64(c.playbackRequestBudget)}
	return context.WithValue(ctx, requestBudgetKey{}, budget), budget
}

func validatePlaybackOptions(options PlaybackOptions) error {
	if len(options.Quality) > 32 || hasControlChars(options.Quality) {
		return errors.New("requested quality is invalid")
	}
	if len(options.Capabilities.SupportedCodecs) > 32 || len(options.Capabilities.PreferredCodecs) > 16 {
		return errors.New("codec capability list exceeds its bound")
	}
	for _, codec := range append(append([]string(nil), options.Capabilities.SupportedCodecs...), options.Capabilities.PreferredCodecs...) {
		if codec == "" || len(codec) > 64 || hasControlChars(codec) {
			return errors.New("codec capability contains an invalid value")
		}
	}
	return nil
}

func (c *Client) resolvePlaybackRoute(ctx context.Context, route PlaybackRoute, episodeID string, profile DeviceProfile) (PlaybackCandidate, []PlaybackAttempt, *playbackRouteError) {
	declaredAttempts := c.playbackProtocol.MaxRouteAttempts(route)
	maxAttempts := declaredAttempts
	miniReelProfile := c.isPlaybackIdentityProfile(profile)
	if miniReelProfile && route != PlaybackRouteVideoTab && maxAttempts > 1 {
		maxAttempts = 1
	}
	validAttempts := false
	switch route {
	case PlaybackRouteSingleV5, PlaybackRouteMultiV5:
		validAttempts = declaredAttempts == 2 && (maxAttempts == 2 || miniReelProfile && maxAttempts == 1)
	case PlaybackRouteVideoTab:
		validAttempts = maxAttempts == 1 || maxAttempts == 2
	case playbackRouteDynamicV5, playbackRouteNoSceneMultiV5:
		validAttempts = declaredAttempts == 1 && maxAttempts == 1
	case PlaybackRouteLegacy:
		validAttempts = declaredAttempts == 1 && maxAttempts == 1
	}
	if !validAttempts {
		err := newCoreError(CodeProtocol, "playback.build", errors.New("route attempt limit must be one or two; legacy must be one"))
		return PlaybackCandidate{}, []PlaybackAttempt{{Route: route, Stage: "build", Failure: PlaybackFailureProtocol}}, &playbackRouteError{stage: "build", err: err}
	}
	attempts := make([]PlaybackAttempt, 0, maxAttempts)
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		request, err := c.playbackProtocol.BuildPlaybackRequest(route, episodeID, attempt, profile, c.clock())
		if err != nil {
			if request.Request != nil {
				guardRequestBodyClose(request.Request)
				closeRequestBody(request.Request)
			}
			routeErr := &playbackRouteError{stage: "build", err: newCoreError(CodeProtocol, "playback.build", err)}
			attempts = append(attempts, PlaybackAttempt{Route: route, Attempt: attempt, Stage: "build", Failure: PlaybackFailureProtocol})
			return PlaybackCandidate{}, attempts, routeErr
		}
		if route == PlaybackRouteVideoTab {
			if request.Request != nil && request.Request.Body != nil && request.Request.Body != http.NoBody {
				guardRequestBodyClose(request.Request)
				closeRequestBody(request.Request)
				routeErr := &playbackRouteError{stage: "build", err: newCoreError(CodeProtocol, "playback.build", errors.New("video_tab must send a bodyless GET"))}
				attempts = append(attempts, PlaybackAttempt{Route: route, Attempt: attempt, Stage: "build", Failure: PlaybackFailureProtocol})
				return PlaybackCandidate{}, attempts, routeErr
			}
			if !request.OverrideSigningBody || request.SigningBody == nil || len(request.SigningBody) != 0 {
				if request.Request != nil {
					guardRequestBodyClose(request.Request)
					closeRequestBody(request.Request)
				}
				routeErr := &playbackRouteError{stage: "build", err: newCoreError(CodeProtocol, "playback.build", errors.New("video_tab must sign a non-nil empty body while sending a bodyless GET"))}
				attempts = append(attempts, PlaybackAttempt{Route: route, Attempt: attempt, Stage: "build", Failure: PlaybackFailureProtocol})
				return PlaybackCandidate{}, attempts, routeErr
			}
		} else if request.OverrideSigningBody {
			if request.Request != nil {
				guardRequestBodyClose(request.Request)
				closeRequestBody(request.Request)
			}
			routeErr := &playbackRouteError{stage: "build", err: newCoreError(CodeProtocol, "playback.build", errors.New("signing body override is reserved for video_tab"))}
			attempts = append(attempts, PlaybackAttempt{Route: route, Attempt: attempt, Stage: "build", Failure: PlaybackFailureProtocol})
			return PlaybackCandidate{}, attempts, routeErr
		}
		response, body, requestErr := c.executePlaybackRequest(ctx, route, request, profile, false)
		if requestErr != nil {
			kind := classifyPlaybackFailure(ctx, requestErr, requestErr.stage, requestErr.statusCode, c.playbackProtocol, route)
			attempts = append(attempts, PlaybackAttempt{Route: route, Attempt: attempt, Stage: requestErr.stage, Failure: kind, HTTPStatus: requestErr.statusCode})
			return PlaybackCandidate{}, attempts, requestErr
		}
		if response.StatusCode < 200 || response.StatusCode >= 300 {
			kind := classifyPlaybackFailure(ctx, nil, "response", response.StatusCode, c.playbackProtocol, route)
			attempts = append(attempts, PlaybackAttempt{Route: route, Attempt: attempt, Stage: "response", Failure: kind, HTTPStatus: response.StatusCode})
			// video_tab has a known single host failover. It is only used for
			// empty data or a 404/405 explicitly identified as route-unavailable.
			if route == PlaybackRouteVideoTab && attempt < maxAttempts && kind == PlaybackFailureRouteUnavailable {
				continue
			}
			return PlaybackCandidate{}, attempts, &playbackRouteError{stage: "response", statusCode: response.StatusCode,
				err: newCoreError(CodeHTTPStatus, "playback.response", fmt.Errorf("playback route returned HTTP %d", response.StatusCode))}
		}
		if len(strings.TrimSpace(string(body))) == 0 {
			attempts = append(attempts, PlaybackAttempt{Route: route, Attempt: attempt, Stage: "response", Failure: PlaybackFailureEmptyResponse})
			if attempt < maxAttempts && route != PlaybackRouteLegacy {
				if route == PlaybackRouteSingleV5 || route == PlaybackRouteMultiV5 {
					if err := waitPlaybackRetry(ctx); err != nil {
						return PlaybackCandidate{}, attempts, &playbackRouteError{stage: "request", err: err}
					}
				}
				continue
			}
			return PlaybackCandidate{}, attempts, &playbackRouteError{stage: "response", err: NewPlaybackProtocolError(PlaybackFailureEmptyResponse, errors.New("playback route returned an empty response"))}
		}
		candidate, parseErr := c.playbackProtocol.ParsePlaybackResponse(route, response.StatusCode, body, episodeID)
		if parseErr != nil {
			kind := classifyPlaybackFailure(ctx, parseErr, "parse", response.StatusCode, c.playbackProtocol, route)
			attempts = append(attempts, PlaybackAttempt{Route: route, Attempt: attempt, Stage: "parse", Failure: kind})
			return candidate, attempts, &playbackRouteError{stage: "parse", err: parseErr}
		}
		attempts = append(attempts, PlaybackAttempt{Route: route, Attempt: attempt, Stage: "parsed"})
		return candidate, attempts, nil
	}
	return PlaybackCandidate{}, attempts, &playbackRouteError{stage: "response", err: errors.New("playback route attempts exhausted")}
}

func (c *Client) executePlaybackRequest(ctx context.Context, route PlaybackRoute, playbackRequest PlaybackRequest, profile DeviceProfile, fallback bool) (*http.Response, []byte, *playbackRouteError) {
	request := playbackRequest.Request
	if request == nil {
		return nil, nil, &playbackRouteError{stage: "build", err: newCoreError(CodeProtocol, "playback.build", errors.New("adapter returned no request"))}
	}
	guardRequestBodyClose(request)
	defer closeRequestBody(request)
	if request.Method == "" {
		return nil, nil, &playbackRouteError{stage: "build", err: newCoreError(CodeProtocol, "playback.build", errors.New("adapter returned an empty method"))}
	}
	if err := validateBuiltRequest(request, request.Method); err != nil {
		return nil, nil, &playbackRouteError{stage: "build", err: newCoreError(CodeProtocol, "playback.build", err)}
	}
	expectedMethod := playbackExpectedMethod(route)
	if fallback {
		if err := validateFallbackAPI(request.URL.String()); err != nil {
			return nil, nil, &playbackRouteError{stage: "build", err: newCoreError(CodeProtocol, "playback.fallback.url", err)}
		}
		expectedMethod = http.MethodGet
	}
	if expectedMethod != "" && request.Method != expectedMethod {
		return nil, nil, &playbackRouteError{stage: "build", err: newCoreError(CodeProtocol, "playback.build", errors.New("adapter returned the wrong method for this route"))}
	}
	expectedSigning := playbackExpectedSigning(route)
	if fallback && playbackRequest.Signing != PlaybackSigningPreSigned {
		return nil, nil, &playbackRouteError{stage: "build", err: newCoreError(CodeProtocol, "playback.build", errors.New("fallback request must preserve its protocol-supplied signature"))}
	}
	if !fallback && expectedSigning != PlaybackSigningUnspecified && playbackRequest.Signing != expectedSigning {
		return nil, nil, &playbackRouteError{stage: "build", err: newCoreError(CodeProtocol, "playback.build", errors.New("adapter returned the wrong signing family for this route"))}
	}
	if !fallback && route == PlaybackRouteLegacy && playbackRequest.Signing != PlaybackSigningPreSigned {
		return nil, nil, &playbackRouteError{stage: "build", err: newCoreError(CodeProtocol, "playback.build", errors.New("legacy route must provide its own signature family"))}
	}

	var response *http.Response
	var err error
	switch playbackRequest.Signing {
	case PlaybackSigningV5:
		if route == PlaybackRouteVideoTab && !fallback {
			response, err = c.doSignedWithSigningBody(ctx, request, profile, playbackRequest.SigningBody)
		} else {
			response, err = c.DoSigned(ctx, request, profile)
		}
	case PlaybackSigningPreSigned:
		response, err = c.doWithPolicy(ctx, request, requestPolicy{signed: true})
	default:
		err = newCoreError(CodeProtocol, "playback.sign", errors.New("adapter did not declare a signing mode"))
	}
	if err != nil {
		return nil, nil, &playbackRouteError{stage: "request", err: err}
	}
	if response == nil {
		return nil, nil, &playbackRouteError{stage: "response", err: newCoreError(CodeTransport, "playback.response", errors.New("transport returned no response"))}
	}
	if response.Body == nil {
		response.Body = http.NoBody
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		// Status classification must not depend on reading an untrusted error page.
		_ = response.Body.Close()
		return response, nil, nil
	}
	body, err := readAndCloseResponse(response)
	if err != nil {
		return nil, nil, &playbackRouteError{stage: "response_body", err: err}
	}
	return response, body, nil
}

func playbackExpectedSigning(route PlaybackRoute) PlaybackSigningMode {
	switch route {
	case PlaybackRouteSingleV5, PlaybackRouteMultiV5, PlaybackRouteVideoTab, playbackRouteDynamicV5, playbackRouteNoSceneMultiV5:
		return PlaybackSigningV5
	case PlaybackRouteLegacy:
		return PlaybackSigningPreSigned
	default:
		return PlaybackSigningUnspecified
	}
}

func playbackExpectedMethod(route PlaybackRoute) string {
	switch route {
	case PlaybackRouteSingleV5, PlaybackRouteMultiV5, PlaybackRouteLegacy, playbackRouteDynamicV5, playbackRouteNoSceneMultiV5:
		return http.MethodPost
	case PlaybackRouteVideoTab:
		return http.MethodGet
	default:
		return ""
	}
}

func (c *Client) resolvePlaybackFallback(
	ctx context.Context,
	route PlaybackRoute,
	fallbackAPI string,
	episodeID string,
	profile DeviceProfile,
	options PlaybackOptions,
	variants []string,
) (*Playback, PlaybackSelection, []PlaybackAttempt, error) {
	if err := validateFallbackAPI(fallbackAPI); err != nil {
		return nil, PlaybackSelection{}, nil, newCoreError(CodeProtocol, "playback.fallback.url", err)
	}
	attempts := make([]PlaybackAttempt, 0, len(variants))
	for index, variant := range variants {
		fallbackURL, urlErr := playbackFallbackURL(fallbackAPI, variant)
		if urlErr != nil {
			attempts = append(attempts, PlaybackAttempt{Route: route, Stage: "fallback_url", Failure: PlaybackFailureInvalidResponse, Fallback: true, Variant: index + 1})
			return nil, PlaybackSelection{}, attempts, newCoreError(CodeProtocol, "playback.fallback.url", urlErr)
		}
		request, err := c.playbackProtocol.BuildFallbackRequest(route, fallbackURL, profile, c.clock())
		if err != nil {
			if request.Request != nil {
				guardRequestBodyClose(request.Request)
				closeRequestBody(request.Request)
			}
			attempts = append(attempts, PlaybackAttempt{Route: route, Stage: "fallback_build", Failure: PlaybackFailureProtocol, Fallback: true, Variant: index + 1})
			return nil, PlaybackSelection{}, attempts, newCoreError(CodeProtocol, "playback.fallback.build", err)
		}
		response, body, requestErr := c.executePlaybackRequest(ctx, route, request, profile, true)
		if requestErr != nil {
			kind := classifyPlaybackFailure(ctx, requestErr, requestErr.stage, requestErr.statusCode, c.playbackProtocol, route)
			attempts = append(attempts, PlaybackAttempt{Route: route, Stage: "fallback_" + requestErr.stage, Failure: kind, HTTPStatus: requestErr.statusCode, Fallback: true, Variant: index + 1})
			if !playbackMayAdvance(kind) {
				return nil, PlaybackSelection{}, attempts, requestErr
			}
			continue
		}
		if response.StatusCode < 200 || response.StatusCode >= 300 {
			kind := classifyPlaybackFailure(ctx, nil, "response", response.StatusCode, nil, route)
			if (response.StatusCode == http.StatusNotFound || response.StatusCode == http.StatusMethodNotAllowed) &&
				c.playbackProtocol.IsFallbackVariantUnavailable(response.StatusCode) {
				kind = PlaybackFailureRouteUnavailable
			}
			attempts = append(attempts, PlaybackAttempt{Route: route, Stage: "fallback_response", Failure: kind, HTTPStatus: response.StatusCode, Fallback: true, Variant: index + 1})
			if !playbackMayAdvance(kind) {
				return nil, PlaybackSelection{}, attempts, &playbackRouteError{stage: "fallback_response", statusCode: response.StatusCode,
					err: newCoreError(CodeHTTPStatus, "playback.fallback", fmt.Errorf("fallback returned HTTP %d", response.StatusCode))}
			}
			continue
		}
		if len(strings.TrimSpace(string(body))) == 0 {
			attempts = append(attempts, PlaybackAttempt{Route: route, Stage: "fallback_parse", Failure: PlaybackFailureEmptyResponse, Fallback: true, Variant: index + 1})
			continue
		}
		candidate, parseErr := c.playbackProtocol.ParseFallbackResponse(route, response.StatusCode, body, episodeID)
		if parseErr != nil {
			kind := classifyPlaybackFailure(ctx, parseErr, "parse", response.StatusCode, c.playbackProtocol, route)
			attempts = append(attempts, PlaybackAttempt{Route: route, Stage: "fallback_parse", Failure: kind, Fallback: true, Variant: index + 1})
			if !playbackMayAdvance(kind) {
				return nil, PlaybackSelection{}, attempts, parseErr
			}
			continue
		}
		playback, validateErr := buildPlayback(candidate, episodeID, c.clock())
		if validateErr != nil {
			attempts = append(attempts, PlaybackAttempt{Route: route, Stage: "fallback_validate", Failure: PlaybackFailureInvalidResponse, Fallback: true, Variant: index + 1})
			continue
		}
		selection, selectErr := playback.Select(options)
		if selectErr != nil {
			attempts = append(attempts, PlaybackAttempt{Route: route, Stage: "fallback_select", Failure: PlaybackFailureNoCompatibleStream, Fallback: true, Variant: index + 1})
			continue
		}
		attempts = append(attempts, PlaybackAttempt{Route: route, Stage: "fallback_complete", Fallback: true, Variant: index + 1})
		return playback, selection, attempts, nil
	}
	return nil, PlaybackSelection{}, attempts, nil
}

func validateFallbackAPI(raw string) error {
	if len(raw) == 0 || len(raw) > 4096 {
		return errors.New("fallback API URL is invalid")
	}
	parsed, err := url.Parse(raw)
	if err != nil || !strings.EqualFold(parsed.Scheme, "https") || parsed.Host == "" || parsed.User != nil || parsed.Fragment != "" {
		return errors.New("fallback API URL is invalid")
	}
	host := strings.ToLower(parsed.Hostname())
	allowed := host == "fqnovel.com" || strings.HasSuffix(host, ".fqnovel.com") ||
		host == "snssdk.com" || strings.HasSuffix(host, ".snssdk.com")
	if !allowed {
		return errors.New("fallback API host is not allowed")
	}
	return nil
}

// playbackFallbackURL replaces only codec selectors while retaining every
// other signed query component exactly as supplied by the protocol response.
func playbackFallbackURL(rawURL, codecQuery string) (string, error) {
	switch codecQuery {
	case "", "codec_type=1&force_codec=h264", "codec_type=1", "codec_type=3", "codec_type=0&force_codec=h264":
	default:
		return "", errors.New("unsupported playback fallback variant")
	}
	if err := validateFallbackAPI(rawURL); err != nil {
		return "", err
	}
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", errors.New("fallback API URL is invalid")
	}
	if codecQuery == "" {
		return parsed.String(), nil
	}
	parts := make([]string, 0, 8)
	for _, part := range strings.Split(parsed.RawQuery, "&") {
		if part == "" {
			continue
		}
		name := strings.SplitN(part, "=", 2)[0]
		if decoded, decodeErr := url.QueryUnescape(name); decodeErr == nil {
			name = decoded
		}
		if name == "codec_type" || name == "force_codec" {
			continue
		}
		parts = append(parts, part)
	}
	parts = append(parts, strings.Split(codecQuery, "&")...)
	parsed.RawQuery = strings.Join(parts, "&")
	parsed.ForceQuery = false
	return parsed.String(), nil
}

func buildPlayback(candidate PlaybackCandidate, episodeID string, now time.Time) (*Playback, error) {
	if candidate.EpisodeID != "" && candidate.EpisodeID != episodeID {
		return nil, errors.New("playback candidate episode does not match request")
	}
	if candidate.DurationSeconds < 0 || candidate.ExpiresAt < 0 || (candidate.ExpiresAt > 0 && candidate.ExpiresAt <= now.Unix()) {
		return nil, errors.New("playback candidate metadata is invalid or expired")
	}
	if candidate.VideoID != "" && (len(candidate.VideoID) > 128 || hasControlChars(candidate.VideoID)) {
		return nil, errors.New("playback candidate video ID is invalid")
	}
	if candidate.MediaType != "" && (len(candidate.MediaType) > 32 || hasControlChars(candidate.MediaType)) {
		return nil, errors.New("playback candidate media type is invalid")
	}
	if candidate.AudioURL != "" {
		if err := validateMediaURL(candidate.AudioURL); err != nil {
			return nil, errors.New("playback audio URL is invalid")
		}
	}
	if len(candidate.Streams) == 0 || len(candidate.Streams) > 32 {
		return nil, errors.New("playback candidate stream count is invalid")
	}
	playback := &Playback{
		EpisodeID: episodeID, VideoID: candidate.VideoID, MediaType: candidate.MediaType,
		DurationSeconds: candidate.DurationSeconds, ExpiresAt: candidate.ExpiresAt,
		AudioURL: candidate.AudioURL, Streams: make([]PlaybackStream, 0, len(candidate.Streams)),
	}
	for _, input := range candidate.Streams {
		if len(input.Definition) > 32 || len(input.Quality) > 32 || len(input.Codec) > 64 ||
			len(input.Encryption) > 64 || hasControlChars(input.Definition) || hasControlChars(input.Quality) ||
			hasControlChars(input.Codec) || hasControlChars(input.Encryption) ||
			input.Width < 0 || input.Height < 0 || input.Bitrate < 0 || input.Size < 0 {
			return nil, errors.New("playback stream metadata is invalid")
		}
		if input.Definition == "" && input.Quality == "" && input.Height == 0 && input.Width == 0 {
			return nil, errors.New("playback stream quality is missing")
		}
		if err := validateMediaURL(input.URL); err != nil {
			return nil, errors.New("playback stream URL is invalid")
		}
		if input.BackupURL != "" {
			if err := validateMediaURL(input.BackupURL); err != nil {
				return nil, errors.New("playback backup URL is invalid")
			}
		}
		if input.Protected {
			if input.Encryption == "" || input.KeyMaterial.IsZero() {
				return nil, errors.New("protected stream is missing encryption metadata or key material")
			}
		} else if !input.KeyMaterial.IsZero() || input.Encryption != "" {
			return nil, errors.New("clear stream unexpectedly carries DRM material")
		}
		playback.Streams = append(playback.Streams, PlaybackStream{
			Definition: input.Definition, Quality: input.Quality, Codec: input.Codec,
			Width: input.Width, Height: input.Height, Bitrate: input.Bitrate, Size: input.Size,
			URL: input.URL, BackupURL: input.BackupURL, HLS: input.HLS, DASH: input.DASH,
			Protected: input.Protected, Encryption: input.Encryption, keyMaterial: input.KeyMaterial,
		})
	}
	return playback, nil
}

func validateMediaURL(raw string) error {
	if raw == "" || len(raw) > 8192 {
		return errors.New("media URL is invalid")
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" || parsed.User != nil || parsed.Fragment != "" ||
		(parsed.Scheme != "https" && parsed.Scheme != "http") {
		return errors.New("media URL is invalid")
	}
	return nil
}

func (p *Playback) Select(options PlaybackOptions) (PlaybackSelection, error) {
	if p == nil || len(p.Streams) == 0 {
		return PlaybackSelection{}, errors.New("playback has no streams")
	}
	type candidate struct {
		stream PlaybackStream
		rank   int
	}
	usable := make([]candidate, 0, len(p.Streams))
	for _, stream := range p.Streams {
		if !playbackCodecSupported(stream.Codec, options.Capabilities.SupportedCodecs) {
			continue
		}
		if options.Quality != "" && !strings.EqualFold(stream.Definition, options.Quality) &&
			!strings.EqualFold(stream.Quality, options.Quality) &&
			!strings.EqualFold(canonicalPlaybackCodec(stream.Codec), canonicalPlaybackCodec(options.Quality)) {
			continue
		}
		usable = append(usable, candidate{stream: stream, rank: playbackCodecPreference(stream.Codec, options.Capabilities.PreferredCodecs)})
	}
	if len(usable) == 0 {
		return PlaybackSelection{}, errors.New("no stream matches the requested device capabilities and quality")
	}
	sort.SliceStable(usable, func(i, j int) bool {
		leftHeight, rightHeight := playbackHeightRank(usable[i].stream), playbackHeightRank(usable[j].stream)
		if leftHeight != rightHeight {
			return leftHeight > rightHeight
		}
		if usable[i].stream.Bitrate != usable[j].stream.Bitrate {
			return usable[i].stream.Bitrate > usable[j].stream.Bitrate
		}
		return usable[i].rank > usable[j].rank
	})
	return PlaybackSelection{Stream: usable[0].stream}, nil
}

func playbackCodecSupported(codec string, supported []string) bool {
	if len(supported) == 0 {
		return true
	}
	canonical := canonicalPlaybackCodec(codec)
	if canonical == "" {
		return false
	}
	for _, item := range supported {
		if canonicalPlaybackCodec(item) == canonical {
			return true
		}
	}
	return false
}

func playbackCodecPreference(codec string, preferred []string) int {
	canonical := canonicalPlaybackCodec(codec)
	for index, item := range preferred {
		if canonicalPlaybackCodec(item) == canonical {
			return len(preferred) - index
		}
	}
	return 0
}

func canonicalPlaybackCodec(codec string) string {
	value := strings.ToLower(strings.TrimSpace(codec))
	value = strings.NewReplacer(".", "", "-", "", "_", "", " ", "").Replace(value)
	switch {
	case strings.Contains(value, "h264"), strings.HasPrefix(value, "avc"):
		return "h264"
	case strings.Contains(value, "h265"), strings.Contains(value, "hevc"):
		return "hevc"
	case strings.Contains(value, "bytevc2"), strings.Contains(value, "bvc2"):
		return "bytevc2"
	case strings.Contains(value, "vvc"), strings.Contains(value, "h266"):
		return "vvc"
	case strings.Contains(value, "av01"), value == "av1":
		return "av1"
	case strings.Contains(value, "vp09"), value == "vp9":
		return "vp9"
	default:
		return value
	}
}

func playbackHeightRank(stream PlaybackStream) int {
	if stream.Height > 0 {
		return stream.Height
	}
	digits := 0
	for _, value := range stream.Definition {
		if value < '0' || value > '9' {
			break
		}
		digits = digits*10 + int(value-'0')
	}
	if digits > 0 {
		return digits
	}
	return stream.Width
}

func playbackFailureHTTPStatus(err error) int {
	var routeErr *playbackRouteError
	if errors.As(err, &routeErr) && routeErr.statusCode != 0 {
		return routeErr.statusCode
	}
	var passportStatusErr *passportRegistrationHTTPStatusError
	if errors.As(err, &passportStatusErr) && passportStatusErr != nil {
		return passportStatusErr.statusCode
	}
	return 0
}

func classifyPlaybackFailure(
	ctx context.Context,
	err error,
	stage string,
	status int,
	protocol PlaybackProtocol,
	route PlaybackRoute,
) PlaybackFailureKind {
	if ctx != nil && ctx.Err() != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return PlaybackFailureTimeout
		}
		return PlaybackFailureCanceled
	}
	var routeErr *playbackRouteError
	if errors.As(err, &routeErr) {
		if status == 0 {
			status = routeErr.statusCode
		}
		if stage == "" {
			stage = routeErr.stage
		}
		err = routeErr.err
	}
	// Passport registration errors carry the HTTP status from a successfully
	// completed exchange. Keep them distinct from transport failures and from
	// route-unavailable heuristics that apply to playback endpoints.
	var passportStatusErr *passportRegistrationHTTPStatusError
	if errors.As(err, &passportStatusErr) {
		switch {
		case passportStatusErr.statusCode == http.StatusUnauthorized ||
			passportStatusErr.statusCode == http.StatusForbidden:
			return PlaybackFailureAuthentication
		case passportStatusErr.statusCode == http.StatusTooManyRequests:
			return PlaybackFailureRateLimited
		case passportStatusErr.statusCode >= 500 && passportStatusErr.statusCode <= 599:
			return PlaybackFailureServer
		default:
			return PlaybackFailureHTTPStatus
		}
	}
	var protocolErr *PlaybackProtocolError
	if errors.As(err, &protocolErr) {
		return protocolErr.kind
	}
	if status == http.StatusUnauthorized || status == http.StatusForbidden {
		return PlaybackFailureAuthentication
	}
	if status == http.StatusTooManyRequests {
		return PlaybackFailureRateLimited
	}
	if status >= 500 && status <= 599 {
		return PlaybackFailureServer
	}
	if status == http.StatusNotFound || status == http.StatusMethodNotAllowed {
		if protocol != nil && protocol.IsRouteUnavailable(route, status) {
			return PlaybackFailureRouteUnavailable
		}
		return PlaybackFailureHTTPStatus
	}
	switch ErrorCodeOf(err) {
	case CodeCanceled:
		return PlaybackFailureCanceled
	case CodeTimeout:
		return PlaybackFailureTimeout
	case CodeSignerUnavailable, CodeSignatureInvalid, CodeRedirectRejected:
		return PlaybackFailureSignature
	case CodeRequestBudgetExceeded:
		return PlaybackFailureRequestBudget
	case CodeConcurrencyLimit:
		return PlaybackFailureConcurrencyLimit
	case CodeResponseTooLarge:
		return PlaybackFailureResponseTooLarge
	case CodeTransport:
		return PlaybackFailureTransport
	case CodeDeviceRejected:
		return PlaybackFailureDeviceRejected
	case CodeDeviceRegistration, CodeDeviceActivation, CodeProfileStore,
		CodeProfileStoreUnavailable, CodeProfileInvalid, CodeProfileNotFound,
		CodeProfileTooLarge, CodeProtocolUnavailable:
		return PlaybackFailureDevicePrecondition
	case CodeHTTPStatus:
		return PlaybackFailureHTTPStatus
	case CodeProtocol:
		if stage == "parse" || stage == "validate" || stage == "fallback_parse" || stage == "fallback_validate" {
			return PlaybackFailureInvalidResponse
		}
		return PlaybackFailureProtocol
	}
	var networkErr net.Error
	if errors.As(err, &networkErr) && networkErr.Timeout() {
		return PlaybackFailureTimeout
	}
	if stage == "parse" || stage == "validate" || stage == "fallback_parse" || stage == "fallback_validate" {
		return PlaybackFailureInvalidResponse
	}
	if err == nil && status == 0 {
		return PlaybackFailureNone
	}
	return PlaybackFailureTransport
}

func playbackMayAdvance(kind PlaybackFailureKind) bool {
	switch kind {
	case PlaybackFailureRouteUnavailable, PlaybackFailureEmptyResponse,
		PlaybackFailureInvalidResponse, PlaybackFailureNoCompatibleStream:
		return true
	default:
		return false
	}
}

// playbackPreflightPublicError preserves the stable Core error code returned
// by device registration, activation, or ProfileStore. PlaybackFailureKind is
// diagnostic policy; it must not erase the caller-facing error contract.
func playbackPreflightPublicError(kind PlaybackFailureKind, op string, cause error) error {
	if code := ErrorCodeOf(cause); code != CodeUnknown {
		return newCoreError(code, op, cause)
	}
	return playbackPublicError(kind, op, cause)
}

func playbackPublicError(kind PlaybackFailureKind, op string, cause error) error {
	switch kind {
	case PlaybackFailureCanceled:
		return newCoreError(CodeCanceled, op, cause)
	case PlaybackFailureTimeout:
		return newCoreError(CodeTimeout, op, cause)
	case PlaybackFailureSignature:
		if ErrorCodeOf(cause) == CodeSignerUnavailable {
			return newCoreError(CodeSignerUnavailable, op, cause)
		}
		return newCoreError(CodeSignatureInvalid, op, cause)
	case PlaybackFailureRequestBudget:
		return newCoreError(CodeRequestBudgetExceeded, op, cause)
	case PlaybackFailureConcurrencyLimit:
		return newCoreError(CodeConcurrencyLimit, op, cause)
	case PlaybackFailureResponseTooLarge:
		return newCoreError(CodeResponseTooLarge, op, cause)
	case PlaybackFailureTransport:
		return newCoreError(CodeTransport, op, cause)
	case PlaybackFailureAuthentication, PlaybackFailureRateLimited, PlaybackFailureServer, PlaybackFailureHTTPStatus:
		return newCoreError(CodeHTTPStatus, op, cause)
	case PlaybackFailureDeviceRejected:
		return newCoreError(CodeDeviceRejected, op, cause)
	case PlaybackFailureDevicePrecondition:
		return newCoreError(CodeDeviceActivation, op, cause)
	default:
		return newCoreError(CodeProtocol, op, cause)
	}
}

func waitPlaybackRetry(ctx context.Context) error {
	timer := time.NewTimer(300 * time.Millisecond)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
