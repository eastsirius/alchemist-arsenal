package com.eastsirius.arsenal;

import android.webkit.CookieManager;
import com.getcapacitor.JSArray;
import com.getcapacitor.Plugin;
import com.getcapacitor.PluginCall;
import com.getcapacitor.PluginMethod;
import com.getcapacitor.annotation.CapacitorPlugin;
import java.net.InetAddress;
import java.net.Socket;
import java.security.SecureRandom;
import java.security.cert.X509Certificate;
import java.util.Locale;
import java.util.Set;
import java.util.concurrent.ConcurrentHashMap;
import javax.net.ssl.HostnameVerifier;
import javax.net.ssl.HttpsURLConnection;
import javax.net.ssl.SSLContext;
import javax.net.ssl.SSLSocketFactory;
import javax.net.ssl.TrustManager;
import javax.net.ssl.X509TrustManager;

/**
 * Android APP 会话与网络信任辅助：
 * - 刷新 WebView Cookie 存储，确保登录 WebView 建立的 Cookie 可被原生 HTTP 读取
 * - 按主机白名单放行自签名证书（标准部署 HTTPS 或飞牛部署局域网开启“允许自签名证书”时）
 */
@CapacitorPlugin(name = "FnOSSession")
public class FnOSSessionPlugin extends Plugin {

    private static final Set<String> trustedHosts = ConcurrentHashMap.newKeySet();
    private static SSLSocketFactory defaultSocketFactory;
    private static HostnameVerifier defaultHostnameVerifier;
    private static SSLSocketFactory permissiveSocketFactory;
    private static boolean trustInstalled = false;

    @Override
    public void load() {
        if (defaultSocketFactory == null) {
            defaultSocketFactory = HttpsURLConnection.getDefaultSSLSocketFactory();
            defaultHostnameVerifier = HttpsURLConnection.getDefaultHostnameVerifier();
        }
        if (permissiveSocketFactory == null) {
            try {
                TrustManager[] trustAll = new TrustManager[] {
                    new X509TrustManager() {
                        @Override
                        public void checkClientTrusted(X509Certificate[] chain, String authType) {}

                        @Override
                        public void checkServerTrusted(X509Certificate[] chain, String authType) {}

                        @Override
                        public X509Certificate[] getAcceptedIssuers() {
                            return new X509Certificate[0];
                        }
                    }
                };
                SSLContext context = SSLContext.getInstance("TLS");
                context.init(null, trustAll, new SecureRandom());
                permissiveSocketFactory = context.getSocketFactory();
            } catch (Exception ignored) {
                permissiveSocketFactory = null;
            }
        }
    }

    @PluginMethod
    public void setTrustedHosts(PluginCall call) {
        trustedHosts.clear();
        JSArray hosts = call.getArray("hosts");
        if (hosts != null) {
            for (int i = 0; i < hosts.length(); i++) {
                String host = normalizeHost(hosts.optString(i, ""));
                if (!host.isEmpty()) trustedHosts.add(host);
            }
        }
        applyTrustSettings();
        call.resolve();
    }

    @PluginMethod
    public void flushCookies(PluginCall call) {
        CookieManager.getInstance().flush();
        call.resolve();
    }

    private static void applyTrustSettings() {
        if (defaultSocketFactory == null) {
            defaultSocketFactory = HttpsURLConnection.getDefaultSSLSocketFactory();
            defaultHostnameVerifier = HttpsURLConnection.getDefaultHostnameVerifier();
        }
        boolean shouldInstall = !trustedHosts.isEmpty() && permissiveSocketFactory != null;
        if (!shouldInstall) {
            if (trustInstalled) {
                HttpsURLConnection.setDefaultSSLSocketFactory(defaultSocketFactory);
                HttpsURLConnection.setDefaultHostnameVerifier(defaultHostnameVerifier);
                trustInstalled = false;
            }
            return;
        }
        HttpsURLConnection.setDefaultSSLSocketFactory(new ScopedSSLSocketFactory());
        HttpsURLConnection.setDefaultHostnameVerifier((hostname, session) -> {
            if (trustedHosts.contains(normalizeHost(hostname))) return true;
            return defaultHostnameVerifier == null || defaultHostnameVerifier.verify(hostname, session);
        });
        trustInstalled = true;
    }

    private static String normalizeHost(String host) {
        if (host == null) return "";
        String value = host.trim().toLowerCase(Locale.ROOT);
        if (value.startsWith("[") && value.endsWith("]")) {
            value = value.substring(1, value.length() - 1);
        }
        return value;
    }

    private static SSLSocketFactory factoryFor(String host) {
        if (permissiveSocketFactory != null && trustedHosts.contains(normalizeHost(host))) {
            return permissiveSocketFactory;
        }
        return defaultSocketFactory;
    }

    private static final class ScopedSSLSocketFactory extends SSLSocketFactory {

        @Override
        public String[] getDefaultCipherSuites() {
            return defaultSocketFactory.getDefaultCipherSuites();
        }

        @Override
        public String[] getSupportedCipherSuites() {
            return defaultSocketFactory.getSupportedCipherSuites();
        }

        @Override
        public Socket createSocket(Socket socket, String host, int port, boolean autoClose) throws java.io.IOException {
            return factoryFor(host).createSocket(socket, host, port, autoClose);
        }

        @Override
        public Socket createSocket(String host, int port) throws java.io.IOException {
            return factoryFor(host).createSocket(host, port);
        }

        @Override
        public Socket createSocket(String host, int port, InetAddress localHost, int localPort) throws java.io.IOException {
            return factoryFor(host).createSocket(host, port, localHost, localPort);
        }

        @Override
        public Socket createSocket(InetAddress host, int port) throws java.io.IOException {
            return defaultSocketFactory.createSocket(host, port);
        }

        @Override
        public Socket createSocket(InetAddress address, int port, InetAddress localAddress, int localPort) throws java.io.IOException {
            return defaultSocketFactory.createSocket(address, port, localAddress, localPort);
        }
    }
}
