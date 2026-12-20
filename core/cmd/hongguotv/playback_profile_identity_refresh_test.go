package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/aston314/hongguo-tv/core/internal/playbackprofile"
	"github.com/aston314/hongguo-tv/core/internal/resolverwire"
)

func TestNativeProfileRefreshesIdentityOnEmpty(t *testing.T) {
	loaded, e := loadNativeProfile(context.Background(), playbackprofile.Builtin(), playbackprofile.Version)
	if e != nil {
		t.Fatal(e)
	}
	r := loaded.(*nativeProfileRuntime)
	defer r.Close(context.Background())
	var regs atomic.Int32
	r.identity = newMiniReelPlaybackDeviceCache(func() (miniReelDevice, error) {
		if regs.Add(1) == 1 {
			return miniReelRecoveryDevice("111"), nil
		}
		return miniReelRecoveryDevice("222"), nil
	})
	const id = "7704857946630409240"
	r.client = &http.Client{Transport: miniReelTestRoundTripper(func(q *http.Request) (*http.Response, error) {
		d := q.URL.Query().Get("device_id")
		if d == "111" {
			return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(""))}, nil
		}
		model := codecFallbackModel("h265", id, 90)
		b, _ := json.Marshal(map[string]any{"code": 0, "data": map[string]any{"video_model_data": map[string]any{id: map[string]any{"video_model": model}}}})
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(string(b)))}, nil
	})}
	out, err := r.Resolve(context.Background(), resolverwire.Request{VID: id, ContentType: "1003", CodecMode: "default"})
	if err != nil || len(out) == 0 {
		t.Fatalf("refresh failed: regs=%d err=%v out=%d", regs.Load(), err, len(out))
	}
	if regs.Load() != 2 {
		t.Fatalf("expected 2 registrations, got %d", regs.Load())
	}
}
