package rocks.aston.hongguotv;

import android.content.ContentProvider;
import android.content.ContentValues;
import android.content.Context;
import android.database.Cursor;
import android.database.MatrixCursor;
import android.net.Uri;
import android.os.ParcelFileDescriptor;
import android.provider.OpenableColumns;
import java.io.File;
import java.io.FileNotFoundException;

/** Exposes only verified APKs, read-only, through temporary URI grants. */
public final class UpdateFileProvider extends ContentProvider {
    private File apk(Uri uri) throws FileNotFoundException {
        Context context = getContext();
        if (context == null || !"content".equals(uri.getScheme())
                || uri.getQuery() != null || uri.getFragment() != null)
            throw new FileNotFoundException("Unknown install file");
        String authority = context.getPackageName();
        String path = uri.getPath();
        if (path == null) throw new FileNotFoundException("Unknown install file");
        if ((authority + ".updates").equals(uri.getAuthority()) && "/apk".equals(path)) {
            return existing(new File(context.getCacheDir(), "app-updates/update.apk"));
        }
        if ((authority + ".recommendedapps").equals(uri.getAuthority())) {
            if (!path.startsWith("/") || !path.endsWith(".apk") || path.indexOf('/', 1) >= 0)
                throw new FileNotFoundException("Unknown recommended app file");
            String id = path.substring(1, path.length() - ".apk".length());
            try { RecommendedAppPolicy.find(id); } catch (IllegalArgumentException unknown) {
                throw new FileNotFoundException("Unknown recommended app");
            }
            return existing(new File(context.getCacheDir(), "recommended-apps/" + id + ".apk"));
        }
        throw new FileNotFoundException("Unknown install file");
    }

    private static File existing(File file) throws FileNotFoundException {
        if (!file.isFile()) throw new FileNotFoundException("Install file not available");
        return file;
    }

    @Override public boolean onCreate() { return true; }
    @Override public String getType(Uri uri) { return "application/vnd.android.package-archive"; }

    @Override public ParcelFileDescriptor openFile(Uri uri, String mode) throws FileNotFoundException {
        if (!"r".equals(mode)) throw new FileNotFoundException("Read only");
        return ParcelFileDescriptor.open(apk(uri), ParcelFileDescriptor.MODE_READ_ONLY);
    }

    @Override public Cursor query(Uri uri, String[] projection, String selection, String[] args, String sort) {
        try {
            File file = apk(uri);
            String name = file.getName();
            String[] columns = projection == null ? new String[]{OpenableColumns.DISPLAY_NAME, OpenableColumns.SIZE} : projection;
            MatrixCursor cursor = new MatrixCursor(columns, 1);
            Object[] row = new Object[columns.length];
            for (int i = 0; i < columns.length; i++) {
                if (OpenableColumns.DISPLAY_NAME.equals(columns[i])) row[i] = name;
                else if (OpenableColumns.SIZE.equals(columns[i])) row[i] = file.length();
            }
            cursor.addRow(row); return cursor;
        } catch (FileNotFoundException missing) { return null; }
    }

    @Override public Uri insert(Uri uri, ContentValues values) { throw new UnsupportedOperationException("Read only"); }
    @Override public int delete(Uri uri, String selection, String[] args) { throw new UnsupportedOperationException("Read only"); }
    @Override public int update(Uri uri, ContentValues values, String selection, String[] args) { throw new UnsupportedOperationException("Read only"); }
}
