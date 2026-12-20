package rocks.aston.hongguotv;

import android.content.BroadcastReceiver;
import android.content.ClipData;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
import android.content.pm.PackageInstaller;
import android.net.Uri;

/** Session results for recommended apps must never write Hongguo's updater preferences. */
public final class RecommendedAppInstallReceiver extends BroadcastReceiver {
    static final String ACTION_STATUS = "rocks.aston.hongguotv.RECOMMENDED_INSTALL_STATUS";
    static final String ACTION_RESULT = "rocks.aston.hongguotv.RECOMMENDED_INSTALL_RESULT";
    static final String PREFERENCES = "HongguoRecommendedApps";
    @Override public void onReceive(Context context, Intent intent) {
        if (intent == null || !ACTION_STATUS.equals(intent.getAction())) return;
        String id = intent.getStringExtra("app_id");
        try { RecommendedAppPolicy.find(id); } catch (IllegalArgumentException unknown) { return; }
        SharedPreferences preferences = context.getSharedPreferences(PREFERENCES, Context.MODE_PRIVATE);
        int sessionId = intent.getIntExtra(PackageInstaller.EXTRA_SESSION_ID, -1);
        int code = intent.getIntExtra("target_code", 0);
        if (code <= 0 || code != preferences.getInt(id + ".code", 0)
                || sessionId < 0 || sessionId != preferences.getInt(id + ".session", -1)) return;
        int status = intent.getIntExtra(PackageInstaller.EXTRA_STATUS, PackageInstaller.STATUS_FAILURE);
        if (status == PackageInstaller.STATUS_PENDING_USER_ACTION) {
            if (!preferences.getBoolean("visible", false) || !confirmation(context, intent, id)) {
                InstallCallback.abandon(context, sessionId);
                status = PackageInstaller.STATUS_FAILURE_ABORTED;
            }
        }
        context.sendBroadcast(new Intent(ACTION_RESULT).setPackage(context.getPackageName())
                .putExtra("app_id", id).putExtra("target_code", code).putExtra("status", status));
    }
    private boolean confirmation(Context context, Intent callback, String id) {
        Intent confirmation = InstallCallback.confirmation(callback);
        if (confirmation != null) {
            try { confirmation.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK); context.startActivity(confirmation); return true; }
            catch (RuntimeException ignored) { }
        }
        InstallCallback.abandon(context, callback.getIntExtra(PackageInstaller.EXTRA_SESSION_ID, -1));
        // Same fallback as the updater patch: some ROMs omit or cannot open EXTRA_INTENT.
        try {
            Uri uri = Uri.parse("content://" + context.getPackageName() + ".recommendedapps/" + id + ".apk");
            Intent view = new Intent(Intent.ACTION_VIEW).setDataAndType(uri, "application/vnd.android.package-archive");
            view.setClipData(ClipData.newUri(context.getContentResolver(), "apk", uri));
            view.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK | Intent.FLAG_GRANT_READ_URI_PERMISSION);
            context.startActivity(view); return true;
        } catch (RuntimeException ignored) { return false; }
    }
}
