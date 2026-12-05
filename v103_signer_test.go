package core

import (
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestV103SignerPreservesOriginAndPathAndAddsLegacySignature(t *testing.T) {
	profile := v103TestProfile(t)
	protocol := v103Protocol()
	request, err := protocol.BuildSearchRequest(profile, CatalogSearchOptions{
		Query: "lantern court", PageSize: 20,
	}, time.Date(2026, 12, 3, 10, 11, 12, 345000000, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	signed, err := (NewV103Signer()).Sign(context.Background(), SigningInput{
		Method: request.Method, URL: request.URL.String(), Profile: profile,
	})
	if err != nil {
		t.Fatal(err)
	}
	original := request.URL
	final, err := url.Parse(signed.URL)
	if err != nil {
		t.Fatal(err)
	}
	if final.Scheme != original.Scheme || final.Host != original.Host ||
		final.EscapedPath() != original.EscapedPath() {
		t.Fatalf("signer changed authority/path: before=%s after=%s", original, final)
	}
	query, err := url.ParseQuery(final.RawQuery)
	if err != nil {
		t.Fatal(err)
	}
	if query.Get("query") != "lantern court" || query.Get("device_id") != profile.DeviceID ||
		query.Get("ts") == "" || query.Get("_rticket") == "" {
		t.Fatalf("signed query lost request fields: %s", final.RawQuery)
	}
	for _, header := range []string{"x-gorgon", "x-helios", "x-medusa", "x-khronos", "x-ladon", "x-argus"} {
		if strings.TrimSpace(signed.Headers.Get(header)) == "" {
			t.Errorf("missing %s signature header", header)
		}
	}
	assertLegacyV103ArgusLadon(t, signed.Headers)
	if signed.Headers.Get("x-tt-dt") != "" {
		t.Fatal("empty optional x-tt-dt header must be omitted")
	}
}

func TestV103SignerSignsExactPostBodyAndRejectsWrongRoutes(t *testing.T) {
	profile := v103TestProfile(t)
	request, err := v103Protocol().BuildSeriesDetailRequest(profile, "7100000000000101", time.Date(2026, 12, 3, 10, 11, 12, 345000000, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	body, err := readRequestBodyForV103Test(request)
	if err != nil {
		t.Fatal(err)
	}
	signed, err := (NewV103Signer()).Sign(context.Background(), SigningInput{
		Method: http.MethodPost, URL: request.URL.String(), Body: body, Profile: profile,
	})
	if err != nil {
		t.Fatal(err)
	}
	final, _ := url.Parse(signed.URL)
	if final.Host != request.URL.Host || final.Path != v103SeriesPath {
		t.Fatalf("signed detail target changed: %s", signed.URL)
	}
	for _, header := range []string{"x-gorgon", "x-helios", "x-medusa"} {
		if signed.Headers.Get(header) == "" {
			t.Errorf("missing signed POST header %s", header)
		}
	}
	if request.Header.Get("x-ss-req-ticket") == "" {
		t.Error("V5 adapter request is missing x-ss-req-ticket")
	}
	assertCompleteV103ArgusLadon(t, signed.Headers)

	badURL := *request.URL
	badURL.Path = "/novel/player/video_model/v2/"
	if _, err := (NewV103Signer()).Sign(context.Background(), SigningInput{
		Method: http.MethodPost, URL: badURL.String(), Body: body, Profile: profile,
	}); err == nil {
		t.Fatal("unimplemented path accepted by v1.0.3 catalog signer")
	}
	if _, err := (NewV103Signer()).Sign(context.Background(), SigningInput{
		Method: http.MethodGet, URL: request.URL.String(), Body: body, Profile: profile,
	}); err == nil {
		t.Fatal("wrong method accepted for detail path")
	}
}


func TestV103SignerSelectsLegacyFamilyForSeriesFallbackPOST(t *testing.T) {
	profile := v103TestProfile(t)
	protocol := v103Protocol()
	now := time.Date(2026, 12, 5, 10, 11, 12, 345000000, time.UTC)
	v5Request, err := protocol.BuildSeriesDetailRequest(profile, "7100000000000101", now)
	if err != nil {
		t.Fatal(err)
	}
	body, err := readRequestBodyForV103Test(v5Request)
	if err != nil {
		t.Fatal(err)
	}
	legacyRequest, err := buildV103LegacyCatalogRequest(protocol, profile, v103SeriesPath, body, now.Add(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	signed, err := NewV103Signer().Sign(context.Background(), SigningInput{
		Method: legacyRequest.Method, URL: legacyRequest.URL.String(), Body: body, Profile: profile,
	})
	if err != nil {
		t.Fatal(err)
	}
	final, err := url.Parse(signed.URL)
	if err != nil {
		t.Fatal(err)
	}
	if final.Query().Get("ts") == "" || final.Query().Get("version_name") != v103VersionName {
		t.Fatalf("legacy fallback query was not signed with legacy profile: %s", final.RawQuery)
	}
	assertLegacyV103ArgusLadon(t, signed.Headers)
}
func TestV103SignerRejectsMalformedTimestampAndCanceledContext(t *testing.T) {
	profile := v103TestProfile(t)
	request, err := v103Protocol().BuildSearchRequest(profile, CatalogSearchOptions{Query: "test"}, time.Date(2026, 12, 3, 10, 11, 12, 345000000, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	badURL := *request.URL
	badURL.RawQuery = strings.Replace(badURL.RawQuery, "_rticket=1796292672345", "_rticket=1", 1)
	if _, err := (NewV103Signer()).Sign(context.Background(), SigningInput{
		Method: http.MethodGet, URL: badURL.String(), Profile: profile,
	}); err == nil {
		t.Fatal("inconsistent timestamp accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := (NewV103Signer()).Sign(ctx, SigningInput{
		Method: http.MethodGet, URL: request.URL.String(), Profile: profile,
	}); err == nil {
		t.Fatal("canceled signing context accepted")
	}
}

func readRequestBodyForV103Test(request *http.Request) ([]byte, error) {
	defer request.Body.Close()
	return io.ReadAll(request.Body)
}

func assertCompleteV103ArgusLadon(t *testing.T, headers http.Header) {
	t.Helper()
	argus, err := base64.StdEncoding.DecodeString(headers.Get("x-argus"))
	if err != nil || len(argus) < 34 || argus[0] != 0xf2 || argus[1] != 0x81 || (len(argus)-2)%16 != 0 {
		t.Fatalf("x-argus is not a complete envelope: decoded_len=%d err=%v", len(argus), err)
	}
	ladon, err := base64.StdEncoding.DecodeString(headers.Get("x-ladon"))
	if err != nil || len(ladon) < 36 {
		t.Fatalf("x-ladon is not a complete envelope: decoded_len=%d err=%v", len(ladon), err)
	}
}

func TestV103SignerDispatchesV107EndpointFamilies(t *testing.T) {
	profile := v103TestProfile(t)
	protocol := v103Protocol()
	now := time.Date(2026, 12, 4, 13, 14, 15, 456000000, time.UTC)
	sign := func(request *http.Request) (Signature, *url.URL) {
		t.Helper()
		var body []byte
		var err error
		if request.Body != nil {
			body, err = readRequestBodyForV103Test(request)
			if err != nil {
				t.Fatal(err)
			}
		}
		result, err := NewV103Signer().Sign(context.Background(), SigningInput{
			Method: request.Method, URL: request.URL.String(), Body: body, Profile: profile,
		})
		if err != nil {
			t.Fatalf("sign %s %s: %v", request.Method, request.URL.Path, err)
		}
		final, err := url.Parse(result.URL)
		if err != nil {
			t.Fatal(err)
		}
		return result, final
	}
	assertLegacy := func(label string, signature Signature) {
		t.Helper()
		assertLegacyV103ArgusLadon(t, signature.Headers)
		for _, name := range []string{"x-gorgon", "x-helios", "x-medusa", "x-khronos"} {
			if signature.Headers.Get(name) == "" {
				t.Errorf("%s missing %s", label, name)
			}
		}
	}
	assertMobile := func(label string, signature Signature) {
		t.Helper()
		assertCompleteV103ArgusLadon(t, signature.Headers)
		for _, name := range []string{"x-gorgon", "x-helios", "x-medusa", "x-khronos"} {
			if signature.Headers.Get(name) == "" {
				t.Errorf("%s missing %s", label, name)
			}
		}
	}

	search, err := protocol.BuildSearchRequest(profile, CatalogSearchOptions{Query: "test"}, now)
	if err != nil {
		t.Fatal(err)
	}
	searchSig, searchURL := sign(search)
	assertLegacy("Search", searchSig)
	if searchURL.Query().Get("ts") == "" {
		t.Fatalf("legacy Search query lost ts: %s", searchURL.RawQuery)
	}

	cues, err := protocol.BuildSearchCuesRequest(profile, now)
	if err != nil {
		t.Fatal(err)
	}
	cueSig, cueURL := sign(cues)
	assertLegacy("SearchCue", cueSig)
	if cueURL.Query().Get("ts") == "" {
		t.Fatalf("legacy SearchCue query lost ts: %s", cueURL.RawQuery)
	}

	suggest, err := protocol.BuildSearchSuggestionsRequest(profile, "test", now)
	if err != nil {
		t.Fatal(err)
	}
	suggestSig, suggestURL := sign(suggest)
	assertMobile("SearchSuggest sign_v3", suggestSig)
	if suggestURL.Query().Get("ts") == "" || suggestURL.Query().Get("version_name") != v103VersionName {
		t.Fatalf("SearchSuggest did not use its sign_v3 request profile: %s", suggestURL.RawQuery)
	}

	classicRank, err := protocol.BuildRankRowsRequest(profile, "", 0, now)
	if err != nil {
		t.Fatal(err)
	}
	rankSig, rankURL := sign(classicRank)
	assertLegacy("classic rank rows", rankSig)
	if rankURL.Query().Get("cell_id") != v103DefaultRankCellID || rankURL.Query().Get("ts") == "" {
		t.Fatalf("classic rank rows did not retain legacy route: %s", rankURL.RawQuery)
	}

	shortRank, err := protocol.BuildShortRankRequest(profile, "human", "human_hot_play", 0, nil, "", now)
	if err != nil {
		t.Fatal(err)
	}
	shortRankSig, shortRankURL := sign(shortRank)
	assertMobile("ShortRank V5", shortRankSig)
	if shortRankURL.Query().Get("ts") != "" ||
		shortRankURL.Query().Get("version_name") != v103PlaybackVersionName ||
		shortRankURL.Query().Get("rom_version") != profile.Device.PlaybackROMVersion() {
		t.Fatalf("ShortRank did not use V5 profile: %s", shortRankURL.RawQuery)
	}

	detail, err := protocol.BuildSeriesDetailRequest(profile, "7100000000000101", now)
	if err != nil {
		t.Fatal(err)
	}
	detailSig, detailURL := sign(detail)
	assertMobile("Series detail V5", detailSig)
	if detailURL.Query().Get("ts") != "" || detailURL.Query().Get("rom_version") != profile.Device.PlaybackROMVersion() {
		t.Fatalf("Series detail did not use V5 query profile: %s", detailURL.RawQuery)
	}

	batch, err := protocol.BuildSeriesBatchRequest(profile, []string{"7100000000000101", "7100000000000102"}, now)
	if err != nil {
		t.Fatal(err)
	}
	batchSig, batchURL := sign(batch)
	assertMobile("Series batch V5", batchSig)
	if batchURL.Query().Get("ts") != "" || batchURL.Query().Get("rom_version") != profile.Device.PlaybackROMVersion() {
		t.Fatalf("Series batch did not use V5 query profile: %s", batchURL.RawQuery)
	}

	legacyQuery := "aid=8662&ts=1796476455&_rticket=1796476455456"
	for _, path := range []string{
		v103AlbumPath,
		v103PersonWorksPathPrefix + "7100000000000101" + v103PersonWorksPathSuffix,
		v103ShortFilterPath,
	} {
		result, err := NewV103Signer().Sign(context.Background(), SigningInput{
			Method:  http.MethodPost,
			URL:     "https://api.example.invalid" + path + "?" + legacyQuery,
			Body:    []byte("{\"probe\":true}"),
			Profile: profile,
		})
		if err != nil {
			t.Fatalf("legacy POST %s: %v", path, err)
		}
		assertLegacy(path, result)
	}
}

func assertLegacyV103ArgusLadon(t *testing.T, headers http.Header) {
	t.Helper()
	argus, err := base64.StdEncoding.DecodeString(headers.Get("x-argus"))
	if err != nil || len(argus) != 4 {
		t.Fatalf("legacy x-argus must be a 4-byte timestamp stub: len=%d err=%v", len(argus), err)
	}
	ladon, err := base64.StdEncoding.DecodeString(headers.Get("x-ladon"))
	if err != nil || len(ladon) != 4 {
		t.Fatalf("legacy x-ladon must be a 4-byte timestamp stub: len=%d err=%v", len(ladon), err)
	}
}
