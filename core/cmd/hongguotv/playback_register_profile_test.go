package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/aston314/hongguo-tv/core/internal/resolverwire"
)

func newPlaybackIdentityRuntime(t *testing.T, device miniReelDevice, seen **http.Request) *nativeProfileRuntime {
	t.Helper()
	r := newProfilePriorityRuntime(t, func() (miniReelDevice, error) { return device, nil })
	const id = "7704857946630409240"
	r.client = &http.Client{Transport: miniReelTestRoundTripper(func(q *http.Request) (*http.Response, error) {
		if seen != nil {
			*seen = q
		}
		if q.Method != http.MethodPost {
			return profileJSONResponse(t, ""), nil
		}
		b, _ := json.Marshal(map[string]any{"code": 0, "data": map[string]any{"1003": map[string]any{id: map[string]any{"video_model": profileModelWithDefinitions(id, 360, 720, 1080)}}}})
		return profileJSONResponse(t, string(b)), nil
	})}
	return r
}

func TestNativeProfileSendsEgdiAndCookie(t *testing.T) {
	const id = "7704857946630409240"
	device := miniReelDevice{deviceID: "1234567890123456789", installID: "2234567890123456789", cdid: "00000000-0000-4000-8000-000000000001", egdi: "AAIbirw4fjz3pTtD-test-egdi", cookie: "install_id=2234567890123456789; ttreq=1$abc"}
	var seen *http.Request
	r := newPlaybackIdentityRuntime(t, device, &seen)
	out, err := r.Resolve(context.Background(), resolverwire.Request{VID: id, ContentType: "1003", CodecMode: "default"})
	if err != nil || len(out) != 3 {
		t.Fatalf("resolve: err=%v options=%d", err, len(out))
	}
	if seen == nil {
		t.Fatal("no profile request observed")
	}
	q := seen.URL.Query()
	if q.Get("klink_egdi") != device.egdi {
		t.Errorf("klink_egdi = %q, want %q", q.Get("klink_egdi"), device.egdi)
	}
	if got := seen.Header.Get("Cookie"); got != device.cookie {
		t.Errorf("Cookie = %q, want %q", got, device.cookie)
	}
	// Registration and playback must present one consistent device fingerprint.
	register := miniReelPlaybackDeviceQuery(&passportDevice{CDID: device.cdid, OpenUDID: "0011223344556677"})
	for _, key := range []string{
		"aid", "app_name", "channel", "device_platform", "os", "ssmix", "version_code", "version_name",
		"manifest_version_code", "update_version_code", "resolution", "dpi", "device_type", "device_brand",
		"language", "os_api", "os_version", "ac",
	} {
		if got, want := q.Get(key), register.Get(key); got != want || want == "" {
			t.Errorf("playback query %s = %q, registration = %q", key, got, want)
		}
	}
	if !strings.Contains(seen.Header.Get("User-Agent"), "com.phoenix.read/74332") {
		t.Errorf("playback UA = %q", seen.Header.Get("User-Agent"))
	}
}

func TestNativeProfileOmitsEmptyEgdiAndCookie(t *testing.T) {
	const id = "7704857946630409240"
	device := miniReelDevice{deviceID: "1234567890123456789", installID: "2234567890123456789", cdid: "00000000-0000-4000-8000-000000000001"}
	var seen *http.Request
	r := newPlaybackIdentityRuntime(t, device, &seen)
	out, err := r.Resolve(context.Background(), resolverwire.Request{VID: id, ContentType: "1003", CodecMode: "default"})
	if err != nil || len(out) != 3 {
		t.Fatalf("resolve: err=%v options=%d", err, len(out))
	}
	if seen == nil {
		t.Fatal("no profile request observed")
	}
	if seen.URL.Query().Has("klink_egdi") {
		t.Errorf("empty egdi leaked into query: %q", seen.URL.RawQuery)
	}
	if got := seen.Header.Get("Cookie"); got != "" {
		t.Errorf("empty cookie leaked: %q", got)
	}
}

func TestMiniReelPlaybackDevicePayloadMatchesProfileDevice(t *testing.T) {
	d, err := newPassportDevice()
	if err != nil {
		t.Fatal(err)
	}
	raw := miniReelPlaybackDevicePayload(d, 1700000000000)
	if strings.Contains(string(raw), "25053RT47C") || strings.Contains(string(raw), "7.3.5.32") {
		t.Fatalf("playback payload leaked account device defaults: %s", raw)
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatal(err)
	}
	header := payload["header"].(map[string]any)
	if header["app_version"] != "7.4.3.32" || header["device_model"] != "23127PN0CC" {
		t.Fatalf("payload header = %#v", header)
	}
}
