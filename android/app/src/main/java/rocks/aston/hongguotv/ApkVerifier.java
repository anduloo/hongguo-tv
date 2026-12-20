package rocks.aston.hongguotv;

import android.content.Context;
import android.content.pm.PackageInfo;
import android.content.pm.PackageManager;
import android.content.pm.Signature;
import android.os.Build;
import java.io.File;
import java.io.IOException;
import java.security.MessageDigest;

/** Reads and fingerprints downloaded APK archives before installation. */
final class ApkVerifier {
    private ApkVerifier() {}

    static PackageInfo archive(Context context, File file) throws IOException {
        PackageInfo archive = context.getPackageManager().getPackageArchiveInfo(file.getPath(), PackageManager.GET_SIGNATURES);
        if (archive == null || archive.signatures == null) throw new IOException("安装包无法读取");
        return archive;
    }

    static String[] signerHashes(Signature[] signatures) throws Exception {
        if (signatures == null) return new String[0];
        String[] result = new String[signatures.length];
        for (int i = 0; i < signatures.length; i++) {
            result[i] = UpdatePolicy.hex(MessageDigest.getInstance("SHA-256").digest(signatures[i].toByteArray()));
        }
        return result;
    }

    static boolean exceedsDeviceSdk(PackageInfo archive) {
        return Build.VERSION.SDK_INT >= 24 && archive.applicationInfo.minSdkVersion > Build.VERSION.SDK_INT;
    }
}
