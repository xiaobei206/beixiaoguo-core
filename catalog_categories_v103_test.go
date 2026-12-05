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

func TestV103BuildAndParseCategoryContracts(t *testing.T) {
	profile := v103TestProfile(t)
	now := time.Date(2026, 12, 4, 4, 5, 6, 0, time.UTC)
	protocol := v103Protocol()

	front, err := protocol.BuildCategoryFrontRequest(profile, "68", now)
	if err != nil {
		t.Fatal(err)
	}
	if front.Method != http.MethodGet || front.URL.Path != v103CategoryFrontPath {
		t.Fatalf("front request = %s %s", front.Method, front.URL)
	}
	frontQuery, err := url.ParseQuery(front.URL.RawQuery)
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{"category_id": "68", "count": "20", "offset": "0", "user_is_login": "0"} {
		if frontQuery.Get(key) != want {
			t.Errorf("front %s = %q, want %q", key, frontQuery.Get(key), want)
		}
	}
	if _, err := NewV103Signer().Sign(context.Background(), SigningInput{Method: front.Method, URL: front.URL.String(), Profile: profile}); err != nil {
		t.Fatalf("signer rejected category front: %v", err)
	}

	landing, err := protocol.BuildCategoryLandingRequest(profile, "68", "1", map[string]string{
		"book_status": "0", "sort_by": "76", "sub_category": "515", "word_type": "1",
	}, 20, now)
	if err != nil {
		t.Fatal(err)
	}
	if landing.Method != http.MethodGet || landing.URL.Path != v103CategoryLandingPath {
		t.Fatalf("landing request = %s %s", landing.Method, landing.URL)
	}
	query, err := url.ParseQuery(landing.URL.RawQuery)
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{
		"category_id": "68", "query_gender": "1", "book_status": "0", "sort_by": "76",
		"sub_category_id": "515", "word_number": "1", "count": "20", "offset": "20", "user_is_login": "0",
	} {
		if query.Get(key) != want {
			t.Errorf("landing %s = %q, want %q", key, query.Get(key), want)
		}
	}
	for _, wrong := range []string{"tab_type", "sub_category", "word_type"} {
		if query.Has(wrong) {
			t.Errorf("landing query contains wrong wire key %q", wrong)
		}
	}
	if _, err := NewV103Signer().Sign(context.Background(), SigningInput{Method: landing.Method, URL: landing.URL.String(), Profile: profile}); err != nil {
		t.Fatalf("signer rejected category landing: %v", err)
	}

	tabs, err := protocol.ParseCategoryFrontResponse(http.StatusOK, []byte(`{
		"code":0,"data":{"category_tab_config":{"default_tab":8,
		"tab_name_list":["全部","男生","女生"],"tab_type_list":[8,"1",0]}}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	tabs.CategoryID = "68"
	if err := validateCatalogCategories(&tabs); err != nil || tabs.DefaultTab != 8 || len(tabs.Tabs) != 3 || tabs.Tabs[1].Value != "1" {
		t.Fatalf("category tabs = %#v err=%v", tabs, err)
	}

	page, nextOffset, err := protocol.ParseCategoryLandingResponse(http.StatusOK, []byte(`{
		"code":"0","data":{
			"offset":"20","has_more":true,
			"rule":{
				"book_status":[{"name":"连载","value":"0"}],
				"sort_by":[{"name":"最新","value":76}],
				"sub_category":[{"name":"东方玄幻","value":"515"}],
				"word_type":[{"name":"不限","value":1}]
			},
			"book_info":[{"book_id":7100000000000101,"book_name":"Lantern Court",
				"author":"A. Writer","abstract":"first line\nsecond line",
				"thumb_url":"https://media.example/book.jpg","category":"玄幻",
				"word_number":"120000","score":9.8}],
			"category":{"id":68,"name":"东方玄幻","description":"category description"}
		}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if nextOffset != 20 || page.CategoryID != "68" || page.CategoryName != "东方玄幻" ||
		!page.HasMore || len(page.Filters) != 4 || len(page.Items) != 1 {
		t.Fatalf("category page=%#v nextOffset=%d", page, nextOffset)
	}
	book := page.Items[0]
	if book.ID != "7100000000000101" || book.Title != "Lantern Court" ||
		book.Description != "first line second line" || book.Author != "A. Writer" ||
		book.Words != 120000 || book.Score != "9.8" || book.Category != "玄幻" {
		t.Fatalf("category book = %#v", book)
	}
}

func TestV103CategoryParserRejectsMalformedAndOversizedResponses(t *testing.T) {
	protocol := v103Protocol()
	for _, test := range []struct {
		status int
		body   string
	}{
		{http.StatusBadGateway, `{}`},
		{http.StatusOK, `not-json`},
		{http.StatusOK, `{"code":100,"data":{}}`},
		{http.StatusOK, `{"code":0,"data":{"offset":-1}}`},
		{http.StatusOK, `{"code":0,"data":{"book_info":[{"book_id":"7100000000000001","book_name":"bad","word_number":-1}]}}`},
	} {
		if _, _, err := protocol.ParseCategoryLandingResponse(test.status, []byte(test.body)); err == nil {
			t.Errorf("accepted status=%d body=%s", test.status, test.body)
		}
	}
	if _, err := protocol.ParseCategoryFrontResponse(http.StatusOK, []byte(`{"code":10,"data":{}}`)); err == nil {
		t.Fatal("accepted category front service error")
	}
}

func TestCatalogCategoriesLifecycleAndCursorBinding(t *testing.T) {
	var paths []string
	var landingQueries []url.Values
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/register":
			_, _ = w.Write([]byte(`{"device_id_str":"device-fixture-01","install_id_str":"install-fixture-01"}`))
		case "/activate":
			w.WriteHeader(http.StatusNoContent)
		case v103CategoryFrontPath:
			if r.Header.Get("x-medusa") == "" || r.URL.Query().Get("category_id") != "68" {
				t.Errorf("category front was not correctly signed/scoped: %s", r.URL)
			}
			_, _ = w.Write([]byte(`{"code":0,"data":{"category_tab_config":{
				"default_tab":8,"tab_name_list":["全部","男生","女生"],"tab_type_list":[8,1,0]}}}`))
		case v103CategoryLandingPath:
			if r.Header.Get("x-medusa") == "" {
				t.Error("category landing request was not signed")
			}
			landingQueries = append(landingQueries, r.URL.Query())
			q := r.URL.Query()
			if q.Get("category_id") != "68" || q.Get("query_gender") != "1" ||
				q.Get("book_status") != "0" || q.Get("sort_by") != "76" ||
				q.Get("sub_category_id") != "515" || q.Get("word_number") != "1" {
				t.Errorf("category landing query lost selected options: %v", q)
			}
			if q.Get("offset") == "0" {
				_, _ = w.Write([]byte(`{"code":0,"data":{"offset":20,"has_more":true,
					"book_info":[{"book_id":"7100000000000101","book_name":"First Book"}],
					"category":{"id":68,"name":"分类"}}}`))
			} else {
				if q.Get("offset") != "20" {
					t.Errorf("continuation offset = %q", q.Get("offset"))
				}
				_, _ = w.Write([]byte(`{"code":0,"data":{"offset":40,"has_more":false,
					"book_info":[{"book_id":"7100000000000102","book_name":"Second Book"}],
					"category":{"id":68,"name":"分类"}}}`))
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	protocol := V103CatalogProtocol{APIOrigin: server.URL}
	deviceProtocol := &fixtureDeviceProtocol{origin: server.URL}
	client, err := NewClient(Options{
		RoundTripper: server.Client().Transport, ProfileStore: &memoryProfileStore{}, Device: testDevice(),
		DeviceProtocol: deviceProtocol, CatalogExtrasProtocol: protocol, Signer: NewV103Signer(),
		RequestBudget: 5, MaxConcurrentRequests: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	categories, err := client.GetCatalogCategories(context.Background(), "68")
	if err != nil || categories.DefaultTab != 8 || len(categories.Tabs) != 3 {
		t.Fatalf("categories=%#v err=%v", categories, err)
	}
	first, err := client.GetCatalogCategoryLanding(context.Background(), "68", CatalogCategoryLandingOptions{
		Tab: "1", Filters: map[string]string{"book_status": "0", "sort_by": "76", "sub_category": "515", "word_type": "1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Items) != 1 || first.Cursor == "" || !first.HasMore {
		t.Fatalf("first category page=%#v", first)
	}
	if _, err := client.GetCatalogCategoryLanding(context.Background(), "69", CatalogCategoryLandingOptions{Cursor: first.Cursor}); ErrorCodeOf(err) != CodeInvalidArgument {
		t.Fatalf("cursor accepted another category: %v", err)
	}
	if _, err := client.GetCatalogCategoryLanding(context.Background(), "68", CatalogCategoryLandingOptions{
		Filters: map[string]string{"book_status": "1"}, Cursor: first.Cursor,
	}); ErrorCodeOf(err) != CodeInvalidArgument {
		t.Fatalf("cursor accepted different filters: %v", err)
	}
	second, err := client.GetCatalogCategoryLanding(context.Background(), "68", CatalogCategoryLandingOptions{Cursor: first.Cursor})
	if err != nil {
		t.Fatal(err)
	}
	if second.HasMore || second.Cursor != "" || len(second.Items) != 1 || second.Items[0].ID != "7100000000000102" {
		t.Fatalf("second category page=%#v", second)
	}
	if len(paths) != 5 || len(landingQueries) != 2 ||
		strings.Join(paths, ",") != "POST /register,GET /activate,GET "+v103CategoryFrontPath+",GET "+v103CategoryLandingPath+",GET "+v103CategoryLandingPath {
		t.Fatalf("network sequence=%v", paths)
	}
}

func TestCatalogCategoryRejectsInvalidOptionsBeforeNetwork(t *testing.T) {
	client, err := NewClient(Options{Device: testDevice(), CatalogExtrasProtocol: v103Protocol(), Signer: NewV103Signer()})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	for _, options := range []CatalogCategoryLandingOptions{
		{Tab: "5"},
		{Filters: map[string]string{"unknown": "x"}},
		{Filters: map[string]string{"book_status": "\n"}},
		{Cursor: "not-a-cursor"},
	} {
		if _, err := client.GetCatalogCategoryLanding(context.Background(), "68", options); ErrorCodeOf(err) != CodeInvalidArgument {
			t.Errorf("options %#v error=%v", options, err)
		}
	}
	if _, err := client.GetCatalogCategories(context.Background(), "not-numeric"); ErrorCodeOf(err) != CodeInvalidArgument {
		t.Fatalf("invalid category ID error=%v", err)
	}
}

func TestV103CategoryLandingIgnoresUnknownRuleKeysWithoutDynamicMap(t *testing.T) {
	protocol := v103Protocol()
	body := `{"code":0,"data":{"rule":{
		"book_status":[{"name":"连载","value":"0"}],
		"unknown_a":{"nested":[1,2,3]},
		"unknown_b":"ignored",
		"unknown_c":null
	},"book_info":[]}}`
	page, _, err := protocol.ParseCategoryLandingResponse(http.StatusOK, []byte(body))
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Filters) != 1 || page.Filters[0].Key != "book_status" ||
		len(page.Filters[0].Options) != 1 || page.Filters[0].Options[0].Value != "0" {
		t.Fatalf("category filters = %#v", page.Filters)
	}
}
