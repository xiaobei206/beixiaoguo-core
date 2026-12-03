package core

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestV103BuildSearchAuxiliaryRequestsPreserveContract(t *testing.T) {
	profile := v103TestProfile(t)
	now := time.Date(2026, 12, 3, 10, 11, 12, 345000000, time.UTC)
	protocol := v103Protocol()

	suggest, err := protocol.BuildSearchSuggestionsRequest(profile, "lantern court", now)
	if err != nil {
		t.Fatal(err)
	}
	if suggest.Method != http.MethodGet || suggest.URL.Path != v103SearchSuggestPath {
		t.Fatalf("suggest target = %s %s", suggest.Method, suggest.URL)
	}
	suggestQuery, err := url.ParseQuery(suggest.URL.RawQuery)
	if err != nil {
		t.Fatal(err)
	}
	if suggestQuery.Get("q") != "lantern court" || suggestQuery.Get("count") != "10" ||
		suggestQuery.Get("search_source") != "1" || suggestQuery.Get("user_is_login") != "0" {
		t.Fatalf("suggest query mismatch: %s", suggest.URL.RawQuery)
	}
	if !strings.HasSuffix(suggest.URL.RawQuery, "ts=1796292672&_rticket=1796292672345") {
		t.Fatalf("suggest timestamp suffix mismatch: %s", suggest.URL.RawQuery)
	}

	cues, err := protocol.BuildSearchCuesRequest(profile, now)
	if err != nil {
		t.Fatal(err)
	}
	if cues.Method != http.MethodGet || cues.URL.Path != v103SearchCuePath {
		t.Fatalf("cues target = %s %s", cues.Method, cues.URL)
	}
	cuesQuery, err := url.ParseQuery(cues.URL.RawQuery)
	if err != nil {
		t.Fatal(err)
	}
	if cuesQuery.Get("cue_type") != "1" || cuesQuery.Get("limit") != "20" ||
		cuesQuery.Get("search_source") != "1" || cuesQuery.Get("tab_name") != "feed" ||
		cuesQuery.Get("user_is_login") != "0" {
		t.Fatalf("cues query mismatch: %s", cues.URL.RawQuery)
	}
}

func TestV103ParseSearchSuggestionsStructuredAndPlainResults(t *testing.T) {
	protocol := v103Protocol()
	structured := []byte(`{"code":0,"data":{"query_result":["fallback"],"query_result_v2":[{"name":"Lantern Court","keyword":"7100000000000101","word_type":2},{"name":"Actor Name","keyword":"actor","word_type":3},{"name":"  ","keyword":"ignored"}]}}`)
	got, err := protocol.ParseSearchSuggestionsResponse(http.StatusOK, structured)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != (CatalogSuggestion{Text: "Lantern Court", Keyword: "7100000000000101", Kind: 2}) ||
		got[1] != (CatalogSuggestion{Text: "Actor Name", Keyword: "Actor Name", Kind: 3}) {
		t.Fatalf("structured suggestions = %#v", got)
	}

	plain := []byte(`{"code":"0","data":{"query_result":["  Book Title ","", "Actor"]}}`)
	got, err = protocol.ParseSearchSuggestionsResponse(http.StatusOK, plain)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Text != "Book Title" || got[0].Keyword != "Book Title" {
		t.Fatalf("plain suggestions = %#v", got)
	}
}

func TestV103ParseSearchCuesAcceptsNumericOrStringCodeAndRejectsErrors(t *testing.T) {
	protocol := v103Protocol()
	got, err := protocol.ParseSearchCuesResponse(http.StatusOK, []byte(`{"code":0,"data_v1":[{"text":" 书名 "},{"text":"主角"},{"text":"书名"},{"text":""}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 4 || got[0] != " 书名 " || got[1] != "主角" || got[2] != "书名" || got[3] != "" {
		t.Fatalf("raw cues = %#v", got)
	}
	got, err = protocol.ParseSearchCuesResponse(http.StatusOK, []byte(`{"code":"0","data_v1":[]}`))
	if err != nil || len(got) != 0 {
		t.Fatalf("string code response = %#v err=%v", got, err)
	}
	for _, test := range []struct {
		status int
		body   string
	}{
		{http.StatusServiceUnavailable, `{}`},
		{http.StatusOK, `not-json`},
		{http.StatusOK, `{"code":10001,"data_v1":[]}`},
	} {
		if _, err := protocol.ParseSearchCuesResponse(test.status, []byte(test.body)); err == nil {
			t.Errorf("accepted invalid response status=%d body=%q", test.status, test.body)
		}
	}
}

func TestV103SignerAllowsOnlyExplicitCatalogGETPaths(t *testing.T) {
	profile := v103TestProfile(t)
	protocol := v103Protocol()
	for _, build := range []func() (*http.Request, error){
		func() (*http.Request, error) {
			return protocol.BuildSearchSuggestionsRequest(profile, "abc", time.Now())
		},
		func() (*http.Request, error) {
			return protocol.BuildSearchCuesRequest(profile, time.Now())
		},
	} {
		request, err := build()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := NewV103Signer().Sign(context.Background(), SigningInput{
			Method: request.Method, URL: request.URL.String(), Profile: profile,
		}); err != nil {
			t.Fatalf("signer rejected %s: %v", request.URL.Path, err)
		}
	}
	request, err := protocol.BuildSearchCuesRequest(profile, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	request.URL.Path = "/reading/bookapi/unknown/v1/"
	if _, err := NewV103Signer().Sign(context.Background(), SigningInput{
		Method: http.MethodGet, URL: request.URL.String(), Profile: profile,
	}); err == nil {
		t.Fatal("unknown catalog GET path was accepted by signer")
	}
}

func TestSearchAuxiliaryUsesCoreLifecycleSignerAndBoundedTransport(t *testing.T) {
	var requests []string
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/register":
			_, _ = w.Write([]byte(`{"device_id_str":"device-fixture-01","install_id_str":"install-fixture-01"}`))
		case "/activate":
			w.WriteHeader(http.StatusNoContent)
		case v103SearchSuggestPath:
			if r.Method != http.MethodGet || r.URL.Query().Get("q") != "lantern" ||
				r.URL.Query().Get("count") != "10" || r.Header.Get("x-medusa") == "" {
				t.Errorf("unexpected signed suggestions request: method=%s url=%s", r.Method, r.URL)
			}
			_, _ = w.Write([]byte(`{"code":0,"data":{"query_result_v2":[{"name":"Lantern Court","keyword":"7100000000000101","word_type":2}]}}`))
		case v103SearchCuePath:
			if r.Method != http.MethodGet || r.URL.Query().Get("cue_type") != "1" ||
				r.URL.Query().Get("limit") != "20" || r.Header.Get("x-medusa") == "" {
				t.Errorf("unexpected signed cue request: method=%s url=%s", r.Method, r.URL)
			}
			_, _ = w.Write([]byte(`{"code":0,"data_v1":[{"text":"书名"},{"text":"主角"},{"text":"书名"}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	protocol := V103CatalogProtocol{APIOrigin: server.URL, RandomInt31: func() (int32, error) { return 17, nil }}
	deviceProtocol := &fixtureDeviceProtocol{origin: server.URL}
	client, err := NewClient(Options{
		RoundTripper: server.Client().Transport, ProfileStore: &memoryProfileStore{}, Device: testDevice(),
		DeviceProtocol: deviceProtocol, CatalogExtrasProtocol: protocol, Signer: NewV103Signer(),
		RequestBudget: 3, MaxConcurrentRequests: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	suggestions, err := client.SearchSuggestions(context.Background(), " lantern ")
	if err != nil {
		t.Fatal(err)
	}
	if len(suggestions) != 1 || suggestions[0].Text != "Lantern Court" ||
		suggestions[0].Keyword != "7100000000000101" || suggestions[0].Kind != 2 {
		t.Fatalf("suggestions = %#v", suggestions)
	}
	cues, err := client.SearchCues(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(cues) != 2 || cues[0] != "书名" || cues[1] != "主角" {
		t.Fatalf("cues = %#v", cues)
	}
	want := "POST /register,GET /activate,GET " + v103SearchSuggestPath + ",GET " + v103SearchCuePath
	if got := strings.Join(requests, ","); got != want {
		t.Fatalf("request sequence = %s, want %s", got, want)
	}
	if deviceProtocol.registrations.Load() != 1 || deviceProtocol.activations.Load() != 1 {
		t.Fatalf("device lifecycle calls register=%d activate=%d", deviceProtocol.registrations.Load(), deviceProtocol.activations.Load())
	}
}

func TestSearchAuxiliaryRejectsInvalidPrefixBeforeNetwork(t *testing.T) {
	client, err := NewClient(Options{
		Device: testDevice(), CatalogExtrasProtocol: v103Protocol(), Signer: NewV103Signer(),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	for _, prefix := range []string{"", "  ", "bad\nquery", strings.Repeat("x", 129)} {
		if _, err := client.SearchSuggestions(context.Background(), prefix); ErrorCodeOf(err) != CodeInvalidArgument {
			t.Errorf("prefix %q error code=%q err=%v", prefix, ErrorCodeOf(err), err)
		}
	}
}

func TestCatalogExtrasProtocolRequiresValidatedDevice(t *testing.T) {
	if _, err := NewClient(Options{CatalogExtrasProtocol: v103Protocol()}); ErrorCodeOf(err) != CodeInvalidArgument {
		t.Fatalf("missing device with CatalogExtrasProtocol error code=%q err=%v", ErrorCodeOf(err), err)
	}
}
