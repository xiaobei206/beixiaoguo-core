package core

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestV103BuildRegistrationRequestAndDecryptEnvelope(t *testing.T) {
	profile := v103TestProfile(t)
	profile.DeviceID, profile.InstallID = "", ""
	now := time.Date(2026, 12, 3, 10, 11, 12, 345000000, time.UTC)
	request, err := (V103DeviceProtocol{RegisterOrigin: "https://register.example.invalid"}).BuildRegistrationRequest(profile, now)
	if err != nil {
		t.Fatal(err)
	}
	if request.Method != http.MethodPost || request.URL.Host != "register.example.invalid" ||
		request.URL.Path != v103RegisterPath || request.URL.RawQuery != "req_id="+profile.RequestID+"&tt_data=a" {
		t.Fatalf("unexpected register request: %s %s", request.Method, request.URL.String())
	}
	if request.Header.Get("Content-Type") != "application/octet-stream;tt-data=a" ||
		request.Header.Get("log-encode-type") != "gzip" || request.Header.Get("X-SS-STUB") == "" ||
		!strings.Contains(request.Header.Get("User-Agent"), "Android 17; zh_CN; Redmi K80 Pro") {
		t.Fatalf("registration headers incomplete: %#v", request.Header)
	}
	body, err := io.ReadAll(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	_ = request.Body.Close()
	if len(body) < 40 || !bytes.Equal(body[:6], []byte{0x74, 0x63, 0x05, 0x10, 0x00, 0x00}) {
		t.Fatalf("invalid tt-data envelope: %d bytes", len(body))
	}
	plain := decryptV103RegistrationEnvelope(t, body)
	var payload struct {
		MagicTag string `json:"magic_tag"`
		Header   struct {
			CDID      string `json:"cdid"`
			DeviceID  string `json:"device_id"`
			InstallID string `json:"install_id"`
			OAID      struct {
				ID string `json:"id"`
			} `json:"oaid"`
			DeviceModel string `json:"device_model"`
			Region      string `json:"region"`
		} `json:"header"`
		Generated int64 `json:"_gen_time"`
	}
	if err := json.Unmarshal(plain, &payload); err != nil {
		t.Fatal(err)
	}
	if payload.MagicTag != "ss_app_log" || payload.Header.CDID != profile.CDID ||
		payload.Header.DeviceID != "0" || payload.Header.InstallID != "0" ||
		payload.Header.OAID.ID != profile.OAID || payload.Header.DeviceModel != "Redmi K80 Pro" ||
		payload.Header.Region != "CN" || payload.Generated != now.UnixMilli() {
		t.Fatalf("unexpected registration plaintext: %#v", payload)
	}
}

func decryptV103RegistrationEnvelope(t *testing.T, body []byte) []byte {
	t.Helper()
	prefix, _ := hex.DecodeString("3176c9b6d71579d7e82179c9e7cbde787b54d541bad3b15f2e8fed92293fa25a")
	constant, _ := hex.DecodeString("4dd4c2e6b83162090e52b3c7a6733ba41cb2462b829ab58a196b39db57177524f49baf7f08e8d68d26a72e37c1a95a2f1f05a51892aef2949732b62a38aadd58")
	if len(body) < 6+len(prefix)+aes.BlockSize || !bytes.Equal(body[:6], []byte{0x74, 0x63, 0x05, 0x10, 0x00, 0x00}) ||
		!bytes.Equal(body[6:6+len(prefix)], prefix) {
		t.Fatal("tt-data prefix mismatch")
	}
	ciphertext := body[6+len(prefix):]
	if len(ciphertext)%aes.BlockSize != 0 {
		t.Fatal("ciphertext is not block aligned")
	}
	prefixHash := sha512.Sum512(prefix)
	keyInput := append(append([]byte(nil), prefixHash[:]...), constant...)
	keyIV := sha512.Sum512(keyInput)
	block, err := aes.NewCipher(keyIV[:16])
	if err != nil {
		t.Fatal(err)
	}
	decrypted := make([]byte, len(ciphertext))
	cipher.NewCBCDecrypter(block, keyIV[16:32]).CryptBlocks(decrypted, ciphertext)
	padding := int(decrypted[len(decrypted)-1])
	if padding < 1 || padding > aes.BlockSize || padding > len(decrypted) {
		t.Fatalf("bad padding %d", padding)
	}
	for _, b := range decrypted[len(decrypted)-padding:] {
		if int(b) != padding {
			t.Fatal("padding bytes mismatch")
		}
	}
	decrypted = decrypted[:len(decrypted)-padding]
	if len(decrypted) < sha512.Size {
		t.Fatal("missing envelope digest")
	}
	compressed := decrypted[sha512.Size:]
	digest := sha512.Sum512(compressed)
	if !bytes.Equal(decrypted[:sha512.Size], digest[:]) {
		t.Fatal("digest mismatch")
	}
	zr, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	plain, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	return plain
}

func TestV103ParseRegistrationResponseNumericAndStringIDs(t *testing.T) {
	protocol := V103DeviceProtocol{}
	got, err := protocol.ParseRegistrationResponse(http.StatusOK, []byte(`{"device_id_str":7100000000000011,"install_id_str":"7200000000000022","klink_egdi":"server-egdi","device_token":"ignored"}`))
	if err != nil {
		t.Fatal(err)
	}
	if got.DeviceID != "7100000000000011" || got.InstallID != "7200000000000022" || got.KlinkEGDI != "server-egdi" {
		t.Fatalf("unexpected registration result: %#v", got)
	}
	alias, err := protocol.ParseRegistrationResponse(http.StatusOK, []byte(`{"device_id_str":"7100000000000011","install_id_str":7200000000000022,"egdi":"alias"}`))
	if err != nil || alias.KlinkEGDI != "alias" {
		t.Fatalf("alias=%#v err=%v", alias, err)
	}
	for _, invalid := range []string{
		`{"device_id_str":"0","install_id_str":"7200000000000022"}`,
		`{"device_id_str":"7100000000000011","install_id_str":""}`,
		`{"code":10001,"device_id_str":"7100000000000011","install_id_str":"7200000000000022"}`,
	} {
		if _, err := protocol.ParseRegistrationResponse(http.StatusOK, []byte(invalid)); err == nil {
			t.Fatalf("accepted invalid registration response: %s", invalid)
		}
	}
}

func TestV103RegisterDevicePersistsGuestCookieState(t *testing.T) {
	var calls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Method != http.MethodPost || r.URL.Path != v103RegisterPath ||
			r.URL.Query().Get("tt_data") != "a" || r.URL.Query().Get("req_id") == "" {
			t.Errorf("unexpected registration request: %s %s", r.Method, r.URL.String())
		}
		if r.Header.Get("Content-Type") != "application/octet-stream;tt-data=a" ||
			r.Header.Get("X-SS-STUB") == "" || r.Header.Get("log-encode-type") != "gzip" {
			t.Errorf("registration headers missing: %#v", r.Header)
		}
		w.Header().Add("Set-Cookie", "ttreq=guest-ticket-1; Path=/; HttpOnly")
		w.Header().Add("Set-Cookie", "store-region=cn; Path=/")
		w.Header().Add("Set-Cookie", "store-region-src=cn; Path=/")
		_, _ = w.Write([]byte(`{"device_id_str":"7100000000000011","install_id_str":"7200000000000022","klink_egdi":"attestation"}`))
	}))
	defer server.Close()

	store := &memoryProfileStore{}
	client, err := NewClient(Options{
		RoundTripper:   server.Client().Transport,
		ProfileStore:   store,
		Device:         testDevice(),
		DeviceProtocol: V103DeviceProtocol{RegisterOrigin: server.URL},
		RequestBudget:  1,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	profile, err := client.RegisterDevice(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 || profile.DeviceID != "7100000000000011" ||
		profile.InstallID != "7200000000000022" || profile.KlinkEGDI != "attestation" ||
		profile.TTReq != "guest-ticket-1" || profile.StoreRegion != "cn" || profile.StoreRegionSrc != "cn" {
		t.Fatalf("registration state not persisted: %#v calls=%d", profile, calls)
	}
	stored, err := client.LoadProfile(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := decodeDeviceProfile(stored, 64<<10)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.TTReq != profile.TTReq || loaded.StoreRegion != profile.StoreRegion ||
		loaded.StoreRegionSrc != profile.StoreRegionSrc || loaded.KlinkEGDI != profile.KlinkEGDI {
		t.Fatalf("stored profile lost guest state: %#v", loaded)
	}
}

func TestV103ActivationBuildsObservedLegacyRequest(t *testing.T) {
	profile := v103TestProfile(t)
	profile.DeviceID = "7100000000000011"
	profile.InstallID = "7200000000000022"
	now := time.Date(2026, 12, 3, 10, 11, 12, 345000000, time.UTC)
	request, err := (V103DeviceProtocol{ActivationOrigin: "https://activation.example.invalid"}).BuildActivationRequest(profile, now)
	if err != nil {
		t.Fatal(err)
	}
	if request.Method != http.MethodGet || request.URL.Host != "activation.example.invalid" ||
		request.URL.Path != v103ActivationPath {
		t.Fatalf("unexpected activation request: %s %s", request.Method, request.URL.String())
	}
	query := request.URL.Query()
	want := map[string]string{
		"aid": "8662", "app_name": "novelread", "channel": profile.Device.Channel,
		"device_id": profile.DeviceID, "iid": profile.InstallID,
		"device_platform": "android", "os": "android", "version_code": "73932",
		"version_name": "7.3.9.32", "_rticket": "1796292672345",
	}
	for key, value := range want {
		if query.Get(key) != value {
			t.Errorf("activation query %s=%q, want %q", key, query.Get(key), value)
		}
	}
	if request.Header.Get("Accept") != "application/json" ||
		!strings.Contains(request.Header.Get("User-Agent"), "Redmi K80 Pro") {
		t.Fatalf("activation headers incomplete: %#v", request.Header)
	}
	defaultReq, err := (V103DeviceProtocol{}).BuildActivationRequest(profile, now)
	if err != nil {
		t.Fatalf("default activation origin should be configured: %v", err)
	}
	if defaultReq.URL.Host != "log5-applog-lf.fqnovel.com" {
		t.Fatalf("default activation host = %q, want log5-applog-lf.fqnovel.com", defaultReq.URL.Host)
	}
}

func TestDeleteProfileClearsActivationCache(t *testing.T) {
	var registrations, activations int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case v103RegisterPath:
			registrations++
			_, _ = w.Write([]byte(`{"device_id_str":"7100000000000011","install_id_str":"7200000000000022"}`))
		case v103ActivationPath:
			activations++
			w.WriteHeader(http.StatusOK)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client, err := NewClient(Options{
		RoundTripper: server.Client().Transport,
		ProfileStore: &memoryProfileStore{},
		Device:       testDevice(),
		DeviceProtocol: V103DeviceProtocol{
			RegisterOrigin: server.URL, ActivationOrigin: server.URL,
		},
		RequestBudget: 3,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	for cycle := 1; cycle <= 2; cycle++ {
		if _, err := client.ActivateDevice(context.Background()); err != nil {
			t.Fatalf("ActivateDevice cycle %d: %v", cycle, err)
		}
		if cycle == 1 {
			if err := client.DeleteProfile(context.Background()); err != nil {
				t.Fatalf("DeleteProfile: %v", err)
			}
		}
	}
	if registrations != 4 || activations != 2 {
		t.Fatalf("after delete/recreate: register/heartbeat requests=%d activations=%d, want 4/2", registrations, activations)
	}
}

func TestV103ActivateDeviceRunsRegisterThenHeartbeatAndActivation(t *testing.T) {
	var requests []string
	var registerBodies [][]byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case v103RegisterPath:
			if r.Method != http.MethodPost || r.URL.Query().Get("tt_data") != "a" {
				t.Errorf("unexpected registration/heartbeat request: %s %s", r.Method, r.URL.String())
			}
			body, readErr := io.ReadAll(r.Body)
			if readErr != nil {
				t.Errorf("read registration body: %v", readErr)
			}
			registerBodies = append(registerBodies, body)
			if len(registerBodies) == 1 {
				_, _ = w.Write([]byte(`{"device_id_str":"7100000000000011","install_id_str":"7200000000000022"}`))
				return
			}
			w.Header().Add("Set-Cookie", "ttreq=heartbeat-ticket; Path=/; HttpOnly")
			w.Header().Add("Set-Cookie", "store-region=cn; Path=/")
			w.Header().Add("Set-Cookie", "store-region-src=cn; Path=/")
			_, _ = w.Write([]byte(`{"device_id_str":"7100000000000011","install_id_str":"7200000000000022","klink_egdi":"heartbeat-egdi"}`))
		case v103ActivationPath:
			query := r.URL.Query()
			if r.Method != http.MethodGet || query.Get("device_id") != "7100000000000011" ||
				query.Get("iid") != "7200000000000022" || query.Get("aid") != "8662" {
				t.Errorf("unexpected activation request: %s %s", r.Method, r.URL.String())
			}
			w.WriteHeader(http.StatusOK)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client, err := NewClient(Options{
		RoundTripper: server.Client().Transport,
		ProfileStore: &memoryProfileStore{},
		Device:       testDevice(),
		DeviceProtocol: V103DeviceProtocol{
			RegisterOrigin: server.URL, ActivationOrigin: server.URL,
		},
		RequestBudget: 3,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	profile, err := client.ActivateDevice(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if profile.DeviceID != "7100000000000011" || profile.InstallID != "7200000000000022" {
		t.Fatalf("activation returned unexpected profile: %#v", profile)
	}
	if profile.KlinkEGDI != "heartbeat-egdi" || profile.TTReq != "heartbeat-ticket" ||
		profile.StoreRegion != "cn" || profile.StoreRegionSrc != "cn" ||
		profile.LastDeviceHeartbeatAt == 0 || profile.LastDeviceHeartbeatAttemptAt == 0 {
		t.Fatalf("heartbeat response state was not persisted: %#v", profile)
	}
	if len(registerBodies) != 2 {
		t.Fatalf("registration/heartbeat bodies = %d, want 2", len(registerBodies))
	}
	heartbeatPlain := decryptV103RegistrationEnvelope(t, registerBodies[1])
	var heartbeatPayload struct {
		Header struct {
			DeviceID  string `json:"device_id"`
			InstallID string `json:"install_id"`
		} `json:"header"`
	}
	if err := json.Unmarshal(heartbeatPlain, &heartbeatPayload); err != nil {
		t.Fatal(err)
	}
	if heartbeatPayload.Header.DeviceID != profile.DeviceID || heartbeatPayload.Header.InstallID != profile.InstallID {
		t.Fatalf("heartbeat request did not carry the existing identity pair: %#v", heartbeatPayload.Header)
	}
	if got := strings.Join(requests, ","); got != "POST "+v103RegisterPath+",POST "+v103RegisterPath+",GET "+v103ActivationPath {
		t.Fatalf("request sequence = %s", got)
	}
}

func TestV103HeartbeatMismatchDoesNotRotateIdentityOrRefreshGuestState(t *testing.T) {
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	var requests []string
	var activationCount int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case v103RegisterPath:
			switch len(requests) {
			case 1:
				_, _ = w.Write([]byte(`{"device_id_str":"7100000000000011","install_id_str":"7200000000000022"}`))
			case 2:
				w.Header().Add("Set-Cookie", "ttreq=must-not-be-applied; Path=/")
				w.Header().Add("Set-Cookie", "store-region=wrong-region; Path=/")
				_, _ = w.Write([]byte(`{"device_id_str":"7100000000000099","install_id_str":"7200000000000099","klink_egdi":"must-not-be-applied"}`))
			default:
				t.Errorf("unexpected extra device_register request #%d", len(requests))
				http.Error(w, "unexpected request", http.StatusInternalServerError)
			}
		case v103ActivationPath:
			activationCount++
			query := r.URL.Query()
			if query.Get("device_id") != "7100000000000011" ||
				query.Get("iid") != "7200000000000022" {
				t.Errorf("activation used a rotated identity: %s", r.URL.String())
			}
			w.WriteHeader(http.StatusOK)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client, err := NewClient(Options{
		RoundTripper: server.Client().Transport,
		ProfileStore: &memoryProfileStore{},
		Device:       testDevice(),
		DeviceProtocol: V103DeviceProtocol{
			RegisterOrigin: server.URL, ActivationOrigin: server.URL,
		},
		Clock:         func() time.Time { return now },
		RequestBudget: 3,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	profile, err := client.ActivateDevice(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if profile.DeviceID != "7100000000000011" || profile.InstallID != "7200000000000022" {
		t.Fatalf("heartbeat mismatch rotated identity: %#v", profile)
	}
	if profile.KlinkEGDI != "" || profile.TTReq != "" || profile.StoreRegion != "" ||
		profile.StoreRegionSrc != "" {
		t.Fatalf("heartbeat mismatch refreshed guest state: %#v", profile)
	}
	if profile.LastDeviceHeartbeatAttemptAt != now.UnixMilli() || profile.LastDeviceHeartbeatAt != 0 {
		t.Fatalf("heartbeat timestamps after mismatch = attempt:%d success:%d",
			profile.LastDeviceHeartbeatAttemptAt, profile.LastDeviceHeartbeatAt)
	}

	// The failed heartbeat is not retried inside its 30-minute cooldown. The
	// successful activation is memoized for this Client instance.
	if _, err := client.ActivateDevice(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(requests, ","); got != "POST "+v103RegisterPath+",POST "+v103RegisterPath+",GET "+v103ActivationPath {
		t.Fatalf("requests after cooldown check = %s", got)
	}
	if activationCount != 1 {
		t.Fatalf("activation count = %d, want 1", activationCount)
	}
}

func TestV103ActivationRequiresHTTP200AndDoesNotCacheOther2xx(t *testing.T) {
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	var registrations, activations int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case v103RegisterPath:
			registrations++
			_, _ = w.Write([]byte("{\"device_id_str\":\"7100000000000011\",\"install_id_str\":\"7200000000000022\",\"klink_egdi\":\"fixture-egdi\"}"))
		case v103ActivationPath:
			activations++
			if activations == 1 {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("opaque reference response"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client, err := NewClient(Options{
		RoundTripper: server.Client().Transport,
		ProfileStore: &memoryProfileStore{},
		Device:       testDevice(),
		DeviceProtocol: V103DeviceProtocol{
			RegisterOrigin: server.URL, ActivationOrigin: server.URL,
		},
		Clock:         func() time.Time { return now },
		RequestBudget: 4,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	if _, err := client.ActivateDevice(context.Background()); err == nil {
		t.Fatal("HTTP 204 activation unexpectedly succeeded")
	} else if got := ErrorCodeOf(err); got != CodeHTTPStatus {
		t.Fatalf("HTTP 204 activation error code = %q, want %q (err=%v)", got, CodeHTTPStatus, err)
	}

	// A non-200 2xx response must not populate the per-client activation cache.
	// The next operation retries activation; after HTTP 200, subsequent calls
	// reuse the successful cache for this device identity.
	if _, err := client.ActivateDevice(context.Background()); err != nil {
		t.Fatalf("second ActivateDevice after HTTP 204: %v", err)
	}
	if _, err := client.ActivateDevice(context.Background()); err != nil {
		t.Fatalf("cached ActivateDevice after HTTP 200: %v", err)
	}
	if registrations != 2 { // initial registration plus one heartbeat
		t.Fatalf("registration/heartbeat requests = %d, want 2", registrations)
	}
	if activations != 2 {
		t.Fatalf("activation requests = %d, want 2 (204 rejected, 200 cached)", activations)
	}
}

func TestV103ActivationHTTP200DoesNotParseResponseBody(t *testing.T) {
	protocol := V103DeviceProtocol{}
	if err := protocol.validateActivationResponse(http.StatusOK, []byte("opaque non-JSON body")); err != nil {
		t.Fatalf("HTTP 200 response body should remain opaque per reference behavior: %v", err)
	}
	for _, status := range []int{http.StatusCreated, http.StatusAccepted, http.StatusNoContent} {
		if err := protocol.validateActivationResponse(status, nil); err == nil {
			t.Errorf("HTTP %d unexpectedly accepted as activation success", status)
		}
	}
}

// TestV103ActivationBodyIsOpaqueDuringCatalogRead ensures a rejection-shaped
// envelope from HTTP-200 app-alert activation cannot trigger shared-profile
// replacement before the catalog operation is performed.
func TestV103ActivationBodyIsOpaqueDuringCatalogRead(t *testing.T) {
	var requests []string
	var registrations, activations, searches int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case v103RegisterPath:
			registrations++
			deviceID, installID := "7100000000000011", "7200000000000022"
			if registrations >= 3 {
				deviceID, installID = "7100000000000099", "7200000000000088"
			}
			response := map[string]string{
				"device_id_str":  deviceID,
				"install_id_str": installID,
			}
			if registrations%2 == 0 {
				response["klink_egdi"] = "fixture-egdi"
			}
			if err := json.NewEncoder(w).Encode(response); err != nil {
				t.Errorf("encode registration response: %v", err)
			}
		case v103ActivationPath:
			activations++
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"code":0,"BaseResp":{"StatusCode":263175}}`))
		case v103SearchPath:
			searches++
			if got := r.URL.Query().Get("device_id"); got != "7100000000000011" {
				t.Errorf("search used device ID %q, want original identity", got)
			}
			_, _ = w.Write([]byte(`{"code":0,"search_tabs":[{"tab_type":11,"has_more":false,"data":[{"video_data":[{"series_id_str":"7100000000000101","video_detail":{"series_title":"Activation Body Opaque","episode_cnt":1}}]}]}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	store := &memoryProfileStore{}
	client, err := NewClient(Options{
		RoundTripper: server.Client().Transport,
		ProfileStore: store,
		Device:       testDevice(),
		DeviceProtocol: V103DeviceProtocol{
			RegisterOrigin: server.URL, ActivationOrigin: server.URL,
		},
		CatalogProtocol: V103CatalogProtocol{
			APIOrigin:   server.URL,
			RandomInt31: func() (int32, error) { return 7, nil },
		},
		Signer:        &fixtureSigner{},
		RequestBudget: 8,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	page, err := client.SearchCatalog(context.Background(), CatalogSearchOptions{Query: "activation body"})
	if err != nil {
		t.Fatalf("SearchCatalog with rejection-shaped HTTP-200 activation body: %v", err)
	}
	if len(page.Items) != 1 || page.Items[0].ID != "7100000000000101" ||
		page.Items[0].Title != "Activation Body Opaque" {
		t.Fatalf("unexpected catalog page: %#v", page)
	}
	if registrations != 2 || activations != 1 || searches != 1 {
		t.Fatalf("opaque activation body caused extra lifecycle calls: registrations=%d activations=%d searches=%d requests=%#v",
			registrations, activations, searches, requests)
	}
	wantRequests := []string{
		"POST " + v103RegisterPath,
		"POST " + v103RegisterPath,
		"GET " + v103ActivationPath,
		"GET " + v103SearchPath,
	}
	if got := strings.Join(requests, ","); got != strings.Join(wantRequests, ",") {
		t.Fatalf("request sequence = %#v, want %#v", requests, wantRequests)
	}

	stored, err := client.LoadProfile(context.Background())
	if err != nil {
		t.Fatalf("LoadProfile after catalog request: %v", err)
	}
	persisted, err := decodeDeviceProfile(stored, defaultMaxProfileBytes)
	if err != nil {
		t.Fatalf("decode persisted profile: %v", err)
	}
	if persisted.DeviceID != "7100000000000011" || persisted.InstallID != "7200000000000022" {
		t.Fatalf("activation response body rotated the identity: device=%q install=%q",
			persisted.DeviceID, persisted.InstallID)
	}
}
