package core

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestV103PersonRequestSigningAndParsing(t *testing.T) {
	profile := v103TestProfile(t)
	p := v103Protocol()
	now := time.Date(2026, 12, 4, 4, 5, 6, 123000000, time.UTC)
	get, err := p.BuildPersonProfileRequest(profile, "7100000000000301", now)
	if err != nil {
		t.Fatal(err)
	}
	if get.Method != http.MethodGet || get.URL.Path != v103PersonProfilePath || get.URL.Query().Get("user_id") != "7100000000000301" || get.URL.Query().Get("user_is_login") != "0" {
		t.Fatalf("profile request=%s", get.URL)
	}
	if _, err := NewV103Signer().Sign(context.Background(), SigningInput{Method: get.Method, URL: get.URL.String(), Profile: profile}); err != nil {
		t.Fatalf("profile signer: %v", err)
	}

	tabs, err := p.BuildPersonWorksTabsRequest(profile, "7100000000000301", now)
	if err != nil {
		t.Fatal(err)
	}
	tabBody, err := readRequestBodyForV103Test(tabs)
	if err != nil {
		t.Fatal(err)
	}
	var tabInput map[string]any
	if err := json.Unmarshal(tabBody, &tabInput); err != nil {
		t.Fatal(err)
	}
	if tabs.Method != http.MethodPost || tabInput["target_user_id"] != "7100000000000301" || tabInput["comment_source"] != float64(1506) {
		t.Fatalf("tabs=%s body=%s", tabs.URL, tabBody)
	}
	if _, err := NewV103Signer().Sign(context.Background(), SigningInput{Method: tabs.Method, URL: tabs.URL.String(), Body: tabBody, Profile: profile}); err != nil {
		t.Fatalf("tabs signer: %v", err)
	}
	selected, found, err := p.ParsePersonWorksTabsResponse(http.StatusOK, []byte(`{"code":0,"data":{"tabs":[{"name":"作品","tab_type":23,"sub_tabs":[{"name":"全部","tab_type":21},{"name":"剧作","tab_type":"22"}]}]}}`))
	if err != nil || !found || selected != (CatalogPersonWorksTab{Tab: 23, Sub: 22}) {
		t.Fatalf("selected=%+v found=%v err=%v", selected, found, err)
	}
	fallback, found, err := p.ParsePersonWorksTabsResponse(http.StatusOK, []byte(`{"code":0,"data":{"tabs":[{"name":"剧作","tab_type":8,"sub_tabs":[{"name":"全部","tab_type":100}]}]}}`))
	if err != nil || !found || fallback != (CatalogPersonWorksTab{Tab: 8, Sub: 100}) {
		t.Fatalf("fallback=%+v found=%v err=%v", fallback, found, err)
	}
	_, found, err = p.ParsePersonWorksTabsResponse(http.StatusOK, []byte(`{"code":0,"data":{"tabs":[{"name":"动态","tab_type":8}]}}`))
	if err != nil || found {
		t.Fatalf("unexpected works tab found=%v err=%v", found, err)
	}

	works, err := p.BuildPersonWorksRequest(profile, "7100000000000301", "service-cursor", selected, now)
	if err != nil {
		t.Fatal(err)
	}
	worksBody, err := readRequestBodyForV103Test(works)
	if err != nil {
		t.Fatal(err)
	}
	var worksInput map[string]any
	if err := json.Unmarshal(worksBody, &worksInput); err != nil {
		t.Fatal(err)
	}
	if works.Method != http.MethodPost || worksInput["target_user_id"] != "7100000000000301" || worksInput["cursor"] != "service-cursor" || worksInput["tab_type"] != float64(23) || worksInput["sub_tab_type"] != float64(22) || worksInput["count"] != float64(18) {
		t.Fatalf("works=%s body=%s", works.URL, worksBody)
	}
	if _, err := NewV103Signer().Sign(context.Background(), SigningInput{Method: works.Method, URL: works.URL.String(), Body: worksBody, Profile: profile}); err != nil {
		t.Fatalf("works signer: %v", err)
	}

	person, err := p.ParsePersonProfileResponse(http.StatusOK, []byte(`{"code":"0","data":{"ugc_user":{"user_id":7100000000000301,"base_info":{"user_name":" Actor ","description":"bio","user_avatar":"https://media.example/a.jpg"},"user_tag":{"sub_title_list":[{"text":"演员"}]},"user_relation":{"fans_num":"1234","recv_digged_count":567},"user_expand":{"sub_title_list":[{"text":"水瓶座"}]}}}}`))
	if err != nil || person.UserID != "7100000000000301" || person.Name != "Actor" || person.Followers != 1234 || person.Likes != 567 || len(person.Tags) != 1 || len(person.Labels) != 1 {
		t.Fatalf("person=%+v err=%v", person, err)
	}
	if err := validateCatalogPerson(&person); err != nil {
		t.Fatal(err)
	}
	result, err := p.ParsePersonWorksResponse(http.StatusOK, []byte(`{"code":0,"data":{"data_list":[{"video":{"video_id":7100000000000401,"common":{"title":"First","intro":"line one\nline two","cover":"https://media.example/c.jpg?x-expires=1796420000"},"stat":{"hot":"98765","play_cnt":120000},"expand":{"episode_cnt":"24","sub_title_list":[{"text":"都市"}]}}},{"video":null}],"common_list_info":{"cursor":"next-service","has_more":true}}}`))
	if err != nil || !result.HasMore || result.NextCursor != "next-service" || len(result.Items) != 1 {
		t.Fatalf("works=%+v err=%v", result, err)
	}
	work := result.Items[0]
	page := CatalogPersonWorksPage{Items: result.Items, HasMore: result.HasMore}
	if work.SeriesID != "7100000000000401" || work.EpisodeCount != 24 || work.Heat != 98765 || work.Plays != 120000 || work.CoverExpiresAt.Unix() != 1796420000 {
		t.Fatalf("work=%+v", work)
	}
	if err := validateCatalogPersonWorksPage(&page); err != nil {
		t.Fatal(err)
	}
	if page.Items[0].Description != "line one line two" {
		t.Fatalf("description=%q", page.Items[0].Description)
	}
}

func TestCatalogPersonCursorAndBadInputs(t *testing.T) {
	cur := catalogPersonWorksCursor{Version: 1, UserID: "7100000000000301", Next: "srv-next", Tab: CatalogPersonWorksTab{Tab: 23, Sub: 22}}
	token, err := encodeCatalogPersonWorksCursor(cur)
	if err != nil {
		t.Fatal(err)
	}
	got, err := decodeCatalogPersonWorksCursor(token)
	if err != nil || got != cur {
		t.Fatalf("cursor=%+v err=%v", got, err)
	}
	for _, bad := range []string{"wrong." + strings.TrimPrefix(token, "pw1."), "pw1.!", strings.Repeat("x", maxCatalogPersonCursorBytes+1)} {
		if _, err := decodeCatalogPersonWorksCursor(bad); err == nil {
			t.Errorf("accepted cursor %q", bad)
		}
	}
	p := v103Protocol()
	profile := v103TestProfile(t)
	now := time.Now()
	for _, id := range []string{"", "0", "000", "bad-id", strings.Repeat("1", 26)} {
		if _, err := p.BuildPersonProfileRequest(profile, id, now); err == nil {
			t.Errorf("accepted id %q", id)
		}
	}
	if _, err := p.BuildPersonWorksRequest(profile, "7100000000000301", strings.Repeat("x", maxCatalogPersonNextCursorBytes+1), cur.Tab, now); err == nil {
		t.Fatal("accepted overlong cursor")
	}
	if _, err := p.ParsePersonProfileResponse(http.StatusOK, []byte(`{"code":10}`)); err == nil {
		t.Fatal("accepted profile service error")
	}
	if _, err := p.ParsePersonWorksResponse(http.StatusOK, []byte(`{"code":10}`)); err == nil {
		t.Fatal("accepted works service error")
	}
	if _, _, err := p.ParsePersonWorksTabsResponse(http.StatusOK, []byte(`{"code":10}`)); err == nil {
		t.Fatal("accepted tabs service error")
	}
}

func TestCatalogPersonLifecycleCursorBoundAndPaging(t *testing.T) {
	var requests []string
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/register":
			_, _ = w.Write([]byte(`{"device_id_str":"device-fixture-01","install_id_str":"install-fixture-01"}`))
		case "/activate":
			w.WriteHeader(http.StatusNoContent)
		case v103PersonProfilePath:
			if r.URL.Query().Get("user_id") != "7100000000000301" || r.Header.Get("X-Fixture-Signature") != "verified" {
				t.Errorf("profile request=%s", r.URL)
			}
			_, _ = w.Write([]byte(`{"code":0,"data":{"ugc_user":{"user_id":"7100000000000301","base_info":{"user_name":"Actor"}}}}`))
		case v103PersonWorksPathPrefix + "7100000000000301" + v103PersonWorksPathSuffix:
			if r.Header.Get("X-Fixture-Signature") != "verified" {
				t.Error("unsigned works request")
			}
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			if body["aid"] == float64(8662) {
				_, _ = w.Write([]byte(`{"code":0,"data":{"tabs":[{"name":"作品","tab_type":23,"sub_tabs":[{"name":"剧作","tab_type":22}]}]}}`))
				return
			}
			if body["tab_type"] != float64(23) || body["sub_tab_type"] != float64(22) {
				t.Errorf("tab mismatch %#v", body)
			}
			if body["cursor"] == "" {
				_, _ = w.Write([]byte(`{"code":0,"data":{"data_list":[{"video":{"video_id":"7100000000000401","common":{"title":"first"}}}],"common_list_info":{"cursor":"next-1","has_more":true}}} `))
			} else {
				_, _ = w.Write([]byte(`{"code":0,"data":{"data_list":[{"video":{"video_id":"7100000000000402","common":{"title":"second"}}}],"common_list_info":{"cursor":"","has_more":false}}}`))
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	signer := &fixtureSigner{}
	c, err := NewClient(Options{RoundTripper: server.Client().Transport, ProfileStore: &memoryProfileStore{}, Device: testDevice(),
		DeviceProtocol: &fixtureDeviceProtocol{origin: server.URL}, PersonProtocol: V103CatalogProtocol{APIOrigin: server.URL},
		Signer: signer, RequestBudget: 4, MaxConcurrentRequests: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	person, err := c.Person(context.Background(), "7100000000000301")
	if err != nil || person.Name != "Actor" {
		t.Fatalf("person=%+v err=%v", person, err)
	}
	first, err := c.PersonWorks(context.Background(), "7100000000000301", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Items) != 1 || !first.HasMore || first.Cursor == "" {
		t.Fatalf("first=%+v", first)
	}
	if _, err := c.PersonWorks(context.Background(), "7100000000000302", first.Cursor); ErrorCodeOf(err) != CodeInvalidArgument {
		t.Fatalf("cursor not user-bound: %v", err)
	}
	second, err := c.PersonWorks(context.Background(), "7100000000000301", first.Cursor)
	if err != nil {
		t.Fatal(err)
	}
	if second.HasMore || second.Cursor != "" || len(second.Items) != 1 || second.Items[0].SeriesID != "7100000000000402" {
		t.Fatalf("second=%+v", second)
	}
	if len(requests) != 6 || signer.calls.Load() != 4 {
		t.Fatalf("requests=%v signer calls=%d", requests, signer.calls.Load())
	}
}

type personHeartbeatDeviceProtocol struct {
	*fixtureDeviceProtocol
}

func (p *personHeartbeatDeviceProtocol) BuildHeartbeatRequest(profile DeviceProfile, _ time.Time) (*http.Request, error) {
	request, err := http.NewRequest(http.MethodPost, p.origin+"/heartbeat", strings.NewReader("fixture-heartbeat"))
	if err == nil {
		request.Header.Set("Content-Type", "application/octet-stream")
	}
	return request, err
}

func TestPersonWorksBudgetCoversFreshDeviceHeartbeatAndFirstPage(t *testing.T) {
	var requests []string
	server := httptest.NewTLSServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requests = append(requests, request.Method+" "+request.URL.Path)
		switch request.URL.Path {
		case "/register", "/heartbeat":
			_, _ = writer.Write([]byte(`{"device_id_str":"7100000000000001","install_id_str":"7200000000000002"}`))
		case "/activate":
			writer.WriteHeader(http.StatusNoContent)
		case v103PersonWorksPathPrefix + "7100000000000301" + v103PersonWorksPathSuffix:
			var body map[string]any
			if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
				t.Errorf("decode works request: %v", err)
			}
			if body["aid"] == float64(8662) {
				_, _ = writer.Write([]byte(`{"code":0,"data":{"tabs":[{"name":"剧作","tab_type":8,"sub_tabs":[{"name":"全部","tab_type":100}]}]}}`))
				return
			}
			_, _ = writer.Write([]byte(`{"code":0,"data":{"data_list":[{"video":{"video_id":"7100000000000401","common":{"title":"First Work"}}}],"common_list_info":{"cursor":"","has_more":false}}}`))
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	deviceProtocol := &personHeartbeatDeviceProtocol{fixtureDeviceProtocol: &fixtureDeviceProtocol{origin: server.URL}}
	client, err := NewClient(Options{
		RoundTripper:   server.Client().Transport,
		ProfileStore:   &memoryProfileStore{},
		Device:         testDevice(),
		DeviceProtocol: deviceProtocol,
		PersonProtocol: V103CatalogProtocol{APIOrigin: server.URL},
		Signer:         &fixtureSigner{},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if client.requestBudgetLimit != defaultRequestBudget || client.personWorksRequestBudget != defaultPersonWorksRequestBudget {
		t.Fatalf("budgets standard=%d person-works=%d", client.requestBudgetLimit, client.personWorksRequestBudget)
	}
	page, err := client.PersonWorks(context.Background(), "7100000000000301", "")
	if err != nil {
		t.Fatalf("first page exceeded its default budget: %v", err)
	}
	if len(page.Items) != 1 || page.Items[0].Title != "First Work" {
		t.Fatalf("person works page = %#v", page)
	}
	want := []string{
		"POST /register",
		"POST /heartbeat",
		"GET /activate",
		"POST " + v103PersonWorksPathPrefix + "7100000000000301" + v103PersonWorksPathSuffix,
		"POST " + v103PersonWorksPathPrefix + "7100000000000301" + v103PersonWorksPathSuffix,
	}
	if strings.Join(requests, "|") != strings.Join(want, "|") {
		t.Fatalf("request sequence = %#v, want %#v", requests, want)
	}
}

func TestV103PersonProfileRejectsOversizedMetadataArrays(t *testing.T) {
	protocol := v103Protocol()
	oversized := "[" + strings.TrimSuffix(strings.Repeat("null,", maxCatalogAuxiliaryItems+1), ",") + "]"
	for _, field := range []string{"user_tag", "user_expand"} {
		body := `{"code":0,"data":{"ugc_user":{"user_id":"7100000000000301","` + field + `":{"sub_title_list":` + oversized + `}}}}`
		if _, err := protocol.ParsePersonProfileResponse(http.StatusOK, []byte(body)); err == nil {
			t.Errorf("oversized %s metadata accepted", field)
		}
	}
}

func TestV103PersonWorksTabsRejectsOversizedArraysBeforeTypedDecode(t *testing.T) {
	protocol := v103Protocol()
	overLimit := "[" + strings.TrimSuffix(strings.Repeat("null,", maxCatalogAuxiliaryItems+1), ",") + "]"
	cases := []struct {
		name string
		body string
	}{
		{
			name: "parent tabs",
			body: `{"code":0,"data":{"tabs":` + overLimit + `}}`,
		},
		{
			name: "nested sub tabs",
			body: `{"code":0,"data":{"tabs":[{"name":"剧作","tab_type":8,"sub_tabs":` + overLimit + `}]}}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := protocol.ParsePersonWorksTabsResponse(http.StatusOK, []byte(tc.body)); err == nil {
				t.Fatal("oversized person-works tab array was accepted")
			}
		})
	}
}

func TestV103PersonWorksRejectsOversizedRowsAndTagsBeforeTypedDecode(t *testing.T) {
	protocol := v103Protocol()
	overLimit := "[" + strings.TrimSuffix(strings.Repeat("null,", maxCatalogPersonItems+1), ",") + "]"
	cases := []struct {
		name string
		body string
	}{
		{
			name: "data list",
			body: `{"code":0,"data":{"data_list":` + overLimit + `}}`,
		},
		{
			name: "work tags",
			body: `{"code":0,"data":{"data_list":[{"video":{"video_id":"7100000000000401","common":{"title":"Work"},"expand":{"sub_title_list":` +
				"[" + strings.TrimSuffix(strings.Repeat(`{"text":"tag"},`, maxCatalogAuxiliaryItems+1), ",") + "]" + `}}}]}}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := protocol.ParsePersonWorksResponse(http.StatusOK, []byte(tc.body)); err == nil {
				t.Fatal("oversized person-works array was accepted")
			}
		})
	}
}


func TestV103PersonWorksTabsEnforcesAggregateSubTabBudgetBeforeTypedDecode(t *testing.T) {
	protocol := v103Protocol()
	malformedSubTabs := "[" + strings.TrimSuffix(strings.Repeat(`{"name":1},`, 16), ",") + "]"
	parents := make([]string, 6)
	for i := range parents {
		parents[i] = `{"name":"Other","tab_type":1,"sub_tabs":` + malformedSubTabs + `}`
	}
	body := `{"code":0,"data":{"tabs":[` + strings.Join(parents, ",") + `]}}`
	if _, _, err := protocol.ParsePersonWorksTabsResponse(http.StatusOK, []byte(body)); err == nil || !strings.Contains(err.Error(), "total limit") {
		t.Fatalf("aggregate over-limit response error = %v, want total-limit rejection before typed decode", err)
	}
}

func TestV103PersonWorksTabsAcceptsExactAggregateSubTabBudget(t *testing.T) {
	protocol := v103Protocol()
	exactSubTabs := "[" + strings.TrimSuffix(strings.Repeat(`{"name":"Other","tab_type":1},`, maxCatalogAuxiliaryItems-1), ",") + `{"name":"Other","tab_type":1}]`
	parents := make([]string, maxCatalogPersonSubTabsTotal/maxCatalogAuxiliaryItems)
	for i := range parents {
		parents[i] = `{"name":"Other","tab_type":1,"sub_tabs":` + exactSubTabs + `}`
	}
	body := `{"code":0,"data":{"tabs":[` + strings.Join(parents, ",") + `]}}`
	if _, found, err := protocol.ParsePersonWorksTabsResponse(http.StatusOK, []byte(body)); err != nil || found {
		t.Fatalf("exact aggregate limit should parse without selecting a works tab: found=%v err=%v", found, err)
	}
}
