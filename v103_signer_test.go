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
	assertCompleteV103ArgusLadon(t, signed.Headers)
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
	for _, header := range []string{"x-gorgon", "x-helios", "x-medusa", "x-ss-req-ticket"} {
		if signed.Headers.Get(header) == "" {
			t.Errorf("missing signed POST header %s", header)
		}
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
