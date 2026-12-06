package core

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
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
