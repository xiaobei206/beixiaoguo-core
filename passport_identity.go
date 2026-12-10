package core

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/xiaobei206/beixiaoguo-core/internal/passport"
)

const (
	miniReelRegisterOrigin   = "https://log5-applog-lq.fqnovel.com"
	miniReelActivationOrigin = "https://log5-applog-lf.fqnovel.com"
	miniReelRegisterPath     = "/service/2/device_register/"
	miniReelActivationPath   = "/service/2/app_alert_check/"
	miniReelVersionCode      = 74332
	miniReelVersionName      = "7.4.3.32"
	miniReelPackage          = "com.phoenix.read"
	miniReelAppName          = "phoenix"
)

// passportMiniReelIdentityProvider creates a separate ephemeral playback
// identity. It never loads or persists catalog ProfileStore identifiers.
type passportMiniReelIdentityProvider struct {
	random            io.Reader
	activationTimeout time.Duration
}

var _ playbackIdentityProvider = passportMiniReelIdentityProvider{}

func (p passportMiniReelIdentityProvider) entropy() io.Reader {
	if p.random != nil {
		return p.random
	}
	return rand.Reader
}

func (p passportMiniReelIdentityProvider) effectiveActivationTimeout() time.Duration {
	if p.activationTimeout > 0 {
		return p.activationTimeout
	}
	return 4 * time.Second
}

func (p passportMiniReelIdentityProvider) RefreshPlaybackIdentity(
	now time.Time,
	device DeviceDescriptor,
	exchange playbackIdentityExchange,
) (playbackIdentity, error) {
	if exchange == nil || now.IsZero() {
		return playbackIdentity{}, errors.New("Passport identity refresh requires a timestamp and exchange")
	}
	local, err := NewAnonymousDeviceProfile(device, p.entropy(), func() time.Time { return now })
	if err != nil {
		return playbackIdentity{}, errors.New("unable to create anonymous Passport identity")
	}
	var seed [32]byte
	if _, err := io.ReadFull(p.entropy(), seed[:]); err != nil {
		return playbackIdentity{}, errors.New("unable to generate Passport session seed")
	}
	var nonceBytes [2]byte
	if _, err := io.ReadFull(p.entropy(), nonceBytes[:]); err != nil {
		return playbackIdentity{}, errors.New("unable to generate Passport request nonce")
	}
	nonce := binary.LittleEndian.Uint16(nonceBytes[:])

	register, err := buildPassportMiniReelRegistration(local, now, seed[:], nonce)
	if err != nil {
		return playbackIdentity{}, err
	}
	status, body, err := exchange(register)
	if err != nil {
		return playbackIdentity{}, err
	}
	registered, err := parsePassportMiniReelRegistration(status, body)
	if err != nil {
		return playbackIdentity{}, err
	}
	identity := playbackIdentity{
		DeviceID: registered.DeviceID, InstallID: registered.InstallID,
		CDID: local.CDID, OpenUDID: local.OpenUDID, ClientUDID: local.ClientUDID,
		EGDI: registered.KlinkEGDI,
	}
	if !identity.valid() {
		return playbackIdentity{}, NewPlaybackProtocolError(
			PlaybackFailureInvalidResponse, errors.New("Passport registration returned an invalid identity"))
	}

	// The reference client performs this activation as best effort. Keep it
	// inside Core's bounded exchange callback; playback remains usable if the
	// optional activation endpoint is unavailable.
	activation, cancel, activationErr := buildPassportMiniReelActivation(local.Device, registered, now, p.effectiveActivationTimeout())
	if activationErr == nil {
		_, _, activationErr = exchange(activation)
		cancel()
	}
	if ErrorCodeOf(activationErr) == CodeCanceled || ErrorCodeOf(activationErr) == CodeRequestBudgetExceeded {
		return playbackIdentity{}, activationErr
	}
	return identity, nil
}

type passportMiniReelRegistration struct {
	DeviceID  string
	InstallID string
	KlinkEGDI string
}

func buildPassportMiniReelRegistration(
	profile DeviceProfile,
	now time.Time,
	seed []byte,
	nonce uint16,
) (*http.Request, error) {
	if err := validateDeviceProfile(profile); err != nil {
		return nil, errors.New("invalid Passport device profile")
	}
	if profile.DeviceID != "" || profile.InstallID != "" || now.IsZero() || len(seed) != 32 {
		return nil, errors.New("invalid Passport registration inputs")
	}
	stamp := now.UnixMilli()
	ts := uint32(stamp / 1000)
	d := profile.Device
	query := url.Values{
		"channel":                 {d.Channel},
		"cdid":                    {profile.CDID},
		"openudid":                {profile.OpenUDID},
		"version_code":            {strconv.Itoa(miniReelVersionCode)},
		"version_name":            {miniReelVersionName},
		"device_platform":         {"android"},
		"os":                      {"android"},
		"ssmix":                   {"a"},
		"device_type":             {d.Model},
		"device_brand":            {d.Brand},
		"language":                {"zh"},
		"os_api":                  {strconv.Itoa(d.OSAPI)},
		"os_version":              {d.OSVersion},
		"manifest_version_code":   {strconv.Itoa(miniReelVersionCode)},
		"resolution":              {d.Resolution},
		"dpi":                     {strconv.Itoa(d.DPI)},
		"update_version_code":     {strconv.Itoa(miniReelVersionCode)},
		"host_abi":                {"arm64-v8a"},
		"dragon_device_type":      {"phone"},
		"pv_player":               {strconv.Itoa(miniReelVersionCode)},
		"compliance_status":       {"0"},
		"need_personal_recommend": {"1"},
		"player_so_load":          {"1"},
		"is_android_pad_screen":   {"0"},
		"tt_data":                 {"a"},
		"ts":                      {strconv.FormatUint(uint64(ts), 10)},
		"_rticket":                {strconv.FormatInt(stamp, 10)},
		"package":                 {miniReelPackage},
	}
	// MiniReel's bootstrap profile deliberately reuses CDID for OAID, and
	// ClientUDID for req_id; it differs from the general device-register profile.
	oaid := map[string]any{
		"req_id": profile.CDID, "hw_id_version_code": "0", "take_ms": "6",
		"is_track_limited": "false", "query_times": "1", "id": profile.CDID,
		"time": strconv.FormatInt(stamp-200, 10),
	}
	plain, err := json.Marshal(map[string]any{
		"magic_tag": "ss_app_log",
		"header": map[string]any{
			"aid":                    8662,
			"access":                 "wifi",
			"app_version":            miniReelVersionName,
			"app_version_minor":      miniReelVersionName,
			"channel":                d.Channel,
			"device_brand":           d.Brand,
			"device_manufacturer":    d.Brand,
			"device_model":           d.Model,
			"device_category":        "phone",
			"device_platform":        "android",
			"os":                     "Android",
			"os_api":                 d.OSAPI,
			"os_version":             d.OSVersion,
			"density_dpi":            d.DPI,
			"display_density":        "xhdpi",
			"resolution":             d.Resolution,
			"language":               "zh",
			"timezone":               8,
			"tz_name":                "Asia/Shanghai",
			"tz_offset":              28800,
			"region":                 "CN",
			"package":                miniReelPackage,
			"version_code":           miniReelVersionCode,
			"manifest_version_code":  miniReelVersionCode,
			"update_version_code":    miniReelVersionCode,
			"apk_first_install_time": stamp,
			"cdid":                   profile.CDID,
			"clientudid":             profile.ClientUDID,
			"openudid":               profile.OpenUDID,
			"cpu_abi":                "arm64-v8a",
			"display_name":           "红果免费短剧",
			"sdk_version":            "3.7.2",
			"sdk_target_version":     29,
			"sdk_flavor":             "china",
			"guest_mode":             0,
			"is_system_app":          0,
			"not_request_sender":     0,
			"oaid_may_support":       true,
			"ipv6_list":              []any{},
			"sim_serial_number":      []any{},
			"device_id":              "0",
			"install_id":             "0",
			"req_id":                 profile.ClientUDID,
			"oaid":                   oaid,
			"custom": map[string]any{
				"is_android_fold": 0, "filter_warn": 0, "web_ua": "",
				"is_android_pad": 0, "client_ipv4": "",
			},
		},
		"_gen_time": stamp,
	})
	if err != nil {
		return nil, errors.New("unable to encode Passport registration payload")
	}
	encoded, err := passport.EncryptTTData(plain, seed)
	if err != nil {
		return nil, errors.New("unable to encrypt Passport registration payload")
	}
	queryString := query.Encode()
	request, err := http.NewRequest(http.MethodPost,
		miniReelRegisterOrigin+miniReelRegisterPath+"?"+queryString, bytes.NewReader(encoded))
	if err != nil {
		return nil, errors.New("unable to build Passport registration request")
	}
	bodyDigest := md5.Sum(encoded)
	request.Header.Set("User-Agent", miniReelUserAgent(d))
	request.Header.Set("Content-Type", "application/octet-stream;tt-data=a")
	request.Header.Set("Accept", "application/json; charset=utf-8,application/x-protobuf")
	request.Header.Set("Content-Encoding", "gzip")
	request.Header.Set("X-Tt-Request-Tag", "t=0;n=1")
	request.Header.Set("Log-Encode-Type", "gzip")
	request.Header.Set("Lc", "102")
	request.Header.Set("Sdk-Version", "2")
	request.Header.Set("Passport-Sdk-Version", "60755")
	request.Header.Set("Passport-Sdk-Settings", "device_transfer_s_0,device_transfer_ab_1")
	request.Header.Set("X-SS-DP", "8662")
	request.Header.Set("X-Vc-Bdturing-Sdk-Version", "4.0.3.cn")
	request.Header.Set("X-Tt-Store-Region", "cn")
	request.Header.Set("X-Tt-Store-Region-Src", "did")
	request.Header.Set("X-Khronos", strconv.FormatUint(uint64(ts), 10))
	request.Header.Set("X-Argus", miniReelArgus(ts))
	request.Header.Set("X-SS-Req-Ticket", strconv.FormatInt(stamp, 10))
	request.Header.Set("X-SS-STUB", hex.EncodeToString(bodyDigest[:]))
	request.Header.Set("X-Gorgon", passport.Gorgon(queryString, encoded, ts, nonce))
	return request, nil
}

func buildPassportMiniReelActivation(
	device DeviceDescriptor,
	registration passportMiniReelRegistration,
	now time.Time,
	timeout time.Duration,
) (*http.Request, context.CancelFunc, error) {
	if now.IsZero() || !validV103SeriesID(registration.DeviceID) || !validV103SeriesID(registration.InstallID) {
		return nil, nil, errors.New("invalid Passport activation inputs")
	}
	query := url.Values{
		"aid":             {"8662"},
		"app_name":        {miniReelAppName},
		"channel":         {device.Channel},
		"device_id":       {registration.DeviceID},
		"iid":             {registration.InstallID},
		"device_platform": {"android"},
		"os":              {"android"},
		"version_code":    {strconv.Itoa(miniReelVersionCode)},
		"version_name":    {miniReelVersionName},
		"_rticket":        {strconv.FormatInt(now.UnixMilli(), 10)},
	}
	if timeout <= 0 {
		timeout = 4 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet,
		miniReelActivationOrigin+miniReelActivationPath+"?"+query.Encode(), nil)
	if err != nil {
		cancel()
		return nil, nil, errors.New("unable to build Passport activation request")
	}
	request.Header.Set("User-Agent", miniReelUserAgent(device))
	request.Header.Set("Accept", "application/json")
	return request, cancel, nil
}

func miniReelUserAgent(device DeviceDescriptor) string {
	return fmt.Sprintf("com.phoenix.read/%d (Linux; U; Android %s; zh_CN; %s; Build/%s;tt-ok/3.12.13.20)",
		miniReelVersionCode, device.OSVersion, device.Model, device.Build)
}

func miniReelArgus(timestamp uint32) string {
	raw := []byte{byte(timestamp), byte(timestamp >> 8), byte(timestamp >> 16), byte(timestamp >> 24)}
	return base64.StdEncoding.EncodeToString(raw)
}

type passportRegistrationHTTPStatusError struct {
	statusCode int
}

func (e *passportRegistrationHTTPStatusError) Error() string {
	if e == nil {
		return "Passport registration returned an HTTP status"
	}
	return fmt.Sprintf("Passport registration returned HTTP status %d", e.statusCode)
}

func parsePassportMiniReelRegistration(statusCode int, body []byte) (passportMiniReelRegistration, error) {
	if statusCode < 200 || statusCode >= 300 {
		return passportMiniReelRegistration{}, &passportRegistrationHTTPStatusError{statusCode: statusCode}
	}
	if len(body) == 0 {
		return passportMiniReelRegistration{}, NewPlaybackProtocolError(
			PlaybackFailureEmptyResponse, errors.New("Passport registration returned an empty response"))
	}
	plain := body
	if bytes.HasPrefix(body, []byte{0x74, 0x63, 0x05, 0x10, 0x00, 0x00}) {
		decoded, err := passport.DecryptTTData(body)
		if err != nil {
			return passportMiniReelRegistration{}, NewPlaybackProtocolError(
				PlaybackFailureInvalidResponse, errors.New("Passport registration response could not be decoded"))
		}
		plain = decoded
	}
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(plain, &envelope); err != nil {
		return passportMiniReelRegistration{}, NewPlaybackProtocolError(
			PlaybackFailureInvalidResponse, errors.New("Passport registration response is not valid JSON"))
	}
	code, err := miniReelWireString(envelope["code"])
	if err != nil {
		return passportMiniReelRegistration{}, NewPlaybackProtocolError(
			PlaybackFailureInvalidResponse, errors.New("Passport registration business code is invalid"))
	}
	if code != "" && code != "0" {
		return passportMiniReelRegistration{}, NewPlaybackProtocolError(
			PlaybackFailureDeviceRejected, errors.New("Passport registration was rejected by the service"))
	}
	deviceID, err := miniReelWireString(envelope["device_id_str"])
	if err != nil {
		return passportMiniReelRegistration{}, NewPlaybackProtocolError(
			PlaybackFailureInvalidResponse, errors.New("Passport registration device identity is invalid"))
	}
	if deviceID == "" {
		deviceID, err = miniReelWireString(envelope["device_id"])
		if err != nil {
			return passportMiniReelRegistration{}, NewPlaybackProtocolError(
				PlaybackFailureInvalidResponse, errors.New("Passport registration device identity is invalid"))
		}
	}
	installID, err := miniReelWireString(envelope["install_id_str"])
	if err != nil {
		return passportMiniReelRegistration{}, NewPlaybackProtocolError(
			PlaybackFailureInvalidResponse, errors.New("Passport registration install identity is invalid"))
	}
	if installID == "" {
		installID, err = miniReelWireString(envelope["install_id"])
		if err != nil {
			return passportMiniReelRegistration{}, NewPlaybackProtocolError(
				PlaybackFailureInvalidResponse, errors.New("Passport registration install identity is invalid"))
		}
	}
	if !validV103SeriesID(deviceID) || !validV103SeriesID(installID) {
		return passportMiniReelRegistration{}, NewPlaybackProtocolError(
			PlaybackFailureInvalidResponse, errors.New("Passport registration did not return a numeric identity pair"))
	}
	egdi, err := miniReelWireString(envelope["klink_egdi"])
	if err != nil {
		return passportMiniReelRegistration{}, NewPlaybackProtocolError(
			PlaybackFailureInvalidResponse, errors.New("Passport registration EGDI is invalid"))
	}
	if egdi == "" {
		egdi, err = miniReelWireString(envelope["egdi"])
	}
	if err != nil || len(egdi) > 4096 || hasControlChars(egdi) || strings.Contains(egdi, ";") {
		return passportMiniReelRegistration{}, NewPlaybackProtocolError(
			PlaybackFailureInvalidResponse, errors.New("Passport registration EGDI is invalid"))
	}
	return passportMiniReelRegistration{DeviceID: deviceID, InstallID: installID, KlinkEGDI: egdi}, nil
}

func miniReelWireString(raw json.RawMessage) (string, error) {
	if len(bytes.TrimSpace(raw)) == 0 || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return "", nil
	}
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		return text, nil
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return "", errors.New("invalid Passport response field")
	}
	if number, ok := value.(json.Number); ok {
		return number.String(), nil
	}
	return "", errors.New("Passport response field must be a string or number")
}

func defaultPassportIdentityPlaybackProtocol(protocol PlaybackProtocol) bool {
	var adapter V103PlaybackProtocol
	switch value := protocol.(type) {
	case V103PlaybackProtocol:
		adapter = value
	case *V103PlaybackProtocol:
		if value == nil {
			return false
		}
		adapter = *value
	default:
		return false
	}
	origin := strings.TrimRight(strings.TrimSpace(adapter.APIOrigin), "/")
	return (origin == "" || origin == defaultV103APIOrigin) &&
		(adapter.DeviceType == "" || adapter.DeviceType == "phone") &&
		adapter.effectiveContentType() == 1
}
