package core

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode"
)

const deviceProfileSchemaVersion uint16 = 1

// DeviceDescriptor describes the configured device used by registration and
// subsequent catalog requests. It is not a real hardware identifier.
type DeviceDescriptor struct {
	Brand     string `json:"brand"`
	Model     string `json:"model"`
	OSVersion string `json:"os_version"`
	OSAPI     int    `json:"os_api"`
	Build     string `json:"build"`
	// ROMVersion optionally overrides the release ROM value derived from Build.
	ROMVersion string `json:"rom_version,omitempty"`
	Resolution string `json:"resolution"`
	DPI        int    `json:"dpi"`
	Channel    string `json:"channel"`
}

// Validate rejects values that can corrupt HTTP headers or protocol fields.
func (d DeviceDescriptor) Validate() error {
	fields := map[string]string{
		"brand": d.Brand, "model": d.Model, "os_version": d.OSVersion,
		"build": d.Build, "resolution": d.Resolution, "channel": d.Channel,
	}
	for name, value := range fields {
		if value == "" || len(value) > 64 || hasControlChars(value) || strings.ContainsAny(value, ";()") {
			return fmt.Errorf("invalid device field %s", name)
		}
	}
	if d.ROMVersion != "" && (strings.TrimSpace(d.ROMVersion) == "" ||
		len(d.ROMVersion) > 64 || hasControlChars(d.ROMVersion) ||
		strings.ContainsAny(d.ROMVersion, ";()")) {
		return fmt.Errorf("invalid device field rom_version")
	}
	if d.OSAPI <= 0 || d.DPI <= 0 {
		return fmt.Errorf("device os_api and dpi must be positive")
	}
	height, width, ok := strings.Cut(d.Resolution, "*")
	if !ok || !digitsOnly(height) || !digitsOnly(width) {
		return fmt.Errorf("device resolution must be height*width")
	}
	return nil
}

// PlaybackROMVersion returns the explicit ROM version when configured.
// For compatibility with v1.0.3, an omitted value is derived from the required
// build identifier using the reference SDK's "+release-keys" convention.
func (d DeviceDescriptor) PlaybackROMVersion() string {
	if d.ROMVersion != "" {
		return d.ROMVersion
	}
	if d.Build == "" || strings.HasSuffix(d.Build, "+release-keys") {
		return d.Build
	}
	return d.Build + "+release-keys"
}

func hasControlChars(value string) bool {
	for _, r := range value {
		if unicode.IsControl(r) {
			return true
		}
	}
	return false
}

func digitsOnly(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// DeviceProfile is the versioned anonymous installation identity. It stores
// only the allowlisted guest state needed by the v1.0.3 request lifecycle; it
// never stores account credentials or device_token.
type DeviceProfile struct {
	SchemaVersion uint16           `json:"schema_version"`
	Device        DeviceDescriptor `json:"device"`
	CDID          string           `json:"cdid"`
	OpenUDID      string           `json:"openudid"`
	ClientUDID    string           `json:"clientudid"`
	OAID          string           `json:"oaid"`
	RequestID     string           `json:"req_id"`
	DeviceID      string           `json:"device_id_str,omitempty"`
	InstallID     string           `json:"install_id_str,omitempty"`
	// Anonymous guest state returned by the service. Values are never logged.
	KlinkEGDI                    string    `json:"klink_egdi,omitempty"`
	TTReq                        string    `json:"ttreq,omitempty"`
	StoreRegion                  string    `json:"store_region,omitempty"`
	StoreRegionSrc               string    `json:"store_region_src,omitempty"`
	LastDeviceHeartbeatAt        int64     `json:"last_device_heartbeat_at,omitempty"`
	LastDeviceHeartbeatAttemptAt int64     `json:"last_device_heartbeat_attempt_at,omitempty"`
	CreatedAt                    time.Time `json:"created_at"`
	RegisteredAt                 time.Time `json:"registered_at,omitempty"`
}

// Validate checks the full persisted device profile, including identity pairing,
// generated identifiers, guest-state fields and timestamps.
func (profile DeviceProfile) Validate() error {
	return validateDeviceProfile(profile)
}

// RegistrationResult contains only the non-secret identity pair returned by
// the device-registration protocol.
type RegistrationResult struct {
	DeviceID  string
	InstallID string
	KlinkEGDI string
}

// DeviceHeartbeatProtocol is an optional extension for protocols that refresh
// anonymous guest state using an existing registered identity pair.
type DeviceHeartbeatProtocol interface {
	BuildHeartbeatRequest(profile DeviceProfile, now time.Time) (*http.Request, error)
}

// deviceActivationResponseValidator allows a built-in protocol adapter to apply
// endpoint-specific success semantics stricter than the generic HTTP 2xx rule.
// It is intentionally private so the stable DeviceProtocol interface remains
// source-compatible for existing custom adapters.
type deviceActivationResponseValidator interface {
	validateActivationResponse(statusCode int, body []byte) error
}

// DeviceProtocol adapts the device registration and activation wire format.
// The adapter owns endpoint-specific fields and parsing; Client owns state,
// bounded I/O, redirect policy and request budgets. Methods must not do I/O.
// A request and its Body transfer to Client as soon as a Build method returns,
// including when it returns both a non-nil request and an error. Client closes
// that Body before the operation returns; adapters must not reuse it afterward.
type DeviceProtocol interface {
	BuildRegistrationRequest(profile DeviceProfile, now time.Time) (*http.Request, error)
	ParseRegistrationResponse(statusCode int, body []byte) (RegistrationResult, error)
	BuildActivationRequest(profile DeviceProfile, now time.Time) (*http.Request, error)
}

// NewAnonymousDeviceProfile creates locally generated random identifiers.
// entropy and clock are injectable for deterministic tests; nil selects
// crypto/rand.Reader and time.Now.
func NewAnonymousDeviceProfile(device DeviceDescriptor, entropy io.Reader, clock func() time.Time) (DeviceProfile, error) {
	if err := device.Validate(); err != nil {
		return DeviceProfile{}, newCoreError(CodeInvalidArgument, "device.profile.new", err)
	}
	if entropy == nil {
		entropy = rand.Reader
	}
	if clock == nil {
		clock = time.Now
	}
	var raw [72]byte
	if _, err := io.ReadFull(entropy, raw[:]); err != nil {
		return DeviceProfile{}, newCoreError(CodeDeviceRegistration, "device.profile.new", err)
	}
	return DeviceProfile{
		SchemaVersion: deviceProfileSchemaVersion,
		Device:        device,
		CDID:          uuidV4(raw[0:16]),
		OpenUDID:      hex.EncodeToString(raw[16:24]),
		ClientUDID:    uuidV4(raw[24:40]),
		OAID:          uuidV4(raw[40:56]),
		RequestID:     uuidV4(raw[56:72]),
		CreatedAt:     clock().UTC(),
	}, nil
}

func uuidV4(raw []byte) string {
	var id [16]byte
	copy(id[:], raw)
	id[6] = id[6]&0x0f | 0x40
	id[8] = id[8]&0x3f | 0x80
	var out [36]byte
	hex.Encode(out[0:8], id[0:4])
	out[8] = '-'
	hex.Encode(out[9:13], id[4:6])
	out[13] = '-'
	hex.Encode(out[14:18], id[6:8])
	out[18] = '-'
	hex.Encode(out[19:23], id[8:10])
	out[23] = '-'
	hex.Encode(out[24:36], id[10:16])
	return string(out[:])
}

func validateDeviceProfile(profile DeviceProfile) error {
	if profile.SchemaVersion != deviceProfileSchemaVersion {
		return fmt.Errorf("unsupported device profile schema")
	}
	if profile.CreatedAt.IsZero() {
		return fmt.Errorf("device profile created_at is required")
	}
	if err := profile.Device.Validate(); err != nil {
		return err
	}
	for name, value := range map[string]string{
		"cdid": profile.CDID, "openudid": profile.OpenUDID,
		"clientudid": profile.ClientUDID, "oaid": profile.OAID, "req_id": profile.RequestID,
	} {
		if value == "" || len(value) > 64 || hasControlChars(value) {
			return fmt.Errorf("invalid device profile field %s", name)
		}
	}
	if (profile.DeviceID == "") != (profile.InstallID == "") {
		return fmt.Errorf("device_id and install_id must be present together")
	}
	if profile.LastDeviceHeartbeatAt < 0 || profile.LastDeviceHeartbeatAttemptAt < 0 {
		return fmt.Errorf("heartbeat timestamps cannot be negative")
	}
	for name, value := range map[string]string{"device_id": profile.DeviceID, "install_id": profile.InstallID} {
		if value != "" && (strings.TrimSpace(value) != value || value == "0" || len(value) > 128 || hasControlChars(value) || strings.Contains(value, ";")) {
			return fmt.Errorf("invalid registered identity field %s", name)
		}
	}
	for name, value := range map[string]string{
		"klink_egdi":       profile.KlinkEGDI,
		"ttreq":            profile.TTReq,
		"store_region":     profile.StoreRegion,
		"store_region_src": profile.StoreRegionSrc,
	} {
		if len(value) > 4096 || hasControlChars(value) || strings.Contains(value, ";") {
			return fmt.Errorf("invalid anonymous guest field %s", name)
		}
	}
	return nil
}

func encodeDeviceProfile(profile DeviceProfile, maxBytes int64) (Profile, error) {
	if err := validateDeviceProfile(profile); err != nil {
		return Profile{}, newCoreError(CodeProfileInvalid, "device.profile.encode", err)
	}
	data, err := json.Marshal(profile)
	if err != nil {
		return Profile{}, newCoreError(CodeProfileInvalid, "device.profile.encode", err)
	}
	if int64(len(data)) > maxBytes {
		return Profile{}, newCoreError(CodeProfileTooLarge, "device.profile.encode", errResponseTooLarge)
	}
	return Profile{SchemaVersion: deviceProfileSchemaVersion, Data: data}, nil
}

func decodeDeviceProfile(profile Profile, maxBytes int64) (DeviceProfile, error) {
	if int64(len(profile.Data)) > maxBytes {
		return DeviceProfile{}, newCoreError(CodeProfileTooLarge, "device.profile.decode", errResponseTooLarge)
	}
	if profile.SchemaVersion != deviceProfileSchemaVersion {
		return DeviceProfile{}, newCoreError(CodeProfileInvalid, "device.profile.decode", fmt.Errorf("unsupported storage schema"))
	}
	var decoded DeviceProfile
	if err := json.Unmarshal(profile.Data, &decoded); err != nil {
		return DeviceProfile{}, newCoreError(CodeProfileInvalid, "device.profile.decode", err)
	}
	if err := validateDeviceProfile(decoded); err != nil {
		return DeviceProfile{}, newCoreError(CodeProfileInvalid, "device.profile.decode", err)
	}
	return decoded, nil
}

func (c *Client) loadDeviceProfile(ctx context.Context) (DeviceProfile, error) {
	stored, err := c.LoadProfile(ctx)
	if err != nil {
		return DeviceProfile{}, err
	}
	return decodeDeviceProfile(stored, c.maxProfileBytes)
}

func (c *Client) saveDeviceProfile(ctx context.Context, profile DeviceProfile) error {
	stored, err := encodeDeviceProfile(profile, c.maxProfileBytes)
	if err != nil {
		return err
	}
	return c.SaveProfile(ctx, stored)
}

// RegisterDevice loads the current profile or creates and registers a new one.
// It is idempotent once a valid server identity has been stored.
func (c *Client) RegisterDevice(ctx context.Context) (DeviceProfile, error) {
	if c == nil {
		return DeviceProfile{}, newCoreError(CodeInvalidArgument, "device.register", nil)
	}
	var result DeviceProfile
	err := c.withOperationBudget(ctx, func(budgeted context.Context) error {
		var err error
		result, err = c.registerDevice(budgeted)
		return err
	})
	return result, err
}

// ActivateDevice ensures a registered identity exists, then activates it once
// per Client instance. Activation is never automatically redirected.
func (c *Client) ActivateDevice(ctx context.Context) (DeviceProfile, error) {
	if c == nil {
		return DeviceProfile{}, newCoreError(CodeInvalidArgument, "device.activate", nil)
	}
	var result DeviceProfile
	err := c.withOperationBudget(ctx, func(budgeted context.Context) error {
		var err error
		result, err = c.ensureActiveDevice(budgeted)
		return err
	})
	return result, err
}

// EnsureActiveDevice is the catalog precondition: register if needed and
// activate the current identity before signed catalog requests.
func (c *Client) EnsureActiveDevice(ctx context.Context) (DeviceProfile, error) {
	return c.ActivateDevice(ctx)
}

// ReplaceDeviceProfile registers a fresh anonymous identity and atomically replaces
// the persisted catalog profile only after registration has succeeded and the new
// profile has passed validation and size checks. A failed registration or Save
// leaves the previous persisted profile untouched.
func (c *Client) ReplaceDeviceProfile(ctx context.Context) (DeviceProfile, error) {
	profile, _, err := c.replaceDeviceProfile(ctx, nil)
	return profile, err
}

// replaceDeviceProfileIfGeneration prevents concurrent playback failures from
// registering multiple replacement identities for the same failed profile.
func (c *Client) replaceDeviceProfileIfGeneration(ctx context.Context, expectedGeneration uint64) (DeviceProfile, bool, error) {
	return c.replaceDeviceProfile(ctx, &expectedGeneration)
}

func (c *Client) replaceDeviceProfile(ctx context.Context, expectedGeneration *uint64) (DeviceProfile, bool, error) {
	if c == nil {
		return DeviceProfile{}, false, newCoreError(CodeInvalidArgument, "device.profile.replace", errors.New("nil client"))
	}

	var result DeviceProfile
	replaced := false
	err := c.withOperationBudget(ctx, func(operationCtx context.Context) error {
		const op = "device.profile.replace"
		if err := c.checkProfileStore(operationCtx, op); err != nil {
			return err
		}
		if c.deviceProtocol == nil {
			return newCoreError(CodeProtocolUnavailable, op, nil)
		}
		if err := c.acquireDeviceLock(operationCtx); err != nil {
			return err
		}
		defer c.releaseDeviceLock()

		// A concurrent operation may already have replaced this profile while
		// the failed playback route was running. Reuse its committed identity.
		if expectedGeneration != nil && c.playbackProfileGeneration.Load() != *expectedGeneration {
			current, err := c.loadDeviceProfile(operationCtx)
			if err != nil {
				if ErrorCodeOf(err) != CodeProfileNotFound {
					return err
				}
			} else {
				result = current
				return nil
			}
		}

		candidate, err := NewAnonymousDeviceProfile(c.device, nil, c.clock)
		if err != nil {
			return err
		}
		request, err := c.deviceProtocol.BuildRegistrationRequest(candidate, c.clock())
		guardRequestBodyClose(request)
		defer closeRequestBody(request)
		if err != nil {
			return newCoreError(CodeDeviceRegistration, op, err)
		}
		if err := validateBuiltRequest(request, http.MethodPost); err != nil {
			return newCoreError(CodeDeviceRegistration, op, err)
		}

		response, err := c.doWithPolicy(operationCtx, request, requestPolicy{noRedirect: true})
		if err != nil {
			return newCoreError(CodeDeviceRegistration, op, err)
		}
		body, readErr := readAndCloseResponse(response)
		if readErr != nil {
			return readErr
		}
		if response.StatusCode < 200 || response.StatusCode >= 300 {
			return newCoreError(CodeHTTPStatus, op, fmt.Errorf("registration returned HTTP %d", response.StatusCode))
		}
		registered, err := c.deviceProtocol.ParseRegistrationResponse(response.StatusCode, body)
		if err != nil {
			return newCoreError(CodeDeviceRegistration, op, err)
		}

		candidate.DeviceID = strings.TrimSpace(registered.DeviceID)
		candidate.InstallID = strings.TrimSpace(registered.InstallID)
		if registered.KlinkEGDI != "" {
			candidate.KlinkEGDI = registered.KlinkEGDI
		}
		captureAnonymousGuestCookies(&candidate, response.Cookies())
		candidate.RegisteredAt = c.clock().UTC()
		if candidate.KlinkEGDI != "" && candidate.TTReq != "" {
			nowMillis := candidate.RegisteredAt.UnixMilli()
			candidate.LastDeviceHeartbeatAt = nowMillis
			candidate.LastDeviceHeartbeatAttemptAt = nowMillis
		}
		if err := validateDeviceProfile(candidate); err != nil || candidate.DeviceID == "" || candidate.InstallID == "" {
			return newCoreError(CodeDeviceRegistration, op, errors.New("registration response did not contain a valid identity pair"))
		}

		stored, err := encodeDeviceProfile(candidate, c.maxProfileBytes)
		if err != nil {
			return err
		}
		if err := operationCtx.Err(); err != nil {
			return contextError(err, op)
		}
		// Save is the replacement commit point. ProfileStore.Save is required to
		// be atomic, so a failed save cannot expose a partial or empty profile.
		if err := c.profileStore.Save(operationCtx, cloneProfile(stored)); err != nil {
			if ctxErr := operationCtx.Err(); ctxErr != nil {
				return contextError(ctxErr, op)
			}
			return newCoreError(CodeProfileStore, op, err)
		}

		// Save is the persistent commit point. Runtime caches are updated only
		// while the Client remains open; Close must not be followed by late state
		// mutation from a store callback that returns after cancellation.
		c.lifecycleMu.Lock()
		if !c.closed {
			c.activatedDeviceID = ""
			c.playbackIdentityCache.invalidate()
			c.playbackProfileGeneration.Add(1)
		}
		c.lifecycleMu.Unlock()
		if ctxErr := operationCtx.Err(); ctxErr != nil {
			return contextError(ctxErr, op)
		}
		result = candidate
		replaced = true
		return nil
	})
	if err != nil {
		return DeviceProfile{}, false, err
	}
	return result, replaced, nil
}

func (c *Client) registerDevice(ctx context.Context) (DeviceProfile, error) {
	if c == nil {
		return DeviceProfile{}, newCoreError(CodeInvalidArgument, "device.register", nil)
	}
	if c.deviceProtocol == nil {
		return DeviceProfile{}, newCoreError(CodeProtocolUnavailable, "device.register", nil)
	}
	if err := c.acquireDeviceLock(ctx); err != nil {
		return DeviceProfile{}, err
	}
	defer c.releaseDeviceLock()
	return c.registerDeviceLocked(ctx)
}

func (c *Client) ensureActiveDevice(ctx context.Context) (DeviceProfile, error) {
	if c == nil {
		return DeviceProfile{}, newCoreError(CodeInvalidArgument, "device.activate", nil)
	}
	if c.deviceProtocol == nil {
		return DeviceProfile{}, newCoreError(CodeProtocolUnavailable, "device.activate", nil)
	}
	if err := c.acquireDeviceLock(ctx); err != nil {
		return DeviceProfile{}, err
	}
	defer c.releaseDeviceLock()
	profile, err := c.registerDeviceLocked(ctx)
	if err != nil {
		return DeviceProfile{}, err
	}
	profile = c.ensureDeviceHeartbeat(ctx, profile)
	if c.activatedDeviceID == profile.DeviceID {
		return profile, nil
	}
	request, err := c.deviceProtocol.BuildActivationRequest(profile, c.clock())
	guardRequestBodyClose(request)
	defer closeRequestBody(request)
	if err != nil {
		return DeviceProfile{}, newCoreError(CodeDeviceActivation, "device.activate", err)
	}
	if err := validateBuiltRequest(request, http.MethodGet); err != nil {
		return DeviceProfile{}, newCoreError(CodeDeviceActivation, "device.activate", err)
	}
	response, err := c.doWithPolicy(ctx, request, requestPolicy{noRedirect: true})
	if err != nil {
		return DeviceProfile{}, newCoreError(CodeDeviceActivation, "device.activate", err)
	}
	body, readErr := readAndCloseResponseBody(response)
	if readErr != nil {
		return DeviceProfile{}, readErr
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return DeviceProfile{}, newCoreError(CodeHTTPStatus, "device.activate", fmt.Errorf("activation returned HTTP %d", response.StatusCode))
	}
	if validator, ok := c.deviceProtocol.(deviceActivationResponseValidator); ok {
		if err := validator.validateActivationResponse(response.StatusCode, body); err != nil {
			return DeviceProfile{}, newCoreError(CodeHTTPStatus, "device.activate", err)
		}
	}
	c.activatedDeviceID = profile.DeviceID
	return profile, nil
}

// ensureDeviceHeartbeat best-effort refreshes anonymous guest state.
// A response with a different identity pair is rejected without mutating the
// existing identity, EGDI or Cookie state.
func (c *Client) ensureDeviceHeartbeat(ctx context.Context, profile DeviceProfile) DeviceProfile {
	heartbeatProtocol, ok := c.deviceProtocol.(DeviceHeartbeatProtocol)
	if !ok || ctx == nil || ctx.Err() != nil {
		return profile
	}
	now := c.clock()
	nowMillis := now.UnixMilli()
	const heartbeatInterval = int64((6 * time.Hour) / time.Millisecond)
	const retryInterval = int64((30 * time.Minute) / time.Millisecond)
	due := profile.KlinkEGDI == "" || profile.LastDeviceHeartbeatAt <= 0 ||
		nowMillis < profile.LastDeviceHeartbeatAt ||
		nowMillis-profile.LastDeviceHeartbeatAt >= heartbeatInterval
	if !due {
		return profile
	}
	if profile.LastDeviceHeartbeatAttemptAt > 0 &&
		nowMillis >= profile.LastDeviceHeartbeatAttemptAt &&
		nowMillis-profile.LastDeviceHeartbeatAttemptAt < retryInterval {
		return profile
	}

	profile.LastDeviceHeartbeatAttemptAt = nowMillis
	// Persist the attempt before network I/O so a failed request is not retried
	// on every operation or immediately after process restart.
	if err := c.saveDeviceProfile(ctx, profile); err != nil {
		return profile
	}
	request, err := heartbeatProtocol.BuildHeartbeatRequest(profile, now)
	guardRequestBodyClose(request)
	defer closeRequestBody(request)
	if err != nil || validateBuiltRequest(request, http.MethodPost) != nil {
		return profile
	}

	heartbeatCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	response, err := c.doWithPolicy(heartbeatCtx, request, requestPolicy{noRedirect: true})
	if err != nil {
		return profile
	}
	body, err := readAndCloseResponse(response)
	if err != nil || response.StatusCode < 200 || response.StatusCode >= 300 {
		return profile
	}
	refreshed, err := c.deviceProtocol.ParseRegistrationResponse(response.StatusCode, body)
	if err != nil || refreshed.DeviceID != profile.DeviceID || refreshed.InstallID != profile.InstallID {
		return profile
	}
	if refreshed.KlinkEGDI != "" {
		profile.KlinkEGDI = refreshed.KlinkEGDI
	}
	captureAnonymousGuestCookies(&profile, response.Cookies())
	profile.LastDeviceHeartbeatAt = nowMillis
	_ = c.saveDeviceProfile(ctx, profile)
	return profile
}

// captureAnonymousGuestCookies stores only the three anonymous cookie fields
// used by the v1.0.3 guest request chain. Account/session cookies are ignored.
func captureAnonymousGuestCookies(profile *DeviceProfile, cookies []*http.Cookie) {
	if profile == nil {
		return
	}
	for _, cookie := range cookies {
		if cookie == nil || cookie.Value == "" || len(cookie.Value) > 4096 ||
			hasControlChars(cookie.Value) || strings.Contains(cookie.Value, ";") {
			continue
		}
		switch strings.ToLower(cookie.Name) {
		case "ttreq":
			profile.TTReq = cookie.Value
		case "store-region":
			profile.StoreRegion = cookie.Value
		case "store-region-src":
			profile.StoreRegionSrc = cookie.Value
		}
	}
}

func (c *Client) registerDeviceLocked(ctx context.Context) (DeviceProfile, error) {
	profile, err := c.loadDeviceProfile(ctx)
	if err != nil {
		if ErrorCodeOf(err) != CodeProfileNotFound {
			return DeviceProfile{}, err
		}
		profile, err = NewAnonymousDeviceProfile(c.device, nil, c.clock)
		if err != nil {
			return DeviceProfile{}, err
		}
		if err := c.saveDeviceProfile(ctx, profile); err != nil {
			return DeviceProfile{}, err
		}
	}
	if profile.DeviceID != "" && profile.InstallID != "" {
		return profile, nil
	}
	request, err := c.deviceProtocol.BuildRegistrationRequest(profile, c.clock())
	guardRequestBodyClose(request)
	defer closeRequestBody(request)
	if err != nil {
		return DeviceProfile{}, newCoreError(CodeDeviceRegistration, "device.register", err)
	}
	if err := validateBuiltRequest(request, http.MethodPost); err != nil {
		return DeviceProfile{}, newCoreError(CodeDeviceRegistration, "device.register", err)
	}
	response, err := c.doWithPolicy(ctx, request, requestPolicy{noRedirect: true})
	if err != nil {
		return DeviceProfile{}, newCoreError(CodeDeviceRegistration, "device.register", err)
	}
	body, readErr := readAndCloseResponse(response)
	if readErr != nil {
		return DeviceProfile{}, readErr
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return DeviceProfile{}, newCoreError(CodeHTTPStatus, "device.register", fmt.Errorf("registration returned HTTP %d", response.StatusCode))
	}
	registered, err := c.deviceProtocol.ParseRegistrationResponse(response.StatusCode, body)
	if err != nil {
		return DeviceProfile{}, newCoreError(CodeDeviceRegistration, "device.register", err)
	}
	profile.DeviceID = strings.TrimSpace(registered.DeviceID)
	profile.InstallID = strings.TrimSpace(registered.InstallID)
	if registered.KlinkEGDI != "" {
		profile.KlinkEGDI = registered.KlinkEGDI
	}
	captureAnonymousGuestCookies(&profile, response.Cookies())
	profile.RegisteredAt = c.clock().UTC()
	if err := validateDeviceProfile(profile); err != nil || profile.DeviceID == "" || profile.InstallID == "" {
		return DeviceProfile{}, newCoreError(CodeDeviceRegistration, "device.register", fmt.Errorf("registration response did not contain a valid identity pair"))
	}
	if err := c.saveDeviceProfile(ctx, profile); err != nil {
		return DeviceProfile{}, err
	}
	return profile, nil
}

func validateBuiltRequest(request *http.Request, method string) error {
	if request == nil || request.URL == nil || request.URL.Host == "" {
		return fmt.Errorf("protocol adapter returned an incomplete request")
	}
	if request.Method != method {
		return fmt.Errorf("protocol adapter returned an unexpected method")
	}
	if request.URL.Scheme != "http" && request.URL.Scheme != "https" {
		return fmt.Errorf("protocol adapter returned an unsupported URL scheme")
	}
	if request.URL.User != nil {
		return fmt.Errorf("protocol adapter returned a URL with userinfo")
	}
	return nil
}

func (c *Client) acquireDeviceLock(ctx context.Context) error {
	if ctx == nil {
		return newCoreError(CodeInvalidArgument, "device.lock", nil)
	}
	select {
	case <-ctx.Done():
		return contextError(ctx.Err(), "device.lock")
	case <-c.deviceLock:
		return nil
	}
}

func (c *Client) releaseDeviceLock() {
	c.deviceLock <- struct{}{}
}
