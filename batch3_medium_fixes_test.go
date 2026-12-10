package core

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestPlaybackIdentityCacheLeaderCancellationDoesNotCancelHealthyWaiter(t *testing.T) {
	cache, err := newPlaybackIdentityCache(time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	leaderCtx, cancelLeader := context.WithCancel(context.Background())
	started := make(chan struct{})
	providerCanceled := make(chan struct{})
	releaseProvider := make(chan struct{})
	var calls atomic.Int32
	refresh := func(ctx context.Context) (playbackIdentity, error) {
		calls.Add(1)
		close(started)
		select {
		case <-releaseProvider:
			return testPlaybackIdentity("shared"), nil
		case <-ctx.Done():
			close(providerCanceled)
			return playbackIdentity{}, ctx.Err()
		}
	}
	type result struct {
		value playbackIdentity
		gen   uint64
		err   error
	}
	leaderResult := make(chan result, 1)
	go func() {
		v, g, e := cache.get(leaderCtx, false, time.Unix(1, 0), refresh)
		leaderResult <- result{v, g, e}
	}()
	<-started

	waiterResult := make(chan result, 1)
	go func() {
		v, g, e := cache.get(context.Background(), true, time.Unix(1, 0), func(context.Context) (playbackIdentity, error) {
			t.Error("waiter started another refresh")
			return playbackIdentity{}, nil
		})
		waiterResult <- result{v, g, e}
	}()
	deadline := time.Now().Add(time.Second)
	for {
		cache.mu.Lock()
		waiters := 0
		if cache.refresh != nil {
			waiters = cache.refresh.waiters
		}
		cache.mu.Unlock()
		if waiters == 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("healthy waiter did not join refresh")
		}
		time.Sleep(time.Millisecond)
	}

	cancelLeader()
	if got := <-leaderResult; !errors.Is(got.err, context.Canceled) {
		t.Fatalf("leader error=%v, want canceled", got.err)
	}
	select {
	case <-providerCanceled:
		t.Fatal("leader cancellation canceled the shared refresh")
	default:
	}
	close(releaseProvider)
	got := <-waiterResult
	if got.err != nil || got.gen != 1 || got.value.DeviceID != "device-shared" || calls.Load() != 1 {
		t.Fatalf("waiter=%+v calls=%d", got, calls.Load())
	}
}

func TestPlaybackIdentityCacheCancelsRefreshWhenAllWaitersLeave(t *testing.T) {
	cache, err := newPlaybackIdentityCache(time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	started := make(chan struct{})
	canceled := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		_, _, err := cache.get(ctx, false, time.Unix(1, 0), func(refreshCtx context.Context) (playbackIdentity, error) {
			close(started)
			<-refreshCtx.Done()
			close(canceled)
			return playbackIdentity{}, refreshCtx.Err()
		})
		done <- err
	}()
	<-started
	cancel()
	select {
	case <-canceled:
	case <-time.After(time.Second):
		t.Fatal("last waiter did not cancel provider")
	}
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("get err=%v", err)
	}
}

func TestPlaybackIdentityCacheRetriesAfterLeaderRequestBudgetExhaustion(t *testing.T) {
	cache, err := newPlaybackIdentityCache(time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	started := make(chan struct{})
	failLeader := make(chan struct{})
	var calls atomic.Int32
	leaderResult := make(chan error, 1)
	go func() {
		_, _, err := cache.get(context.Background(), false, time.Unix(10, 0), func(context.Context) (playbackIdentity, error) {
			calls.Add(1)
			close(started)
			<-failLeader
			return playbackIdentity{}, newCoreError(CodeRequestBudgetExceeded, "leader", errRequestBudgetExceeded)
		})
		leaderResult <- err
	}()
	<-started

	type result struct {
		value playbackIdentity
		gen   uint64
		err   error
	}
	waiterResult := make(chan result, 1)
	go func() {
		value, gen, err := cache.get(context.Background(), true, time.Unix(10, 0), func(context.Context) (playbackIdentity, error) {
			calls.Add(1)
			return testPlaybackIdentity("recovered"), nil
		})
		waiterResult <- result{value, gen, err}
	}()
	deadline := time.Now().Add(time.Second)
	for {
		cache.mu.Lock()
		waiters := 0
		if cache.refresh != nil {
			waiters = cache.refresh.waiters
		}
		cache.mu.Unlock()
		if waiters == 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("healthy waiter did not join budget-limited leader")
		}
		time.Sleep(time.Millisecond)
	}

	close(failLeader)
	if err := <-leaderResult; ErrorCodeOf(err) != CodeRequestBudgetExceeded {
		t.Fatalf("leader error=%v, want request_budget_exceeded", err)
	}
	got := <-waiterResult
	if got.err != nil || got.gen != 1 || got.value.DeviceID != "device-recovered" || calls.Load() != 2 {
		t.Fatalf("waiter result=(%+v,%d,%v), refresh calls=%d", got.value, got.gen, got.err, calls.Load())
	}
}

func TestV103ParseFallbackResponseRejectsOuterBusinessError(t *testing.T) {
	body := []byte(`{"code":103001,"data":{"video_model":{"video_id":"7200000000000101","video_duration":30,"video_list":[{"main_url":"https://media.invalid/stream.mp4","codec":"h264"}]}}}`)
	_, err := (V103PlaybackProtocol{}).ParseFallbackResponse(PlaybackRouteLegacy, http.StatusOK, body, "7200000000000101")
	if err == nil {
		t.Fatal("nested playback model overrode outer service error")
	}
}

func TestV103PlaybackRawItemsPreflightsMapSize(t *testing.T) {
	var body strings.Builder
	body.WriteByte('{')
	for i := 0; i < v103PlaybackMaxRepresentations+1; i++ {
		if i > 0 {
			body.WriteByte(',')
		}
		fmt.Fprintf(&body, `"quality-%02d":{"main_url":"https://media.invalid/%02d.mp4"}`, i, i)
	}
	body.WriteByte('}')
	if _, err := v103PlaybackRawItems([]byte(body.String()), ""); err == nil {
		t.Fatal("oversized video map accepted")
	}
	if err := preflightV103PlaybackMapItems([]byte(`{"360p":{},"720p":{}}`)); err != nil {
		t.Fatalf("valid video map rejected: %v", err)
	}
}

func TestV103SeriesBatchPreflightMatchesCaseInsensitiveFieldNames(t *testing.T) {
	var body strings.Builder
	body.WriteString(`{"CoDe":0,"DaTa":{`)
	for i := 0; i < maxCatalogSeriesBatchIDs+1; i++ {
		if i > 0 {
			body.WriteByte(',')
		}
		fmt.Fprintf(&body, `"%d":{}`, 7100000000000100+i)
	}
	body.WriteString(`}}`)
	if err := preflightV103SeriesBatchData([]byte(body.String())); err == nil {
		t.Fatal("case-variant data key bypassed series-batch preflight")
	}
}

func TestV103DiscoverPreflightCountsCellVideoDetailCards(t *testing.T) {
	var body strings.Builder
	body.WriteByte('[')
	for cell := 0; cell < maxV103DiscoverAggregateEntries/maxCatalogAuxiliaryItems+1; cell++ {
		if cell > 0 {
			body.WriteByte(',')
		}
		body.WriteString(`{"video_detail":{"video_detail_list":[`)
		for card := 0; card < maxCatalogAuxiliaryItems; card++ {
			if card > 0 {
				body.WriteByte(',')
			}
			body.WriteString(`{}`)
		}
		body.WriteString(`]}}`)
	}
	body.WriteByte(']')
	if err := preflightV103DiscoverCellsDepth([]byte(body.String()), 0, new(int), new(int)); err == nil {
		t.Fatal("aggregate cell-level video_detail cards bypassed discover preflight")
	}
}

func TestV103CatalogParsersHandleMultilineDisplayText(t *testing.T) {
	got, err := parseV103SeriesSubtitles([]string{"first\nsecond", " third\tline "})
	if err != nil || strings.Join(got, "|") != "first second|third line" {
		t.Fatalf("subtitles=%q err=%v", got, err)
	}
	if got := normalizeV103DisplayText("first\nsecond\tline"); got != "first second line" {
		t.Fatalf("normalized display text=%q", got)
	}
}

func TestShortRankInheritsSessionWhenContinuationOmitsIt(t *testing.T) {
	if got := shortRankContinuationSession("previous-session", ""); got != "previous-session" {
		t.Fatalf("inherited session=%q", got)
	}
	if got := shortRankContinuationSession("previous-session", "new-session"); got != "new-session" {
		t.Fatalf("updated session=%q", got)
	}
}

func TestDanmakuParserSkipsInvalidTextRows(t *testing.T) {
	raw := []byte(`{"code":0,"data":{"data_list":[
		{"comment":{"comment_id":"9100000000000001","common":{"content":{"text":"line1\nline2"}},"expand":{"offset_time":120}}},
		{"comment":{"comment_id":"9100000000000003","common":{"content":{"text":"bad\u0000ctrl"}},"expand":{"offset_time":180}}},
		{"comment":{"comment_id":"9100000000000002","common":{"content":{"text":"clean row"}},"expand":{"offset_time":250}}}
	]}}`)
	window, err := (V103CatalogProtocol{}).parseDanmakuResponse(http.StatusOK, raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(window.Items) != 2 || window.Items[0].Text != "line1 line2" || window.Items[1].Text != "clean row" {
		t.Fatalf("items=%+v", window.Items)
	}
}

func TestM5CatalogMissingShowTypeAndMultilineDescriptions(t *testing.T) {
	seasonsBody := []byte(`{"code":0,"data":[{"cell_name":"banner"},{"show_type":547,"video_data":[{"series_id":"7100000000000801","title":"Season 1","season_index":1}]}]}`)
	seasons, err := (V103CatalogProtocol{}).ParseSeriesSeasonsResponse(http.StatusOK, seasonsBody)
	if err != nil || len(seasons) != 1 {
		t.Fatalf("missing show_type in unrelated cell broke seasons: seasons=%#v err=%v", seasons, err)
	}
	nrPage := CatalogNewReleasesPage{Date: "20261204", Items: []CatalogNewRelease{{SeriesID: "7100000000000901", Title: "Drama", Description: "line1\nline2"}}}
	if err := validateCatalogNewReleasesPage(&nrPage); err != nil || nrPage.Items[0].Description != "line1 line2" {
		t.Fatalf("multiline new-release description failed: %+v err=%v", nrPage, err)
	}
	catPage := CatalogCategoryLandingPage{CategoryID: "68", Description: "line1\r\nline2"}
	if err := validateCatalogCategoryLandingPage(&catPage); err != nil || catPage.Description != "line1 line2" {
		t.Fatalf("multiline category description failed: %+v err=%v", catPage, err)
	}
}

func TestV103DiscoverCellVideoDetailAcceptsSingleObject(t *testing.T) {
	body := []byte(`[{"video_detail":{"video_detail_list":{"series_id":"7100000000001001","series_title":"Single object"}}}]`)
	var items []CatalogItem
	if err := v103ParseDiscoverCells(body, &items); err != nil {
		t.Fatalf("single-object video_detail_list was rejected: %v", err)
	}
	if len(items) != 1 || items[0].ID != "7100000000001001" || items[0].Title != "Single object" {
		t.Fatalf("unexpected discover items: %+v", items)
	}
}
