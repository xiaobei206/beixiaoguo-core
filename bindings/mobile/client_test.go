package mobile

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	core "github.com/xiaobei206/beixiaoguo-core"
)

func testDevice() core.DeviceDescriptor {
	return core.DeviceDescriptor{
		Brand: "Test", Model: "Test Phone", OSVersion: "17",
		OSAPI: 37, Build: "TEST-BUILD", ROMVersion: "test-rom-release",
		Resolution: "2400*1080", DPI: 440, Channel: "test-channel",
	}
}

func TestNewClientRequiresValidDeviceWhenProfileIsAbsent(t *testing.T) {
	device := testDevice()
	encoded, err := json.Marshal(device)
	if err != nil {
		t.Fatal(err)
	}
	client, err := NewClient(string(encoded), "")
	if err != nil {
		t.Fatal(err)
	}
	if got := client.ProfileJSON(); got != "" {
		t.Fatalf("new profile snapshot = %q, want empty before first operation", got)
	}
	if err := client.SetOperationTimeoutMillis(30_000); err != nil {
		t.Fatalf("valid operation timeout rejected: %v", err)
	}
	for _, invalid := range []int64{0, 999, 300_001} {
		if err := client.SetOperationTimeoutMillis(invalid); err == nil {
			t.Errorf("invalid timeout %d was accepted", invalid)
		}
	}
	client.Close()
	if got := client.ProfileJSON(); got != "" {
		t.Fatalf("closed profile snapshot = %q, want empty", got)
	}
	if _, err := client.SearchCatalog("query", "", 20); err == nil || err.Error() != "client_closed" {
		t.Fatalf("operation after Close error = %v, want client_closed", err)
	}
}

func TestNewClientRestoresDeviceFromSavedProfile(t *testing.T) {
	device := testDevice()
	profile, err := core.NewAnonymousDeviceProfile(device, nil, func() time.Time {
		return time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)
	})
	if err != nil {
		t.Fatal(err)
	}
	profile.DeviceID = "7100000000000011"
	profile.InstallID = "7200000000000022"
	encoded, err := json.Marshal(profile)
	if err != nil {
		t.Fatal(err)
	}

	client, err := NewClient("", string(encoded))
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if got := client.ProfileJSON(); got != string(encoded) {
		t.Fatal("restored ProfileJSON differs from supplied snapshot")
	}

	mismatch := device
	mismatch.ROMVersion = "different-rom"
	mismatchJSON, err := json.Marshal(mismatch)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewClient(string(mismatchJSON), string(encoded)); err == nil || err.Error() != "invalid_argument" {
		t.Fatalf("mismatched descriptor error = %v, want invalid_argument", err)
	}
}

func TestNewClientRejectsInvalidRestoredProfileContents(t *testing.T) {
	makeProfile := func(t *testing.T) core.DeviceProfile {
		t.Helper()
		profile, err := core.NewAnonymousDeviceProfile(testDevice(), nil, func() time.Time {
			return time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)
		})
		if err != nil {
			t.Fatal(err)
		}
		return profile
	}
	cases := []struct {
		name   string
		mutate func(*core.DeviceProfile)
	}{
		{
			name: "incomplete registered identity pair",
			mutate: func(profile *core.DeviceProfile) {
				profile.DeviceID = "7100000000000011"
			},
		},
		{
			name: "missing creation timestamp",
			mutate: func(profile *core.DeviceProfile) {
				profile.CreatedAt = time.Time{}
			},
		},
		{
			name: "invalid guest state",
			mutate: func(profile *core.DeviceProfile) {
				profile.TTReq = "bad\nstate"
			},
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			profile := makeProfile(t)
			test.mutate(&profile)
			encoded, err := json.Marshal(profile)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := NewClient("", string(encoded)); err == nil || err.Error() != "profile_invalid" {
				t.Fatalf("restoring invalid profile error = %v, want profile_invalid", err)
			}
		})
	}
}

func TestNewClientRejectsInvalidAndOversizedJSON(t *testing.T) {
	valid, _ := json.Marshal(testDevice())
	cases := []struct {
		name    string
		device  string
		profile string
	}{
		{name: "missing device", profile: ""},
		{name: "malformed device", device: "{"},
		{name: "unknown device field", device: strings.TrimSuffix(string(valid), "}") + `, "unexpected": true}`},
		{name: "oversized device", device: strings.Repeat(" ", maxDeviceJSONBytes+1)},
		{name: "malformed profile", device: string(valid), profile: "{"},
		{name: "unsupported profile schema", profile: `{"schema_version":2}`},
		{name: "oversized profile", profile: strings.Repeat("x", maxProfileJSONBytes+1)},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if _, err := NewClient(test.device, test.profile); err == nil {
				t.Fatal("invalid JSON was accepted")
			}
		})
	}
}

func TestMemoryProfileStoreReturnsIndependentSnapshots(t *testing.T) {
	store := &memoryProfileStore{}
	initial := []byte(`{"schema_version":1,"profile":"fixture"}`)
	if err := store.Save(context.Background(), core.Profile{SchemaVersion: 1, Data: initial}); err != nil {
		t.Fatal(err)
	}
	initial[0] = '!'
	loaded, err := store.Load(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	loaded.Data[0] = '!'
	again, err := store.Load(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if string(again.Data) != `{"schema_version":1,"profile":"fixture"}` {
		t.Fatalf("store snapshot was aliased: %q", again.Data)
	}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := store.Load(cancelled); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled Load error = %v", err)
	}
	if err := store.Delete(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Load(context.Background()); !errors.Is(err, core.ErrProfileNotFound) {
		t.Fatalf("Load after Delete error = %v", err)
	}
}

func TestDecodeCatalogCategoryFiltersIsStrictAndBounded(t *testing.T) {
	filters, err := decodeCatalogCategoryFilters(`{"book_status":"0","sort_by":"76"}`)
	if err != nil {
		t.Fatalf("valid category filters rejected: %v", err)
	}
	if filters["book_status"] != "0" || filters["sort_by"] != "76" || len(filters) != 2 {
		t.Fatalf("decoded category filters = %#v", filters)
	}
	if filters, err := decodeCatalogCategoryFilters(""); err != nil || filters != nil {
		t.Fatalf("empty filters = %#v, err=%v; want nil filters without error", filters, err)
	}

	invalid := []string{
		"null",
		"[]",
		`{"book_status":"0","book_status":"1"}`,
		`{"book_status":"0","` + "\\u0062" + `ook_status":"1"}`,
		"{",
		strings.Repeat(" ", maxOptionsJSONBytes+1),
	}
	for _, raw := range invalid {
		if _, err := decodeCatalogCategoryFilters(raw); err == nil {
			t.Errorf("invalid category filter JSON accepted: %.80q", raw)
		}
	}
}

func TestDecodeCatalogSearchOptionsIsStrictAndBounded(t *testing.T) {
	options, err := decodeCatalogSearchOptions(`{"query":"lantern court","cursor":"20","page_size":10,"filters":["content_type_dynamic_comic","content_type_short_play"]}`)
	if err != nil {
		t.Fatal(err)
	}
	if options.Query != "lantern court" || options.Cursor != "20" || options.PageSize != 10 ||
		len(options.Filters) != 2 || options.Filters[0] != "content_type_dynamic_comic" {
		t.Fatalf("decoded options = %+v", options)
	}
	invalid := []string{
		"",
		"{",
		"null",
		`{"query":"q","unexpected":true}`,
		`{"query":"first","query":"second"}`,
		`{"query":"first","\u0071uery":"second"}`,
		`{"query":"q"} {}`,
		`{"query":"q","filters":"content_type_short_play"}`,
		strings.Repeat(" ", maxOptionsJSONBytes+1),
	}
	manyFilters := make([]string, maxMobileCatalogSearchFilters+1)
	for i := range manyFilters {
		manyFilters[i] = "content_type_short_play"
	}
	manyJSON, err := json.Marshal(map[string]any{"query": "q", "filters": manyFilters})
	if err != nil {
		t.Fatal(err)
	}
	invalid = append(invalid, string(manyJSON))
	for _, raw := range invalid {
		if _, err := decodeCatalogSearchOptions(raw); err == nil {
			t.Errorf("invalid catalog search options were accepted: %.80q", raw)
		}
	}
}

func TestDecodeStrictJSONRequiresObjectRoot(t *testing.T) {
	for _, raw := range []string{"null", "[]", `"value"`, "1", "true"} {
		var target map[string]any
		if err := decodeStrictJSON(raw, &target); err == nil {
			t.Errorf("non-object JSON root was accepted: %s", raw)
		}
	}

	var target map[string]any
	if err := decodeStrictJSON(" \n {\"value\":\"ok\"}", &target); err != nil {
		t.Fatalf("valid object with leading JSON whitespace was rejected: %v", err)
	}
}

func TestDecodeStrictJSONRejectsDuplicateMembersRecursively(t *testing.T) {
	invalid := []string{
		`{"query":"first","query":"second"}`,
		`{"query":"first","\u0071uery":"second"}`,
		`{"outer":{"value":"first","value":"second"}}`,
	}
	for _, raw := range invalid {
		var target map[string]any
		if err := decodeStrictJSON(raw, &target); err == nil {
			t.Errorf("duplicate JSON member was accepted: %s", raw)
		}
	}

	var target map[string]any
	if err := decodeStrictJSON(`{"first":{"value":1},"second":{"value":2}}`, &target); err != nil {
		t.Fatalf("same member names in separate objects should be valid: %v", err)
	}
}

func TestDecodeStrictJSONBoundsNestingDepth(t *testing.T) {
	makeNestedObjects := func(depth int) string {
		return `{"value":` + strings.Repeat(`{"x":`, depth) + "0" + strings.Repeat("}", depth) + "}"
	}

	// The root object consumes one level, so this is exactly the supported limit.
	atLimit := makeNestedObjects(maxMobileJSONNestingDepth - 1)
	var target map[string]any
	if err := decodeStrictJSON(atLimit, &target); err != nil {
		t.Fatalf("JSON at the nesting limit was rejected: %v", err)
	}

	// One extra nested object must be rejected by the duplicate-key preflight
	// before the typed decoder recursively materializes the object tree.
	overLimit := makeNestedObjects(maxMobileJSONNestingDepth)
	if err := decodeStrictJSON(overLimit, &target); err == nil {
		t.Fatal("JSON beyond the nesting limit was accepted")
	}
}

func TestDecodeSeriesBatchIDsBoundsNestingDepth(t *testing.T) {
	makeNestedArrays := func(depth int) string {
		return strings.Repeat("[", depth) + `"7100000000000901"` + strings.Repeat("]", depth)
	}

	// The general scanner permits exactly the configured number of containers.
	// This payload is schema-invalid for []string, but must fail at type decode,
	// not at the resource-bound preflight.
	atLimit := makeNestedArrays(maxMobileJSONNestingDepth)
	if _, err := decodeSeriesBatchIDs(atLimit); err == nil || strings.Contains(err.Error(), "nesting exceeds its limit") {
		t.Fatalf("input at nesting limit should reach []string type validation, err=%v", err)
	}

	// SeriesBatch previously sent this path directly to json.Unmarshal, bypassing
	// the explicit depth bound used by the other mobile JSON entry points.
	overLimit := makeNestedArrays(maxMobileJSONNestingDepth + 1)
	if _, err := decodeSeriesBatchIDs(overLimit); err == nil || !strings.Contains(err.Error(), "nesting exceeds its limit") {
		t.Fatalf("over-depth SeriesBatch input error = %v, want nesting-limit rejection", err)
	}
}

func TestDecodePlaybackOptionsIsStrictAndBounded(t *testing.T) {
	options, err := decodePlaybackOptions(`{"quality":"1080p","supported_codecs":["h264","hevc"],"preferred_codecs":["hevc"]}`)
	if err != nil {
		t.Fatal(err)
	}
	if options.Quality != "1080p" || len(options.Capabilities.SupportedCodecs) != 2 ||
		options.Capabilities.PreferredCodecs[0] != "hevc" {
		t.Fatalf("decoded options = %+v", options)
	}
	for _, invalid := range []string{
		"null",
		`{"unknown":true}`,
		`{"supported_codecs":[""]}`,
		`{"supported_codecs":["` + strings.Repeat("x", 65) + `"]}`,
		`{"quality":" 1080p"}`,
		`{"quality":"1080p\t"}`,
		`{"quality":"bad\u0001value"}`,
		`{"quality":"` + strings.Repeat("x", 33) + `"}`,
		strings.Repeat(" ", maxOptionsJSONBytes+1),
	} {
		if _, err := decodePlaybackOptions(invalid); err == nil {
			t.Errorf("invalid options were accepted: %.80q", invalid)
		}
	}
}

func TestMobileFacadePublicAPIBaseline(t *testing.T) {
	clientType := reflect.TypeOf((*Client)(nil))
	want := []struct {
		name      string
		signature reflect.Type
	}{
		{name: "Cancel", signature: reflect.TypeOf((*Client).Cancel)},
		{name: "CatalogAlbum", signature: reflect.TypeOf((*Client).CatalogAlbum)},
		{name: "CatalogCategories", signature: reflect.TypeOf((*Client).CatalogCategories)},
		{name: "CatalogCategoryLanding", signature: reflect.TypeOf((*Client).CatalogCategoryLanding)},
		{name: "CatalogRankGroups", signature: reflect.TypeOf((*Client).CatalogRankGroups)},
		{name: "CatalogRankRows", signature: reflect.TypeOf((*Client).CatalogRankRows)},
		{name: "Close", signature: reflect.TypeOf((*Client).Close)},
		{name: "DiscoverCatalog", signature: reflect.TypeOf((*Client).DiscoverCatalog)},
		{name: "EnsureActiveDevice", signature: reflect.TypeOf((*Client).EnsureActiveDevice)},
		{name: "GetSeriesDetail", signature: reflect.TypeOf((*Client).GetSeriesDetail)},
		{name: "HotSearch", signature: reflect.TypeOf((*Client).HotSearch)},
		{name: "ListDanmaku", signature: reflect.TypeOf((*Client).ListDanmaku)},
		{name: "NewReleases", signature: reflect.TypeOf((*Client).NewReleases)},
		{name: "Person", signature: reflect.TypeOf((*Client).Person)},
		{name: "PersonWorks", signature: reflect.TypeOf((*Client).PersonWorks)},
		{name: "ProfileJSON", signature: reflect.TypeOf((*Client).ProfileJSON)},
		{name: "ReplaceDeviceProfile", signature: reflect.TypeOf((*Client).ReplaceDeviceProfile)},
		{name: "ResetProfile", signature: reflect.TypeOf((*Client).ResetProfile)},
		{name: "ResolvePlayback", signature: reflect.TypeOf((*Client).ResolvePlayback)},
		{name: "SearchCatalog", signature: reflect.TypeOf((*Client).SearchCatalog)},
		{name: "SearchCatalogWithOptions", signature: reflect.TypeOf((*Client).SearchCatalogWithOptions)},
		{name: "SearchCues", signature: reflect.TypeOf((*Client).SearchCues)},
		{name: "SearchSuggestions", signature: reflect.TypeOf((*Client).SearchSuggestions)},
		{name: "SeriesBatch", signature: reflect.TypeOf((*Client).SeriesBatch)},
		{name: "SeriesRecommendations", signature: reflect.TypeOf((*Client).SeriesRecommendations)},
		{name: "SeriesSeasons", signature: reflect.TypeOf((*Client).SeriesSeasons)},
		{name: "SetOperationTimeoutMillis", signature: reflect.TypeOf((*Client).SetOperationTimeoutMillis)},
		{name: "ShortFilter", signature: reflect.TypeOf((*Client).ShortFilter)},
		{name: "ShortFilterPanel", signature: reflect.TypeOf((*Client).ShortFilterPanel)},
		{name: "ShortRank", signature: reflect.TypeOf((*Client).ShortRank)},
	}
	if clientType.NumMethod() != len(want) {
		t.Fatalf("mobile Client exposes %d methods, want frozen allowlist of %d", clientType.NumMethod(), len(want))
	}
	for index, expected := range want {
		method := clientType.Method(index)
		if method.Name != expected.name {
			t.Errorf("mobile public method %d = %q, want %q", index, method.Name, expected.name)
		}
		if method.Type != expected.signature {
			t.Errorf("mobile public signature %s = %s, want %s", method.Name, method.Type, expected.signature)
		}
	}
	constructor := reflect.TypeOf(NewClient)
	expectedConstructor := reflect.TypeOf(func(string, string) (*Client, error) { return nil, nil })
	if constructor != expectedConstructor {
		t.Fatalf("NewClient public signature = %s, want %s", constructor, expectedConstructor)
	}
}

func TestMobileFacadeExportedSignaturesUseOnlySupportedTypes(t *testing.T) {
	clientType := reflect.TypeOf((*Client)(nil))
	allowed := func(value reflect.Type) bool {
		if value == reflect.TypeOf((*error)(nil)).Elem() || value == clientType {
			return true
		}
		switch value.Kind() {
		case reflect.String, reflect.Bool, reflect.Int32, reflect.Int64:
			return true
		default:
			return false
		}
	}
	for index := 0; index < clientType.NumMethod(); index++ {
		method := clientType.Method(index)
		for argument := 0; argument < method.Type.NumIn(); argument++ {
			if !allowed(method.Type.In(argument)) {
				t.Errorf("exported method %s argument %d exposes unsupported type %s", method.Name, argument, method.Type.In(argument))
			}
		}
		for result := 0; result < method.Type.NumOut(); result++ {
			if !allowed(method.Type.Out(result)) {
				t.Errorf("exported method %s result %d exposes unsupported type %s", method.Name, result, method.Type.Out(result))
			}
		}
	}
	for index := 0; index < clientType.Elem().NumField(); index++ {
		field := clientType.Elem().Field(index)
		if field.PkgPath == "" {
			t.Errorf("mobile Client unexpectedly exposes field %s", field.Name)
		}
	}
	constructor := reflect.TypeOf(NewClient)
	for index := 0; index < constructor.NumIn(); index++ {
		if constructor.In(index).Kind() != reflect.String {
			t.Errorf("NewClient argument %d has unsupported type %s", index, constructor.In(index))
		}
	}
	if constructor.NumOut() != 2 || constructor.Out(0) != clientType ||
		constructor.Out(1) != reflect.TypeOf((*error)(nil)).Elem() {
		t.Fatalf("NewClient signature = %s", constructor)
	}
}

func TestMobileFacadeDoesNotExportProtectedContentKeys(t *testing.T) {
	clientType := reflect.TypeOf((*Client)(nil))
	for _, name := range []string{
		"DeriveSelectedContentKey",
		"SelectedContentKey",
		"DeriveContentKey",
		"KeyMaterial",
	} {
		if _, exists := clientType.MethodByName(name); exists {
			t.Errorf("mobile API must not export protected content key method %q", name)
		}
	}
}

type fakeDeviceProtocol struct {
	origin string
}

func (p fakeDeviceProtocol) BuildRegistrationRequest(_ core.DeviceProfile, _ time.Time) (*http.Request, error) {
	return http.NewRequest(http.MethodPost, p.origin+"/register", strings.NewReader("{}"))
}

func (p fakeDeviceProtocol) ParseRegistrationResponse(status int, _ []byte) (core.RegistrationResult, error) {
	if status < 200 || status >= 300 {
		return core.RegistrationResult{}, errors.New("unexpected registration status")
	}
	return core.RegistrationResult{DeviceID: "7100000000000011", InstallID: "7200000000000022"}, nil
}

func (p fakeDeviceProtocol) BuildActivationRequest(_ core.DeviceProfile, _ time.Time) (*http.Request, error) {
	return http.NewRequest(http.MethodGet, p.origin+"/activate", nil)
}

type fakeCatalogProtocol struct {
	origin string
}

func (p fakeCatalogProtocol) BuildSearchRequest(_ core.DeviceProfile, options core.CatalogSearchOptions, _ time.Time) (*http.Request, error) {
	request, err := http.NewRequest(http.MethodGet, p.origin+"/search", nil)
	if err != nil {
		return nil, err
	}
	query := request.URL.Query()
	query.Set("query", options.Query)
	query.Set("cursor", options.Cursor)
	request.URL.RawQuery = query.Encode()
	return request, nil
}

func (fakeCatalogProtocol) ParseSearchResponse(status int, body []byte) (core.CatalogPage, error) {
	if status < 200 || status >= 300 {
		return core.CatalogPage{}, errors.New("unexpected search status")
	}
	var page core.CatalogPage
	if err := json.Unmarshal(body, &page); err != nil {
		return core.CatalogPage{}, err
	}
	return page, nil
}

type fakeSigner struct{}

func (fakeSigner) Sign(_ context.Context, input core.SigningInput) (core.Signature, error) {
	return core.Signature{
		URL:     input.URL,
		Headers: http.Header{"X-Test-Signature": []string{"fixture-signature"}},
	}, nil
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (function roundTripperFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return function(request)
}

type replacementTestDeviceProtocol struct {
	origin string
}

func (p replacementTestDeviceProtocol) BuildRegistrationRequest(_ core.DeviceProfile, _ time.Time) (*http.Request, error) {
	return http.NewRequest(http.MethodPost, p.origin+"/register", strings.NewReader("{}"))
}

func (p replacementTestDeviceProtocol) ParseRegistrationResponse(status int, body []byte) (core.RegistrationResult, error) {
	if status < 200 || status >= 300 {
		return core.RegistrationResult{}, errors.New("unexpected registration status")
	}
	var response struct {
		DeviceID  string `json:"device_id_str"`
		InstallID string `json:"install_id_str"`
		KlinkEGDI string `json:"klink_egdi"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return core.RegistrationResult{}, err
	}
	return core.RegistrationResult{
		DeviceID: response.DeviceID, InstallID: response.InstallID, KlinkEGDI: response.KlinkEGDI,
	}, nil
}

func (p replacementTestDeviceProtocol) BuildActivationRequest(_ core.DeviceProfile, _ time.Time) (*http.Request, error) {
	return http.NewRequest(http.MethodGet, p.origin+"/activate", nil)
}

func newTestMobileClient(t *testing.T, server *httptest.Server, store *memoryProfileStore) *Client {
	return newTestMobileClientWithDeviceProtocol(t, server, store, fakeDeviceProtocol{origin: server.URL})
}

func newTestMobileClientWithDeviceProtocol(t *testing.T, server *httptest.Server, store *memoryProfileStore, deviceProtocol core.DeviceProtocol) *Client {
	return newTestMobileClientWithProfileStore(t, server, store, store, deviceProtocol)
}

func newTestMobileClientWithProfileStore(t *testing.T, server *httptest.Server, profileStore core.ProfileStore, snapshotStore *memoryProfileStore, deviceProtocol core.DeviceProtocol) *Client {
	t.Helper()
	inner, err := core.NewClient(core.Options{
		RoundTripper: roundTripperFunc(func(request *http.Request) (*http.Response, error) {
			return server.Client().Transport.RoundTrip(request)
		}),
		ProfileStore:             profileStore,
		Device:                   testDevice(),
		DeviceProtocol:           deviceProtocol,
		CatalogProtocol:          fakeCatalogProtocol{origin: server.URL},
		SeriesProtocol:           core.V103CatalogProtocol{APIOrigin: server.URL},
		CatalogExtrasProtocol:    core.V103CatalogProtocol{APIOrigin: server.URL},
		CatalogDiscoveryProtocol: core.V103CatalogProtocol{APIOrigin: server.URL},
		CatalogRankingProtocol:   core.V103CatalogProtocol{APIOrigin: server.URL},
		PersonProtocol:           core.V103CatalogProtocol{APIOrigin: server.URL},
		ShortFilterProtocol:      core.V103CatalogProtocol{APIOrigin: server.URL, DistributionOrigin: server.URL},
		Signer:                   fakeSigner{},
		RequestTimeout:           2 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	return newClient(inner, snapshotStore)
}

type blockingDeleteProfileStore struct {
	core.ProfileStore
	entered chan struct{}
	release chan struct{}
	once    sync.Once
}

func (s *blockingDeleteProfileStore) Delete(ctx context.Context) error {
	s.once.Do(func() { close(s.entered) })
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-s.release:
		return errors.New("delete released without cancellation")
	}
}

func TestMobileReplaceDeviceProfileReturnsCommittedProfileJSON(t *testing.T) {
	var mu sync.Mutex
	registrations := 0
	activations := 0
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch request.URL.Path {
		case "/register":
			registrations++
			if registrations > 1 {
				_, _ = writer.Write([]byte(`{"device_id_str":"7100000000000099","install_id_str":"7200000000000088","klink_egdi":"fixture-egdi"}`))
			} else {
				_, _ = writer.Write([]byte(`{"device_id_str":"7100000000000011","install_id_str":"7200000000000022","klink_egdi":"fixture-egdi"}`))
			}
		case "/activate":
			activations++
			writer.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(writer, request)
		}
	}))
	t.Cleanup(server.Close)

	store := &memoryProfileStore{}
	client := newTestMobileClientWithDeviceProtocol(t, server, store, replacementTestDeviceProtocol{origin: server.URL})
	defer client.Close()
	if _, err := client.EnsureActiveDevice(); err != nil {
		t.Fatalf("EnsureActiveDevice: %v", err)
	}
	var before core.DeviceProfile
	if err := json.Unmarshal([]byte(client.ProfileJSON()), &before); err != nil {
		t.Fatalf("decode current profile: %v", err)
	}
	if before.DeviceID != "7100000000000011" {
		t.Fatalf("initial profile ID=%q", before.DeviceID)
	}

	replacedJSON, err := client.ReplaceDeviceProfile()
	if err != nil {
		t.Fatalf("ReplaceDeviceProfile: %v", err)
	}
	var envelope struct {
		Data struct {
			Replaced bool `json:"replaced"`
		} `json:"data"`
		ProfileJSON string `json:"profile_json"`
	}
	if err := json.Unmarshal([]byte(replacedJSON), &envelope); err != nil {
		t.Fatalf("decode replacement envelope: %v", err)
	}
	if !envelope.Data.Replaced || envelope.ProfileJSON == "" || envelope.ProfileJSON != client.ProfileJSON() {
		t.Fatalf("replacement envelope did not return committed snapshot: %+v", envelope)
	}
	var after core.DeviceProfile
	if err := json.Unmarshal([]byte(envelope.ProfileJSON), &after); err != nil {
		t.Fatalf("decode replacement profile: %v", err)
	}
	if after.DeviceID != "7100000000000099" || after.InstallID != "7200000000000088" ||
		after.CDID == before.CDID || after.OpenUDID == before.OpenUDID {
		t.Fatalf("replacement did not produce fresh anonymous profile: before=%+v after=%+v", before, after)
	}
	mu.Lock()
	defer mu.Unlock()
	if registrations != 2 || activations != 1 {
		t.Fatalf("register calls=%d activation calls=%d, want 2 and 1", registrations, activations)
	}
}

func TestMobileSearchAuxiliaryMethodsReturnDataAndUpdatedProfile(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/register":
			_, _ = writer.Write([]byte(`{"device_id_str":"7100000000000011","install_id_str":"7200000000000022"}`))
		case "/activate":
			writer.WriteHeader(http.StatusNoContent)
		case "/reading/bookapi/search/suggest/v1/":
			if request.URL.Query().Get("q") != "lantern" || request.Header.Get("X-Test-Signature") == "" {
				t.Errorf("unexpected suggestions request: %s", request.URL)
			}
			_, _ = writer.Write([]byte(`{"code":0,"data":{"query_result_v2":[{"name":"Lantern Court","keyword":"7100000000000101","word_type":2}]}}`))
		case "/reading/bookapi/search/cue/v1/":
			if request.URL.Query().Get("cue_type") != "1" || request.Header.Get("X-Test-Signature") == "" {
				t.Errorf("unexpected cues request: %s", request.URL)
			}
			_, _ = writer.Write([]byte(`{"code":0,"data_v1":[{"text":"书名"},{"text":"主角"}]}`))
		case "/reading/bookapi/plan/v1/":
			if request.URL.Query().Get("from") != "search_input_page" || request.Header.Get("X-Test-Signature") == "" {
				t.Errorf("unexpected hot-search request: %s", request.URL)
			}
			lynx := `[{"cell_data":[{"cell_name":"短剧热搜榜","video_data":[{"series_id":"7100000000000811","title":"Hot Work"}]}]}]`
			payload, _ := json.Marshal(map[string]any{"code": 0, "data": []any{map[string]any{"lynx_data": lynx}}})
			_, _ = writer.Write(payload)
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	store := &memoryProfileStore{}
	inner, err := core.NewClient(core.Options{
		RoundTripper: roundTripperFunc(func(request *http.Request) (*http.Response, error) {
			return server.Client().Transport.RoundTrip(request)
		}),
		ProfileStore:          store,
		Device:                testDevice(),
		DeviceProtocol:        fakeDeviceProtocol{origin: server.URL},
		CatalogExtrasProtocol: core.V103CatalogProtocol{APIOrigin: server.URL},
		Signer:                fakeSigner{},
		RequestTimeout:        2 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	client := newClient(inner, store)
	defer client.Close()

	suggestionsJSON, err := client.SearchSuggestions(" lantern ")
	if err != nil {
		t.Fatal(err)
	}
	var suggestionEnvelope struct {
		Data        []core.CatalogSuggestion `json:"data"`
		ProfileJSON string                   `json:"profile_json"`
	}
	if err := json.Unmarshal([]byte(suggestionsJSON), &suggestionEnvelope); err != nil {
		t.Fatal(err)
	}
	if len(suggestionEnvelope.Data) != 1 || suggestionEnvelope.Data[0].Text != "Lantern Court" ||
		suggestionEnvelope.Data[0].Keyword != "7100000000000101" || suggestionEnvelope.ProfileJSON == "" {
		t.Fatalf("mobile suggestions envelope = %#v", suggestionEnvelope)
	}

	cuesJSON, err := client.SearchCues()
	if err != nil {
		t.Fatal(err)
	}
	var cueEnvelope struct {
		Data        []string `json:"data"`
		ProfileJSON string   `json:"profile_json"`
	}
	if err := json.Unmarshal([]byte(cuesJSON), &cueEnvelope); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(cueEnvelope.Data, []string{"书名", "主角"}) ||
		cueEnvelope.ProfileJSON != suggestionEnvelope.ProfileJSON {
		t.Fatalf("mobile cues envelope = %#v", cueEnvelope)
	}

	hotJSON, err := client.HotSearch()
	if err != nil {
		t.Fatal(err)
	}
	var hotEnvelope struct {
		Data        core.CatalogHotSearch `json:"data"`
		ProfileJSON string                `json:"profile_json"`
	}
	if err := json.Unmarshal([]byte(hotJSON), &hotEnvelope); err != nil {
		t.Fatal(err)
	}
	if len(hotEnvelope.Data.Boards) != 1 || len(hotEnvelope.Data.Boards[0].Items) != 1 ||
		hotEnvelope.Data.Boards[0].Items[0].SeriesID != "7100000000000811" ||
		hotEnvelope.ProfileJSON != suggestionEnvelope.ProfileJSON {
		t.Fatalf("mobile hot-search = %#v", hotEnvelope)
	}
}

func TestMobileClassicRankFacadeReturnsJSONAndProfile(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/register":
			_, _ = writer.Write([]byte(`{"device_id_str":"7100000000000101","install_id_str":"7200000000000102"}`))
		case "/activate":
			writer.WriteHeader(http.StatusNoContent)
		case "/reading/bookapi/bookmall/tab/v1/":
			if request.URL.Query().Get("tab_type") != "11" || request.Header.Get("X-Test-Signature") == "" {
				t.Errorf("unexpected mobile rank-groups request: %s headers=%v", request.URL, request.Header)
			}
			_, _ = writer.Write([]byte(`{
				"code":0,
				"data":{"tab_item":[{"tab_type":11,"cell_data":[{
					"rank_with_category_data":{"rank_algo_list":[
						{"rank_algo":"weekly","rank_name":"周榜"},
						{"rank_algo":"score","rank_name":"高分榜"}
					]}
				}]}]}
			}`))
		case "/reading/bookapi/bookmall/cell/change/v1/":
			if request.Header.Get("X-Test-Signature") == "" {
				t.Errorf("mobile rank-rows request is not signed")
			}
			if request.URL.Query().Get("offset") != "0" || request.URL.Query().Get("change_type") != "1" {
				t.Errorf("unexpected mobile rank-rows query: %s", request.URL.RawQuery)
			}
			_, _ = writer.Write([]byte(`{
				"code":0,
				"data":{"has_more":false,"cell_view":{"book_data":[{
					"book_id":"7100000000000103","book_name":"Mobile Rank Book",
					"author":"Mobile Author","rank_score":99.5,"recommend_info":"{\"rank\":1}"
				}]}}
			}`))
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	store := &memoryProfileStore{}
	client := newTestMobileClient(t, server, store)
	defer client.Close()

	groupsJSON, err := client.CatalogRankGroups()
	if err != nil {
		t.Fatal(err)
	}
	var groups struct {
		Data        []core.CatalogRankGroup `json:"data"`
		ProfileJSON string                  `json:"profile_json"`
	}
	if err := json.Unmarshal([]byte(groupsJSON), &groups); err != nil {
		t.Fatal(err)
	}
	if len(groups.Data) != 2 || groups.Data[0].ID != "weekly" || groups.Data[1].Name != "高分榜" || groups.ProfileJSON == "" {
		t.Fatalf("mobile rank groups = %#v", groups)
	}

	rowsJSON, err := client.CatalogRankRows("", 0)
	if err != nil {
		t.Fatal(err)
	}
	var rows struct {
		Data        core.CatalogRankPage `json:"data"`
		ProfileJSON string               `json:"profile_json"`
	}
	if err := json.Unmarshal([]byte(rowsJSON), &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows.Data.Items) != 1 || rows.Data.Items[0].ID != "7100000000000103" ||
		rows.Data.Items[0].Rank != 1 || rows.Data.Items[0].RankScore != "99.5" ||
		rows.Data.HasMore || rows.ProfileJSON != groups.ProfileJSON {
		t.Fatalf("mobile classic rank rows = %#v", rows)
	}
	if client.ProfileJSON() != groups.ProfileJSON {
		t.Fatal("classic ranking facade should preserve the active anonymous profile")
	}
}

func TestMobileDiscoverCatalogReturnsPagesAndUpdatedProfile(t *testing.T) {
	var offsets []string
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/register":
			_, _ = writer.Write([]byte(`{"device_id_str":"7100000000000011","install_id_str":"7200000000000022"}`))
		case "/activate":
			writer.WriteHeader(http.StatusNoContent)
		case "/reading/bookapi/bookmall/tab/v1/":
			if request.URL.Query().Get("tab_type") != "-1" || request.Header.Get("X-Test-Signature") == "" {
				t.Errorf("unexpected mobile discover tab request: %s headers=%v", request.URL, request.Header)
			}
			_, _ = writer.Write([]byte(`{
				"code":0,
				"data":{"tab_item":[{
					"tab_type":16,"session_id":"mobile-session-001","client_template":2,
					"cell_data":[{
						"cell_id_str":"7100000000000201","show_type":169,
						"cell_data":[{"video_data":[{
							"series_id":"7100000000000202",
							"video_detail":{"series_title":"Mobile Lantern"}
						}]}]
					}]
				}]}
			}`))
		case "/reading/bookapi/bookmall/cell/change/v1/":
			if request.Header.Get("X-Test-Signature") == "" {
				t.Errorf("mobile cell-change request is not signed")
			}
			offset := request.URL.Query().Get("offset")
			offsets = append(offsets, offset)
			switch offset {
			case "0":
				_, _ = writer.Write([]byte(`{
					"code":"0","data":{"has_more":true,"next_offset":20,"session_id":"mobile-session-002",
					"cell_view":{"cell_data":[{"video_data":[{
						"series_id":"7100000000000203",
						"video_detail":{"series_title":"Mobile River"}
					}]}]}}
				}`))
			case "20":
				_, _ = writer.Write([]byte(`{
					"code":0,"data":{"has_more":false,"next_offset":0,"session_id":"mobile-session-002",
					"cell_view":{"cell_data":[{"book_data":[{
						"book_id":"7100000000000204","book_name":"Mobile Book","serial_count":18
					}]}]}}
				}`))
			default:
				t.Errorf("unexpected mobile discover offset %q", offset)
				http.Error(writer, "bad offset", http.StatusBadRequest)
			}
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	store := &memoryProfileStore{}
	client := newTestMobileClient(t, server, store)
	defer client.Close()

	firstJSON, err := client.DiscoverCatalog("", "")
	if err != nil {
		t.Fatal(err)
	}
	var first struct {
		Data        core.CatalogPage `json:"data"`
		ProfileJSON string           `json:"profile_json"`
	}
	if err := json.Unmarshal([]byte(firstJSON), &first); err != nil {
		t.Fatal(err)
	}
	if len(first.Data.Items) != 2 || first.Data.Items[0].ID != "7100000000000202" ||
		first.Data.Items[1].ID != "7100000000000203" || !first.Data.HasMore || first.Data.Cursor == "" {
		t.Fatalf("first mobile discover response = %#v", first.Data)
	}
	if first.ProfileJSON == "" || strings.Contains(first.Data.Cursor, "mobile-session-002") {
		t.Fatal("discover envelope must persist profile while keeping its cursor opaque")
	}

	secondJSON, err := client.DiscoverCatalog("", first.Data.Cursor)
	if err != nil {
		t.Fatal(err)
	}
	var second struct {
		Data        core.CatalogPage `json:"data"`
		ProfileJSON string           `json:"profile_json"`
	}
	if err := json.Unmarshal([]byte(secondJSON), &second); err != nil {
		t.Fatal(err)
	}
	if len(second.Data.Items) != 1 || second.Data.Items[0].ID != "7100000000000204" ||
		second.Data.HasMore || second.Data.Cursor != "" {
		t.Fatalf("second mobile discover response = %#v", second.Data)
	}
	if second.ProfileJSON != first.ProfileJSON || client.ProfileJSON() != first.ProfileJSON {
		t.Fatal("discover operations should preserve one anonymous profile")
	}
	if strings.Join(offsets, ",") != "0,20" {
		t.Fatalf("mobile discover offsets = %v", offsets)
	}
}

func TestSearchCatalogReturnsResultAndUpdatedProfileJSON(t *testing.T) {
	var mu sync.Mutex
	var calls []string
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		mu.Lock()
		calls = append(calls, request.Method+" "+request.URL.Path)
		mu.Unlock()
		switch request.URL.Path {
		case "/register":
			writer.WriteHeader(http.StatusOK)
		case "/activate":
			writer.WriteHeader(http.StatusNoContent)
		case "/search":
			writer.Header().Set("Content-Type", "application/json")
			_, _ = writer.Write([]byte(`{"items":[{"id":"series-123","title":"Fixture series"}],"has_more":false}`))
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	store := &memoryProfileStore{}
	client := newTestMobileClient(t, server, store)
	defer client.Close()
	encoded, err := client.SearchCatalog("fixture query", "", 20)
	if err != nil {
		t.Fatal(err)
	}
	var envelope struct {
		Data struct {
			Items   []core.CatalogItem `json:"items"`
			HasMore bool               `json:"has_more"`
		} `json:"data"`
		ProfileJSON string `json:"profile_json"`
	}
	if err := json.Unmarshal([]byte(encoded), &envelope); err != nil {
		t.Fatal(err)
	}
	if len(envelope.Data.Items) != 1 || envelope.Data.Items[0].ID != "series-123" || envelope.Data.HasMore {
		t.Fatalf("catalog response = %+v", envelope.Data)
	}
	var profile core.DeviceProfile
	if err := json.Unmarshal([]byte(envelope.ProfileJSON), &profile); err != nil {
		t.Fatal(err)
	}
	if profile.DeviceID != "7100000000000011" || profile.InstallID != "7200000000000022" {
		t.Fatalf("persisted profile IDs = %q/%q", profile.DeviceID, profile.InstallID)
	}
	if got := client.ProfileJSON(); got != envelope.ProfileJSON {
		t.Fatal("ProfileJSON() does not match the operation envelope")
	}
	mu.Lock()
	defer mu.Unlock()
	want := []string{"POST /register", "GET /activate", "GET /search"}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("request sequence = %#v, want %#v", calls, want)
	}
}

func TestResetProfileCancelsActiveOperationAndCreatesNewAnonymousIdentity(t *testing.T) {
	entered := make(chan struct{})
	var once sync.Once
	var mu sync.Mutex
	searches := 0
	registrations := 0
	activations := 0
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		mu.Lock()
		switch request.URL.Path {
		case "/register":
			registrations++
			writer.WriteHeader(http.StatusOK)
		case "/activate":
			activations++
			writer.WriteHeader(http.StatusNoContent)
		case "/search":
			searches++
			if searches == 1 {
				once.Do(func() { close(entered) })
				mu.Unlock()
				<-request.Context().Done()
				return
			}
			writer.Header().Set("Content-Type", "application/json")
			_, _ = writer.Write([]byte(`{"items":[],"has_more":false}`))
		default:
			http.NotFound(writer, request)
		}
		mu.Unlock()
	}))
	defer server.Close()

	client := newTestMobileClient(t, server, &memoryProfileStore{})
	defer client.Close()
	operationResult := make(chan error, 1)
	go func() {
		_, err := client.SearchCatalog("blocked", "", 20)
		operationResult <- err
	}()
	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		t.Fatal("first search did not reach the test server")
	}

	var before core.DeviceProfile
	if err := json.Unmarshal([]byte(client.ProfileJSON()), &before); err != nil {
		t.Fatalf("profile before reset is not available: %v", err)
	}
	resetResult := make(chan struct {
		value string
		err   error
	}, 1)
	go func() {
		value, err := client.ResetProfile()
		resetResult <- struct {
			value string
			err   error
		}{value: value, err: err}
	}()

	select {
	case err := <-operationResult:
		if err == nil || err.Error() != string(core.CodeCanceled) {
			t.Fatalf("in-flight search after reset = %v, want canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("ResetProfile did not cancel the in-flight search")
	}
	select {
	case result := <-resetResult:
		if result.err != nil {
			t.Fatalf("ResetProfile failed: %v", result.err)
		}
		if result.value != `{"reset":true}` {
			t.Fatalf("ResetProfile result = %q", result.value)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("ResetProfile did not finish after active operation cancellation")
	}
	if got := client.ProfileJSON(); got != "" {
		t.Fatalf("profile after reset = %q, want empty", got)
	}

	if _, err := client.SearchCatalog("after reset", "", 20); err != nil {
		t.Fatalf("search after reset failed: %v", err)
	}
	var after core.DeviceProfile
	if err := json.Unmarshal([]byte(client.ProfileJSON()), &after); err != nil {
		t.Fatal(err)
	}
	if before.CDID == after.CDID || before.OpenUDID == after.OpenUDID ||
		before.ClientUDID == after.ClientUDID || before.RequestID == after.RequestID {
		t.Fatal("anonymous identity was not regenerated after ResetProfile")
	}
	mu.Lock()
	defer mu.Unlock()
	if registrations != 2 || activations != 2 || searches != 2 {
		t.Fatalf("after reset request counts: register=%d activate=%d search=%d", registrations, activations, searches)
	}
}

func TestOperationTimeoutStopsAnInFlightMobileOperation(t *testing.T) {
	entered := make(chan struct{})
	var once sync.Once
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/register":
			writer.WriteHeader(http.StatusOK)
		case "/activate":
			writer.WriteHeader(http.StatusNoContent)
		case "/search":
			once.Do(func() { close(entered) })
			<-request.Context().Done()
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	client := newTestMobileClient(t, server, &memoryProfileStore{})
	defer client.Close()
	if err := client.SetOperationTimeoutMillis(minOperationTimeoutMillis); err != nil {
		t.Fatalf("set operation timeout: %v", err)
	}
	result := make(chan error, 1)
	go func() {
		_, err := client.SearchCatalog("timeout me", "", 20)
		result <- err
	}()
	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		t.Fatal("search did not reach the test server")
	}
	select {
	case err := <-result:
		if err == nil || err.Error() != string(core.CodeTimeout) {
			t.Fatalf("timed-out search error = %v, want %q", err, core.CodeTimeout)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("mobile operation did not stop after its configured deadline")
	}
}

func TestCancelStopsAnInFlightMobileOperation(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/register":
			writer.WriteHeader(http.StatusOK)
		case "/activate":
			writer.WriteHeader(http.StatusNoContent)
		case "/search":
			once.Do(func() { close(entered) })
			select {
			case <-request.Context().Done():
			case <-release:
			}
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	client := newTestMobileClient(t, server, &memoryProfileStore{})
	defer client.Close()
	result := make(chan error, 1)
	go func() {
		_, err := client.SearchCatalog("cancel me", "", 20)
		result <- err
	}()
	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		close(release)
		t.Fatal("search request did not reach the test server")
	}
	client.Cancel()
	select {
	case err := <-result:
		if err == nil || err.Error() != string(core.CodeCanceled) {
			t.Fatalf("cancelled search error = %v, want %q", err, core.CodeCanceled)
		}
	case <-time.After(2 * time.Second):
		close(release)
		t.Fatal("mobile operation did not stop after Cancel")
	}
	close(release)
}

func TestMobileNovelCategoryFacadeReturnsPagesAndUpdatedProfile(t *testing.T) {
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requests = append(requests, request.Method+" "+request.URL.Path)
		switch request.URL.Path {
		case "/register":
			_, _ = writer.Write([]byte("{}"))
		case "/activate":
			writer.WriteHeader(http.StatusNoContent)
		case "/reading/bookapi/new_category/front/v1/":
			if request.Header.Get("X-Test-Signature") == "" || request.URL.Query().Get("category_id") != "68" {
				t.Errorf("unexpected category-front request: %s headers=%v", request.URL, request.Header)
			}
			_, _ = writer.Write([]byte(`{
				"code":0,
				"data":{"category_tab_config":{
					"default_tab":8,
					"tab_name_list":["全部","男生","女生"],
					"tab_type_list":[8,1,0]
				}}
			}`))
		case "/reading/bookapi/new_category/landing/v1/":
			if request.Header.Get("X-Test-Signature") == "" {
				t.Error("category landing request is not signed")
			}
			query := request.URL.Query()
			for key, want := range map[string]string{
				"category_id": "68", "query_gender": "1",
				"book_status": "0", "sort_by": "76",
			} {
				if query.Get(key) != want {
					t.Errorf("category landing %s = %q, want %q", key, query.Get(key), want)
				}
			}
			switch query.Get("offset") {
			case "0":
				_, _ = writer.Write([]byte(`{
					"code":0,"data":{
						"offset":20,"has_more":true,
						"book_info":[{"book_id":"7100000000000101","book_name":"First Novel"}],
						"category":{"id":68,"name":"东方玄幻"}
					}
				}`))
			case "20":
				_, _ = writer.Write([]byte(`{
					"code":0,"data":{
						"offset":40,"has_more":false,
						"book_info":[{"book_id":"7100000000000102","book_name":"Second Novel"}],
						"category":{"id":68,"name":"东方玄幻"}
					}
				}`))
			default:
				t.Errorf("unexpected category landing offset %q", query.Get("offset"))
				http.Error(writer, "unexpected offset", http.StatusBadRequest)
			}
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	store := &memoryProfileStore{}
	inner, err := core.NewClient(core.Options{
		RoundTripper: roundTripperFunc(func(request *http.Request) (*http.Response, error) {
			return server.Client().Transport.RoundTrip(request)
		}),
		ProfileStore:          store,
		Device:                testDevice(),
		DeviceProtocol:        fakeDeviceProtocol{origin: server.URL},
		CatalogExtrasProtocol: core.V103CatalogProtocol{APIOrigin: server.URL},
		Signer:                fakeSigner{},
		RequestTimeout:        2 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	client := newClient(inner, store)
	defer client.Close()

	categoriesJSON, err := client.CatalogCategories("68")
	if err != nil {
		t.Fatal(err)
	}
	var categories struct {
		Data        core.CatalogCategories `json:"data"`
		ProfileJSON string                 `json:"profile_json"`
	}
	if err := json.Unmarshal([]byte(categoriesJSON), &categories); err != nil {
		t.Fatal(err)
	}
	if categories.Data.CategoryID != "68" || categories.Data.DefaultTab != 8 ||
		len(categories.Data.Tabs) != 3 || categories.ProfileJSON == "" {
		t.Fatalf("mobile category tabs = %#v", categories)
	}

	firstJSON, err := client.CatalogCategoryLanding("68", "1", `{"book_status":"0","sort_by":"76"}`, "")
	if err != nil {
		t.Fatal(err)
	}
	var first struct {
		Data        core.CatalogCategoryLandingPage `json:"data"`
		ProfileJSON string                          `json:"profile_json"`
	}
	if err := json.Unmarshal([]byte(firstJSON), &first); err != nil {
		t.Fatal(err)
	}
	if len(first.Data.Items) != 1 || first.Data.Items[0].ID != "7100000000000101" ||
		first.Data.Cursor == "" || !first.Data.HasMore ||
		first.ProfileJSON != categories.ProfileJSON {
		t.Fatalf("first mobile category page = %#v", first)
	}

	secondJSON, err := client.CatalogCategoryLanding("68", "", "", first.Data.Cursor)
	if err != nil {
		t.Fatal(err)
	}
	var second struct {
		Data        core.CatalogCategoryLandingPage `json:"data"`
		ProfileJSON string                          `json:"profile_json"`
	}
	if err := json.Unmarshal([]byte(secondJSON), &second); err != nil {
		t.Fatal(err)
	}
	if len(second.Data.Items) != 1 || second.Data.Items[0].ID != "7100000000000102" ||
		second.Data.HasMore || second.Data.Cursor != "" ||
		second.ProfileJSON != categories.ProfileJSON || client.ProfileJSON() != categories.ProfileJSON {
		t.Fatalf("second mobile category page = %#v", second)
	}

	wantRequests := []string{
		"POST /register",
		"GET /activate",
		"GET /reading/bookapi/new_category/front/v1/",
		"GET /reading/bookapi/new_category/landing/v1/",
		"GET /reading/bookapi/new_category/landing/v1/",
	}
	if !reflect.DeepEqual(requests, wantRequests) {
		t.Fatalf("mobile category request sequence = %#v, want %#v", requests, wantRequests)
	}
}

func TestMobilePersonFacadeRoundTripsProfileAndWorks(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/register":
			_, _ = w.Write([]byte("{}"))
		case "/activate":
			w.WriteHeader(http.StatusNoContent)
		case "/reading/user/profile/get/v1/":
			_, _ = w.Write([]byte(`{"code":0,"data":{"ugc_user":{"user_id":"7100000000000301","base_info":{"user_name":"Mobile Actor"}}}}`))
		case "/novel/commentapi/user/profile/7100000000000301/v1":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["aid"] == float64(8662) {
				_, _ = w.Write([]byte(`{"code":0,"data":{"tabs":[{"name":"剧作","tab_type":8,"sub_tabs":[{"name":"全部","tab_type":100}]}]}}`))
			} else {
				_, _ = w.Write([]byte(`{"code":0,"data":{"data_list":[{"video":{"video_id":"7100000000000401","common":{"title":"Mobile Work"}}}],"common_list_info":{"cursor":"","has_more":false}}}`))
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	c := newTestMobileClient(t, server, &memoryProfileStore{})
	defer c.Close()
	personJSON, err := c.Person("7100000000000301")
	if err != nil {
		t.Fatal(err)
	}
	var person struct {
		Data    core.CatalogPerson `json:"data"`
		Profile string             `json:"profile_json"`
	}
	if err := json.Unmarshal([]byte(personJSON), &person); err != nil {
		t.Fatal(err)
	}
	if person.Data.Name != "Mobile Actor" || person.Profile == "" {
		t.Fatalf("person=%+v", person)
	}
	worksJSON, err := c.PersonWorks("7100000000000301", "")
	if err != nil {
		t.Fatal(err)
	}
	var page struct {
		Data    core.CatalogPersonWorksPage `json:"data"`
		Profile string                      `json:"profile_json"`
	}
	if err := json.Unmarshal([]byte(worksJSON), &page); err != nil {
		t.Fatal(err)
	}
	if len(page.Data.Items) != 1 || page.Data.Items[0].SeriesID != "7100000000000401" || page.Profile != person.Profile {
		t.Fatalf("page=%+v", page)
	}
}

func TestMobileShortFilterFacadeReturnsPanelPagesAndProfile(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/register":
			_, _ = writer.Write([]byte(`{"device_id_str":"7100000000000011","install_id_str":"7200000000000022"}`))
		case "/activate":
			writer.WriteHeader(http.StatusNoContent)
		case "/reading/distribution/category/landpage/v1/":
			var input map[string]any
			if err := json.NewDecoder(request.Body).Decode(&input); err != nil {
				t.Errorf("decode short-filter request: %v", err)
			}
			if input["req_type"] == "only_panel" {
				_, _ = writer.Write([]byte(`{"code":0,"data":{"selector_rows":[
					{"type":"genre","row_name":"类型","items":[{"show_name":"漫剧","selector_item_id":"comic_series"}]}
				]}}`))
				return
			}
			if input["req_scene"] != "comic_series" || input["req_type"] != "only_content" {
				t.Errorf("short-filter content request = %#v", input)
			}
			switch input["offset"] {
			case float64(0):
				if input["filter_ids"] != "" || input["session_id"] != "" {
					t.Errorf("first short-filter page state = %#v", input)
				}
				_, _ = writer.Write([]byte(`{"code":0,"data":{"video_data":[
					{"series_id_str":"7100000000000101","series_title":"Mobile Filter Work One"}
				],"next_offset":18,"has_more":true,"session_id":"mobile-session"}}`))
			case float64(18):
				if input["filter_ids"] != "7100000000000101" || input["session_id"] != "mobile-session" {
					t.Errorf("continued short-filter page state = %#v", input)
				}
				_, _ = writer.Write([]byte(`{"code":0,"data":{"video_data":[
					{"series_id_str":"7100000000000102","series_title":"Mobile Filter Work Two"}
				],"next_offset":36,"has_more":false,"session_id":"mobile-session"}}`))
			default:
				t.Errorf("unexpected short-filter page offset %#v", input["offset"])
				http.Error(writer, "unexpected short-filter offset", http.StatusBadRequest)
			}
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	client := newTestMobileClient(t, server, &memoryProfileStore{})
	defer client.Close()
	for _, invalid := range []string{`null`, `{"genre":["comic_series"]}{"genre":["comic_series"]}`} {
		if _, err := client.ShortFilter(invalid, ""); err == nil {
			t.Errorf("accepted invalid selection JSON %q", invalid)
		}
	}
	panelJSON, err := client.ShortFilterPanel("comic_series")
	if err != nil {
		t.Fatal(err)
	}
	var panelEnvelope struct {
		Data    []core.CatalogShortFilterRow `json:"data"`
		Profile string                       `json:"profile_json"`
	}
	if err := json.Unmarshal([]byte(panelJSON), &panelEnvelope); err != nil {
		t.Fatal(err)
	}
	if len(panelEnvelope.Data) != 1 || panelEnvelope.Data[0].Key != "genre" || panelEnvelope.Profile == "" {
		t.Fatalf("panel envelope = %#v", panelEnvelope)
	}
	pageJSON, err := client.ShortFilter(`{"genre":["comic_series"]}`, "")
	if err != nil {
		t.Fatal(err)
	}
	var pageEnvelope struct {
		Data    core.CatalogShortFilterPage `json:"data"`
		Profile string                      `json:"profile_json"`
	}
	if err := json.Unmarshal([]byte(pageJSON), &pageEnvelope); err != nil {
		t.Fatal(err)
	}
	if len(pageEnvelope.Data.Items) != 1 || pageEnvelope.Data.Items[0].Title != "Mobile Filter Work One" ||
		!pageEnvelope.Data.HasMore || pageEnvelope.Data.Cursor == "" || pageEnvelope.Profile != panelEnvelope.Profile {
		t.Fatalf("first page envelope = %#v", pageEnvelope)
	}
	nextJSON, err := client.ShortFilter("", pageEnvelope.Data.Cursor)
	if err != nil {
		t.Fatal(err)
	}
	var nextEnvelope struct {
		Data    core.CatalogShortFilterPage `json:"data"`
		Profile string                      `json:"profile_json"`
	}
	if err := json.Unmarshal([]byte(nextJSON), &nextEnvelope); err != nil {
		t.Fatal(err)
	}
	if len(nextEnvelope.Data.Items) != 1 || nextEnvelope.Data.Items[0].ID != "7100000000000102" ||
		nextEnvelope.Data.Items[0].Title != "Mobile Filter Work Two" || nextEnvelope.Data.HasMore ||
		nextEnvelope.Data.Cursor != "" || nextEnvelope.Profile != panelEnvelope.Profile {
		t.Fatalf("continued page envelope = %#v", nextEnvelope)
	}
}

func TestCancelAndCloseStopReplaceDeviceProfile(t *testing.T) {
	for _, action := range []string{"cancel", "close"} {
		t.Run(action, func(t *testing.T) {
			entered := make(chan struct{})
			release := make(chan struct{})
			var releaseOnce sync.Once
			releaseRequest := func() { releaseOnce.Do(func() { close(release) }) }

			registrations := 0
			var enteredOnce sync.Once
			server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				switch request.URL.Path {
				case "/register":
					registrations++
					if registrations == 1 {
						_, _ = writer.Write([]byte(`{"device_id_str":"7100000000000011","install_id_str":"7200000000000022","klink_egdi":"fixture-egdi"}`))
						return
					}
					enteredOnce.Do(func() { close(entered) })
					select {
					case <-request.Context().Done():
					case <-release:
					}
				case "/activate":
					writer.WriteHeader(http.StatusNoContent)
				default:
					http.NotFound(writer, request)
				}
			}))
			defer server.Close()

			store := &memoryProfileStore{}
			client := newTestMobileClientWithDeviceProtocol(t, server, store, replacementTestDeviceProtocol{origin: server.URL})
			defer client.Close()
			// Release the test server handler before Close drains operations on any
			// failure path, so a broken cancellation assertion cannot hang cleanup.
			defer releaseRequest()
			if _, err := client.EnsureActiveDevice(); err != nil {
				t.Fatalf("EnsureActiveDevice: %v", err)
			}
			before := client.ProfileJSON()

			result := make(chan error, 1)
			go func() {
				_, err := client.ReplaceDeviceProfile()
				result <- err
			}()
			select {
			case <-entered:
			case <-time.After(2 * time.Second):
				t.Fatal("replacement registration did not reach the blocking request")
			}

			if action == "close" {
				closed := make(chan struct{})
				go func() {
					client.Close()
					close(closed)
				}()
				select {
				case <-closed:
				case <-time.After(2 * time.Second):
					releaseRequest()
					t.Fatal("Close did not cancel and drain profile replacement")
				}
			} else {
				client.Cancel()
			}

			select {
			case err := <-result:
				if err == nil || err.Error() != string(core.CodeCanceled) {
					t.Fatalf("profile replacement error = %v, want %q", err, core.CodeCanceled)
				}
			case <-time.After(2 * time.Second):
				releaseRequest()
				t.Fatal("profile replacement did not stop after cancellation")
			}
			if action == "cancel" && client.ProfileJSON() != before {
				t.Fatal("canceled profile replacement changed the committed profile")
			}
		})
	}
}

func TestCancelAndCloseStopResetProfile(t *testing.T) {
	for _, action := range []string{"cancel", "close"} {
		t.Run(action, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				switch request.URL.Path {
				case "/register":
					_, _ = writer.Write([]byte("{\"device_id_str\":\"7100000000000011\",\"install_id_str\":\"7200000000000022\",\"klink_egdi\":\"fixture-egdi\"}"))
				case "/activate":
					writer.WriteHeader(http.StatusNoContent)
				default:
					http.NotFound(writer, request)
				}
			}))
			defer server.Close()

			store := &memoryProfileStore{}
			blockingStore := &blockingDeleteProfileStore{
				ProfileStore: store,
				entered:      make(chan struct{}),
				release:      make(chan struct{}),
			}
			client := newTestMobileClientWithProfileStore(t, server, blockingStore, store, replacementTestDeviceProtocol{origin: server.URL})
			defer client.Close()
			// Unblock the store before Close drains operations on any failure path.
			defer close(blockingStore.release)
			if _, err := client.EnsureActiveDevice(); err != nil {
				t.Fatalf("EnsureActiveDevice: %v", err)
			}
			before := client.ProfileJSON()

			result := make(chan error, 1)
			go func() {
				_, err := client.ResetProfile()
				result <- err
			}()
			select {
			case <-blockingStore.entered:
			case <-time.After(2 * time.Second):
				t.Fatal("profile deletion did not reach the blocking store")
			}

			if action == "close" {
				closed := make(chan struct{})
				go func() {
					client.Close()
					close(closed)
				}()
				select {
				case <-closed:
				case <-time.After(2 * time.Second):
					t.Fatal("Close did not cancel and drain profile reset")
				}
			} else {
				client.Cancel()
			}

			select {
			case err := <-result:
				if err == nil || err.Error() != string(core.CodeCanceled) {
					t.Fatalf("profile reset error = %v, want %q", err, core.CodeCanceled)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("profile reset did not stop after cancellation")
			}
			if action == "cancel" && client.ProfileJSON() != before {
				t.Fatal("canceled profile reset changed the committed profile")
			}
		})
	}
}

func TestOperationTimeoutStopsExclusiveProfileOperations(t *testing.T) {
	t.Run("replace device profile", func(t *testing.T) {
		entered := make(chan struct{})
		release := make(chan struct{})
		var releaseOnce sync.Once
		releaseRequest := func() { releaseOnce.Do(func() { close(release) }) }

		var mu sync.Mutex
		registrations := 0
		var enteredOnce sync.Once
		server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			switch request.URL.Path {
			case "/register":
				mu.Lock()
				registrations++
				call := registrations
				mu.Unlock()
				if call == 1 {
					_, _ = writer.Write([]byte("{\"device_id_str\":\"7100000000000011\",\"install_id_str\":\"7200000000000022\",\"klink_egdi\":\"fixture-egdi\"}"))
					return
				}
				enteredOnce.Do(func() { close(entered) })
				select {
				case <-request.Context().Done():
				case <-release:
				}
			case "/activate":
				writer.WriteHeader(http.StatusNoContent)
			default:
				http.NotFound(writer, request)
			}
		}))
		defer server.Close()

		store := &memoryProfileStore{}
		inner, err := core.NewClient(core.Options{
			RoundTripper: roundTripperFunc(func(request *http.Request) (*http.Response, error) {
				return server.Client().Transport.RoundTrip(request)
			}),
			ProfileStore:   store,
			Device:         testDevice(),
			DeviceProtocol: replacementTestDeviceProtocol{origin: server.URL},
			RequestTimeout: 10 * time.Second,
		})
		if err != nil {
			t.Fatal(err)
		}
		client := newClient(inner, store)
		defer client.Close()
		// Release the test server before Close on any failure path.
		defer releaseRequest()

		if _, err := client.EnsureActiveDevice(); err != nil {
			t.Fatalf("EnsureActiveDevice: %v", err)
		}
		before := client.ProfileJSON()
		if err := client.SetOperationTimeoutMillis(minOperationTimeoutMillis); err != nil {
			t.Fatalf("set operation timeout: %v", err)
		}

		result := make(chan error, 1)
		started := time.Now()
		go func() {
			_, err := client.ReplaceDeviceProfile()
			result <- err
		}()
		select {
		case <-entered:
		case <-time.After(2 * time.Second):
			t.Fatal("replacement registration did not reach the blocking request")
		}
		select {
		case err := <-result:
			if err == nil || err.Error() != string(core.CodeTimeout) {
				t.Fatalf("profile replacement error = %v, want %q", err, core.CodeTimeout)
			}
			if elapsed := time.Since(started); elapsed > 2500*time.Millisecond {
				t.Fatalf("replacement ignored the 1-second mobile operation timeout: elapsed=%s", elapsed)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("profile replacement did not stop after its configured mobile timeout")
		}
		if client.ProfileJSON() != before {
			t.Fatal("timed-out profile replacement changed the committed profile")
		}
	})

	t.Run("reset profile", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			switch request.URL.Path {
			case "/register":
				_, _ = writer.Write([]byte("{\"device_id_str\":\"7100000000000011\",\"install_id_str\":\"7200000000000022\",\"klink_egdi\":\"fixture-egdi\"}"))
			case "/activate":
				writer.WriteHeader(http.StatusNoContent)
			default:
				http.NotFound(writer, request)
			}
		}))
		defer server.Close()

		store := &memoryProfileStore{}
		blockingStore := &blockingDeleteProfileStore{
			ProfileStore: store,
			entered:      make(chan struct{}),
			release:      make(chan struct{}),
		}
		client := newTestMobileClientWithProfileStore(t, server, blockingStore, store, replacementTestDeviceProtocol{origin: server.URL})
		defer client.Close()
		// Unblock the store before Close drains operations on any failure path.
		defer close(blockingStore.release)

		if _, err := client.EnsureActiveDevice(); err != nil {
			t.Fatalf("EnsureActiveDevice: %v", err)
		}
		before := client.ProfileJSON()
		if err := client.SetOperationTimeoutMillis(minOperationTimeoutMillis); err != nil {
			t.Fatalf("set operation timeout: %v", err)
		}

		result := make(chan error, 1)
		go func() {
			_, err := client.ResetProfile()
			result <- err
		}()
		select {
		case <-blockingStore.entered:
		case <-time.After(2 * time.Second):
			t.Fatal("profile deletion did not reach the blocking store")
		}
		select {
		case err := <-result:
			if err == nil || err.Error() != string(core.CodeTimeout) {
				t.Fatalf("profile reset error = %v, want %q", err, core.CodeTimeout)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("profile reset did not stop after its configured mobile timeout")
		}
		if client.ProfileJSON() != before {
			t.Fatal("timed-out profile reset changed the committed profile")
		}
	})
}
