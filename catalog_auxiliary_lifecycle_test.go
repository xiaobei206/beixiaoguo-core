package core

import (
	"context"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

// blockingAuxiliaryCatalogProtocol deliberately ignores Client cancellation
// inside synchronous response parsers, matching the adapter contract.
type blockingAuxiliaryCatalogProtocol struct {
	V103CatalogProtocol
	started chan struct{}
	release chan struct{}
	once    sync.Once
}

func (p *blockingAuxiliaryCatalogProtocol) block() {
	p.once.Do(func() { close(p.started) })
	<-p.release
}

func (p *blockingAuxiliaryCatalogProtocol) ParseSearchSuggestionsResponse(int, []byte) ([]CatalogSuggestion, error) {
	p.block()
	return []CatalogSuggestion{}, nil
}

func (p *blockingAuxiliaryCatalogProtocol) ParseHotSearchResponse(int, []byte) (CatalogHotSearch, error) {
	p.block()
	return CatalogHotSearch{Guesses: []CatalogHotItem{}, Boards: []CatalogHotBoard{}}, nil
}

func (p *blockingAuxiliaryCatalogProtocol) ParseSearchCuesResponse(int, []byte) ([]string, error) {
	p.block()
	return []string{}, nil
}

func (p *blockingAuxiliaryCatalogProtocol) ParseNewReleasesResponse(int, []byte) (CatalogNewReleasesPage, int, string, error) {
	p.block()
	return CatalogNewReleasesPage{Dates: []string{}, Items: []CatalogNewRelease{}}, 0, "", nil
}

func (p *blockingAuxiliaryCatalogProtocol) ParseSeriesSeasonsResponse(int, []byte) ([]CatalogAlbumSeason, error) {
	p.block()
	return []CatalogAlbumSeason{}, nil
}

func (p *blockingAuxiliaryCatalogProtocol) ParseCategoryFrontResponse(int, []byte) (CatalogCategories, error) {
	p.block()
	return CatalogCategories{Tabs: []CatalogCategoryFilterOption{}}, nil
}

func (p *blockingAuxiliaryCatalogProtocol) ParseCategoryLandingResponse(int, []byte) (CatalogCategoryLandingPage, int, error) {
	p.block()
	return CatalogCategoryLandingPage{Filters: []CatalogCategoryFilterGroup{}, Items: []CatalogCategoryBook{}}, 0, nil
}

func (p *blockingAuxiliaryCatalogProtocol) ParseSeriesRecommendationsResponse(int, []byte) (CatalogSeriesRecommendations, error) {
	p.block()
	return CatalogSeriesRecommendations{Items: []CatalogItem{{ID: "7100000000000002", Title: "Recommended"}}}, nil
}

func (p *blockingAuxiliaryCatalogProtocol) ParseShortFilterResponse(int, []byte) (CatalogShortFilterResult, error) {
	p.block()
	return CatalogShortFilterResult{
		Rows: []CatalogShortFilterRow{{
			Key: "genre", Name: "Genre",
			Options: []CatalogShortFilterOption{{Name: "Short drama", Value: "short_play"}},
		}},
		Items: []CatalogItem{{ID: "7100000000000003", Title: "Short drama"}},
	}, nil
}

func TestAuxiliaryCatalogMethodsStayWithinClientLifecycle(t *testing.T) {
	cases := []struct {
		name   string
		invoke func(*Client) error
	}{
		{
			name: "suggestions",
			invoke: func(client *Client) error {
				_, err := client.SearchSuggestions(context.Background(), "lantern")
				return err
			},
		},
		{
			name: "hot_search",
			invoke: func(client *Client) error {
				_, err := client.HotSearch(context.Background())
				return err
			},
		},
		{
			name: "search_cues",
			invoke: func(client *Client) error {
				_, err := client.SearchCues(context.Background())
				return err
			},
		},
		{
			name: "new_releases",
			invoke: func(client *Client) error {
				_, err := client.NewReleases(context.Background(), CatalogNewReleasesOptions{})
				return err
			},
		},
		{
			name: "series_seasons",
			invoke: func(client *Client) error {
				_, err := client.GetSeriesSeasons(context.Background(), "7100000000000001")
				return err
			},
		},
		{
			name: "catalog_categories",
			invoke: func(client *Client) error {
				_, err := client.GetCatalogCategories(context.Background(), "1")
				return err
			},
		},
		{
			name: "catalog_category_landing",
			invoke: func(client *Client) error {
				_, err := client.GetCatalogCategoryLanding(context.Background(), "1", CatalogCategoryLandingOptions{})
				return err
			},
		},
		{
			name: "series_recommendations",
			invoke: func(client *Client) error {
				_, err := client.GetSeriesRecommendations(context.Background(), "7100000000000001")
				return err
			},
		},
		{
			name: "short_filter_panel",
			invoke: func(client *Client) error {
				_, err := client.ShortFilterPanel(context.Background(), "")
				return err
			},
		},
		{
			name: "short_filter",
			invoke: func(client *Client) error {
				_, err := client.ShortFilter(context.Background(), CatalogShortFilterOptions{})
				return err
			},
		},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			protocol := &blockingAuxiliaryCatalogProtocol{
				V103CatalogProtocol: V103CatalogProtocol{APIOrigin: "https://fixture.invalid", DistributionOrigin: "https://fixture.invalid"},
				started:             make(chan struct{}),
				release:             make(chan struct{}),
			}
			client, err := NewClient(Options{
				RoundTripper: lifecycleRoundTripper(func(request *http.Request) (*http.Response, error) {
					statusCode := http.StatusOK
					body := `{"code":0}`
					switch request.URL.Path {
					case "/register":
						body = `{"device_id_str":"device-fixture-01","install_id_str":"install-fixture-01"}`
					case "/activate":
						statusCode = http.StatusNoContent
						body = ""
					}
					return &http.Response{
						StatusCode: statusCode,
						Header:     make(http.Header),
						Body:       io.NopCloser(strings.NewReader(body)),
						Request:    request,
					}, nil
				}),
				ProfileStore:          &memoryProfileStore{},
				Device:                testDevice(),
				DeviceProtocol:        &fixtureDeviceProtocol{origin: "https://fixture.invalid"},
				CatalogExtrasProtocol: protocol,
				ShortFilterProtocol:   protocol,
				Signer:                NewV103Signer(),
				RequestBudget:         4,
				RequestTimeout:        time.Second,
			})
			if err != nil {
				t.Fatal(err)
			}

			done := make(chan error, 1)
			go func() { done <- test.invoke(client) }()
			select {
			case <-protocol.started:
			case <-time.After(time.Second):
				_ = client.Close()
				t.Fatal("catalog response parser did not start")
			}
			if err := client.Close(); err != nil {
				t.Fatalf("Client.Close: %v", err)
			}
			close(protocol.release)

			select {
			case operationErr := <-done:
				if got := ErrorCodeOf(operationErr); got != CodeCanceled {
					t.Fatalf("operation error code = %q, want %q (err=%v)", got, CodeCanceled, operationErr)
				}
			case <-time.After(time.Second):
				t.Fatal("catalog operation did not return after parser was released")
			}
		})
	}
}
