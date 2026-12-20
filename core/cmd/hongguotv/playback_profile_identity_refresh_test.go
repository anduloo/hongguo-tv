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

// A single rotation is not enough for real viewing: upstream can reject the
// replacement identity after the next episode too, well inside the shared
// 10-minute refresh cooldown.
func TestNativeProfileRotatesIdentityAgainWithinCooldown(t *testing.T) {
	loaded, e := loadNativeProfile(context.Background(), playbackprofile.Builtin(), playbackprofile.Version)
	if e != nil {
		t.Fatal(e)
	}
	r := loaded.(*nativeProfileRuntime)
	defer r.Close(context.Background())
	var regs atomic.Int32
	r.identity = newMiniReelPlaybackDeviceCache(func() (miniReelDevice, error) {
		n := regs.Add(1)
		ids := []string{"", "111", "222", "333"}
		if int(n) >= len(ids) {
			t.Fatalf("unexpected registration %d", n)
		}
		return miniReelRecoveryDevice(ids[n]), nil
	})
	const id = "7704857946630409240"
	successBody, _ := json.Marshal(map[string]any{"code": 0, "data": map[string]any{"video_model_data": map[string]any{id: map[string]any{"video_model": codecFallbackModel("h265", id, 90)}}}})
	var device222Calls atomic.Int32
	r.client = &http.Client{Transport: miniReelTestRoundTripper(func(q *http.Request) (*http.Response, error) {
		switch q.URL.Query().Get("device_id") {
		case "111":
			return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(""))}, nil
		case "222":
			// Each Resolve tries the two profile hosts once with that identity.
			if device222Calls.Add(1) == 1 {
				return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(string(successBody)))}, nil
			}
			return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(""))}, nil
		default:
			return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(string(successBody)))}, nil
		}
	})}
	for i := 0; i < 2; i++ {
		out, err := r.Resolve(context.Background(), resolverwire.Request{VID: id, ContentType: "1003", CodecMode: "default"})
		if err != nil || len(out) == 0 {
			t.Fatalf("resolve %d failed: regs=%d err=%v out=%d", i+1, regs.Load(), err, len(out))
		}
	}
	if got := regs.Load(); got != 3 {
		t.Fatalf("expected 3 registrations across two rotations, got %d", got)
	}
}

func TestNativeProfileRotatesIdentityOnThrottledEmpty(t *testing.T) {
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
		if q.URL.Query().Get("device_id") == "111" {
			return &http.Response{StatusCode: 200, Header: http.Header{"Retry-After": []string{"5"}}, Body: io.NopCloser(strings.NewReader(""))}, nil
		}
		model := codecFallbackModel("h265", id, 90)
		b, _ := json.Marshal(map[string]any{"code": 0, "data": map[string]any{"video_model_data": map[string]any{id: map[string]any{"video_model": model}}}})
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(string(b)))}, nil
	})}
	out, err := r.Resolve(context.Background(), resolverwire.Request{VID: id, ContentType: "1003", CodecMode: "default"})
	if err != nil || len(out) == 0 {
		t.Fatalf("throttle rotation failed: regs=%d err=%v out=%d", regs.Load(), err, len(out))
	}
	if regs.Load() != 2 {
		t.Fatalf("expected 2 registrations, got %d", regs.Load())
	}
}
