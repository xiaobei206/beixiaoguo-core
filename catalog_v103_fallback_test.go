package core

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type v103FallbackTestSigner struct {
	calls int
}

func (s *v103FallbackTestSigner) Sign(ctx context.Context, input SigningInput) (Signature, error) {
	if err := ctx.Err(); err != nil {
		return Signature{}, err
	}
	s.calls++
	return Signature{
		URL: input.URL,
		Headers: http.Header{
			"X-V103-Fixture-Signature": []string{fmt.Sprintf("signature-%d", s.calls)},
		},
	}, nil
}

func v103FallbackResponse(request *http.Request, status int, body []byte) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     make(http.Header),
		Body:       io.NopCloser(bytes.NewReader(body)),
		Request:    request,
	}
}

func newV103FallbackTestClient(
	t *testing.T,
	protocol V103CatalogProtocol,
	signer *v103FallbackTestSigner,
	transport Transport,
	budget int,
) *Client {
	t.Helper()
	tick := int64(0)
	client, err := NewClient(Options{
		Transport:             transport,
		ProfileStore:          &memoryProfileStore{},
		Device:                testDevice(),
		DeviceProtocol:        &fixtureDeviceProtocol{origin: "https://device.example.invalid"},
		SeriesProtocol:        protocol,
		CatalogExtrasProtocol: protocol,
		Signer:                signer,
		RequestBudget:         budget,
		MaxConcurrentRequests: 1,
		Clock: func() time.Time {
			tick++
			return time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC).Add(time.Duration(tick) * time.Millisecond)
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	return client
}

func TestV103SeriesDetailAPI3FallbackResignsAndUsesSameBudget(t *testing.T) {
	detailFixture := v103Fixture(t, "v103-series-detail-shape.json")
	var hosts, tickets, signatures []string
	signer := &v103FallbackTestSigner{}
	transport := testTransport(func(request *http.Request) (*http.Response, error) {
		switch request.URL.Path {
		case "/register":
			return v103FallbackResponse(request, http.StatusOK, []byte(`{"device_id_str":"device-fixture-01","install_id_str":"install-fixture-01"}`)), nil
		case "/activate":
			return v103FallbackResponse(request, http.StatusNoContent, nil), nil
		case v103SeriesPath:
			hosts = append(hosts, request.URL.Host)
			tickets = append(tickets, request.URL.Query().Get("_rticket"))
			signatures = append(signatures, request.Header.Get("X-V103-Fixture-Signature"))
			if request.URL.Host == "api5-normal-sinfonlinea.fqnovel.com" {
				return v103FallbackResponse(request, http.StatusOK, []byte(`{"code":101116}`)), nil
			}
			if request.URL.Host == "api3-normal-sinfonlinea.fqnovel.com" {
				return v103FallbackResponse(request, http.StatusOK, detailFixture), nil
			}
		}
		return nil, fmt.Errorf("unexpected fixture request %s %s", request.Method, request.URL)
	})
	client := newV103FallbackTestClient(t, V103CatalogProtocol{}, signer, transport, 4)
	detail, err := client.GetSeriesDetail(context.Background(), "7100000000000101")
	if err != nil {
		t.Fatal(err)
	}
	if detail.Title != "Lantern Court" {
		t.Fatalf("detail title = %q", detail.Title)
	}
	if strings.Join(hosts, ",") != "api5-normal-sinfonlinea.fqnovel.com,api3-normal-sinfonlinea.fqnovel.com" {
		t.Fatalf("V5 host sequence = %#v", hosts)
	}
	if len(tickets) != 2 || tickets[0] == "" || tickets[1] == "" || tickets[0] == tickets[1] {
		t.Fatalf("host attempts did not use fresh tickets: %#v", tickets)
	}
	if len(signatures) != 2 || signatures[0] == "" || signatures[1] == "" || signatures[0] == signatures[1] || signer.calls != 2 {
		t.Fatalf("host attempts did not get fresh signatures: signatures=%#v signerCalls=%d", signatures, signer.calls)
	}
}

func TestV103SeriesBatchAPI3FallbackOnHTTP5xx(t *testing.T) {
	const seriesID = "7100000000000911"
	var hosts []string
	signer := &v103FallbackTestSigner{}
	transport := testTransport(func(request *http.Request) (*http.Response, error) {
		switch request.URL.Path {
		case "/register":
			return v103FallbackResponse(request, http.StatusOK, []byte(`{"device_id_str":"device-fixture-01","install_id_str":"install-fixture-01"}`)), nil
		case "/activate":
			return v103FallbackResponse(request, http.StatusNoContent, nil), nil
		case v103SeriesBatchPath:
			hosts = append(hosts, request.URL.Host)
			if request.URL.Host == "api5-normal-sinfonlinea.fqnovel.com" {
				return v103FallbackResponse(request, http.StatusServiceUnavailable, []byte("temporarily unavailable")), nil
			}
			return v103FallbackResponse(request, http.StatusOK, []byte(`{"code":0,"data":{"7100000000000911":{"video_data":{"series_id_str":"7100000000000911","series_title":"Batch Series","episode_cnt":0,"video_list":[]}}}}`)), nil
		}
		return nil, fmt.Errorf("unexpected fixture request %s %s", request.Method, request.URL)
	})
	client := newV103FallbackTestClient(t, V103CatalogProtocol{}, signer, transport, 4)
	got, err := client.GetSeriesBatch(context.Background(), []string{seriesID})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != seriesID || got[0].Title != "Batch Series" {
		t.Fatalf("batch result = %#v", got)
	}
	if strings.Join(hosts, ",") != "api5-normal-sinfonlinea.fqnovel.com,api3-normal-sinfonlinea.fqnovel.com" {
		t.Fatalf("V5 batch host sequence = %#v", hosts)
	}
}

func TestV103ShortRankAPI3FallbackOnEmptyResponse(t *testing.T) {
	var hosts []string
	signer := &v103FallbackTestSigner{}
	const rankFixture = `{
		"code":0,"data":{"next_offset":10,"has_more":false,"session_id":"session-1","rank_version":"v1",
			"cell_view":{
				"cell_selector":{"outer_row":{"items":[
					{"show_name":"真人剧","selector_item_id":"human","is_selected":true,
					 "sub_cell_selector":{"outer_row":{"items":[{"show_name":"热播榜","selector_item_id":"human_hot_play","is_selected":true}]}}}
				]}},
				"cell_data":[{"video_data":[
					{"series_id":"7100000000000111","title":"Ranked Work","recommend_info":{"rank":1}}
				]}]
			}
		}
	}`
	transport := testTransport(func(request *http.Request) (*http.Response, error) {
		switch request.URL.Path {
		case "/register":
			return v103FallbackResponse(request, http.StatusOK, []byte(`{"device_id_str":"device-fixture-01","install_id_str":"install-fixture-01"}`)), nil
		case "/activate":
			return v103FallbackResponse(request, http.StatusNoContent, nil), nil
		case v103RankCellsPath:
			hosts = append(hosts, request.URL.Host)
			if request.URL.Host == "api5-normal-sinfonlinea.fqnovel.com" {
				return v103FallbackResponse(request, http.StatusOK, nil), nil
			}
			return v103FallbackResponse(request, http.StatusOK, []byte(rankFixture)), nil
		}
		return nil, fmt.Errorf("unexpected fixture request %s %s", request.Method, request.URL)
	})
	client := newV103FallbackTestClient(t, V103CatalogProtocol{}, signer, transport, 4)
	page, err := client.ShortRank(context.Background(), CatalogShortRankOptions{Content: "human", Board: "human_hot_play"})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || page.Items[0].SeriesID != "7100000000000111" {
		t.Fatalf("short-rank page = %#v", page)
	}
	if strings.Join(hosts, ",") != "api5-normal-sinfonlinea.fqnovel.com,api3-normal-sinfonlinea.fqnovel.com" {
		t.Fatalf("short-rank host sequence = %#v", hosts)
	}
}

func TestV103SeriesDetailFallsBackToLegacyAfterAPI3TransientFailure(t *testing.T) {
	detailFixture := v103Fixture(t, "v103-series-detail-shape.json")
	type attempt struct {
		host       string
		version    string
		hasTS      bool
		signature  string
	}
	var attempts []attempt
	signer := &v103FallbackTestSigner{}
	transport := testTransport(func(request *http.Request) (*http.Response, error) {
		switch request.URL.Path {
		case "/register":
			return v103FallbackResponse(request, http.StatusOK, []byte(`{"device_id_str":"device-fixture-01","install_id_str":"install-fixture-01"}`)), nil
		case "/activate":
			return v103FallbackResponse(request, http.StatusNoContent, nil), nil
		case v103SeriesPath:
			query := request.URL.Query()
			_, hasTS := query["ts"]
			attempts = append(attempts, attempt{
				host: request.URL.Host, version: query.Get("version_name"),
				hasTS: hasTS, signature: request.Header.Get("X-V103-Fixture-Signature"),
			})
			if !hasTS {
				return v103FallbackResponse(request, http.StatusOK, []byte(`{"code":101116}`)), nil
			}
			return v103FallbackResponse(request, http.StatusOK, detailFixture), nil
		}
		return nil, fmt.Errorf("unexpected fixture request %s %s", request.Method, request.URL)
	})
	client := newV103FallbackTestClient(t, V103CatalogProtocol{}, signer, transport, 5)
	detail, err := client.GetSeriesDetail(context.Background(), "7100000000000101")
	if err != nil {
		t.Fatal(err)
	}
	if detail.Title != "Lantern Court" {
		t.Fatalf("legacy fallback detail title = %q", detail.Title)
	}
	if len(attempts) != 3 {
		t.Fatalf("attempts = %#v, want API5 V5, API3 V5 and API5 legacy POST", attempts)
	}
	wantHosts := []string{
		"api5-normal-sinfonlinea.fqnovel.com",
		"api3-normal-sinfonlinea.fqnovel.com",
		"api5-normal-sinfonlinea.fqnovel.com",
	}
	for i, got := range attempts {
		if got.host != wantHosts[i] {
			t.Errorf("attempt %d host = %q, want %q", i+1, got.host, wantHosts[i])
		}
		if got.hasTS != (i == 2) {
			t.Errorf("attempt %d ts presence = %v, want %v", i+1, got.hasTS, i == 2)
		}
		wantVersion := v103PlaybackVersionName
		if i == 2 {
			wantVersion = v103VersionName
		}
		if got.version != wantVersion {
			t.Errorf("attempt %d version = %q, want %q", i+1, got.version, wantVersion)
		}
		if got.signature == "" {
			t.Errorf("attempt %d missing fixture signature", i+1)
		}
	}
	if attempts[0].signature == attempts[1].signature || attempts[1].signature == attempts[2].signature || signer.calls != 3 {
		t.Fatalf("fallback reused a signature: attempts=%#v calls=%d", attempts, signer.calls)
	}
}

func TestV103SeriesDetailLegacyFallbackOnRouteUnavailable(t *testing.T) {
	detailFixture := v103Fixture(t, "v103-series-detail-shape.json")
	var hosts []string
	var legacyTS []bool
	signer := &v103FallbackTestSigner{}
	transport := testTransport(func(request *http.Request) (*http.Response, error) {
		switch request.URL.Path {
		case "/register":
			return v103FallbackResponse(request, http.StatusOK, []byte(`{"device_id_str":"device-fixture-01","install_id_str":"install-fixture-01"}`)), nil
		case "/activate":
			return v103FallbackResponse(request, http.StatusNoContent, nil), nil
		case v103SeriesPath:
			hosts = append(hosts, request.URL.Host)
			_, hasTS := request.URL.Query()["ts"]
			legacyTS = append(legacyTS, hasTS)
			if !hasTS {
				return v103FallbackResponse(request, http.StatusNotFound, []byte("route unavailable")), nil
			}
			return v103FallbackResponse(request, http.StatusOK, detailFixture), nil
		}
		return nil, fmt.Errorf("unexpected fixture request %s %s", request.Method, request.URL)
	})
	client := newV103FallbackTestClient(t, V103CatalogProtocol{}, signer, transport, 4)
	detail, err := client.GetSeriesDetail(context.Background(), "7100000000000101")
	if err != nil {
		t.Fatal(err)
	}
	if detail.Title != "Lantern Court" {
		t.Fatalf("detail title = %q", detail.Title)
	}
	if strings.Join(hosts, ",") != "api5-normal-sinfonlinea.fqnovel.com,api5-normal-sinfonlinea.fqnovel.com" {
		t.Fatalf("route-unavailable host sequence = %#v", hosts)
	}
	if len(legacyTS) != 2 || legacyTS[0] || !legacyTS[1] {
		t.Fatalf("legacy timestamp markers = %#v", legacyTS)
	}
}

func TestV103SeriesBatchFallsBackToLegacyAfterAPI3TransientFailure(t *testing.T) {
	const seriesID = "7100000000000911"
	var attempts []struct {
		host  string
		hasTS bool
	}
	signer := &v103FallbackTestSigner{}
	const batchFixture = `{"code":0,"data":{"7100000000000911":{"video_data":{"series_id_str":"7100000000000911","series_title":"Legacy Batch","episode_cnt":0,"video_list":[]}}}}`
	transport := testTransport(func(request *http.Request) (*http.Response, error) {
		switch request.URL.Path {
		case "/register":
			return v103FallbackResponse(request, http.StatusOK, []byte(`{"device_id_str":"device-fixture-01","install_id_str":"install-fixture-01"}`)), nil
		case "/activate":
			return v103FallbackResponse(request, http.StatusNoContent, nil), nil
		case v103SeriesBatchPath:
			_, hasTS := request.URL.Query()["ts"]
			attempts = append(attempts, struct {
				host  string
				hasTS bool
			}{host: request.URL.Host, hasTS: hasTS})
			if !hasTS {
				return v103FallbackResponse(request, http.StatusOK, []byte(`{"code":101116}`)), nil
			}
			return v103FallbackResponse(request, http.StatusOK, []byte(batchFixture)), nil
		}
		return nil, fmt.Errorf("unexpected fixture request %s %s", request.Method, request.URL)
	})
	client := newV103FallbackTestClient(t, V103CatalogProtocol{}, signer, transport, 5)
	got, err := client.GetSeriesBatch(context.Background(), []string{seriesID})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != seriesID || got[0].Title != "Legacy Batch" {
		t.Fatalf("legacy batch result = %#v", got)
	}
	wantHosts := []string{
		"api5-normal-sinfonlinea.fqnovel.com",
		"api3-normal-sinfonlinea.fqnovel.com",
		"api5-normal-sinfonlinea.fqnovel.com",
	}
	if len(attempts) != 3 {
		t.Fatalf("batch attempts = %#v", attempts)
	}
	for i, wantHost := range wantHosts {
		if attempts[i].host != wantHost {
			t.Errorf("batch attempt %d host = %q, want %q", i+1, attempts[i].host, wantHost)
		}
		if attempts[i].hasTS != (i == 2) {
			t.Errorf("batch attempt %d legacy marker = %v", i+1, attempts[i].hasTS)
		}
	}
}

func TestV103API3FallbackFailsClosedForCustomOrigin(t *testing.T) {
	detailFixture := v103Fixture(t, "v103-series-detail-shape.json")
	var hosts []string
	var legacyTS []bool
	signer := &v103FallbackTestSigner{}
	transport := testTransport(func(request *http.Request) (*http.Response, error) {
		switch request.URL.Path {
		case "/register":
			return v103FallbackResponse(request, http.StatusOK, []byte(`{"device_id_str":"device-fixture-01","install_id_str":"install-fixture-01"}`)), nil
		case "/activate":
			return v103FallbackResponse(request, http.StatusNoContent, nil), nil
		case v103SeriesPath:
			hosts = append(hosts, request.URL.Host)
			_, hasTS := request.URL.Query()["ts"]
			legacyTS = append(legacyTS, hasTS)
			if !hasTS {
				return v103FallbackResponse(request, http.StatusOK, []byte(`{"code":101116}`)), nil
			}
			return v103FallbackResponse(request, http.StatusOK, detailFixture), nil
		}
		return nil, fmt.Errorf("unexpected fixture request %s %s", request.Method, request.URL)
	})
	protocol := V103CatalogProtocol{APIOrigin: "https://custom-api.example.invalid"}
	client := newV103FallbackTestClient(t, protocol, signer, transport, 4)
	detail, err := client.GetSeriesDetail(context.Background(), "7100000000000101")
	if err != nil {
		t.Fatal(err)
	}
	if detail.Title != "Lantern Court" {
		t.Fatalf("custom-origin legacy fallback title = %q", detail.Title)
	}
	if strings.Join(hosts, ",") != "custom-api.example.invalid,custom-api.example.invalid" {
		t.Fatalf("custom origin unexpectedly failed over: %#v", hosts)
	}
	if len(legacyTS) != 2 || legacyTS[0] || !legacyTS[1] {
		t.Fatalf("custom origin legacy markers = %#v", legacyTS)
	}
}

func TestV103API3FallbackCannotExceedOperationBudget(t *testing.T) {
	var hosts []string
	signer := &v103FallbackTestSigner{}
	transport := testTransport(func(request *http.Request) (*http.Response, error) {
		switch request.URL.Path {
		case "/register":
			return v103FallbackResponse(request, http.StatusOK, []byte(`{"device_id_str":"device-fixture-01","install_id_str":"install-fixture-01"}`)), nil
		case "/activate":
			return v103FallbackResponse(request, http.StatusNoContent, nil), nil
		case v103SeriesPath:
			hosts = append(hosts, request.URL.Host)
			return v103FallbackResponse(request, http.StatusOK, []byte(`{"code":101116}`)), nil
		}
		return nil, fmt.Errorf("unexpected fixture request %s %s", request.Method, request.URL)
	})
	client := newV103FallbackTestClient(t, V103CatalogProtocol{}, signer, transport, 3)
	_, err := client.GetSeriesDetail(context.Background(), "7100000000000101")
	if ErrorCodeOf(err) != CodeRequestBudgetExceeded {
		t.Fatalf("error code = %q, err=%v", ErrorCodeOf(err), err)
	}
	if strings.Join(hosts, ",") != "api5-normal-sinfonlinea.fqnovel.com" {
		t.Fatalf("budget exhaustion allowed another exchange: %#v", hosts)
	}
}

func TestV103API3FallbackDoesNotRetryAuthOrRateLimitHTTP(t *testing.T) {
	for _, status := range []int{http.StatusUnauthorized, http.StatusTooManyRequests} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			var hosts []string
			signer := &v103FallbackTestSigner{}
			transport := testTransport(func(request *http.Request) (*http.Response, error) {
				switch request.URL.Path {
				case "/register":
					return v103FallbackResponse(request, http.StatusOK, []byte(`{"device_id_str":"device-fixture-01","install_id_str":"install-fixture-01"}`)), nil
				case "/activate":
					return v103FallbackResponse(request, http.StatusNoContent, nil), nil
				case v103SeriesPath:
					hosts = append(hosts, request.URL.Host)
					return v103FallbackResponse(request, status, []byte(`{"code":101116}`)), nil
				}
				return nil, fmt.Errorf("unexpected fixture request %s %s", request.Method, request.URL)
			})
			client := newV103FallbackTestClient(t, V103CatalogProtocol{}, signer, transport, 4)
			_, err := client.GetSeriesDetail(context.Background(), "7100000000000101")
			if ErrorCodeOf(err) != CodeHTTPStatus {
				t.Fatalf("error code = %q, err=%v", ErrorCodeOf(err), err)
			}
			if len(hosts) != 1 || hosts[0] != "api5-normal-sinfonlinea.fqnovel.com" {
				t.Fatalf("HTTP %d unexpectedly failed over: %#v", status, hosts)
			}
		})
	}
}

func TestV103FallbackRetryClassification(t *testing.T) {
	for _, tc := range []struct {
		name string
		body []byte
		want bool
	}{
		{name: "empty", body: nil, want: true},
		{name: "whitespace", body: []byte("  \n "), want: true},
		{name: "transient numeric code", body: []byte(`{"code":101116}`), want: true},
		{name: "transient string code", body: []byte(`{"code":"101116"}`), want: true},
		{name: "auth code", body: []byte(`{"code":401}`), want: false},
		{name: "rate limit code", body: []byte(`{"code":429}`), want: false},
		{name: "success", body: []byte(`{"code":0}`), want: false},
		{name: "invalid JSON", body: []byte("{"), want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := v103FallbackResponseRetryable(tc.body); got != tc.want {
				t.Fatalf("retryable = %v, want %v", got, tc.want)
			}
		})
	}
}
