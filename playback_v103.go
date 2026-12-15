package core

import (
	"bytes"
	"compress/gzip"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/xiaobei206/beixiaoguo-core/internal/v103media"
	"github.com/xiaobei206/beixiaoguo-core/internal/v103sign"
)

const (
	v103PlaybackVersionCode        = "74332"
	v103PlaybackVersionName        = "7.4.3.32"
	v103PlaybackLegacyPath         = "/novel/player/video_model/v1/"
	v103PlaybackDynamicPath        = "/novel/player/multi_video_model/player/v1/"
	v103PlaybackMaxRepresentations = 32
)

// V103PlaybackProtocol implements the v1.0.3 single, multi, video_tab and
// Legacy playback request families. It builds and parses only; Client owns
// signing policy, bounded I/O, request budgets and response-body lifetime.
//
// APIOrigin defaults to the observed api5-normal-sinfonlinea origin. The
// default video_tab path retains the source implementation's B-then-A host
// failover. A custom origin disables host failover unless it is the known
// default origin. DeviceType is "phone" (default) or "pad".
type V103PlaybackProtocol struct {
	APIOrigin  string
	DeviceType string
	// ContentType defaults to 1 (short series). Supply the episode's catalog
	// content_type when resolving movies, comics or other content families.
	ContentType int
	// DeviceLevel defaults to 3 for the single route. The multi route uses 1.
	DeviceLevel int
}

var _ PlaybackProtocol = V103PlaybackProtocol{}

// NewV103PlaybackProtocol returns the default v1.0.3 playback adapter.
func NewV103PlaybackProtocol() V103PlaybackProtocol {
	return V103PlaybackProtocol{}
}

// MaxRouteAttempts returns the bounded retry policy expected by Core.
func (p V103PlaybackProtocol) MaxRouteAttempts(route PlaybackRoute) int {
	switch route {
	case PlaybackRouteSingleV5, PlaybackRouteMultiV5:
		return 2
	case playbackRouteDynamicV5:
		return 1
	case playbackRouteNoSceneMultiV5:
		if p.effectiveContentType() == 1 {
			return 1
		}
		return 0
	case PlaybackRouteVideoTab:
		origins, err := p.apiOrigins()
		if err == nil && len(origins) == 2 {
			return 2
		}
		return 1
	case PlaybackRouteLegacy:
		return 1
	default:
		return 0
	}
}

// BuildPlaybackRequest constructs one route request without network I/O.
func (p V103PlaybackProtocol) BuildPlaybackRequest(route PlaybackRoute, episodeID string, attempt int, profile DeviceProfile, now time.Time) (PlaybackRequest, error) {
	if err := validateDeviceProfile(profile); err != nil {
		return PlaybackRequest{}, fmt.Errorf("invalid playback device profile: %w", err)
	}
	if profile.DeviceID == "" || profile.InstallID == "" {
		return PlaybackRequest{}, errors.New("playback requires a registered device identity")
	}
	if episodeID == "" || len(episodeID) > 128 || hasControlChars(episodeID) {
		return PlaybackRequest{}, errors.New("playback episode ID is invalid")
	}
	if now.IsZero() {
		return PlaybackRequest{}, errors.New("playback timestamp is required")
	}
	switch route {
	case PlaybackRouteSingleV5, PlaybackRouteMultiV5, PlaybackRouteVideoTab, playbackRouteDynamicV5, playbackRouteNoSceneMultiV5:
		return p.buildV5PlaybackRequest(route, episodeID, attempt, profile, now)
	case PlaybackRouteLegacy:
		if attempt != 1 {
			return PlaybackRequest{}, errors.New("Legacy playback has exactly one attempt")
		}
		return p.buildLegacyPlaybackRequest(episodeID, profile, now)
	default:
		return PlaybackRequest{}, errors.New("unknown playback route")
	}
}

func (p V103PlaybackProtocol) buildV5PlaybackRequest(route PlaybackRoute, episodeID string, attempt int, profile DeviceProfile, now time.Time) (PlaybackRequest, error) {
	maxAttempts := p.MaxRouteAttempts(route)
	if attempt < 1 || attempt > maxAttempts {
		return PlaybackRequest{}, errors.New("playback route attempt is out of range")
	}
	origins, err := p.apiOrigins()
	if err != nil {
		return PlaybackRequest{}, err
	}
	// apiOrigins is ordered for video_tab failover (B then A). Its last
	// element is always the configured primary host used by single/multi V5.
	origin := origins[len(origins)-1]
	var path string
	var body []byte
	switch route {
	case PlaybackRouteSingleV5:
		path = v103PlaybackSinglePath
		body, err = p.singleBody(episodeID)
	case PlaybackRouteMultiV5:
		path = v103PlaybackMultiPath
		body, err = p.multiBody(episodeID)
	case playbackRouteNoSceneMultiV5:
		path = v103PlaybackMultiPath
		body, err = p.noSceneMultiBody(episodeID)
	case playbackRouteDynamicV5:
		path = v103PlaybackDynamicPath
		body, err = p.dynamicBody(episodeID)
	case PlaybackRouteVideoTab:
		path = v103PlaybackVideoTabPath
		pairs, pairErr := v103PlaybackQueryPairs(profile, p.DeviceType, now)
		if pairErr != nil {
			return PlaybackRequest{}, pairErr
		}
		pairs = append(pairs,
			[2]string{"video_id", episodeID},
			[2]string{"video_id_type", "0"},
			[2]string{"device_level", "1"},
			[2]string{"need_all_video_definition", "true"},
			[2]string{"need_mp4_align", "false"},
			[2]string{"use_os_player", "false"},
			[2]string{"video_platform", "1024"},
			[2]string{"source", "0"},
			[2]string{"from_video_id", ""},
		)
		if len(origins) == 2 {
			// Only video_tab uses the observed B -> A host fallback. Both
			// requests are freshly signed by Core.
			origin = origins[0]
			if attempt == 2 {
				origin = origins[1]
			}
		}
		rawURL, urlErr := v103PlaybackURL(origin, path, pairs)
		if urlErr != nil {
			return PlaybackRequest{}, urlErr
		}
		request, requestErr := http.NewRequest(http.MethodGet, rawURL, nil)
		if requestErr != nil {
			return PlaybackRequest{}, requestErr
		}
		p.applyV5Headers(request, profile, now, nil)
		return PlaybackRequest{
			Request: request, Signing: PlaybackSigningV5,
			SigningBody: []byte{}, OverrideSigningBody: true,
		}, nil
	}
	if err != nil {
		return PlaybackRequest{}, err
	}
	pairs, err := v103PlaybackQueryPairs(profile, p.DeviceType, now)
	if err != nil {
		return PlaybackRequest{}, err
	}
	rawURL, err := v103PlaybackURL(origin, path, pairs)
	if err != nil {
		return PlaybackRequest{}, err
	}
	request, err := http.NewRequest(http.MethodPost, rawURL, bytes.NewReader(body))
	if err != nil {
		return PlaybackRequest{}, err
	}
	p.applyV5Headers(request, profile, now, body)
	return PlaybackRequest{Request: request, Signing: PlaybackSigningV5}, nil
}

func (p V103PlaybackProtocol) singleBody(episodeID string) ([]byte, error) {
	contentType := p.ContentType
	if contentType == 0 {
		contentType = 1
	}
	if !validV103ContentType(contentType) {
		return nil, errors.New("playback content type is unsupported")
	}
	deviceLevel := p.DeviceLevel
	if deviceLevel <= 0 {
		deviceLevel = 3
	}
	if deviceLevel > 10 {
		return nil, errors.New("playback device level is out of range")
	}
	raw, err := json.Marshal(map[string]any{
		"biz_param": map[string]any{
			"detail_page_version": 0, "device_level": deviceLevel,
			"disable_digg_stat": false, "disable_video_relate_book": false,
			"from_video_id": "", "need_all_video_definition": true,
			"need_mp4_align": false, "source": 4, "use_os_player": false,
			"use_server_dns": false, "video_platform": 3,
		},
		"content_type": contentType, "video_id": episodeID,
	})
	if err != nil {
		return nil, err
	}
	return gzipV103PlaybackBody(raw)
}

func (p V103PlaybackProtocol) multiBody(episodeID string) ([]byte, error) {
	contentType := p.ContentType
	if contentType == 0 {
		contentType = 1
	}
	if !validV103ContentType(contentType) {
		return nil, errors.New("playback content type is unsupported")
	}
	raw, err := json.Marshal(map[string]any{
		"biz_param": map[string]any{
			"detail_page_version": 0, "device_level": 1,
			"disable_digg_stat": false, "disable_video_relate_book": false,
			"need_all_video_definition": true, "need_mp4_align": false,
			"use_os_player": false, "use_server_dns": false, "video_platform": 1024,
			"caller_scene": "player",
		},
		"mixed_video_id_map": map[string][]string{strconv.Itoa(contentType): {episodeID}},
		"dr_scene":           "player",
	})
	if err != nil {
		return nil, err
	}
	return gzipV103PlaybackBody(raw)
}

// noSceneMultiBody builds the distinct V5 compatibility request whose URL
// scene is empty and whose body carries both the mixed map and top-level ID.
// Current upstream evidence fixes this contract to short-series content_type=1.
func (p V103PlaybackProtocol) noSceneMultiBody(episodeID string) ([]byte, error) {
	if episodeID == "" || len(episodeID) > 128 || hasControlChars(episodeID) {
		return nil, errors.New("playback episode ID is invalid")
	}
	if p.effectiveContentType() != 1 {
		return nil, errors.New("no-scene multi playback only supports content type 1")
	}
	raw, err := json.Marshal(map[string]any{
		"biz_param": map[string]any{
			"detail_page_version":       0,
			"device_level":              1,
			"disable_digg_stat":         false,
			"disable_video_relate_book": false,
			"need_all_video_definition": true,
			"need_mp4_align":            false,
			"use_os_player":             false,
			"use_server_dns":            false,
			"video_platform":            1024,
		},
		"mixed_video_id_map": map[string][]string{"1": {episodeID}},
		"video_id":           episodeID,
		"content_type":       1,
	})
	if err != nil {
		return nil, err
	}
	return gzipV103PlaybackBody(raw)
}

func (p V103PlaybackProtocol) effectiveContentType() int {
	if p.ContentType == 0 {
		return 1
	}
	return p.ContentType
}

// dynamicBody builds the dedicated MGetVideoModelV2Request. It uses the
// short-series response group key "1" and omits top-level video_id/content_type.
func (p V103PlaybackProtocol) dynamicBody(episodeID string) ([]byte, error) {
	if episodeID == "" || len(episodeID) > 128 || hasControlChars(episodeID) {
		return nil, errors.New("playback episode ID is invalid")
	}
	raw, err := json.Marshal(map[string]any{
		"biz_param": map[string]any{
			"detail_page_version":       0,
			"device_level":              1,
			"disable_digg_stat":         false,
			"disable_video_relate_book": false,
			"need_all_video_definition": true,
			"need_mp4_align":            false,
			"use_os_player":             false,
			"use_server_dns":            false,
			"video_platform":            1024,
			"caller_scene":              "player",
		},
		"dr_scene":           "player",
		"mixed_video_id_map": map[string][]string{"1": {episodeID}},
	})
	if err != nil {
		return nil, err
	}
	return gzipV103PlaybackBody(raw)
}

func validV103ContentType(value int) bool {
	switch value {
	case 1, 2, 3, 4, 5, 6, 7, 1000, 1001, 1002, 1003, 1004:
		return true
	default:
		return false
	}
}

func gzipV103PlaybackBody(raw []byte) ([]byte, error) {
	var output bytes.Buffer
	writer := gzip.NewWriter(&output)
	if _, err := writer.Write(raw); err != nil {
		_ = writer.Close()
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}

func (p V103PlaybackProtocol) buildLegacyPlaybackRequest(episodeID string, profile DeviceProfile, now time.Time) (PlaybackRequest, error) {
	origin, err := p.primaryOrigin()
	if err != nil {
		return PlaybackRequest{}, err
	}
	pairs, err := v103DeviceQueryPairs(profile, p.DeviceType)
	if err != nil {
		return PlaybackRequest{}, err
	}
	if profile.KlinkEGDI != "" {
		pairs = append(pairs, [2]string{"klink_egdi", profile.KlinkEGDI})
	}
	body, err := json.Marshal(map[string]any{
		"video_id": episodeID,
		"biz_param": map[string]any{
			"video_id_type": 0, "need_all_video_definition": true, "video_platform": 3,
		},
	})
	if err != nil {
		return PlaybackRequest{}, err
	}
	query, signatureHeaders, err := v103sign.SignPlaybackPOST(
		v103PlaybackLegacyPath, pairs, now.UnixMilli(),
		profile.DeviceID, v103VersionName, body, nil,
	)
	if err != nil {
		return PlaybackRequest{}, err
	}
	rawURL := strings.TrimRight(origin, "/") + v103PlaybackLegacyPath + "?" + query
	request, err := http.NewRequest(http.MethodPost, rawURL, bytes.NewReader(body))
	if err != nil {
		return PlaybackRequest{}, err
	}
	request.Header.Set("Accept", "application/json; charset=utf-8,application/x-protobuf")
	request.Header.Set("Content-Type", "application/json; charset=UTF-8")
	request.Header.Set("User-Agent", v103UserAgent(profile.Device))
	for name, value := range signatureHeaders {
		if strings.TrimSpace(value) != "" {
			request.Header.Set(name, value)
		}
	}
	if cookie := v103GuestCookie(profile); cookie != "" {
		request.Header.Set("Cookie", cookie)
	}
	if profile.StoreRegion != "" {
		request.Header.Set("x-tt-store-region", profile.StoreRegion)
	}
	if profile.StoreRegionSrc != "" {
		request.Header.Set("x-tt-store-region-src", profile.StoreRegionSrc)
	}
	return PlaybackRequest{Request: request, Signing: PlaybackSigningPreSigned}, nil
}

func (p V103PlaybackProtocol) BuildFallbackRequest(_ PlaybackRoute, fallbackURL string, profile DeviceProfile, _ time.Time) (PlaybackRequest, error) {
	if err := validateFallbackAPI(fallbackURL); err != nil {
		return PlaybackRequest{}, err
	}
	request, err := http.NewRequest(http.MethodGet, fallbackURL, nil)
	if err != nil {
		return PlaybackRequest{}, err
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", v103PlaybackUserAgent(profile.Device))
	return PlaybackRequest{Request: request, Signing: PlaybackSigningPreSigned}, nil
}

func (p V103PlaybackProtocol) ParsePlaybackResponse(route PlaybackRoute, statusCode int, body []byte, episodeID string) (PlaybackCandidate, error) {
	if statusCode < 200 || statusCode >= 300 {
		return PlaybackCandidate{}, fmt.Errorf("unexpected playback HTTP status %d", statusCode)
	}
	return parseV103PlaybackCandidate(body, episodeID)
}

func (p V103PlaybackProtocol) ParseFallbackResponse(_ PlaybackRoute, statusCode int, body []byte, episodeID string) (PlaybackCandidate, error) {
	if statusCode < 200 || statusCode >= 300 {
		return PlaybackCandidate{}, fmt.Errorf("unexpected fallback HTTP status %d", statusCode)
	}
	candidate, primaryErr := parseV103PlaybackCandidate(body, episodeID)
	if primaryErr == nil {
		candidate.FallbackAPI = ""
		return candidate, nil
	}
	var protocolErr *PlaybackProtocolError
	if errors.As(primaryErr, &protocolErr) {
		return PlaybackCandidate{}, primaryErr
	}
	var outer map[string]json.RawMessage
	if err := json.Unmarshal(body, &outer); err != nil {
		return PlaybackCandidate{}, fmt.Errorf("fallback response is not JSON: %w", err)
	}
	if code, codeErr := v103WireString(outer["code"]); codeErr != nil {
		return PlaybackCandidate{}, errors.New("fallback response code is invalid")
	} else if code != "" && code != "0" {
		kind := PlaybackFailureProtocol
		if code == "110001" {
			kind = PlaybackFailureDeviceRejected
		}
		return PlaybackCandidate{}, NewPlaybackProtocolError(kind, fmt.Errorf("fallback service returned code %s", code))
	}
	var inner json.RawMessage
	if raw := outer["video_info"]; len(raw) > 0 {
		var info map[string]json.RawMessage
		if json.Unmarshal(raw, &info) == nil {
			inner = info["data"]
		}
	}
	if len(bytes.TrimSpace(inner)) == 0 || bytes.Equal(bytes.TrimSpace(inner), []byte("null")) {
		inner = outer["data"]
	}
	if len(bytes.TrimSpace(inner)) == 0 {
		return PlaybackCandidate{}, errors.New("fallback response has no video model")
	}
	trimmedInner := bytes.TrimSpace(inner)
	if len(trimmedInner) > 0 && trimmedInner[0] == '"' {
		var encoded string
		if err := json.Unmarshal(trimmedInner, &encoded); err != nil {
			return PlaybackCandidate{}, errors.New("fallback video model string is invalid")
		}
		trimmedInner = bytes.TrimSpace([]byte(encoded))
	}
	var decoded any
	var innerObject map[string]json.RawMessage
	if err := json.Unmarshal(trimmedInner, &innerObject); err == nil && len(innerObject) > 0 {
		switch {
		case len(innerObject["video_model"]) > 0:
			decoded = innerObject
		case len(innerObject["video_id"]) > 0 || len(innerObject["video_list"]) > 0 || len(innerObject["dynamic_video"]) > 0:
			decoded = map[string]any{"video_model": string(trimmedInner)}
		case len(innerObject["data"]) > 0:
			if err := json.Unmarshal(innerObject["data"], &decoded); err != nil {
				return PlaybackCandidate{}, errors.New("fallback nested data is invalid")
			}
		default:
			return PlaybackCandidate{}, errors.New("fallback data does not contain a playback model")
		}
	} else {
		return PlaybackCandidate{}, errors.New("fallback video model is invalid")
	}
	wrapped, err := json.Marshal(map[string]any{"code": 0, "data": decoded})
	if err != nil {
		return PlaybackCandidate{}, err
	}
	candidate, err = parseV103PlaybackCandidate(wrapped, episodeID)
	if err != nil {
		return PlaybackCandidate{}, err
	}
	candidate.FallbackAPI = ""
	return candidate, nil
}

// IsRouteUnavailable treats 404/405 on one of the explicit v1.0.3 playback
// routes as endpoint/method absence. This evidence is scoped to this adapter;
// it is never reused for fallback_api codec variants.
func (p V103PlaybackProtocol) IsRouteUnavailable(route PlaybackRoute, statusCode int) bool {
	switch route {
	case PlaybackRouteSingleV5, PlaybackRouteMultiV5, PlaybackRouteVideoTab, PlaybackRouteLegacy, playbackRouteDynamicV5, playbackRouteNoSceneMultiV5:
		return statusCode == http.StatusNotFound || statusCode == http.StatusMethodNotAllowed
	default:
		return false
	}
}

// IsFallbackVariantUnavailable deliberately returns false: no verified v1.0.3
// evidence establishes that 404/405 means a codec variant, rather than URL,
// signature or service failure, is unavailable.
func (V103PlaybackProtocol) IsFallbackVariantUnavailable(int) bool { return false }

func (p V103PlaybackProtocol) primaryOrigin() (string, error) {
	raw := strings.TrimRight(strings.TrimSpace(p.APIOrigin), "/")
	if raw == "" {
		raw = defaultV103APIOrigin
	}
	u, err := url.Parse(raw)
	if err != nil || !strings.EqualFold(u.Scheme, "https") || u.Host == "" ||
		u.User != nil || u.Path != "" && u.Path != "/" || u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("playback API origin must be an HTTPS origin")
	}
	return u.Scheme + "://" + u.Host, nil
}

func (p V103PlaybackProtocol) apiOrigins() ([]string, error) {
	primary, err := p.primaryOrigin()
	if err != nil {
		return nil, err
	}
	if primary != defaultV103APIOrigin {
		return []string{primary}, nil
	}
	return []string{"https://api5-normal-sinfonlineb.fqnovel.com", primary}, nil
}

func v103PlaybackURL(origin, path string, pairs [][2]string) (string, error) {
	if !strings.HasPrefix(path, "/") {
		return "", errors.New("playback path must be absolute")
	}
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" || u.Scheme != "https" || u.User != nil || u.Path != "" && u.Path != "/" ||
		u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("invalid playback API origin")
	}
	u.Path = path
	u.RawPath = ""
	u.RawQuery = v103EncodeQuery(pairs)
	return u.String(), nil
}

func v103PlaybackQueryPairs(profile DeviceProfile, deviceType string, now time.Time) ([][2]string, error) {
	if err := validateDeviceProfile(profile); err != nil {
		return nil, err
	}
	if profile.DeviceID == "" || profile.InstallID == "" {
		return nil, errors.New("playback query requires a registered identity")
	}
	if deviceType == "" {
		deviceType = "phone"
	}
	if deviceType != "phone" && deviceType != "pad" {
		return nil, errors.New("playback DeviceType must be phone or pad")
	}
	kind, pad := "phone", "0"
	if deviceType == "pad" {
		kind, pad = "pad", "1"
	}
	d := profile.Device
	pairs := [][2]string{
		{"device_platform", "android"},
		{"os", "android"},
		{"ssmix", "a"},
		{"_rticket", strconv.FormatInt(now.UnixMilli(), 10)},
		{"cdid", profile.CDID},
		{"channel", d.Channel},
		{"aid", v103AID},
		{"app_name", v103AppName},
		{"version_code", v103PlaybackVersionCode},
		{"version_name", v103PlaybackVersionName},
		{"manifest_version_code", v103PlaybackVersionCode},
		{"update_version_code", v103PlaybackVersionCode},
		{"resolution", d.Resolution},
		{"dpi", strconv.Itoa(d.DPI)},
		{"device_type", d.Model},
		{"device_brand", d.Brand},
		{"language", "zh"},
		{"os_api", strconv.Itoa(d.OSAPI)},
		{"os_version", d.OSVersion},
		{"ac", "wifi"},
		{"host_abi", "arm64-v8a"},
		{"dragon_device_type", kind},
		{"pv_player", v103PlaybackVersionCode},
		{"compliance_status", "0"},
		{"need_personal_recommend", "1"},
		{"player_so_load", "1"},
		{"is_android_pad_screen", pad},
		{"rom_version", profile.Device.PlaybackROMVersion()},
		{"iid", profile.InstallID},
		{"device_id", profile.DeviceID},
	}
	if profile.KlinkEGDI != "" {
		pairs = append(pairs, [2]string{"klink_egdi", profile.KlinkEGDI})
	}
	return pairs, nil
}

func (p V103PlaybackProtocol) applyV5Headers(request *http.Request, profile DeviceProfile, now time.Time, body []byte) {
	request.Header.Set("Accept", "application/json; charset=utf-8,application/x-protobuf")
	request.Header.Set("User-Agent", v103PlaybackUserAgent(profile.Device))
	request.Header.Set("x-ss-req-ticket", strconv.FormatInt(now.UnixMilli(), 10))
	request.Header.Set("sdk-version", "2")
	request.Header.Set("passport-sdk-version", "5051452")
	request.Header.Set("x-vc-bdturing-sdk-version", "4.0.3.cn")
	request.Header.Set("x-xs-from-web", "0")
	if body != nil {
		request.Header.Set("Content-Type", "application/json; charset=utf-8")
		request.Header.Set("Content-Encoding", "gzip")
		sum := md5.Sum(body)
		request.Header.Set("x-ss-stub", strings.ToUpper(hex.EncodeToString(sum[:])))
	}
	if profile.StoreRegion != "" {
		request.Header.Set("x-tt-store-region", profile.StoreRegion)
	}
	if profile.StoreRegionSrc != "" {
		request.Header.Set("x-tt-store-region-src", profile.StoreRegionSrc)
	}
	if cookie := v103GuestCookie(profile); cookie != "" {
		request.Header.Set("Cookie", cookie)
	}
}

func v103PlaybackUserAgent(device DeviceDescriptor) string {
	return fmt.Sprintf("com.phoenix.read/%s (Linux; U; Android %s; zh_CN; %s; Build/%s;tt-ok/3.12.13.20)",
		v103PlaybackVersionCode, device.OSVersion, device.Model, device.Build)
}

func parseV103PlaybackCandidate(raw []byte, episodeID string) (PlaybackCandidate, error) {
	entry, envelope, err := v103PlaybackEntry(raw, episodeID)
	if err != nil {
		return PlaybackCandidate{}, err
	}
	candidate := PlaybackCandidate{
		EpisodeID:   episodeID,
		FallbackAPI: v103PlaybackFallbackValue(entry["fallback_api"]),
	}
	modelRaw, err := v103PlaybackObject(entry["video_model"])
	if err != nil {
		_, hasVideoList := entry["video_list"]
		_, hasDynamicVideo := entry["dynamic_video"]
		if !hasVideoList && !hasDynamicVideo {
			return candidate, errors.New("playback video model is missing")
		}
		modelRaw, err = json.Marshal(entry)
		if err != nil {
			return candidate, errors.New("playback direct model is invalid")
		}
	}
	var video v103PlaybackVideoModel
	if err := json.Unmarshal(modelRaw, &video); err != nil {
		return candidate, fmt.Errorf("decode playback video model: %w", err)
	}
	candidate.FallbackAPI = firstV103NonEmpty(candidate.FallbackAPI, v103PlaybackFallbackValue(video.FallbackAPI))
	if video.VideoDuration < 0 || video.VideoDuration > 7*24*60*60 {
		return candidate, errors.New("playback duration is outside the accepted range")
	}
	expires, err := firstV103PlaybackExpiry(video.URLExpire, video.ExpireTime, entry["url_expire"], entry["expire_time"], envelope["url_expire"], envelope["expire_time"])
	if err != nil {
		return candidate, err
	}
	candidate.VideoID = video.VideoID.String()
	candidate.MediaType = video.MediaType.String()
	candidate.DurationSeconds = int(video.VideoDuration + 0.5)
	candidate.ExpiresAt = expires
	items, err := v103PlaybackItems(video.VideoList)
	if err != nil {
		return candidate, err
	}
	var dynamicAudio []v103PlaybackWireItem
	if len(items) == 0 && !v103PlaybackCollectionEmpty(video.DynamicVideo) {
		dynamicRaw, dynamicErr := v103PlaybackObject(video.DynamicVideo)
		if dynamicErr != nil {
			return candidate, dynamicErr
		}
		var dynamic struct {
			VideoList json.RawMessage `json:"dynamic_video_list"`
			AudioList json.RawMessage `json:"dynamic_audio_list"`
		}
		if err := json.Unmarshal(dynamicRaw, &dynamic); err != nil {
			return candidate, fmt.Errorf("decode dynamic playback model: %w", err)
		}
		items, err = v103PlaybackRawItems(dynamic.VideoList, "dash")
		if err != nil {
			return candidate, err
		}
		dynamicAudio, err = v103PlaybackRawItems(dynamic.AudioList, "")
		if err != nil {
			if strings.Contains(err.Error(), "32-representation limit") {
				return candidate, errors.New("playback response exceeds the 32-audio-representation limit")
			}
			return candidate, err
		}
		if len(dynamicAudio) > v103PlaybackMaxRepresentations {
			return candidate, errors.New("playback response exceeds the 32-audio-representation limit")
		}
		for i := range items {
			meta := parseV103PlaybackMeta(items[i].Meta)
			if items[i].VType.String() == "" && meta.VType.String() == "" {
				items[i].VType = v103FlexString("dash")
			}
		}
	}
	if len(items) == 0 || len(items) > v103PlaybackMaxRepresentations {
		return candidate, errors.New("playback model has no usable video representations")
	}
	candidate.Streams = make([]PlaybackStreamCandidate, 0, len(items))
	for _, item := range items {
		stream, streamErr := item.toCandidate(video.KeySeed.String())
		if streamErr != nil {
			return candidate, streamErr
		}
		if stream.URL != "" {
			candidate.Streams = append(candidate.Streams, stream)
		}
	}
	for _, audio := range dynamicAudio {
		for _, rawURL := range []json.RawMessage{audio.MainURL, audio.BackupURL, audio.BackupURL1, audio.BackupURL2, audio.BackupURL3, audio.BackupPlayURL, audio.BackupURLList} {
			for _, value := range v103PlaybackRawStrings(rawURL) {
				if decoded, decodeErr := decodeV103PlaybackMediaURL(value, video.KeySeed.String()); decodeErr == nil {
					candidate.AudioURL = decoded
					break
				}
			}
			if candidate.AudioURL != "" {
				break
			}
		}
		if candidate.AudioURL == "" {
			if rawURL := strings.TrimSpace(audio.M3U8); rawURL != "" {
				candidate.AudioURL, _ = decodeV103PlaybackMediaURL(rawURL, video.KeySeed.String())
			}
		}
		if candidate.AudioURL != "" {
			break
		}
	}
	if len(candidate.Streams) == 0 {
		return candidate, errors.New("playback response contains no valid stream URL")
	}
	hasCompatibleCodec := false
	for _, stream := range candidate.Streams {
		if !isV103ByteVC2Codec(stream.Codec) {
			hasCompatibleCodec = true
			break
		}
	}
	if !hasCompatibleCodec {
		candidate.Streams = nil
		return candidate, NewPlaybackProtocolError(
			PlaybackFailureNoCompatibleStream,
			errors.New("playback model contains only ByteVC2/VVC streams"),
		)
	}
	filtered := candidate.Streams[:0]
	for _, stream := range candidate.Streams {
		if !isV103ByteVC2Codec(stream.Codec) {
			filtered = append(filtered, stream)
		}
	}
	candidate.Streams = filtered
	return candidate, nil
}

func isV103ByteVC2Codec(codec string) bool {
	switch canonicalPlaybackCodec(codec) {
	case "bytevc2", "vvc":
		return true
	default:
		return false
	}
}

type v103FlexString string

func (value *v103FlexString) UnmarshalJSON(raw []byte) error {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*value = ""
		return nil
	}
	if trimmed[0] == '"' {
		var decoded string
		if err := json.Unmarshal(trimmed, &decoded); err != nil {
			return err
		}
		*value = v103FlexString(decoded)
		return nil
	}
	if trimmed[0] == '{' || trimmed[0] == '[' {
		*value = ""
		return nil
	}
	*value = v103FlexString(string(trimmed))
	return nil
}

func (value v103FlexString) String() string {
	return strings.TrimSpace(string(value))
}

type v103FlexInt int64

func (value *v103FlexInt) UnmarshalJSON(raw []byte) error {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*value = 0
		return nil
	}
	text := string(trimmed)
	if trimmed[0] == '"' {
		var decoded string
		if err := json.Unmarshal(trimmed, &decoded); err != nil {
			return err
		}
		text = strings.TrimSpace(decoded)
	}
	if parsed, err := strconv.ParseInt(text, 10, 64); err == nil {
		*value = v103FlexInt(parsed)
		return nil
	}
	*value = 0
	return nil
}

type v103FlexInt64 int64

func (value *v103FlexInt64) UnmarshalJSON(raw []byte) error {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*value = 0
		return nil
	}
	text := string(trimmed)
	if trimmed[0] == '"' {
		var decoded string
		if err := json.Unmarshal(trimmed, &decoded); err != nil {
			return nil
		}
		text = strings.TrimSpace(decoded)
	}
	if parsed, err := strconv.ParseInt(text, 10, 64); err == nil {
		*value = v103FlexInt64(parsed)
		return nil
	}
	if parsed, err := strconv.ParseFloat(text, 64); err == nil &&
		parsed < 9.223372036854775e18 && parsed > -9.223372036854775e18 {
		*value = v103FlexInt64(int64(parsed))
	}
	return nil
}

type v103PlaybackVideoModel struct {
	VideoID       v103FlexString  `json:"video_id"`
	MediaType     v103FlexString  `json:"media_type"`
	VideoDuration float64         `json:"video_duration"`
	URLExpire     json.RawMessage `json:"url_expire"`
	ExpireTime    json.RawMessage `json:"expire_time"`
	KeySeed       v103FlexString  `json:"key_seed"`
	VideoList     json.RawMessage `json:"video_list"`
	DynamicVideo  json.RawMessage `json:"dynamic_video"`
	FallbackAPI   json.RawMessage `json:"fallback_api"`
}

type v103PlaybackMeta struct {
	Definition  v103FlexString `json:"definition"`
	Quality     v103FlexString `json:"quality"`
	QualityDesc v103FlexString `json:"quality_desc"`
	Codec       v103FlexString `json:"codec_type"`
	Width       v103FlexInt    `json:"vwidth"`
	Height      v103FlexInt    `json:"vheight"`
	WidthAlt    v103FlexInt    `json:"width"`
	HeightAlt   v103FlexInt    `json:"height"`
	Bitrate     v103FlexInt64  `json:"bitrate"`
	Size        v103FlexInt64  `json:"size"`
	VType       v103FlexString `json:"vtype"`
}

func parseV103PlaybackMeta(raw json.RawMessage) v103PlaybackMeta {
	var meta v103PlaybackMeta
	object, err := v103PlaybackObject(raw)
	if err != nil {
		return meta
	}
	_ = json.Unmarshal(object, &meta)
	return meta
}

func v103PlaybackEntry(raw []byte, episodeID string) (map[string]json.RawMessage, map[string]json.RawMessage, error) {
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return nil, nil, fmt.Errorf("decode playback response envelope: %w", err)
	}
	if code, err := v103WireString(envelope["code"]); err != nil {
		return nil, nil, err
	} else if code != "" && code != "0" {
		kind := PlaybackFailureProtocol
		if code == "110001" {
			kind = PlaybackFailureDeviceRejected
		}
		return nil, nil, NewPlaybackProtocolError(kind, fmt.Errorf("playback service returned code %s", code))
	}
	var data map[string]json.RawMessage
	if err := json.Unmarshal(envelope["data"], &data); err != nil || len(data) == 0 {
		return nil, nil, errors.New("playback response data is missing or invalid")
	}
	entry := data
	_, hasWrappedModel := data["video_model"]
	_, hasDirectVideoList := data["video_list"]
	_, hasDirectDynamicVideo := data["dynamic_video"]
	selected := hasWrappedModel || hasDirectVideoList || hasDirectDynamicVideo
	if !selected {
		for _, key := range []string{"1", "1004", "video_model_data"} {
			nested := data[key]
			if len(bytes.TrimSpace(nested)) == 0 {
				continue
			}
			groupRaw, groupErr := v103PlaybackObject(nested)
			if groupErr != nil {
				continue
			}
			var grouped map[string]json.RawMessage
			if err := json.Unmarshal(groupRaw, &grouped); err != nil || len(grouped) == 0 {
				continue
			}
			if row := grouped[episodeID]; len(row) > 0 {
				rowRaw, rowErr := v103PlaybackObject(row)
				if rowErr != nil {
					continue
				}
				var decoded map[string]json.RawMessage
				if err := json.Unmarshal(rowRaw, &decoded); err != nil || len(decoded) == 0 {
					continue
				}
				entry = decoded
				selected = true
				break
			}
			if _, hasModel := grouped["video_model"]; hasModel {
				entry = grouped
				selected = true
				break
			}
		}
	}
	if !selected {
		row := data[episodeID]
		if len(row) == 0 {
			return nil, nil, errors.New("playback response does not contain the requested episode")
		}
		rowRaw, rowErr := v103PlaybackObject(row)
		if rowErr != nil {
			return nil, nil, errors.New("playback episode entry is invalid")
		}
		var decoded map[string]json.RawMessage
		if err := json.Unmarshal(rowRaw, &decoded); err != nil || len(decoded) == 0 {
			return nil, nil, errors.New("playback episode entry is invalid")
		}
		entry = decoded
	}
	return entry, envelope, nil
}

func v103PlaybackObject(raw json.RawMessage) ([]byte, error) {
	trimmed := bytes.TrimSpace(raw)
	for depth := 0; depth < 4 && len(trimmed) > 0 && trimmed[0] == '"'; depth++ {
		var value string
		if err := json.Unmarshal(trimmed, &value); err != nil {
			return nil, errors.New("playback object string is invalid")
		}
		trimmed = bytes.TrimSpace([]byte(value))
	}
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return nil, errors.New("playback value is not an object")
	}
	return trimmed, nil
}

func v103PlaybackUnwrapJSON(raw json.RawMessage) (json.RawMessage, error) {
	trimmed := bytes.TrimSpace(raw)
	for depth := 0; depth < 4 && len(trimmed) > 0 && trimmed[0] == '"'; depth++ {
		var value string
		if err := json.Unmarshal(trimmed, &value); err != nil {
			return nil, errors.New("playback encoded JSON string is invalid")
		}
		trimmed = bytes.TrimSpace([]byte(value))
	}
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	if trimmed[0] == '"' {
		return nil, errors.New("playback encoded JSON nesting exceeds the accepted limit")
	}
	return trimmed, nil
}

func v103PlaybackCollectionEmpty(raw json.RawMessage) bool {
	value, err := v103PlaybackUnwrapJSON(raw)
	if err != nil || len(value) == 0 {
		return true
	}
	return bytes.Equal(value, []byte("null")) ||
		bytes.Equal(value, []byte("[]")) ||
		bytes.Equal(value, []byte("{}"))
}

func v103PlaybackItems(raw json.RawMessage) ([]v103PlaybackWireItem, error) {
	if v103PlaybackCollectionEmpty(raw) {
		return nil, nil
	}
	return v103PlaybackRawItems(raw, "")
}

func v103PlaybackRawItems(raw json.RawMessage, definition string) ([]v103PlaybackWireItem, error) {
	trimmed, unwrapErr := v103PlaybackUnwrapJSON(raw)
	if unwrapErr != nil {
		return nil, unwrapErr
	}
	trimmed = bytes.TrimSpace(trimmed)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) ||
		bytes.Equal(trimmed, []byte("[]")) || bytes.Equal(trimmed, []byte("{}")) {
		return nil, nil
	}
	var list []json.RawMessage
	if trimmed[0] == '[' {
		if err := json.Unmarshal(trimmed, &list); err != nil {
			return nil, errors.New("playback video list is invalid")
		}
		if len(list) > v103PlaybackMaxRepresentations {
			return nil, errors.New("playback response exceeds the 32-representation limit")
		}
		items := make([]v103PlaybackWireItem, 0, len(list))
		for _, rawItem := range list {
			itemRaw, err := v103PlaybackObject(rawItem)
			if err != nil {
				return nil, errors.New("playback representation is invalid")
			}
			var item v103PlaybackWireItem
			if err := json.Unmarshal(itemRaw, &item); err != nil {
				return nil, errors.New("playback representation is invalid")
			}
			meta := parseV103PlaybackMeta(item.Meta)
			if definition != "" && item.Definition.String() == "" && meta.Definition.String() == "" {
				item.Definition = v103FlexString(definition)
			}
			items = append(items, item)
		}
		return items, nil
	}
	if trimmed[0] != '{' {
		return nil, errors.New("playback video list is neither array nor object")
	}
	if err := preflightV103PlaybackMapItems(trimmed); err != nil {
		return nil, err
	}
	var keyed map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &keyed); err != nil {
		return nil, errors.New("playback video map is invalid")
	}
	keys := make([]string, 0, len(keyed))
	for key := range keyed {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	items := make([]v103PlaybackWireItem, 0, len(keys))
	for _, key := range keys {
		itemRaw, err := v103PlaybackObject(keyed[key])
		if err != nil {
			return nil, errors.New("playback representation is invalid")
		}
		var item v103PlaybackWireItem
		if err := json.Unmarshal(itemRaw, &item); err != nil {
			return nil, errors.New("playback representation is invalid")
		}
		meta := parseV103PlaybackMeta(item.Meta)
		if item.Definition.String() == "" && meta.Definition.String() == "" {
			if definition != "" {
				item.Definition = v103FlexString(definition)
			} else {
				item.Definition = v103FlexString(key)
			}
		}
		items = append(items, item)
	}
	return items, nil
}

func preflightV103PlaybackMapItems(raw []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	token, err := decoder.Token()
	if err != nil || token != json.Delim('{') {
		return errors.New("playback video map is invalid")
	}
	count := 0
	for decoder.More() {
		if _, err := decoder.Token(); err != nil {
			return errors.New("playback video map is invalid")
		}
		count++
		if count > v103PlaybackMaxRepresentations {
			return errors.New("playback response exceeds the 32-representation limit")
		}
		if err := skipV103JSONValue(decoder); err != nil {
			return errors.New("playback video map is invalid")
		}
	}
	if closing, err := decoder.Token(); err != nil || closing != json.Delim('}') {
		return errors.New("playback video map is invalid")
	}
	if _, err := decoder.Token(); err != io.EOF {
		return errors.New("playback video map is invalid")
	}
	return nil
}

type v103PlaybackWireItem struct {
	MainURL       json.RawMessage `json:"main_url"`
	BackupURL     json.RawMessage `json:"backup_url"`
	BackupURL1    json.RawMessage `json:"backup_url_1"`
	BackupURL2    json.RawMessage `json:"backup_url_2"`
	BackupURL3    json.RawMessage `json:"backup_url_3"`
	BackupPlayURL json.RawMessage `json:"BackupPlayUrl"`
	BackupURLList json.RawMessage `json:"backup_url_list"`
	HLS           json.RawMessage `json:"hls"`
	M3U8          string          `json:"m3u8"`
	Encrypt       json.RawMessage `json:"encrypt"`
	EncryptInfo   json.RawMessage `json:"encrypt_info"`
	GearDESKey    string          `json:"gear_des_key"`
	SpadeA        string          `json:"spade_a"`
	KID           string          `json:"kid"`
	CheckInfo     json.RawMessage `json:"check_info"`
	Encryption    v103FlexString  `json:"encryption_method"`
	Definition    v103FlexString  `json:"definition"`
	Quality       v103FlexString  `json:"quality"`
	QualityDesc   v103FlexString  `json:"quality_desc"`
	Codec         v103FlexString  `json:"codec_type"`
	Width         v103FlexInt     `json:"vwidth"`
	Height        v103FlexInt     `json:"vheight"`
	WidthAlt      v103FlexInt     `json:"width"`
	HeightAlt     v103FlexInt     `json:"height"`
	Bitrate       v103FlexInt64   `json:"bitrate"`
	Size          v103FlexInt64   `json:"size"`
	VType         v103FlexString  `json:"vtype"`
	Meta          json.RawMessage `json:"video_meta"`
}

func v103PlaybackRawStrings(raw json.RawMessage) []string {
	return v103PlaybackRawStringsDepth(raw, 0)
}

func v103PlaybackRawStringsDepth(raw json.RawMessage, depth int) []string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) || depth > 4 {
		return nil
	}
	const maxCandidates = 32
	switch trimmed[0] {
	case '"':
		var value string
		if json.Unmarshal(trimmed, &value) != nil {
			return nil
		}
		value = strings.TrimSpace(value)
		if value == "" {
			return nil
		}
		nested := bytes.TrimSpace([]byte(value))
		if len(nested) > 0 && (nested[0] == '[' || nested[0] == '{' || nested[0] == '"') {
			return v103PlaybackRawStringsDepth(json.RawMessage(nested), depth+1)
		}
		return []string{value}
	case '[':
		var items []json.RawMessage
		if json.Unmarshal(trimmed, &items) != nil || len(items) > maxCandidates {
			return nil
		}
		out := make([]string, 0, len(items))
		for _, item := range items {
			for _, value := range v103PlaybackRawStringsDepth(item, depth+1) {
				if len(out) >= maxCandidates {
					return out
				}
				out = append(out, value)
			}
		}
		return out
	case '{':
		var object map[string]json.RawMessage
		if json.Unmarshal(trimmed, &object) != nil {
			return nil
		}
		for _, name := range []string{"url", "main_url", "url_list"} {
			if values := v103PlaybackRawStringsDepth(object[name], depth+1); len(values) > 0 {
				return values
			}
		}
	}
	return nil
}

func (item v103PlaybackWireItem) toCandidate(seed string) (PlaybackStreamCandidate, error) {
	meta := parseV103PlaybackMeta(item.Meta)
	stream := PlaybackStreamCandidate{
		Definition: firstV103NonEmpty(meta.Definition.String(), item.Definition.String()),
		Quality:    firstV103NonEmpty(meta.Quality.String(), item.Quality.String(), meta.QualityDesc.String(), item.QualityDesc.String()),
		Codec:      firstV103NonEmpty(meta.Codec.String(), item.Codec.String()),
		Width:      firstNonZero(firstNonZero(int(meta.Width), int(meta.WidthAlt)), firstNonZero(int(item.WidthAlt), int(item.Width))),
		Height:     firstNonZero(firstNonZero(int(meta.Height), int(meta.HeightAlt)), firstNonZero(int(item.HeightAlt), int(item.Height))),
		Bitrate:    firstNonZeroInt64(int64(meta.Bitrate), int64(item.Bitrate)),
		Size:       firstNonZeroInt64(int64(meta.Size), int64(item.Size)),
		HLS:        v103PlaybackTruthy(item.HLS) || strings.TrimSpace(item.M3U8) != "" || strings.EqualFold(item.VType.String(), "m3u8"),
		DASH:       strings.EqualFold(firstV103NonEmpty(meta.VType.String(), item.VType.String()), "dash"),
	}
	seen := make(map[string]struct{}, 4)
	for _, rawURL := range []json.RawMessage{item.MainURL, item.BackupURL, item.BackupURL1, item.BackupURL2, item.BackupURL3, item.BackupPlayURL, item.BackupURLList} {
		for _, value := range v103PlaybackRawStrings(rawURL) {
			decoded, err := decodeV103PlaybackMediaURL(value, seed)
			if err != nil {
				continue
			}
			if _, ok := seen[decoded]; ok {
				continue
			}
			seen[decoded] = struct{}{}
			if stream.URL == "" {
				stream.URL = decoded
			} else if stream.BackupURL == "" {
				stream.BackupURL = decoded
			}
		}
	}
	if rawURL := strings.TrimSpace(item.M3U8); rawURL != "" {
		if decoded, err := decodeV103PlaybackMediaURL(rawURL, seed); err == nil {
			if _, ok := seen[decoded]; !ok {
				if stream.URL == "" {
					stream.URL = decoded
				} else if stream.BackupURL == "" && stream.URL != decoded {
					stream.BackupURL = decoded
				}
			}
		}
	}
	info := struct {
		Encrypt          bool   `json:"encrypt"`
		EncryptionMethod string `json:"encryption_method"`
		KID              string `json:"kid"`
		SpadeA           string `json:"spade_a"`
	}{}
	encryptInfo := bytes.TrimSpace(item.EncryptInfo)
	if len(encryptInfo) > 0 && encryptInfo[0] == '{' {
		if err := json.Unmarshal(encryptInfo, &info); err != nil {
			return PlaybackStreamCandidate{}, errors.New("playback encryption metadata is invalid")
		}
	} else if len(encryptInfo) > 0 &&
		!bytes.Equal(encryptInfo, []byte("null")) &&
		!bytes.Equal(encryptInfo, []byte(`""`)) &&
		!bytes.Equal(encryptInfo, []byte("{}")) &&
		!bytes.Equal(encryptInfo, []byte("[]")) {
		info.Encrypt = true
	}
	// gear_des_key and check_info are legacy rendition metadata, not DRM markers.
	stream.Protected = info.Encrypt || info.EncryptionMethod != "" || info.KID != "" || info.SpadeA != "" ||
		item.SpadeA != "" || item.KID != "" || item.Encryption.String() != "" || v103PlaybackTruthy(item.Encrypt)
	stream.Encryption = firstV103NonEmpty(item.Encryption.String(), info.EncryptionMethod)
	if stream.Protected {
		if stream.Encryption == "" {
			return PlaybackStreamCandidate{}, errors.New("protected playback stream is missing encryption_method")
		}
		wrapped := firstV103NonEmpty(info.SpadeA, item.SpadeA)
		if wrapped == "" {
			return PlaybackStreamCandidate{}, errors.New("protected playback stream is missing spade_a")
		}
		key, err := NewPlaybackKeyMaterial(wrapped)
		if err != nil {
			return PlaybackStreamCandidate{}, errors.New("protected playback stream has invalid wrapped key material")
		}
		stream.KeyMaterial = key
	}
	return stream, nil
}

func v103PlaybackTruthy(raw json.RawMessage) bool {
	value := bytes.TrimSpace(raw)
	if len(value) == 0 || bytes.Equal(value, []byte("null")) || bytes.Equal(value, []byte("{}")) || bytes.Equal(value, []byte("[]")) {
		return false
	}
	if len(value) > 0 && value[0] == '"' {
		var text string
		if json.Unmarshal(value, &text) == nil {
			switch strings.ToLower(strings.TrimSpace(text)) {
			case "", "0", "false", "null":
				return false
			default:
				return true
			}
		}
	}
	switch strings.ToLower(string(value)) {
	case "false", "0", "null":
		return false
	default:
		return true
	}
}

func v103PlaybackFallbackValue(raw json.RawMessage) string {
	return v103PlaybackFallbackValueDepth(raw, 0)
}

func v103PlaybackFallbackValueDepth(raw json.RawMessage, depth int) string {
	if depth > 4 {
		return ""
	}
	value := bytes.TrimSpace(raw)
	if len(value) == 0 || bytes.Equal(value, []byte("null")) {
		return ""
	}
	if value[0] == '"' {
		var text string
		if json.Unmarshal(value, &text) != nil {
			return ""
		}
		text = strings.TrimSpace(text)
		if strings.HasPrefix(strings.ToLower(text), "https://") {
			return text
		}
		if len(text) > 0 && (text[0] == '{' || text[0] == '[' || text[0] == '"') {
			return v103PlaybackFallbackValueDepth([]byte(text), depth+1)
		}
		return ""
	}
	if value[0] == '{' {
		var fields map[string]json.RawMessage
		if json.Unmarshal(value, &fields) == nil {
			return v103PlaybackFallbackValueDepth(fields["fallback_api"], depth+1)
		}
	}
	if value[0] == '[' {
		var list []json.RawMessage
		if json.Unmarshal(value, &list) == nil {
			for _, item := range list {
				if result := v103PlaybackFallbackValueDepth(item, depth+1); result != "" {
					return result
				}
			}
		}
	}
	return ""
}

func firstV103PlaybackExpiry(values ...json.RawMessage) (int64, error) {
	for _, raw := range values {
		value := bytes.TrimSpace(raw)
		if len(value) == 0 || bytes.Equal(value, []byte("null")) {
			continue
		}
		text, err := v103WireString(value)
		if err != nil || text == "" {
			return 0, errors.New("playback expiry value is invalid")
		}
		parsed, err := strconv.ParseInt(text, 10, 64)
		if err != nil || parsed < 0 {
			return 0, errors.New("playback expiry value is invalid")
		}
		if parsed > 0 {
			return parsed, nil
		}
	}
	return 0, nil
}

func firstV103NonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func firstNonZero(left, right int) int {
	if left != 0 {
		return left
	}
	return right
}

func firstNonZeroInt64(left, right int64) int64 {
	if left != 0 {
		return left
	}
	return right
}

// v103PlaybackURL decodes clear, base64 and key_seed-protected playback URLs.
// The envelope and key derivation match the Apache-2.0 v1.0.3 reference
// implementation; see docs/compatibility/2026-12-03-playback-m3-research.md.
func decodeV103PlaybackMediaURL(value, seed string) (string, error) {
	return v103media.DecodePlaybackURL(value, seed)
}
