package core

import (
	"bytes"
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/xiaobei206/beixiaoguo-core/internal/passport"
)

func passportFixtureDevice() DeviceDescriptor {
	return DeviceDescriptor{
		Brand: "Xiaomi", Model: "23127PN0CC", OSVersion: "14",
		OSAPI: 34, Build: "UP1A.231005.007", Resolution: "2400*1080",
		DPI: 440, Channel: "xiaomi",
	}
}

type passportIdentityTestTransport struct{}

func (passportIdentityTestTransport) Do(*http.Request) (*http.Response, error) {
	return nil, errors.New("unexpected Passport identity transport call")
}

func TestPassportMiniReelProviderBuildsAndParsesBoundedRegistration(t *testing.T) {
	now := time.UnixMilli(1800000000123).UTC()
	provider := passportMiniReelIdentityProvider{random: bytes.NewReader(bytes.Repeat([]byte{0x2a}, 256))}
	var methods []string
	identity, err := provider.RefreshPlaybackIdentity(now, passportFixtureDevice(),
		func(request *http.Request) (int, []byte, error) {
			methods = append(methods, request.Method)
			switch request.Method {
			case http.MethodPost:
				if request.URL.Scheme != "https" || request.URL.Host != "log5-applog-lq.fqnovel.com" ||
					request.URL.Path != miniReelRegisterPath {
					t.Fatalf("unexpected registration URL: %s", request.URL)
				}
				if request.Header.Get("Content-Type") != "application/octet-stream;tt-data=a" ||
					request.Header.Get("Passport-Sdk-Version") != "60755" ||
					request.Header.Get("X-Gorgon") == "" || request.Header.Get("X-Argus") == "" {
					t.Fatalf("registration headers incomplete: %#v", request.Header)
				}
				query := request.URL.Query()
				if query.Get("cdid") == "" || query.Get("openudid") == "" ||
					query.Get("version_code") != "74332" || query.Get("tt_data") != "a" ||
					query.Get("package") != miniReelPackage {
					t.Fatalf("registration query incomplete: %v", query)
				}
				registeredBody, readErr := io.ReadAll(request.Body)
				if readErr != nil {
					t.Fatal(readErr)
				}
				_ = request.Body.Close()
				if len(registeredBody) < 38 || string(registeredBody[:6]) != string([]byte{0x74, 0x63, 0x05, 0x10, 0, 0}) {
					t.Fatal("registration did not use a Passport tt-data envelope")
				}
				plain, decodeErr := passport.DecryptTTData(registeredBody)
				if decodeErr != nil {
					t.Fatalf("decrypt request: %v", decodeErr)
				}
				var payload struct {
					MagicTag string         `json:"magic_tag"`
					Header   map[string]any `json:"header"`
					GenTime  int64          `json:"_gen_time"`
				}
				if err := json.Unmarshal(plain, &payload); err != nil {
					t.Fatal(err)
				}
				oaid, ok := payload.Header["oaid"].(map[string]any)
				if payload.MagicTag != "ss_app_log" || payload.GenTime != now.UnixMilli() ||
					payload.Header["package"] != miniReelPackage ||
					payload.Header["clientudid"] == nil || payload.Header["oaid"] == nil ||
					!ok || oaid["id"] != payload.Header["cdid"] ||
					payload.Header["req_id"] != payload.Header["clientudid"] {
					t.Fatalf("registration payload mismatch: %+v", payload)
				}
				response, encodeErr := passport.EncryptTTData(
					[]byte(`{"code":0,"device_id_str":"123456789","install_id_str":987654321,"klink_egdi":"egdi-fixture"}`),
					registeredBody[6:38],
				)
				if encodeErr != nil {
					t.Fatal(encodeErr)
				}
				return http.StatusOK, response, nil
			case http.MethodGet:
				if request.URL.Scheme != "https" || request.URL.Host != "log5-applog-lf.fqnovel.com" ||
					request.URL.Path != miniReelActivationPath || request.Body != nil {
					t.Fatalf("unexpected activation request: %s", request.URL)
				}
				if request.URL.Query().Get("device_id") != "123456789" ||
					request.URL.Query().Get("iid") != "987654321" {
					t.Fatalf("activation did not use registered playback identity: %v", request.URL.Query())
				}
				return http.StatusOK, []byte("{}"), nil
			default:
				t.Fatalf("unexpected method: %s", request.Method)
				return 0, nil, nil
			}
		})
	if err != nil {
		t.Fatal(err)
	}
	if len(methods) != 2 || methods[0] != http.MethodPost || methods[1] != http.MethodGet {
		t.Fatalf("exchange order = %v, want registration POST then activation GET", methods)
	}
	if identity.DeviceID != "123456789" || identity.InstallID != "987654321" ||
		identity.CDID == "" || identity.OpenUDID == "" || identity.ClientUDID == "" ||
		identity.EGDI != "egdi-fixture" {
		t.Fatalf("registered playback identity = %+v", identity)
	}
	if !identity.valid() {
		t.Fatal("provider returned an invalid cached identity")
	}
}

func TestPassportMiniReelProviderTreatsActivationAsBestEffort(t *testing.T) {
	provider := passportMiniReelIdentityProvider{random: bytes.NewReader(bytes.Repeat([]byte{0x4a}, 256))}
	calls := 0
	identity, err := provider.RefreshPlaybackIdentity(time.Unix(1800000000, 0), passportFixtureDevice(),
		func(request *http.Request) (int, []byte, error) {
			calls++
			if request.Method == http.MethodPost {
				if request.Body != nil {
					_ = request.Body.Close()
				}
				return http.StatusOK, []byte(`{"code":0,"device_id_str":"523456789","install_id_str":"523456780"}`), nil
			}
			if request.Method != http.MethodGet {
				t.Fatalf("activation method = %s, want GET", request.Method)
			}
			return http.StatusServiceUnavailable, []byte("activation temporarily unavailable"), nil
		})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 || identity.DeviceID != "523456789" || identity.InstallID != "523456780" {
		t.Fatalf("best-effort activation result: calls=%d identity=%+v", calls, identity)
	}
}

func TestPassportMiniReelRegistrationAcceptsMissingOptionalEGDI(t *testing.T) {
	got, err := parsePassportMiniReelRegistration(http.StatusOK,
		[]byte(`{"code":"0","device_id_str":123456789,"install_id_str":"987654321"}`))
	if err != nil {
		t.Fatal(err)
	}
	if got.DeviceID != "123456789" || got.InstallID != "987654321" || got.KlinkEGDI != "" {
		t.Fatalf("registration result = %+v", got)
	}
}

func TestPassportMiniReelRegistrationAcceptsLegacyIdentityFieldNames(t *testing.T) {
	got, err := parsePassportMiniReelRegistration(http.StatusOK,
		[]byte(`{"device_id":123456789,"install_id":"987654321"}`))
	if err != nil {
		t.Fatal(err)
	}
	if got.DeviceID != "123456789" || got.InstallID != "987654321" {
		t.Fatalf("legacy registration result = %+v", got)
	}
}

func TestPassportMiniReelRegistrationRejectsServiceAndIdentityErrors(t *testing.T) {
	for name, statusBody := range map[string]struct {
		status int
		body   string
	}{
		"HTTP failure":         {http.StatusForbidden, `{}`},
		"business failure":     {http.StatusOK, `{"code":110001}`},
		"missing identity":     {http.StatusOK, `{"code":0,"device_id_str":"1"}`},
		"non-numeric identity": {http.StatusOK, `{"code":0,"device_id_str":"abc","install_id_str":"123"}`},
		"invalid JSON":         {http.StatusOK, `not-json`},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := parsePassportMiniReelRegistration(statusBody.status, []byte(statusBody.body)); err == nil {
				t.Fatal("invalid registration response was accepted")
			}
		})
	}
}

func TestNewClientDoesNotAutoEnablePassportWithInjectedRoundTripper(t *testing.T) {
	client, err := NewClient(Options{
		Device:           passportFixtureDevice(),
		PlaybackProtocol: NewV103PlaybackProtocol(),
		RoundTripper: m2TestRoundTripperFunc(func(*http.Request) (*http.Response, error) {
			return nil, nil
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if client.playbackIdentityProvider != nil {
		t.Fatal("injected RoundTripper must opt out of automatic Passport network registration")
	}
}

func TestNewClientDoesNotAutoEnablePassportWithInjectedTransport(t *testing.T) {
	tests := []struct {
		name      string
		transport Transport
	}{
		{name: "custom Transport", transport: passportIdentityTestTransport{}},
		{name: "custom http.Client", transport: &http.Client{}},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			client, err := NewClient(Options{
				Device:           passportFixtureDevice(),
				PlaybackProtocol: NewV103PlaybackProtocol(),
				Transport:        testCase.transport,
			})
			if err != nil {
				t.Fatal(err)
			}
			defer client.Close()
			if client.playbackIdentityProvider != nil {
				t.Fatal("injected Transport must opt out of automatic Passport network registration")
			}
		})
	}
}

func TestNewClientEnablesPassportIdentityOnlyForDefaultPhonePlayback(t *testing.T) {
	device := passportFixtureDevice()
	defaultPointer := NewV103PlaybackProtocol()
	cases := []struct {
		name     string
		protocol PlaybackProtocol
		want     bool
	}{
		{"default value", NewV103PlaybackProtocol(), true},
		{"default pointer", &defaultPointer, true},
		{"custom origin", V103PlaybackProtocol{APIOrigin: "https://custom.invalid"}, false},
		{"tablet profile", V103PlaybackProtocol{DeviceType: "pad"}, false},
		{"non-short-drama content", V103PlaybackProtocol{ContentType: 2}, false},
		{"other protocol", nil, false},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			client, err := NewClient(Options{Device: device, PlaybackProtocol: test.protocol})
			if err != nil {
				t.Fatal(err)
			}
			defer client.Close()
			if got := client.playbackIdentityProvider != nil; got != test.want {
				t.Fatalf("Passport provider enabled = %t, want %t", got, test.want)
			}
		})
	}
}


func TestPassportMiniReelRegistrationPreservesCompleteWireContract(t *testing.T) {
	now := time.UnixMilli(1800000000123).UTC()
	device := passportFixtureDevice()
	profile, err := NewAnonymousDeviceProfile(device, bytes.NewReader(bytes.Repeat([]byte{0x2a}, 72)), func() time.Time {
		return now
	})
	if err != nil {
		t.Fatal(err)
	}
	seed := bytes.Repeat([]byte{0x31}, 32)
	const nonce = uint16(0x1234)
	request, err := buildPassportMiniReelRegistration(profile, now, seed, nonce)
	if err != nil {
		t.Fatal(err)
	}
	if request.Method != http.MethodPost || request.URL.Scheme != "https" ||
		request.URL.Host != miniReelRegisterOrigin[len("https://"):] ||
		request.URL.Path != miniReelRegisterPath {
		t.Fatalf("registration request target = %s %s", request.Method, request.URL)
	}

	expectedQuery := url.Values{
		"channel":                 {device.Channel},
		"cdid":                    {profile.CDID},
		"openudid":                {profile.OpenUDID},
		"version_code":            {"74332"},
		"version_name":            {"7.4.3.32"},
		"device_platform":         {"android"},
		"os":                      {"android"},
		"ssmix":                   {"a"},
		"device_type":             {device.Model},
		"device_brand":            {device.Brand},
		"language":                {"zh"},
		"os_api":                  {"34"},
		"os_version":              {device.OSVersion},
		"manifest_version_code":   {"74332"},
		"resolution":              {device.Resolution},
		"dpi":                     {"440"},
		"update_version_code":     {"74332"},
		"host_abi":                {"arm64-v8a"},
		"dragon_device_type":      {"phone"},
		"pv_player":               {"74332"},
		"compliance_status":       {"0"},
		"need_personal_recommend": {"1"},
		"player_so_load":          {"1"},
		"is_android_pad_screen":   {"0"},
		"tt_data":                 {"a"},
		"ts":                      {"1800000000"},
		"_rticket":                {"1800000000123"},
		"package":                 {miniReelPackage},
	}
	if got := request.URL.RawQuery; got != expectedQuery.Encode() {
		t.Fatalf("registration query = %q, want complete contract %q", got, expectedQuery.Encode())
	}

	encoded, err := io.ReadAll(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	_ = request.Body.Close()
	plain, err := passport.DecryptTTData(encoded)
	if err != nil {
		t.Fatalf("decrypt registration body: %v", err)
	}
	var envelope struct {
		MagicTag string         `json:"magic_tag"`
		Header   map[string]any `json:"header"`
		GenTime  int64          `json:"_gen_time"`
	}
	if err := json.Unmarshal(plain, &envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.MagicTag != "ss_app_log" || envelope.GenTime != now.UnixMilli() {
		t.Fatalf("registration envelope metadata = magic %q gen_time %d", envelope.MagicTag, envelope.GenTime)
	}
	header := envelope.Header
	wantStrings := map[string]string{
		"app_version": "7.4.3.32", "app_version_minor": "7.4.3.32",
		"channel": device.Channel, "device_brand": device.Brand,
		"device_manufacturer": device.Brand, "device_model": device.Model,
		"device_category": "phone", "device_platform": "android",
		"os": "Android", "os_version": device.OSVersion,
		"display_density": "xhdpi", "resolution": device.Resolution,
		"language": "zh", "tz_name": "Asia/Shanghai", "region": "CN",
		"package": miniReelPackage, "cpu_abi": "arm64-v8a",
		"display_name": "红果免费短剧", "sdk_version": "3.7.2",
		"sdk_flavor": "china", "cdid": profile.CDID,
		"clientudid": profile.ClientUDID, "openudid": profile.OpenUDID,
		"device_id": "0", "install_id": "0", "req_id": profile.ClientUDID,
	}
	for key, want := range wantStrings {
		got, ok := header[key].(string)
		if !ok || got != want {
			t.Errorf("registration header[%q] = %#v, want %q", key, header[key], want)
		}
	}
	wantNumbers := map[string]float64{
		"aid": 8662, "os_api": 34, "density_dpi": 440, "timezone": 8,
		"tz_offset": 28800, "version_code": 74332, "manifest_version_code": 74332,
		"update_version_code": 74332, "apk_first_install_time": 1800000000123,
		"sdk_target_version": 29, "guest_mode": 0, "is_system_app": 0,
		"not_request_sender": 0,
	}
	for key, want := range wantNumbers {
		got, ok := header[key].(float64)
		if !ok || got != want {
			t.Errorf("registration header[%q] = %#v, want %v", key, header[key], want)
		}
	}
	for key, want := range map[string]bool{"oaid_may_support": true} {
		got, ok := header[key].(bool)
		if !ok || got != want {
			t.Errorf("registration header[%q] = %#v, want %t", key, header[key], want)
		}
	}
	for _, key := range []string{"ipv6_list", "sim_serial_number"} {
		rows, ok := header[key].([]any)
		if !ok || len(rows) != 0 {
			t.Errorf("registration header[%q] = %#v, want empty array", key, header[key])
		}
	}
	oaid, ok := header["oaid"].(map[string]any)
	if !ok {
		t.Fatalf("registration OAID payload has type %T", header["oaid"])
	}
	for key, want := range map[string]string{
		"req_id": profile.CDID, "hw_id_version_code": "0", "take_ms": "6",
		"is_track_limited": "false", "query_times": "1", "id": profile.CDID,
		"time": "1800000000123",
	} {
		if got, ok := oaid[key].(string); !ok || got != want {
			t.Errorf("registration OAID[%q] = %#v, want %q", key, oaid[key], want)
		}
	}
	custom, ok := header["custom"].(map[string]any)
	if !ok {
		t.Fatalf("registration custom payload has type %T", header["custom"])
	}
	for key, want := range map[string]float64{
		"is_android_fold": 0, "filter_warn": 0, "is_android_pad": 0,
	} {
		if got, ok := custom[key].(float64); !ok || got != want {
			t.Errorf("registration custom[%q] = %#v, want %v", key, custom[key], want)
		}
	}
	if value, ok := custom["web_ua"].(string); !ok || value != "" {
		t.Errorf("registration custom web_ua = %#v, want empty string", custom["web_ua"])
	}
	if value, ok := custom["client_ipv4"].(string); !ok || value != "" {
		t.Errorf("registration custom client_ipv4 = %#v, want empty string", custom["client_ipv4"])
	}

	bodyDigest := md5.Sum(encoded)
	leTimestamp := []byte{0x00, 0x10, 0x5e, 0x5a}
	wantHeaders := map[string]string{
		"User-Agent":                miniReelUserAgent(device),
		"Content-Type":              "application/octet-stream;tt-data=a",
		"Accept":                    "application/json; charset=utf-8,application/x-protobuf",
		"Content-Encoding":          "gzip",
		"X-Tt-Request-Tag":           "t=0;n=1",
		"Log-Encode-Type":            "gzip",
		"Lc":                         "102",
		"Sdk-Version":                "2",
		"Passport-Sdk-Version":       "60755",
		"Passport-Sdk-Settings":      "device_transfer_s_0,device_transfer_ab_1",
		"X-SS-DP":                   "8662",
		"X-Vc-Bdturing-Sdk-Version": "4.0.3.cn",
		"X-Tt-Store-Region":         "cn",
		"X-Tt-Store-Region-Src":     "did",
		"X-Khronos":                 "1800000000",
		"X-Argus":                   base64.StdEncoding.EncodeToString(leTimestamp),
		"X-SS-Req-Ticket":           "1800000000123",
		"X-SS-STUB":                 hex.EncodeToString(bodyDigest[:]),
		"X-Gorgon":                  passport.Gorgon(request.URL.RawQuery, encoded, 1800000000, nonce),
	}
	if len(request.Header) != len(wantHeaders) {
		t.Errorf("registration header count = %d, want %d (%v)", len(request.Header), len(wantHeaders), request.Header)
	}
	for key, want := range wantHeaders {
		if got := request.Header.Get(key); got != want {
			t.Errorf("registration HTTP header %q = %q, want %q", key, got, want)
		}
	}
	if !bytes.Equal(encoded[6:38], seed) {
		t.Fatal("registration envelope did not retain the supplied session seed")
	}
}
