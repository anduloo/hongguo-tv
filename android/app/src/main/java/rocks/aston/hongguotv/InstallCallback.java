package rocks.aston.hongguotv;

import android.content.Context;
import android.content.Intent;
import android.os.Build;
import android.os.Parcelable;

/** Helpers shared by update and recommended-app installer result receivers. */
final class InstallCallback {
    private InstallCallback() {}

    static Intent confirmation(Intent statusIntent) {
        try {
            if (Build.VERSION.SDK_INT >= 33) return statusIntent.getParcelableExtra(Intent.EXTRA_INTENT, Intent.class);
            Parcelable value = statusIntent.getParcelableExtra(Intent.EXTRA_INTENT);
            return value instanceof Intent ? (Intent) value : null;
        } catch (RuntimeException ignored) {
            return null;
        }
    }

    static void abandon(Context context, int sessionId) {
        if (sessionId < 0) return;
        try { context.getPackageManager().getPackageInstaller().abandonSession(sessionId); }
        catch (RuntimeException ignored) { }
    }
}
