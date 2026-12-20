package rocks.aston.hongguotv;

import android.app.PendingIntent;
import android.content.Context;
import android.content.Intent;
import android.content.pm.PackageInstaller;
import android.os.Build;
import java.io.File;
import java.io.FileInputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;

/** Writes a verified APK through a PackageInstaller session and commits the status callback. */
final class InstallerSession implements AutoCloseable {
    interface Check { void run() throws IOException; }

    private final Context context;
    private final PackageInstaller installer;
    private final PackageInstaller.Session session;
    private final int id;
    private boolean committed;

    InstallerSession(Context context, String packageName, long size) throws IOException {
        this.context = context;
        installer = context.getPackageManager().getPackageInstaller();
        PackageInstaller.SessionParams params = new PackageInstaller.SessionParams(PackageInstaller.SessionParams.MODE_FULL_INSTALL);
        params.setAppPackageName(packageName);
        params.setSize(size);
        if (Build.VERSION.SDK_INT >= 31) params.setRequireUserAction(PackageInstaller.SessionParams.USER_ACTION_REQUIRED);
        id = installer.createSession(params);
        PackageInstaller.Session opened;
        try {
            opened = installer.openSession(id);
        } catch (IOException failure) {
            abandon(id);
            throw failure;
        } catch (RuntimeException failure) {
            abandon(id);
            throw failure;
        }
        session = opened;
    }

    int id() { return id; }

    void writeFrom(File apk, Check check) throws IOException {
        try (InputStream input = new FileInputStream(apk);
             OutputStream output = session.openWrite("base.apk", 0, apk.length())) {
            byte[] buffer = new byte[32768];
            int count;
            while ((count = input.read(buffer)) != -1) {
                if (check != null) check.run();
                output.write(buffer, 0, count);
            }
            session.fsync(output);
        }
        if (check != null) check.run();
    }

    void commit(Intent callback, int requestCode) {
        int flags = PendingIntent.FLAG_UPDATE_CURRENT;
        if (Build.VERSION.SDK_INT >= 31) flags |= PendingIntent.FLAG_MUTABLE;
        PendingIntent status = PendingIntent.getBroadcast(context, requestCode, callback, flags);
        session.commit(status.getIntentSender());
        committed = true;
    }

    @Override public void close() {
        try { session.close(); } catch (Exception ignored) { }
        if (!committed) abandon(id);
    }

    private void abandon(int sessionId) {
        try { installer.abandonSession(sessionId); } catch (RuntimeException ignored) { }
    }
}
