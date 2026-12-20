package rocks.aston.hongguotv;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.os.Build;
import androidx.tvprovider.media.tv.TvContractCompat;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

public final class TvHomeChannelReceiver extends BroadcastReceiver {
    private static final ExecutorService WORKER = Executors.newSingleThreadExecutor(runnable -> {
        Thread thread = new Thread(runnable, "hongguo-tv-channel");
        thread.setDaemon(true);
        return thread;
    });

    @Override
    public void onReceive(Context context, Intent intent) {
        if (Build.VERSION.SDK_INT < 26 || intent == null) return;
        String action = intent.getAction();
        if (TvContractCompat.ACTION_INITIALIZE_PROGRAMS.equals(action)) {
            runAsync(() -> TvHomeChannelManager.ensureDefaultChannel(context));
        } else if (TvContractCompat.ACTION_PREVIEW_PROGRAM_BROWSABLE_DISABLED.equals(action)) {
            runAsync(() -> TvHomeChannelManager.removeProgram(context, intent));
        }
    }

    private void runAsync(Runnable work) {
        PendingResult pending = goAsync();
        WORKER.execute(() -> {
            try { work.run(); }
            finally { pending.finish(); }
        });
    }
}
