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
	if err != nil { t.Fatal(err) }
	leaderCtx, cancelLeader := context.WithCancel(context.Background())
	started, providerCanceled, releaseProvider := make(chan struct{}), make(chan struct{}), make(chan struct{})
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
	type result struct { value playbackIdentity; gen uint64; err error }
	leaderResult := make(chan result, 1)
	go func(){ v,g,e:=cache.get(leaderCtx,false,time.Unix(1,0),refresh); leaderResult<-result{v,g,e} }()
	<-started
	waiterResult := make(chan result,1)
	go func(){ v,g,e:=cache.get(context.Background(),true,time.Unix(1,0),func(context.Context)(playbackIdentity,error){ t.Error("waiter started another refresh"); return playbackIdentity{},nil }); waiterResult<-result{v,g,e} }()
	deadline:=time.Now().Add(time.Second)
	for {
		cache.mu.Lock()
		waiters:=0
		if cache.refresh!=nil { waiters=cache.refresh.waiters }
		cache.mu.Unlock()
		if waiters==2 { break }
		if time.Now().After(deadline) { t.Fatal("healthy waiter did not join refresh") }
		time.Sleep(time.Millisecond)
	}
	cancelLeader()
	if got:=<-leaderResult; !errors.Is(got.err,context.Canceled) { t.Fatalf("leader error=%v, want canceled",got.err) }
	select { case <-providerCanceled: t.Fatal("leader cancellation canceled the shared refresh"); default: }
	close(releaseProvider)
	got:=<-waiterResult
	if got.err!=nil || got.gen!=1 || got.value.DeviceID!="device-shared" || calls.Load()!=1 { t.Fatalf("waiter=%+v calls=%d",got,calls.Load()) }
}

func TestPlaybackIdentityCacheCancelsRefreshWhenAllWaitersLeave(t *testing.T) {
	cache, err := newPlaybackIdentityCache(time.Hour)
	if err != nil { t.Fatal(err) }
	ctx,cancel:=context.WithCancel(context.Background())
	started,canceled:=make(chan struct{}),make(chan struct{})
	done:=make(chan error,1)
	go func(){ _,_,e:=cache.get(ctx,false,time.Unix(1,0),func(refreshCtx context.Context)(playbackIdentity,error){ close(started); <-refreshCtx.Done(); close(canceled); return playbackIdentity{},refreshCtx.Err() }); done<-e }()
	<-started
	cancel()
	select { case <-canceled: case <-time.After(time.Second): t.Fatal("last waiter did not cancel provider") }
	if err:=<-done; !errors.Is(err,context.Canceled) { t.Fatalf("get err=%v",err) }
}

func TestPlaybackIdentityCacheRetriesAfterLeaderRequestBudgetExhaustion(t *testing.T) {
	cache, err := newPlaybackIdentityCache(time.Hour)
	if err != nil { t.Fatal(err) }
	var calls atomic.Int32
	got,gen,err:=cache.get(context.Background(),false,time.Unix(10,0),func(context.Context)(playbackIdentity,error){
		if calls.Add(1)==1 { return playbackIdentity{},newCoreError(CodeRequestBudgetExceeded,"test",errRequestBudgetExceeded) }
		return testPlaybackIdentity("recovered"),nil
	})
	if err!=nil || gen!=1 || got.DeviceID!="device-recovered" || calls.Load()!=2 { t.Fatalf("result=(%+v,%d,%v), calls=%d",got,gen,err,calls.Load()) }
}

func TestV103ParseFallbackResponseRejectsOuterBusinessError(t *testing.T) {
	body:=[]byte(`{"code":103001,"data":{"video_model":{"video_id":"7200000000000101","video_duration":30,"video_list":[{"main_url":"https://media.invalid/stream.mp4","codec":"h264"}]}}}`)
	_,err:=(V103PlaybackProtocol{}).ParseFallbackResponse(PlaybackRouteLegacy,http.StatusOK,body,"7200000000000101")
	if err==nil { t.Fatal("nested playback model overrode outer service error") }
}

func TestV103PlaybackRawItemsPreflightsMapSize(t *testing.T) {
	var body strings.Builder
	body.WriteByte('{')
	for i:=0;i<v103PlaybackMaxRepresentations+1;i++ { if i>0 {body.WriteByte(',')}; fmt.Fprintf(&body,`"quality-%02d":{"main_url":"https://media.invalid/%02d.mp4"}`,i,i) }
	body.WriteByte('}')
	if _,err:=v103PlaybackRawItems([]byte(body.String()),""); err==nil { t.Fatal("oversized video map accepted") }
	if err:=preflightV103PlaybackMapItems([]byte(`{"360p":{},"720p":{}}`)); err!=nil { t.Fatalf("valid video map rejected: %v",err) }
}
