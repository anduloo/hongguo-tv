package main

import (
	"encoding/json"
	"net/url"
)

// Anonymous playback registration presents the same device, app version and
// channel as the V5 profile requests that follow it. The account passport
// defaults (Redmi 25053RT47C / 7.3.5.32) remain untouched for logged-in flows.
const miniReelPlaybackRegisterUA = "com.phoenix.read/74332 (" + miniReelPlaybackUserAgentSuffix + ")"

func miniReelPlaybackDeviceQuery(d *passportDevice) url.Values {
	q := miniReelDeviceQuery("74332", "7.4.3.32")
	q.Set("ac", "wifi")
	q.Set("language", "zh")
	q.Set("ssmix", "a")
	q.Set("cdid", d.CDID)
	q.Set("openudid", d.OpenUDID)
	return q
}

func miniReelPlaybackDevicePayload(d *passportDevice, stamp int64) []byte {
	var p map[string]any
	_ = json.Unmarshal(d.payload(stamp), &p)
	h, ok := p["header"].(map[string]any)
	if !ok {
		return d.payload(stamp)
	}
	for k, v := range miniReelDevicePayloadFields(74332, "7.4.3.32") {
		h[k] = v
	}
	b, _ := json.Marshal(p)
	return b
}
