package core

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestV103SeriesBatchRequestParserAndSigning(t *testing.T) {
	profile := v103TestProfile(t)
	protocol := v103Protocol()
	now := time.Date(2026, 12, 4, 13, 14, 15, 456000000, time.UTC)
	ids := []string{"7100000000000901", "7100000000000902"}
	request, err := protocol.BuildSeriesBatchRequest(profile, ids, now)
	if err != nil {
		t.Fatal(err)
	}
	if request.Method != http.MethodPost || request.URL.Path != v103SeriesBatchPath {
		t.Fatalf("series batch request = %s %s", request.Method, request.URL)
	}
	if request.Header.Get("x-ss-stub") == "" || request.Header.Get("Content-Type") == "" {
		t.Fatalf("series batch headers = %v", request.Header)
	}
	batchQuery := request.URL.Query()
	if batchQuery.Get("ts") != "" || batchQuery.Get("version_name") != v103PlaybackVersionName ||
		batchQuery.Get("rom_version") != profile.Device.PlaybackROMVersion() {
		t.Fatalf("series batch query does not match V5 profile: %s", request.URL.RawQuery)
	}
	var body map[string]any
	if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	_ = request.Body.Close()
	if body["series_id"] != strings.Join(ids, ",") || body["dr_scene"] != "player" {
		t.Fatalf("series batch body = %#v", body)
	}
	biz, ok := body["biz_param"].(map[string]any)
	if !ok || biz["source"] != float64(7) || biz["detail_page_version"] != float64(0) ||
		biz["need_all_video_definition"] != false || biz["need_mp4_align"] != false ||
		biz["use_os_player"] != false || biz["use_server_dns"] != false {
		t.Fatalf("series batch biz_param = %#v", body["biz_param"])
	}
	request, err = protocol.BuildSeriesBatchRequest(profile, ids, now)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := io.ReadAll(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	_ = request.Body.Close()
	signed, err := NewV103Signer().Sign(context.Background(), SigningInput{
		Method: request.Method, URL: request.URL.String(), Body: encoded, Profile: profile,
	})
	if err != nil {
		t.Fatalf("series batch signer: %v", err)
	}
	if signed.Headers.Get("x-medusa") == "" || request.Header.Get("x-ss-stub") == "" {
		t.Fatalf("signature headers = %v; request headers = %v", signed.Headers, request.Header)
	}

	payload := []byte(`{"code":"0","data":{
		"7100000000000901":{"video_relate_book":{"ShowInEpisodeIndex":[2],"book_info":{"book_id":"7500000000000901","book_name":"Batch Novel","creation_status":1,"read_count":"88","tags":"mystery,drama"}},"video_data":{"series_id_str":"7100000000000901","series_title":"First Batch Series","episode_cnt":1,"is_multi_season":true,"season_index":"3","related_album_id":"7300000000000901","related_novel_book_id":7400000000000901,"series_sub_title_list":["Batch subtitle"],"episode_right_text":"Batch update","secondary_infos":[{"data_type":"999","content":"Unknown row"}],"hot_score":"101","series_play_cnt":202,"followed_cnt":"303","digg_cnt":404,"video_platform":"2","age_gate_info":{"age_gate":16},"video_list":[{"vid":"7200000000000901","vid_index":0,"title":"Episode 1","disable_play":false}]}},
		"7100000000000902":{"video_data":{"series_id":7100000000000902,"series_title":"Second Batch Series","episode_cnt":0,"video_list":[]}}
	}}`)
	parsed, err := protocol.ParseSeriesBatchResponse(http.StatusOK, payload)
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed) != 2 || parsed[ids[0]].Title != "First Batch Series" ||
		len(parsed[ids[0]].Episodes) != 1 || parsed[ids[0]].Episodes[0].Number != 1 ||
		!parsed[ids[0]].IsMultiSeason || parsed[ids[0]].SeasonIndex != 3 ||
		parsed[ids[0]].RelatedAlbumID != "7300000000000901" ||
		parsed[ids[0]].RelatedNovelBookID != "7400000000000901" ||
		parsed[ids[0]].Novel == nil || parsed[ids[0]].Novel.BookID != "7500000000000901" ||
		parsed[ids[0]].Novel.Title != "Batch Novel" || parsed[ids[0]].Novel.Reads != 88 ||
		parsed[ids[0]].Novel.ShowAtEpisode != 2 ||
		parsed[ids[0]].RightText != "Batch update" ||
		len(parsed[ids[0]].Subtitles) != 1 || parsed[ids[0]].Subtitles[0] != "Batch subtitle" ||
		len(parsed[ids[0]].SecondaryInfos) != 1 || parsed[ids[0]].SecondaryInfos[0].Kind != 999 ||
		parsed[ids[0]].Platform != 2 || parsed[ids[0]].AgeGate != 16 ||
		parsed[ids[0]].Heat != 101 || parsed[ids[0]].PlayCount != 202 ||
		parsed[ids[0]].FollowCount != 303 || parsed[ids[0]].DiggCount != 404 ||
		parsed[ids[1]].Title != "Second Batch Series" {
		t.Fatalf("parsed series batch = %#v", parsed)
	}
}

func TestV103SeriesBatchRejectsMalformedAndOversizedResponses(t *testing.T) {
	protocol := v103Protocol()
	for _, sample := range []struct {
		status int
		body   string
	}{
		{http.StatusBadGateway, `{}`},
		{http.StatusOK, "not-json"},
		{http.StatusOK, `{"code":10001,"data":{}}`},
		{http.StatusOK, `{"code":0,"data":{"bad":{"video_data":{}}}}`},
		{http.StatusOK, `{"code":0,"data":{"7100000000000901":{"video_data":{"series_id":"7100000000000999","series_title":"Mismatch"}}}}`},
	} {
		if _, err := protocol.ParseSeriesBatchResponse(sample.status, []byte(sample.body)); err == nil {
			t.Errorf("accepted batch sample %q", sample.body)
		}
	}
	rows := make(map[string]any, maxCatalogSeriesBatchIDs+1)
	for index := 0; index < maxCatalogSeriesBatchIDs+1; index++ {
		id := fmt.Sprintf("71000000000009%02d", index)
		rows[id] = map[string]any{"video_data": map[string]any{"series_id": id, "series_title": "Series"}}
	}
	oversized, err := json.Marshal(map[string]any{"code": 0, "data": rows})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := protocol.ParseSeriesBatchResponse(http.StatusOK, oversized); err == nil {
		t.Fatal("oversized batch response was accepted")
	}
	if _, err := protocol.BuildSeriesBatchRequest(v103TestProfile(t), []string{"bad"}, time.Now()); err == nil {
		t.Fatal("invalid series batch ID was accepted")
	}
	if _, err := protocol.BuildSeriesBatchRequest(v103TestProfile(t), []string{"7100000000000901", "7100000000000901"}, time.Now()); err == nil {
		t.Fatal("duplicate series batch IDs were accepted")
	}
}

func TestGetSeriesBatchUsesCoreLifecycleAndReturnsInputOrder(t *testing.T) {
	const firstID = "7100000000000901"
	const secondID = "7100000000000902"
	var receivedIDs string
	var requests []string
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/register":
			_, _ = w.Write([]byte(`{"device_id_str":"device-fixture-01","install_id_str":"install-fixture-01"}`))
		case "/activate":
			w.WriteHeader(http.StatusNoContent)
		case v103SeriesBatchPath:
			var body struct {
				SeriesIDs string `json:"series_id"`
				Scene     string `json:"dr_scene"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode batch request: %v", err)
			}
			receivedIDs = body.SeriesIDs
			if r.Method != http.MethodPost || body.Scene != "player" ||
				r.Header.Get("x-medusa") == "" || r.Header.Get("x-ss-stub") == "" {
				t.Errorf("unexpected signed batch request: %s headers=%v body=%#v", r.URL, r.Header, body)
			}
			_, _ = w.Write([]byte(`{"code":0,"data":{
				"7100000000000901":{"video_data":{"series_id":"7100000000000901","series_title":"First","video_list":[]}},
				"7100000000000902":{"video_data":{"series_id":"7100000000000902","series_title":"Second","video_list":[]}}
			}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	protocol := V103CatalogProtocol{
		APIOrigin:   server.URL,
		RandomInt31: func() (int32, error) { return 9, nil },
	}
	deviceProtocol := &fixtureDeviceProtocol{origin: server.URL}
	client, err := NewClient(Options{
		RoundTripper:          server.Client().Transport,
		ProfileStore:          &memoryProfileStore{},
		Device:                testDevice(),
		DeviceProtocol:        deviceProtocol,
		SeriesProtocol:        protocol,
		Signer:                NewV103Signer(),
		RequestBudget:         3,
		MaxConcurrentRequests: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if _, err := client.GetSeriesBatch(context.Background(), []string{"bad"}); ErrorCodeOf(err) != CodeInvalidArgument {
		t.Fatalf("invalid ID error = %v", err)
	}
	if empty, err := client.GetSeriesBatch(context.Background(), nil); err != nil || len(empty) != 0 {
		t.Fatalf("empty batch = %#v err=%v", empty, err)
	}
	got, err := client.GetSeriesBatch(context.Background(), []string{secondID, firstID, secondID})
	if err != nil {
		t.Fatal(err)
	}
	if receivedIDs != secondID+","+firstID || len(got) != 2 ||
		got[0].ID != secondID || got[0].Title != "Second" || got[1].ID != firstID || got[1].Title != "First" {
		t.Fatalf("requested IDs = %q, details = %#v", receivedIDs, got)
	}
	want := "POST /register,GET /activate,POST " + v103SeriesBatchPath
	if actual := strings.Join(requests, ","); actual != want {
		t.Fatalf("request sequence = %s, want %s", actual, want)
	}
}


func TestGetSeriesBatchChunksTwentyIDsInOrderAndSharesOneBudget(t *testing.T) {
	ids := make([]string, maxCatalogSeriesBatchTotalIDs)
	for index := range ids {
		ids[index] = fmt.Sprintf("71000000000010%02d", index+1)
	}
	var batches [][]string
	var requests []string
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/register":
			_, _ = w.Write([]byte(`{"device_id_str":"device-fixture-01","install_id_str":"install-fixture-01"}`))
		case "/activate":
			w.WriteHeader(http.StatusNoContent)
		case v103SeriesBatchPath:
			var body struct {
				SeriesIDs string `json:"series_id"`
				Scene     string `json:"dr_scene"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode batch request: %v", err)
			}
			chunk := strings.Split(body.SeriesIDs, ",")
			if len(chunk) == 0 || len(chunk) > maxCatalogSeriesBatchIDs || body.Scene != "player" ||
				r.Method != http.MethodPost || r.Header.Get("x-medusa") == "" || r.Header.Get("x-ss-stub") == "" {
				t.Errorf("unexpected signed batch request: url=%s headers=%v body=%#v", r.URL, r.Header, body)
			}
			batches = append(batches, append([]string(nil), chunk...))
			data := make(map[string]any, len(chunk))
			for _, id := range chunk {
				if id == ids[4] {
					continue // The upstream may omit an unknown/unavailable series.
				}
				data[id] = map[string]any{"video_data": map[string]any{
					"series_id": id, "series_title": "Series " + id, "video_list": []any{},
				}}
			}
			payload, err := json.Marshal(map[string]any{"code": 0, "data": data})
			if err != nil {
				t.Errorf("encode batch response: %v", err)
				return
			}
			_, _ = w.Write(payload)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	protocol := V103CatalogProtocol{
		APIOrigin:   server.URL,
		RandomInt31: func() (int32, error) { return 9, nil },
	}
	client, err := NewClient(Options{
		RoundTripper:             server.Client().Transport,
		ProfileStore:             &memoryProfileStore{},
		Device:                   testDevice(),
		DeviceProtocol:           &fixtureDeviceProtocol{origin: server.URL},
		SeriesProtocol:           protocol,
		Signer:                   NewV103Signer(),
		RequestBudget:            3,
		SeriesBatchRequestBudget: defaultSeriesBatchRequestBudget,
		MaxConcurrentRequests:    1,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	tooMany := append(append([]string(nil), ids...), "7100000000001099")
	if _, err := client.GetSeriesBatch(context.Background(), tooMany); ErrorCodeOf(err) != CodeInvalidArgument {
		t.Fatalf("21 distinct IDs error = %v, want invalid argument", err)
	}
	if len(requests) != 0 {
		t.Fatalf("oversized input performed requests before validation: %v", requests)
	}

	input := append([]string(nil), ids...)
	input = append(input, ids[0], ids[10])
	got, err := client.GetSeriesBatch(context.Background(), input)
	if err != nil {
		t.Fatal(err)
	}
	if len(batches) != 2 {
		t.Fatalf("batch requests = %d, want 2: %#v", len(batches), batches)
	}
	if strings.Join(batches[0], ",") != strings.Join(ids[:10], ",") ||
		strings.Join(batches[1], ",") != strings.Join(ids[10:], ",") {
		t.Fatalf("chunk boundaries/order = %#v", batches)
	}
	if len(got) != len(ids)-1 {
		t.Fatalf("returned %d series, want %d (one upstream omission)", len(got), len(ids)-1)
	}
	outputIndex := 0
	for index, id := range ids {
		if index == 4 {
			continue
		}
		if got[outputIndex].ID != id {
			t.Fatalf("result[%d] ID = %s, want %s", outputIndex, got[outputIndex].ID, id)
		}
		outputIndex++
	}
	wantRequests := "POST /register,GET /activate,POST " + v103SeriesBatchPath + ",POST " + v103SeriesBatchPath
	if actual := strings.Join(requests, ","); actual != wantRequests {
		t.Fatalf("request sequence = %s, want %s", actual, wantRequests)
	}
}

func TestNewClientValidatesSeriesBatchRequestBudget(t *testing.T) {
	for _, budget := range []int{-1, maxSeriesBatchRequestBudget + 1} {
		if client, err := NewClient(Options{SeriesBatchRequestBudget: budget}); ErrorCodeOf(err) != CodeInvalidArgument {
			if client != nil {
				_ = client.Close()
			}
			t.Errorf("SeriesBatchRequestBudget=%d error = %v, want invalid argument", budget, err)
		}
	}
	client, err := NewClient(Options{})
	if err != nil {
		t.Fatal(err)
	}
	if client.seriesBatchRequestBudget != defaultSeriesBatchRequestBudget {
		t.Fatalf("default series batch budget = %d, want %d", client.seriesBatchRequestBudget, defaultSeriesBatchRequestBudget)
	}
	_ = client.Close()
}


func TestV103SeriesBatchDataPreflightCountsUniqueKeysBeforeDecode(t *testing.T) {
	makeBody := func(count int, duplicate bool) []byte {
		var body strings.Builder
		body.WriteString(`{"code":0,"data":{`)
		for index := 0; index < count; index++ {
			if index > 0 {
				body.WriteByte(',')
			}
			id := fmt.Sprintf("71000000000009%02d", index)
			if duplicate {
				id = "7100000000000901"
			}
			encodedID, _ := json.Marshal(id)
			body.Write(encodedID)
			body.WriteString(`:null`)
		}
		body.WriteString("}}")
		return []byte(body.String())
	}
	if err := preflightV103SeriesBatchData(makeBody(maxCatalogSeriesBatchIDs, false)); err != nil {
		t.Fatalf("exact-limit data object rejected: %v", err)
	}
	if err := preflightV103SeriesBatchData(makeBody(maxCatalogSeriesBatchIDs+1, false)); err == nil {
		t.Fatal("over-limit data object was accepted")
	}
	if err := preflightV103SeriesBatchData(makeBody(maxCatalogSeriesBatchIDs+1, true)); err != nil {
		t.Fatalf("duplicate keys counted as distinct IDs: %v", err)
	}
	if err := preflightV103SeriesBatchData([]byte(`{"code":0,"data":{"broken":`)); err == nil {
		t.Fatal("malformed data object was accepted")
	}

	first := makeBody(maxCatalogSeriesBatchIDs, false)
	first = first[:len(first)-2]
	second := []byte(`{"7100000000000910":null}}`)
	splitData := append(append(append([]byte(nil), first...), []byte(`,"data":`)...), second...)
	if err := preflightV103SeriesBatchData(splitData); err == nil {
		t.Fatal("duplicate data members exceeding the aggregate ID limit were accepted")
	}
	duplicateData := []byte(`{"code":0,"data":{"7100000000000901":null},"data":{"7100000000000901":null}}`)
	if err := preflightV103SeriesBatchData(duplicateData); err != nil {
		t.Fatalf("duplicate data member with the same key was rejected: %v", err)
	}
}

func TestV103SeriesBatchPreflightMatchesJSONDuplicateKeyMapSemantics(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{
			name: "repeated row key",
			body: `{"code":0,"data":{"7100000000000901":null,"7100000000000901":null,"7100000000000901":null}}`,
		},
		{
			name: "exact limit with repeated row key",
			body: `{"code":0,"data":{"7100000000000901":null,"7100000000000902":null,"7100000000000903":null,"7100000000000904":null,"7100000000000905":null,"7100000000000906":null,"7100000000000907":null,"7100000000000908":null,"7100000000000909":null,"7100000000000910":null,"7100000000000901":null}}`,
		},
		{
			name: "over limit across repeated data members",
			body: `{"code":0,"data":{"7100000000000901":null,"7100000000000902":null,"7100000000000903":null,"7100000000000904":null,"7100000000000905":null,"7100000000000906":null,"7100000000000907":null,"7100000000000908":null,"7100000000000909":null,"7100000000000910":null},"data":{"7100000000000911":null}}`,
		},
		{
			name: "repeated data member with existing key",
			body: `{"code":0,"data":{"7100000000000901":null},"data":{"7100000000000901":null}}`,
		},
		{
			name: "later null data member resets prior map",
			body: `{"code":0,"data":{"7100000000000901":null,"7100000000000902":null,"7100000000000903":null,"7100000000000904":null,"7100000000000905":null,"7100000000000906":null,"7100000000000907":null,"7100000000000908":null,"7100000000000909":null,"7100000000000910":null,"7100000000000911":null},"data":null}`,
		},
		{
			name: "null data member resets earlier aggregate before next object",
			body: `{"code":0,"data":{"7100000000000901":null,"7100000000000902":null,"7100000000000903":null,"7100000000000904":null,"7100000000000905":null,"7100000000000906":null,"7100000000000907":null,"7100000000000908":null,"7100000000000909":null,"7100000000000910":null,"7100000000000911":null},"data":null,"data":{"7100000000000912":null}}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var decoded struct {
				Data map[string]json.RawMessage `json:"data"`
			}
			if err := json.Unmarshal([]byte(tc.body), &decoded); err != nil {
				t.Fatalf("encoding/json rejected fixture: %v", err)
			}
			wantErr := len(decoded.Data) > maxCatalogSeriesBatchIDs
			err := preflightV103SeriesBatchData([]byte(tc.body))
			if (err != nil) != wantErr {
				t.Fatalf("preflight error = %v, wantErr %t; encoding/json merged %d unique keys", err, wantErr, len(decoded.Data))
			}
		})
	}
}

func TestV103SeriesBatchPreflightBoundsNestedJSONDepth(t *testing.T) {
	makeBody := func(arrayDepth int) []byte {
		nested := strings.Repeat("[", arrayDepth) + "null" + strings.Repeat("]", arrayDepth)
		return []byte(`{"code":0,"data":{"7100000000000901":{"unknown":` + nested + `}}}`)
	}

	// The series-batch row object itself uses depth 1, so this reaches the
	// configured boundary exactly without exceeding it.
	if err := preflightV103SeriesBatchData(makeBody(maxCatalogSeriesBatchJSONDepth - 1)); err != nil {
		t.Fatalf("exact nesting limit rejected: %v", err)
	}
	if err := preflightV103SeriesBatchData(makeBody(maxCatalogSeriesBatchJSONDepth)); err == nil {
		t.Fatal("nested JSON beyond the configured depth limit was accepted")
	}
}
