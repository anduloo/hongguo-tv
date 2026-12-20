package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/aston314/hongguo-tv/core/internal/playbackprofile"
	"github.com/aston314/hongguo-tv/core/internal/resolverwire"
)

func profileModelWithDefinitions(id string, heights ...int) map[string]any {
	rows := make([]any, 0, len(heights))
	for _, height := range heights {
		rows = append(rows, map[string]any{
			"codec_type": "h265",
			"main_url":   fmt.Sprintf("https://media.example.test/%s-%d.mp4", id, height),
			"vheight":    height,
		})
	}
	return map[string]any{"video_id": id, "video_duration": 90, "video_list": rows}
}

func newProfilePriorityRuntime(t *testing.T, register func() (miniReelDevice, error)) *nativeProfileRuntime {
	t.Helper()
	loaded, err := loadNativeProfile(context.Background(), playbackprofile.Builtin(), playbackprofile.Version)
	if err != nil {
		t.Fatal(err)
	}
	r := loaded.(*nativeProfileRuntime)
	t.Cleanup(func() { r.Close(context.Background()) })
	if register != nil {
		r.identity = newMiniReelPlaybackDeviceCache(register)
	}
	return r
}

func profileJSONResponse(t *testing.T, body string) *http.Response {
	t.Helper()
	return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body))}
}

func TestNativeProfilePrefersCompleteModelOverDegradedTab(t *testing.T) {
	const id = "7704857946630409240"
	r := newProfilePriorityRuntime(t, func() (miniReelDevice, error) { return miniReelRecoveryDevice("profile"), nil })
	var gets, posts atomic.Int32
	r.client = &http.Client{Transport: miniReelTestRoundTripper(func(q *http.Request) (*http.Response, error) {
		if q.Method == "GET" {
			gets.Add(1)
			b, _ := json.Marshal(map[string]any{"code": 0, "data": map[string]any{"video_model_data": map[string]any{id: map[string]any{"video_model": profileModelWithDefinitions(id, 1080)}}}})
			return profileJSONResponse(t, string(b)), nil
		}
		posts.Add(1)
		b, _ := json.Marshal(map[string]any{"code": 0, "data": map[string]any{"1003": map[string]any{id: map[string]any{"video_model": profileModelWithDefinitions(id, 360, 480, 540, 720, 1080)}}}})
		return profileJSONResponse(t, string(b)), nil
	})}
	out, err := r.Resolve(context.Background(), resolverwire.Request{VID: id, ContentType: "1003", CodecMode: "default"})
	if err != nil || len(out) != 5 {
		t.Fatalf("expected complete model definitions: err=%v options=%d", err, len(out))
	}
	if posts.Load() != 1 || gets.Load() != 0 {
		t.Fatalf("expected model first without tab request: posts=%d gets=%d", posts.Load(), gets.Load())
	}
}

func TestNativeProfileFallsBackToTabWhenModelEmpty(t *testing.T) {
	const id = "7704857946630409240"
	var registrations, gets atomic.Int32
	r := newProfilePriorityRuntime(t, func() (miniReelDevice, error) {
		registrations.Add(1)
		return miniReelRecoveryDevice("profile"), nil
	})
	r.client = &http.Client{Transport: miniReelTestRoundTripper(func(q *http.Request) (*http.Response, error) {
		if q.Method == "GET" {
			gets.Add(1)
			b, _ := json.Marshal(map[string]any{"code": 0, "data": map[string]any{"video_model_data": map[string]any{id: map[string]any{"video_model": profileModelWithDefinitions(id, 1080)}}}})
			return profileJSONResponse(t, string(b)), nil
		}
		return profileJSONResponse(t, ""), nil
	})}
	out, err := r.Resolve(context.Background(), resolverwire.Request{VID: id, ContentType: "1003", CodecMode: "default"})
	if err != nil || len(out) != 1 {
		t.Fatalf("tab fallback failed: err=%v options=%d", err, len(out))
	}
	if registrations.Load() != 1 || gets.Load() == 0 {
		t.Fatalf("unexpected fallback behavior: registrations=%d gets=%d", registrations.Load(), gets.Load())
	}
}

func TestNativeProfileRotatesModelHostOnHostFailure(t *testing.T) {
	const id = "7704857946630409240"
	r := newProfilePriorityRuntime(t, func() (miniReelDevice, error) { return miniReelRecoveryDevice("profile"), nil })
	var posts, gets atomic.Int32
	r.client = &http.Client{Transport: miniReelTestRoundTripper(func(q *http.Request) (*http.Response, error) {
		if q.Method == "GET" {
			gets.Add(1)
			return nil, fmt.Errorf("tab should not be requested")
		}
		posts.Add(1)
		if q.URL.Host == "api5-normal-sinfonlineb.fqnovel.com" {
			return &http.Response{StatusCode: 500, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(""))}, nil
		}
		b, _ := json.Marshal(map[string]any{"code": 0, "data": map[string]any{"1003": map[string]any{id: map[string]any{"video_model": profileModelWithDefinitions(id, 1080)}}}})
		return profileJSONResponse(t, string(b)), nil
	})}
	out, err := r.Resolve(context.Background(), resolverwire.Request{VID: id, ContentType: "1003", CodecMode: "default"})
	if err != nil || len(out) != 1 {
		t.Fatalf("alternate host failed: err=%v options=%d", err, len(out))
	}
	if posts.Load() != 2 || gets.Load() != 0 {
		t.Fatalf("expected host failover without tab: posts=%d gets=%d", posts.Load(), gets.Load())
	}
}
