package main

// The single-episode protocol is deliberately isolated from account requests,
// video_tab's reusable identity and the legacy POST's profile.
import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const miniReelSinglePath = "/novel/player/video_model/v1/"
const miniReelSingleEndpoint = "https://api5-normal-sinfonlinea.fqnovel.com" + miniReelSinglePath
const miniReelSingleDeviceBase = "https://log5-applog-lq.fqnovel.com"
const miniReelSingleUA = "com.phoenix.read/73932 (" + miniReelPlaybackUserAgentSuffix + ")"

func miniReelSingleDeviceQuery(d miniReelDevice) url.Values {
	q := miniReelDeviceQuery("73932", "7.3.9.32")
	q.Set("iid", d.installID)
	q.Set("device_id", d.deviceID)
	q.Set("cdid", d.cdid)
	q.Set("openudid", d.openUDID)
	q.Set("host_abi", "arm64-v8a")
	q.Set("dragon_device_type", "phone")
	q.Set("pv_player", "73932")
	q.Set("compliance_status", "0")
	q.Set("need_personal_recommend", "1")
	q.Set("player_so_load", "1")
	q.Set("is_android_pad_screen", "0")
	return q
}

func miniReelSingleDevicePayload(d *passportDevice, stamp int64) []byte {
	var p map[string]any
	_ = json.Unmarshal(d.payload(stamp), &p)
	h := p["header"].(map[string]any)
	for k, v := range miniReelDevicePayloadFields(73932, "7.3.9.32") {
		h[k] = v
	}
	h["app_version_minor"] = "7.3.9.32"
	h["device_id"] = "0"
	h["install_id"] = "0"
	h["req_id"] = d.ClientUDID
	h["oaid"] = map[string]any{"req_id": d.CDID, "hw_id_version_code": "0", "take_ms": "6", "is_track_limited": "false", "query_times": "1", "id": d.CDID, "time": strconv.FormatInt(stamp-200, 10)}
	b, _ := json.Marshal(p)
	return b
}

func registerMiniReelSingleDevice(ctx context.Context) (miniReelDevice, error) {
	return registerMiniReelSingleDeviceAt(ctx, miniReelSingleDeviceBase, nil)
}
func registerMiniReelSingleDeviceAt(ctx context.Context, base string, httpClient *http.Client) (miniReelDevice, error) {
	if err := ctx.Err(); err != nil {
		return miniReelDevice{}, err
	}
	d, err := newPassportDevice()
	if err != nil {
		return miniReelDevice{}, err
	}
	c := newPassportClient(accountSession{Device: d, Cookies: map[string]string{}})
	c.deviceBase = base
	if httpClient != nil {
		c.http = httpClient
	}
	ctx, cancel := context.WithTimeout(ctx, miniReelDeviceTimeout)
	defer cancel()
	if err = c.registerDeviceProfile(ctx, true); err != nil {
		return miniReelDevice{}, err
	}
	return miniReelDevice{deviceID: c.session.DeviceID, installID: c.session.InstallID, cdid: d.CDID, openUDID: d.OpenUDID, cookie: miniReelPlaybackCookieHeader(c.session.Cookies)}, nil
}

func miniReelSingleOptions(ctx context.Context, vid, endpoint, codecMode string, device miniReelDevice, client *http.Client) (options []miniReelOption, err error) {
	started := time.Now()
	diagnostic := playbackPreparationDiagnostic{Code: "VIDEO_MODEL_SIGN", Stage: "video_model"}
	defer func() { err = finishPlaybackPreparation(err, diagnostic, started) }()
	body, _ := json.Marshal(map[string]any{"video_id": vid, "biz_param": map[string]any{"video_id_type": 0, "need_all_video_definition": true, "video_platform": 3}})
	stamp := time.Now().UnixMilli()
	q := miniReelSingleDeviceQuery(device)
	query, headers, err := miniReelSignPlaybackRequest(q, body, stamp, device.deviceID)
	if err != nil {
		return nil, errors.New("single playback signing failed")
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint+"?"+query, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	request.Header = headers
	request.Header.Set("User-Agent", miniReelSingleUA)
	request.Header.Set("Content-Type", "application/json; charset=UTF-8")
	request.Header.Set("Accept", "application/json; charset=utf-8,application/x-protobuf")
	request.Header.Set("Passport-Sdk-Version", "50561")
	request.Header.Set("X-Vc-Bdturing-Sdk-Version", "3.7.2.cn")
	request.Header.Set("X-Tt-Request-Tag", "t=0;n=0")
	request.Header.Set("X-SS-DP", "8662")
	request.Header.Set("Lc", "101")
	request.Header.Set("Cookie", device.cookie)
	nonce, _ := protocolRandom()
	request.Header.Set("X-Reading-Request", fmt.Sprintf("%d-%d", stamp, nonce&0x7fffffff))
	diagnostic.Code = "VIDEO_MODEL_TRANSPORT"
	response, err := miniReelNoRedirectClient(client, 8*time.Second).Do(request)
	if err != nil {
		var e *url.Error
		if errors.As(err, &e) {
			return nil, e.Err
		}
		return nil, err
	}
	defer response.Body.Close()
	diagnostic.HTTPStatus = &response.StatusCode
	diagnostic.Code = "VIDEO_MODEL_HTTP"
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, fmt.Errorf("single playback HTTP %d", response.StatusCode)
	}
	diagnostic.Code = "VIDEO_MODEL_READ"
	data, err := miniReelReadLimited(response.Body, miniReelMaxJSONBytes)
	if err != nil {
		return nil, err
	}
	n := len(data)
	diagnostic.ResponseBytes = &n
	diagnostic.Code = "VIDEO_MODEL_EMPTY"
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, errMiniReelVideoModelEmpty
	}
	diagnostic.Code = "VIDEO_MODEL_JSON"
	var envelope map[string]any
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if decoder.Decode(&envelope) != nil || envelope == nil {
		return nil, errors.New("single playback response is invalid JSON")
	}
	return miniReelOptionsFromEnvelope(ctx, vid, envelope, client, codecMode, &diagnostic)
}
