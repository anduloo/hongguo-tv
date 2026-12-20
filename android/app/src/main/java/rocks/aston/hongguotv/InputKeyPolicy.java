package rocks.aston.hongguotv;

import android.view.KeyEvent;

/** The account page uses an app-owned keypad, so page navigation owns TV arrows while it is open. */
final class InputKeyPolicy {
    private InputKeyPolicy() {}

    static boolean isBackKey(int keyCode) {
        return keyCode == KeyEvent.KEYCODE_BACK || keyCode == KeyEvent.KEYCODE_ESCAPE;
    }

    static boolean routePlaybackMenuKey(boolean playbackPageActive, int keyCode) {
        return playbackPageActive && (keyCode == KeyEvent.KEYCODE_MENU
                || keyCode == KeyEvent.KEYCODE_TV_CONTENTS_MENU
                || keyCode == KeyEvent.KEYCODE_TV_MEDIA_CONTEXT_MENU);
    }

    static boolean shouldDismissInputBack(InputEditingState.Snapshot state) {
        return state != null && state.shouldDismissBack();
    }

    static boolean routeVerticalKey(boolean editing) {
        // App-owned editors handle arrows themselves; otherwise the page router
        // keeps DPAD up/down instead of letting WebView move native focus.
        return !editing;
    }

    /** Keeps page-owned navigation working after leaving the IME-backed search field. */
    static boolean routeSearchKey(boolean searchEditing, boolean searchNavigationFallback, boolean remoteNavigationTarget) {
        return searchEditing || searchNavigationFallback && remoteNavigationTarget;
    }

    static boolean routeFallbackNavigationKey(boolean searchNavigationFallback, boolean remoteNavigationTarget, boolean editing) {
        return searchNavigationFallback && remoteNavigationTarget && !editing;
    }
}
