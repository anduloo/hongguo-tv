package rocks.aston.hongguotv;

import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.net.HttpURLConnection;
import java.net.URL;

/** HTTPS-only fetch with bounded redirects and response size, shared by upgrader and recommended apps. */
final class HttpsFetch {
    interface Check { void run() throws IOException; }

    private final int connectTimeoutMs, readTimeoutMs;
    private final Check check;
    private volatile HttpURLConnection connection;

    HttpsFetch(int connectTimeoutMs, int readTimeoutMs, Check check) {
        this.connectTimeoutMs = connectTimeoutMs;
        this.readTimeoutMs = readTimeoutMs;
        this.check = check;
    }

    HttpURLConnection open(String source) throws IOException {
        URL url = new URL(source);
        for (int redirect = 0; redirect < 6; redirect++) {
            check.run();
            if (!"https".equals(url.getProtocol()) || url.getUserInfo() != null)
                throw new IOException("更新连接必须使用 HTTPS");
            HttpURLConnection request = (HttpURLConnection) url.openConnection();
            connection = request;
            request.setConnectTimeout(connectTimeoutMs);
            request.setReadTimeout(readTimeoutMs);
            request.setInstanceFollowRedirects(false);
            request.setUseCaches(false);
            request.setRequestProperty("Cache-Control", "no-cache");
            request.setRequestProperty("Accept-Encoding", "identity");
            request.setRequestProperty("User-Agent", "HongguoTV/" + BuildConfig.VERSION_NAME);
            try {
                int code = request.getResponseCode();
                check.run();
                if (code >= 300 && code <= 399) {
                    String location = request.getHeaderField("Location");
                    request.disconnect();
                    if (location == null) throw new IOException("重定向缺少地址");
                    url = new URL(url, location);
                    continue;
                }
                if (code != 200) throw new IOException("服务返回 HTTP " + code);
                return request;
            } catch (IOException failure) {
                request.disconnect();
                throw failure;
            } catch (RuntimeException failure) {
                request.disconnect();
                throw failure;
            }
        }
        throw new IOException("重定向次数过多");
    }

    String readText(String source, int maxBytes) throws IOException {
        HttpURLConnection request = open(source);
        try (InputStream input = request.getInputStream(); ByteArrayOutputStream output = new ByteArrayOutputStream()) {
            byte[] buffer = new byte[4096];
            int count;
            while ((count = input.read(buffer)) != -1) {
                check.run();
                if (output.size() + count > maxBytes) throw new IOException("版本信息超过大小限制");
                output.write(buffer, 0, count);
            }
            return output.toString("UTF-8");
        } finally {
            request.disconnect();
            if (connection == request) connection = null;
        }
    }

    void disconnect() {
        HttpURLConnection active = connection;
        if (active != null) active.disconnect();
    }
}
