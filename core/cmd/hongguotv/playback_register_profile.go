package main

import (
	"encoding/json"
	"net/url"
)

// Anonymous playback registration presents the same device, app version and
// channel as the V5 profile requests that follow it. The account passport
// defaults (Redmi 25053RT47C / 7.3.5.32) remain untouched for logged-in flows.
const miniReelPlaybackRegisterUA = "com.phoenix.read/74332 (Linux; U; Android 14; zh_CN; 23127PN0CC; Build/UKQ1.230804.001; Cronet/TTNetVersion:8d40f833 2026-03-03 QuicVersion:21ac1950 2025-11-18)"

func miniReelPlaybackDeviceQuery(d *passportDevice) url.Values {
	return url.Values{
		"ac": {"wifi"}, "aid": {"8662"}, "app_name": {"novelread"}, "channel": {"xiaomi_8662_64"},
		"device_brand": {"Xiaomi"}, "device_platform": {"android"}, "device_type": {"23127PN0CC"},
		"dpi": {"460"}, "language": {"zh"}, "manifest_version_code": {"74332"}, "os": {"android"},
		"os_api": {"34"}, "os_version": {"14"}, "resolution": {"1200*2670"}, "ssmix": {"a"},
		"update_version_code": {"74332"}, "version_code": {"74332"}, "version_name": {"7.4.3.32"},
		"cdid": {d.CDID}, "openudid": {d.OpenUDID},
	}
}

func miniReelPlaybackDevicePayload(d *passportDevice, stamp int64) []byte {
	var p map[string]any
	_ = json.Unmarshal(d.payload(stamp), &p)
	h, ok := p["header"].(map[string]any)
	if !ok {
		return d.payload(stamp)
	}
	for k, v := range map[string]any{
		"display_name": "红果免费短剧", "app_version": "7.4.3.32", "version_code": 74332,
		"manifest_version_code": 74332, "update_version_code": 74332, "channel": "xiaomi_8662_64",
		"device_brand": "Xiaomi", "device_manufacturer": "Xiaomi", "device_model": "23127PN0CC",
		"os_api": 34, "os_version": "14", "density_dpi": 460, "resolution": "2670x1200",
	} {
		h[k] = v
	}
	b, _ := json.Marshal(p)
	return b
}
