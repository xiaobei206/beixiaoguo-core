package core

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync"
	"testing"
	"time"
)

func newDeviceRecoverySearchClient(t *testing.T, server *httptest.Server) (*Client, *fixtureDeviceProtocol, *fixtureSigner) {
	t.Helper()
	device := &fixtureDeviceProtocol{origin: server.URL}
	signer := &fixtureSigner{}
	client, err := NewClient(Options{
		RoundTripper:   server.Client().Transport,
		ProfileStore:   &memoryProfileStore{},
		Device:         testDevice(),
		DeviceProtocol: device,

		CatalogProtocol: fixtureCatalogProtocol{origin: server.URL},
		Signer:          signer,
		// Zero deliberately exercises the bounded default recovery budget.
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	return client, device, signer
}

func TestSearchCatalogReplacesRejectedDeviceAndRetriesWholeOperation(t *testing.T) {
	var requests []string
	var registrationIDs []string
	searches := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/register":
			id := len(registrationIDs) + 1
			deviceID := fmt.Sprintf("device-fixture-%02d", id)
			registrationIDs = append(registrationIDs, deviceID)
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"device_id_str":%q,"install_id_str":"install-fixture-%02d"}`, deviceID, id)
		case "/activate":
			if len(registrationIDs) == 0 || r.URL.Query().Get("device_id") != registrationIDs[len(registrationIDs)-1] {
				t.Errorf("activation used stale device ID %q, latest registration is %#v", r.URL.Query().Get("device_id"), registrationIDs)
			}
			w.WriteHeader(http.StatusNoContent)
		case "/catalog/search":
			searches++
			w.Header().Set("Content-Type", "application/json")
			if searches == 1 {
				_, _ = w.Write([]byte(`{"code":0,"BaseResp":{"StatusCode":263175}}`))
				return
			}
			_, _ = w.Write([]byte(`{"items":[{"id":"series-1001","title":"Recovered"}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client, device, signer := newDeviceRecoverySearchClient(t, server)
	page, err := client.SearchCatalog(context.Background(), CatalogSearchOptions{Query: "sample"})
	if err != nil {
		t.Fatalf("SearchCatalog after device replacement: %v", err)
	}
	if len(page.Items) != 1 || page.Items[0].ID != "series-1001" || page.Items[0].Title != "Recovered" {
		t.Fatalf("unexpected recovered page: %#v", page)
	}
	wantRequests := []string{
		"POST /register", "GET /activate", "GET /catalog/search",
		"POST /register", "GET /activate", "GET /catalog/search",
	}
	if !reflect.DeepEqual(requests, wantRequests) {
		t.Fatalf("request sequence = %#v, want %#v", requests, wantRequests)
	}
	if len(registrationIDs) != 2 || registrationIDs[0] == registrationIDs[1] ||
		device.registrations.Load() != 2 || device.activations.Load() != 2 || signer.calls.Load() != 2 {
		t.Fatalf("recovery calls: registrations=%d activations=%d signs=%d IDs=%#v",
			device.registrations.Load(), device.activations.Load(), signer.calls.Load(), registrationIDs)
	}
}

func TestSearchCatalogDeviceRecoveryStopsAfterOneReplacement(t *testing.T) {
	var requests []string
	registrations, activations, searches := 0, 0, 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/register":
			registrations++
			_, _ = fmt.Fprintf(w, `{"device_id_str":"device-fixture-%02d","install_id_str":"install-fixture-%02d"}`, registrations, registrations)
		case "/activate":
			activations++
			w.WriteHeader(http.StatusNoContent)
		case "/catalog/search":
			searches++
			_, _ = w.Write([]byte(`{"BaseResp":{"StatusCode":263176}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client, _, _ := newDeviceRecoverySearchClient(t, server)
	_, err := client.SearchCatalog(context.Background(), CatalogSearchOptions{Query: "sample"})
	if ErrorCodeOf(err) != CodeDeviceRejected {
		t.Fatalf("SearchCatalog error code = %q, want %q (err=%v)", ErrorCodeOf(err), CodeDeviceRejected, err)
	}
	if registrations != 2 || activations != 2 || searches != 2 {
		t.Fatalf("automatic device recovery was not one-shot: registrations=%d activations=%d searches=%d requests=%#v",
			registrations, activations, searches, requests)
	}
}

func TestDeviceRecoveryRequiresPinnedUpstreamRejectionSentinel(t *testing.T) {
	var requests int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		http.NotFound(w, r)
	}))
	defer server.Close()

	client, device, _ := newDeviceRecoverySearchClient(t, server)
	parserErr := newCoreError(CodeDeviceRejected, "catalog.parse", errors.New("route-specific parser rejected this payload"))
	calls := 0
	err := client.withDeviceRecoveryOperationBudget(context.Background(), func(context.Context) error {
		calls++
		return parserErr
	})
	if err != parserErr {
		t.Fatalf("operation error = %v, want original non-upstream rejection %v", err, parserErr)
	}
	if calls != 1 || device.registrations.Load() != 0 || device.activations.Load() != 0 || requests != 0 {
		t.Fatalf("non-upstream rejection triggered recovery: operation_calls=%d registrations=%d activations=%d HTTP_requests=%d",
			calls, device.registrations.Load(), device.activations.Load(), requests)
	}
}


// TestConcurrentSearchCatalogDeviceRejectionsShareOneReplacement ensures two
// public operations that observed the same rejected profile share one staged
// replacement and both retry within their original operation budgets.
func TestConcurrentSearchCatalogDeviceRejectionsShareOneReplacement(t *testing.T) {
	var mu sync.Mutex
	requests := make([]string, 0, 12)
	registrations, activations, searches := 0, 0, 0
	firstSearchesStarted := make(chan struct{}, 2)
	releaseFirstSearches := make(chan struct{})
	var releaseOnce sync.Once
	releaseSearches := func() { releaseOnce.Do(func() { close(releaseFirstSearches) }) }
	defer releaseSearches()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests = append(requests, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case v103RegisterPath:
			registrations++
			registration := registrations
			mu.Unlock()

			deviceID, installID := "7100000000000011", "7200000000000022"
			if registration >= 3 {
				deviceID, installID = "7100000000000099", "7200000000000088"
			}
			_, _ = fmt.Fprintf(w, `{"device_id_str":%q,"install_id_str":%q,"klink_egdi":"fixture-egdi"}`, deviceID, installID)
		case v103ActivationPath:
			activations++
			mu.Unlock()
			w.WriteHeader(http.StatusOK)
		case v103SearchPath:
			searches++
			search := searches
			mu.Unlock()
			if search <= 2 {
				firstSearchesStarted <- struct{}{}
				<-releaseFirstSearches
				_, _ = w.Write([]byte(`{"code":0,"BaseResp":{"StatusCode":263175}}`))
				return
			}
			_, _ = w.Write([]byte(`{"code":0,"search_tabs":[{"tab_type":11,"has_more":false,"data":[{"video_data":[{"series_id_str":"7100000000000101","video_detail":{"series_title":"Concurrent recovery","episode_cnt":1}}]}]}]}`))
		default:
			mu.Unlock()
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
		CatalogProtocol: V103CatalogProtocol{
			APIOrigin:   server.URL,
			RandomInt31: func() (int32, error) { return 7, nil },
		},
		Signer: &fixtureSigner{},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	type result struct {
		page CatalogPage
		err  error
	}
	start := make(chan struct{})
	results := make(chan result, 2)
	for range 2 {
		go func() {
			<-start
			page, searchErr := client.SearchCatalog(context.Background(), CatalogSearchOptions{Query: "concurrent recovery"})
			results <- result{page: page, err: searchErr}
		}()
	}
	close(start)

	for range 2 {
		select {
		case <-firstSearchesStarted:
		case <-time.After(5 * time.Second):
			releaseSearches()
			t.Fatal("both concurrent catalog operations did not reach their first search response")
		}
	}
	releaseSearches()

	for range 2 {
		select {
		case got := <-results:
			if got.err != nil {
				t.Fatalf("concurrent SearchCatalog: %v", got.err)
			}
			if len(got.page.Items) != 1 || got.page.Items[0].ID != "7100000000000101" {
				t.Fatalf("unexpected concurrent search result: %#v", got.page)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("concurrent SearchCatalog did not finish within the test deadline")
		}
	}

	mu.Lock()
	gotRegistrations, gotActivations, gotSearches := registrations, activations, searches
	gotRequests := append([]string(nil), requests...)
	mu.Unlock()
	if gotRegistrations != 4 || gotActivations != 2 || gotSearches != 4 {
		t.Fatalf("concurrent recovery did not share one replacement: registrations=%d activations=%d searches=%d requests=%#v",
			gotRegistrations, gotActivations, gotSearches, gotRequests)
	}
}
