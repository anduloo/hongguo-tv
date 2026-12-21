package rocks.aston.hongguotv;

import android.content.Context;
import android.content.SharedPreferences;
import android.webkit.JavascriptInterface;
import java.util.Locale;

/** Local UI and playback settings survive restarts even when the core port changes. */
final class PlaybackPreferences {
    private final SharedPreferences preferences;

    PlaybackPreferences(Context context) {
        preferences = context.getSharedPreferences("playback", Context.MODE_PRIVATE);
    }

    @JavascriptInterface
    public String read() { return preferences.getString("settings", "{}"); }

    @JavascriptInterface
    public void write(String value) {
        if (value == null || value.length() > 4096) throw new IllegalArgumentException("invalid preferences");
        if (!preferences.edit().putString("settings", value).commit()) throw new IllegalStateException("preferences were not saved");
    }

    @JavascriptInterface
    public String readSidebarDisplay() { return preferences.getString("sidebarDisplay", "expanded"); }

    @JavascriptInterface
    public void writeSidebarDisplay(String value) {
        writeEnum("sidebarDisplay", value, "invalid sidebar display", "sidebar display was not saved", "expanded", "icons");
    }

    @JavascriptInterface
    public String readLayout() { return preferences.getString("layout", "desktop"); }

    @JavascriptInterface
    public void writeLayout(String value) {
        writeEnum("layout", value, "invalid layout", "layout was not saved", "desktop", "tv");
    }

    @JavascriptInterface
    public String readStartupPage() { return preferences.getString("startupPage", "recommend"); }

    @JavascriptInterface
    public void writeStartupPage(String value) {
        writeEnum("startupPage", value, "invalid startup page", "startup page was not saved", "recommend", "rank", "new", "history", "favorites");
    }

    @JavascriptInterface
    public String readLocale() { return preferences.getString("locale", "zh-CN"); }

    @JavascriptInterface
    public boolean hasLocaleOverride() { return preferences.contains("locale"); }

    @JavascriptInterface
    public String readSystemLocale() { return Locale.getDefault().toLanguageTag(); }

    @JavascriptInterface
    public void writeLocale(String value) {
        writeEnum("locale", value, "invalid locale", "locale was not saved", "zh-CN", "zh-TW", "ja-JP");
    }

    @JavascriptInterface
    public String readAutoCinema() { return preferences.getString("autoCinema", "enabled"); }

    @JavascriptInterface
    public void writeAutoCinema(String value) {
        writeEnum("autoCinema", value, "invalid auto cinema preference", "auto cinema preference was not saved", "enabled", "disabled");
    }

    @JavascriptInterface
    public String readRecommendationAutoCinema() { return preferences.getString("recommendationAutoCinema", "disabled"); }

    @JavascriptInterface
    public void writeRecommendationAutoCinema(String value) {
        writeEnum("recommendationAutoCinema", value, "invalid recommendation auto cinema preference", "recommendation auto cinema preference was not saved", "enabled", "disabled");
    }

    @JavascriptInterface
    public String readRecommendationDirection() { return preferences.getString("recommendationDirection", "all"); }

    @JavascriptInterface
    public void writeRecommendationDirection(String value) {
        writeEnum("recommendationDirection", value, "invalid recommendation direction", "recommendation direction was not saved", "all", "landscape", "portrait");
    }

    @JavascriptInterface
    public String readPlaybackMenuHint() { return preferences.getString("playbackMenuHint", "unseen"); }

    @JavascriptInterface
    public void writePlaybackMenuHint(String value) {
        writeEnum("playbackMenuHint", value, "invalid playback menu hint state", "playback menu hint state was not saved", "seen", "unseen");
    }

    @JavascriptInterface
    public String readMedia3Preference(String webviewVersion) {
        if (!Media3RoutePreferencePolicy.validWebViewVersion(webviewVersion)) return "";
        String engine = preferences.getString("media3Engine", "");
        String storedVersion = preferences.getString("media3WebView", "");
        long expiresAt = preferences.getLong("media3ExpiresAt", 0L);
        if (engine.isEmpty() && storedVersion.isEmpty() && expiresAt == 0L) return "";
        if (!Media3RoutePreferencePolicy.matches(engine, storedVersion, webviewVersion, expiresAt, System.currentTimeMillis())) {
            clearMedia3Preference();
            return "";
        }
        return "media3";
    }

    @JavascriptInterface
    public boolean writeMedia3Preference(String webviewVersion, long expiresAt) {
        long now = System.currentTimeMillis();
        if (!Media3RoutePreferencePolicy.validWrite(webviewVersion, expiresAt, now)) return false;
        return preferences.edit().putString("media3Engine", "media3")
                .putString("media3WebView", webviewVersion).putLong("media3ExpiresAt", expiresAt).commit();
    }

    @JavascriptInterface
    public void clearMedia3Preference() {
        if (!preferences.edit().remove("media3Engine").remove("media3WebView").remove("media3ExpiresAt").commit()) {
            throw new IllegalStateException("Media3 preference was not cleared");
        }
    }

    private void writeEnum(String key, String value, String invalidMessage, String savedMessage, String... allowed) {
        for (String candidate : allowed) {
            if (!candidate.equals(value)) continue;
            if (!preferences.edit().putString(key, value).commit()) throw new IllegalStateException(savedMessage);
            return;
        }
        throw new IllegalArgumentException(invalidMessage);
    }
}
