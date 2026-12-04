package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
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
