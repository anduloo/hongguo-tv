package main

import (
	"net/url"
	"strconv"
)

// Shared fingerprint for the anonymous Android 14 playback device. The
// registration, activation and video-model protocols only differ in app
// version fields; device identity stays identical so upstream sees one device.
const (
	miniReelPlaybackChannel           = "xiaomi_8662_64"
	miniReelPlaybackDeviceBrand       = "Xiaomi"
	miniReelPlaybackDeviceModel       = "23127PN0CC"
	miniReelPlaybackOSVersion         = "14"
	miniReelPlaybackOSAPI             = 34
	miniReelPlaybackDPI               = 460
	miniReelPlaybackResolution        = "1200*2670"
	miniReelPlaybackPayloadResolution = "2670x1200"
	miniReelPlaybackDisplayName       = "红果免费短剧"
	miniReelPlaybackBuild             = "UKQ1.230804.001"
	miniReelPlaybackUserAgentSuffix   = "Linux; U; Android " + miniReelPlaybackOSVersion + "; zh_CN; " + miniReelPlaybackDeviceModel + "; Build/" + miniReelPlaybackBuild + "; Cronet/TTNetVersion:8d40f833 2026-03-03 QuicVersion:21ac1950 2025-11-18"
)

func miniReelPlaybackUserAgent(versionCode string) string {
	return "com.phoenix.read/" + versionCode + " (" + miniReelPlaybackUserAgentSuffix + ")"
}

// miniReelDeviceQuery returns the fingerprint parameters common to the
// registration, activation and video-model queries.
func miniReelDeviceQuery(versionCode, versionName string) url.Values {
	return url.Values{
		"aid": {"8662"}, "app_name": {"novelread"}, "channel": {miniReelPlaybackChannel},
		"device_platform": {"android"}, "device_type": {miniReelPlaybackDeviceModel},
		"device_brand": {miniReelPlaybackDeviceBrand}, "os": {"android"},
		"os_api": {strconv.Itoa(miniReelPlaybackOSAPI)}, "os_version": {miniReelPlaybackOSVersion},
		"dpi": {strconv.Itoa(miniReelPlaybackDPI)}, "resolution": {miniReelPlaybackResolution},
		"version_code": {versionCode}, "version_name": {versionName},
		"manifest_version_code": {versionCode}, "update_version_code": {versionCode},
	}
}

// miniReelDevicePayloadFields returns the header fields common to every
// anonymous playback payload.
func miniReelDevicePayloadFields(versionCode int, versionName string) map[string]any {
	return map[string]any{
		"display_name": miniReelPlaybackDisplayName,
		"app_version":  versionName, "version_code": versionCode,
		"manifest_version_code": versionCode, "update_version_code": versionCode,
		"channel":      miniReelPlaybackChannel,
		"device_brand": miniReelPlaybackDeviceBrand, "device_manufacturer": miniReelPlaybackDeviceBrand,
		"device_model": miniReelPlaybackDeviceModel,
		"os_api":       miniReelPlaybackOSAPI, "os_version": miniReelPlaybackOSVersion,
		"density_dpi": miniReelPlaybackDPI, "resolution": miniReelPlaybackPayloadResolution,
	}
}
