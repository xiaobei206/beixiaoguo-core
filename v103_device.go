package core

import (
	"bytes"
	"compress/gzip"
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	defaultV103RegisterOrigin = "https://log5-applog-lq.fqnovel.com"
	v103RegisterPath          = "/service/2/device_register/"
	v103ActivationOrigin      = "https://log5-applog-lf.fqnovel.com"
	v103ActivationPath        = "/service/2/app_alert_check/"
)

// V103DeviceProtocol builds and parses the v1.0.3 anonymous device
// registration contract and the pinned OpenHongguo app-alert activation
// contract. The activation origin is configurable for controlled deployments
// and tests; successful activation follows the reference's HTTP 200 rule.
type V103DeviceProtocol struct {
	RegisterOrigin   string
	ActivationOrigin string
}

var _ DeviceProtocol = V103DeviceProtocol{}

// BuildRegistrationRequest constructs POST /service/2/device_register/ with
// the ordered ss_app_log -> gzip -> tt-data envelope. It performs no I/O.
func (p V103DeviceProtocol) BuildRegistrationRequest(profile DeviceProfile, now time.Time) (*http.Request, error) {
	if err := validateDeviceProfile(profile); err != nil {
		return nil, fmt.Errorf("invalid anonymous device profile: %w", err)
	}
	if profile.DeviceID != "" || profile.InstallID != "" {
		return nil, errors.New("registration is only valid for an unregistered profile")
	}
	if now.IsZero() {
		return nil, errors.New("registration timestamp is required")
	}
	body, err := buildV103RegistrationBody(profile, now)
	if err != nil {
		return nil, err
	}
	return p.buildV103DeviceRegisterRequest(profile, body)
}

// BuildHeartbeatRequest reuses device_register with the existing server-issued
// identity pair. It never sends placeholder IDs or generates replacement IDs.
func (p V103DeviceProtocol) BuildHeartbeatRequest(profile DeviceProfile, now time.Time) (*http.Request, error) {
	if err := validateDeviceProfile(profile); err != nil {
		return nil, fmt.Errorf("invalid device profile for heartbeat: %w", err)
	}
	if !validV103SeriesID(profile.DeviceID) || !validV103SeriesID(profile.InstallID) {
		return nil, errors.New("heartbeat requires the existing registered identity pair")
	}
	if now.IsZero() {
		return nil, errors.New("heartbeat timestamp is required")
	}
	body, err := buildV103DeviceRegisterBody(profile, profile.DeviceID, profile.InstallID, now)
	if err != nil {
		return nil, err
	}
	return p.buildV103DeviceRegisterRequest(profile, body)
}

func (p V103DeviceProtocol) buildV103DeviceRegisterRequest(profile DeviceProfile, body []byte) (*http.Request, error) {
	origin, err := v103DeviceOrigin(p.RegisterOrigin, defaultV103RegisterOrigin)
	if err != nil {
		return nil, err
	}
	query := url.Values{}
	query.Set("req_id", profile.RequestID)
	query.Set("tt_data", "a")
	origin.Path = v103RegisterPath
	origin.RawPath = ""
	origin.RawQuery = query.Encode()
	request, err := http.NewRequest(http.MethodPost, origin.String(), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", v103UserAgent(profile.Device))
	request.Header.Set("Content-Type", "application/octet-stream;tt-data=a")
	request.Header.Set("log-encode-type", "gzip")
	request.Header.Set("sdk-version", "2")
	request.Header.Set("passport-sdk-version", "5051452")
	request.Header.Set("x-vc-bdturing-sdk-version", "4.0.3.cn")
	request.Header.Set("x-ss-dp", v103AID)
	sum := md5.Sum(body)
	request.Header.Set("X-SS-STUB", strings.ToUpper(hex.EncodeToString(sum[:])))
	return request, nil
}

// ParseRegistrationResponse reads the v1.0.3 identity fields. device_token is
// intentionally ignored; only the anonymous identity pair and optional EGDI
// are retained.
func (p V103DeviceProtocol) ParseRegistrationResponse(statusCode int, body []byte) (RegistrationResult, error) {
	if statusCode < 200 || statusCode >= 300 {
		return RegistrationResult{}, fmt.Errorf("unexpected registration HTTP status %d", statusCode)
	}
	var envelope struct {
		Code      json.RawMessage `json:"code"`
		DeviceID  json.RawMessage `json:"device_id_str"`
		InstallID json.RawMessage `json:"install_id_str"`
		KlinkEGDI json.RawMessage `json:"klink_egdi"`
		EGDI      json.RawMessage `json:"egdi"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return RegistrationResult{}, fmt.Errorf("decode registration response: %w", err)
	}
	code, err := v103WireString(envelope.Code)
	if err != nil {
		return RegistrationResult{}, err
	}
	if code != "" && code != "0" {
		return RegistrationResult{}, fmt.Errorf("registration returned service code %s", code)
	}
	deviceID, err := v103WireString(envelope.DeviceID)
	if err != nil {
		return RegistrationResult{}, fmt.Errorf("decode registration device ID: %w", err)
	}
	installID, err := v103WireString(envelope.InstallID)
	if err != nil {
		return RegistrationResult{}, fmt.Errorf("decode registration install ID: %w", err)
	}
	if !validV103SeriesID(deviceID) || !validV103SeriesID(installID) {
		return RegistrationResult{}, errors.New("registration response did not contain a valid numeric identity pair")
	}
	egdi, err := v103FirstWireString(envelope.KlinkEGDI, envelope.EGDI)
	if err != nil {
		return RegistrationResult{}, fmt.Errorf("decode registration EGDI: %w", err)
	}
	if len(egdi) > 4096 || hasControlChars(egdi) {
		return RegistrationResult{}, errors.New("registration response contains an invalid EGDI")
	}
	return RegistrationResult{DeviceID: deviceID, InstallID: installID, KlinkEGDI: egdi}, nil
}

// BuildActivationRequest constructs the app-alert activation GET observed in
// openhongguo v1.0.3 sdk/client.go. Core owns bounded I/O and redirect policy.
func (p V103DeviceProtocol) BuildActivationRequest(profile DeviceProfile, now time.Time) (*http.Request, error) {
	if err := validateDeviceProfile(profile); err != nil {
		return nil, fmt.Errorf("invalid device profile for activation: %w", err)
	}
	if !validV103SeriesID(profile.DeviceID) || !validV103SeriesID(profile.InstallID) {
		return nil, errors.New("activation requires the existing registered identity pair")
	}
	if now.IsZero() {
		return nil, errors.New("activation timestamp is required")
	}
	origin, err := v103DeviceOrigin(p.ActivationOrigin, v103ActivationOrigin)
	if err != nil {
		return nil, err
	}
	query := url.Values{
		"aid":             {v103AID},
		"app_name":        {v103AppName},
		"channel":         {profile.Device.Channel},
		"device_id":       {profile.DeviceID},
		"iid":             {profile.InstallID},
		"device_platform": {"android"},
		"os":              {"android"},
		"version_code":    {v103VersionCode},
		"version_name":    {v103VersionName},
		"_rticket":        {strconv.FormatInt(now.UnixMilli(), 10)},
	}
	origin.Path = v103ActivationPath
	origin.RawPath = ""
	origin.RawQuery = query.Encode()
	request, err := http.NewRequest(http.MethodGet, origin.String(), nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", v103UserAgent(profile.Device))
	request.Header.Set("Accept", "application/json")
	return request, nil
}

// validateActivationResponse mirrors the pinned OpenHongguo v1.0.7
// sdk/client.go behavior: only HTTP 200 marks the identity activated. The
// reference logs the response byte count but does not parse the response body.
func (p V103DeviceProtocol) validateActivationResponse(statusCode int, _ []byte) error {
	if statusCode != http.StatusOK {
		return fmt.Errorf("activation returned HTTP %d; expected 200", statusCode)
	}
	return nil
}

func v103DeviceOrigin(configured, defaultOrigin string) (*url.URL, error) {
	value := strings.TrimRight(strings.TrimSpace(configured), "/")
	if value == "" {
		value = defaultOrigin
	}
	u, err := url.Parse(value)
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" ||
		(u.Path != "" && u.Path != "/") {
		return nil, errors.New("device origin must be an HTTP(S) origin without path, query, userinfo or fragment")
	}
	if u.Scheme != "https" && !(u.Scheme == "http" && isLoopbackHost(u.Hostname())) {
		return nil, errors.New("device origin requires HTTPS outside loopback tests")
	}
	u.Path = ""
	return u, nil
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

type v103BootstrapOAID struct {
	ReqID           string `json:"req_id"`
	HWIDVersionCode string `json:"hw_id_version_code"`
	TakeMS          string `json:"take_ms"`
	IsTrackLimited  string `json:"is_track_limited"`
	QueryTimes      string `json:"query_times"`
	ID              string `json:"id"`
	Time            string `json:"time"`
}

type v103RegisterHeader struct {
	DisplayName         string            `json:"display_name"`
	UpdateVersionCode   int               `json:"update_version_code"`
	ManifestVersionCode int               `json:"manifest_version_code"`
	AppVersionMinor     string            `json:"app_version_minor"`
	AID                 int               `json:"aid"`
	Channel             string            `json:"channel"`
	Package             string            `json:"package"`
	AppVersion          string            `json:"app_version"`
	VersionCode         int               `json:"version_code"`
	OS                  string            `json:"os"`
	OSVersion           string            `json:"os_version"`
	OSAPI               int               `json:"os_api"`
	DeviceModel         string            `json:"device_model"`
	DeviceBrand         string            `json:"device_brand"`
	DeviceManufacturer  string            `json:"device_manufacturer"`
	CPUABI              string            `json:"cpu_abi"`
	Language            string            `json:"language"`
	Timezone            int               `json:"timezone"`
	Access              string            `json:"access"`
	Region              string            `json:"region"`
	TZName              string            `json:"tz_name"`
	TZOffset            int               `json:"tz_offset"`
	CDID                string            `json:"cdid"`
	OpenUDID            string            `json:"openudid"`
	ClientUDID          string            `json:"clientudid"`
	IPv6List            []any             `json:"ipv6_list"`
	SIMSerialNumber     []any             `json:"sim_serial_number"`
	OAID                v103BootstrapOAID `json:"oaid"`
	OAIDMaySupport      bool              `json:"oaid_may_support"`
	ReqID               string            `json:"req_id"`
	DevicePlatform      string            `json:"device_platform"`
	GuestMode           int               `json:"guest_mode"`
	IsSystemApp         int               `json:"is_system_app"`
	SDKFlavor           string            `json:"sdk_flavor"`
	DeviceID            string            `json:"device_id"`
	InstallID           string            `json:"install_id"`
}

type v103RegistrationEnvelope struct {
	MagicTag  string             `json:"magic_tag"`
	Header    v103RegisterHeader `json:"header"`
	Generated int64              `json:"_gen_time"`
}

func buildV103RegistrationBody(profile DeviceProfile, generatedAt time.Time) ([]byte, error) {
	return buildV103DeviceRegisterBody(profile, "0", "0", generatedAt)
}

func buildV103DeviceRegisterBody(profile DeviceProfile, deviceID, installID string, generatedAt time.Time) ([]byte, error) {
	d := profile.Device
	issuedAt := generatedAt.Add(-200 * time.Millisecond)
	header := v103RegisterHeader{
		DisplayName:         "红果免费短剧",
		UpdateVersionCode:   73932,
		ManifestVersionCode: 73932,
		AppVersionMinor:     v103VersionName,
		AID:                 8662,
		Channel:             d.Channel,
		Package:             v103Package,
		AppVersion:          v103VersionName,
		VersionCode:         73932,
		OS:                  "Android",
		OSVersion:           d.OSVersion,
		OSAPI:               d.OSAPI,
		DeviceModel:         d.Model,
		DeviceBrand:         d.Brand,
		DeviceManufacturer:  d.Brand,
		CPUABI:              "arm64-v8a",
		Language:            "zh",
		Timezone:            8,
		Access:              "wifi",
		Region:              "CN",
		TZName:              "Asia/Shanghai",
		TZOffset:            28800,
		CDID:                profile.CDID,
		OpenUDID:            profile.OpenUDID,
		ClientUDID:          profile.ClientUDID,
		IPv6List:            []any{},
		SIMSerialNumber:     []any{},
		OAID: v103BootstrapOAID{
			ReqID:           profile.OAID,
			HWIDVersionCode: "0",
			TakeMS:          "6",
			IsTrackLimited:  "false",
			QueryTimes:      "1",
			ID:              profile.OAID,
			Time:            strconv.FormatInt(issuedAt.UnixMilli(), 10),
		},
		OAIDMaySupport: true,
		ReqID:          profile.RequestID,
		DevicePlatform: "android",
		GuestMode:      0,
		IsSystemApp:    0,
		SDKFlavor:      "china",
		DeviceID:       deviceID,
		InstallID:      installID,
	}
	plain, err := json.Marshal(v103RegistrationEnvelope{
		MagicTag:  "ss_app_log",
		Header:    header,
		Generated: generatedAt.UnixMilli(),
	})
	if err != nil {
		return nil, err
	}
	var compressed bytes.Buffer
	gz, err := gzip.NewWriterLevel(&compressed, gzip.DefaultCompression)
	if err != nil {
		return nil, err
	}
	gz.Header.ModTime = generatedAt.UTC()
	gz.Header.OS = 255
	if _, err := gz.Write(plain); err != nil {
		_ = gz.Close()
		return nil, err
	}
	if err := gz.Close(); err != nil {
		return nil, err
	}
	return v103TTEncrypt(compressed.Bytes())
}

func v103TTEncrypt(input []byte) ([]byte, error) {
	const prefixHex = "3176c9b6d71579d7e82179c9e7cbde787b54d541bad3b15f2e8fed92293fa25a"
	const constantHex = "4dd4c2e6b83162090e52b3c7a6733ba41cb2462b829ab58a196b39db57177524f49baf7f08e8d68d26a72e37c1a95a2f1f05a51892aef2949732b62a38aadd58"
	prefix, err := hex.DecodeString(prefixHex)
	if err != nil {
		return nil, err
	}
	constant, err := hex.DecodeString(constantHex)
	if err != nil {
		return nil, err
	}
	prefixHash := sha512.Sum512(prefix)
	material := append(append(make([]byte, 0, len(prefixHash)+len(constant)), prefixHash[:]...), constant...)
	keyIV := sha512.Sum512(material)
	digest := sha512.Sum512(input)
	plain := append(append(make([]byte, 0, sha512.Size+len(input)+aes.BlockSize), digest[:]...), input...)
	padding := aes.BlockSize - len(plain)%aes.BlockSize
	for i := 0; i < padding; i++ {
		plain = append(plain, byte(padding))
	}
	block, err := aes.NewCipher(keyIV[:16])
	if err != nil {
		return nil, err
	}
	encrypted := make([]byte, len(plain))
	cipher.NewCBCEncrypter(block, keyIV[16:32]).CryptBlocks(encrypted, plain)
	out := []byte{0x74, 0x63, 0x05, 0x10, 0x00, 0x00}
	out = append(out, prefix...)
	out = append(out, encrypted...)
	return out, nil
}

func v103UserAgent(d DeviceDescriptor) string {
	return fmt.Sprintf("%s/%s (Linux; U; Android %s; zh_CN; %s; Build/%s; Cronet/TTNetVersion:8d40f833 2026-03-03 QuicVersion:21ac1950 2025-11-18)",
		v103Package, v103VersionCode, d.OSVersion, d.Model, d.Build)
}
